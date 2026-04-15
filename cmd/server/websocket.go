package server

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

// SolveProgress represents the progress of a CSP solve operation
type SolveProgress struct {
	NodesExplored int    `json:"nodes_explored"`
	CurrentDepth  int    `json:"current_depth"`
	Solutions     int    `json:"solutions_found"`
	Elapsed       string `json:"elapsed"`
	Phase         string `json:"phase"` // "searching", "optimizing", "complete"
}

// WSClient represents a WebSocket client for solve progress
type WSClient struct {
	conn    *websocket.Conn
	send    chan []byte
	solverID string
}

// WSSolveManager manages WebSocket connections for solve progress
type WSSolveManager struct {
	clients    map[string]map[*WSClient]bool
	register   chan *WSClient
	unregister chan *WSClient
	broadcast  chan *SolveProgress
	mu         sync.RWMutex
}

var wsManager = &WSSolveManager{
	clients:    make(map[string]map[*WSClient]bool),
	register:   make(chan *WSClient),
	unregister: make(chan *WSClient),
	broadcast:  make(chan *SolveProgress),
}

// StartWSSolveManager starts the WebSocket solve manager
func StartWSSolveManager() {
	go wsManager.run()
}

func (m *WSSolveManager) run() {
	for {
		select {
		case client := <-m.register:
			m.mu.Lock()
			if _, ok := m.clients[client.solverID]; !ok {
				m.clients[client.solverID] = make(map[*WSClient]bool)
			}
			m.clients[client.solverID][client] = true
			m.mu.Unlock()
			log.Printf("WebSocket client registered for solver %s", client.solverID)

		case client := <-m.unregister:
			m.mu.Lock()
			if clients, ok := m.clients[client.solverID]; ok {
				if _, exists := clients[client]; exists {
					delete(clients, client)
					close(client.send)
					if len(clients) == 0 {
						delete(m.clients, client.solverID)
					}
				}
			}
			m.mu.Unlock()
			log.Printf("WebSocket client unregistered for solver %s", client.solverID)

		case progress := <-m.broadcast:
			m.mu.RLock()
			for client := range m.clients[progress.Phase] {
				data, err := json.Marshal(progress)
				if err != nil {
					continue
				}
				select {
				case client.send <- data:
				default:
					go func(c *WSClient) {
						m.unregister <- c
					}(client)
				}
			}
			m.mu.RUnlock()
		}
	}
}

// BroadcastProgress sends progress to all clients watching a solver
func BroadcastProgress(solverID string, progress *SolveProgress) {
	wsManager.mu.RLock()
	clients, ok := wsManager.clients[solverID]
	wsManager.mu.RUnlock()

	if !ok {
		return
	}

	data, err := json.Marshal(progress)
	if err != nil {
		return
	}

	for client := range clients {
		select {
		case client.send <- data:
		default:
			wsManager.unregister <- client
		}
	}
}

// RegisterSolver registers a new solver for WebSocket progress updates
func RegisterSolver() string {
	solverID := time.Now().Format("20060102150405")
	wsManager.mu.Lock()
	if _, ok := wsManager.clients[solverID]; !ok {
		wsManager.clients[solverID] = make(map[*WSClient]bool)
	}
	wsManager.mu.Unlock()
	return solverID
}

// UnregisterSolver removes all clients for a solver
func UnregisterSolver(solverID string) {
	wsManager.mu.Lock()
	if clients, ok := wsManager.clients[solverID]; ok {
		for client := range clients {
			delete(clients, client)
			close(client.send)
		}
		delete(wsManager.clients, solverID)
	}
	wsManager.mu.Unlock()
}

// handleWebSocket handles WebSocket upgrade for /ws/solve
func handleWebSocket(c *gin.Context) {
	solverID := c.Query("solver_id")
	if solverID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "solver_id is required"})
		return
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	client := &WSClient{
		conn:    conn,
		send:    make(chan []byte, 256),
		solverID: solverID,
	}

	wsManager.register <- client

	// Start goroutines for reading and writing
	go client.writePump()
	go client.readPump()
}

func (c *WSClient) readPump() {
	defer func() {
		wsManager.unregister <- c
		c.conn.Close()
	}()

	for {
		_, _, err := c.conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

func (c *WSClient) writePump() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
				return
			}

		case <-ticker.C:
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}
