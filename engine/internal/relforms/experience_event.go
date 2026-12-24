package relforms

import "between-mountains/engine/internal/intimacy"

type IntimateExperienceType string

const (
	ExpEmotionalIntimacy     IntimateExperienceType = "EmotionalIntimacyExperience"
	ExpMeaningfulConv        IntimateExperienceType = "MeaningfulPrivateConversation"
	ExpMutualVulnerability   IntimateExperienceType = "MutualVulnerability"
	ExpAffectionate          IntimateExperienceType = "AffectionateInteraction"
	ExpRomanticIntimacy      IntimateExperienceType = "RomanticIntimacyExperience"
	ExpConsensualAdult       IntimateExperienceType = "ConsensualAdultIntimateExperience"
	ExpSexualIntimacy        IntimateExperienceType = "SexualIntimacyExperience"
)

func (t IntimateExperienceType) IsSexual() bool {
	return t == ExpSexualIntimacy || t == ExpConsensualAdult
}

type ExperienceEventStatus string

const (
	ExpProposed              ExperienceEventStatus = "Proposed"
	ExpPending               ExperienceEventStatus = "Pending"
	ExpClarificationRequired ExperienceEventStatus = "ClarificationRequired"
	ExpAuthorized            ExperienceEventStatus = "Authorized"
	ExpScheduled             ExperienceEventStatus = "Scheduled"
	ExpActive                ExperienceEventStatus = "Active"
	ExpPaused                ExperienceEventStatus = "Paused"
	ExpStopped               ExperienceEventStatus = "Stopped"
	ExpCancelled             ExperienceEventStatus = "Cancelled"
	ExpCompleted             ExperienceEventStatus = "Completed"
	ExpInvalidated           ExperienceEventStatus = "Invalidated"
)

type ParticipantEvaluation struct {
	AgentID                 string  `json:"agent_id"`
	AnticipatedPleasure     float64 `json:"anticipated_pleasure"`
	ExperiencedPleasure     float64 `json:"experienced_pleasure"`
	EmotionalSatisfaction   float64 `json:"emotional_satisfaction"`
	EmotionalSafety         float64 `json:"emotional_safety"`
	PerceivedUnderstanding  float64 `json:"perceived_understanding"`
	PerceivedRespect        float64 `json:"perceived_respect"`
	ValidationSatisfaction  float64 `json:"validation_satisfaction"`
	AutonomySatisfaction    float64 `json:"autonomy_satisfaction"`
	AttachmentDelta         float64 `json:"attachment_delta"`
	EmotionalClosenessDelta float64 `json:"emotional_closeness_delta"`
	PrivacyConcern          float64 `json:"privacy_concern"`
	RelationshipUncertainty float64 `json:"relationship_uncertainty"`
	Shame                   float64 `json:"shame"`
	Guilt                   float64 `json:"guilt"`
	Regret                  float64 `json:"regret"`
	Relief                  float64 `json:"relief"`
	Meaning                 float64 `json:"meaning"`
	EmotionalCost           float64 `json:"emotional_cost"`
}

// IntimateExperienceEvent records an abstract, non-explicit intimate experience lifecycle.
type IntimateExperienceEvent struct {
	ExperienceID       string                           `json:"experience_id"`
	InteractionID      string                           `json:"interaction_id"`
	ParticipantIDs     []string                         `json:"participant_ids"`
	ExperienceType     IntimateExperienceType           `json:"experience_type"`
	ConsentReference   string                           `json:"consent_reference"`
	ConsentVersion     uint64                           `json:"consent_version"`
	StartedAt          int64                            `json:"started_at,omitempty"`
	CompletedAt        int64                            `json:"completed_at,omitempty"`
	CurrentStatus      ExperienceEventStatus            `json:"current_status"`
	Evaluations        map[string]ParticipantEvaluation `json:"evaluations,omitempty"`
	Visibility         string                           `json:"visibility"` // Private, ParticipantsOnly
	PrivacyScope       string                           `json:"privacy_scope"`
}

// ComputeIndependentEvaluation derives one participant's asymmetric evaluation
// from their own profile, TargetIntimacyState, and coupling weights.
func ComputeIndependentEvaluation(
	agentID string,
	prof intimacy.IntimacyPsychologyProfile,
	st *intimacy.TargetIntimacyState,
	expType IntimateExperienceType,
) ParticipantEvaluation {
	var safety, rom, closeness, shame, antPleasure float64 = 0.5, 0.3, 0.4, 0.0, 0.5
	if st != nil {
		safety = st.EmotionalSafety
		rom = st.RomanticInterest
		closeness = st.EmotionalIntimacy
		shame = st.Shame
		antPleasure = st.Expectations.ExpectedPleasure
	}
	intimToAtt := prof.CouplingWeights["IntimacyToAttachment"]
	if intimToAtt == 0 {
		intimToAtt = 0.4
	}
	expPleasure := intimacy.Clamp01(0.4*antPleasure + 0.4*safety + 0.2*prof.SexualSelfAcceptance)
	attDelta := intimacy.Clamp01(0.15 * intimToAtt * (0.5 + 0.5*safety))
	closeDelta := intimacy.Clamp01(0.12 * prof.EmotionalIntimacySens * (0.5 + 0.5*safety))
	meaning := intimacy.Clamp01(0.5*rom + 0.3*closeness + 0.2*prof.EmotionalConnectionReq)
	regret := intimacy.Clamp01(0.4*shame + 0.4*(1.0-safety) + 0.2*(1.0-prof.IntimacySelfAcceptance))
	if expType == ExpMeaningfulConv || expType == ExpEmotionalIntimacy {
		regret *= 0.4
	}
	return ParticipantEvaluation{
		AgentID:                 agentID,
		AnticipatedPleasure:     antPleasure,
		ExperiencedPleasure:     expPleasure,
		EmotionalSatisfaction:   intimacy.Clamp01(0.5*expPleasure + 0.5*safety),
		EmotionalSafety:         safety,
		PerceivedUnderstanding:  safety,
		PerceivedRespect:        intimacy.Clamp01(0.6 + 0.4*safety),
		ValidationSatisfaction:  intimacy.Clamp01(0.5 + 0.3*safety),
		AutonomySatisfaction:    intimacy.Clamp01(0.6 + 0.4*prof.RelationshipAutonomy),
		AttachmentDelta:         attDelta,
		EmotionalClosenessDelta: closeDelta,
		PrivacyConcern:          prof.PrivacyReq * (1.0 - safety),
		RelationshipUncertainty: intimacy.Clamp01(1.0 - safety),
		Shame:                   shame,
		Regret:                  regret,
		Meaning:                 meaning,
		EmotionalCost:           intimacy.Clamp01(0.5*regret + 0.5*shame),
	}
}
