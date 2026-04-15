package scheduler

import (
	"fmt"
	"sort"
	"strings"

	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/models"
)

// ConflictType represents the category of conflict
type ConflictType string

const (
	ConflictExpertAttendance   ConflictType = "专家在院状态冲突"
	ConflictExpertExclusive    ConflictType = "专家时间排他性冲突"
	ConflictDepartmentAvail    ConflictType = "科室可用时间冲突"
	ConflictExamIncomplete     ConflictType = "检查未完成冲突"
	ConflictPreferredTime      ConflictType = "期望时间窗口冲突"
	ConflictExpertDeptMatch    ConflictType = "专家科室归属冲突"
	ConflictMinDuration        ConflictType = "会诊时长不足"
	ConflictUnknown            ConflictType = "未知冲突"
)

// ConflictDetail represents a single conflict detail
type ConflictDetail struct {
	ConflictType    ConflictType `json:"conflict_type"`
	Description     string       `json:"description"`
	DepartmentID    string       `json:"department_id,omitempty"`
	DepartmentName  string       `json:"department_name,omitempty"`
	ExpertID        string       `json:"expert_id,omitempty"`
	ExpertName      string       `json:"expert_name,omitempty"`
	ExamType        string       `json:"exam_type,omitempty"`
	Date            string       `json:"date,omitempty"`
	TimeSlot        string       `json:"time_slot,omitempty"`
	Suggestion      string       `json:"suggestion"`
}

// ConflictLedger contains the complete conflict analysis for unscheduled applications
type ConflictLedger struct {
	TotalUnscheduled     int                  `json:"total_unscheduled"`
	ApplicationConflicts []ApplicationConflict `json:"application_conflicts"`
	SummaryByType        map[ConflictType]int  `json:"summary_by_type"`
	OverallRecommendation string               `json:"overall_recommendation"`
}

// ApplicationConflict contains detailed conflict analysis for one application
type ApplicationConflict struct {
	ApplicationID    string           `json:"application_id"`
	PatientID       string           `json:"patient_id"`
	PatientName     string           `json:"patient_name"`
	Urgency         int              `json:"urgency"`
	UrgencyLabel    string           `json:"urgency_label"`
	RequestedDepts  []string         `json:"requested_departments"`
	RequestedExperts []string        `json:"requested_experts"`
	Conflicts       []ConflictDetail `json:"conflicts"`
	CanBeScheduled  bool             `json:"can_be_scheduled"`
	PriorityScore   int              `json:"priority_score"` // Lower = more urgent to resolve
}

// AnalyzeUnschedulable performs comprehensive conflict analysis for unscheduled applications
func AnalyzeUnschedulable(input *models.ScheduleInput, unscheduled []string, scheduledApps map[string]bool) *ConflictLedger {
	ledger := &ConflictLedger{
		TotalUnscheduled:    len(unscheduled),
		ApplicationConflicts: make([]ApplicationConflict, 0),
		SummaryByType:      make(map[ConflictType]int),
	}

	// Build lookup maps
	patientMap := make(map[string]models.Patient)
	for _, p := range input.Patients {
		patientMap[p.ID] = p
	}

	deptMap := make(map[string]models.Department)
	for _, d := range input.Departments {
		deptMap[d.ID] = d
	}

	expMap := make(map[string]models.Expert)
	for _, e := range input.Experts {
		expMap[e.ID] = e
	}

	// Analyze each unscheduled application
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

		patient, _ := patientMap[app.PatientID]
		appConflict := ApplicationConflict{
			ApplicationID:    appID,
			PatientID:       app.PatientID,
			PatientName:     patient.Name,
			Urgency:         app.Urgency,
			UrgencyLabel:    urgencyLabel(app.Urgency),
			RequestedDepts:  app.RequestedDepartments,
			RequestedExperts: app.RequestedExperts,
			Conflicts:       make([]ConflictDetail, 0),
			CanBeScheduled:  true,
			PriorityScore:   100 - app.Urgency*10, // Lower is more urgent
		}

		// Analyze each constraint type
		conflicts := identifyBlockingConstraints(app, input, patientMap, deptMap, expMap, scheduledApps)
		appConflict.Conflicts = conflicts

		for _, c := range conflicts {
			ledger.SummaryByType[c.ConflictType]++
			if c.ConflictType == ConflictExamIncomplete || c.ConflictType == ConflictExpertAttendance {
				appConflict.PriorityScore += 5
			}
		}

		if len(conflicts) > 0 {
			appConflict.CanBeScheduled = false
		}

		ledger.ApplicationConflicts = append(ledger.ApplicationConflicts, appConflict)
	}

	// Sort by priority score (lower = more urgent)
	sort.Slice(ledger.ApplicationConflicts, func(i, j int) bool {
		return ledger.ApplicationConflicts[i].PriorityScore < ledger.ApplicationConflicts[j].PriorityScore
	})

	// Generate overall recommendation
	ledger.OverallRecommendation = generateOverallRecommendation(ledger)

	return ledger
}

