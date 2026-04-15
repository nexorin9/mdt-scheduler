package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/CCAUTORESEARCH/mdt-scheduler/cmd/server"
	"github.com/CCAUTORESEARCH/mdt-scheduler/data"
	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/config"
	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/csp"
	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/gantt"
	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/models"
	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/scheduler"
)

var rootCmd = &cobra.Command{
	Use:   "mdt-scheduler",
	Short: "MDT Scheduling CSP Solver - 多学科会诊排程求解器",
	Long: `MDT多学科会诊CSP排程器
用约束满足问题（CSP）建模多学科会诊排程，
同时满足科室可用时间、专家在院状态、患者检查进度三个维度约束。`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(solveCmd)
	rootCmd.AddCommand(ganttCmd)
	rootCmd.AddCommand(serveCmd)
	rootCmd.AddCommand(versionCmd)
}

var (
	inputFile       string
	outputFile      string
	timeout         int
	maxSolutions    int
	servePort       int
	exportCSV       string
	exportConflict  string
	exportJSON      string
	exportExcel     string
)

var solveCmd = &cobra.Command{
	Use:   "solve",
	Short: "执行CSP求解，生成会诊排程",
	Long: `读取输入JSON文件，执行CSP求解，输出调度结果。

输入JSON文件应包含：departments、experts、patients、exam_records、applications、attendance。

示例：
  mdt-scheduler solve -i data/input.json -o data/output.json`,
	RunE: runSolve,
}

var ganttCmd = &cobra.Command{
	Use:   "gantt",
	Short: "生成甘特图HTML",
	Long: `读取求解结果JSON，生成甘特图HTML可视化。

示例：
  mdt-scheduler gantt -i data/output.json -o schedule.html`,
	RunE: runGantt,
}

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "启动Web服务",
	Long: `启动MDT排程Web服务，提供REST API接口。

API端点：
  GET  /health              - 健康检查
  GET  /                    - 服务信息
  POST /api/solve           - 执行CSP求解
  GET  /api/gantt/:id       - 获取甘特图HTML
  GET  /api/applications    - 列出待排程申请
  POST /api/applications    - 提交新申请
  GET  /api/experts         - 列出专家及考勤
  GET  /api/departments     - 列出科室可用时间
  GET  /api/dashboard       - 统计仪表盘

默认端口：8080`,
	RunE: runServe,
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "显示版本信息",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("mdt-scheduler v0.1.0")
	},
}

