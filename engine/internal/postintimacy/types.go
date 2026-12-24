package postintimacy

import "math"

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

func StateKey(expID, agentID string) string {
	return expID + "|" + agentID
}

type EvaluationSnapshot struct {
	Stage                   string  `json:"stage"`
	Version                 uint64  `json:"version"`
	EvaluatedAt             int64   `json:"evaluated_at"`
	Pleasure                float64 `json:"pleasure"`
	Satisfaction            float64 `json:"satisfaction"`
	Relief                  float64 `json:"relief"`
	EmotionalWarmth         float64 `json:"emotional_warmth"`
	EmotionalCloseness      float64 `json:"emotional_closeness"`
	EmotionalSafety         float64 `json:"emotional_safety"`
	TemporaryAttachmentAct  float64 `json:"temporary_attachment_activation"`
	PersistentAttachment    float64 `json:"persistent_attachment_change"`
	Vulnerability           float64 `json:"vulnerability"`
	DesireForCloseness      float64 `json:"desire_for_closeness"`
	DesireForDistance       float64 `json:"desire_for_distance"`
	DesireForReassurance    float64 `json:"desire_for_reassurance"`
	RelationshipUncertainty float64 `json:"relationship_uncertainty"`
	Shame                   float64 `json:"shame"`
	Guilt                   float64 `json:"guilt"`
	Regret                  float64 `json:"regret"`
	Sadness                 float64 `json:"sadness"`
	Emptiness               float64 `json:"emptiness"`
	SelfWorth               float64 `json:"self_worth"`
	SelfAcceptance          float64 `json:"self_acceptance"`
	Nostalgia               float64 `json:"nostalgia"`
	DesireToRepeat          float64 `json:"desire_to_repeat"`
	RelationshipMeaning     string  `json:"relationship_meaning"`
}

// LongingProfile separates longing for the person vs the experience vs validation vs past self.
type LongingProfile struct {
	LongingForPerson       float64 `json:"longing_for_person"`
	LongingForExperience   float64 `json:"longing_for_experience"`
	LongingForEmotion      float64 `json:"longing_for_emotion"`
	LongingForValidation   float64 `json:"longing_for_validation"`
	LongingForPastSelf     float64 `json:"longing_for_past_self"`
	LongingForRelationship float64 `json:"longing_for_relationship"`
	LongingForPossibility  float64 `json:"longing_for_possibility"`
	LongingForSecurity     float64 `json:"longing_for_security"`
}

// RegretBreakdown separates counterfactual regret facets without overwriting consent history.
type RegretBreakdown struct {
	ActionRegret            float64 `json:"action_regret"`
	TimingRegret            float64 `json:"timing_regret"`
	RelationshipChoiceReg   float64 `json:"relationship_choice_regret"`
	ExpectationRegret       float64 `json:"expectation_regret"`
	DisclosureRegret        float64 `json:"disclosure_regret"`
	EmotionalInvestmentReg  float64 `json:"emotional_investment_regret"`
	MissedOpportunityRegret float64 `json:"missed_opportunity_regret"`
	BoundaryCommRegret      float64 `json:"boundary_communication_regret"`
}

type ExpectationStatus string

const (
	ExpStatusMet              ExpectationStatus = "ExpectationMet"
	ExpStatusUnmet            ExpectationStatus = "UnmetExpectation"
	ExpStatusMisunderstanding ExpectationStatus = "RelationshipMisunderstanding"
	ExpStatusInfoUnavailable  ExpectationStatus = "InformationUnavailable"
	ExpStatusAmbiguous        ExpectationStatus = "AmbiguousOutcome"
)

type PostExperienceExpectation struct {
	ExpectedContact       float64           `json:"expected_contact"`
	ObservedContact       float64           `json:"observed_contact"`
	ExpectedProgress      float64           `json:"expected_progress"`
	ObservedProgress      float64           `json:"observed_progress"`
	PredictionError       float64           `json:"prediction_error"`
	Status                ExpectationStatus `json:"status"`
	SubsequentResponded   bool              `json:"subsequent_responded"`
	TargetWasUnavailable  bool              `json:"target_was_unavailable"`
}

// PostIntimacyState tracks an agent's multi-timescale, versioned evaluation of a completed experience.
type PostIntimacyState struct {
	ExperienceID          string                    `json:"experience_id"`
	AgentID               string                    `json:"agent_id"`
	TargetID              string                    `json:"target_id"`
	OccurredAt            int64                     `json:"occurred_at"`
	LastEvaluatedAt       int64                     `json:"last_evaluated_at"`
	EvaluationStage       string                    `json:"evaluation_stage"`
	CurrentVersion        uint64                    `json:"current_version"`
	EmotionalImportance   float64                   `json:"emotional_importance"`
	MemoryStrength        float64                   `json:"memory_strength"`
	ConsolidationStatus   string                    `json:"consolidation_status"` // ShortTerm, Consolidating, Consolidated
	ImmediateEvaluation   EvaluationSnapshot        `json:"immediate_evaluation"`
	CurrentEvaluation     EvaluationSnapshot        `json:"current_evaluation"`
	EvaluationHistory     []EvaluationSnapshot      `json:"evaluation_history,omitempty"`
	CurrentInterpretation string                    `json:"current_interpretation"`
	Longing               LongingProfile            `json:"longing"`
	RegretDetail          RegretBreakdown           `json:"regret_detail"`
	Expectation           PostExperienceExpectation `json:"expectation"`
	ReevaluationIntent    string                    `json:"reevaluation_intent"` // MaintainCurrentRelationship, SeekClarification, RequestMorePersonalSpace, etc.
	Aftereffects          []EmotionalAftereffect    `json:"aftereffects,omitempty"`
}
