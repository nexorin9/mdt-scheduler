package gantt

import (
	"os"
	"testing"

	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/models"
)

func TestGenerateGanttHTML(t *testing.T) {
	// Create sample data
	depts := []models.Department{
		{ID: "DEPT_ONCO", Name: "肿瘤科"},
		{ID: "DEPT_CARD", Name: "心内科"},
	}

	experts := []models.Expert{
		{ID: "EXP_001", Name: "张肿瘤"},
		{ID: "EXP_002", Name: "李心脏"},
	}

	slots := []models.ScheduleSlot{
		{
			TimeSlot: models.TimeSlot{
				Date:      "2026-04-20",
				StartTime: "09:00",
				EndTime:   "09:30",
			},
			Department: depts[0],
			Expert:     experts[0],
			Patient:    models.Patient{ID: "P1", Name: "患者甲", Ward: "肿瘤科病房"},
			Duration:   30,
			Status:     "scheduled",
		},
		{
			TimeSlot: models.TimeSlot{
				Date:      "2026-04-20",
				StartTime: "10:00",
				EndTime:   "10:30",
			},
			Department: depts[1],
			Expert:     experts[1],
			Patient:    models.Patient{ID: "P2", Name: "患者乙", Ward: "心内科病房"},
			Duration:   30,
			Status:     "scheduled",
		},
	}

	config := &GanttConfig{
		Title:       "MDT排程测试",
		TimeRange:   "2026-04-20 至 2026-04-25",
		Departments: depts,
		Experts:     experts,
	}

	html, err := GenerateGanttHTML(slots, config)
	if err != nil {
		t.Fatalf("GenerateGanttHTML failed: %v", err)
	}

	if html == "" {
		t.Fatal("Generated HTML is empty")
	}

	// Check for key elements
	if !contains(html, "MDT多学科会诊排程表") {
		t.Error("Missing title in HTML")
	}
	if !contains(html, "肿瘤科") {
		t.Error("Missing department name in HTML")
	}
	if !contains(html, "患者甲") {
		t.Error("Missing patient name in HTML")
	}
}

func TestGenerateGanttHTMLEmpty(t *testing.T) {
	config := &GanttConfig{
		Title: "空排程测试",
	}

	html, err := GenerateGanttHTML(nil, config)
	if err != nil {
		t.Fatalf("GenerateGanttHTML failed: %v", err)
	}
	if html == "" {
		t.Fatal("Generated HTML is empty for nil slots")
	}

	if !contains(html, "暂无排程数据") {
		t.Error("Missing empty state message")
	}
}

func TestExportToCSV(t *testing.T) {
	slots := []models.ScheduleSlot{
		{
			TimeSlot: models.TimeSlot{
				Date:      "2026-04-20",
				StartTime: "09:00",
				EndTime:   "09:30",
			},
			Department: models.Department{ID: "DEPT_ONCO", Name: "肿瘤科"},
			Expert:     models.Expert{ID: "EXP_001", Name: "张肿瘤"},
			Patient:    models.Patient{ID: "P1", Name: "患者甲", Ward: "肿瘤科病房"},
			Duration:   30,
			Status:     "scheduled",
		},
		{
			TimeSlot: models.TimeSlot{
				Date:      "2026-04-20",
				StartTime: "10:00",
				EndTime:   "10:30",
			},
			Department: models.Department{ID: "DEPT_CARD", Name: "心内科"},
			Expert:     models.Expert{ID: "EXP_002", Name: "李心脏"},
			Patient:    models.Patient{ID: "P2", Name: "患者乙", Ward: "心内科病房"},
			Duration:   30,
			Status:     "scheduled",
		},
	}

	csv, err := ExportToCSV(slots)
	if err != nil {
		t.Fatalf("ExportToCSV failed: %v", err)
	}

	if !contains(csv, "日期,开始时间,结束时间") {
		t.Error("Missing CSV header")
	}
	if !contains(csv, "患者甲") {
		t.Error("Missing patient name in CSV")
	}
	if !contains(csv, "肿瘤科") {
		t.Error("Missing department name in CSV")
	}
}

func TestCollectDateSlots(t *testing.T) {
	slots := []models.ScheduleSlot{
		{TimeSlot: models.TimeSlot{Date: "2026-04-20", StartTime: "09:00"}},
		{TimeSlot: models.TimeSlot{Date: "2026-04-20", StartTime: "10:00"}},
		{TimeSlot: models.TimeSlot{Date: "2026-04-21", StartTime: "09:00"}},
	}

	dateSlots := collectDateSlots(slots)

	if len(dateSlots) != 2 {
		t.Errorf("Expected 2 dates, got %d", len(dateSlots))
	}

	if len(dateSlots["2026-04-20"]) != 2 {
		t.Errorf("Expected 2 time slots for 2026-04-20, got %d", len(dateSlots["2026-04-20"]))
	}
}

func TestBuildTimeSlots(t *testing.T) {
	slots := buildTimeSlots("08:00", "12:00", 30)

	if len(slots) != 8 {
		t.Errorf("Expected 8 time slots, got %d", len(slots))
	}

	if slots[0] != "08:00" {
		t.Errorf("Expected first slot to be 08:00, got %s", slots[0])
	}
	if slots[7] != "11:30" {
		t.Errorf("Expected last slot to be 11:30, got %s", slots[7])
	}
}

func TestFindSlotAt(t *testing.T) {
	depts := []models.Department{{ID: "DEPT_ONCO", Name: "肿瘤科"}}
	slots := []models.ScheduleSlot{
		{TimeSlot: models.TimeSlot{Date: "2026-04-20", StartTime: "09:00"}, Department: depts[0]},
	}

	found := findSlotAt(slots, "2026-04-20", "09:00", "DEPT_ONCO")
	if found == nil {
		t.Error("Expected to find slot")
	}

	notFound := findSlotAt(slots, "2026-04-20", "10:00", "DEPT_ONCO")
	if notFound != nil {
		t.Error("Should not find slot for different time")
	}
}

func TestFormatDateHeader(t *testing.T) {
	result := formatDateHeader("2026-04-20")
	if result != "04月20日" {
		t.Errorf("Expected '04月20日', got '%s'", result)
	}
}

func TestCalculateEndTime(t *testing.T) {
	result := calculateEndTime("09:00", 30)
	if result != "09:30" {
		t.Errorf("Expected '09:30', got '%s'", result)
	}

	result = calculateEndTime("09:45", 30)
	if result != "10:15" {
		t.Errorf("Expected '10:15', got '%s'", result)
	}
}

func TestGanttHTMLFile(t *testing.T) {
	// Test that generated HTML can be written to file
	depts := []models.Department{{ID: "DEPT_ONCO", Name: "肿瘤科"}}
	experts := []models.Expert{{ID: "EXP_001", Name: "张肿瘤"}}

	config := &GanttConfig{
		Title:       "文件测试",
		TimeRange:   "2026-04-20",
		Departments: depts,
		Experts:     experts,
	}

	html, err := GenerateGanttHTML(nil, config)
	if err != nil {
		t.Fatalf("GenerateGanttHTML failed: %v", err)
	}

	// Write to temp file
	tmpfile, err := os.CreateTemp("", "gantt_test_*.html")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.WriteString(html); err != nil {
		t.Fatalf("Failed to write HTML: %v", err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatalf("Failed to close file: %v", err)
	}

	// Verify file exists and has content
	data, err := os.ReadFile(tmpfile.Name())
	if err != nil {
		t.Fatalf("Failed to read file: %v", err)
	}
	if len(data) == 0 {
		t.Error("Written file is empty")
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}