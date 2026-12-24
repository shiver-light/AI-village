package experience

import (
	"fmt"
	"math"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/drives"
)

type HabitRecord struct {
	Key             string  `json:"key"` // context|behavior
	Cue             string  `json:"cue"`
	Context         string  `json:"context"`
	Behavior        string  `json:"behavior"`
	ExpectedReward  float64 `json:"expected_reward"`
	ActualReward    float64 `json:"actual_reward"`
	HabitStrength   float64 `json:"habit_strength"`
	RepetitionCount int     `json:"repetition_count"`
	Flexibility     float64 `json:"flexibility"`
	LastPerformedAt int64   `json:"last_performed_at"`
}

type HedonicState struct {
	StimulusAdaptation map[string]float64 `json:"stimulus_adaptation"` // behavior/target -> [0,1] adaptation level
	RewardBaseline     float64            `json:"reward_baseline"`
}

type NostalgiaRecord struct {
	Kind            string  `json:"kind"` // NostalgiaForPerson, NostalgiaForExperience, NostalgiaForPastSelf, NostalgiaForPossibility
	TargetID        string  `json:"target_id,omitempty"`
	ExperienceID    string  `json:"experience_id,omitempty"`
	Intensity       float64 `json:"intensity"`
	EmotionalWarmth float64 `json:"emotional_warmth"`
	Wistfulness     float64 `json:"wistfulness"`
	CreatedAt       int64   `json:"created_at"`
}

type SelfKnowledgeRevisionCandidate struct {
	PreferenceDomain      string  `json:"preference_domain"`
	PreviousBelief        float64 `json:"previous_belief"`
	AlternativeBelief     float64 `json:"alternative_belief"`
	SupportingEvidence    int     `json:"supporting_evidence"`
	ContradictingEvidence int     `json:"contradicting_evidence"`
	Confidence            float64 `json:"confidence"`
	EmotionalCost         float64 `json:"emotional_cost"`
	Decision              string  `json:"decision"` // Accepted, Partial, Rejected, Deferred
	CreatedAt             int64   `json:"created_at"`
}

type LifeMilestone struct {
	MilestoneID    string   `json:"milestone_id"`
	SourceExpIDs   []string `json:"source_experience_ids"`
	Category       string   `json:"category"` // FirstExperience, ImportantEncounter, Achievement, Failure, RelationshipChange, IdentityDiscovery, PreferenceDiscovery
	OccurredAt     int64    `json:"occurred_at"`
	AgeAtEvent     int      `json:"age_at_event"`
	Importance     float64  `json:"importance"`
	OriginalMeaning string  `json:"original_meaning"`
	CurrentMeaning string   `json:"current_meaning"`
	AssociatedIDs  []string `json:"associated_agents,omitempty"`
}

// UpdateExperiencedPreferences updates ExperiencedPreference bounded by maxSingleChange & plasticity.
func UpdateExperiencedPreferences(
	pr *PreferenceRepresentation,
	rec *ExperienceRecord,
	cfg config.ExperienceConfig,
) {
	if pr == nil || rec == nil || !cfg.Experience.EnablePreferenceLearning {
		return
	}
	if rec.SettledReward {
		return
	}
	rec.SettledReward = true

	lr := cfg.Experience.Learning.PositiveLearningRate
	if rec.ImmediateEval.Satisfaction < 0.45 || rec.PredError.SatisfactionError < 0 {
		lr = cfg.Experience.Learning.NegativeLearningRate
	}
	if lr <= 0 {
		lr = 0.04
	}
	maxChg := cfg.Experience.Learning.MaxSinglePreferenceChange
	if maxChg <= 0 {
		maxChg = 0.04
	}

	credit := rec.CreditAssign.TargetContribution
	if credit <= 0 {
		credit = 0.25
	}

	outcomeSignal := drives.Clamp01(0.5*rec.ImmediateEval.Satisfaction + 0.5*rec.ImmediateEval.WellBeing)
	for attr, featVal := range rec.PerceivedFeatures {
		est, ok := pr.Experienced[attr]
		if !ok {
			est = &PreferenceEstimate{AttributeID: attr, PreferredValue: 0.5, Tolerance: 0.28, Importance: 0.5, Plasticity: 0.30}
			pr.Experienced[attr] = est
		}
		if est.Plasticity <= 0 {
			continue // Unmodifiable attributes remain unchanged
		}
		// If experience was satisfying (>0.55), move Experienced toward featVal; if unpleasant (<0.40), move away
		var delta float64
		if outcomeSignal >= 0.55 {
			delta = lr * est.Plasticity * credit * (outcomeSignal - 0.5) * 2.0 * (featVal - est.PreferredValue)
			est.PositiveEvidence += outcomeSignal
		} else if outcomeSignal <= 0.42 {
			delta = -lr * est.Plasticity * credit * (0.5 - outcomeSignal) * 2.0 * (featVal - est.PreferredValue)
			est.NegativeEvidence += (1.0 - outcomeSignal)
		}
		if math.Abs(delta) > maxChg {
			delta = math.Copysign(maxChg, delta)
		}
		est.PreferredValue = drives.Clamp01(est.PreferredValue + delta)
		est.EvidenceCount++
		est.Confidence = drives.Clamp01(est.Confidence + 0.07*(1.0-est.Confidence))
		est.LastUpdatedAt = rec.LastEvaluatedAt
	}
}

