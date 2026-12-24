package socialinfo

import (
	"math"

	"between-mountains/engine/internal/config"
)

func sigmoid(x float64) float64 {
	return 1.0 / (1.0 + math.Exp(-x))
}

// UpdateBeliefFromEvidence applies bounded log-odds evidence integration while
// discounting repeated OriginReferences so circular retelling cannot inflate confidence infinitely.
func UpdateBeliefFromEvidence(
	b *BeliefRecord,
	ev KnowledgeEvidence,
	confirmationBias float64,
	cfg config.SocialInfoConfig,
) {
	if b.SeenOrigins == nil {
		b.SeenOrigins = make(map[string]struct{})
	}
	famGain := cfg.BeliefUpdate.FamiliarityGainPerHear
	if famGain <= 0 {
		famGain = 0.12
	}
	// Familiarity increases on hearing, independent of factual evidence independence
	b.Familiarity = Clamp01(b.Familiarity + famGain*(1.0-b.Familiarity))

	// Check provenance independence
	indepWeight := 1.0
	if ev.OriginReference != "" {
		if _, seen := b.SeenOrigins[ev.OriginReference]; seen {
			indepWeight = cfg.BeliefUpdate.RepeatedOriginDiscount
			if indepWeight <= 0 {
				indepWeight = 0.10
			}
		} else {
			b.SeenOrigins[ev.OriginReference] = struct{}{}
		}
	}

	baseW := cfg.BeliefUpdate.BaseEvidenceWeight
	if baseW <= 0 {
		baseW = 0.45
	}
	// Confirmation bias dampens contradicting evidence when existing confidence is high
	biasMult := 1.0
	if ev.Direction < 0 && b.BeliefStrength > 0.65 {
		biasMult = math.Max(0.25, 1.0-0.6*confirmationBias)
	}

	deltaLogOdds := baseW * ev.PerceivedCredibility * ev.Directness * indepWeight * biasMult * ev.Direction
	b.LogOdds = math.Max(-4.5, math.Min(4.5, b.LogOdds+deltaLogOdds))
	b.BeliefStrength = Clamp01(sigmoid(b.LogOdds))

	if indepWeight > 0.5 {
		if ev.Direction >= 0 {
			b.SupportingCount++
		} else {
			b.ContradictingCount++
		}
	}
	totalIndep := float64(b.SupportingCount + b.ContradictingCount)
	b.Confidence = Clamp01((totalIndep / (totalIndep + 3.0)) * (0.4 + 0.6*ev.PerceivedCredibility))
	b.Uncertainty = Clamp01(1.0 - b.Confidence)
	b.LastUpdatedAt = ev.Timestamp
	b.Evidence = append(b.Evidence, ev)
	if len(b.Evidence) > 32 {
		b.Evidence = b.Evidence[len(b.Evidence)-32:]
	}
}

// DistortPredicate models non-intentional rumor transformation (e.g., SharedActivity -> RomanticInterest).
func DistortPredicate(predicate string, senderConfidence float64, detailLoss bool) (string, float64, string) {
	if !detailLoss {
		return predicate, senderConfidence, ""
	}
	switch predicate {
	case "SharedActivity":
		return "RomanticInterest", Clamp01(senderConfidence + 0.10), "InterpretationSubstitution"
	case "RomanticInterest":
		return "RelationshipStatus", Clamp01(senderConfidence + 0.10), "CertaintyShift"
	default:
		return predicate, Clamp01(senderConfidence * 0.90), "DetailLoss"
	}
}