// IdentifyBlockingConstraint identifies which specific constraint is blocking an application
func IdentifyBlockingConstraint(app *models.MDTApplication, input *models.ScheduleInput, patientMap map[string]models.Patient, deptMap map[string]models.Department, expMap map[string]models.Expert) []ConflictDetail {
	var blockingConstraints []ConflictDetail

	patient, _ := patientMap[app.PatientID]

	// 1. Check exam completion
	for _, deptID := range app.RequestedDepartments {
		examType := getExamTypeForDepartment(deptID)
		if examType != "" {
			status := patient.ExamStatusMap[examType]
			if status != "completed" {
				blockingConstraints = append(blockingConstraints, ConflictDetail{
					ConflictType:   ConflictExamIncomplete,
					Description:    fmt.Sprintf("患者 %s（%s）的「%s」检查尚未完成，当前状态：%s", patient.Name, patient.ID, examType, status),
					DepartmentID:   deptID,
					ExamType:       examType,
					Suggestion:     "建议催促患者完成相关检查，或调整会诊科室范围",
				})
			}
		}
	}

	// 2. Check expert attendance
	for _, expID := range app.RequestedExperts {
		expert, _ := expMap[expID]
		isAvailable := false
		for _, date := range expert.AttendanceSchedule {
			if isDateInRange(date, getAvailableDatesForApp(app)) {
				isAvailable = true
				break
			}
		}
		if !isAvailable && len(expert.AttendanceSchedule) > 0 {
			blockingConstraints = append(blockingConstraints, ConflictDetail{
				ConflictType:   ConflictExpertAttendance,
				Description:    fmt.Sprintf("请求的专家 %s（%s）在期望时间内不在院，专家在院日期：%s", expert.Name, expert.ID, strings.Join(expert.AttendanceSchedule, ", ")),
				ExpertID:       expID,
				ExpertName:     expert.Name,
				Suggestion:     "建议更换为在院专家，或调整期望会诊时间",
			})
		}
	}

	// 3. Check expert-department matching
	for _, expID := range app.RequestedExperts {
		expert, _ := expMap[expID]
		for _, deptID := range app.RequestedDepartments {
			if !containsStr(expert.DepartmentIDs, deptID) {
				deptName := deptID
				if d, ok := deptMap[deptID]; ok {
					deptName = d.Name
				}
				blockingConstraints = append(blockingConstraints, ConflictDetail{
					ConflictType:   ConflictExpertDeptMatch,
					Description:    fmt.Sprintf("专家 %s（%s）不属于「%s」科室", expert.Name, expert.ID, deptName),
					ExpertID:       expID,
					ExpertName:     expert.Name,
					DepartmentID:   deptID,
					Suggestion:     "请更换为对应科室的专家，或调整会诊科室组合",
				})
			}
		}
	}

	// 4. Check department availability
	for _, deptID := range app.RequestedDepartments {
		dept, _ := deptMap[deptID]
		if len(dept.AvailableTimeSlots) == 0 {
			blockingConstraints = append(blockingConstraints, ConflictDetail{
				ConflictType:   ConflictDepartmentAvail,
				Description:    fmt.Sprintf("「%s」科室在近期无可用会诊时间", dept.Name),
				DepartmentID:   deptID,
				DepartmentName: dept.Name,
				Suggestion:     "建议与科室沟通安排时间，或选择其他有空的科室",
			})
		}
	}

	// 5. Check preferred time windows
	if len(app.PreferredTimeWindows) > 0 {
		hasValidPreferred := false
		for _, pref := range app.PreferredTimeWindows {
			if hasAnySlotAvailable(pref.Date, deptMap, expMap, app) {
				hasValidPreferred = true
				break
			}
		}
		if !hasValidPreferred {
			blockingConstraints = append(blockingConstraints, ConflictDetail{
				ConflictType:   ConflictPreferredTime,
				Description:    fmt.Sprintf("患者期望的会诊时间（%s）均无空余时段", formatTimeWindows(app.PreferredTimeWindows)),
				Suggestion:     "建议与患者沟通调整期望时间，或选择最接近的时间段",
			})
		}
	}

	return blockingConstraints
}

