package metacognition

import (
	"fmt"
	"math"
	"sort"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/drives"
)

func sigmoid(x float64) float64 {
	return 1.0 / (1.0 + math.Exp(-x))
}

// DetectSignal converts a simulator LatentSignal into a subjective InternalSignal (Layer 1 -> Layer 2).
// It NEVER copies TrueSourceType into InternalSignal.
func DetectSignal(
	latent LatentSignal,
	meta MetacognitiveProfile,
	cognitiveLoad float64,
	stress float64,
	avoidance float64,
	cfg config.MetacognitionConfig,
	now int64,
) (*InternalSignal, bool) {
	if !cfg.Metacognition.EnableSelfAwareness {
		return &InternalSignal{
			SignalID:                 latent.SignalID,
			TargetID:                 latent.TargetID,
			PerceivedIntensity:       latent.RawIntensity,
			DetectionConfidence:      1.0,
			IdentificationConfidence: 1.0,
			EmotionalValence:         latent.EmotionalValence,
			Arousal:                  latent.Arousal,
			Salience:                 latent.Salience,
			Ambiguity:                latent.Ambiguity,
			NoticeCues:               []string{"意识到对对象的关注"},
			CreatedAt:                now,
			LastUpdatedAt:            now,
		}, true
	}

	aw := cfg.Metacognition.Awareness
	defensivePressure := meta.DefensiveTendency * meta.ShameSensitivity * 0.6
	logit := (meta.SelfAwareness*aw.BaseWeight*2.0 - 0.5) +
		latent.RawIntensity*1.4 +
		latent.Salience*aw.SalienceWeight*1.5 -
		cognitiveLoad*aw.StressPenalty*1.2 -
		stress*aw.StressPenalty -
		avoidance*0.8 -
		defensivePressure*aw.DefensivePenalty*1.5

	detProb := sigmoid(logit)
	if detProb < 0.20 && latent.RawIntensity < 0.20 {
		return nil, false
	}

	// Perceived intensity can be attenuated by low awareness or amplified by rumination/anxiety
	biasAmp := 1.0 + (meta.RuminationTendency-0.5)*0.25 - defensivePressure*0.30
	perceivedInt := drives.Clamp01(latent.RawIntensity * (0.45 + 0.55*detProb) * biasAmp)
	idConf := drives.Clamp01(detProb * (0.4 + 0.6*meta.EmotionalGranularity) * (1.0 - 0.45*latent.Ambiguity))

	var cues []string
	if latent.Salience > 0.35 {
		cues = append(cues, "经常想到对方")
	}
	if latent.Arousal > 0.45 {
		cues = append(cues, "与对方相关时心绪波动明显")
	}
	if latent.RawIntensity > 0.35 {
		cues = append(cues, "希望了解更多或在意对方回应")
	}
	if len(cues) == 0 {
		cues = append(cues, "存在轻微但尚不明确的心理牵动")
	}

	return &InternalSignal{
		SignalID:                 latent.SignalID,
		TargetID:                 latent.TargetID,
		PerceivedIntensity:       perceivedInt,
		DetectionConfidence:      detProb,
		IdentificationConfidence: idConf,
		EmotionalValence:         latent.EmotionalValence,
		Arousal:                  latent.Arousal,
		Salience:                 latent.Salience,
		Ambiguity:                latent.Ambiguity,
		NoticeCues:               cues,
		CreatedAt:                now,
		LastUpdatedAt:            now,
	}, true
}

type AttributionContext struct {
	AgentID              string
	ObservedFamiliarity  float64
	ObservedValueSim     float64
	Loneliness           float64
	ValidationNeed       float64
	IndependenceSelfImg  float64 // Strong independent self-image can trigger motivated reasoning
	MoralSelfImg         float64
	PriorHypotheses      []AttributionHypothesis
	EvidenceScore        float64 // Aggregated non-duplicated evidence support [-1, 1]
}