func runSolve(cmd *cobra.Command, args []string) error {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Printf("Warning: failed to load config: %v, using defaults\n", err)
		cfg = config.DefaultConfig()
	}

	// Initialize logger
	config.InitLogger(cfg)

	// Validate input file
	if inputFile == "" {
		return fmt.Errorf("请指定输入文件：--input 或 -i")
	}

	// Load input data
	fmt.Printf("正在加载输入数据：%s\n", inputFile)
	input, err := data.LoadInputJSON(inputFile)
	if err != nil {
		return fmt.Errorf("加载输入文件失败: %w", err)
	}
	fmt.Printf("已加载：%d 个科室、%d 位专家、%d 名患者、%d 个申请\n",
		len(input.Departments), len(input.Experts), len(input.Patients), len(input.Applications))

	// Build CSP variables
	fmt.Println("正在构建CSP变量...")

	// Populate expert attendance schedules from input.Attendance map
	for i := range input.Experts {
		if input.Attendance != nil {
			if schedule, ok := input.Attendance[input.Experts[i].ID]; ok {
				input.Experts[i].AttendanceSchedule = schedule
			}
		}
	}

	variables := csp.BuildVariables(&input)
	if len(variables) == 0 {
		return fmt.Errorf("未能构建任何CSP变量，请检查输入数据")
	}
	fmt.Printf("已构建 %d 个CSP变量\n", len(variables))

	// Build constraints
	fmt.Println("正在构建约束...")
	constraints := buildConstraints(&input)
	fmt.Printf("已构建 %d 个约束\n", len(constraints))

	// Create solver
	fmt.Printf("正在执行CSP求解（超时: %ds，最大解数: %d）...\n", timeout, maxSolutions)
	solver := csp.NewSolver(variables, constraints, &input)
	solver.SetMaxSolutions(maxSolutions)
	solver.SetTimeout(time.Duration(timeout) * time.Second)

	// Solve
	startTime := time.Now()
	cspSolutions, err := solver.Solve()
	elapsed := time.Since(startTime)

	if err != nil {
		return fmt.Errorf("求解失败: %w", err)
	}

	fmt.Printf("求解完成！耗时: %v，探索节点数: %d，找到解数: %d\n",
		elapsed, solver.NodesExplored(), len(cspSolutions))

	// Convert CSP solutions to ScheduleSlots
	var solutions []models.Solution
	for i, cs := range cspSolutions {
		slots := csp.ConvertToScheduleSlots(cs, variables, &input)
		violations := solver.CountViolations(cs)
		solutions = append(solutions, models.Solution{
			ID:            fmt.Sprintf("solution_%d", i+1),
			ScheduleSlots: slots,
			Violations:   violations,
			IsOptimal:     violations == 0,
		})
	}

	// Build output
	unscheduled := findUnscheduledApplications(&input, solutions)
	conflicts := analyzeConflicts(&input, unscheduled)
	stats := calculateStats(&input, solutions)

	output := models.ScheduleOutput{
		Solutions:   solutions,
		Unscheduled: unscheduled,
		Conflicts:   conflicts,
		Statistics:  stats,
	}

	// Save output if specified
	if outputFile != "" {
		fmt.Printf("正在保存结果到：%s\n", outputFile)
		outData, err := json.MarshalIndent(output, "", "  ")
		if err != nil {
			return fmt.Errorf("序列化输出失败: %w", err)
		}
		if err := os.WriteFile(outputFile, outData, 0644); err != nil {
			return fmt.Errorf("写入输出文件失败: %w", err)
		}
		fmt.Printf("结果已保存，共 %d 个解，%d 个未安排\n", len(solutions), len(unscheduled))
	} else {
		// Print summary to stdout
		fmt.Println("\n===== 求解结果摘要 =====")
		fmt.Printf("总申请数: %d\n", len(input.Applications))
		fmt.Printf("已安排: %d\n", stats.ScheduledCount)
		fmt.Printf("未安排: %d\n", stats.UnscheduledCount)
		if len(solutions) > 0 {
			fmt.Printf("最优解数: %d\n", len(solutions))
			for i, sol := range solutions {
				if i >= 3 {
					fmt.Printf("  ... (还有 %d 个解)\n", len(solutions)-3)
					break
				}
				fmt.Printf("解 %d: %d 个会诊槽，违反 %d 个软约束\n", i+1, len(sol.ScheduleSlots), sol.Violations)
			}
		}
	}

	// Export ledger files if requested
	if exportCSV != "" && len(solutions) > 0 {
		allSlots := make([]models.ScheduleSlot, 0)
		for _, sol := range solutions {
			allSlots = append(allSlots, sol.ScheduleSlots...)
		}
		ledger := scheduler.BuildScheduleLedger(&output, &input)
		if err := scheduler.ExportToCSV(allSlots, ledger, exportCSV); err != nil {
			fmt.Printf("导出CSV台账失败: %v\n", err)
		} else {
			fmt.Printf("CSV台账已导出: %s\n", exportCSV)
		}
	}

	if exportConflict != "" && len(unscheduled) > 0 {
		reports := scheduler.BuildConflictReport(unscheduled, conflicts, &input)
		if err := scheduler.ExportConflictCSV(reports, exportConflict); err != nil {
			fmt.Printf("导出冲突CSV失败: %v\n", err)
		} else {
			fmt.Printf("冲突台账已导出: %s\n", exportConflict)
		}
	}

	if exportJSON != "" && len(solutions) > 0 {
		allSlots := make([]models.ScheduleSlot, 0)
		for _, sol := range solutions {
			allSlots = append(allSlots, sol.ScheduleSlots...)
		}
		ledger := scheduler.BuildScheduleLedger(&output, &input)
		if err := scheduler.ExportToJSON(ledger, exportJSON); err != nil {
			fmt.Printf("导出JSON台账失败: %v\n", err)
		} else {
			fmt.Printf("JSON台账已导出: %s\n", exportJSON)
		}
	}

	return nil
}

func runGantt(cmd *cobra.Command, args []string) error {
	// Validate input file
	if inputFile == "" {
		return fmt.Errorf("请指定求解结果文件：--input 或 -i")
	}

	// Load solution data
	fmt.Printf("正在加载求解结果：%s\n", inputFile)
	dataBytes, err := os.ReadFile(inputFile)
	if err != nil {
		return fmt.Errorf("读取文件失败: %w", err)
	}

	var scheduleOutput models.ScheduleOutput
	if err := json.Unmarshal(dataBytes, &scheduleOutput); err != nil {
		return fmt.Errorf("解析JSON失败: %w", err)
	}

	// Get first solution for gantt
	if len(scheduleOutput.Solutions) == 0 {
		fmt.Println("没有找到解，生成空甘特图...")
	}

	var slots []models.ScheduleSlot
	var config *gantt.GanttConfig

	if len(scheduleOutput.Solutions) > 0 {
		slots = scheduleOutput.Solutions[0].ScheduleSlots
		// Build config
		deptMap := make(map[string]models.Department)
		for _, d := range scheduleOutput.Solutions[0].ScheduleSlots {
			deptMap[d.Department.ID] = d.Department
		}
		var depts []models.Department
		for _, d := range deptMap {
			depts = append(depts, d)
		}
		expertMap := make(map[string]models.Expert)
		for _, s := range scheduleOutput.Solutions[0].ScheduleSlots {
			expertMap[s.Expert.ID] = s.Expert
		}
		var experts []models.Expert
		for _, e := range expertMap {
			experts = append(experts, e)
		}
		config = &gantt.GanttConfig{
			Title:       "MDT多学科会诊排程",
			TimeRange:   time.Now().Format("2006-01-02"),
			Departments: depts,
			Experts:     experts,
			Solutions:   scheduleOutput.Solutions,
		}
	} else {
		config = &gantt.GanttConfig{
			Title:     "MDT多学科会诊排程",
			TimeRange: time.Now().Format("2006-01-02"),
		}
	}

	// Generate Gantt HTML
	fmt.Println("正在生成甘特图...")
	html, err := gantt.GenerateGanttHTML(slots, config)
	if err != nil {
		return fmt.Errorf("生成甘特图失败: %w", err)
	}

	// Save output
	if outputFile == "" {
		outputFile = "schedule.html"
	}
	fmt.Printf("正在保存甘特图到：%s\n", outputFile)
	if err := os.WriteFile(outputFile, []byte(html), 0644); err != nil {
		return fmt.Errorf("写入文件失败: %w", err)
	}

	fmt.Printf("甘特图已生成！共 %d 个会诊槽\n", len(slots))
	fmt.Printf("打开 %s 在浏览器中查看\n", outputFile)

	return nil
}

