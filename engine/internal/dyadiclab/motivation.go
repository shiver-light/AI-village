package dyadiclab

import (
	"math"
	"math/rand"
)

// UtilityBreakdown records every component of the unified utility formula:
// Utility(action) =
//     ExpectedNeedSatisfaction
//   + ExpectedRelationshipBenefit
//   + LearnedReward
//   - ExpectedRejectionCost
//   - AutonomyCost
//   - AttachmentAvoidanceCost
//   - ActionEffort
// (+ BaselineBias)
type UtilityBreakdown struct {
	Action                      ActionType `json:"action"`
	ExpectedNeedSatisfaction    float64    `json:"expected_need_satisfaction"`
	ExpectedRelationshipBenefit float64    `json:"expected_relationship_benefit"`
	LearnedReward               float64    `json:"learned_reward"`
	ExpectedRejectionCost       float64    `json:"expected_rejection_cost"`
	AutonomyCost                float64    `json:"autonomy_cost"`
	AttachmentAvoidanceCost     float64    `json:"attachment_avoidance_cost"`
	ActionEffort                float64    `json:"action_effort"`
	BaselineBias                float64    `json:"baseline_bias"`
	TotalUtility                float64    `json:"total_utility"`
}

// ComputeActionUtility evaluates an eligible action for an agent given an Observation
// and externalized ActionWeightProfile, respecting AblationFlags.
func ComputeActionUtility(agent *Agent, obs Observation, action ActionType, w ActionWeightProfile, ablation ...AblationFlags) UtilityBreakdown {
	var ab AblationFlags
	if len(ablation) > 0 {
		ab = ablation[0]
	}
	if ab.DisableRomanticMotivation {
		w.RomanticNeedWeight = 0
		w.RomanticAttractWeight = 0
		w.CommitmentWeight = 0
	}
	if ab.DisableSexualMotivation {
		w.SexualNeedWeight = 0
		w.SexualAttractWeight = 0
	}
	if ab.DisableAvoidance {
		w.AvoidanceCostWeight = 0
	}
	if ab.DisableLearning {
		w.LearnedRewardWeight = 0
	}

	p := agent.Psych

	// 1. ExpectedNeedSatisfaction: weighted sum of relevant dynamic needs,
	// modulated by stable drives and target-specific attraction for target-directed expressions.
	romNeed := p.Needs.RomanticNeed * (0.5 + 0.5*p.Traits.RomanticDrive)
	sexNeed := p.Needs.SexualNeed * (0.5 + 0.5*p.Traits.SexualDrive)
	if action == ActionExpressRomanticInterest || action == ActionProposeRelationship || action == ActionInvite {
		romNeed *= (0.15 + 0.85*p.Relation.RomanticAttraction)
	}
	if action == ActionExpressSexualInterest || action == ActionIntimateInteraction {
		sexNeed *= (0.15 + 0.85*p.Relation.SexualAttraction)
	}
	expectedNeedSat := w.RomanticNeedWeight*romNeed +
		w.SexualNeedWeight*sexNeed +
		w.IntimacyNeedWeight*p.Needs.IntimacyNeed +
		w.SecurityNeedWeight*p.Needs.SecurityNeed +
		w.AutonomyNeedWeight*p.Needs.AutonomyNeed

	// 2. ExpectedRelationshipBenefit: target-specific attraction/trust/intimacy/commitment
	// scaled by subjective expectation of positive response for approach/expression actions.
	responseFactor := 1.0
	if IsInitiatingSocialOrRomantic(action) {
		responseFactor = 0.4 + 0.6*p.Predictions.ExpectedPositiveResponse
	}
	expectedRelBenefit := responseFactor * (w.RomanticAttractWeight*p.Relation.RomanticAttraction +
		w.SexualAttractWeight*p.Relation.SexualAttraction +
		w.TrustWeight*p.Relation.Trust +
		w.IntimacyWeight*p.Relation.Intimacy +
		w.CommitmentWeight*p.Relation.Commitment)

	// 3. LearnedReward: Q-value for this action category (defaults to 0).
	cat := ActionCategory(action)
	qVal := agent.QValues[cat]
	learnedReward := w.LearnedRewardWeight * qVal

	// 4. ExpectedRejectionCost: perceived rejection risk amplified by attachment anxiety.
	anxietyAmp := 1.0 + 0.5*p.Traits.AttachmentAnxiety
	expectedRejCost := w.RejectionCostWeight * p.Predictions.PerceivedRejectionRisk * anxietyAmp

	// 5. AutonomyCost: cost to personal autonomy when committing/accepting/investing.
	autonomyCost := w.AutonomyCostWeight * p.Needs.AutonomyNeed

	// 6. AttachmentAvoidanceCost: avoidance trait penalty (or negative weight for withdrawal/decline).
	avoidanceCost := w.AvoidanceCostWeight * p.Traits.AttachmentAvoidance

	// 7. ActionEffort: fixed effort cost.
	effort := w.ActionEffort

	// Situational modulation for availability & conversation continuity (purely from Observation).
	bias := w.BaselineBias
	if action == ActionContinueConversation && obs.SelfInConversation {
		bias += 0.12
	}
	if action == ActionRequestSpace && obs.SpaceCooldownSteps > 0 {
		bias -= 0.15
	}

	total := expectedNeedSat + expectedRelBenefit + learnedReward -
		expectedRejCost - autonomyCost - avoidanceCost - effort + bias

	return UtilityBreakdown{
		Action:                      action,
		ExpectedNeedSatisfaction:    totalRound(expectedNeedSat),
		ExpectedRelationshipBenefit: totalRound(expectedRelBenefit),
		LearnedReward:               totalRound(learnedReward),
		ExpectedRejectionCost:       totalRound(expectedRejCost),
		AutonomyCost:                totalRound(autonomyCost),
		AttachmentAvoidanceCost:     totalRound(avoidanceCost),
		ActionEffort:                totalRound(effort),
		BaselineBias:                totalRound(bias),
		TotalUtility:                totalRound(total),
	}
}

func totalRound(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return math.Round(v*1000000) / 1000000
}

// SoftmaxProbabilities computes numerically stable Softmax probabilities over utilities.
func SoftmaxProbabilities(utilities []float64, temperature float64) []float64 {
	n := len(utilities)
	if n == 0 {
		return nil
	}
	if temperature <= 1e-6 {
		temperature = 1e-6
	}
	maxU := utilities[0]
	for i := 1; i < n; i++ {
		if utilities[i] > maxU {
			maxU = utilities[i]
		}
	}
	exps := make([]float64, n)
	sum := 0.0
	for i, u := range utilities {
		e := math.Exp((u - maxU) / temperature)
		if math.IsNaN(e) || math.IsInf(e, 0) {
			e = 0
		}
		exps[i] = e
		sum += e
	}
	probs := make([]float64, n)
	if sum <= 0 {
		uni := 1.0 / float64(n)
		for i := range probs {
			probs[i] = uni
		}
		return probs
	}
	for i := range exps {
		probs[i] = exps[i] / sum
	}
	return probs
}

// SampleFromProbabilities samples an index from probs using a seeded RNG.
func SampleFromProbabilities(rng *rand.Rand, probs []float64) int {
	if len(probs) == 0 {
		return -1
	}
	r := rng.Float64()
	cum := 0.0
	for i, p := range probs {
		cum += p
		if r <= cum {
			return i
		}
	}
	return len(probs) - 1
}
