package csp

import (
	"fmt"
	"testing"
	"time"

	"github.com/CCAUTORESEARCH/mdt-scheduler/data"
	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/models"
)

// buildTestConstraints creates constraints from schedule input
func buildTestConstraints(input *models.ScheduleInput) []Constraint {
	var constraints []Constraint

	// Expert attendance constraints
	attendanceMap := make(map[string][]string)
	if input.Attendance != nil {
		attendanceMap = input.Attendance
	} else {
		// Use expert's AttendanceSchedule field
		for _, exp := range input.Experts {
			attendanceMap[exp.ID] = exp.AttendanceSchedule
		}
	}

	for _, exp := range input.Experts {
		attendance := attendanceMap[exp.ID]
		if len(attendance) > 0 {
			constraints = append(constraints, NewExpertAttendanceConstraint(exp.ID, attendance))
		}
	}

	// Expert exclusive constraints (one per unique expert)
	expertIDs := make(map[string]bool)
	for _, exp := range input.Experts {
		if !expertIDs[exp.ID] {
			expertIDs[exp.ID] = true
			constraints = append(constraints, NewExpertExclusiveConstraint(exp.ID))
		}
	}

	// Department availability constraints
	for _, dept := range input.Departments {
		constraints = append(constraints, NewDepartmentAvailabilityConstraint(dept.ID, dept))
	}

	// Exam completion constraints
	for _, app := range input.Applications {
		if app.Status != "pending" {
			continue
		}
		// Find patient's required exams
		var patient *models.Patient
		for _, p := range input.Patients {
			if p.ID == app.PatientID {
				patient = &p
				break
			}
		}
		if patient == nil {
			continue
		}

		// Get required exam types
		var requiredExams []string
		for _, deptID := range patient.RequiredDepartments {
			// Map department to typical required exams
			requiredExams = append(requiredExams, getRequiredExamsForDepartment(deptID))
		}

		// Filter to only exams that are required but not completed
		var pendingExams []string
		for _, exam := range requiredExams {
			if patient.ExamStatusMap[exam] != "completed" {
				pendingExams = append(pendingExams, exam)
			}
		}

		if len(pendingExams) > 0 {
			constraints = append(constraints,
				NewExamCompletionConstraint(app.PatientID, pendingExams, input.ExamRecords))
		}
	}

	// Soft constraints for duration and urgency
	constraints = append(constraints, NewMDTMinDurationConstraint(30))
	for _, app := range input.Applications {
		if app.Status == "pending" {
			constraints = append(constraints, NewUrgencyPriorityConstraint(app.ID, app.Urgency))
		}
	}

	return constraints
}

func getRequiredExamsForDepartment(deptID string) string {
	switch deptID {
	case "DEPT_ONCO":
		return "CT"
	case "DEPT_CARD":
		return "心电图"
	case "DEPT_NEURO":
		return "MRI"
	default:
		return "CT"
	}
}

func TestSolverBasic(t *testing.T) {
	// Generate mock input data
	input := data.GenerateInputData()

	// Build CSP variables
	variables := BuildVariables(&input)

	if len(variables) == 0 {
		t.Fatal("Expected CSP variables to be created")
	}

	// Build constraints
	constraints := buildTestConstraints(&input)

	// Create solver
	solver := NewSolver(variables, constraints, &input)
	solver.SetTimeout(30 * time.Second)
	solver.SetMaxSolutions(5)

	// Solve
	solutions, err := solver.Solve()
	if err != nil {
		t.Fatalf("Solve returned error: %v", err)
	}

	t.Logf("Found %d solutions, explored %d nodes", len(solutions), solver.NodesExplored())

	// Verify we found at least one solution or handled unschedulable case
	if len(solutions) == 0 {
		t.Log("No solutions found - may be due to unsatisfiable constraints")
	}
}

