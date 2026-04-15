package csp

import (
	"fmt"
	"strings"

	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/models"
)

// ConstraintType defines if a constraint is hard or soft
type ConstraintType int

const (
	Hard ConstraintType = iota
	Soft
)

// Constraint is the interface for all CSP constraints
type Constraint interface {
	Type() ConstraintType
	IsSatisfied(assignment map[string]DomainValue) bool
	Description() string
	Priority() int // For soft constraints, lower = higher priority
}

// ConstraintBase provides common functionality
type ConstraintBase struct {
	constraintType ConstraintType
	description    string
	priority       int
}

// Base implementation
func (cb *ConstraintBase) Type() ConstraintType { return cb.constraintType }
func (cb *ConstraintBase) Description() string { return cb.description }
func (cb *ConstraintBase) Priority() int       { return cb.priority }

// ExpertExclusiveConstraint ensures an expert is not double-booked
type ExpertExclusiveConstraint struct {
	ConstraintBase
	expertID  string
	assignments map[string]DomainValue // variableKey -> assigned value
}

func NewExpertExclusiveConstraint(expertID string) *ExpertExclusiveConstraint {
	return &ExpertExclusiveConstraint{
		ConstraintBase: ConstraintBase{
			constraintType: Hard,
			description:    fmt.Sprintf("Expert %s cannot be in two places at once", expertID),
			priority:       0,
		},
		expertID:    expertID,
		assignments: make(map[string]DomainValue),
	}
}

func (c *ExpertExclusiveConstraint) IsSatisfied(assignment map[string]DomainValue) bool {
	// Collect all assignments for this expert
	var usedSlots []string
	for varKey, val := range assignment {
		if strings.Contains(varKey, "_"+c.expertID) || strings.HasPrefix(varKey, c.expertID+"_") {
			slotKey := val.SlotID()
			for _, used := range usedSlots {
				if used == slotKey {
					return false // Same expert, same time slot
				}
			}
			usedSlots = append(usedSlots, slotKey)
		}
	}
	return true
}

// DepartmentAvailabilityConstraint ensures scheduling happens during department hours
type DepartmentAvailabilityConstraint struct {
	ConstraintBase
	departmentID  string
	availableSlots map[string]bool
}

func NewDepartmentAvailabilityConstraint(deptID string, dept models.Department) *DepartmentAvailabilityConstraint {
	slots := make(map[string]bool)
	for _, slot := range dept.AvailableTimeSlots {
		slots[fmt.Sprintf("%s_%s", slot.Date, slot.StartTime)] = true
	}
	return &DepartmentAvailabilityConstraint{
		ConstraintBase: ConstraintBase{
			constraintType: Hard,
			description:    fmt.Sprintf("Scheduling must be within department %s available hours", deptID),
			priority:       0,
		},
		departmentID:  deptID,
		availableSlots: slots,
	}
}

func (c *DepartmentAvailabilityConstraint) IsSatisfied(assignment map[string]DomainValue) bool {
	for _, val := range assignment {
		slotKey := val.SlotID()
		if !c.availableSlots[slotKey] {
			return false
		}
	}
	return true
}

// ExamCompletionConstraint ensures all required exams are completed before MDT
type ExamCompletionConstraint struct {
	ConstraintBase
	patientID   string
	requiredExams map[string]bool // exam types that must be completed
	examRecords  []models.ExamRecord
}

func NewExamCompletionConstraint(patientID string, requiredExams []string, records []models.ExamRecord) *ExamCompletionConstraint {
	examMap := make(map[string]bool)
	for _, exam := range requiredExams {
		examMap[exam] = true
	}
	return &ExamCompletionConstraint{
		ConstraintBase: ConstraintBase{
			constraintType: Hard,
			description:    fmt.Sprintf("Patient %s must have all required exams completed", patientID),
			priority:       0,
		},
		patientID:    patientID,
		requiredExams: examMap,
		examRecords:  records,
	}
}

