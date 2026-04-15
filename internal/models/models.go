package models

import (
	"encoding/json"
	"time"
)

// Department represents a clinical department in the hospital
type Department struct {
	ID                string     `json:"id"`                // Department ID (e.g., "DEPT_ONCO")
	Name              string     `json:"name"`              // Department name (e.g., "肿瘤科")
	AvailableTimeSlots []TimeSlot `json:"available_time_slots"` // Available consultation time slots
}

// TimeSlot represents a time slot for scheduling
type TimeSlot struct {
	Date     string `json:"date"`     // Date in YYYY-MM-DD format
	StartTime string `json:"start_time"` // Start time in HH:MM format
	EndTime   string `json:"end_time"`   // End time in HH:MM format
}

// Expert represents a medical expert/doctor
type Expert struct {
	ID                 string   `json:"id"`                 // Expert ID (e.g., "EXP_001")
	Name               string   `json:"name"`               // Expert name
	DepartmentIDs      []string `json:"department_ids"`    // Departments this expert belongs to
	AttendanceSchedule []string `json:"attendance_schedule"` // Dates when expert is available (YYYY-MM-DD format)
}

// Patient represents a patient waiting for MDT consultation
type Patient struct {
	ID                  string            `json:"id"`                  // Patient ID (e.g., "PAT_001")
	Name                string            `json:"name"`               // Patient name
	Ward                string            `json:"ward"`               // Ward/Bed location
	RequiredDepartments []string          `json:"required_departments"` // Departments required for MDT
	ExamStatusMap       map[string]string `json:"exam_status_map"`    // Map of exam type to completion status: "pending", "completed"
}

// ExamRecord represents a completed exam record for a patient
type ExamRecord struct {
	PatientID       string    `json:"patient_id"`       // Patient ID
	ExamType        string    `json:"exam_type"`        // Type of examination
	Status          string    `json:"status"`           // Status: "pending", "completed", "cancelled"
	CompletionTime  time.Time `json:"completion_time"`  // When the exam was completed
}

// MDTApplication represents a multi-disciplinary team consultation application
type MDTApplication struct {
	ID                    string    `json:"id"`                    // Application ID
	PatientID             string    `json:"patient_id"`             // Patient ID
	RequestedExperts      []string  `json:"requested_experts"`     // Expert IDs requested
	RequestedDepartments  []string  `json:"requested_departments"` // Department IDs requested
	Urgency               int       `json:"urgency"`                // Urgency level: 1 (low), 2 (medium), 3 (high)
	PreferredTimeWindows  []TimeSlot `json:"preferred_time_windows"` // Preferred time slots
	ApplicationDate       time.Time `json:"application_date"`      // When the application was submitted
	Status                string    `json:"status"`               // Status: "pending", "scheduled", "completed", "cancelled"
}

// ScheduleSlot represents a scheduled MDT consultation slot
type ScheduleSlot struct {
	TimeSlot           TimeSlot `json:"time_slot"`            // The time slot
	Department         Department `json:"department"`         // Department assigned
	Expert              Expert    `json:"expert"`              // Expert assigned
	Patient             Patient   `json:"patient"`            // Patient for this slot
	MDTApplicationID   string    `json:"mdt_application_id"`  // Related MDT application ID
	Duration           int       `json:"duration"`            // Duration in minutes
	Status             string    `json:"status"`             // Status: "scheduled", "completed", "cancelled"
}

// CSPVariable represents a CSP variable in the scheduling problem
type CSPVariable struct {
	ID            string   `json:"id"`            // Variable ID
	PatientID     string   `json:"patient_id"`    // Patient this variable relates to
	DepartmentID  string   `json:"department_id"` // Department
	ExpertID      string   `json:"expert_id"`     // Expert
	TimeSlot      TimeSlot `json:"time_slot"`     // Time slot
	Domain        []string `json:"domain"`        // Possible values (slot IDs)
}

// ConstraintType represents the type of constraint
type ConstraintType string

const (
	HardConstraint ConstraintType = "hard"
	SoftConstraint ConstraintType = "soft"
)

// Constraint represents a constraint in the CSP
type Constraint interface {
	Type() ConstraintType
	IsSatisfied(assignment map[string]string) bool
	Description() string
}

// Solution represents a valid schedule solution
type Solution struct {
	ID              string         `json:"id"`              // Solution ID
	ScheduleSlots   []ScheduleSlot `json:"schedule_slots"`  // Assigned schedule slots
	Violations      int            `json:"violations"`      // Number of soft constraint violations
	IsOptimal       bool           `json:"is_optimal"`     // Whether this is an optimal solution
}

// ScheduleInput represents the input data for scheduling
type ScheduleInput struct {
	Departments    []Department    `json:"departments"`
	Experts        []Expert        `json:"experts"`
	Patients       []Patient       `json:"patients"`
	ExamRecords    []ExamRecord    `json:"exam_records"`
	Applications   []MDTApplication `json:"applications"`
	Attendance     map[string][]string `json:"attendance"` // Expert ID -> available dates
}

// ScheduleOutput represents the output of the scheduling process
type ScheduleOutput struct {
	Solutions      []Solution      `json:"solutions"`
	Unscheduled    []string        `json:"unscheduled"`   // Application IDs that couldn't be scheduled
	Conflicts      []ConflictInfo  `json:"conflicts"`    // Conflict details for unscheduled applications
	Statistics     ScheduleStats   `json:"statistics"`   // Schedule statistics
}

// ConflictInfo contains information about why an application couldn't be scheduled
type ConflictInfo struct {
	ApplicationID  string   `json:"application_id"`
	Reason         string   `json:"reason"`
	BlockingDeps   []string `json:"blocking_deps"` // Dependencies that blocked scheduling
}

// ScheduleStats contains statistics about the schedule
type ScheduleStats struct {
	TotalApplications int            `json:"total_applications"`
	ScheduledCount    int            `json:"scheduled_count"`
	UnscheduledCount  int            `json:"unscheduled_count"`
	AvgDuration       float64        `json:"avg_duration"`
	DepartmentCounts  map[string]int `json:"department_counts"`
	ExpertCounts      map[string]int `json:"expert_counts"`
}

// ToJSON converts the model to JSON bytes
func (d *Department) ToJSON() ([]byte, error) {
	return json.Marshal(d)
}

// FromJSON parses JSON bytes into Department
func (d *Department) FromJSON(data []byte) error {
	return json.Unmarshal(data, d)
}

// ToJSON converts the model to JSON bytes
func (e *Expert) ToJSON() ([]byte, error) {
	return json.Marshal(e)
}

// FromJSON parses JSON bytes into Expert
func (e *Expert) FromJSON(data []byte) error {
	return json.Unmarshal(data, e)
}

// ToJSON converts the model to JSON bytes
func (p *Patient) ToJSON() ([]byte, error) {
	return json.Marshal(p)
}

// FromJSON parses JSON bytes into Patient
func (p *Patient) FromJSON(data []byte) error {
	return json.Unmarshal(data, p)
}

// ToJSON converts the model to JSON bytes
func (m *MDTApplication) ToJSON() ([]byte, error) {
	return json.Marshal(m)
}

// FromJSON parses JSON bytes into MDTApplication
func (m *MDTApplication) FromJSON(data []byte) error {
	return json.Unmarshal(data, m)
}

// ToJSON converts the model to JSON bytes
func (s *ScheduleSlot) ToJSON() ([]byte, error) {
	return json.Marshal(s)
}

// FromJSON parses JSON bytes into ScheduleSlot
func (s *ScheduleSlot) FromJSON(data []byte) error {
	return json.Unmarshal(data, s)
}
