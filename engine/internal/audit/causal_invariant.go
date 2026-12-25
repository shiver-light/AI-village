package audit

import (
	"fmt"
	"math"
	"sync"
)

// CausalTrace records a real causal link from event/state -> appraisal/emotion/need -> decision -> execution -> learning.
// It never uses random text generation or simulation RNG.
type CausalTrace struct {
	TraceID              string             `json:"trace_id"`
	WorldTick            int64              `json:"world_tick"`
	SimulatedAt          int64              `json:"simulated_at"`
	AgentID              string             `json:"agent_id"`
	TargetIDs            []string           `json:"target_ids,omitempty"`
	RootEventID          string             `json:"root_event_id,omitempty"`
	ParentTraceIDs       []string           `json:"parent_trace_ids,omitempty"`
	RelevantObservation  string             `json:"relevant_observation,omitempty"`
	BeliefChanges        map[string]float64 `json:"belief_changes,omitempty"`
	AppraisalChanges     map[string]float64 `json:"appraisal_changes,omitempty"`
	EmotionChanges       map[string]float64 `json:"emotion_changes,omitempty"`
	NeedChanges          map[string]float64 `json:"need_changes,omitempty"`
	MotivationChanges    map[string]float64 `json:"motivation_changes,omitempty"`
	CandidateActions     []string           `json:"candidate_actions,omitempty"`
	UtilityContributions map[string]float64 `json:"utility_contributions,omitempty"`
	SelectedAction       string             `json:"selected_action,omitempty"`
	ExecutionResult      string             `json:"execution_result,omitempty"`
	ExperienceReferences []string           `json:"experience_references,omitempty"`
	MemoryReferences     []string           `json:"memory_references,omitempty"`
	LearningUpdates      []string           `json:"learning_updates,omitempty"`
}

// CausalRecorder is a bounded, queryable recorder for CausalTrace entries.
// Enabling or disabling it never touches any simulation RNG or decision outcome.
type CausalRecorder struct {
	mu      sync.RWMutex
	enabled bool
	maxKeep int
	seq     int64
	traces  []CausalTrace
}

func NewCausalRecorder(enabled bool, maxKeep int) *CausalRecorder {
	if maxKeep <= 0 {
		maxKeep = 2000
	}
	return &CausalRecorder{enabled: enabled, maxKeep: maxKeep}
}

func (r *CausalRecorder) SetEnabled(v bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.enabled = v
}

func (r *CausalRecorder) Enabled() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.enabled
}

func (r *CausalRecorder) Record(tr CausalTrace) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.enabled {
		return
	}
	r.seq++
	if tr.TraceID == "" {
		tr.TraceID = fmt.Sprintf("ct_%08d", r.seq)
	}
	r.traces = append(r.traces, tr)
	if len(r.traces) > r.maxKeep {
		r.traces = r.traces[len(r.traces)-r.maxKeep:]
	}
}

func (r *CausalRecorder) QueryByAgent(agentID string, limit int) []CausalTrace {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []CausalTrace
	for i := len(r.traces) - 1; i >= 0; i-- {
		if r.traces[i].AgentID == agentID {
			out = append(out, r.traces[i])
			if limit > 0 && len(out) >= limit {
				break
			}
		}
	}
	return out
}

func (r *CausalRecorder) QueryByEvent(eventID string) []CausalTrace {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []CausalTrace
	for _, tr := range r.traces {
		if tr.RootEventID == eventID {
			out = append(out, tr)
		}
	}
	return out
}

func (r *CausalRecorder) QueryByAction(action string, limit int) []CausalTrace {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []CausalTrace
	for i := len(r.traces) - 1; i >= 0; i-- {
		if r.traces[i].SelectedAction == action {
			out = append(out, r.traces[i])
			if limit > 0 && len(out) >= limit {
				break
			}
		}
	}
	return out
}

func (r *CausalRecorder) QueryByTimeRange(startSec, endSec int64) []CausalTrace {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []CausalTrace
	for _, tr := range r.traces {
		if tr.SimulatedAt >= startSec && tr.SimulatedAt <= endSec {
			out = append(out, tr)
		}
	}
	return out
}

func (r *CausalRecorder) Count() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.traces)
}

// InvariantMode controls how SimulationInvariantChecker handles violations.
type InvariantMode string

const (
	InvariantObserve          InvariantMode = "Observe"
	InvariantWarn             InvariantMode = "Warn"
	InvariantFailFastForTests InvariantMode = "FailFastForTests"
)

// InvariantViolation records a detected runtime invariant violation.
type InvariantViolation struct {
	InvariantID       string  `json:"invariant_id"`
	Tick              int64   `json:"tick"`
	AgentID           string  `json:"agent_id,omitempty"`
	ExpectedCondition string  `json:"expected_condition"`
	ActualCondition   string  `json:"actual_condition"`
	Severity          string  `json:"severity"`
	ReproductionSeed  int64   `json:"reproduction_seed"`
}

// SimulationInvariantChecker validates numerical, range, and reference invariants at runtime.
type SimulationInvariantChecker struct {
	mu         sync.RWMutex
	Mode       InvariantMode
	Seed       int64
	Violations []InvariantViolation
}

func NewInvariantChecker(mode InvariantMode, seed int64) *SimulationInvariantChecker {
	if mode == "" {
		mode = InvariantObserve
	}
	return &SimulationInvariantChecker{Mode: mode, Seed: seed}
}

func (c *SimulationInvariantChecker) CheckRange01(tick int64, agentID, prop string, val float64) {
	if math.IsNaN(val) || math.IsInf(val, 0) {
		c.record(InvariantViolation{
			InvariantID:       "INV_NUM_FINITE_" + prop,
			Tick:              tick,
			AgentID:           agentID,
			ExpectedCondition: "finite float64",
			ActualCondition:   fmt.Sprintf("%v", val),
			Severity:          "critical",
			ReproductionSeed:  c.Seed,
		})
		return
	}
	if val < -1e-6 || val > 1.0+1e-6 {
		c.record(InvariantViolation{
			InvariantID:       "INV_RANGE_01_" + prop,
			Tick:              tick,
			AgentID:           agentID,
			ExpectedCondition: "[0, 1]",
			ActualCondition:   fmt.Sprintf("%.6f", val),
			Severity:          "high",
			ReproductionSeed:  c.Seed,
		})
	}
}

func (c *SimulationInvariantChecker) CheckNonNegative(tick int64, agentID, prop string, val float64) {
	if math.IsNaN(val) || math.IsInf(val, 0) || val < -1e-6 {
		c.record(InvariantViolation{
			InvariantID:       "INV_NONNEG_" + prop,
			Tick:              tick,
			AgentID:           agentID,
			ExpectedCondition: ">= 0 and finite",
			ActualCondition:   fmt.Sprintf("%v", val),
			Severity:          "high",
			ReproductionSeed:  c.Seed,
		})
	}
}

func (c *SimulationInvariantChecker) record(v InvariantViolation) {
	c.mu.Lock()
	c.Violations = append(c.Violations, v)
	mode := c.Mode
	c.mu.Unlock()
	if mode == InvariantFailFastForTests {
		panic(fmt.Sprintf("invariant violation %s on agent %s tick %d: expected %s, got %s (seed=%d)",
			v.InvariantID, v.AgentID, v.Tick, v.ExpectedCondition, v.ActualCondition, v.ReproductionSeed))
	}
}

func (c *SimulationInvariantChecker) Count() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.Violations)
}
