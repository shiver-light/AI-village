package consent

import (
	"math"

	"between-mountains/engine/internal/personality"
)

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

// AutonomyProfile holds an agent's autonomy, assertiveness, boundary, and people-pleasing traits.
type AutonomyProfile struct {
	AgentID                   string  `json:"agent_id"`
	Age                       int     `json:"age"`
	AgeKnown                  bool    `json:"age_known"`
	IsAdult                   bool    `json:"is_adult"`
	HasDecisionCapacity       bool    `json:"has_decision_capacity"`
	AutonomyNeed              float64 `json:"autonomy_need"`
	PerceivedAutonomy         float64 `json:"perceived_autonomy"`
	DecisionConfidence        float64 `json:"decision_confidence"`
	Assertiveness             float64 `json:"assertiveness"`
	BoundaryAwareness         float64 `json:"boundary_awareness"`
	BoundaryExpressionAbility float64 `json:"boundary_expression_ability"`
	BoundaryMaintenance       float64 `json:"boundary_maintenance"`
	ConflictTolerance         float64 `json:"conflict_tolerance"`
	RejectionTolerance        float64 `json:"rejection_tolerance"`
	DisapprovalSensitivity    float64 `json:"disapproval_sensitivity"`
	ApprovalSeeking           float64 `json:"approval_seeking"`
	PeoplePleasing            float64 `json:"people_pleasing"`
	SelfSilencing             float64 `json:"self_silencing"`
	FearOfAbandonment         float64 `json:"fear_of_abandonment"`
	FearOfDisappointing       float64 `json:"fear_of_disappointing_others"`
	GuiltSensitivity          float64 `json:"guilt_sensitivity"`
	PersonalAgency            float64 `json:"personal_agency"`
	PsychologicalSafety       float64 `json:"psychological_safety"`
	SelfRespect               float64 `json:"self_respect"`
	EmotionalIndependence     float64 `json:"emotional_independence"`
}

func DeriveAutonomyProfile(agentID string, age int, ageKnown bool, minAdultAge int, t personality.Traits) AutonomyProfile {
	if minAdultAge <= 0 {
		minAdultAge = 18
	}
	isAdult := ageKnown && age >= minAdultAge
	assertive := Clamp01(0.45*t.SelfEsteem + 0.35*t.Independence + 0.20*t.Honesty - 0.15*t.Neuroticism)
	pleasing := Clamp01(0.55*t.Agreeableness + 0.45*(1.0-t.Independence) - 0.20*t.SelfEsteem)
	silencing := Clamp01(0.50*pleasing + 0.50*t.Neuroticism*(1.0-assertive))
	return AutonomyProfile{
		AgentID:                   agentID,
		Age:                       age,
		AgeKnown:                  ageKnown,
		IsAdult:                   isAdult,
		HasDecisionCapacity:       true,
		AutonomyNeed:              t.Independence,
		PerceivedAutonomy:         Clamp01(0.6*t.Independence + 0.4*t.SelfEsteem),
		DecisionConfidence:        Clamp01(0.65*t.SelfEsteem + 0.35*(1.0-t.Neuroticism)),
		Assertiveness:             assertive,
		BoundaryAwareness:         Clamp01(0.50*t.SelfEsteem + 0.50*t.Conscientiousness),
		BoundaryExpressionAbility: Clamp01(0.60*assertive + 0.40*t.Honesty),
		BoundaryMaintenance:       Clamp01(0.55*assertive + 0.45*t.Conscientiousness),
		ConflictTolerance:         Clamp01(0.60*(1.0-t.Neuroticism) + 0.40*t.Independence),
		RejectionTolerance:        Clamp01(0.60*t.SelfEsteem + 0.40*(1.0-t.Neuroticism)),
		DisapprovalSensitivity:    Clamp01(0.60*t.Neuroticism + 0.40*(1.0-t.SelfEsteem)),
		ApprovalSeeking:           Clamp01(0.55*(1.0-t.SelfEsteem) + 0.45*t.Agreeableness),
		PeoplePleasing:            pleasing,
		SelfSilencing:             silencing,
		FearOfAbandonment:         Clamp01(0.65*t.Neuroticism + 0.35*(1.0-t.Independence)),
		FearOfDisappointing:       Clamp01(0.55*pleasing + 0.45*t.Empathy),
		GuiltSensitivity:          Clamp01(0.60*t.Conscientiousness + 0.40*t.Neuroticism),
		PersonalAgency:            Clamp01(0.60*t.SelfEsteem + 0.40*t.Independence),
		PsychologicalSafety:       0.55,
		SelfRespect:               t.SelfEsteem,
		EmotionalIndependence:     t.Independence,
	}
}

// MotivationQuality separates AutonomousMotivation from ControlledMotivation & Coercion.
type MotivationQuality struct {
	AutonomousMotivation           float64 `json:"autonomous_motivation"`
	ControlledMotivation           float64 `json:"controlled_motivation"`
	MotivationConflict             float64 `json:"motivation_conflict"`
	PerceivedFreedom               float64 `json:"perceived_freedom"`
	AbilityToDecline               float64 `json:"ability_to_decline"`
	AnticipatedConsequencesOfRef   float64 `json:"anticipated_consequences_of_refusal"`
	PerceivedSafetyOfRefusal       float64 `json:"perceived_safety_of_refusal"`
	CoercionDetected               bool    `json:"coercion_detected"`
}

