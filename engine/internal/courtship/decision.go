package courtship

import (
	"math"
	"sort"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/relcognition"
)

// ActionUtilityResult holds the transparent breakdown of a candidate courtship action's utility.
type ActionUtilityResult struct {
	Action                     RomanticActionType     `json:"action"`
	Category                   RomanticActionCategory `json:"category"`
	TargetID                   string                 `json:"target_id"`
	Allowed                    bool                   `json:"allowed"`
	DisallowedReason           string                 `json:"disallowed_reason,omitempty"`
	ExpectedEmotionalReward    float64                `json:"expected_emotional_reward"`
	ExpectedRelationshipProg   float64                `json:"expected_relationship_progress"`
	ExpectedInformationGain    float64                `json:"expected_information_gain"`
	ExpectedReciprocity        float64                `json:"expected_reciprocity"`
	ExpectedRelief             float64                `json:"expected_relief"`
	ExpectedRejectionCost      float64                `json:"expected_rejection_cost"`
	ExpectedEmbarrassmentCost  float64                `json:"expected_embarrassment_cost"`
	ExpectedFriendshipLoss     float64                `json:"expected_friendship_loss"`
	ExpectedPrivacyCost        float64                `json:"expected_privacy_cost"`
	ExpectedOpportunityCost    float64                `json:"expected_opportunity_cost"`
	ExpectedFutureRegret       float64                `json:"expected_future_regret"`
	EffortCost                 float64                `json:"effort_cost"`
	Uncertainty                float64                `json:"uncertainty"`
	FinalUtility               float64                `json:"final_utility"`
}

// ProspectValue applies configurable prospect-theory value weighting:
// gains: x^alpha; losses: -lambda * |x|^beta.
func ProspectValue(x, alpha, beta, lambda float64) float64 {
	if x >= 0 {
		return math.Pow(x, alpha)
	}
	return -lambda * math.Pow(-x, beta)
}

// IsActionBlockedByRejectionOrBoundary enforces hard boundary & explicit rejection filtering
// BEFORE utility comparison. High attraction or reward NEVER overrides this filter.
func IsActionBlockedByRejectionOrBoundary(
	boundaries []relcognition.PersonalRelationshipBoundary,
	rejections []RejectionRecord,
	actorID, targetID string,
	action RomanticActionType,
	now int64,
) (bool, string) {
	// 1. Check PersonalRelationshipBoundary from Phase 3.5C-1
	if ok, reason := relcognition.CanPerformAction(boundaries, actorID, string(action)); !ok {
		return true, reason
	}
	// Map courtship actions to boundary categories
	if action == ActExpressAttraction || action == ActExpressRomanticInterest ||
		action == ActAskForDate || action == ActProposeRomanticRelationship ||
		action == ActExpressSpecialInterest {
		if ok, reason := relcognition.CanPerformAction(boundaries, actorID, "NoRomanticAdvances"); !ok {
			return true, reason
		}
	}

	// 2. Check explicit rejections (romantic/relationship/distance/no-contact NEVER auto-expire)
	for _, r := range rejections {
		if !r.Active || r.RejectorID != targetID || r.TargetID != actorID {
			continue
		}
		if r.Scope == RejectSpecificTime || r.Scope == RejectActivity {
			if r.ExpiresAt > 0 && now > r.ExpiresAt {
				continue
			}
		}
		switch r.Scope {
		case RejectNoContact:
			if action != ActWait && action != ActWithdraw && action != ActAbandonPursuit {
				return true, "blocked by NoContactBoundary"
			}
		case RejectRequestDistance:
			if action != ActWait && action != ActWithdraw && action != ActReduceContact && action != ActAbandonPursuit {
				return true, "blocked by RequestForDistance"
			}
		case RejectRomanticInterest, RejectRelationship:
			if action == ActExpressAttraction || action == ActExpressRomanticInterest ||
				action == ActAskForDate || action == ActDiscussMutualFeelings ||
				action == ActProposeRomanticRelationship || action == ActExpressSpecialInterest ||
				action == ActExpressEnjoymentOfCompany || action == ActAskRelationshipPreference {
				return true, "blocked by explicit " + string(r.Scope)
			}
		}
	}
	return false, ""
}

type candidateSpec struct {
	action       RomanticActionType
	category     RomanticActionCategory
	clarity      float64
	exposureRisk float64
	infoGain     float64
	progress     float64
	effort       float64
}

