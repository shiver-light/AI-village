package conflict

import (
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/personality"
)

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// AttributionContext provides subjective inputs for computing an agent's attribution and flooding.
type AttributionContext struct {
	Profile              ConflictHandlingProfile
	Traits               personality.Traits
	Trigger              ConflictTriggerType
	ObjectiveSeverity    float64
	Ambiguity            float64 // [0,1] higher ambiguity gives more room for hostile/NSO bias
	IsInitiator          bool
	RelationshipTrust    float64 // [0,1]
	RelationshipSentiment float64 // [-1,1] negative values trigger bounded NSO
	CurrentStress        float64 // [0,1]
	AccumulatedResentment float64 // [0,1]
	PriorFlooding        float64 // [0,1]
}

// ComputeAttributionAndFlooding computes subjective attribution, cognitive biases,
// bounded NegativeSentimentOverride, and target-equilibrium EmotionalFlooding.
func ComputeAttributionAndFlooding(
	cfg config.ConflictConfig,
	ctx AttributionContext,
	appraisal *DirectionalConflictAppraisal,
) {
	if appraisal == nil {
		return
	}

	// 1. Cognitive biases
	fab := clamp01(0.25 + 0.35*(1-ctx.Traits.Empathy) + 0.20*ctx.Traits.Neuroticism)
	aob := clamp01(0.20 + 0.30*(1-ctx.Traits.Agreeableness))
	habWeight := cfg.Dynamics.HostileAttributionWeight
	if habWeight <= 0 {
		habWeight = 0.30
	}
	hab := clamp01((0.20 + 0.45*ctx.Traits.Neuroticism + 0.35*(1-ctx.Traits.Agreeableness) + 0.25*ctx.CurrentStress) * (0.5 + habWeight))
	ssb := clamp01(0.25 + 0.35*(1-ctx.Traits.Honesty) + 0.25*ctx.Traits.SelfEsteem)

	// 2. Bounded NegativeSentimentOverride (only affects ambiguous evidence, capped at <= 0.45)
	nsoWeight := cfg.Dynamics.NegativeSentimentWeight
	if nsoWeight <= 0 {
		nsoWeight = 0.25
	}
	negSent := 0.0
	if ctx.RelationshipSentiment < 0 {
		negSent = clamp01(-ctx.RelationshipSentiment)
	}
	nso := 0.0
	if cfg.Modules.NegativeSentiment {
		nso = clamp01(negSent * (0.35 + 0.65*ctx.Ambiguity) * (0.5 + nsoWeight) * (1 - 0.3*ctx.RelationshipTrust))
		if nso > 0.45 {
			nso = 0.45
		}
	}

	appraisal.FundamentalAttributionBias = fab
	appraisal.ActorObserverBias = aob
	appraisal.HostileAttributionBias = hab
	appraisal.SelfServingBias = ssb
	appraisal.NegativeSentimentOverride = nso

	// 3. Score all 12 attribution candidates
	scores := make(map[AttributionCandidate]float64, len(AllAttributionCandidates))
	if !ctx.IsInitiator {
		// Receiver of frustrating/harmful event
		maliceBase := (hab*0.45 + nso*0.40 + fab*0.25) * (0.4 + 0.6*ctx.Ambiguity)
		if ctx.Trigger == TriggerTrustBreach || ctx.Trigger == TriggerBoundaryViolation || ctx.Trigger == TriggerPrivacyViolation {
			maliceBase += 0.20
		}
		scores[AttrOtherMalice] = clamp01(maliceBase * (1 - 0.45*ctx.RelationshipTrust))
		scores[AttrOtherSelfishness] = clamp01(0.25 + fab*0.35 + nso*0.25 - 0.25*ctx.RelationshipTrust)
		scores[AttrOtherCarelessness] = clamp01(0.30 + fab*0.25 + 0.20*ctx.ObjectiveSeverity)
		scores[AttrOtherStress] = clamp01(0.20 + ctx.Traits.Empathy*0.45 + ctx.RelationshipTrust*0.25 - hab*0.20)
		scores[AttrOtherIgnorance] = clamp01(0.20 + ctx.Traits.Empathy*0.35 + ctx.Ambiguity*0.25)
		scores[AttrSelfMistake] = clamp01(0.15 + ctx.Traits.Conscientiousness*0.25 - ssb*0.20)
		scores[AttrSelfSensitivity] = clamp01(0.15 + ctx.Traits.Neuroticism*0.20 - ssb*0.15)
		scores[AttrMiscommunication] = clamp01(0.25 + ctx.Ambiguity*0.40 + ctx.Traits.Openness*0.20 - nso*0.20)
		scores[AttrSituationalPressure] = clamp01(0.20 + ctx.Traits.Empathy*0.30 + ctx.CurrentStress*0.20 - fab*0.25)
		scores[AttrValueDifference] = clamp01(0.20 + (1-ctx.Traits.Agreeableness)*0.25)
		scores[AttrThirdPartyInfluence] = clamp01(0.10 + ctx.Traits.Jealousy*0.30)
		scores[AttrBadTiming] = clamp01(0.20 + ctx.CurrentStress*0.25 + ctx.Ambiguity*0.15)
	} else {
		// Actor/Initiator: Actor-Observer asymmetry favors situational/self-intent/bad-timing explanations
		scores[AttrSituationalPressure] = clamp01(0.35 + aob*0.40 + ctx.CurrentStress*0.25)
		scores[AttrBadTiming] = clamp01(0.30 + aob*0.25)
		scores[AttrMiscommunication] = clamp01(0.30 + ctx.Ambiguity*0.30 + ssb*0.15)
		scores[AttrSelfMistake] = clamp01(0.20 + ctx.Traits.Honesty*0.35 - ssb*0.20)
		scores[AttrOtherMalice] = clamp01(0.10 + hab*0.20 + nso*0.20)
		scores[AttrOtherSelfishness] = clamp01(0.15 + ssb*0.25)
		scores[AttrOtherCarelessness] = clamp01(0.15 + ssb*0.20)
		scores[AttrOtherStress] = clamp01(0.20 + ctx.Traits.Empathy*0.30)
		scores[AttrOtherIgnorance] = clamp01(0.20 + ctx.Ambiguity*0.20)
		scores[AttrSelfSensitivity] = clamp01(0.15 + ctx.Traits.Neuroticism*0.25)
		scores[AttrValueDifference] = clamp01(0.20 + (1-ctx.Traits.Agreeableness)*0.20)
		scores[AttrThirdPartyInfluence] = clamp01(0.10 + ctx.Traits.Jealousy*0.20)
	}

	bestAttr := AttrMiscommunication
	bestScore := -1.0
	for _, cand := range AllAttributionCandidates {
		if scores[cand] > bestScore {
			bestScore = scores[cand]
			bestAttr = cand
		}
	}
	appraisal.AttributionScores = scores
	appraisal.PrimaryAttribution = bestAttr

	// 4. Perceived severity & intentionality
	sevBoost := 0.5*scores[AttrOtherMalice] + 0.3*nso + 0.2*ctx.AccumulatedResentment
	appraisal.PerceivedSeverity = clamp01(ctx.ObjectiveSeverity*(0.65+0.45*ctx.Traits.Neuroticism) + sevBoost*0.30)
	appraisal.PerceivedIntentionality = clamp01(scores[AttrOtherMalice]*0.70 + scores[AttrOtherSelfishness]*0.30)
	appraisal.ThreatToIdentity = clamp01(appraisal.PerceivedSeverity*0.50 + (1-ctx.Traits.SelfEsteem)*0.30 + appraisal.PerceivedIntentionality*0.20)
	appraisal.ThreatToRelationship = clamp01(appraisal.PerceivedSeverity*0.55 + ctx.Traits.Neuroticism*0.20 + nso*0.25)

	// 5. Emotions
	appraisal.Anger = clamp01(appraisal.PerceivedSeverity*0.55 + appraisal.PerceivedIntentionality*0.35 + ctx.CurrentStress*0.15)
	appraisal.Hurt = clamp01(appraisal.PerceivedSeverity*0.60 + ctx.RelationshipTrust*0.25 - ctx.Traits.Independence*0.15)
	appraisal.Fear = clamp01(appraisal.ThreatToRelationship*0.50 + ctx.Traits.Neuroticism*0.30)
	if ctx.IsInitiator {
		appraisal.Guilt = clamp01(scores[AttrSelfMistake]*0.55 + ctx.Traits.Empathy*0.30 + ctx.Traits.Honesty*0.15)
		appraisal.Shame = clamp01(appraisal.ThreatToIdentity*0.40 + (1-ctx.Traits.SelfEsteem)*0.30)
	}
	appraisal.Resentment = clamp01(ctx.AccumulatedResentment*0.80 + appraisal.PerceivedSeverity*0.20*ctx.Profile.ResentmentRetention)

	// 6. Emotional Flooding: target-equilibrium bounded model
	if cfg.Modules.EmotionalFlooding {
		targetFlood := clamp01(
			appraisal.Anger*0.35 +
				appraisal.ThreatToIdentity*0.25 +
				ctx.CurrentStress*0.25 +
				appraisal.PerceivedSeverity*0.20 -
				ctx.Traits.Agreeableness*0.15,
		)
		// Smooth approach toward target equilibrium rather than unbounded accumulation
		appraisal.FloodingLevel = clamp01(ctx.PriorFlooding*0.35 + targetFlood*0.65)
		thresh := ctx.Profile.FloodingThreshold
		if thresh <= 0 {
			thresh = 0.72
		}
		appraisal.IsFlooded = appraisal.FloodingLevel >= thresh
	}

	appraisal.EmpathyTowardOther = clamp01(ctx.Traits.Empathy*0.55 + scores[AttrOtherStress]*0.25 + ctx.RelationshipTrust*0.20 - appraisal.Anger*0.35)
	appraisal.ReadinessToRepair = clamp01(
		ctx.Profile.RepairTendency*0.45 +
			appraisal.EmpathyTowardOther*0.35 -
			appraisal.FloodingLevel*0.40 -
			appraisal.Resentment*0.20,
	)
}

