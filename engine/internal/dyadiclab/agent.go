package dyadiclab

import (
	"fmt"
	"math"
)

// Clamp01 constrains v to [0, 1], mapping NaN/Inf to 0 safely.
func Clamp01(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// IsFinite01 checks that v is finite and within [0, 1].
func IsFinite01(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0) && v >= 0 && v <= 1
}

// Traits holds the 4 stable psychological traits (all in [0, 1]).
type Traits struct {
	RomanticDrive       float64 `json:"romantic_drive" yaml:"romantic_drive"`
	SexualDrive         float64 `json:"sexual_drive" yaml:"sexual_drive"`
	AttachmentAnxiety   float64 `json:"attachment_anxiety" yaml:"attachment_anxiety"`
	AttachmentAvoidance float64 `json:"attachment_avoidance" yaml:"attachment_avoidance"`
}

// Needs holds the 5 dynamic psychological needs (all in [0, 1], higher = stronger unmet need).
type Needs struct {
	RomanticNeed float64 `json:"romantic_need" yaml:"romantic_need"`
	SexualNeed   float64 `json:"sexual_need" yaml:"sexual_need"`
	IntimacyNeed float64 `json:"intimacy_need" yaml:"intimacy_need"`
	SecurityNeed float64 `json:"security_need" yaml:"security_need"`
	AutonomyNeed float64 `json:"autonomy_need" yaml:"autonomy_need"`
}

// TargetRelationState holds the 6 target-specific relationship states (all in [0, 1]),
// stored independently for A->B and B->A.
type TargetRelationState struct {
	RomanticAttraction float64 `json:"romantic_attraction" yaml:"romantic_attraction"`
	SexualAttraction   float64 `json:"sexual_attraction" yaml:"sexual_attraction"`
	Intimacy           float64 `json:"intimacy" yaml:"intimacy"`
	Trust              float64 `json:"trust" yaml:"trust"`
	Attachment         float64 `json:"attachment" yaml:"attachment"`
	Commitment         float64 `json:"commitment" yaml:"commitment"`
}

// CognitivePredictions holds the 2 subjective cognitive predictions about a target (all in [0, 1]).
type CognitivePredictions struct {
	ExpectedPositiveResponse float64 `json:"expected_positive_response" yaml:"expected_positive_response"`
	PerceivedRejectionRisk   float64 `json:"perceived_rejection_risk" yaml:"perceived_rejection_risk"`
}

// PsychologicalState aggregates the 17 core psychological variables for a dyadic agent
// toward its counterpart.
type PsychologicalState struct {
	Traits      Traits               `json:"traits"`
	Needs       Needs                `json:"needs"`
	Relation    TargetRelationState  `json:"relation"`
	Predictions CognitivePredictions `json:"predictions"`
}

// ObservableProfile holds observable individual attributes used for preference matching
// and perception (never private mental states).
type ObservableProfile struct {
	Warmth         float64 `json:"warmth" yaml:"warmth"`
	Expressiveness float64 `json:"expressiveness" yaml:"expressiveness"`
	Humor          float64 `json:"humor" yaml:"humor"`
	Values         float64 `json:"values" yaml:"values"`
	PhysicalAppeal float64 `json:"physical_appeal" yaml:"physical_appeal"`
	Reliability    float64 `json:"reliability" yaml:"reliability"`
}

// AttractionPreferences holds the observer's romantic and sexual preference ideals & weights.
type AttractionPreferences struct {
	IdealWarmth         float64 `json:"ideal_warmth" yaml:"ideal_warmth"`
	IdealExpressiveness float64 `json:"ideal_expressiveness" yaml:"ideal_expressiveness"`
	IdealHumor          float64 `json:"ideal_humor" yaml:"ideal_humor"`
	IdealValues         float64 `json:"ideal_values" yaml:"ideal_values"`
	IdealPhysicalAppeal float64 `json:"ideal_physical_appeal" yaml:"ideal_physical_appeal"`
	IdealReliability    float64 `json:"ideal_reliability" yaml:"ideal_reliability"`
	RomanticSensitivity float64 `json:"romantic_sensitivity" yaml:"romantic_sensitivity"`
	SexualSensitivity   float64 `json:"sexual_sensitivity" yaml:"sexual_sensitivity"`
}

