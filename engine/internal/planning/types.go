package planning

import "between-mountains/engine/internal/behavior"

type ScheduleSourceType string

const (
	SrcRoutine    ScheduleSourceType = "routine"
	SrcNeed       ScheduleSourceType = "need"
	SrcWork       ScheduleSourceType = "work"
	SrcLifeGoal   ScheduleSourceType = "life_goal"
	SrcHobby      ScheduleSourceType = "hobby"
	SrcSocial     ScheduleSourceType = "social"
	SrcCourtship  ScheduleSourceType = "courtship"
	SrcCommitment ScheduleSourceType = "commitment"
	SrcAdHoc      ScheduleSourceType = "ad_hoc"
)

type CommitmentLevel string

const (
	CommitHard     CommitmentLevel = "hard"
	CommitSoft     CommitmentLevel = "soft"
	CommitFlexible CommitmentLevel = "flexible"
)

type ScheduleEntryStatus string

const (
	SchedTentative SchedEntryStatus = "tentative"
	SchedConfirmed SchedEntryStatus = "confirmed"
	SchedActive    SchedEntryStatus = "active"
	SchedCompleted SchedEntryStatus = "completed"
	SchedDeferred  SchedEntryStatus = "deferred"
	SchedCancelled SchedEntryStatus = "cancelled"
	SchedSkipped   SchedEntryStatus = "skipped"
)

// Keep alias for clean naming
type SchedEntryStatus = ScheduleEntryStatus

type ScheduleEntry struct {
	EntryID             string              `json:"entry_id"`
	AgentID             string              `json:"agent_id"`
	SourceType          ScheduleSourceType  `json:"source_type"`
	SourceID            string              `json:"source_id,omitempty"`
	ActionType          behavior.ActionType `json:"action_type"`
	Title               string              `json:"title"`
	EarliestStart       int64               `json:"earliest_start"`
	PreferredStart      int64               `json:"preferred_start"`
	LatestStart         int64               `json:"latest_start"`
	ExpectedDuration    int64               `json:"expected_duration"`
	EstimatedTravelTime int64               `json:"estimated_travel_time"`
	LocationID          string              `json:"location_id"`
	Flexibility         float64             `json:"flexibility"`
	CommitmentLevel     CommitmentLevel     `json:"commitment_level"`
	Priority            float64             `json:"priority"`
	RequiredParticipants []string           `json:"required_participants,omitempty"`
	Status              ScheduleEntryStatus `json:"status"`
	ConflictWith        string              `json:"conflict_with,omitempty"`
	CreatedAt           int64               `json:"created_at"`
	UpdatedAt           int64               `json:"updated_at"`
}

type FailureClassification string

const (
	FailNone               FailureClassification = ""
	FailForgot             FailureClassification = "forgot"
	FailChangedMind        FailureClassification = "changed_mind"
	FailAvoidance          FailureClassification = "avoidance"
	FailHigherPriorityGoal FailureClassification = "higher_priority_goal"
	FailUnwilling          FailureClassification = "unwilling"
	FailUrgentNeed         FailureClassification = "urgent_need"
	FailTaskConflict       FailureClassification = "task_conflict"
	FailWeather            FailureClassification = "weather"
	FailTravelOverrun      FailureClassification = "travel_overrun"
	FailPathfinding        FailureClassification = "pathfinding_failure"
	FailStateMachine       FailureClassification = "state_machine_error"
	FailTimeStepSkipped    FailureClassification = "timestep_skipped"
	FailEarlyCancel        FailureClassification = "early_cancel"
	FailRescheduled        FailureClassification = "rescheduled"
	FailMutualEnd          FailureClassification = "mutual_end"
	FailBothAbsent         FailureClassification = "both_absent"
)

type NegotiationOutcome string

const (
	NegAccepted        NegotiationOutcome = "Accept"
	NegDeclined        NegotiationOutcome = "Decline"
	NegNeedTime        NegotiationOutcome = "NeedTime"
	NegCounterProposal NegotiationOutcome = "CounterProposal"
	NegCancelled       NegotiationOutcome = "Cancel"
)

type PlanningProfile struct {
	AgentID              string  `json:"agent_id"`
	Conscientiousness    float64 `json:"conscientiousness"`
	Impulsivity          float64 `json:"impulsivity"`
	PersonalSpaceRatio   float64 `json:"personal_space_ratio"`
	AdvanceHorizonDays   int     `json:"advance_horizon_days"`
	PlanningConfidence   float64 `json:"planning_confidence"`
	LearnedDurations     map[behavior.ActionType]int64 `json:"learned_durations,omitempty"`
}

type PlanAdjustment struct {
	Timestamp int64  `json:"timestamp"`
	AgentID   string `json:"agent_id"`
	EntryID   string `json:"entry_id"`
	Action    string `json:"action"` // Plan, Replan, Defer, Cancel, Replace
	Reason    string `json:"reason"`
}

type DepartureCandidate struct {
	CommitmentID string
	LocationID   string
	Reason       string
	Utility      float64
	TravelSec    int64
	Urgent       bool
}

type PlanningStats struct {
	TotalScheduleEntries   int64                           `json:"total_schedule_entries"`
	NegotiationsProposed   int64                           `json:"negotiations_proposed"`
	NegotiationsAccepted   int64                           `json:"negotiations_accepted"`
	NegotiationsCountered  int64                           `json:"negotiations_countered"`
	NegotiationsDeclined   int64                           `json:"negotiations_declined"`
	EarlyCancellations     int64                           `json:"early_cancellations"`
	RescheduledCount       int64                           `json:"rescheduled_count"`
	ScheduleConflicts      int64                           `json:"schedule_conflicts"`
	PlanAdjustments        int64                           `json:"plan_adjustments"`
	FailureCounts          map[FailureClassification]int64 `json:"failure_counts"`
}

type AgentScheduleView struct {
	AgentID     string            `json:"agent_id"`
	Profile     PlanningProfile   `json:"profile"`
	Entries     []*ScheduleEntry  `json:"entries"`
	Adjustments []PlanAdjustment  `json:"adjustments"`
}