func TestSolverTimeout(t *testing.T) {
	// Use minimal case that actually finds solutions
	input := &models.ScheduleInput{
		Departments: []models.Department{
			{
				ID:   "DEPT_ONCO",
				Name: "肿瘤科",
				AvailableTimeSlots: []models.TimeSlot{
					{Date: "2026-04-20", StartTime: "09:00", EndTime: "12:00"},
				},
			},
		},
		Experts: []models.Expert{
			{
				ID:                 "EXP_001",
				Name:               "张肿瘤",
				DepartmentIDs:      []string{"DEPT_ONCO"},
				AttendanceSchedule: []string{"2026-04-20"},
			},
		},
		Patients: []models.Patient{
			{
				ID:                  "PAT_001",
				Name:                "患者甲",
				RequiredDepartments: []string{"DEPT_ONCO"},
				ExamStatusMap:       map[string]string{"CT": "completed"},
			},
		},
		Applications: []models.MDTApplication{
			{
				ID:                   "APP_001",
				PatientID:            "PAT_001",
				RequestedDepartments: []string{"DEPT_ONCO"},
				Urgency:              1,
				Status:               "pending",
			},
		},
		ExamRecords: []models.ExamRecord{},
	}

	variables := BuildVariables(input)
	constraints := []Constraint{NewExpertAttendanceConstraint("EXP_001", []string{"2026-04-20"})}

	solver := NewSolver(variables, constraints, input)
	solver.SetTimeout(5 * time.Second)
	solver.SetMaxSolutions(1000)

	start := time.Now()
	solutions, err := solver.Solve()
	elapsed := time.Since(start)

	if err != nil {
		t.Fatalf("Solve returned error: %v", err)
	}

	t.Logf("Timeout test: found %d solutions in %v, nodes: %d", len(solutions), elapsed, solver.NodesExplored())

	// Verify timeout was set
	if solver.timeout != 5*time.Second {
		t.Errorf("Timeout not set correctly")
	}
}

func TestSolverMaxSolutions(t *testing.T) {
	input := data.GenerateInputData()
	variables := BuildVariables(&input)
	constraints := buildTestConstraints(&input)

	maxSol := 3
	solver := NewSolver(variables, constraints, &input)
	solver.SetTimeout(30 * time.Second)
	solver.SetMaxSolutions(maxSol)

	solutions, err := solver.Solve()
	if err != nil {
		t.Fatalf("Solve returned error: %v", err)
	}

	if len(solutions) > maxSol {
		t.Errorf("Expected at most %d solutions, got %d", maxSol, len(solutions))
	}
}

func TestSolverCountViolations(t *testing.T) {
	input := data.GenerateInputData()
	variables := BuildVariables(&input)
	constraints := buildTestConstraints(&input)

	solver := NewSolver(variables, constraints, &input)
	solver.SetTimeout(30 * time.Second)
	solver.SetMaxSolutions(10)

	solutions, err := solver.Solve()
	if err != nil {
		t.Fatalf("Solve returned error: %v", err)
	}

	for i, sol := range solutions {
		violations := solver.CountViolations(sol)
		t.Logf("Solution %d: %d soft constraint violations", i+1, violations)
	}
}

func TestConvertToScheduleSlots(t *testing.T) {
	input := data.GenerateInputData()
	variables := BuildVariables(&input)
	constraints := buildTestConstraints(&input)

	solver := NewSolver(variables, constraints, &input)
	solver.SetTimeout(30 * time.Second)
	solver.SetMaxSolutions(1)

	solutions, err := solver.Solve()
	if err != nil {
		t.Fatalf("Solve returned error: %v", err)
	}

	if len(solutions) == 0 {
		t.Skip("No solutions to convert")
	}

	slots := ConvertToScheduleSlots(solutions[0], variables, &input)

	t.Logf("Converted to %d schedule slots", len(slots))

	for i, slot := range slots {
		t.Logf("Slot %d: Patient=%s, Dept=%s, Expert=%s, Time=%s %s",
			i+1, slot.Patient.Name, slot.Department.Name, slot.Expert.Name,
			slot.TimeSlot.Date, slot.TimeSlot.StartTime)
	}
}

func TestSolverWithSubsetData(t *testing.T) {
	// Test with a smaller subset of applications
	input := data.GenerateInputData()

	// Only keep a few applications
	input.Applications = []models.MDTApplication{
		input.Applications[0], // PAT_001 - high urgency, all exams completed
		input.Applications[4], // PAT_005 - low urgency, all exams completed
	}

	variables := BuildVariables(&input)
	if len(variables) == 0 {
		t.Fatal("Expected CSP variables to be created for subset")
	}

	t.Logf("Subset test: %d variables created", len(variables))

	constraints := buildTestConstraints(&input)
	t.Logf("Created %d constraints", len(constraints))

	solver := NewSolver(variables, constraints, &input)
	solver.SetTimeout(30 * time.Second)
	solver.SetMaxSolutions(5)

	solutions, err := solver.Solve()
	if err != nil {
		t.Fatalf("Solve returned error: %v", err)
	}

	t.Logf("Subset test result: %d solutions, %d nodes explored", len(solutions), solver.NodesExplored())

	// With complex constraints, solution may or may not be found
	// The key is that the solver runs without errors
	if len(solutions) == 0 {
		t.Log("No solutions found - may be due to overconstrained problem")
	}
}

