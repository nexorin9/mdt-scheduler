package server

import (
	"time"

	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/csp"
	"github.com/CCAUTORESEARCH/mdt-scheduler/internal/models"
)

// ProgressSolver wraps a CSP solver with progress reporting capabilities
type ProgressSolver struct {
	solver      *csp.Solver
	solverID    string
	progressCh  chan *SolveProgress
	updateFreq  int // Update frequency (every N nodes)
	startTime   time.Time
}

// NewProgressSolver creates a new progress-tracking solver
func NewProgressSolver(solverID string, vars []*csp.CSPVariable, constraints []csp.Constraint, input *models.ScheduleInput) *ProgressSolver {
	solver := csp.NewSolver(vars, constraints, input)
	return &ProgressSolver{
		solver:     solver,
		solverID:   solverID,
		progressCh: make(chan *SolveProgress, 10),
		updateFreq: 100, // Update every 100 nodes
		startTime:  time.Now(),
	}
}

// SetMaxSolutions sets the max solutions
func (p *ProgressSolver) SetMaxSolutions(n int) {
	p.solver.SetMaxSolutions(n)
}

// SetTimeout sets the timeout
func (p *ProgressSolver) SetTimeout(d time.Duration) {
	p.solver.SetTimeout(d)
}

// SetUpdateFreq sets how often progress updates are sent
func (p *ProgressSolver) SetUpdateFreq(freq int) {
	p.updateFreq = freq
}

// Solve starts the solving process with progress reporting
func (p *ProgressSolver) Solve() ([]map[string]csp.DomainValue, error) {
	// Start progress reporter
	go p.reportProgress()

	// Start the actual solve in a goroutine
	solutionsCh := make(chan []map[string]csp.DomainValue)
	errorCh := make(chan error)

	go func() {
		solutions, err := p.solver.Solve()
		if err != nil {
			errorCh <- err
			return
		}
		solutionsCh <- solutions
	}()

	// Wait for completion or send progress updates
	select {
	case solutions := <-solutionsCh:
		// Send final progress
		p.progressCh <- &SolveProgress{
			NodesExplored: p.solver.NodesExplored(),
			Solutions:     len(solutions),
			Elapsed:       time.Since(p.startTime).String(),
			Phase:         "complete",
		}
		return solutions, nil
	case err := <-errorCh:
		return nil, err
	}
}

// reportProgress periodically sends progress updates
func (p *ProgressSolver) reportProgress() {
	ticker := time.NewTicker(500 * time.Millisecond) // Progress bar update every 500ms
	defer ticker.Stop()

	phase := "searching"
	for {
		select {
		case <-ticker.C:
			progress := &SolveProgress{
				NodesExplored: p.solver.NodesExplored(),
				Solutions:     len(p.solver.Solutions()),
				Elapsed:       time.Since(p.startTime).String(),
				Phase:         phase,
			}
			BroadcastProgress(p.solverID, progress)
		case progress := <-p.progressCh:
			BroadcastProgress(p.solverID, progress)
			if progress.Phase == "complete" {
				return
			}
		}
	}
}

// NodesExplored returns the number of nodes explored
func (p *ProgressSolver) NodesExplored() int {
	return p.solver.NodesExplored()
}

// CountViolations counts violations for a solution
func (p *ProgressSolver) CountViolations(solution map[string]csp.DomainValue) int {
	return p.solver.CountViolations(solution)
}
