package experience

import (
	"math"

	"between-mountains/engine/internal/drives"
)

type RewardEvaluation struct {
	Wanting           float64 `json:"wanting"`
	AnticipatedPleas  float64 `json:"anticipated_pleasure"`
	Liking            float64 `json:"liking"`
	Satisfaction      float64 `json:"satisfaction"`
	Relief            float64 `json:"relief"`
	Meaning           float64 `json:"meaning"`
	WellBeing         float64 `json:"well_being"`
	Regret            float64 `json:"regret"`
	Nostalgia         float64 `json:"nostalgia"`
	EmotionalCost     float64 `json:"emotional_cost"`
	AutonomyImpact    float64 `json:"autonomy_impact"`
	SelfEsteemImpact  float64 `json:"self_esteem_impact"`
	SecurityImpact    float64 `json:"security_impact"`
	BelongingImpact   float64 `json:"belonging_impact"`
	GrowthImpact      float64 `json:"growth_impact"`
}

type OutcomePrediction struct {
	ExpectedPleasure     float64 `json:"expected_pleasure"`
	ExpectedSatisfaction float64 `json:"expected_satisfaction"`
	ExpectedCost         float64 `json:"expected_cost"`
	ExpectedLongTerm     float64 `json:"expected_long_term"`
	Confidence           float64 `json:"confidence"`
	ImpactBias           float64 `json:"impact_bias"`
}

type PredictionError struct {
	PleasureError     float64 `json:"pleasure_error"`
	SatisfactionError float64 `json:"satisfaction_error"`
	LongTermError     float64 `json:"long_term_error"`
}

type AttributionWeight struct {
	TargetContribution      float64 `json:"target_contribution"`
	InteractionContribution float64 `json:"interaction_contribution"`
	EnvironmentContribution float64 `json:"environment_contribution"`
	SelfStateContribution   float64 `json:"self_state_contribution"`
	NoveltyContribution     float64 `json:"novelty_contribution"`
	RandomContribution      float64 `json:"random_contribution"`
	UnknownContribution     float64 `json:"unknown_contribution"`
}

type DelayedEvalTask struct {
	ExperienceID string `json:"experience_id"`
	DueTime      int64  `json:"due_time"`
	HorizonDays  int    `json:"horizon_days"`
	Completed    bool   `json:"completed"`
}

type MemoryReappraisal struct {
	Version        int     `json:"version"`
	Evaluation     float64 `json:"evaluation"`
	Interpretation string  `json:"interpretation"`
	RevisionReason string  `json:"revision_reason"`
	RevisedAt      int64   `json:"revised_at"`
	Confidence     float64 `json:"confidence"`
}

type ExperiencingSummary struct {
	AverageExperience float64 `json:"average_experience"`
	PeakExperience    float64 `json:"peak_experience"`
	EndExperience     float64 `json:"end_experience"`
	DurationSeconds   int64   `json:"duration_seconds"`
}

type ExperienceRecord struct {
	ExperienceID      string              `json:"experience_id"`
	SourceEventID     string              `json:"source_event_id"`
	AgentID           string              `json:"agent_id"`
	TargetIDs         []string            `json:"target_ids,omitempty"`
	ExperienceType    string              `json:"experience_type"`
	ContextSnapshot   string              `json:"context_snapshot"`
	PerceivedFeatures map[string]float64  `json:"perceived_features,omitempty"`
	Prediction        OutcomePrediction   `json:"prediction"`
	ImmediateEval     RewardEvaluation    `json:"immediate_eval"`
	PredError         PredictionError     `json:"prediction_error"`
	CreditAssign      AttributionWeight   `json:"credit_assign"`
	Experiencing      ExperiencingSummary `json:"experiencing"`
	RememberedEval    float64             `json:"remembered_eval"`
	Reappraisals      []MemoryReappraisal `json:"reappraisals,omitempty"`
	Importance        float64             `json:"importance"`
	Confidence        float64             `json:"confidence"`
	CreatedAt         int64               `json:"created_at"`
	LastEvaluatedAt   int64               `json:"last_evaluated_at"`
	SettledReward     bool                `json:"settled_reward"` // Idempotency guard
}

// ComputePredictionError calculates multi-dimensional RPE = Actual - Expected.
func ComputePredictionError(pred OutcomePrediction, actual RewardEvaluation) PredictionError {
	return PredictionError{
		PleasureError:     actual.Liking - pred.ExpectedPleasure,
		SatisfactionError: actual.Satisfaction - pred.ExpectedSatisfaction,
		LongTermError:     actual.WellBeing - pred.ExpectedLongTerm,
	}
}

// ComputeRememberedEvaluation separates RememberingSelf from ExperiencingSelf using Peak-End Rule when enabled.
func ComputeRememberedEvaluation(exp ExperiencingSummary, moodBias float64, peakEndEnabled bool) float64 {
	if !peakEndEnabled {
		return drives.Clamp01(exp.AverageExperience + moodBias*0.10)
	}
	val := 0.25*exp.AverageExperience + 0.40*exp.PeakExperience + 0.35*exp.EndExperience + moodBias*0.10
	return drives.Clamp01(val)
}

// AssignCredit distributes responsibility across target, interaction, environment, self, novelty, and unknown
// so all reward is never blindly attributed to the target's personality alone.
func AssignCredit(isSocial bool, novelty float64, envFactor float64, selfFactor float64) AttributionWeight {
	tgt := 0.0
	inter := 0.20
	if isSocial {
		tgt = 0.35
		inter = 0.25
	}
	nov := drives.Clamp01(novelty * 0.20)
	env := drives.Clamp01(envFactor * 0.20)
	slf := drives.Clamp01(selfFactor * 0.20)
	rem := math.Max(0.05, 1.0-(tgt+inter+nov+env+slf))
	sum := tgt + inter + nov + env + slf + rem
	return AttributionWeight{
		TargetContribution:      tgt / sum,
		InteractionContribution: inter / sum,
		EnvironmentContribution: env / sum,
		SelfStateContribution:   slf / sum,
		NoveltyContribution:     nov / sum,
		UnknownContribution:     rem / sum,
	}
}
