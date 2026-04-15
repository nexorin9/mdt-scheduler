package csp

import (
	"fmt"

	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/models"
)

// CSPVariable represents a variable in the CSP problem
type CSPVariable struct {
	ID           string   // Unique variable ID
	PatientID    string   // Patient this variable is for
	AppID        string   // MDT Application ID
	DepartmentID string   // Target department
	ExpertID     string   // Assigned expert
	TimeSlot     models.TimeSlot
	Domain       []string // Possible values (slot identifiers)
}

// VariableKey returns a unique key for this variable
func (v *CSPVariable) VariableKey() string {
	return fmt.Sprintf("%s_%s_%s", v.PatientID, v.DepartmentID, v.ExpertID)
}

// DomainValue represents a possible value for a CSP variable
type DomainValue struct {
	Date     string
	StartTime string
	EndTime   string
	SlotKey   string // Unique identifier for this slot
}

// SlotID generates a unique slot ID
func (dv DomainValue) SlotID() string {
	return fmt.Sprintf("%s_%s", dv.Date, dv.StartTime)
}

// BuildVariables constructs CSP variables from schedule input
func BuildVariables(input *models.ScheduleInput) []*CSPVariable {
	var vars []*CSPVariable

	// Build department available slots lookup
	deptSlots := make(map[string][]models.TimeSlot)
	for _, dept := range input.Departments {
		deptSlots[dept.ID] = dept.AvailableTimeSlots
	}

	// Build expert-to-department lookup
	expertDepts := make(map[string][]string)
	for _, exp := range input.Experts {
		expertDepts[exp.ID] = exp.DepartmentIDs
	}

	// For each application, create variables for each requested department/expert combination
	for _, app := range input.Applications {
		if app.Status != "pending" {
			continue // Only schedule pending applications
		}

		patient := findPatient(input.Patients, app.PatientID)
		if patient == nil {
			continue
		}

		// Get required departments for this patient
		for _, deptID := range app.RequestedDepartments {
			// Get available slots for this department
			slots, ok := deptSlots[deptID]
			if !ok || len(slots) == 0 {
				continue
			}

			// Find experts belonging to this department
			for _, exp := range input.Experts {
				if !sliceContains(exp.DepartmentIDs, deptID) {
					continue
				}

				// Filter slots based on expert attendance
				var validSlots []string
				for _, slot := range slots {
					if sliceContains(exp.AttendanceSchedule, slot.Date) {
						validSlots = append(validSlots, fmt.Sprintf("%s_%s", slot.Date, slot.StartTime))
					}
				}

				if len(validSlots) == 0 {
					continue
				}

				// Create CSP variable
				var ts models.TimeSlot
				for _, s := range slots {
					ts = s
					break
				}

				v := &CSPVariable{
					ID:           fmt.Sprintf("var_%s_%s_%s", app.ID, deptID, exp.ID),
					PatientID:    patient.ID,
					AppID:        app.ID,
					DepartmentID: deptID,
					ExpertID:     exp.ID,
					TimeSlot:     ts,
					Domain:       validSlots,
				}
				vars = append(vars, v)
			}
		}
	}

	return vars
}

// findPatient finds a patient by ID
func findPatient(patients []models.Patient, id string) *models.Patient {
	for _, p := range patients {
		if p.ID == id {
			return &p
		}
	}
	return nil
}

// sliceContains checks if a slice contains a string
func sliceContains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}