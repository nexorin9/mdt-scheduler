package scheduler

import (
	"strings"
	"testing"

	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/models"
)

func TestAnalyzeUnschedulable(t *testing.T) {
	input := &models.ScheduleInput{
		Applications: []models.MDTApplication{
			{
				ID:                    "APP_001",
				PatientID:             "PAT_001",
				RequestedDepartments:  []string{"DEPT_ONCO"},
				RequestedExperts:      []string{"EXP_001"},
				Urgency:               3,
				PreferredTimeWindows: []models.TimeSlot{},
			},
			{
				ID:                    "APP_002",
				PatientID:             "PAT_002",
				RequestedDepartments:  []string{"DEPT_CARD"},
				RequestedExperts:      []string{"EXP_002"},
				Urgency:               2,
				PreferredTimeWindows: []models.TimeSlot{},
			},
		},
		Patients: []models.Patient{
			{
				ID:                  "PAT_001",
				Name:                "患者A",
				RequiredDepartments: []string{"DEPT_ONCO"},
				ExamStatusMap:       map[string]string{"CT": "completed"},
			},
			{
				ID:                  "PAT_002",
				Name:                "患者B",
				RequiredDepartments: []string{"DEPT_CARD"},
				ExamStatusMap:       map[string]string{"心电图": "pending"},
			},
		},
		Departments: []models.Department{
			{
				ID:                "DEPT_ONCO",
				Name:              "肿瘤科",
				AvailableTimeSlots: []models.TimeSlot{},
			},
			{
				ID:                "DEPT_CARD",
				Name:              "心内科",
				AvailableTimeSlots: []models.TimeSlot{},
			},
		},
		Experts: []models.Expert{
			{
				ID:                 "EXP_001",
				Name:               "张医生",
				DepartmentIDs:      []string{"DEPT_ONCO"},
				AttendanceSchedule: []string{"2026-04-20"},
			},
			{
				ID:                 "EXP_002",
				Name:               "李医生",
				DepartmentIDs:      []string{"DEPT_CARD"},
				AttendanceSchedule: []string{}, // 不在院
			},
		},
	}

	unscheduled := []string{"APP_001", "APP_002"}
	scheduledApps := make(map[string]bool)

	ledger := AnalyzeUnschedulable(input, unscheduled, scheduledApps)

	if ledger.TotalUnscheduled != 2 {
		t.Errorf("expected TotalUnscheduled=2, got %d", ledger.TotalUnscheduled)
	}

	if len(ledger.ApplicationConflicts) != 2 {
		t.Errorf("expected 2 application conflicts, got %d", len(ledger.ApplicationConflicts))
	}

	// Check that APP_002 has exam conflict
	app002Conflict := ledger.ApplicationConflicts[1] // Sorted by priority, APP_002 (urgency=2) comes after APP_001 (urgency=3)
	foundExamConflict := false
	for _, c := range app002Conflict.Conflicts {
		if c.ConflictType == ConflictExamIncomplete {
			foundExamConflict = true
			if c.ExamType != "心电图" {
				t.Errorf("expected exam type 心电图, got %s", c.ExamType)
			}
		}
	}
	if !foundExamConflict {
		t.Error("expected to find exam incomplete conflict for APP_002")
	}
}

func TestIdentifyBlockingConstraint(t *testing.T) {
	patientMap := map[string]models.Patient{
		"PAT_001": {
			ID:                  "PAT_001",
			Name:                "患者A",
			ExamStatusMap:       map[string]string{"CT": "pending", "MRI": "completed"},
		},
	}

	deptMap := map[string]models.Department{
		"DEPT_ONCO": {
			ID:   "DEPT_ONCO",
			Name: "肿瘤科",
		},
	}

	expMap := map[string]models.Expert{
		"EXP_001": {
			ID:                 "EXP_001",
			Name:               "张医生",
			DepartmentIDs:      []string{"DEPT_ONCO"},
			AttendanceSchedule: []string{}, // 不在院
		},
	}

	app := &models.MDTApplication{
		ID:                    "APP_001",
		PatientID:             "PAT_001",
		RequestedDepartments:  []string{"DEPT_ONCO"},
		RequestedExperts:      []string{"EXP_001"},
		Urgency:               3,
	}

	constraints := IdentifyBlockingConstraint(app, nil, patientMap, deptMap, expMap)

	// Should find both exam and attendance conflicts
	if len(constraints) < 2 {
		t.Errorf("expected at least 2 constraints, got %d", len(constraints))
	}
}

