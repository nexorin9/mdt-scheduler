package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestSolveProgressJSON(t *testing.T) {
	progress := &SolveProgress{
		NodesExplored: 100,
		CurrentDepth:  5,
		Solutions:     2,
		Elapsed:       "1.5s",
		Phase:         "searching",
	}

	data, err := json.Marshal(progress)
	if err != nil {
		t.Fatalf("Failed to marshal SolveProgress: %v", err)
	}

	var decoded SolveProgress
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal SolveProgress: %v", err)
	}

	if decoded.NodesExplored != progress.NodesExplored {
		t.Errorf("NodesExplored mismatch: got %d, want %d", decoded.NodesExplored, progress.NodesExplored)
	}
	if decoded.Solutions != progress.Solutions {
		t.Errorf("Solutions mismatch: got %d, want %d", decoded.Solutions, progress.Solutions)
	}
	if decoded.Phase != progress.Phase {
		t.Errorf("Phase mismatch: got %s, want %s", decoded.Phase, progress.Phase)
	}
}

func TestBroadcastProgress(t *testing.T) {
	StartWSSolveManager()

	// Register a solver
	solverID := "test_solver_broadcast"
	RegisterSolver()

	// Broadcast progress
	progress := &SolveProgress{
		NodesExplored: 50,
		Solutions:     1,
		Elapsed:       "500ms",
		Phase:         "searching",
	}

	BroadcastProgress(solverID, progress)

	// Should not panic
	UnregisterSolver(solverID)
}

func TestWSSolveManagerRegisterUnregister(t *testing.T) {
	StartWSSolveManager()

	solverID := "test_solver_" + time.Now().Format("150405")
	RegisterSolver()

	// Should not panic on unregister
	UnregisterSolver(solverID)
}

func TestHandleWebSocketMissingSolverID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request, _ = http.NewRequest("GET", "/ws/solve", nil)

	handleWebSocket(c)

	if w.Code != http.StatusBadRequest {
		t.Errorf("Expected status 400, got %d", w.Code)
	}
}

func TestProgressSolverSetUpdateFreq(t *testing.T) {
	// Just test the setter works
	ps := &ProgressSolver{
		updateFreq: 100,
	}
	ps.SetUpdateFreq(50)
	if ps.updateFreq != 50 {
		t.Errorf("Expected updateFreq 50, got %d", ps.updateFreq)
	}
}

func TestSolveProgressAllPhases(t *testing.T) {
	phases := []string{"searching", "optimizing", "complete"}

	for _, phase := range phases {
		progress := &SolveProgress{
			NodesExplored: 100,
			CurrentDepth:  5,
			Solutions:     2,
			Elapsed:       "1s",
			Phase:         phase,
		}

		data, err := json.Marshal(progress)
		if err != nil {
			t.Errorf("Failed to marshal phase %s: %v", phase, err)
		}

		var decoded SolveProgress
		if err := json.Unmarshal(data, &decoded); err != nil {
			t.Errorf("Failed to unmarshal phase %s: %v", phase, err)
		}

		if decoded.Phase != phase {
			t.Errorf("Phase mismatch: got %s, want %s", decoded.Phase, phase)
		}
	}
}