// ComputeCounterfactualRegret evaluates upward counterfactual regret from pre-choice alternatives only.
func ComputeCounterfactualRegret(estimatedAltOutcome, rememberedActual, responsibility, importance, conf float64) float64 {
	gap := math.Max(0, estimatedAltOutcome-rememberedActual)
	return drives.Clamp01(gap * drives.Clamp01(responsibility) * drives.Clamp01(importance) * drives.Clamp01(conf))
}

// EvaluateSelfDiscovery checks discrepancy between PerceivedPreference and ExperiencedPreference/RevealedPreference.
// Never copies ExperiencedPreference directly into PerceivedPreference; defensive agents may reject or defer.
func EvaluateSelfDiscovery(
	pr *PreferenceRepresentation,
	selfAwareness, cogFlex, defensiveTendency, selfAccept float64,
	cfg config.ExperienceConfig,
	now int64,
) []SelfKnowledgeRevisionCandidate {
	if pr == nil || !cfg.Experience.EnableSelfDiscovery {
		return nil
	}
	minEv := cfg.Experience.Learning.MinEvidenceForDiscovery
	if minEv <= 0 {
		minEv = 4
	}
	var out []SelfKnowledgeRevisionCandidate
	for attr, expEst := range pr.Experienced {
		if expEst.EvidenceCount < minEv || expEst.Confidence < 0.35 {
			continue
		}
		perEst, ok := pr.Perceived[attr]
		if !ok {
			continue
		}
		gap := math.Abs(expEst.PreferredValue - perEst.PreferredValue)
		if gap < 0.18 {
			continue
		}
		cand := SelfKnowledgeRevisionCandidate{
			PreferenceDomain:      attr,
			PreviousBelief:        math.Round(perEst.PreferredValue*1000) / 1000,
			AlternativeBelief:     math.Round(expEst.PreferredValue*1000) / 1000,
			SupportingEvidence:    expEst.EvidenceCount,
			ContradictingEvidence: perEst.EvidenceCount,
			Confidence:            expEst.Confidence,
			EmotionalCost:         drives.Clamp01(gap * (0.4 + 0.6*defensiveTendency)),
			CreatedAt:             now,
		}
		acceptScore := 0.35*selfAwareness + 0.30*cogFlex + 0.25*selfAccept + 0.20*expEst.Confidence - 0.45*defensiveTendency
		if acceptScore >= 0.55 {
			cand.Decision = "Accepted"
			perEst.PreferredValue = drives.Clamp01(perEst.PreferredValue + 0.35*(expEst.PreferredValue-perEst.PreferredValue))
			perEst.LastUpdatedAt = now
		} else if acceptScore >= 0.38 {
			cand.Decision = "Partial"
			perEst.PreferredValue = drives.Clamp01(perEst.PreferredValue + 0.15*(expEst.PreferredValue-perEst.PreferredValue))
			perEst.LastUpdatedAt = now
		} else if defensiveTendency > 0.65 {
			cand.Decision = "Rejected"
		} else {
			cand.Decision = "Deferred"
		}
		out = append(out, cand)
	}
	return out
}

func FormatNarrativeLine(agentName string, ms LifeMilestone) string {
	return fmt.Sprintf("[%s] %s：%s", ms.Category, agentName, ms.CurrentMeaning)
}
