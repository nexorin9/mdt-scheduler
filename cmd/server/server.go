package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/CCAUTORESEARCH/mdt-scheduler/data"
	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/csp"
	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/gantt"
	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/models"
)

// Global state for API (in-memory storage for demo purposes)
var (
	solutionsStore = make(map[string]models.ScheduleOutput)
	solutionsMutex sync.RWMutex
	applicationsStore = make([]models.MDTApplication, 0)
	applicationsMutex sync.RWMutex
	inputData *models.ScheduleInput
	inputMutex sync.RWMutex
)

// ServerConfig holds server configuration
type ServerConfig struct {
	Port        int
	ReadTimeout time.Duration
	WriteTimeout time.Duration
}

// DefaultConfig returns default server configuration
func DefaultConfig() *ServerConfig {
	return &ServerConfig{
		Port:        8080,
		ReadTimeout: 30 * time.Second,
		WriteTimeout: 30 * time.Second,
	}
}

func Run() error {
	return RunWithConfig(DefaultConfig())
}

func RunWithConfig(cfg *ServerConfig) error {
	gin.SetMode(gin.ReleaseMode)

	// Start WebSocket manager
	StartWSSolveManager()

	// Create custom router with middleware
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(requestLogger())
	r.Use(corsMiddleware())

	// Initialize with mock data if not already set
	initializeData()

	// Serve static files (CSS, JS)
	staticDir := getStaticDir()
	if staticDir != "" {
		r.Static("/static", staticDir)
	}

	// Serve HTML templates
	templateDir := getTemplateDir()
	if templateDir != "" {
		r.GET("/", func(c *gin.Context) {
			c.File(filepath.Join(templateDir, "index.html"))
		})
		r.GET("/index.html", func(c *gin.Context) {
			c.File(filepath.Join(templateDir, "index.html"))
		})
		r.GET("/schedule.html", func(c *gin.Context) {
			c.File(filepath.Join(templateDir, "schedule.html"))
		})
		r.GET("/apply.html", func(c *gin.Context) {
			c.File(filepath.Join(templateDir, "apply.html"))
		})
		r.GET("/dashboard.html", func(c *gin.Context) {
			c.File(filepath.Join(templateDir, "dashboard.html"))
		})
	}

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"time":   time.Now().Format(time.RFC3339),
			"service": "MDT Scheduler API",
			"version": "0.1.0",
		})
	})

// WebSocket route for solve progress
	r.GET("/ws/solve", handleWebSocket)

// API routes
	api := r.Group("/api")
	{
		// CSP solve endpoint
		api.POST("/solve", handleSolve)
		api.POST("/solve-async", handleSolveAsync)

		// Gantt chart endpoint
		api.GET("/gantt/:id", handleGantt)

		// Applications endpoints
		api.GET("/applications", handleListApplications)
		api.POST("/applications", handleSubmitApplication)

		// Experts endpoint
		api.GET("/experts", handleListExperts)

		// Departments endpoint
		api.GET("/departments", handleListDepartments)

		// Dashboard statistics
		api.GET("/dashboard", handleDashboard)
	}

	port := cfg.Port
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		Handler:      r,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	}

	fmt.Printf("MDT Scheduler API starting on :%d\n", port)
	log.Printf("Server starting on :%d", port)
	return srv.ListenAndServe()
}

// initializeData loads mock data if not already loaded
func initializeData() {
	inputMutex.Lock()
	defer inputMutex.Unlock()
	if inputData == nil {
		generated := data.GenerateInputData()
		inputData = &generated
		// Also load mock applications
		applicationsStore = inputData.Applications
	}
}

// Middleware: Request logger
func requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		method := c.Request.Method

		c.Next()

		latency := time.Since(start)
		status := c.Writer.Status()

		log.Printf("[%s] %s %d %v", method, path, status, latency)

		if status >= 400 {
			log.Printf("WARNING: %s %s returned status %d", method, path, status)
		}
	}
}

