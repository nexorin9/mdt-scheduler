package scheduler

import (
	"os"
	"testing"

	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/models"
)

func TestBuildScheduleLedger(t *testing.T) {
	output := &models.ScheduleOutput{
		Solutions: []models.Solution{
			{
				ID: "solution_1",
				ScheduleSlots: []models.ScheduleSlot{
					{
						TimeSlot: models.TimeSlot{Date: "2026-04-20", StartTime: "09:00", EndTime: "09:30"},
						Department: models.Department{ID: "DEPT_ONCO", Name: "肿瘤科"},
						Expert:     models.Expert{ID: "EXP_001", Name: "张医生"},
						Patient:    models.Patient{ID: "PAT_001", Name: "患者A"},
						Duration:   30,
						Status:     "scheduled",
					},
					{
						TimeSlot: models.TimeSlot{Date: "2026-04-20", StartTime: "10:00", EndTime: "10:30"},
						Department: models.Department{ID: "DEPT_CARD", Name: "心内科"},
						Expert:     models.Expert{ID: "EXP_002", Name: "李医生"},
						Patient:    models.Patient{ID: "PAT_002", Name: "患者B"},
						Duration:   30,
						Status:     "scheduled",
					},
				},
				Violations: 0,
				IsOptimal:  true,
			},
		},
	}

	input := &models.ScheduleInput{
		Applications: []models.MDTApplication{
			{ID: "APP_001", PatientID: "PAT_001"},
			{ID: "APP_002", PatientID: "PAT_002"},
			{ID: "APP_003", PatientID: "PAT_003"},
		},
	}

	ledger := BuildScheduleLedger(output, input)

	if ledger.TotalApplications != 3 {
		t.Errorf("expected TotalApplications=3, got %d", ledger.TotalApplications)
	}
	if ledger.ScheduledCount != 2 {
		t.Errorf("expected ScheduledCount=2, got %d", ledger.ScheduledCount)
	}
	if ledger.UnscheduledCount != 1 {
		t.Errorf("expected UnscheduledCount=1, got %d", ledger.UnscheduledCount)
	}
	if ledger.ScheduledRate != 66.66666666666666 {
		t.Errorf("expected ScheduledRate=66.67, got %.2f", ledger.ScheduledRate)
	}
	if len(ledger.DepartmentDetails) != 2 {
		t.Errorf("expected 2 department details, got %d", len(ledger.DepartmentDetails))
	}
	if len(ledger.ExpertDetails) != 2 {
		t.Errorf("expected 2 expert details, got %d", len(ledger.ExpertDetails))
	}
}

func TestExportToCSV(t *testing.T) {
	slots := []models.ScheduleSlot{
		{
			TimeSlot: models.TimeSlot{Date: "2026-04-20", StartTime: "09:00", EndTime: "09:30"},
			Department: models.Department{ID: "DEPT_ONCO", Name: "肿瘤科"},
			Expert:     models.Expert{ID: "EXP_001", Name: "张医生"},
			Patient:    models.Patient{ID: "PAT_001", Name: "患者A"},
			MDTApplicationID: "APP_001",
			Duration:   30,
			Status:     "scheduled",
		},
	}

	ledger := &ScheduleLedger{
		TotalApplications: 1,
		ScheduledCount:    1,
		UnscheduledCount:  0,
		ScheduledRate:     100.0,
		AvgDuration:       30.0,
		DepartmentDetails: []DeptSummary{
			{DepartmentID: "DEPT_ONCO", DepartmentName: "肿瘤科", ConsultCount: 1, TotalMinutes: 30},
		},
		ExpertDetails: []ExpertSummary{
			{ExpertID: "EXP_001", ExpertName: "张医生", DeptName: "肿瘤科", ConsultCount: 1, TotalMinutes: 30},
		},
	}

	tmpFile, err := os.CreateTemp("", "test-ledger-*.csv")
	if err != nil {
		t.Fatalf("create temp file failed: %v", err)
	}
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	err = ExportToCSV(slots, ledger, tmpFile.Name())
	if err != nil {
		t.Errorf("ExportToCSV failed: %v", err)
	}

	// Verify file content
	data, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		t.Errorf("read CSV file failed: %v", err)
	}
	content := string(data)
	if len(content) == 0 {
		t.Error("CSV file is empty")
	}
}

func TestBuildConflictReport(t *testing.T) {
	output := &models.ScheduleOutput{
		Conflicts: []models.ConflictInfo{
			{
				ApplicationID: "APP_003",
				Reason:       "阻塞原因: CT检查未完成",
				BlockingDeps: []string{"CT检查未完成"},
			},
		},
	}

	input := &models.ScheduleInput{
		Applications: []models.MDTApplication{
			{ID: "APP_001", PatientID: "PAT_001", RequestedDepartments: []string{"DEPT_ONCO"}},
			{ID: "APP_003", PatientID: "PAT_003", RequestedDepartments: []string{"DEPT_ONCO"}, Urgency: 3},
		},
		Patients: []models.Patient{
			{ID: "PAT_001", Name: "患者A"},
			{ID: "PAT_003", Name: "患者C"},
		},
	}

	unscheduled := []string{"APP_003"}
	reports := BuildConflictReport(unscheduled, output.Conflicts, input)

	if len(reports) != 1 {
		t.Errorf("expected 1 report, got %d", len(reports))
	}
	if reports[0].ApplicationID != "APP_003" {
		t.Errorf("expected APP_003, got %s", reports[0].ApplicationID)
	}
	if reports[0].PatientName != "患者C" {
		t.Errorf("expected 患者C, got %s", reports[0].PatientName)
	}
	if reports[0].Urgency != 3 {
		t.Errorf("expected urgency=3, got %d", reports[0].Urgency)
	}
}

