package scheduler

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/models"
)

// ScheduleLedger is the overall scheduling summary
type ScheduleLedger struct {
	TotalApplications int            `json:"total_applications"`
	ScheduledCount    int            `json:"scheduled_count"`
	UnscheduledCount  int            `json:"unscheduled_count"`
	ScheduledRate     float64        `json:"scheduled_rate"`
	AvgDuration       float64        `json:"avg_duration_minutes"`
	DepartmentDetails []DeptSummary  `json:"department_details"`
	ExpertDetails     []ExpertSummary `json:"expert_details"`
}

// DeptSummary summarizes consultations per department
type DeptSummary struct {
	DepartmentID   string `json:"department_id"`
	DepartmentName string `json:"department_name"`
	ConsultCount   int    `json:"consult_count"`
	TotalMinutes   int    `json:"total_minutes"`
}

// ExpertSummary summarizes consultations per expert
type ExpertSummary struct {
	ExpertID   string `json:"expert_id"`
	ExpertName string `json:"expert_name"`
	DeptName   string `json:"department_name"`
	ConsultCount int  `json:"consult_count"`
	TotalMinutes int  `json:"total_minutes"`
}

// DepartmentDetail is the detailed view per department
type DepartmentDetail struct {
	DepartmentID      string            `json:"department_id"`
	DepartmentName    string            `json:"department_name"`
	ScheduleSlots     []models.ScheduleSlot `json:"schedule_slots"`
	TotalConsults    int               `json:"total_consults"`
	TotalMinutes     int               `json:"total_minutes"`
	DateDistribution map[string]int     `json:"date_distribution"` // date -> count
}

// ExpertDetail is the detailed view per expert
type ExpertDetail struct {
	ExpertID   string                  `json:"expert_id"`
	ExpertName string                  `json:"expert_name"`
	Department string                  `json:"department"`
	ScheduleSlots []models.ScheduleSlot `json:"schedule_slots"`
	TotalConsults int                  `json:"total_consults"`
	TotalMinutes  int                  `json:"total_minutes"`
}

// ConflictReport summarizes constraint violations for unscheduled applications
type ConflictReport struct {
	ApplicationID    string   `json:"application_id"`
	PatientID        string   `json:"patient_id"`
	PatientName      string   `json:"patient_name"`
	RequestedDepts   []string `json:"requested_departments"`
	RequestedExperts []string `json:"requested_experts"`
	Urgency          int      `json:"urgency"`
	Reason           string   `json:"reason"`
	BlockingFactors  []string `json:"blocking_factors"`
}

// BuildScheduleLedger creates a summary ledger from schedule output
func BuildScheduleLedger(output *models.ScheduleOutput, input *models.ScheduleInput) *ScheduleLedger {
	ledger := &ScheduleLedger{
		TotalApplications: len(input.Applications),
		DepartmentDetails: make([]DeptSummary, 0),
		ExpertDetails:    make([]ExpertSummary, 0),
	}

	deptMap := make(map[string]*DeptSummary)
	expertMap := make(map[string]*ExpertSummary)

	var totalMinutes int

	for _, sol := range output.Solutions {
		for _, slot := range sol.ScheduleSlots {
			ledger.ScheduledCount++
			totalMinutes += slot.Duration

			// Department aggregation
			if _, ok := deptMap[slot.Department.ID]; !ok {
				deptMap[slot.Department.ID] = &DeptSummary{
					DepartmentID:   slot.Department.ID,
					DepartmentName: slot.Department.Name,
				}
			}
			deptMap[slot.Department.ID].ConsultCount++
			deptMap[slot.Department.ID].TotalMinutes += slot.Duration

			// Expert aggregation
			if _, ok := expertMap[slot.Expert.ID]; !ok {
				expertMap[slot.Expert.ID] = &ExpertSummary{
					ExpertID:   slot.Expert.ID,
					ExpertName: slot.Expert.Name,
					DeptName:   slot.Department.Name,
				}
			}
			expertMap[slot.Expert.ID].ConsultCount++
			expertMap[slot.Expert.ID].TotalMinutes += slot.Duration
		}
	}

	for _, d := range deptMap {
		ledger.DepartmentDetails = append(ledger.DepartmentDetails, *d)
	}
	sort.Slice(ledger.DepartmentDetails, func(i, j int) bool {
		return ledger.DepartmentDetails[i].ConsultCount > ledger.DepartmentDetails[j].ConsultCount
	})

	for _, e := range expertMap {
		ledger.ExpertDetails = append(ledger.ExpertDetails, *e)
	}
	sort.Slice(ledger.ExpertDetails, func(i, j int) bool {
		return ledger.ExpertDetails[i].ConsultCount > ledger.ExpertDetails[j].ConsultCount
	})

	ledger.UnscheduledCount = ledger.TotalApplications - ledger.ScheduledCount
	if ledger.TotalApplications > 0 {
		ledger.ScheduledRate = float64(ledger.ScheduledCount) / float64(ledger.TotalApplications) * 100
	}
	if ledger.ScheduledCount > 0 {
		ledger.AvgDuration = float64(totalMinutes) / float64(ledger.ScheduledCount)
	}

	return ledger
}