// ReadinessState holds multi-faceted situational readiness.
type ReadinessState struct {
	EmotionalReadiness         float64 `json:"emotional_readiness"`
	PsychologicalReadiness     float64 `json:"psychological_readiness"`
	RelationshipReadiness      float64 `json:"relationship_readiness"`
	TrustReadiness             float64 `json:"trust_readiness"`
	PrivacyReadiness           float64 `json:"privacy_readiness"`
	CommunicationReadiness     float64 `json:"communication_readiness"`
	CurrentEnergy              float64 `json:"current_energy"`
	SituationalComfort         float64 `json:"situational_comfort"`
	EmotionalStability         float64 `json:"emotional_stability"`
	FutureConsequenceAccept    float64 `json:"future_consequence_acceptance"`
}

type WillingnessStatus string

const (
	WillUnknown       WillingnessStatus = "Unknown"
	WillNotInterested WillingnessStatus = "NotInterested"
	WillUncertain     WillingnessStatus = "Uncertain"
	WillConsidering   WillingnessStatus = "Considering"
	WillWilling       WillingnessStatus = "Willing"
	WillUnwilling     WillingnessStatus = "Unwilling"
	WillNeedMoreTime  WillingnessStatus = "NeedMoreTime"
	WillChangedMind   WillingnessStatus = "ChangedMind"
	WillWithdrawn     WillingnessStatus = "Withdrawn"
)

// WillingnessState is strictly bound to (Agent, Counterparty, InteractionType, Context, Scope).
type WillingnessState struct {
	AgentID            string            `json:"agent_id"`
	CounterpartyID     string            `json:"counterparty_id"`
	InteractionType    string            `json:"interaction_type"`
	ContextID          string            `json:"context_id"`
	Scope              string            `json:"scope"`
	EvaluatedAt        int64             `json:"evaluated_at"`
	CurrentPreference  float64           `json:"current_preference"` // [0,1]
	Status             WillingnessStatus `json:"status"`
	Confidence         float64           `json:"confidence"`
	Motivation         MotivationQuality `json:"motivation"`
	Readiness          ReadinessState    `json:"readiness"`
}

// PowerAsymmetryAssessment tracks directional power/dependency pressures.
type PowerAsymmetryAssessment struct {
	ObserverID                string  `json:"observer_id"`
	CounterpartyID            string  `json:"counterparty_id"`
	EconomicDependency        float64 `json:"economic_dependency"`
	EmotionalDependency       float64 `json:"emotional_dependency"`
	SocialStatusDifference    float64 `json:"social_status_difference"`
	AuthorityDifference       float64 `json:"authority_difference"`
	ResourceControlDifference float64 `json:"resource_control_difference"`
	AbilityToDeclineSafely    float64 `json:"ability_to_decline_safely"`
	CoercionPresent           bool    `json:"coercion_present"`
}

// SelfSilencingState detects people-pleasing / freeze / pressure-induced silence.
type SelfSilencingState struct {
	DesireToPlease           float64 `json:"desire_to_please"`
	FearOfDisapproval        float64 `json:"fear_of_disapproval"`
	EmotionalSuppression     float64 `json:"emotional_suppression"`
	SelfSilencingDetected    bool    `json:"self_silencing_detected"`
}

type BoundaryStatus string

const (
	BoundAllowedInContext BoundaryStatus = "AllowedInSpecificContext"
	BoundAskFirst         BoundaryStatus = "AskFirst"
	BoundUncertain        BoundaryStatus = "Uncertain"
	BoundNotAllowed       BoundaryStatus = "NotAllowed"
	BoundTempUnavailable  BoundaryStatus = "TemporarilyUnavailable"
	BoundWithdrawn        BoundaryStatus = "Withdrawn"
	BoundUnspecified      BoundaryStatus = "Unspecified"
)

type ExtendedBoundary struct {
	BoundaryID        string         `json:"boundary_id"`
	OwnerID           string         `json:"owner_id"`
	CounterpartyScope string         `json:"counterparty_scope"` // specific ID or "*"
	InteractionScope  string         `json:"interaction_scope"`
	BoundaryType      string         `json:"boundary_type"`
	Status            BoundaryStatus `json:"status"`
	Expressed         bool           `json:"expressed"`
	KnownByTarget     bool           `json:"known_by_target"`
	SourceEventID     string         `json:"source_event_id,omitempty"`
	UpdatedAt         int64          `json:"updated_at"`
}

// IntimacyDecisionContext strictly separates all 7 layers; no single score may merge them.
type IntimacyDecisionContext struct {
	// Layer 1: Attraction
	Attraction float64 `json:"layer1_attraction"`
	// Layer 2: Desire
	Desire float64 `json:"layer2_desire"`
	// Layer 3: Motivation
	Motivation MotivationQuality `json:"layer3_motivation"`
	// Layer 4: Readiness
	Readiness ReadinessState `json:"layer4_readiness"`
	// Layer 5: Willingness
	Willingness WillingnessState `json:"layer5_willingness"`
	// Layer 6: Expression
	ExpressionType string `json:"layer6_expression_type"`
	ExpressionText string `json:"layer6_expression_text"`
	// Layer 7: Consent
	ConsentStatus ConsentStatus `json:"layer7_consent_status"`
}
