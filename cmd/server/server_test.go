package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/models"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func TestHealthEndpoint(t *testing.T) {
	// Reset state for clean test
	ResetStores()
	initializeData()

	r := gin.New()
	r.Use(requestLogger())
	r.Use(corsMiddleware())
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"time":    "2024-01-01T00:00:00Z",
			"service": "MDT Scheduler API",
			"version": "0.1.0",
		})
	})
	r.GET("/api/experts", handleListExperts)
	r.GET("/api/departments", handleListDepartments)
	r.GET("/api/applications", handleListApplications)

	req, _ := http.NewRequest("GET", "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Errorf("Failed to parse response: %v", err)
	}

	if response["status"] != "ok" {
		t.Errorf("Expected status 'ok', got '%v'", response["status"])
	}
}

func TestListExperts(t *testing.T) {
	ResetStores()
	initializeData()

	r := gin.New()
	r.GET("/api/experts", handleListExperts)

	req, _ := http.NewRequest("GET", "/api/experts", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response struct {
		Experts []models.Expert `json:"experts"`
		Count   int             `json:"count"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Errorf("Failed to parse response: %v", err)
	}

	if len(response.Experts) == 0 {
		t.Errorf("Expected experts array in response")
	}

	t.Logf("Got %d experts", len(response.Experts))
}

func TestListDepartments(t *testing.T) {
	ResetStores()
	initializeData()

	r := gin.New()
	r.GET("/api/departments", handleListDepartments)

	req, _ := http.NewRequest("GET", "/api/departments", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response struct {
		Departments []models.Department `json:"departments"`
		Count      int                   `json:"count"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Errorf("Failed to parse response: %v", err)
	}

	if len(response.Departments) == 0 {
		t.Errorf("Expected departments array in response")
	}

	t.Logf("Got %d departments", len(response.Departments))
}

func TestListApplications(t *testing.T) {
	ResetStores()
	initializeData()

	r := gin.New()
	r.GET("/api/applications", handleListApplications)

	req, _ := http.NewRequest("GET", "/api/applications", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response struct {
		Applications []models.MDTApplication `json:"applications"`
		Count       int                      `json:"count"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Errorf("Failed to parse response: %v", err)
	}

	if len(response.Applications) == 0 {
		t.Errorf("Expected applications array in response")
	}

	t.Logf("Got %d applications", len(response.Applications))
}

func TestSubmitApplication(t *testing.T) {
	ResetStores()

	r := gin.New()
	r.POST("/api/applications", handleSubmitApplication)

	newApp := models.MDTApplication{
		PatientID:    "PAT_TEST",
		Urgency:      2,
		Status:      "pending",
	}

	body, _ := json.Marshal(newApp)
	req, _ := http.NewRequest("POST", "/api/applications", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Errorf("Expected status %d, got %d. Body: %s", http.StatusCreated, w.Code, w.Body.String())
	}

	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Errorf("Failed to parse response: %v", err)
	}

	if response["message"] != "Application submitted successfully" {
		t.Errorf("Expected success message, got '%v'", response["message"])
	}
}

func TestDashboard(t *testing.T) {
	ResetStores()
	initializeData()

	r := gin.New()
	r.GET("/api/dashboard", handleDashboard)

	req, _ := http.NewRequest("GET", "/api/dashboard", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, w.Code)
	}

	var response map[string]interface{}
	if err := json.Unmarshal(w.Body.Bytes(), &response); err != nil {
		t.Errorf("Failed to parse response: %v", err)
	}

	if response["total_applications"] == nil {
		t.Errorf("Expected dashboard to have total_applications field")
	}

	t.Logf("Dashboard: total_applications=%v, scheduled=%v",
		response["total_applications"], response["scheduled_count"])
}

func TestCORSMiddleware(t *testing.T) {
	ResetStores()

	r := gin.New()
	r.Use(corsMiddleware())
	r.GET("/test", func(c *gin.Context) {
		c.String(http.StatusOK, "ok")
	})

	req, _ := http.NewRequest("OPTIONS", "/test", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Errorf("Expected status %d for OPTIONS, got %d", http.StatusNoContent, w.Code)
	}

	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("Expected CORS header to be set")
	}
}