// Middleware: CORS
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-API-Key")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// handleSolve handles POST /api/solve
func handleSolve(c *gin.Context) {
	var req struct {
		Departments  []models.Department     `json:"departments"`
		Experts      []models.Expert         `json:"experts"`
		Patients     []models.Patient        `json:"patients"`
		ExamRecords  []models.ExamRecord     `json:"exam_records"`
		Applications []models.MDTApplication `json:"applications"`
		Attendance   map[string][]string     `json:"attendance"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		// If no body provided, use stored input data
		inputMutex.RLock()
		if inputData != nil {
			req.Departments = inputData.Departments
			req.Experts = inputData.Experts
			req.Patients = inputData.Patients
			req.ExamRecords = inputData.ExamRecords
			req.Applications = inputData.Applications
			req.Attendance = inputData.Attendance
		}
		inputMutex.RUnlock()

		if req.Applications == nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error":   "Invalid request body or no data available",
				"details": err.Error(),
			})
			return
		}
	}

	// Build schedule input
	input := &models.ScheduleInput{
		Departments:  req.Departments,
		Experts:      req.Experts,
		Patients:     req.Patients,
		ExamRecords:  req.ExamRecords,
		Applications: req.Applications,
		Attendance:   req.Attendance,
	}

	// Populate expert attendance schedules from Attendance map
	for i := range input.Experts {
		if input.Attendance != nil {
			if schedule, ok := input.Attendance[input.Experts[i].ID]; ok {
				input.Experts[i].AttendanceSchedule = schedule
			}
		}
	}

	// Build CSP variables
	variables := csp.BuildVariables(input)
	if len(variables) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Failed to build CSP variables. Check input data.",
		})
		return
	}

	// Build constraints
	constraints := buildConstraints(input)

	// Create and run solver
	solver := csp.NewSolver(variables, constraints, input)
	solver.SetMaxSolutions(10)
	solver.SetTimeout(60 * time.Second)

	startTime := time.Now()
	cspSolutions, err := solver.Solve()
	elapsed := time.Since(startTime)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Solving failed",
			"details": err.Error(),
		})
		return
	}

	// Convert CSP solutions to ScheduleSlots
	var solutions []models.Solution
	for i, cs := range cspSolutions {
		slots := csp.ConvertToScheduleSlots(cs, variables, input)
		violations := solver.CountViolations(cs)
		solutions = append(solutions, models.Solution{
			ID:            fmt.Sprintf("solution_%d", i+1),
			ScheduleSlots: slots,
			Violations:    violations,
			IsOptimal:     violations == 0,
		})
	}

	// Find unscheduled applications
	unscheduled := findUnscheduledApplications(input, solutions)
	conflicts := analyzeConflicts(input, unscheduled)
	stats := calculateStats(input, solutions)

	output := models.ScheduleOutput{
		Solutions:   solutions,
		Unscheduled: unscheduled,
		Conflicts:   conflicts,
		Statistics:  stats,
	}

	// Store solution
	solutionID := fmt.Sprintf("sol_%d", time.Now().UnixNano())
	solutionsMutex.Lock()
	solutionsStore[solutionID] = output
	solutionsMutex.Unlock()

	// Update input data
	inputMutex.Lock()
	inputData = input
	applicationsStore = input.Applications
	inputMutex.Unlock()

	c.JSON(http.StatusOK, gin.H{
		"solution_id":   solutionID,
		"solutions":     solutions,
		"unscheduled":   unscheduled,
		"conflicts":     conflicts,
		"statistics":    stats,
		"solving_time":  elapsed.String(),
		"nodes_explored": solver.NodesExplored(),
	})
}

// handleSolveAsync handles POST /api/solve-async - async solve with WebSocket progress
func handleSolveAsync(c *gin.Context) {
	var req struct {
		Departments  []models.Department     `json:"departments"`
		Experts      []models.Expert         `json:"experts"`
		Patients     []models.Patient        `json:"patients"`
		ExamRecords  []models.ExamRecord     `json:"exam_records"`
		Applications []models.MDTApplication `json:"applications"`
		Attendance   map[string][]string     `json:"attendance"`
		MaxSolutions int                     `json:"max_solutions"`
		Timeout      int                     `json:"timeout_seconds"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		inputMutex.RLock()
		if inputData != nil {
			req.Departments = inputData.Departments
			req.Experts = inputData.Experts
			req.Patients = inputData.Patients
			req.ExamRecords = inputData.ExamRecords
			req.Applications = inputData.Applications
			req.Attendance = inputData.Attendance
		}
		inputMutex.RUnlock()

		if req.Applications == nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body or no data available"})
			return
		}
	}

	maxSolutions := req.MaxSolutions
	if maxSolutions <= 0 {
		maxSolutions = 10
	}
	timeout := req.Timeout
	if timeout <= 0 {
		timeout = 60
	}

	input := &models.ScheduleInput{
		Departments:  req.Departments,
		Experts:      req.Experts,
		Patients:     req.Patients,
		ExamRecords:  req.ExamRecords,
		Applications: req.Applications,
		Attendance:   req.Attendance,
	}

	// Populate expert attendance schedules
	for i := range input.Experts {
		if input.Attendance != nil {
			if schedule, ok := input.Attendance[input.Experts[i].ID]; ok {
				input.Experts[i].AttendanceSchedule = schedule
			}
		}
	}

	variables := csp.BuildVariables(input)
	if len(variables) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Failed to build CSP variables"})
		return
	}

	constraints := buildConstraints(input)

	// Register solver for WebSocket progress
	solverID := RegisterSolver()
	defer UnregisterSolver(solverID)

	// Create progress solver
	progressSolver := NewProgressSolver(solverID, variables, constraints, input)
	progressSolver.SetMaxSolutions(maxSolutions)
	progressSolver.SetTimeout(time.Duration(timeout) * time.Second)

	// Update input data
	inputMutex.Lock()
	inputData = input
	applicationsStore = input.Applications
	inputMutex.Unlock()

	// Return immediately with solver_id for WebSocket connection
	c.JSON(http.StatusAccepted, gin.H{
		"message":   "Solving started",
		"solver_id": solverID,
		"ws_url":    fmt.Sprintf("/ws/solve?solver_id=%s", solverID),
	})

	// Start solving in background
	go func() {
		startTime := time.Now()
		cspSolutions, _ := progressSolver.Solve()
		elapsed := time.Since(startTime)

		// Convert solutions
		var solutions []models.Solution
		for i, cs := range cspSolutions {
			slots := csp.ConvertToScheduleSlots(cs, variables, input)
			violations := progressSolver.CountViolations(cs)
			solutions = append(solutions, models.Solution{
				ID:            fmt.Sprintf("solution_%d", i+1),
				ScheduleSlots: slots,
				Violations:    violations,
				IsOptimal:     violations == 0,
			})
		}

		unscheduled := findUnscheduledApplications(input, solutions)
		conflicts := analyzeConflicts(input, unscheduled)
		stats := calculateStats(input, solutions)

		output := models.ScheduleOutput{
			Solutions:   solutions,
			Unscheduled: unscheduled,
			Conflicts:   conflicts,
			Statistics:  stats,
		}

		solutionID := fmt.Sprintf("sol_%d", time.Now().UnixNano())
		solutionsMutex.Lock()
		solutionsStore[solutionID] = output
		solutionsMutex.Unlock()

		// Send final result via WebSocket
		result := map[string]interface{}{
			"type":           "result",
			"solution_id":    solutionID,
			"solutions":      solutions,
			"unscheduled":    unscheduled,
			"conflicts":      conflicts,
			"statistics":     stats,
			"solving_time":   elapsed.String(),
			"nodes_explored": progressSolver.NodesExplored(),
		}
		resultJSON, _ := json.Marshal(result)
		BroadcastProgress(solverID, &SolveProgress{
			NodesExplored: progressSolver.NodesExplored(),
			Solutions:     len(solutions),
			Elapsed:       elapsed.String(),
			Phase:         "complete",
		})
		_ = resultJSON // Result is in the progress structure
	}()
}

