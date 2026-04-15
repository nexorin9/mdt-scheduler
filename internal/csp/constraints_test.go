package csp

import (
	"testing"
	"time"

	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/models"
)

func TestExpertExclusiveConstraint(t *testing.T) {
	c := NewExpertExclusiveConstraint("EXP_001")
	assignment := make(map[string]DomainValue)

	// First assignment should be satisfied
	assignment["var1_EXP_001"] = DomainValue{
		Date:      "2026-04-20",
		StartTime: "09:00",
		SlotKey:   "2026-04-20_09:00",
	}

	if !c.IsSatisfied(assignment) {
		t.Error("Expected constraint to be satisfied with single assignment")
	}

	// Second assignment at different time should also be satisfied
	assignment["var2_EXP_001"] = DomainValue{
		Date:      "2026-04-20",
		StartTime: "10:00",
		SlotKey:   "2026-04-20_10:00",
	}

	if !c.IsSatisfied(assignment) {
		t.Error("Expected constraint to be satisfied with different time slots")
	}

	// Same time slot should violate constraint
	assignment["var3_EXP_001"] = DomainValue{
		Date:      "2026-04-20",
		StartTime: "09:00", // Same time as first
		SlotKey:   "2026-04-20_09:00",
	}

	if c.IsSatisfied(assignment) {
		t.Error("Expected constraint violation with same time slot")
	}
}

func TestDepartmentAvailabilityConstraint(t *testing.T) {
	dept := models.Department{
		ID:   "DEPT_ONCO",
		Name: "肿瘤科",
		AvailableTimeSlots: []models.TimeSlot{
			{Date: "2026-04-20", StartTime: "09:00", EndTime: "12:00"},
			{Date: "2026-04-20", StartTime: "14:00", EndTime: "17:00"},
			{Date: "2026-04-21", StartTime: "09:00", EndTime: "12:00"},
		},
	}

	c := NewDepartmentAvailabilityConstraint("DEPT_ONCO", dept)
	assignment := make(map[string]DomainValue)

	// Valid slot should satisfy
	assignment["var1_DEPT_ONCO"] = DomainValue{
		Date:      "2026-04-20",
		StartTime: "09:00",
		SlotKey:   "2026-04-20_09:00",
	}

	if !c.IsSatisfied(assignment) {
		t.Error("Expected constraint to be satisfied with valid slot")
	}

	// Invalid slot should violate
	assignment["var2_DEPT_ONCO"] = DomainValue{
		Date:      "2026-04-20",
		StartTime: "08:00", // Not in available slots
		SlotKey:   "2026-04-20_08:00",
	}

	if c.IsSatisfied(assignment) {
		t.Error("Expected constraint violation with unavailable slot")
	}
}

func TestExamCompletionConstraint(t *testing.T) {
	records := []models.ExamRecord{
		{PatientID: "PAT_001", ExamType: "CT", Status: "completed", CompletionTime: time.Now()},
		{PatientID: "PAT_001", ExamType: "MRI", Status: "pending", CompletionTime: time.Time{}},
	}

	c := NewExamCompletionConstraint("PAT_001", []string{"CT", "MRI"}, records)
	assignment := make(map[string]DomainValue)

	// No assignment yet - should be satisfied
	if !c.IsSatisfied(assignment) {
		t.Error("Expected constraint to be satisfied with no assignment")
	}

	// With assignment but pending exam - should violate
	assignment["var_PAT_001"] = DomainValue{
		Date:      "2026-04-20",
		StartTime: "09:00",
		SlotKey:   "2026-04-20_09:00",
	}

	if c.IsSatisfied(assignment) {
		t.Error("Expected constraint violation with pending exams")
	}

	// All exams completed - should satisfy
	records2 := []models.ExamRecord{
		{PatientID: "PAT_001", ExamType: "CT", Status: "completed", CompletionTime: time.Now()},
		{PatientID: "PAT_001", ExamType: "MRI", Status: "completed", CompletionTime: time.Now()},
	}
	c2 := NewExamCompletionConstraint("PAT_001", []string{"CT", "MRI"}, records2)
	assignment2 := make(map[string]DomainValue)
	assignment2["var_PAT_001"] = DomainValue{
		Date:      "2026-04-20",
		StartTime: "09:00",
		SlotKey:   "2026-04-20_09:00",
	}

	if !c2.IsSatisfied(assignment2) {
		t.Error("Expected constraint to be satisfied with all exams completed")
	}
}

func TestExpertAttendanceConstraint(t *testing.T) {
	c := NewExpertAttendanceConstraint("EXP_001", []string{"2026-04-20", "2026-04-21"})
	assignment := make(map[string]DomainValue)

	// Valid date should satisfy
	assignment["var1_EXP_001"] = DomainValue{
		Date:      "2026-04-20",
		StartTime: "09:00",
		SlotKey:   "2026-04-20_09:00",
	}

	if !c.IsSatisfied(assignment) {
		t.Error("Expected constraint to be satisfied with valid attendance")
	}

	// Invalid date should violate
	assignment["var2_EXP_001"] = DomainValue{
		Date:      "2026-04-22", // Not in attendance schedule
		StartTime: "09:00",
		SlotKey:   "2026-04-22_09:00",
	}

	if c.IsSatisfied(assignment) {
		t.Error("Expected constraint violation with invalid attendance date")
	}
}

func TestBuildVariables(t *testing.T) {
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
				ID:            "EXP_001",
				Name:          "专家A",
				DepartmentIDs: []string{"DEPT_ONCO"},
				AttendanceSchedule: []string{"2026-04-20"},
			},
		},
		Patients: []models.Patient{
			{
				ID:                  "PAT_001",
				Name:                "患者1",
				RequiredDepartments: []string{"DEPT_ONCO"},
				ExamStatusMap:       map[string]string{"CT": "completed"},
			},
		},
		Applications: []models.MDTApplication{
			{
				ID:                   "APP_001",
				PatientID:            "PAT_001",
				RequestedDepartments: []string{"DEPT_ONCO"},
				Status:               "pending",
			},
		},
	}

	vars := BuildVariables(input)

	if len(vars) == 0 {
		t.Error("Expected at least one variable to be created")
	}

	if vars[0].DepartmentID != "DEPT_ONCO" {
		t.Errorf("Expected department DEPT_ONCO, got %s", vars[0].DepartmentID)
	}

	if vars[0].ExpertID != "EXP_001" {
		t.Errorf("Expected expert EXP_001, got %s", vars[0].ExpertID)
	}
}

func TestDomainValueSlotID(t *testing.T) {
	dv := DomainValue{
		Date:      "2026-04-20",
		StartTime: "09:00",
		SlotKey:   "2026-04-20_09:00",
	}

	expected := "2026-04-20_09:00"
	if dv.SlotID() != expected {
		t.Errorf("Expected SlotID %s, got %s", expected, dv.SlotID())
	}
}

func TestConstraintPriority(t *testing.T) {
	soft := NewMDTMinDurationConstraint(30)
	if soft.Type() != Soft {
		t.Error("Expected soft constraint type")
	}

	hard := NewExpertExclusiveConstraint("EXP_001")
	if hard.Type() != Hard {
		t.Error("Expected hard constraint type")
	}
}