func runServe(cmd *cobra.Command, args []string) error {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		fmt.Printf("Warning: failed to load config: %v, using defaults\n", err)
		cfg = config.DefaultConfig()
	}

	// Override port if CLI flag is provided
	port := cfg.Port
	if servePort > 0 {
		port = servePort
	}

	fmt.Println("MDT Scheduler Web 服务启动中...")
	fmt.Println("按 Ctrl+C 停止服务")

	serverCfg := &server.ServerConfig{
		Port:         port,
		ReadTimeout:  time.Duration(cfg.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.WriteTimeout) * time.Second,
	}

	// Initialize logger
	config.InitLogger(cfg)
	config.Infof("Starting server on port %d", port)

	return server.RunWithConfig(serverCfg)
}

func init() {
	solveCmd.Flags().StringVarP(&inputFile, "input", "i", "", "输入JSON文件路径（必需）")
	solveCmd.Flags().StringVarP(&outputFile, "output", "o", "", "输出甘特图路径（可选）")
	solveCmd.Flags().IntVarP(&timeout, "timeout", "t", 60, "求解超时秒数")
	solveCmd.Flags().StringVarP(&exportCSV, "export-csv", "", "", "导出会诊台账CSV路径")
	solveCmd.Flags().StringVarP(&exportConflict, "export-conflict", "", "", "导出冲突台账CSV路径")
	solveCmd.Flags().StringVarP(&exportJSON, "export-json", "", "", "导出JSON台账路径")
	solveCmd.Flags().IntVarP(&maxSolutions, "max-solutions", "m", 10, "最多返回解数")

	ganttCmd.Flags().StringVarP(&inputFile, "input", "i", "", "求解结果JSON路径（必需）")
	ganttCmd.Flags().StringVarP(&outputFile, "output", "o", "schedule.html", "输出甘特图HTML路径")

	serveCmd.Flags().IntVarP(&servePort, "port", "p", 8080, "Web服务端口")
}

// buildConstraints builds all CSP constraints from input data
func buildConstraints(input *models.ScheduleInput) []csp.Constraint {
	var constraints []csp.Constraint

	// Expert exclusive constraint (one expert per time slot)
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
			// Get required exams based on patient's condition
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
		// Minimum duration (soft)
		constraints = append(constraints, csp.NewMDTMinDurationConstraint(30))

		// Urgency priority (soft)
		constraints = append(constraints, csp.NewUrgencyPriorityConstraint(app.ID, app.Urgency))

		// Preferred time windows (soft)
		if len(app.PreferredTimeWindows) > 0 {
			constraints = append(constraints, csp.NewPreferredTimeConstraint(app.PatientID, app.PreferredTimeWindows))
		}
	}

	return constraints
}

// findUnscheduledApplications finds applications that weren't scheduled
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

// analyzeConflicts generates conflict info for unscheduled applications
func analyzeConflicts(input *models.ScheduleInput, unscheduled []string) []models.ConflictInfo {
	var conflicts []models.ConflictInfo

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

		// Find blocking dependencies
		var blockingDeps []string
		for _, deptID := range app.RequestedDepartments {
			// Check if department has available slots
			var deptAvailable bool
			for _, dept := range input.Departments {
				if dept.ID == deptID {
					for _, slot := range dept.AvailableTimeSlots {
						// Check if any expert from this dept is available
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

		// Check exam completion
		var patient *models.Patient
		for _, p := range input.Patients {
			if p.ID == app.PatientID {
				patient = &p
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

// calculateStats calculates scheduling statistics
func calculateStats(input *models.ScheduleInput, solutions []models.Solution) models.ScheduleStats {
	stats := models.ScheduleStats{
		TotalApplications: len(input.Applications),
		DepartmentCounts: make(map[string]int),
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

// Helper functions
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