var defaultCandidates = []candidateSpec{
	{ActWait, CatWithdrawalOrWait, 0.0, 0.0, 0.0, 0.0, 0.0},
	{ActDelayExpression, CatWithdrawalOrWait, 0.05, 0.02, 0.02, 0.0, 0.02},
	{ActMaintainFriendship, CatWithdrawalOrWait, 0.10, 0.05, 0.05, 0.10, 0.10},
	{ActStartConversation, CatOrdinarySocial, 0.15, 0.08, 0.15, 0.18, 0.12},
	{ActSpendTimeTogether, CatOrdinarySocial, 0.22, 0.12, 0.22, 0.26, 0.18},
	{ActInviteToSharedActivity, CatProactiveAttention, 0.35, 0.20, 0.32, 0.35, 0.22},
	{ActExpressSpecialInterest, CatIndirectExpression, 0.48, 0.35, 0.42, 0.44, 0.25},
	{ActAskRelationshipPreference, CatIndirectExpression, 0.55, 0.42, 0.62, 0.40, 0.26},
	{ActAskForDate, CatDirectExpression, 0.78, 0.65, 0.72, 0.65, 0.32},
	{ActExpressRomanticInterest, CatDirectExpression, 0.88, 0.78, 0.82, 0.72, 0.35},
	{ActProposeRomanticRelationship, CatDirectExpression, 0.96, 0.90, 0.90, 0.90, 0.42},
}

