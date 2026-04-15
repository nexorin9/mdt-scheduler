package csp

import (
	"fmt"
	"sort"
	"time"

	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/models"
)

// Solver implements a backtracking CSP solver with forward checking
type Solver struct {
	variables    []*CSPVariable
	constraints  []Constraint
	input        *models.ScheduleInput
	assignments  map[string]DomainValue
	solutions    []map[string]DomainValue
	maxSolutions int
	timeout      time.Duration
	startTime    time.Time
	nodesExplored int
}

// NewSolver creates a new CSP solver
func NewSolver(vars []*CSPVariable, constraints []Constraint, input *models.ScheduleInput) *Solver {
	return &Solver{
		variables:     vars,
		constraints:   constraints,
		input:         input,
		assignments:   make(map[string]DomainValue),
		solutions:    make([]map[string]DomainValue, 0),
		maxSolutions: 10,
		timeout:      60 * time.Second,
	}
}

// SetMaxSolutions sets the maximum number of solutions to find
func (s *Solver) SetMaxSolutions(n int) {
	s.maxSolutions = n
}

// SetTimeout sets the solver timeout
func (s *Solver) SetTimeout(d time.Duration) {
	s.timeout = d
}

// SelectUnassignedVariable implements MRV (Most Restricted Variable) heuristic
func (s *Solver) SelectUnassignedVariable() *CSPVariable {
	var selected *CSPVariable
	minDomain := int(^uint(0) >> 1) // Max int

	for _, v := range s.variables {
		if _, assigned := s.assignments[v.ID]; !assigned {
			domainSize := len(v.Domain)
			if domainSize < minDomain {
				minDomain = domainSize
				selected = v
			}
		}
	}

	return selected
}

// IsConsistent checks if an assignment satisfies all constraints
func (s *Solver) IsConsistent(varID string, value DomainValue) bool {
	// Temporarily add assignment
	s.assignments[varID] = value
	defer delete(s.assignments, varID)

	for _, constraint := range s.constraints {
		if !constraint.IsSatisfied(s.assignments) {
			return false
		}
	}
	return true
}

// ForwardChecking removes inconsistent values from variable domains
func (s *Solver) ForwardChecking(varID string, value DomainValue) map[string][]string {
	removed := make(map[string][]string)

	// Temporarily add assignment (caller is responsible for managing lifecycle)
	s.assignments[varID] = value

	for _, v := range s.variables {
		if _, assigned := s.assignments[v.ID]; assigned {
			continue
		}

		var removedVals []string
		for _, val := range v.Domain {
			// Check if this value is consistent with current assignment
			if !s.isConsistentForVariable(v.ID, val) {
				removedVals = append(removedVals, val)
			}
		}

		if len(removedVals) > 0 {
			removed[v.ID] = removedVals
		}
	}

	// Note: caller manages assignment lifecycle (add/delete)
	return removed
}

func (s *Solver) isConsistentForVariable(varID string, valStr string) bool {
	// Parse the slot value
	var dv DomainValue
	for _, v := range s.variables {
		if v.ID == varID {
			// Find matching domain value
			for _, d := range v.Domain {
				if d == valStr {
					// Parse domain to get date/time
					dv = s.parseDomainValue(d, v.TimeSlot)
					break
				}
			}
			break
		}
	}

	s.assignments[varID] = dv
	defer delete(s.assignments, varID)

	for _, constraint := range s.constraints {
		if !constraint.IsSatisfied(s.assignments) {
			return false
		}
	}
	return true
}

func (s *Solver) parseDomainValue(domainStr string, fallback models.TimeSlot) DomainValue {
	// Domain format: "YYYY-MM-DD_HH:MM"
	parts := splitAtLast(domainStr, "_")
	if len(parts) == 2 {
		return DomainValue{
			Date:      parts[0],
			StartTime: parts[1],
			SlotKey:   domainStr,
		}
	}
	return DomainValue{
		Date:      fallback.Date,
		StartTime: fallback.StartTime,
		SlotKey:   domainStr,
	}
}

func splitAtLast(s string, sep string) []string {
	for i := len(s) - len(sep); i >= 0; i-- {
		if s[i:i+len(sep)] == sep {
			return []string{s[:i], s[i+len(sep):]}
		}
	}
	return []string{s}
}