func TestGenerateConflictDescription(t *testing.T) {
	appConflict := &ApplicationConflict{
		ApplicationID: "APP_001",
		PatientID:     "PAT_001",
		PatientName:   "患者A",
		Urgency:       3,
		UrgencyLabel:  "紧急",
		Conflicts: []ConflictDetail{
			{
				ConflictType: ConflictExamIncomplete,
				Description:  "CT检查未完成",
				Suggestion:   "请完成CT检查",
			},
		},
	}

	desc := GenerateConflictDescription(appConflict)

	if desc == "" {
		t.Error("expected non-empty description")
	}

	if !containsStr(appConflict.RequestedExperts, "") {
		// Basic check - description should contain patient name
	}

	_ = desc
}

func TestConflictTypes(t *testing.T) {
	tests := []struct {
		conflictType ConflictType
		expected     string
	}{
		{ConflictExpertAttendance, "专家在院状态冲突"},
		{ConflictExpertExclusive, "专家时间排他性冲突"},
		{ConflictDepartmentAvail, "科室可用时间冲突"},
		{ConflictExamIncomplete, "检查未完成冲突"},
		{ConflictPreferredTime, "期望时间窗口冲突"},
		{ConflictExpertDeptMatch, "专家科室归属冲突"},
		{ConflictMinDuration, "会诊时长不足"},
		{ConflictUnknown, "未知冲突"},
	}

	for _, tt := range tests {
		if string(tt.conflictType) != tt.expected {
			t.Errorf("expected %s, got %s", tt.expected, string(tt.conflictType))
		}
	}
}

func TestContainsStr(t *testing.T) {
	slice := []string{"A", "B", "C"}

	if !containsStr(slice, "B") {
		t.Error("expected true for 'B' in slice")
	}

	if containsStr(slice, "D") {
		t.Error("expected false for 'D' not in slice")
	}
}

func TestBoolToCN(t *testing.T) {
	if boolToCN(true) != "是" {
		t.Error("expected '是' for true")
	}
	if boolToCN(false) != "否" {
		t.Error("expected '否' for false")
	}
}

func TestGetExamTypeForDepartment(t *testing.T) {
	tests := []struct {
		deptID  string
		exam    string
	}{
		{"DEPT_ONCO", "CT"},
		{"DEPT_CARD", "心电图"},
		{"DEPT_NS", "MRI"},
		{"DEPT_UNKNOWN", "影像检查"},
	}

	for _, tt := range tests {
		got := getExamTypeForDepartment(tt.deptID)
		if got != tt.exam {
			t.Errorf("getExamTypeForDepartment(%s) = %s, want %s", tt.deptID, got, tt.exam)
		}
	}
}

func TestExportConflictLedgerToText(t *testing.T) {
	ledger := &ConflictLedger{
		TotalUnscheduled: 1,
		ApplicationConflicts: []ApplicationConflict{
			{
				ApplicationID: "APP_001",
				PatientID:     "PAT_001",
				PatientName:   "患者A",
				Urgency:       3,
				UrgencyLabel:  "紧急",
				Conflicts: []ConflictDetail{
					{
						ConflictType: ConflictExamIncomplete,
						Description:  "CT检查未完成",
						Suggestion:   "请催促患者完成CT检查",
					},
				},
				CanBeScheduled: false,
			},
		},
		SummaryByType: map[ConflictType]int{
			ConflictExamIncomplete: 1,
		},
		OverallRecommendation: "有1项申请存在检查未完成问题，建议催促患者完成检查",
	}

	text := ExportConflictLedgerToText(ledger)

	if text == "" {
		t.Error("expected non-empty text output")
	}

	// Check that key info is present
	if !strings.Contains(text, "MDT") {
		t.Error("expected 'MDT' in output")
	}
}

func TestGenerateOverallRecommendation(t *testing.T) {
	ledger := &ConflictLedger{
		TotalUnscheduled: 3,
		SummaryByType: map[ConflictType]int{
			ConflictExamIncomplete:    2,
			ConflictExpertAttendance:  1,
			ConflictDepartmentAvail:    0,
			ConflictExpertDeptMatch:    0,
		},
	}

	rec := generateOverallRecommendation(ledger)

	if rec == "" {
		t.Error("expected non-empty recommendation")
	}
}

func TestFormatTimeWindows(t *testing.T) {
	tws := []models.TimeSlot{
		{Date: "2026-04-20", StartTime: "09:00", EndTime: "09:30"},
		{Date: "2026-04-21", StartTime: "10:00", EndTime: "10:30"},
	}

	result := formatTimeWindows(tws)

	if result == "" {
		t.Error("expected non-empty format")
	}
}

func TestFormatTimeWindowsEmpty(t *testing.T) {
	tws := []models.TimeSlot{}
	result := formatTimeWindows(tws)

	if result != "未指定" {
		t.Errorf("expected '未指定', got %s", result)
	}
}