// handleGantt handles GET /api/gantt/:id
func handleGantt(c *gin.Context) {
	solutionID := c.Param("id")

	solutionsMutex.RLock()
	output, exists := solutionsStore[solutionID]
	solutionsMutex.RUnlock()

	if !exists {
		// Try to find by index (first solution)
		solutionsMutex.RLock()
		if len(solutionsStore) > 0 {
			for _, v := range solutionsStore {
				output = v
				exists = true
				break
			}
		}
		solutionsMutex.RUnlock()
	}

	var slots []models.ScheduleSlot
	if exists && len(output.Solutions) > 0 {
		slots = output.Solutions[0].ScheduleSlots
	}

	// Build config
	deptMap := make(map[string]models.Department)
	for _, s := range slots {
		deptMap[s.Department.ID] = s.Department
	}
	var depts []models.Department
	for _, d := range deptMap {
		depts = append(depts, d)
	}

	expertMap := make(map[string]models.Expert)
	for _, s := range slots {
		expertMap[s.Expert.ID] = s.Expert
	}
	var experts []models.Expert
	for _, e := range expertMap {
		experts = append(experts, e)
	}

	config := &gantt.GanttConfig{
		Title:       "MDT多学科会诊排程",
		TimeRange:   time.Now().Format("2006-01-02"),
		Departments: depts,
		Experts:     experts,
	}

	if exists {
		config.Solutions = output.Solutions
	}

	// Generate Gantt HTML
	html, err := gantt.GenerateGanttHTML(slots, config)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "Failed to generate gantt",
			"details": err.Error(),
		})
		return
	}

	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, html)
}