// BuildDepartmentDetail creates detailed view per department
func BuildDepartmentDetail(deptID string, deptName string, output *models.ScheduleOutput) *DepartmentDetail {
	detail := &DepartmentDetail{
		DepartmentID:      deptID,
		DepartmentName:    deptName,
		ScheduleSlots:     make([]models.ScheduleSlot, 0),
		DateDistribution: make(map[string]int),
	}

	for _, sol := range output.Solutions {
		for _, slot := range sol.ScheduleSlots {
			if slot.Department.ID == deptID {
				detail.ScheduleSlots = append(detail.ScheduleSlots, slot)
				detail.TotalConsults++
				detail.TotalMinutes += slot.Duration
				detail.DateDistribution[slot.TimeSlot.Date]++
			}
		}
	}

	sort.Slice(detail.ScheduleSlots, func(i, j int) bool {
		if detail.ScheduleSlots[i].TimeSlot.Date != detail.ScheduleSlots[j].TimeSlot.Date {
			return detail.ScheduleSlots[i].TimeSlot.Date < detail.ScheduleSlots[j].TimeSlot.Date
		}
		return detail.ScheduleSlots[i].TimeSlot.StartTime < detail.ScheduleSlots[j].TimeSlot.StartTime
	})

	return detail
}

// BuildExpertDetail creates detailed view per expert
func BuildExpertDetail(expID string, expName string, output *models.ScheduleOutput) *ExpertDetail {
	detail := &ExpertDetail{
		ExpertID:      expID,
		ExpertName:    expName,
		ScheduleSlots: make([]models.ScheduleSlot, 0),
	}

	for _, sol := range output.Solutions {
		for _, slot := range sol.ScheduleSlots {
			if slot.Expert.ID == expID {
				detail.ScheduleSlots = append(detail.ScheduleSlots, slot)
				detail.TotalConsults++
				detail.TotalMinutes += slot.Duration
				if detail.Department == "" {
					detail.Department = slot.Department.Name
				}
			}
		}
	}

	sort.Slice(detail.ScheduleSlots, func(i, j int) bool {
		if detail.ScheduleSlots[i].TimeSlot.Date != detail.ScheduleSlots[j].TimeSlot.Date {
			return detail.ScheduleSlots[i].TimeSlot.Date < detail.ScheduleSlots[j].TimeSlot.Date
		}
		return detail.ScheduleSlots[i].TimeSlot.StartTime < detail.ScheduleSlots[j].TimeSlot.StartTime
	})

	return detail
}

// BuildConflictReport creates conflict analysis for unscheduled applications
func BuildConflictReport(unscheduled []string, conflicts []models.ConflictInfo, input *models.ScheduleInput) []*ConflictReport {
	reports := make([]*ConflictReport, 0)

	conflictMap := make(map[string]*models.ConflictInfo)
	for i := range conflicts {
		conflictMap[conflicts[i].ApplicationID] = &conflicts[i]
	}

	for _, appID := range unscheduled {
		var app *models.MDTApplication
		for _, a := range input.Applications {
			if a.ID == appID {
				app = &a
				break
			}
		}
		if app == nil {
			continue
		}

		var patient models.Patient
		for _, p := range input.Patients {
			if p.ID == app.PatientID {
				patient = p
				break
			}
		}

		report := &ConflictReport{
			ApplicationID:    appID,
			PatientID:       app.PatientID,
			PatientName:     patient.Name,
			RequestedDepts:  app.RequestedDepartments,
			RequestedExperts: app.RequestedExperts,
			Urgency:         app.Urgency,
			BlockingFactors: make([]string, 0),
		}

		if ci, ok := conflictMap[appID]; ok {
			report.Reason = ci.Reason
			report.BlockingFactors = ci.BlockingDeps
		} else {
			report.Reason = "无法找到满足所有约束的调度方案"
		}

		reports = append(reports, report)
	}

	return reports
}