// GenerateConflictDescription generates detailed Chinese conflict description for an application
func GenerateConflictDescription(appConflict *ApplicationConflict) string {
	if len(appConflict.Conflicts) == 0 {
		return fmt.Sprintf("申请 %s（患者：%s）当前无明显冲突，建议重新尝试自动排程", appConflict.ApplicationID, appConflict.PatientName)
	}

	var desc strings.Builder
	desc.WriteString(fmt.Sprintf("申请 %s（患者：%s，优先级：%s）存在以下冲突：\n\n", appConflict.ApplicationID, appConflict.PatientName, appConflict.UrgencyLabel))

	for i, c := range appConflict.Conflicts {
		desc.WriteString(fmt.Sprintf("%d. 【%s】\n", i+1, c.ConflictType))
		desc.WriteString(fmt.Sprintf("   详情：%s\n", c.Description))
		if c.Suggestion != "" {
			desc.WriteString(fmt.Sprintf("   建议：%s\n", c.Suggestion))
		}
		desc.WriteString("\n")
	}

	return desc.String()
}

// Helper functions

func identifyBlockingConstraints(app *models.MDTApplication, input *models.ScheduleInput, patientMap map[string]models.Patient, deptMap map[string]models.Department, expMap map[string]models.Expert, scheduledApps map[string]bool) []ConflictDetail {
	return IdentifyBlockingConstraint(app, input, patientMap, deptMap, expMap)
}

func getExamTypeForDepartment(deptID string) string {
	examMap := map[string]string{
		"DEPT_ONCO": "CT",    // 肿瘤科通常需要CT
		"DEPT_CARD": "心电图",  // 心内科需要心电图
		"DEPT_NS":   "MRI",   // 神外科需要MRI
	}
	if exam, ok := examMap[deptID]; ok {
		return exam
	}
	return "影像检查" // 默认
}

func getAvailableDatesForApp(app *models.MDTApplication) []string {
	var dates []string
	seen := make(map[string]bool)
	for _, tw := range app.PreferredTimeWindows {
		if !seen[tw.Date] {
			dates = append(dates, tw.Date)
			seen[tw.Date] = true
		}
	}
	// If no preferred time, check next 7 days
	if len(dates) == 0 {
		for i := 1; i <= 7; i++ {
			dates = append(dates, fmt.Sprintf("2026-04-%02d", 14+i))
		}
	}
	return dates
}

func isDateInRange(date string, dateRange []string) bool {
	for _, d := range dateRange {
		if d == date {
			return true
		}
	}
	return false
}

func hasAnySlotAvailable(date string, deptMap map[string]models.Department, expMap map[string]models.Expert, app *models.MDTApplication) bool {
	for _, deptID := range app.RequestedDepartments {
		if dept, ok := deptMap[deptID]; ok {
			for _, slot := range dept.AvailableTimeSlots {
				if slot.Date == date {
					return true
				}
			}
		}
	}
	return false
}

func formatTimeWindows(tws []models.TimeSlot) string {
	if len(tws) == 0 {
		return "未指定"
	}
	var parts []string
	for _, tw := range tws {
		parts = append(parts, fmt.Sprintf("%s %s-%s", tw.Date, tw.StartTime, tw.EndTime))
	}
	return strings.Join(parts, "; ")
}