// handleListApplications handles GET /api/applications
func handleListApplications(c *gin.Context) {
	applicationsMutex.RLock()
	defer applicationsMutex.RUnlock()

	inputMutex.RLock()
	if inputData != nil && len(applicationsStore) == 0 {
		applicationsStore = inputData.Applications
	}
	inputMutex.RUnlock()

	c.JSON(http.StatusOK, gin.H{
		"applications": applicationsStore,
		"count":        len(applicationsStore),
	})
}

// handleSubmitApplication handles POST /api/applications
func handleSubmitApplication(c *gin.Context) {
	var app models.MDTApplication

	if err := c.ShouldBindJSON(&app); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid application data",
			"details": err.Error(),
		})
		return
	}

	// Generate ID if not provided
	if app.ID == "" {
		app.ID = fmt.Sprintf("APP_%d", time.Now().UnixNano())
	}
	app.ApplicationDate = time.Now()
	if app.Status == "" {
		app.Status = "pending"
	}

	applicationsMutex.Lock()
	applicationsStore = append(applicationsStore, app)
	applicationsMutex.Unlock()

	// Also add to input data
	inputMutex.Lock()
	if inputData != nil {
		inputData.Applications = append(inputData.Applications, app)
	}
	inputMutex.Unlock()

	c.JSON(http.StatusCreated, gin.H{
		"message":      "Application submitted successfully",
		"application": app,
	})
}