func (c *ExamCompletionConstraint) IsSatisfied(assignment map[string]DomainValue) bool {
	// Check if any slot is assigned to this patient
	patientAssigned := false
	for varKey := range assignment {
		if strings.Contains(varKey, c.patientID) {
			patientAssigned = true
			break
		}
	}

	if !patientAssigned {
		return true // No assignment yet, constraint not violated
	}

	// Check all required exams are completed
	for _, record := range c.examRecords {
		if record.PatientID == c.patientID {
			if record.Status == "completed" {
				delete(c.requiredExams, record.ExamType)
			}
		}
	}

	return len(c.requiredExams) == 0
}

// MDTMinDurationConstraint ensures minimum consultation duration
type MDTMinDurationConstraint struct {
	ConstraintBase
	minDurationMinutes int
}

func NewMDTMinDurationConstraint(minMinutes int) *MDTMinDurationConstraint {
	return &MDTMinDurationConstraint{
		ConstraintBase: ConstraintBase{
			constraintType: Soft,
			description:    fmt.Sprintf("MDT consultation should last at least %d minutes", minMinutes),
			priority:       1,
		},
		minDurationMinutes: minMinutes,
	}
}

func (c *MDTMinDurationConstraint) IsSatisfied(assignment map[string]DomainValue) bool {
	// For this implementation, we assume all slots meet minimum duration
	// This is a soft constraint for preference
	return true
}

// ExpertAttendanceConstraint ensures expert is present on scheduled date
type ExpertAttendanceConstraint struct {
	ConstraintBase
	expertID          string
	attendanceSchedule map[string]bool // dates expert is available
}

func NewExpertAttendanceConstraint(expertID string, attendance []string) *ExpertAttendanceConstraint {
	schedule := make(map[string]bool)
	for _, date := range attendance {
		schedule[date] = true
	}
	return &ExpertAttendanceConstraint{
		ConstraintBase: ConstraintBase{
			constraintType: Hard,
			description:    fmt.Sprintf("Expert %s must be present on the scheduled date", expertID),
			priority:       0,
		},
		expertID:          expertID,
		attendanceSchedule: schedule,
	}
}

func (c *ExpertAttendanceConstraint) IsSatisfied(assignment map[string]DomainValue) bool {
	for varKey, val := range assignment {
		if strings.Contains(varKey, "_"+c.expertID) || strings.HasPrefix(varKey, c.expertID+"_") {
			if !c.attendanceSchedule[val.Date] {
				return false
			}
		}
	}
	return true
}

// UrgencyPriorityConstraint prefers scheduling urgent cases earlier (soft constraint)
type UrgencyPriorityConstraint struct {
	ConstraintBase
	appUrgency    int
	targetAppID   string
}

func NewUrgencyPriorityConstraint(appID string, urgency int) *UrgencyPriorityConstraint {
	return &UrgencyPriorityConstraint{
		ConstraintBase: ConstraintBase{
			constraintType: Soft,
			description:    fmt.Sprintf("Urgent application %s should be scheduled sooner", appID),
			priority:       urgency, // Lower priority number = higher urgency preference
		},
		appUrgency:  urgency,
		targetAppID: appID,
	}
}

func (c *UrgencyPriorityConstraint) IsSatisfied(assignment map[string]DomainValue) bool {
	// This is a soft constraint - always satisfied but affects optimization
	return true
}

// PreferredTimeConstraint prefers patient's preferred time windows (soft constraint)
type PreferredTimeConstraint struct {
	ConstraintBase
	patientID       string
	preferredSlots  map[string]bool
}

func NewPreferredTimeConstraint(patientID string, preferred []models.TimeSlot) *PreferredTimeConstraint {
	slots := make(map[string]bool)
	for _, slot := range preferred {
		slots[fmt.Sprintf("%s_%s", slot.Date, slot.StartTime)] = true
	}
	return &PreferredTimeConstraint{
		ConstraintBase: ConstraintBase{
			constraintType: Soft,
			description:    fmt.Sprintf("Patient %s prefers their preferred time windows", patientID),
			priority:       2,
		},
		patientID:      patientID,
		preferredSlots: slots,
	}
}

func (c *PreferredTimeConstraint) IsSatisfied(assignment map[string]DomainValue) bool {
	// Check if assigned slots match preferences
	for varKey, val := range assignment {
		if strings.Contains(varKey, c.patientID) {
			if !c.preferredSlots[val.SlotID()] {
				return false
			}
		}
	}
	return true
}