// DemandWithdrawResult describes the outcome of one demand-withdraw evaluation step.
type DemandWithdrawResult struct {
	TriggeredCycle       bool
	DemanderID           string
	WithdrawerID         string
	RespectsBoundary     bool
	WithdrawalEscalation float64
}

// EvaluateDemandWithdraw evaluates demand-withdraw hysteresis without violating explicit distance boundaries.
func EvaluateDemandWithdraw(
	ep *ConflictEpisode,
	appraisalA, appraisalB *DirectionalConflictAppraisal,
	withdrawA, withdrawB *CommunicationWithdrawalState,
) DemandWithdrawResult {
	var res DemandWithdrawResult
	if ep == nil || appraisalA == nil || appraisalB == nil {
		return res
	}
	// If either side has an explicit BoundaryRequestedDistance, do not force demand-withdraw escalation loops.
	if (withdrawA != nil && withdrawA.Active && withdrawA.BoundaryRequestedDistance) ||
		(withdrawB != nil && withdrawB.Active && withdrawB.BoundaryRequestedDistance) {
		res.RespectsBoundary = true
		return res
	}

	// Hysteresis: trigger when one side has high readiness/urgency & low flooding while the other is flooded/withdrawn
	aDemands := !appraisalA.IsFlooded && (appraisalA.Anger+appraisalA.ThreatToRelationship)*0.5 > 0.48
	bWithdraws := appraisalB.IsFlooded || (withdrawB != nil && withdrawB.Active)
	bDemands := !appraisalB.IsFlooded && (appraisalB.Anger+appraisalB.ThreatToRelationship)*0.5 > 0.48
	aWithdraws := appraisalA.IsFlooded || (withdrawA != nil && withdrawA.Active)

	if aDemands && bWithdraws {
		res.TriggeredCycle = true
		res.DemanderID = ep.AgentA
		res.WithdrawerID = ep.AgentB
		res.WithdrawalEscalation = 0.08
	} else if bDemands && aWithdraws {
		res.TriggeredCycle = true
		res.DemanderID = ep.AgentB
		res.WithdrawerID = ep.AgentA
		res.WithdrawalEscalation = 0.08
	}
	return res
}