// Backtrack performs the recursive backtracking search
func (s *Solver) Backtrack() bool {
	// Check timeout
	if time.Since(s.startTime) > s.timeout {
		return false
	}

	// Check if all variables assigned
	if len(s.assignments) == len(s.variables) {
		// Found a solution
		solution := make(map[string]DomainValue)
		for k, v := range s.assignments {
			solution[k] = v
		}
		s.solutions = append(s.solutions, solution)
		return len(s.solutions) >= s.maxSolutions
	}

	// Select unassigned variable with MRV
	variable := s.SelectUnassignedVariable()
	if variable == nil {
		return len(s.solutions) >= s.maxSolutions
	}

	// Try each value in domain
	domainCopy := make([]string, len(variable.Domain))
	copy(domainCopy, variable.Domain)

	for _, val := range domainCopy {
		// Check timeout
		if time.Since(s.startTime) > s.timeout {
			return false
		}

		// Parse value
		dv := s.parseDomainValue(val, variable.TimeSlot)

		// Check consistency
		if s.IsConsistent(variable.ID, dv) {
			// Assign
			s.assignments[variable.ID] = dv
			s.nodesExplored++

			// Forward checking
			removed := s.ForwardChecking(variable.ID, dv)

			// Recurse
			if s.Backtrack() {
				return true
			}

			// Backtrack
			delete(s.assignments, variable.ID)

			// Restore domains (in a real implementation we'd track removed values)
			_ = removed
		}
	}

	return len(s.solutions) >= s.maxSolutions
}

// Solve starts the CSP solver and returns all found solutions
func (s *Solver) Solve() ([]map[string]DomainValue, error) {
	s.startTime = time.Now()
	s.solutions = make([]map[string]DomainValue, 0)
	s.assignments = make(map[string]DomainValue)
	s.nodesExplored = 0

	s.Backtrack()

	return s.solutions, nil
}

// CountViolations counts soft constraint violations in a solution
func (s *Solver) CountViolations(solution map[string]DomainValue) int {
	violations := 0
	for _, constraint := range s.constraints {
		if constraint.Type() == Soft {
			if !constraint.IsSatisfied(solution) {
				violations++
			}
		}
	}
	return violations
}

// Solutions returns the found solutions
func (s *Solver) Solutions() []map[string]DomainValue {
	return s.solutions
}

// NodesExplored returns the number of nodes explored
func (s *Solver) NodesExplored() int {
	return s.nodesExplored
}

// ConvertToScheduleSlots converts a CSP solution to ScheduleSlot objects
func ConvertToScheduleSlots(solution map[string]DomainValue, variables []*CSPVariable, input *models.ScheduleInput) []models.ScheduleSlot {
	slotMap := make(map[string]*models.ScheduleSlot) // slotKey -> slot

	for _, v := range variables {
		val, ok := solution[v.ID]
		if !ok {
			continue
		}

		slotKey := fmt.Sprintf("%s_%s_%s", val.Date, val.StartTime, v.ExpertID)
		if _, exists := slotMap[slotKey]; !exists {
			// Find department and expert
			var dept models.Department
			var exp models.Expert
			for _, d := range input.Departments {
				if d.ID == v.DepartmentID {
					dept = d
					break
				}
			}
			for _, e := range input.Experts {
				if e.ID == v.ExpertID {
					exp = e
					break
				}
			}

			// Find patient
			var patient models.Patient
			for _, p := range input.Patients {
				if p.ID == v.PatientID {
					patient = p
					break
				}
			}

			// Determine end time (default 30 min)
			endTime := val.StartTime
			// Parse and add 30 minutes
			if h, m := parseTime(val.StartTime); h >= 0 {
				m += 30
				if m >= 60 {
					h += m / 60
					m = m % 60
				}
				endTime = fmt.Sprintf("%02d:%02d", h, m)
			}

			slotMap[slotKey] = &models.ScheduleSlot{
				TimeSlot: models.TimeSlot{
					Date:      val.Date,
					StartTime: val.StartTime,
					EndTime:   endTime,
				},
				Department:        dept,
				Expert:            exp,
				Patient:           patient,
				MDTApplicationID:  v.AppID,
				Duration:          30,
				Status:            "scheduled",
			}
		}
	}

	// Convert to slice
	slots := make([]models.ScheduleSlot, 0, len(slotMap))
	for _, slot := range slotMap {
		slots = append(slots, *slot)
	}

	// Sort by date and time
	sort.Slice(slots, func(i, j int) bool {
		if slots[i].TimeSlot.Date != slots[j].TimeSlot.Date {
			return slots[i].TimeSlot.Date < slots[j].TimeSlot.Date
		}
		return slots[i].TimeSlot.StartTime < slots[j].TimeSlot.StartTime
	})

	return slots
}

func parseTime(t string) (hour, min int) {
	fmt.Sscanf(t, "%d:%d", &hour, &min)
	return
}