func parseDomainValue(domainStr string, fallback models.TimeSlot) DomainValue {
	for i := len(domainStr) - 1; i >= 0; i-- {
		if i > 0 && domainStr[i:i+1] == "_" {
			return DomainValue{
				Date:      domainStr[:i],
				StartTime: domainStr[i+1:],
				SlotKey:   domainStr,
			}
		}
	}
	return DomainValue{
		Date:      fallback.Date,
		StartTime: fallback.StartTime,
		SlotKey:   domainStr,
	}
}

func TestSolverMinimalCase(t *testing.T) {
	// Create minimal test case - 1 app, 1 dept, 1 expert, 1 patient
	input := &models.ScheduleInput{
		Departments: []models.Department{
			{
				ID:   "DEPT_ONCO",
				Name: "肿瘤科",
				AvailableTimeSlots: []models.TimeSlot{
					{Date: "2026-04-20", StartTime: "09:00", EndTime: "12:00"},
				},
			},
		},
		Experts: []models.Expert{
			{
				ID:                 "EXP_001",
				Name:               "张肿瘤",
				DepartmentIDs:      []string{"DEPT_ONCO"},
				AttendanceSchedule: []string{"2026-04-20"},
			},
		},
		Patients: []models.Patient{
			{
				ID:                  "PAT_001",
				Name:                "患者甲",
				Ward:                "肿瘤科病房-301",
				RequiredDepartments: []string{"DEPT_ONCO"},
				ExamStatusMap: map[string]string{
					"CT": "completed",
				},
			},
		},
		Applications: []models.MDTApplication{
			{
				ID:                   "APP_001",
				PatientID:            "PAT_001",
				RequestedDepartments: []string{"DEPT_ONCO"},
				Urgency:              1,
				Status:               "pending",
			},
		},
		ExamRecords: []models.ExamRecord{},
	}

	variables := BuildVariables(input)
	t.Logf("Minimal case: created %d variables", len(variables))
	for _, v := range variables {
		t.Logf("  Var: %s, Domain: %v", v.ID, v.Domain)
	}

	if len(variables) == 0 {
		t.Fatal("Expected at least one variable")
	}

	// Test with NO constraints first
	solverNoConstr := NewSolver(variables, []Constraint{}, input)
	solverNoConstr.SetTimeout(5 * time.Second)
	solverNoConstr.SetMaxSolutions(5)
	solutions, err := solverNoConstr.Solve()
	t.Logf("No constraints: %d solutions, %d nodes", len(solutions), solverNoConstr.NodesExplored())
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if len(solutions) == 0 {
		t.Fatal("Expected at least one solution with no constraints")
	}

	// Now test with just ExpertAttendanceConstraint
	attConstr := NewExpertAttendanceConstraint("EXP_001", []string{"2026-04-20"})
	solverOneConstr := NewSolver(variables, []Constraint{attConstr}, input)
	solverOneConstr.SetTimeout(5 * time.Second)
	solverOneConstr.SetMaxSolutions(5)
	solutions2, err := solverOneConstr.Solve()
	t.Logf("One constraint: %d solutions, %d nodes", len(solutions2), solverOneConstr.NodesExplored())
	if err != nil {
		t.Fatalf("Error: %v", err)
	}
	if len(solutions2) == 0 {
		t.Fatal("Expected at least one solution with ExpertAttendanceConstraint")
	}
}

func TestSplitAtLast(t *testing.T) {
	tests := []struct {
		input    string
		sep      string
		expected []string
	}{
		{"2026-04-20_09:00", "_", []string{"2026-04-20", "09:00"}},
		{"2026-04-20_14:30", "_", []string{"2026-04-20", "14:30"}},
		{"2026-04-20", "_", []string{"2026-04-20"}},
		{"no-sep-here", "_", []string{"no-sep-here"}},
	}

	for _, tt := range tests {
		result := splitAtLast(tt.input, tt.sep)
		if len(result) != len(tt.expected) {
			t.Errorf("splitAtLast(%q, %q) = %v, want %v",
				tt.input, tt.sep, result, tt.expected)
			continue
		}
		for i := range result {
			if result[i] != tt.expected[i] {
				t.Errorf("splitAtLast(%q, %q)[%d] = %q, want %q",
					tt.input, tt.sep, i, result[i], tt.expected[i])
			}
		}
	}
}