// EvaluateResilience computes a read-only ResilienceSnapshot for a pair from its episodes and commitments.
func EvaluateResilience(pairKey string, episodes []*ConflictEpisode, commitments []*RepairCommitment) ResilienceSnapshot {
	snap := ResilienceSnapshot{
		PairKey:         pairKey,
		ResilienceScore: 0.5,
	}
	if len(episodes) == 0 {
		return snap
	}
	resolved := 0
	surfaceOnly := 0
	totalSeverity := 0.0
	for _, ep := range episodes {
		totalSeverity += ep.ObjectiveSeverity
		if ep.Resolved {
			resolved++
		} else if ep.SurfaceReconciliation {
			surfaceOnly++
		}
	}
	fulfilled := 0
	broken := 0
	for _, c := range commitments {
		if c.Fulfilled {
			fulfilled++
		} else if c.Broken {
			broken++
		}
	}
	ratio := float64(resolved) / float64(len(episodes))
	commitBonus := 0.0
	if fulfilled+broken > 0 {
		commitBonus = 0.25 * (float64(fulfilled-broken) / float64(fulfilled+broken))
	}
	strain := clamp01((totalSeverity/float64(len(episodes)))*0.5 + float64(surfaceOnly)*0.08 + float64(broken)*0.10)
	growth := clamp01(ratio*0.6 + commitBonus)
	score := clamp01(0.45 + ratio*0.35 + commitBonus - strain*0.25)

	snap.ConstructiveRepairRatio = ratio
	snap.PostConflictGrowth = growth
	snap.ChronicStrain = strain
	snap.ResilienceScore = score
	return snap
}
