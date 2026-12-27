package psychsexualadapter

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"

	"psychsexual"
)

// CausalLogEntry represents a structured causal telemetry record for Psychosexual Runtime.
type CausalLogEntry struct {
	EventType       string                   `json:"event_type"`
	CausalID        string                   `json:"causal_id"`
	SourceEventID   string                   `json:"source_event_id,omitempty"`
	MechanismID     string                   `json:"mechanism_id,omitempty"`
	WorldTime       int64                    `json:"world_time"`
	AgentID         string                   `json:"agent_id"`
	TargetID        string                   `json:"target_id,omitempty"`
	Mode            string                   `json:"mode"`
	IntegrationMode string                   `json:"integration_mode,omitempty"`
	Context         map[string]any           `json:"context,omitempty"`
	StateBefore     *psychsexual.State       `json:"state_before,omitempty"`
	StateAfter      *psychsexual.State       `json:"state_after,omitempty"`
	State           *psychsexual.State       `json:"state,omitempty"`
	Metrics         *psychsexual.StepMetrics `json:"metrics,omitempty"`
	Breakdown       map[string]float64       `json:"breakdown,omitempty"`
	ProposedDelta   any                      `json:"proposed_delta,omitempty"`
	CommittedDelta  any                      `json:"committed_delta,omitempty"`
	Reason          string                   `json:"reason,omitempty"`
	Intent          string                   `json:"intent,omitempty"`
	BlockReason     string                   `json:"block_reason,omitempty"`
	ExecutionStatus string                   `json:"execution_status,omitempty"`
	Details         map[string]any           `json:"details,omitempty"`
}

// RuntimeStats aggregates all required summary counters for Phase 3.7A-1.
type RuntimeStats struct {
	InitializedAgents       int            `json:"initialized_agents"`
	EligibleAgents          int            `json:"eligible_agents"`
	StateUpdateCount        int64          `json:"state_update_count"`
	StimulusEventCount      int64          `json:"stimulus_event_count"`
	DuplicateStimulusCount  int64          `json:"duplicate_stimulus_count"`
	DriveEvaluationCount    int64          `json:"drive_evaluation_count"`
	DriveActivationCount    int64          `json:"drive_activation_count"`
	ThresholdCrossingCount  int64          `json:"threshold_crossing_count"`
	IntentEvaluationCount   int64          `json:"intent_evaluation_count"`
	IntentDistribution      map[string]int64 `json:"intent_distribution"`
	BlockReasonDistribution map[string]int64 `json:"block_reason_distribution"`
	InputSourceDistribution map[string]int64 `json:"input_source_distribution"`
	StateRangeViolations    int64          `json:"state_range_violations"`
	PersistenceRestoreCount int64          `json:"persistence_restore_count"`
	ExecutedIntimacyActions int64          `json:"executed_intimacy_actions"`

	// Phase 3.7A-2 Active Motivation Integration counters
	CompetitionCount          int64 `json:"competition_count"`
	CompetitionWins           int64 `json:"competition_wins"`
	CounterfactualActionChg   int64 `json:"counterfactual_action_changes"`
	CounterfactualTargetChg   int64 `json:"counterfactual_target_changes"`
	ExecutedProbeCount        int64 `json:"executed_probe_count"`
	ExecutedInitiateCount     int64 `json:"executed_initiate_count"`
	ExecutedFantasyCount      int64 `json:"executed_fantasy_count"`
	ExecutedWithdrawCount     int64 `json:"executed_withdraw_count"`
	ActiveRejectedCount       int64 `json:"active_rejected_count"`
	ActiveBlockedCount        int64 `json:"active_blocked_count"`
	FeedbackAppliedCount      int64 `json:"feedback_applied_count"`

	// Full-lifecycle CausalID cumulative funnel counters (untruncated across 30/90d)
	CausalUniqueCount          int64 `json:"causal_unique_count"`
	CausalProposedCount        int64 `json:"causal_proposed_count"`
	CausalCompletedCount       int64 `json:"causal_completed_count"`
	CausalRejectedCount        int64 `json:"causal_rejected_count"`
	CausalBlockedCount         int64 `json:"causal_blocked_count"`
	CausalRelationChangedCount int64 `json:"causal_relation_changed_count"`
}

// TelemetrySink manages bounded in-memory logs and optional streaming JSONL output.
type TelemetrySink struct {
	mu              sync.Mutex
	enabled         bool
	level           string // "Summary", "Trace", "Debug"
	seq             int64
	recent          []CausalLogEntry
	maxRecent       int
	streamFile      *os.File
	stateTransitions []CausalLogEntry
	maxTransitions  int
}

func NewTelemetrySink(enabled bool, level string) *TelemetrySink {
	if level == "" {
		level = "Trace"
	}
	return &TelemetrySink{
		enabled:        enabled,
		level:          level,
		maxRecent:      4000,
		maxTransitions: 4000,
	}
}

func (s *TelemetrySink) SetStreamFile(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.streamFile != nil {
		_ = s.streamFile.Close()
		s.streamFile = nil
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	s.streamFile = f
	return nil
}

func (s *TelemetrySink) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.streamFile != nil {
		_ = s.streamFile.Close()
		s.streamFile = nil
	}
}

func (s *TelemetrySink) NextCausalID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	return fmt.Sprintf("ps_%06d", s.seq)
}

func (s *TelemetrySink) shouldRecord(eventType string) bool {
	if !s.enabled {
		return false
	}
	switch s.level {
	case "Summary":
		return eventType == "PsychSexualInitialized" || eventType == "PsychSexualDriveActivated"
	case "Trace":
		return eventType != "PsychSexualDebugStep"
	default: // "Debug"
		return true
	}
}

func (s *TelemetrySink) Emit(entry CausalLogEntry) {
	if !s.shouldRecord(entry.EventType) {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry.CausalID == "" {
		s.seq++
		entry.CausalID = fmt.Sprintf("ps_%06d", s.seq)
	}
	if s.streamFile != nil {
		if raw, err := json.Marshal(entry); err == nil {
			_, _ = s.streamFile.Write(append(raw, '\n'))
		}
	}
	s.recent = append(s.recent, entry)
	if len(s.recent) > s.maxRecent {
		s.recent = s.recent[len(s.recent)-s.maxRecent:]
	}
	if entry.EventType == "PsychSexualStateChanged" {
		s.stateTransitions = append(s.stateTransitions, entry)
		if len(s.stateTransitions) > s.maxTransitions {
			s.stateTransitions = s.stateTransitions[len(s.stateTransitions)-s.maxTransitions:]
		}
	}
}

func (s *TelemetrySink) Recent() []CausalLogEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]CausalLogEntry, len(s.recent))
	copy(out, s.recent)
	return out
}

func (s *TelemetrySink) StateTransitions() []CausalLogEntry {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]CausalLogEntry, len(s.stateTransitions))
	copy(out, s.stateTransitions)
	return out
}