// RelationshipStatus represents formal/recognized dyadic status, separated from unilateral Commitment.
type RelationshipStatus string

const (
	StatusStranger   RelationshipStatus = "Stranger"
	StatusAcquainted RelationshipStatus = "Acquainted"
	StatusDating     RelationshipStatus = "Dating"
	StatusPartner    RelationshipStatus = "Partner"
	StatusSeparated  RelationshipStatus = "Separated"
)

// ActionRecord records an executed or attempted action in an agent's history.
type ActionRecord struct {
	Step    int        `json:"step"`
	Action  ActionType `json:"action"`
	Target  string     `json:"target"`
	Outcome string     `json:"outcome"`
}

// MemoryEntry records a summarized interaction experience.
type MemoryEntry struct {
	Step             int        `json:"step"`
	Action           ActionType `json:"action"`
	Outcome          string     `json:"outcome"`
	SubjectiveReward float64    `json:"subjective_reward"`
	PredictionError  float64    `json:"prediction_error"`
}

// Agent represents an autonomous adult participant in the dyadic lab.
type Agent struct {
	ID                    string                `json:"id"`
	Age                   int                   `json:"age"`
	Profile               ObservableProfile     `json:"profile"`
	AttractionPreferences AttractionPreferences `json:"attraction_preferences"`
	Psych                 PsychologicalState    `json:"psych"`
	Status                RelationshipStatus  `json:"status"`
	Memory                []MemoryEntry         `json:"memory"`
	QValues               map[string]float64    `json:"q_values"` // key: action_category
	Boundaries            map[BoundaryScope]*BoundaryRule `json:"boundaries"`
	Consent               *ConsentTracker       `json:"consent"`
	ActionHistory         []ActionRecord        `json:"action_history"`
	Availability          float64               `json:"availability"` // [0,1] current situational availability
	InConversation        bool                  `json:"in_conversation"`
	ConversationTurns     int                   `json:"conversation_turns"`
	PendingInvitationFrom string                `json:"pending_invitation_from,omitempty"`
	PendingProposalFrom   string                `json:"pending_proposal_from,omitempty"`
	PendingIntimacyFrom   string                `json:"pending_intimacy_from,omitempty"`
	SpaceCooldownSteps    int                   `json:"space_cooldown_steps"`
	LastAction            ActionType            `json:"last_action"`

	// Behavioral & communication state (non-psychological; tracks communicative purpose)
	ExpressedRomanticInterest    bool            `json:"expressed_romantic_interest"`
	PartnerKnowsRomanticInterest bool            `json:"partner_knows_romantic_interest"`
	LastRomanticExpressionStep   int             `json:"last_romantic_expression_step"`
	LastRomanticIntimacyAtExpr   float64         `json:"last_romantic_intimacy_at_expr"`
	RomanticExperience           float64         `json:"romantic_experience"` // [-0.35, 0.35]
	SexualExperience             float64         `json:"sexual_experience"`   // [-0.35, 0.35]
	SocialExperience             float64         `json:"social_experience"`   // [-0.35, 0.35]
	ConsumedEventIDs             map[string]bool `json:"-"`
}

// NewAgent creates an adult agent with validated initial state.
func NewAgent(id string, age int, profile ObservableProfile, prefs AttractionPreferences, psych PsychologicalState) (*Agent, error) {
	if age < 18 {
		return nil, fmt.Errorf("agent %s must be an adult (age >= 18), got %d", id, age)
	}
	a := &Agent{
		ID:                    id,
		Age:                   age,
		Profile:               profile,
		AttractionPreferences: prefs,
		Psych:                 psych,
		Status:                StatusStranger,
		Memory:           make([]MemoryEntry, 0, 32),
		QValues:          make(map[string]float64),
		Boundaries:       DefaultBoundaries(),
		Consent:          NewConsentTracker(id),
		ActionHistory:    make([]ActionRecord, 0, 64),
		Availability:     1.0,
		ConsumedEventIDs: make(map[string]bool),
	}
	a.ClampAll()
	if err := a.ValidateInvariants(); err != nil {
		return nil, err
	}
	return a, nil
}