// AttributeSignal generates competing & coexisting AttributionHypotheses strictly from
// InternalSignal + AttributionContext (NEVER reading LatentSignal.TrueSourceType).
func AttributeSignal(
	sig *InternalSignal,
	meta MetacognitiveProfile,
	actx AttributionContext,
	cfg config.MetacognitionConfig,
	now int64,
) *InterpretedState {
	if sig == nil {
		return nil
	}

	candidates := []string{
		"RomanticAttraction",
		"SexualAttraction",
		"CompanionshipNeed",
		"ValidationNeed",
		"IntellectualAdmiration",
		"Rivalry",
		"Guilt",
	}

	priorMap := make(map[string]float64, len(actx.PriorHypotheses))
	for _, ph := range actx.PriorHypotheses {
		priorMap[ph.HypothesisType] = ph.Confidence
	}

	var hyps []AttributionHypothesis
	for _, hType := range candidates {
		prior := priorMap[hType]
		if prior == 0 {
			prior = 0.20
		}

		var emoCompat, ctxCompat, selfCompat, motBias, support, contra float64
		switch hType {
		case "RomanticAttraction":
			if sig.EmotionalValence >= -0.1 {
				emoCompat = 0.35 + 0.35*sig.Arousal
			} else {
				contra = 0.25
			}
			ctxCompat = 0.20 + 0.25*actx.ObservedValueSim + 0.15*actx.ObservedFamiliarity
			// Misattribution bias: high loneliness or validation need can inflate Romantic hypothesis when AttributionAccuracy is low
			if cfg.Metacognition.EnableDesireMisattribution {
				misWeight := (1.0 - meta.AttributionAccuracy) * 0.45
				motBias += (actx.Loneliness*0.5 + actx.ValidationNeed*0.5) * misWeight
			}
			selfCompat = 0.30 * (1.0 - actx.IndependenceSelfImg*0.4)
		case "SexualAttraction":
			emoCompat = 0.25 + 0.45*sig.Arousal
			ctxCompat = 0.20
			// Moral self-image threat can suppress SexualAttraction interpretation via motivated reasoning
			if cfg.Metacognition.EnableMotivatedReasoning && actx.MoralSelfImg > 0.65 {
				motBias -= 0.25 * meta.NeedForPositiveSelfImage * meta.DefensiveTendency
			}
		case "CompanionshipNeed":
			emoCompat = 0.25 + 0.35*actx.Loneliness
			ctxCompat = 0.30 + 0.20*actx.ObservedFamiliarity
			if cfg.Metacognition.EnableMotivatedReasoning && actx.IndependenceSelfImg > 0.70 {
				// Strong independent self-image resists admitting dependency/companionship need
				motBias -= 0.20 * meta.NeedForConsistency
			}
			selfCompat = 0.30
		case "ValidationNeed":
			emoCompat = 0.25 + 0.35*actx.ValidationNeed
			ctxCompat = 0.25
			if cfg.Metacognition.EnableMotivatedReasoning {
				motBias -= 0.18 * meta.NeedForPositiveSelfImage
			}
		case "IntellectualAdmiration":
			emoCompat = 0.30 + 0.25*math.Max(0, sig.EmotionalValence)
			ctxCompat = 0.35 * actx.ObservedValueSim
			if cfg.Metacognition.EnableMotivatedReasoning && actx.IndependenceSelfImg > 0.65 {
				// Safe, ego-syntonic explanation for high-independence agents
				motBias += 0.22 * meta.NeedForPositiveSelfImage
			}
			selfCompat = 0.40
		case "Rivalry":
			if sig.EmotionalValence < 0 {
				emoCompat = 0.45
			} else {
				contra = 0.35
			}
		case "Guilt":
			if sig.EmotionalValence < -0.15 {
				emoCompat = 0.40 * meta.ShameSensitivity
			} else {
				contra = 0.40
			}
		}

		if sig.DetectionConfidence > 0.45 && actx.EvidenceScore > 0 {
			support = actx.EvidenceScore * 0.30 * sig.IdentificationConfidence
		}

		// Confirmation bias amplifies prior beliefs when enabled
		if cfg.Metacognition.EnableConfirmationBias && prior > 0.40 {
			support += (prior - 0.40) * 0.25
		}

		rawScore := prior*0.4 + support + ctxCompat + emoCompat + selfCompat + motBias - contra
		conf := drives.Clamp01(rawScore * (0.55 + 0.45*sig.DetectionConfidence))
		hyps = append(hyps, AttributionHypothesis{
			HypothesisType:           hType,
			TargetID:                 sig.TargetID,
			PriorBelief:              prior,
			SupportingEvidence:       support,
			ContradictingEvidence:    contra,
			EmotionalCompatibility:   emoCompat,
			ContextCompatibility:     ctxCompat,
			SelfConceptCompatibility: selfCompat,
			MotivationalBias:         motBias,
			Confidence:               conf,
			LastUpdatedAt:            now,
		})
	}

	sort.Slice(hyps, func(i, j int) bool { return hyps[i].Confidence > hyps[j].Confidence })
	maxH := cfg.Metacognition.MaxHypothesesPerSignal
	if maxH <= 0 {
		maxH = 5
	}
	if len(hyps) > maxH {
		hyps = hyps[:maxH]
	}

	primary := "Unknown"
	isUncertain := true
	if len(hyps) > 0 && hyps[0].Confidence >= 0.42 && (len(hyps) == 1 || hyps[0].Confidence-hyps[1].Confidence >= 0.06 || meta.UncertaintyTolerance < 0.35) {
		primary = hyps[0].HypothesisType
		isUncertain = false
	}

	// Preserve multiple coexisting motives without forcing mutual exclusivity
	var coexisting []string
	for _, h := range hyps {
		if h.Confidence >= 0.38 {
			coexisting = append(coexisting, fmt.Sprintf("%s(%.0f%%)", h.HypothesisType, h.Confidence*100))
		}
	}

	return &InterpretedState{
		SignalID:          sig.SignalID,
		TargetID:          sig.TargetID,
		PrimaryHypothesis: primary,
		Hypotheses:        hyps,
		CoexistingMotives: coexisting,
		IsUncertain:       isUncertain,
		UpdatedAt:         now,
	}
}
