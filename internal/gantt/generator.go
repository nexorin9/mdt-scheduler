package gantt

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"sort"
	"strings"
	"text/template"

	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/models"
)

// GanttConfig holds configuration for gantt chart generation
type GanttConfig struct {
	Title       string
	TimeRange   string
	Departments []models.Department
	Experts     []models.Expert
	Solutions   []models.Solution
}

// departmentColors maps department IDs to colors
var departmentColors = map[string]string{
	"DEPT_ONCO":  "#e74c3c", // Red for oncology
	"DEPT_CARD":  "#3498db", // Blue for cardiology
	"DEPT_NEURO": "#2ecc71", // Green for neurology
}

// GenerateGanttHTML generates an interactive SVG gantt chart HTML
func GenerateGanttHTML(slots []models.ScheduleSlot, config *GanttConfig) (string, error) {
	if len(slots) == 0 {
		return generateEmptyGantt(config), nil
	}

	// Collect unique dates
	dateSlots := collectDateSlots(slots)
	dates := make([]string, 0, len(dateSlots))
	for date := range dateSlots {
		dates = append(dates, date)
	}
	sort.Strings(dates)

	// Build time axis (08:00 to 18:00, 30-min slots)
	timeSlots := buildTimeSlots("08:00", "18:00", 30)

	// Build department rows
	var buf bytes.Buffer

	// HTML header
	buf.WriteString(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>MDT会诊排程甘特图</title>
<style>
* { margin: 0; padding: 0; box-sizing: border-box; }
body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif; background: #f5f7fa; padding: 20px; }
.container { max-width: 1400px; margin: 0 auto; background: white; border-radius: 8px; box-shadow: 0 2px 8px rgba(0,0,0,0.1); padding: 24px; }
h1 { color: #2c3e50; margin-bottom: 8px; font-size: 24px; }
.subtitle { color: #7f8c8d; margin-bottom: 24px; font-size: 14px; }
.legend { display: flex; gap: 20px; margin-bottom: 20px; flex-wrap: wrap; }
.legend-item { display: flex; align-items: center; gap: 6px; font-size: 13px; }
.legend-color { width: 16px; height: 16px; border-radius: 3px; }
.gantt-wrapper { overflow-x: auto; }
.gantt { min-width: 100%; }
.gantt-row { height: 50px; }
.gantt-header { height: 40px; background: #f8f9fa; border-bottom: 2px solid #e9ecef; }
.time-cell { width: 80px; min-width: 80px; font-size: 11px; color: #6c757d; text-align: center; border-right: 1px solid #e9ecef; display: inline-block; line-height: 40px; }
.dept-row-label { width: 120px; min-width: 120px; font-size: 13px; font-weight: 500; color: #495057; padding: 0 12px; display: inline-block; line-height: 50px; vertical-align: top; }
.slot-cell { width: 80px; min-width: 80px; height: 50px; border-right: 1px solid #f1f3f5; display: inline-block; position: relative; vertical-align: top; }
.slot-cell.occupied { background: #f8f9fa; }
.mdt-block { position: absolute; left: 2px; right: 2px; border-radius: 4px; padding: 4px 6px; font-size: 11px; color: white; overflow: hidden; cursor: pointer; transition: transform 0.1s; z-index: 10; }
.mdt-block:hover { transform: scale(1.05); z-index: 20; }
.mdt-block .patient { font-weight: 600; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.mdt-block .expert { opacity: 0.9; font-size: 10px; white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.tooltip { position: fixed; background: rgba(0,0,0,0.85); color: white; padding: 10px 14px; border-radius: 6px; font-size: 12px; max-width: 280px; z-index: 1000; display: none; pointer-events: none; line-height: 1.6; }
.tooltip strong { color: #ffd32a; }
.stats { margin-top: 24px; padding: 16px; background: #f8f9fa; border-radius: 6px; }
.stats h3 { font-size: 14px; color: #495057; margin-bottom: 12px; }
.stats-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(150px, 1fr)); gap: 16px; }
.stat-item { text-align: center; }
.stat-value { font-size: 24px; font-weight: 700; color: #2c3e50; }
.stat-label { font-size: 12px; color: #7f8c8d; }
</style>
</head>
<body>
<div class="container">
<h1>📅 MDT多学科会诊排程表</h1>
<p class="subtitle">` + config.Title + ` | ` + config.TimeRange + `</p>
<div class="legend">
`)

	// Add legend
	for deptID, color := range departmentColors {
		deptName := deptID
		for _, d := range config.Departments {
			if d.ID == deptID {
				deptName = d.Name
				break
			}
		}
		buf.WriteString(fmt.Sprintf(`<div class="legend-item"><div class="legend-color" style="background:%s"></div><span>%s</span></div>`, color, deptName))
	}

	buf.WriteString(`</div>
<div class="gantt-wrapper">
<svg class="gantt" width="` + fmt.Sprintf("%d", 120+len(dates)*len(timeSlots)*80) + `" height="` + fmt.Sprintf("%d", 40+len(config.Departments)*50) + `">
`)

	// Draw time header
	buf.WriteString(`<rect x="0" y="0" width="120" height="40" fill="#f8f9fa"/>`)
	buf.WriteString(`<text x="60" y="25" text-anchor="middle" font-size="12" fill="#6c757d">科室/时间</text>`)

	timeX := 120
	for _, date := range dates {
		dayLabel := formatDateHeader(date)
		dayWidth := len(dateSlots[date]) * 80
		buf.WriteString(fmt.Sprintf(`<rect x="%d" y="0" width="%d" height="20" fill="#e9ecef"/>`, timeX, dayWidth))
		buf.WriteString(fmt.Sprintf(`<text x="%d" y="14" text-anchor="middle" font-size="11" fill="#495057">%s</text>`, timeX+dayWidth/2, dayLabel))
		timeX += dayWidth
	}

	// Time slots header row 2
	timeX = 120
	for _, date := range dates {
		for _, ts := range dateSlots[date] {
			buf.WriteString(fmt.Sprintf(`<rect x="%d" y="20" width="80" height="20" fill="#f8f9fa" stroke="#e9ecef" stroke-width="0.5"/>`, timeX))
			buf.WriteString(fmt.Sprintf(`<text x="%d" y="34" text-anchor="middle" font-size="10" fill="#6c757d">%s</text>`, timeX+40, ts))
			timeX += 80
		}
	}

	// Draw department rows
	rowY := 40
	for _, dept := range config.Departments {
		// Department label
		buf.WriteString(fmt.Sprintf(`<rect x="0" y="%d" width="120" height="50" fill="white" stroke="#e9ecef" stroke-width="0.5"/>`, rowY))
		buf.WriteString(fmt.Sprintf(`<text x="10" y="%d" font-size="12" fill="#495057" font-weight="500">%s</text>`, rowY+28, dept.Name))

		timeX = 120
		for _, date := range dates {
			for _, ts := range dateSlots[date] {
				// Check if there's a slot for this time
				slot := findSlotAt(slots, date, ts, dept.ID)
				if slot != nil {
					color := departmentColors[dept.ID]
					if color == "" {
						color = "#95a5a6"
					}
					buf.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="76" height="46" rx="4" fill="%s" stroke="%s" stroke-width="1" opacity="0.9"/>`, timeX+2, rowY+2, color, color))
					buf.WriteString(fmt.Sprintf(`<text x="%d" y="%d" font-size="10" fill="white" font-weight="600">%s</text>`, timeX+6, rowY+18, slot.Patient.Name))
					buf.WriteString(fmt.Sprintf(`<text x="%d" y="%d" font-size="9" fill="rgba(255,255,255,0.9)">%s</text>`, timeX+6, rowY+32, slot.Expert.Name))
					buf.WriteString(fmt.Sprintf(`<text x="%d" y="%d" font-size="9" fill="rgba(255,255,255,0.8)">%s</text>`, timeX+6, rowY+44, ts))
				} else {
					buf.WriteString(fmt.Sprintf(`<rect x="%d" y="%d" width="80" height="50" fill="white" stroke="#f1f3f5" stroke-width="0.5"/>`, timeX, rowY))
				}
				timeX += 80
			}
		}
		rowY += 50
	}

	buf.WriteString(`</svg>
</div>
<div class="tooltip" id="tooltip"></div>
<div class="stats">
<h3>📊 统计信息</h3>
<div class="stats-grid">`)

	// Calculate stats
	scheduledCount := len(slots)
	deptCounts := make(map[string]int)
	for _, s := range slots {
		deptCounts[s.Department.ID]++
	}
	expertCounts := make(map[string]int)
	for _, s := range slots {
		expertCounts[s.Expert.ID]++
	}

	buf.WriteString(fmt.Sprintf(`<div class="stat-item"><div class="stat-value">%d</div><div class="stat-label">已安排会诊</div></div>`, scheduledCount))
	buf.WriteString(fmt.Sprintf(`<div class="stat-item"><div class="stat-value">%d</div><div class="stat-label">涉及科室数</div></div>`, len(deptCounts)))
	buf.WriteString(fmt.Sprintf(`<div class="stat-item"><div class="stat-value">%d</div><div class="stat-label">参与专家数</div></div>`, len(expertCounts)))

	buf.WriteString(`</div></div></div></body></html>`)

	return buf.String(), nil
}

func generateEmptyGantt(config *GanttConfig) string {
	var buf bytes.Buffer
	buf.WriteString(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="UTF-8">
<title>MDT会诊排程甘特图</title>
<style>
body { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif; padding: 40px; text-align: center; background: #f5f7fa; }
.container { max-width: 600px; margin: 0 auto; background: white; padding: 60px; border-radius: 8px; }
h2 { color: #7f8c8d; }
p { color: #95a5a6; margin-top: 16px; }
</style>
</head>
<body>
<div class="container">
<h2>暂无排程数据</h2>
<p>当前没有可显示的会诊排程记录。</p>
</div>
</body>
</html>`)
	return buf.String()
}

func collectDateSlots(slots []models.ScheduleSlot) map[string][]string {
	dateMap := make(map[string]map[string]bool)
	for _, slot := range slots {
		if dateMap[slot.TimeSlot.Date] == nil {
			dateMap[slot.TimeSlot.Date] = make(map[string]bool)
		}
		dateMap[slot.TimeSlot.Date][slot.TimeSlot.StartTime] = true
	}

	result := make(map[string][]string)
	for date, times := range dateMap {
		timeList := make([]string, 0, len(times))
		for t := range times {
			timeList = append(timeList, t)
		}
		sort.Strings(timeList)
		result[date] = timeList
	}
	return result
}

func buildTimeSlots(start, end string, intervalMin int) []string {
	var slots []string
	// Parse start time
	var h, m int
	fmt.Sscanf(start, "%d:%d", &h, &m)
	endH, endM := 0, 0
	fmt.Sscanf(end, "%d:%d", &endH, &endM)

	totalMin := h*60 + m
	endTotal := endH*60 + endM

	for totalMin < endTotal {
		slots = append(slots, fmt.Sprintf("%02d:%02d", totalMin/60, totalMin%60))
		totalMin += intervalMin
	}
	return slots
}

func findSlotAt(slots []models.ScheduleSlot, date, time, deptID string) *models.ScheduleSlot {
	for i := range slots {
		if slots[i].TimeSlot.Date == date && slots[i].TimeSlot.StartTime == time && slots[i].Department.ID == deptID {
			return &slots[i]
		}
	}
	return nil
}

func formatDateHeader(date string) string {
	// Convert 2026-04-20 to 4月20日
	parts := strings.Split(date, "-")
	if len(parts) == 3 {
		return parts[1] + "月" + parts[2] + "日"
	}
	return date
}

// ExportToCSV exports schedule slots to CSV ledger format
func ExportToCSV(slots []models.ScheduleSlot) (string, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	// Header
	header := []string{"日期", "开始时间", "结束时间", "科室", "专家", "患者", "病区", "会诊时长(分钟)", "状态"}
	if err := writer.Write(header); err != nil {
		return "", err
	}

	// Sort slots by date and time
	sortedSlots := make([]models.ScheduleSlot, len(slots))
	copy(sortedSlots, slots)
	sort.Slice(sortedSlots, func(i, j int) bool {
		if sortedSlots[i].TimeSlot.Date != sortedSlots[j].TimeSlot.Date {
			return sortedSlots[i].TimeSlot.Date < sortedSlots[j].TimeSlot.Date
		}
		return sortedSlots[i].TimeSlot.StartTime < sortedSlots[j].TimeSlot.StartTime
	})

	// Data rows
	for _, slot := range sortedSlots {
		endTime := slot.TimeSlot.EndTime
		if endTime == "" {
			endTime = calculateEndTime(slot.TimeSlot.StartTime, slot.Duration)
		}
		row := []string{
			slot.TimeSlot.Date,
			slot.TimeSlot.StartTime,
			endTime,
			slot.Department.Name,
			slot.Expert.Name,
			slot.Patient.Name,
			slot.Patient.Ward,
			fmt.Sprintf("%d", slot.Duration),
			slot.Status,
		}
		if err := writer.Write(row); err != nil {
			return "", err
		}
	}

	writer.Flush()
	return buf.String(), nil
}

func calculateEndTime(startTime string, duration int) string {
	var h, m int
	fmt.Sscanf(startTime, "%d:%d", &h, &m)
	totalMin := h*60 + m + duration
	return fmt.Sprintf("%02d:%02d", totalMin/60, totalMin%60)
}

// RenderToHTML renders the gantt chart using a template (alternative method)
func RenderToHTML(tmpl *template.Template, slots []models.ScheduleSlot, config *GanttConfig) (string, error) {
	data := struct {
		Slots      []models.ScheduleSlot
		Config     *GanttConfig
		Department map[string]string
	}{
		Slots:      slots,
		Config:     config,
		Department: make(map[string]string),
	}
	for _, d := range config.Departments {
		data.Department[d.ID] = d.Name
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}