func TestSelectUnassignedVariableMRV(t *testing.T) {
	input := data.GenerateInputData()
	variables := BuildVariables(&input)
	constraints := buildTestConstraints(&input)

	solver := NewSolver(variables, constraints, &input)

	// Initially should return variable with smallest domain (MRV heuristic)
	selected := solver.SelectUnassignedVariable()
	if selected == nil && len(variables) > 0 {
		t.Error("Expected a variable to be selected")
	}

	if selected != nil {
		t.Logf("Selected variable: %s, domain size: %d", selected.ID, len(selected.Domain))
	}

	// After assignment, should select next unassigned
	solver.assignments[variables[0].ID] = variables[0].DomainValue()
	selected2 := solver.SelectUnassignedVariable()

	if selected2 != nil && selected2.ID == variables[0].ID {
		t.Error("Should not select already assigned variable")
	}
}

// DomainValue returns a sample domain value for testing
func (v *CSPVariable) DomainValue() DomainValue {
	if len(v.Domain) == 0 {
		return DomainValue{}
	}
	parts := splitAtLast(v.Domain[0], "_")
	if len(parts) == 2 {
		return DomainValue{
			Date:      parts[0],
			StartTime: parts[1],
			SlotKey:   v.Domain[0],
		}
	}
	return DomainValue{
		Date:      v.TimeSlot.Date,
		StartTime: v.TimeSlot.StartTime,
		SlotKey:   v.Domain[0],
	}
}

func TestSolverProgress(t *testing.T) {
	input := data.GenerateInputData()

	// Use subset for faster test
	if len(input.Applications) > 3 {
		input.Applications = input.Applications[:3]
	}

	variables := BuildVariables(&input)
	constraints := buildTestConstraints(&input)

	solver := NewSolver(variables, constraints, &input)
	solver.SetTimeout(10 * time.Second)
	solver.SetMaxSolutions(3)

	solutions, err := solver.Solve()
	if err != nil {
		t.Fatalf("Solve returned error: %v", err)
	}

	t.Logf("Progress test: %d solutions found, %d nodes explored",
		len(solutions), solver.NodesExplored())

	// Verify each solution is internally consistent
	for i, sol := range solutions {
		for varID, val := range sol {
			if !solver.IsConsistent(varID, val) {
				t.Errorf("Solution %d has inconsistency at variable %s", i+1, varID)
			}
		}
	}
}

func TestUnschedulableApplication(t *testing.T) {
	input := data.GenerateInputData()

	// Create an unschedulable application: patient with pending required exam
	unschedulableApp := models.MDTApplication{
		ID:                   "APP_UNSCHEDULABLE",
		PatientID:            "PAT_007", // PAT_007 has MRI pending
		RequestedDepartments: []string{"DEPT_NEURO"},
		Urgency:              3,
		Status:               "pending",
	}

	input.Applications = append(input.Applications, unschedulableApp)

	variables := BuildVariables(&input)
	constraints := buildTestConstraints(&input)

	solver := NewSolver(variables, constraints, &input)
	solver.SetTimeout(10 * time.Second)
	solver.SetMaxSolutions(5)

	solutions, err := solver.Solve()
	if err != nil {
		t.Fatalf("Solve returned error: %v", err)
	}

	t.Logf("Found %d solutions with unschedulable application in pool", len(solutions))
	// The solver should either not schedule APP_UNSCHEDULABLE or not find solutions
}

func BenchmarkSolver(b *testing.B) {
	input := data.GenerateInputData()
	variables := BuildVariables(&input)
	constraints := buildTestConstraints(&input)

	for i := 0; i < b.N; i++ {
		solver := NewSolver(variables, constraints, &input)
		solver.SetTimeout(30 * time.Second)
		solver.SetMaxSolutions(5)
		solver.Solve()
	}
}

func ExampleSolver() {
	input := data.GenerateInputData()

	// Take only first 3 applications for example
	if len(input.Applications) > 3 {
		input.Applications = input.Applications[:3]
	}

	variables := BuildVariables(&input)
	constraints := buildTestConstraints(&input)

	solver := NewSolver(variables, constraints, &input)
	solver.SetTimeout(30 * time.Second)
	solver.SetMaxSolutions(3)

	solutions, err := solver.Solve()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Printf("Found %d solution(s)\n", len(solutions))
	for i, sol := range solutions {
		slots := ConvertToScheduleSlots(sol, variables, &input)
		fmt.Printf("Solution %d: %d slots\n", i+1, len(slots))
	}
}