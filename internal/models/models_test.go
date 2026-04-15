package models

import (
	"encoding/json"
	"testing"
	"time"
)

func TestDepartmentJSON(t *testing.T) {
	dept := Department{
		ID:   "DEPT_ONCO",
		Name: "肿瘤科",
		AvailableTimeSlots: []TimeSlot{
			{Date: "2026-04-20", StartTime: "09:00", EndTime: "12:00"},
			{Date: "2026-04-20", StartTime: "14:00", EndTime: "17:00"},
		},
	}

	// Test serialization
	data, err := dept.ToJSON()
	if err != nil {
		t.Fatalf("Failed to serialize Department: %v", err)
	}

	// Test deserialization
	var dept2 Department
	err = dept2.FromJSON(data)
	if err != nil {
		t.Fatalf("Failed to deserialize Department: %v", err)
	}

	if dept2.ID != dept.ID {
		t.Errorf("Expected ID %s, got %s", dept.ID, dept2.ID)
	}
	if dept2.Name != dept.Name {
		t.Errorf("Expected Name %s, got %s", dept.Name, dept2.Name)
	}
	if len(dept2.AvailableTimeSlots) != len(dept.AvailableTimeSlots) {
		t.Errorf("Expected %d time slots, got %d", len(dept.AvailableTimeSlots), len(dept2.AvailableTimeSlots))
	}
}

func TestExpertJSON(t *testing.T) {
	expert := Expert{
		ID:            "EXP_001",
		Name:          "张三",
		DepartmentIDs: []string{"DEPT_ONCO", "DEPT_CARDIO"},
		AttendanceSchedule: []string{"2026-04-20", "2026-04-21", "2026-04-22"},
	}

	data, err := expert.ToJSON()
	if err != nil {
		t.Fatalf("Failed to serialize Expert: %v", err)
	}

	var expert2 Expert
	err = expert2.FromJSON(data)
	if err != nil {
		t.Fatalf("Failed to deserialize Expert: %v", err)
	}

	if expert2.ID != expert.ID {
		t.Errorf("Expected ID %s, got %s", expert.ID, expert2.ID)
	}
	if expert2.Name != expert.Name {
		t.Errorf("Expected Name %s, got %s", expert.Name, expert2.Name)
	}
	if len(expert2.DepartmentIDs) != len(expert.DepartmentIDs) {
		t.Errorf("Expected %d department IDs, got %d", len(expert.DepartmentIDs), len(expert2.DepartmentIDs))
	}
}

func TestPatientJSON(t *testing.T) {
	patient := Patient{
		ID:                  "PAT_001",
		Name:                "李四",
		Ward:                "VIP-101",
		RequiredDepartments: []string{"DEPT_ONCO", "DEPT_SURGERY"},
		ExamStatusMap: map[string]string{
			"CT":     "completed",
			"MRI":    "pending",
			"BLOOD":  "completed",
		},
	}

	data, err := patient.ToJSON()
	if err != nil {
		t.Fatalf("Failed to serialize Patient: %v", err)
	}

	var patient2 Patient
	err = patient2.FromJSON(data)
	if err != nil {
		t.Fatalf("Failed to deserialize Patient: %v", err)
	}

	if patient2.ID != patient.ID {
		t.Errorf("Expected ID %s, got %s", patient.ID, patient2.ID)
	}
	if patient2.Ward != patient.Ward {
		t.Errorf("Expected Ward %s, got %s", patient.Ward, patient2.Ward)
	}
	if patient2.ExamStatusMap["CT"] != "completed" {
		t.Errorf("Expected CT status completed, got %s", patient2.ExamStatusMap["CT"])
	}
	if patient2.ExamStatusMap["MRI"] != "pending" {
		t.Errorf("Expected MRI status pending, got %s", patient2.ExamStatusMap["MRI"])
	}
}

func TestMDTApplicationJSON(t *testing.T) {
	app := MDTApplication{
		ID:                   "MDT_001",
		PatientID:            "PAT_001",
		RequestedExperts:     []string{"EXP_001", "EXP_002"},
		RequestedDepartments: []string{"DEPT_ONCO", "DEPT_SURGERY"},
		Urgency:              2,
		PreferredTimeWindows: []TimeSlot{
			{Date: "2026-04-21", StartTime: "09:00", EndTime: "12:00"},
		},
		ApplicationDate: time.Date(2026, 4, 15, 10, 0, 0, 0, time.UTC),
		Status:          "pending",
	}

	data, err := app.ToJSON()
	if err != nil {
		t.Fatalf("Failed to serialize MDTApplication: %v", err)
	}

	var app2 MDTApplication
	err = app2.FromJSON(data)
	if err != nil {
		t.Fatalf("Failed to deserialize MDTApplication: %v", err)
	}

	if app2.ID != app.ID {
		t.Errorf("Expected ID %s, got %s", app.ID, app2.ID)
	}
	if app2.Urgency != app.Urgency {
		t.Errorf("Expected Urgency %d, got %d", app.Urgency, app2.Urgency)
	}
	if len(app2.PreferredTimeWindows) != len(app.PreferredTimeWindows) {
		t.Errorf("Expected %d preferred time windows, got %d", len(app.PreferredTimeWindows), len(app2.PreferredTimeWindows))
	}
}