func TestExportConflictCSV(t *testing.T) {
	reports := []*ConflictReport{
		{
			ApplicationID:    "APP_003",
			PatientID:       "PAT_003",
			PatientName:     "患者C",
			RequestedDepts:  []string{"DEPT_ONCO"},
			RequestedExperts: []string{"EXP_001"},
			Urgency:         3,
			Reason:          "CT检查未完成",
			BlockingFactors: []string{"CT检查未完成"},
		},
	}

	tmpFile, err := os.CreateTemp("", "test-conflict-*.csv")
	if err != nil {
		t.Fatalf("create temp file failed: %v", err)
	}
	tmpFile.Close()
	defer os.Remove(tmpFile.Name())

	err = ExportConflictCSV(reports, tmpFile.Name())
	if err != nil {
		t.Errorf("ExportConflictCSV failed: %v", err)
	}

	data, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		t.Errorf("read CSV file failed: %v", err)
	}
	content := string(data)
	if len(content) == 0 {
		t.Error("CSV file is empty")
	}
}

func TestUrgencyLabel(t *testing.T) {
	tests := []struct {
		urgency int
		want    string
	}{
		{1, "低"},
		{2, "普通"},
		{3, "紧急"},
		{0, "未知"},
		{99, "未知"},
	}

	for _, tt := range tests {
		got := urgencyLabel(tt.urgency)
		if got != tt.want {
			t.Errorf("urgencyLabel(%d) = %q, want %q", tt.urgency, got, tt.want)
		}
	}
}

func TestBuildDepartmentDetail(t *testing.T) {
	output := &models.ScheduleOutput{
		Solutions: []models.Solution{
			{
				ScheduleSlots: []models.ScheduleSlot{
					{
						TimeSlot: models.TimeSlot{Date: "2026-04-20", StartTime: "09:00", EndTime: "09:30"},
						Department: models.Department{ID: "DEPT_ONCO", Name: "肿瘤科"},
						Expert:     models.Expert{ID: "EXP_001", Name: "张医生"},
						Patient:    models.Patient{ID: "PAT_001", Name: "患者A"},
						Duration:   30,
						Status:     "scheduled",
					},
					{
						TimeSlot: models.TimeSlot{Date: "2026-04-21", StartTime: "10:00", EndTime: "10:30"},
						Department: models.Department{ID: "DEPT_ONCO", Name: "肿瘤科"},
						Expert:     models.Expert{ID: "EXP_001", Name: "张医生"},
						Patient:    models.Patient{ID: "PAT_002", Name: "患者B"},
						Duration:   30,
						Status:     "scheduled",
					},
				},
			},
		},
	}

	detail := BuildDepartmentDetail("DEPT_ONCO", "肿瘤科", output)

	if detail.TotalConsults != 2 {
		t.Errorf("expected TotalConsults=2, got %d", detail.TotalConsults)
	}
	if detail.TotalMinutes != 60 {
		t.Errorf("expected TotalMinutes=60, got %d", detail.TotalMinutes)
	}
	if detail.DateDistribution["2026-04-20"] != 1 {
		t.Errorf("expected 2026-04-20 count=1, got %d", detail.DateDistribution["2026-04-20"])
	}
	if len(detail.ScheduleSlots) != 2 {
		t.Errorf("expected 2 schedule slots, got %d", len(detail.ScheduleSlots))
	}
}

func TestBuildExpertDetail(t *testing.T) {
	output := &models.ScheduleOutput{
		Solutions: []models.Solution{
			{
				ScheduleSlots: []models.ScheduleSlot{
					{
						TimeSlot: models.TimeSlot{Date: "2026-04-20", StartTime: "09:00", EndTime: "09:30"},
						Department: models.Department{ID: "DEPT_ONCO", Name: "肿瘤科"},
						Expert:     models.Expert{ID: "EXP_001", Name: "张医生"},
						Patient:    models.Patient{ID: "PAT_001", Name: "患者A"},
						Duration:   30,
						Status:     "scheduled",
					},
				},
			},
		},
	}

	detail := BuildExpertDetail("EXP_001", "张医生", output)

	if detail.TotalConsults != 1 {
		t.Errorf("expected TotalConsults=1, got %d", detail.TotalConsults)
	}
	if detail.Department != "肿瘤科" {
		t.Errorf("expected Department=肿瘤科, got %s", detail.Department)
	}
}