// handleListExperts handles GET /api/experts
func handleListExperts(c *gin.Context) {
	inputMutex.RLock()
	defer inputMutex.RUnlock()

	if inputData == nil {
		c.JSON(http.StatusOK, gin.H{
			"experts": []models.Expert{},
			"count":   0,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"experts": inputData.Experts,
		"count":   len(inputData.Experts),
	})
}

// handleListDepartments handles GET /api/departments
func handleListDepartments(c *gin.Context) {
	inputMutex.RLock()
	defer inputMutex.RUnlock()

	if inputData == nil {
		c.JSON(http.StatusOK, gin.H{
			"departments": []models.Department{},
			"count":       0,
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"departments": inputData.Departments,
		"count":       len(inputData.Departments),
	})
}

// handleDashboard handles GET /api/dashboard
func handleDashboard(c *gin.Context) {
	solutionsMutex.RLock()
	defer solutionsMutex.RUnlock()

	inputMutex.RLock()
	defer inputMutex.RUnlock()

	// Collect all stats
	totalApps := 0
	scheduledCount := 0
	unscheduledCount := 0
	deptCounts := make(map[string]int)
	expertCounts := make(map[string]int)
	var totalDuration int

	if inputData != nil {
		totalApps = len(inputData.Applications)

		// Initialize dept counts from departments in input
		for _, dept := range inputData.Departments {
			deptCounts[dept.ID] = 0
		}
		// Initialize expert counts from experts in input
		for _, exp := range inputData.Experts {
			expertCounts[exp.ID] = 0
		}
	}

	for _, output := range solutionsStore {
		for _, sol := range output.Solutions {
			scheduledCount += len(sol.ScheduleSlots)
			for _, slot := range sol.ScheduleSlots {
				deptCounts[slot.Department.ID]++
				expertCounts[slot.Expert.ID]++
				totalDuration += slot.Duration
			}
		}
		unscheduledCount += len(output.Unscheduled)
	}

	// If no solve has been run yet, all apps are unscheduled
	if len(solutionsStore) == 0 && totalApps > 0 {
		unscheduledCount = totalApps
		// Count department/expert requests from applications
		if inputData != nil {
			for _, app := range inputData.Applications {
				for _, deptID := range app.RequestedDepartments {
					if _, ok := deptCounts[deptID]; ok {
						deptCounts[deptID]++
					}
				}
				for _, expID := range app.RequestedExperts {
					if _, ok := expertCounts[expID]; ok {
						expertCounts[expID]++
					}
				}
			}
		}
	}

	avgDuration := 0.0
	if scheduledCount > 0 {
		avgDuration = float64(totalDuration) / float64(scheduledCount)
	}

	// Get top departments
	topDepts := make([]map[string]interface{}, 0)
	for deptID, count := range deptCounts {
		topDepts = append(topDepts, map[string]interface{}{
			"department_id": deptID,
			"count":         count,
		})
	}

	// Get top experts
	topExperts := make([]map[string]interface{}, 0)
	for expID, count := range expertCounts {
		topExperts = append(topExperts, map[string]interface{}{
			"expert_id": expID,
			"count":     count,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"total_applications": totalApps,
		"scheduled_count":    scheduledCount,
		"unscheduled_count":  unscheduledCount,
		"avg_duration":       avgDuration,
		"department_counts":  topDepts,
		"expert_counts":      topExperts,
		"solutions_count":    len(solutionsStore),
	})
}

// Helper functions
func buildConstraints(input *models.ScheduleInput) []csp.Constraint {
	var constraints []csp.Constraint

	// Expert exclusive constraint
	for _, exp := range input.Experts {
		constraints = append(constraints, csp.NewExpertExclusiveConstraint(exp.ID))
	}

	// Department availability constraints
	for _, dept := range input.Departments {
		constraints = append(constraints, csp.NewDepartmentAvailabilityConstraint(dept.ID, dept))
	}

	// Exam completion constraints
	for _, patient := range input.Patients {
		if len(patient.RequiredDepartments) > 0 {
			var requiredExams []string
			for examType := range patient.ExamStatusMap {
				requiredExams = append(requiredExams, examType)
			}
			if len(requiredExams) > 0 {
				constraints = append(constraints, csp.NewExamCompletionConstraint(
					patient.ID, requiredExams, input.ExamRecords,
				))
			}
		}
	}

	// Expert attendance constraints
	for _, exp := range input.Experts {
		if len(exp.AttendanceSchedule) > 0 {
			constraints = append(constraints, csp.NewExpertAttendanceConstraint(exp.ID, exp.AttendanceSchedule))
		}
	}

	// Application-level constraints
	for _, app := range input.Applications {
		constraints = append(constraints, csp.NewMDTMinDurationConstraint(30))
		constraints = append(constraints, csp.NewUrgencyPriorityConstraint(app.ID, app.Urgency))
		if len(app.PreferredTimeWindows) > 0 {
			constraints = append(constraints, csp.NewPreferredTimeConstraint(app.PatientID, app.PreferredTimeWindows))
		}
	}

	return constraints
}

func findUnscheduledApplications(input *models.ScheduleInput, solutions []models.Solution) []string {
	scheduledApps := make(map[string]bool)
	for _, sol := range solutions {
		for _, slot := range sol.ScheduleSlots {
			scheduledApps[slot.MDTApplicationID] = true
		}
	}

	var unscheduled []string
	for _, app := range input.Applications {
		if app.Status == "pending" && !scheduledApps[app.ID] {
			unscheduled = append(unscheduled, app.ID)
		}
	}
	return unscheduled
}

func analyzeConflicts(input *models.ScheduleInput, unscheduled []string) []models.ConflictInfo {
	var conflicts []models.ConflictInfo

	for _, appID := range unscheduled {
		var app *models.MDTApplication
		for i := range input.Applications {
			if input.Applications[i].ID == appID {
				app = &input.Applications[i]
				break
			}
		}
		if app == nil {
			continue
		}

		var blockingDeps []string
		for _, deptID := range app.RequestedDepartments {
			var deptAvailable bool
			for _, dept := range input.Departments {
				if dept.ID == deptID {
					for _, slot := range dept.AvailableTimeSlots {
						for _, exp := range input.Experts {
							if contains(exp.DepartmentIDs, deptID) {
								if contains(exp.AttendanceSchedule, slot.Date) {
									deptAvailable = true
									break
								}
							}
						}
						if deptAvailable {
							break
						}
					}
					break
				}
			}
			if !deptAvailable {
				blockingDeps = append(blockingDeps, deptID+"无可用时间")
			}
		}

		var patient *models.Patient
		for i := range input.Patients {
			if input.Patients[i].ID == app.PatientID {
				patient = &input.Patients[i]
				break
			}
		}
		if patient != nil {
			for examType, status := range patient.ExamStatusMap {
				if status == "pending" {
					blockingDeps = append(blockingDeps, examType+"检查未完成")
				}
			}
		}

		reason := "无法找到满足所有约束的调度方案"
		if len(blockingDeps) > 0 {
			reason = "阻塞原因: " + join(blockingDeps, "; ")
		}

		conflicts = append(conflicts, models.ConflictInfo{
			ApplicationID: appID,
			Reason:        reason,
			BlockingDeps:  blockingDeps,
		})
	}

	return conflicts
}

func calculateStats(input *models.ScheduleInput, solutions []models.Solution) models.ScheduleStats {
	stats := models.ScheduleStats{
		TotalApplications: len(input.Applications),
		DepartmentCounts:  make(map[string]int),
		ExpertCounts:      make(map[string]int),
	}

	var totalDuration int
	for _, sol := range solutions {
		stats.ScheduledCount += len(sol.ScheduleSlots)
		for _, slot := range sol.ScheduleSlots {
			stats.DepartmentCounts[slot.Department.ID]++
			stats.ExpertCounts[slot.Expert.ID]++
			totalDuration += slot.Duration
		}
	}

	stats.UnscheduledCount = stats.TotalApplications - stats.ScheduledCount
	if stats.ScheduledCount > 0 {
		stats.AvgDuration = float64(totalDuration) / float64(stats.ScheduledCount)
	}

	return stats
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func join(items []string, sep string) string {
	if len(items) == 0 {
		return ""
	}
	result := items[0]
	for i := 1; i < len(items); i++ {
		result += sep + items[i]
	}
	return result
}

// GetApplications returns stored applications (for testing)
func GetApplications() []models.MDTApplication {
	applicationsMutex.RLock()
	defer applicationsMutex.RUnlock()
	return applicationsStore
}

// GetSolutions returns stored solutions (for testing)
func GetSolutions() map[string]models.ScheduleOutput {
	solutionsMutex.RLock()
	defer solutionsMutex.RUnlock()
	return solutionsStore
}

// ResetStores clears all stored data (for testing)
func ResetStores() {
	solutionsMutex.Lock()
	applicationsMutex.Lock()
	solutionsStore = make(map[string]models.ScheduleOutput)
	applicationsStore = nil
	solutionsMutex.Unlock()
	applicationsMutex.Unlock()

	inputMutex.Lock()
	inputData = nil
	inputMutex.Unlock()
}

// getStaticDir returns the path to the static directory
func getStaticDir() string {
	// Try multiple possible locations
	dirs := []string{
		"templates/static",
		"../templates/static",
		"static",
		"./static",
	}

	for _, dir := range dirs {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
	}

	// Try relative to executable
	exeDir, err := os.Executable()
	if err == nil {
		for _, dir := range dirs {
			testPath := filepath.Join(filepath.Dir(exeDir), dir)
			if info, err := os.Stat(testPath); err == nil && info.IsDir() {
				return testPath
			}
		}
	}

	return ""
}

// getTemplateDir returns the path to the templates directory
func getTemplateDir() string {
	// Try multiple possible locations
	dirs := []string{
		"templates",
		"../templates",
		"./templates",
	}

	for _, dir := range dirs {
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			return dir
		}
	}

	// Try relative to executable
	exeDir, err := os.Executable()
	if err == nil {
		for _, dir := range dirs {
			testPath := filepath.Join(filepath.Dir(exeDir), dir)
			if info, err := os.Stat(testPath); err == nil && info.IsDir() {
				return testPath
			}
		}
	}

	return ""
}