func TestScheduleSlotJSON(t *testing.T) {
	slot := ScheduleSlot{
		TimeSlot: TimeSlot{
			Date:      "2026-04-20",
			StartTime: "09:00",
			EndTime:   "10:00",
		},
		Department:       Department{ID: "DEPT_ONCO", Name: "肿瘤科"},
		Expert:            Expert{ID: "EXP_001", Name: "张三"},
		Patient:           Patient{ID: "PAT_001", Name: "李四"},
		MDTApplicationID: "MDT_001",
		Duration:          60,
		Status:            "scheduled",
	}

	data, err := slot.ToJSON()
	if err != nil {
		t.Fatalf("Failed to serialize ScheduleSlot: %v", err)
	}

	var slot2 ScheduleSlot
	err = slot2.FromJSON(data)
	if err != nil {
		t.Fatalf("Failed to deserialize ScheduleSlot: %v", err)
	}

	if slot2.MDTApplicationID != slot.MDTApplicationID {
		t.Errorf("Expected MDTApplicationID %s, got %s", slot.MDTApplicationID, slot2.MDTApplicationID)
	}
	if slot2.Duration != slot.Duration {
		t.Errorf("Expected Duration %d, got %d", slot.Duration, slot2.Duration)
	}
}

func TestFullScheduleInputOutput(t *testing.T) {
	input := ScheduleInput{
		Departments: []Department{
			{ID: "DEPT_ONCO", Name: "肿瘤科"},
			{ID: "DEPT_CARDIO", Name: "心内科"},
		},
		Experts: []Expert{
			{ID: "EXP_001", Name: "张三", DepartmentIDs: []string{"DEPT_ONCO"}},
			{ID: "EXP_002", Name: "李四", DepartmentIDs: []string{"DEPT_CARDIO"}},
		},
		Patients: []Patient{
			{ID: "PAT_001", Name: "王五", Ward: "ICU-201", RequiredDepartments: []string{"DEPT_ONCO"}},
		},
		Attendance: map[string][]string{
			"EXP_001": {"2026-04-20", "2026-04-21"},
			"EXP_002": {"2026-04-20", "2026-04-22"},
		},
	}

	data, err := json.Marshal(input)
	if err != nil {
		t.Fatalf("Failed to marshal ScheduleInput: %v", err)
	}

	var input2 ScheduleInput
	err = json.Unmarshal(data, &input2)
	if err != nil {
		t.Fatalf("Failed to unmarshal ScheduleInput: %v", err)
	}

	if len(input2.Departments) != len(input.Departments) {
		t.Errorf("Expected %d departments, got %d", len(input.Departments), len(input2.Departments))
	}
	if len(input2.Experts) != len(input.Experts) {
		t.Errorf("Expected %d experts, got %d", len(input.Experts), len(input2.Experts))
	}
	if len(input2.Attendance["EXP_001"]) != 2 {
		t.Errorf("Expected 2 attendance days for EXP_001, got %d", len(input2.Attendance["EXP_001"]))
	}
}

func TestScheduleOutputJSON(t *testing.T) {
	output := ScheduleOutput{
		Solutions: []Solution{
			{
				ID: "SOL_001",
				ScheduleSlots: []ScheduleSlot{
					{
						TimeSlot:         TimeSlot{Date: "2026-04-20", StartTime: "09:00", EndTime: "10:00"},
						Department:       Department{ID: "DEPT_ONCO", Name: "肿瘤科"},
						Expert:            Expert{ID: "EXP_001", Name: "张三"},
						Patient:           Patient{ID: "PAT_001", Name: "李四"},
						MDTApplicationID: "MDT_001",
						Duration:          60,
						Status:            "scheduled",
					},
				},
				Violations: 0,
				IsOptimal:  true,
			},
		},
		Unscheduled: []string{},
		Conflicts:   []ConflictInfo{},
		Statistics: ScheduleStats{
			TotalApplications: 1,
			ScheduledCount:    1,
			UnscheduledCount:  0,
			AvgDuration:       60.0,
			DepartmentCounts:  map[string]int{"DEPT_ONCO": 1},
			ExpertCounts:      map[string]int{"EXP_001": 1},
		},
	}

	data, err := json.Marshal(output)
	if err != nil {
		t.Fatalf("Failed to marshal ScheduleOutput: %v", err)
	}

	var output2 ScheduleOutput
	err = json.Unmarshal(data, &output2)
	if err != nil {
		t.Fatalf("Failed to unmarshal ScheduleOutput: %v", err)
	}

	if len(output2.Solutions) != 1 {
		t.Errorf("Expected 1 solution, got %d", len(output2.Solutions))
	}
	if output2.Statistics.TotalApplications != 1 {
		t.Errorf("Expected 1 total application, got %d", output2.Statistics.TotalApplications)
	}
	if output2.Solutions[0].Violations != 0 {
		t.Errorf("Expected 0 violations, got %d", output2.Solutions[0].Violations)
	}
}