// ClampAll ensures all 17 core psychological variables and availability remain in [0, 1].
func (a *Agent) ClampAll() {
	a.Psych.Traits.RomanticDrive = Clamp01(a.Psych.Traits.RomanticDrive)
	a.Psych.Traits.SexualDrive = Clamp01(a.Psych.Traits.SexualDrive)
	a.Psych.Traits.AttachmentAnxiety = Clamp01(a.Psych.Traits.AttachmentAnxiety)
	a.Psych.Traits.AttachmentAvoidance = Clamp01(a.Psych.Traits.AttachmentAvoidance)

	a.Psych.Needs.RomanticNeed = Clamp01(a.Psych.Needs.RomanticNeed)
	a.Psych.Needs.SexualNeed = Clamp01(a.Psych.Needs.SexualNeed)
	a.Psych.Needs.IntimacyNeed = Clamp01(a.Psych.Needs.IntimacyNeed)
	a.Psych.Needs.SecurityNeed = Clamp01(a.Psych.Needs.SecurityNeed)
	a.Psych.Needs.AutonomyNeed = Clamp01(a.Psych.Needs.AutonomyNeed)

	a.Psych.Relation.RomanticAttraction = Clamp01(a.Psych.Relation.RomanticAttraction)
	a.Psych.Relation.SexualAttraction = Clamp01(a.Psych.Relation.SexualAttraction)
	a.Psych.Relation.Intimacy = Clamp01(a.Psych.Relation.Intimacy)
	a.Psych.Relation.Trust = Clamp01(a.Psych.Relation.Trust)
	a.Psych.Relation.Attachment = Clamp01(a.Psych.Relation.Attachment)
	a.Psych.Relation.Commitment = Clamp01(a.Psych.Relation.Commitment)

	a.Psych.Predictions.ExpectedPositiveResponse = Clamp01(a.Psych.Predictions.ExpectedPositiveResponse)
	a.Psych.Predictions.PerceivedRejectionRisk = Clamp01(a.Psych.Predictions.PerceivedRejectionRisk)

	a.Availability = Clamp01(a.Availability)
}

// ValidateInvariants verifies adult requirement and that all 17 psychological variables
// are finite and within [0, 1].
func (a *Agent) ValidateInvariants() error {
	if a.Age < 18 {
		return fmt.Errorf("agent %s age invariant failed: %d < 18", a.ID, a.Age)
	}
	checks := []struct {
		name string
		val  float64
	}{
		{"RomanticDrive", a.Psych.Traits.RomanticDrive},
		{"SexualDrive", a.Psych.Traits.SexualDrive},
		{"AttachmentAnxiety", a.Psych.Traits.AttachmentAnxiety},
		{"AttachmentAvoidance", a.Psych.Traits.AttachmentAvoidance},
		{"RomanticNeed", a.Psych.Needs.RomanticNeed},
		{"SexualNeed", a.Psych.Needs.SexualNeed},
		{"IntimacyNeed", a.Psych.Needs.IntimacyNeed},
		{"SecurityNeed", a.Psych.Needs.SecurityNeed},
		{"AutonomyNeed", a.Psych.Needs.AutonomyNeed},
		{"RomanticAttraction", a.Psych.Relation.RomanticAttraction},
		{"SexualAttraction", a.Psych.Relation.SexualAttraction},
		{"Intimacy", a.Psych.Relation.Intimacy},
		{"Trust", a.Psych.Relation.Trust},
		{"Attachment", a.Psych.Relation.Attachment},
		{"Commitment", a.Psych.Relation.Commitment},
		{"ExpectedPositiveResponse", a.Psych.Predictions.ExpectedPositiveResponse},
		{"PerceivedRejectionRisk", a.Psych.Predictions.PerceivedRejectionRisk},
		{"Availability", a.Availability},
	}
	for _, c := range checks {
		if !IsFinite01(c.val) {
			return fmt.Errorf("agent %s variable %s out of bounds or non-finite: %v", a.ID, c.name, c.val)
		}
	}
	return nil
}

// CloneState returns a deep copy of the agent's psychological state for snapshot logging.
func (a *Agent) ClonePsychState() PsychologicalState {
	return a.Psych
}
