package dyadiclab

// LifecycleStatus tracks the minimal lifecycle of durable/response-requiring actions.
type LifecycleStatus string

const (
	LifecycleProposed  LifecycleStatus = "Proposed"
	LifecyclePending   LifecycleStatus = "Pending"
	LifecycleAccepted  LifecycleStatus = "Accepted"
	LifecycleDeclined  LifecycleStatus = "Declined"
	LifecycleActive    LifecycleStatus = "Active"
	LifecycleCompleted LifecycleStatus = "Completed"
	LifecycleCancelled LifecycleStatus = "Cancelled"
)

// PsychUpdateRecord provides full causal auditability for every write to a psychological variable.
type PsychUpdateRecord struct {
	Step          int     `json:"step"`
	Function      string  `json:"function"`
	CausalEventID string  `json:"causal_event_id"`
	AgentID       string  `json:"agent_id"`
	Variable      string  `json:"variable"`
	Before        float64 `json:"before"`
	Delta         float64 `json:"delta"`
	After         float64 `json:"after"`
	Target        float64 `json:"target,omitempty"`
	Reason        string  `json:"reason"`
	Clamped       bool    `json:"clamped"`
}

// CausalEvent represents a real, causally traceable simulation event.
type CausalEvent struct {
	EventID       string                 `json:"event_id"`
	Step          int                    `json:"step"`
	Day           int                    `json:"day"`
	Slot          int                    `json:"slot"`
	Type          string                 `json:"type"`
	Lifecycle     LifecycleStatus        `json:"lifecycle,omitempty"`
	ActorID       string                 `json:"actor_id"`
	TargetID      string                 `json:"target_id,omitempty"`
	Action        ActionType             `json:"action,omitempty"`
	Outcome       string                 `json:"outcome,omitempty"`
	Reason        string                 `json:"reason,omitempty"`
	CauseEventIDs []string               `json:"cause_event_ids,omitempty"`
	Details       map[string]interface{} `json:"details,omitempty"`
}

// StateDelta records exact per-variable changes from an experience or step update.
type StateDelta struct {
	RomanticAttraction       float64 `json:"romantic_attraction,omitempty"`
	SexualAttraction         float64 `json:"sexual_attraction,omitempty"`
	Intimacy                 float64 `json:"intimacy,omitempty"`
	Trust                    float64 `json:"trust,omitempty"`
	Attachment               float64 `json:"attachment,omitempty"`
	Commitment               float64 `json:"commitment,omitempty"`
	ExpectedPositiveResponse float64 `json:"expected_positive_response,omitempty"`
	PerceivedRejectionRisk   float64 `json:"perceived_rejection_risk,omitempty"`
	RomanticNeed             float64 `json:"romantic_need,omitempty"`
	SexualNeed               float64 `json:"sexual_need,omitempty"`
	IntimacyNeed             float64 `json:"intimacy_need,omitempty"`
	SecurityNeed             float64 `json:"security_need,omitempty"`
	AutonomyNeed             float64 `json:"autonomy_need,omitempty"`
}

// AttractionDeltaRecord documents the exact reason an attraction channel changed.
type AttractionDeltaRecord struct {
	Step    int     `json:"step"`
	AgentID string  `json:"agent_id"`
	Channel string  `json:"channel"` // "romantic" or "sexual"
	Before  float64 `json:"before"`
	After   float64 `json:"after"`
	Delta   float64 `json:"delta"`
	Reason  string  `json:"reason"`
}