func containsStr(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func generateOverallRecommendation(ledger *ConflictLedger) string {
	if ledger.TotalUnscheduled == 0 {
		return "所有申请均已安排，无冲突需要处理"
	}

	var recommendations []string

	// Count conflict types
	examConflicts := ledger.SummaryByType[ConflictExamIncomplete]
	attendanceConflicts := ledger.SummaryByType[ConflictExpertAttendance]
	deptConflicts := ledger.SummaryByType[ConflictDepartmentAvail]
	deptMatchConflicts := ledger.SummaryByType[ConflictExpertDeptMatch]

	if examConflicts > 0 {
		recommendations = append(recommendations, fmt.Sprintf("有 %d 项申请存在检查未完成问题，建议催促患者完成检查", examConflicts))
	}
	if attendanceConflicts > 0 {
		recommendations = append(recommendations, fmt.Sprintf("有 %d 项申请存在专家不在院问题，建议协调专家在院时间或更换专家", attendanceConflicts))
	}
	if deptConflicts > 0 {
		recommendations = append(recommendations, fmt.Sprintf("有 %d 项申请存在科室无空闲时间问题，建议与科室协商增加会诊时段", deptConflicts))
	}
	if deptMatchConflicts > 0 {
		recommendations = append(recommendations, fmt.Sprintf("有 %d 项申请存在专家-科室不匹配问题，请核实专家所属科室", deptMatchConflicts))
	}

	if len(recommendations) == 0 {
		return fmt.Sprintf("有 %d 项申请无法安排，但冲突原因不明确，建议人工干预", ledger.TotalUnscheduled)
	}

	return strings.Join(recommendations, "；") + "。"
}

// ExportConflictLedgerToText exports conflict ledger to human-readable text
func ExportConflictLedgerToText(ledger *ConflictLedger) string {
	var sb strings.Builder

	sb.WriteString("=" + strings.Repeat("=", 60) + "\n")
	sb.WriteString("MDT多学科会诊调度冲突分析报告\n")
	sb.WriteString("=" + strings.Repeat("=", 60) + "\n\n")

	sb.WriteString(fmt.Sprintf("未安排申请总数：%d\n\n", ledger.TotalUnscheduled))

	sb.WriteString("【冲突类型汇总】\n")
	for ct, count := range ledger.SummaryByType {
		sb.WriteString(fmt.Sprintf("  %s：%d 项\n", ct, count))
	}
	sb.WriteString("\n")

	sb.WriteString("【总体建议】\n")
	sb.WriteString(ledger.OverallRecommendation)
	sb.WriteString("\n\n")

	sb.WriteString("【详细冲突列表】\n")
	sb.WriteString(strings.Repeat("-", 62) + "\n")

	for i, ac := range ledger.ApplicationConflicts {
		sb.WriteString(fmt.Sprintf("\n%d. 申请ID：%s\n", i+1, ac.ApplicationID))
		sb.WriteString(fmt.Sprintf("   患者：%s（%s）\n", ac.PatientName, ac.PatientID))
		sb.WriteString(fmt.Sprintf("   优先级：%s\n", ac.UrgencyLabel))
		sb.WriteString(fmt.Sprintf("   请求科室：%s\n", strings.Join(ac.RequestedDepts, ", ")))
		sb.WriteString(fmt.Sprintf("   请求专家：%s\n", strings.Join(ac.RequestedExperts, ", ")))
		sb.WriteString(fmt.Sprintf("   可排程：%s\n", boolToCN(ac.CanBeScheduled)))

		if len(ac.Conflicts) > 0 {
			sb.WriteString("   冲突详情：\n")
			for j, c := range ac.Conflicts {
				sb.WriteString(fmt.Sprintf("     (%d) 【%s】\n", j+1, c.ConflictType))
				sb.WriteString(fmt.Sprintf("         %s\n", c.Description))
				if c.Suggestion != "" {
					sb.WriteString(fmt.Sprintf("         → 建议：%s\n", c.Suggestion))
				}
			}
		}
		sb.WriteString("\n")
	}

	sb.WriteString("=" + strings.Repeat("=", 60) + "\n")
	sb.WriteString("报告生成时间：" + fmt.Sprintf("%v", "2026-04-15") + "\n")

	return sb.String()
}

func boolToCN(b bool) string {
	if b {
		return "是"
	}
	return "否"
}