// EvaluateCandidateActions scores all legal courtship actions using bounded signaling game
// (Level 0/1/2), prospect-theory risk weighting, information gain, and anticipated regret.
func EvaluateCandidateActions(
	prof CourtshipProfile,
	mot CourtshipMotivation,
	perceivedReciprocity float64,
	uncertainty float64,
	friendshipValue float64,
	opp *SocialOpportunity,
	targetBoundaries []relcognition.PersonalRelationshipBoundary,
	rejections []RejectionRecord,
	needTimeUntil int64,
	opportunityScarcity float64,
	now int64,
	cfg config.CourtshipConfig,
) []ActionUtilityResult {
	results := make([]ActionUtilityResult, 0, len(defaultCandidates))
	alpha := cfg.RomanticRisk.ProspectAlpha
	beta := cfg.RomanticRisk.ProspectBeta
	if alpha <= 0 {
		alpha = 0.88
	}
	if beta <= 0 {
		beta = 0.88
	}

	privacy := 0.6
	audiencePenalty := 0.0
	if opp != nil {
		privacy = opp.PrivacyLevel
		if len(opp.SocialAudience) > 0 {
			audiencePenalty = cfg.SocialOpportunity.PublicAudiencePressureWeight * math.Min(1.0, float64(len(opp.SocialAudience))/4.0)
		}
	}

	for _, c := range defaultCandidates {
		res := ActionUtilityResult{
			Action:      c.action,
			Category:    c.category,
			TargetID:    mot.TargetOrEmpty(opp),
			Uncertainty: uncertainty,
			EffortCost:  c.effort,
		}

		// Hard boundary / explicit rejection filter FIRST
		if opp != nil {
			if blocked, reason := IsActionBlockedByRejectionOrBoundary(targetBoundaries, rejections, prof.AgentID, opp.TargetID, c.action, now); blocked {
				res.Allowed = false
				res.DisallowedReason = reason
				res.FinalUtility = -999.0
				results = append(results, res)
				continue
			}
		}
		if needTimeUntil > now && (c.category == CatDirectExpression || c.action == ActProposeRomanticRelationship) {
			res.Allowed = false
			res.DisallowedReason = "target requested time (NeedTime cooldown)"
			res.FinalUtility = -999.0
			results = append(results, res)
			continue
		}
		if c.action == ActProposeRomanticRelationship && mot.RelationshipReadiness < cfg.RomanticDisclosure.MinReadinessForProposal {
			res.Allowed = false
			res.DisallowedReason = "insufficient relationship readiness for proposal"
			res.FinalUtility = -999.0
			results = append(results, res)
			continue
		}
		if (c.action == ActExpressRomanticInterest || c.action == ActAskForDate) && mot.RomanticInterest < cfg.RomanticDisclosure.MinInterestForExpression {
			res.Allowed = false
			res.DisallowedReason = "insufficient romantic interest"
			res.FinalUtility = -999.0
			results = append(results, res)
			continue
		}

		res.Allowed = true

		// Bounded reasoning depth (Level 0 vs Level 1 vs Level 2)
		pRecip := perceivedReciprocity
		if prof.ReasoningDepth == 0 {
			// Level 0: heavily driven by own desire + impulsivity
			pRecip = Clamp01(0.5*pRecip + 0.5*mot.RomanticInterest)
		} else if prof.ReasoningDepth == 2 {
			// Level 2: accounts for whether receiver will even understand an indirect signal
			understandProb := Clamp01(c.clarity + 0.25*prof.Directness - 0.20*(1.0-privacy))
			pRecip = Clamp01(pRecip * (0.45 + 0.55*understandProb))
		}
		res.ExpectedReciprocity = pRecip

		if c.category == CatWithdrawalOrWait {
			regretCost := cfg.RomanticRisk.AnticipatedRegretWeight * prof.AnticipatedRegretSens * opportunityScarcity * mot.RomanticInterest
			uncertaintyCost := 0.15 * (1.0 - prof.UncertaintyTolerance) * uncertainty
			res.ExpectedFutureRegret = regretCost
			res.FinalUtility = cfg.RomanticActions.WaitBaseUtility + 0.15*prof.Patience + 0.20*friendshipValue*prof.FriendshipPreservation - regretCost - uncertaintyCost
			results = append(results, res)
			continue
		}

		// Positive expectations
		emoReward := pRecip * (0.4*mot.RomanticInterest + 0.6*mot.RelationshipDesire) * (0.5 + 0.5*c.progress)
		relProg := pRecip * c.progress * mot.CourtshipIntent
		infoGain := c.infoGain * uncertainty * (0.4 + 0.6*(1.0-prof.UncertaintyTolerance))
		relief := c.clarity * (1.0 - prof.UncertaintyTolerance) * 0.35

		// Negative risks (scaled by prospect-theory loss aversion)
		pReject := Clamp01(1.0 - pRecip)
		rejCost := pReject * c.exposureRisk * (0.5 + 0.8*prof.RejectionSensitivity)
		embCost := pReject * c.exposureRisk * (audiencePenalty + 0.5*prof.EmbarrassmentSensitivity)
		friendLoss := pReject * c.clarity * friendshipValue * prof.FriendshipPreservation * cfg.RomanticRisk.FriendshipLossWeight
		privCost := c.exposureRisk * prof.PrivacyPreference * (1.0 - privacy)
		oppCost := cfg.RomanticActions.TimeCostWeight * c.effort

		res.ExpectedEmotionalReward = emoReward
		res.ExpectedRelationshipProg = relProg
		res.ExpectedInformationGain = infoGain
		res.ExpectedRelief = relief
		res.ExpectedRejectionCost = rejCost
		res.ExpectedEmbarrassmentCost = embCost
		res.ExpectedFriendshipLoss = friendLoss
		res.ExpectedPrivacyCost = privCost
		res.ExpectedOpportunityCost = oppCost

		rawGain := cfg.RomanticUtility.EmotionalRewardWeight*emoReward +
			cfg.RomanticUtility.RelationshipProgressWeight*relProg +
			cfg.RomanticUtility.InformationGainWeight*infoGain +
			cfg.RomanticUtility.ReliefWeight*relief +
			0.15*opportunityScarcity*c.clarity

		rawLoss := cfg.RomanticUtility.RejectionCostWeight*rejCost +
			cfg.RomanticUtility.EmbarrassmentCostWeight*embCost +
			friendLoss + privCost + oppCost + c.effort*0.15

		if cfg.Modules.ProspectRiskEval {
			res.FinalUtility = ProspectValue(rawGain, alpha, beta, prof.LossAversion) +
				ProspectValue(-rawLoss, alpha, beta, prof.LossAversion)
		} else {
			res.FinalUtility = rawGain - rawLoss
		}
		results = append(results, res)
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Allowed != results[j].Allowed {
			return results[i].Allowed
		}
		return results[i].FinalUtility > results[j].FinalUtility
	})
	return results
}

func (m CourtshipMotivation) TargetOrEmpty(opp *SocialOpportunity) string {
	if opp != nil {
		return opp.TargetID
	}
	return ""
}