// ExportToCSV exports schedule slots to a CSV ledger file
func ExportToCSV(slots []models.ScheduleSlot, ledger *ScheduleLedger, outputPath string) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("创建CSV文件失败: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{
		"会诊ID",
		"患者ID",
		"患者姓名",
		"科室",
		"专家",
		"日期",
		"开始时间",
		"结束时间",
		"时长(分钟)",
		"状态",
	}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("写入CSV头失败: %w", err)
	}

	// Write data rows
	for _, slot := range slots {
		row := []string{
			slot.MDTApplicationID,
			slot.Patient.ID,
			slot.Patient.Name,
			slot.Department.Name,
			slot.Expert.Name,
			slot.TimeSlot.Date,
			slot.TimeSlot.StartTime,
			slot.TimeSlot.EndTime,
			fmt.Sprintf("%d", slot.Duration),
			slot.Status,
		}
		if err := writer.Write(row); err != nil {
			return fmt.Errorf("写入CSV行失败: %w", err)
		}
	}

	// Write summary section
	if err := writer.Write([]string{}); err != nil {
		return err
	}
	if err := writer.Write([]string{"===== 台账汇总 ====="}); err != nil {
		return err
	}
	if err := writer.Write([]string{"总申请数", fmt.Sprintf("%d", ledger.TotalApplications)}); err != nil {
		return err
	}
	if err := writer.Write([]string{"已安排数", fmt.Sprintf("%d", ledger.ScheduledCount)}); err != nil {
		return err
	}
	if err := writer.Write([]string{"未安排数", fmt.Sprintf("%d", ledger.UnscheduledCount)}); err != nil {
		return err
	}
	if err := writer.Write([]string{"完成率", fmt.Sprintf("%.1f%%", ledger.ScheduledRate)}); err != nil {
		return err
	}
	if err := writer.Write([]string{"平均时长(分钟)", fmt.Sprintf("%.1f", ledger.AvgDuration)}); err != nil {
		return err
	}

	// Write department summary
	if err := writer.Write([]string{}); err != nil {
		return err
	}
	if err := writer.Write([]string{"===== 科室会诊统计 ====="}); err != nil {
		return err
	}
	if err := writer.Write([]string{"科室", "会诊数", "总时长(分钟)"}); err != nil {
		return err
	}
	for _, d := range ledger.DepartmentDetails {
		if err := writer.Write([]string{d.DepartmentName, fmt.Sprintf("%d", d.ConsultCount), fmt.Sprintf("%d", d.TotalMinutes)}); err != nil {
			return err
		}
	}

	// Write expert summary
	if err := writer.Write([]string{}); err != nil {
		return err
	}
	if err := writer.Write([]string{"===== 专家会诊统计 ====="}); err != nil {
		return err
	}
	if err := writer.Write([]string{"专家", "科室", "会诊数", "总时长(分钟)"}); err != nil {
		return err
	}
	for _, e := range ledger.ExpertDetails {
		if err := writer.Write([]string{e.ExpertName, e.DeptName, fmt.Sprintf("%d", e.ConsultCount), fmt.Sprintf("%d", e.TotalMinutes)}); err != nil {
			return err
		}
	}

	return nil
}

// ExportConflictCSV exports conflict report to a CSV file
func ExportConflictCSV(reports []*ConflictReport, outputPath string) error {
	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("创建CSV文件失败: %w", err)
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	// Write header
	header := []string{
		"申请ID",
		"患者ID",
		"患者姓名",
		"请求科室",
		"请求专家",
		"优先级",
		"冲突原因",
		"阻塞因素",
	}
	if err := writer.Write(header); err != nil {
		return fmt.Errorf("写入CSV头失败: %w", err)
	}

	// Write data rows
	for _, r := range reports {
		row := []string{
			r.ApplicationID,
			r.PatientID,
			r.PatientName,
			strings.Join(r.RequestedDepts, "; "),
			strings.Join(r.RequestedExperts, "; "),
			urgencyLabel(r.Urgency),
			r.Reason,
			strings.Join(r.BlockingFactors, "; "),
		}
		if err := writer.Write(row); err != nil {
			return fmt.Errorf("写入CSV行失败: %w", err)
		}
	}

	return nil
}

func urgencyLabel(u int) string {
	switch u {
	case 1:
		return "低"
	case 2:
		return "普通"
	case 3:
		return "紧急"
	default:
		return "未知"
	}
}

// ExportToJSON exports ledger data to JSON
func ExportToJSON(ledger *ScheduleLedger, outputPath string) error {
	data, err := json.MarshalIndent(ledger, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化JSON失败: %w", err)
	}
	return os.WriteFile(outputPath, data, 0644)
}