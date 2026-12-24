package intimacy

import (
	"math"

	"between-mountains/engine/internal/config"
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

func ClampSigned(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	if v < -1 {
		return -1
	}
	if v > 1 {
		return 1
	}
	return v
}

func DirKey(actorID, targetID string) string {
	return actorID + "->" + targetID
}

// RelationshipOrientationProfile separates relationship structure/commitment attitudes
// from sexual orientation and gender identity.
type RelationshipOrientationProfile struct {
	SociosexualAttitude          float64 `json:"sociosexual_attitude"`
	SociosexualDesire            float64 `json:"sociosexual_desire"`
	EmotionalCommitmentPref      float64 `json:"emotional_commitment_preference"`
	ExclusivityPreference        float64 `json:"exclusivity_preference"`
	CasualIntimacyAcceptance     float64 `json:"casual_intimacy_acceptance"`
	LongTermRelationshipPref     float64 `json:"long_term_relationship_preference"`
	RelationshipExploration      float64 `json:"relationship_exploration"`
	PrivacyPreference            float64 `json:"privacy_preference"`
}

// IntimacyPsychologyProfile holds individualized prerequisites, sensitivities, regulation, and attitudes.
type IntimacyPsychologyProfile struct {
	AgentID string `json:"agent_id"`
	Age     int    `json:"age"`
	IsAdult bool   `json:"is_adult"`

	// 4.1 Subjective prerequisites (do NOT replace consent or boundaries)
	EmotionalConnectionReq      float64 `json:"emotional_connection_requirement"`
	TrustReq                    float64 `json:"trust_requirement"`
	SafetyReq                   float64 `json:"safety_requirement"`
	FamiliarityReq              float64 `json:"familiarity_requirement"`
	CommitmentPref              float64 `json:"commitment_preference"`
	PrivacyReq                  float64 `json:"privacy_requirement"`
	RelationshipClarityPref     float64 `json:"relationship_clarity_preference"`

	// 4.2 Sensitivities
	EmotionalIntimacySens       float64 `json:"emotional_intimacy_sensitivity"`
	PhysicalAffectionSens       float64 `json:"physical_affection_sensitivity"`
	AttachmentSens              float64 `json:"attachment_sensitivity"`
	ValidationSens              float64 `json:"validation_sensitivity"`
	RejectionSens               float64 `json:"rejection_sensitivity"`
	VulnerabilitySens           float64 `json:"vulnerability_sensitivity"`
	SeparationSens              float64 `json:"separation_sensitivity"`
	NoveltySens                 float64 `json:"novelty_sensitivity"`
	EmotionalSafetySens         float64 `json:"emotional_safety_sensitivity"`
	SpontaneousDesireSens       float64 `json:"spontaneous_desire_sensitivity"`
	ResponsiveDesireSens        float64 `json:"responsive_desire_sensitivity"`

	// 4.3 Regulation
	IntimacyTolerance           float64 `json:"intimacy_tolerance"`
	VulnerabilityTolerance      float64 `json:"vulnerability_tolerance"`
	ClosenessComfort            float64 `json:"closeness_comfort"`
	PersonalSpaceNeed           float64 `json:"personal_space_need"`
	EmotionalRecoveryNeed       float64 `json:"emotional_recovery_need"`
	IntimacyAvoidance           float64 `json:"intimacy_avoidance"`
	FearOfEngulfment            float64 `json:"fear_of_engulfment"`
	FearOfAbandonment           float64 `json:"fear_of_abandonment"`
	DesireRegulation            float64 `json:"desire_regulation"`
	EmotionalRegulation         float64 `json:"emotional_regulation"`

	// 4.4 Attitudes
	SexualSelfAcceptance        float64 `json:"sexual_self_acceptance"`
	IntimacySelfAcceptance      float64 `json:"intimacy_self_acceptance"`
	SexualShame                 float64 `json:"sexual_shame"`
	IntimacyAnxiety             float64 `json:"intimacy_anxiety"`
	CommitmentOrientation       float64 `json:"commitment_orientation"`
	RelationshipAutonomy        float64 `json:"relationship_autonomy"`
	EmotionalSexCoupling        float64 `json:"emotional_sex_coupling"`

	Orientation                 RelationshipOrientationProfile `json:"orientation"`
	CouplingWeights             map[string]float64             `json:"coupling_weights,omitempty"`
}

func DeriveProfile(agentID string, age int, minAdultAge int, t personality.Traits, cfg config.IntimacyConfig) IntimacyPsychologyProfile {
	if minAdultAge <= 0 {
		minAdultAge = 18
	}
	isAdult := age >= minAdultAge
	weights := make(map[string]float64, len(cfg.EmotionalCoupling.DefaultWeights))
	for k, v := range cfg.EmotionalCoupling.DefaultWeights {
		weights[k] = ClampSigned(v)
	}
	return IntimacyPsychologyProfile{
		AgentID:                 agentID,
		Age:                     age,
		IsAdult:                 isAdult,
		EmotionalConnectionReq:  Clamp01(0.45*t.Empathy + 0.35*t.Agreeableness + 0.20*t.Conscientiousness),
		TrustReq:                Clamp01(0.50*t.Conscientiousness + 0.50*t.Neuroticism),
		SafetyReq:               Clamp01(0.55*t.Neuroticism + 0.45*(1.0-t.Openness)),
		FamiliarityReq:          Clamp01(0.60*(1.0-t.Openness) + 0.40*t.Conscientiousness),
		CommitmentPref:          Clamp01(0.60*t.Conscientiousness + 0.40*t.Agreeableness),
		PrivacyReq:              Clamp01(0.60*(1.0-t.Extraversion) + 0.40*t.Independence),
		RelationshipClarityPref: Clamp01(0.55*t.Conscientiousness + 0.45*t.Honesty),
		EmotionalIntimacySens:   Clamp01(0.60*t.Empathy + 0.40*t.Openness),
		PhysicalAffectionSens:   Clamp01(0.50*t.Extraversion + 0.50*t.Empathy),
		AttachmentSens:          Clamp01(0.50*t.Empathy + 0.50*t.Neuroticism),
		ValidationSens:          Clamp01(0.60*(1.0-t.SelfEsteem) + 0.40*t.Neuroticism),
		RejectionSens:           Clamp01(0.60*t.Neuroticism + 0.40*(1.0-t.SelfEsteem)),
		VulnerabilitySens:       Clamp01(0.50*t.Neuroticism + 0.50*t.Empathy),
		SeparationSens:          Clamp01(0.55*t.Neuroticism + 0.45*(1.0-t.Independence)),
		NoveltySens:             Clamp01(0.60*t.Curiosity + 0.40*t.Openness),
		EmotionalSafetySens:     Clamp01(0.55*t.Neuroticism + 0.45*t.Empathy),
		SpontaneousDesireSens:   Clamp01(0.55*t.Extraversion + 0.45*t.Openness),
		ResponsiveDesireSens:    Clamp01(0.60*t.Empathy + 0.40*t.Agreeableness),
		IntimacyTolerance:       Clamp01(0.60*t.SelfEsteem + 0.40*(1.0-t.Neuroticism)),
		VulnerabilityTolerance:  Clamp01(0.55*t.SelfEsteem + 0.45*t.Openness),
		ClosenessComfort:        Clamp01(0.55*t.Agreeableness + 0.45*(1.0-t.Independence)),
		PersonalSpaceNeed:       Clamp01(0.65*t.Independence + 0.35*(1.0-t.Extraversion)),
		EmotionalRecoveryNeed:   Clamp01(0.60*t.Neuroticism + 0.40*t.Independence),
		IntimacyAvoidance:       Clamp01(0.55*t.Independence + 0.45*t.Neuroticism - 0.25*t.Agreeableness),
		FearOfEngulfment:        Clamp01(0.70*t.Independence + 0.30*t.Neuroticism),
		FearOfAbandonment:       Clamp01(0.65*t.Neuroticism + 0.35*(1.0-t.SelfEsteem)),
		DesireRegulation:        Clamp01(0.70*t.Conscientiousness + 0.30*t.SelfEsteem),
		EmotionalRegulation:     Clamp01(0.60*t.Conscientiousness + 0.40*(1.0-t.Neuroticism)),
		SexualSelfAcceptance:    Clamp01(0.60*t.SelfEsteem + 0.40*t.Openness),
		IntimacySelfAcceptance:  Clamp01(0.65*t.SelfEsteem + 0.35*t.Openness),
		SexualShame:             Clamp01(0.50*t.Neuroticism*(1.0-t.SelfEsteem)),
		IntimacyAnxiety:         Clamp01(0.65*t.Neuroticism + 0.35*(1.0-t.SelfEsteem)),
		CommitmentOrientation:   Clamp01(0.60*t.Conscientiousness + 0.40*t.Agreeableness),
		RelationshipAutonomy:    t.Independence,
		EmotionalSexCoupling:    Clamp01(0.55*t.Empathy + 0.45*t.Conscientiousness),
		Orientation: RelationshipOrientationProfile{
			EmotionalCommitmentPref:  Clamp01(0.60*t.Conscientiousness + 0.40*t.Agreeableness),
			ExclusivityPreference:    Clamp01(0.50*t.Jealousy + 0.50*t.Conscientiousness),
			CasualIntimacyAcceptance: Clamp01(0.60*t.Openness + 0.40*(1.0-t.Conscientiousness)),
			LongTermRelationshipPref: Clamp01(0.65*t.Conscientiousness + 0.35*t.Agreeableness),
			RelationshipExploration:  Clamp01(0.60*t.Curiosity + 0.40*t.Openness),
			PrivacyPreference:        Clamp01(0.60*(1.0-t.Extraversion) + 0.40*t.Independence),
		},
		CouplingWeights: weights,
	}
}

type DualControlExtended struct {
	BaselineExcitation   float64 `json:"baseline_excitation"`
	ContextualExcitation float64 `json:"contextual_excitation"`
	TargetExcitation     float64 `json:"target_excitation"`
	BaselineInhibition   float64 `json:"baseline_inhibition"`
	ContextualInhibition float64 `json:"contextual_inhibition"`
	EmotionalInhibition  float64 `json:"emotional_inhibition"`
	SocialInhibition     float64 `json:"social_inhibition"`
	EffectiveDesire      float64 `json:"effective_desire"`
	InternalTension      float64 `json:"internal_tension"`
}

type DesireActivation struct {
	SpontaneousDesire    float64 `json:"spontaneous_desire"`
	ResponsiveDesire     float64 `json:"responsive_desire"`
	ContextualDesire     float64 `json:"contextual_desire"`
	TargetSpecificDesire float64 `json:"target_specific_desire"`
}

type AttachmentDynamics struct {
	AttachmentAnxiety    float64 `json:"attachment_anxiety"`
	AttachmentAvoidance  float64 `json:"attachment_avoidance"`
	AttachmentSecurity   float64 `json:"attachment_security"`
	ProximitySeeking     float64 `json:"proximity_seeking"`
	SeparationDistress   float64 `json:"separation_distress"`
	ReassuranceNeed      float64 `json:"reassurance_need"`
	TrustInAvailability  float64 `json:"trust_in_availability"`
	EmotionalDependency  float64 `json:"emotional_dependency"`
	DerivedStyleLabel    string  `json:"derived_style_label"` // Secure/Anxious/Avoidant/FearfulAvoidant (display only)
}

func (a *AttachmentDynamics) UpdateStyleLabel() {
	highAnx := a.AttachmentAnxiety >= 0.50
	highAvd := a.AttachmentAvoidance >= 0.50
	switch {
	case highAnx && highAvd:
		a.DerivedStyleLabel = "FearfulAvoidant"
	case highAnx:
		a.DerivedStyleLabel = "Anxious"
	case highAvd:
		a.DerivedStyleLabel = "Avoidant"
	default:
		a.DerivedStyleLabel = "Secure"
	}
}

type ApproachAvoidanceState struct {
	IntimacyDesire         float64 `json:"intimacy_desire"`
	AutonomyNeed           float64 `json:"autonomy_need"`
	PerceivedAutonomyThreat float64 `json:"perceived_autonomy_threat"`
	AvoidanceMotivation    float64 `json:"avoidance_motivation"`
	CurrentMode            string  `json:"current_mode"` // "Approach", "Avoid", "Balanced"
	ModeChangedAt          int64   `json:"mode_changed_at"`
}

type IntimacyExpectation struct {
	ExpectedPleasure            float64 `json:"expected_pleasure"`
	ExpectedCloseness           float64 `json:"expected_closeness"`
	ExpectedAttachment          float64 `json:"expected_attachment"`
	ExpectedEmotionalSafety     float64 `json:"expected_emotional_safety"`
	ExpectedValidation          float64 `json:"expected_validation"`
	ExpectedRelationshipProg    float64 `json:"expected_relationship_progress"`
	ExpectedCommitment          float64 `json:"expected_commitment"`
	ExpectedExclusivity         float64 `json:"expected_exclusivity"`
	ExpectedPrivacy             float64 `json:"expected_privacy"`
	ExpectedRegret              float64 `json:"expected_regret"`
	ExpectedEmotionalCost       float64 `json:"expected_emotional_cost"`
}

var MeaningDimensions = []string{
	"ExpressionOfLove",
	"PhysicalPleasure",
	"TrustExpression",
	"EmotionalConnection",
	"RelationshipMilestone",
	"CommitmentSignal",
	"ExclusivitySignal",
	"PersonalExploration",
	"Reassurance",
	"SharedExperience",
	"SelfValidation",
	"PrivateExperience",
	"NoRelationshipChange",
}

type TimelineEntry struct {
	Timestamp int64  `json:"timestamp"`
	Category  string `json:"category"`
	Summary   string `json:"summary"`
}

// TargetIntimacyState holds an agent's directional intimacy psychology toward a specific target.
type TargetIntimacyState struct {
	ActorID                 string                 `json:"actor_id"`
	TargetID                string                 `json:"target_id"`
	TargetSexualDesire      float64                `json:"target_sexual_desire"`
	RomanticInterest        float64                `json:"romantic_interest"`
	EmotionalIntimacy       float64                `json:"emotional_intimacy"`
	PhysicalAffectionDesire float64                `json:"physical_affection_desire"`
	Trust                   float64                `json:"trust"`
	EmotionalSafety         float64                `json:"emotional_safety"`
	CommitmentDesire        float64                `json:"commitment_desire"`
	ExclusivityNeed         float64                `json:"exclusivity_need"`
	Validation              float64                `json:"validation"`
	Novelty                 float64                `json:"novelty"`
	Familiarity             float64                `json:"familiarity"`
	Habituation             float64                `json:"habituation"`
	Shame                   float64                `json:"shame"`
	Guilt                   float64                `json:"guilt"`
	HiddenPleasure          float64                `json:"hidden_pleasure"`
	DualControl             DualControlExtended    `json:"dual_control"`
	Desire                  DesireActivation       `json:"desire"`
	Attachment              AttachmentDynamics     `json:"attachment"`
	Conflict                ApproachAvoidanceState `json:"conflict"`
	Motivations             IntimacyMotivations    `json:"motivations"`
	Expectations            IntimacyExpectation    `json:"expectations"`
	Meanings                map[string]float64     `json:"meanings,omitempty"`
	CouplingTraces          []CouplingTrace        `json:"coupling_traces,omitempty"`
	Timeline                []TimelineEntry        `json:"timeline,omitempty"`
	LastUpdatedAt           int64                  `json:"last_updated_at"`
}

// ConsentBoundaryGuard enforces Phase 3.5C-3A isolation:
// Desire, attraction, attachment, readiness, or relationship status NEVER grant intimate action consent.
func CanExecuteIntimateAction(st *TargetIntimacyState, hasExplicitConsent bool) (bool, string) {
	if !hasExplicitConsent {
		return false, "Phase 3.5C-3A: psychological desire/attachment cannot trigger intimate actions without Phase 3.5C-3B explicit consent"
	}
	return true, ""
}
