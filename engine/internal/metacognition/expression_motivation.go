package metacognition

import (
	"math"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/drives"
)

type ExpressionContext struct {
	SpeakerID       string  `json:"speaker_id"`
	AudienceID      string  `json:"audience_id"`
	AudienceGroup   string  `json:"audience_group"` // self, close_friend, target, public, stranger
	PrivacyLevel    float64 `json:"privacy_level"`
	SocialRisk      float64 `json:"social_risk"`
	Trust           float64 `json:"trust"`
	EmotionalSafety float64 `json:"emotional_safety"`
	Topic           string  `json:"topic"`
	Timestamp       int64   `json:"timestamp"`
}

// EvaluateExpression computes Layer 4 ExpressedState for a specific audience and context.
// Sincerely expressing a mistaken self-interpretation is SubjectivelyHonest=true (NOT lying).
// Choosing not to disclose private feelings is PrivacyProtection/Concealment (NOT DeliberateDeception).
func EvaluateExpression(
	rep *PsychologicalRepresentation,
	meta MetacognitiveProfile,
	honestyTrait float64,
	privacyPref float64,
	ectx ExpressionContext,
	cfg config.MetacognitionConfig,
) ExpressionOutput {
	out := ExpressionOutput{
		SpeakerID:     ectx.SpeakerID,
		AudienceID:    ectx.AudienceID,
		AudienceGroup: ectx.AudienceGroup,
		Timestamp:     ectx.Timestamp,
	}
	if rep == nil || rep.Interpreted == nil {
		out.ExpressionIntent = "UncertaintyExpression"
		out.ExpressedBelief = "尚不清楚自己的感受"
		out.SubjectivelyHonest = true
		return out
	}

	interp := rep.Interpreted
	if interp.IsUncertain || interp.PrimaryHypothesis == "Unknown" {
		out.ExpressionIntent = "UncertaintyExpression"
		out.DisclosureLevel = 0.45
		out.ExpressedBelief = "心里有些在意，但还不确定原因"
		out.SubjectivelyHonest = true
		out.Confidence = 0.4
		return out
	}

	// Base willingness to disclose depends on audience trust, safety, privacy, and impression management
	openness := 0.30 + 0.45*ectx.Trust + 0.30*ectx.EmotionalSafety - 0.35*ectx.SocialRisk - 0.30*privacyPref
	if ectx.AudienceGroup == "self" {
		openness = 0.95
	} else if ectx.AudienceGroup == "close_friend" {
		openness += 0.25
	} else if ectx.AudienceGroup == "target" {
		openness -= 0.25 * meta.ShameSensitivity
	} else if ectx.AudienceGroup == "public" || ectx.AudienceGroup == "stranger" {
		openness -= 0.40
	}
	if !cfg.Metacognition.EnableImpressionManagement {
		openness = 0.85
	}
	openness = drives.Clamp01(openness)
	out.DisclosureLevel = openness

	if openness >= 0.65 {
		out.ExpressionIntent = "HonestDisclosure"
		out.ExpressedBelief = interp.PrimaryHypothesis
		out.SubjectivelyHonest = true
		out.Confidence = 0.80
	} else if openness >= 0.40 {
		out.ExpressionIntent = "PartialDisclosure"
		out.ExpressedBelief = "觉得彼此挺投缘，愿意多交流"
		out.OmittedInformation = interp.PrimaryHypothesis
		out.SubjectivelyHonest = true
		out.Confidence = 0.65
	} else if ectx.AudienceGroup == "public" || ectx.AudienceGroup == "stranger" {
		out.ExpressionIntent = "PrivacyProtection"
		out.ExpressedBelief = "只是普通邻里往来"
		out.OmittedInformation = interp.PrimaryHypothesis
		out.SubjectivelyHonest = false
		out.Confidence = 0.70
	} else if honestyTrait < 0.40 && ectx.SocialRisk > 0.60 {
		out.ExpressionIntent = "DeliberateDeception"
		out.ExpressedBelief = "完全没有特别的想法"
		out.OmittedInformation = interp.PrimaryHypothesis
		out.SubjectivelyHonest = false
		out.Confidence = 0.75
	} else {
		out.ExpressionIntent = "Concealment"
		out.ExpressedBelief = "暂时不想谈论这件事"
		out.OmittedInformation = interp.PrimaryHypothesis
		out.SubjectivelyHonest = false
		out.Confidence = 0.70
	}
	return out
}

// PsychodynamicSnapshot maps existing psychological factors into Id / Ego / Superego analytical views.
type PsychodynamicSnapshot struct {
	DrivePressure      float64 `json:"drive_pressure"`      // Id: immediate drives & approach urges
	NormativePressure  float64 `json:"normative_pressure"`  // Superego: ought self, shame, guilt, moral norms
	RealityConstraint  float64 `json:"reality_constraint"`  // Ego: behavioral cost, boundaries, reality testing
	RegulationCapacity float64 `json:"regulation_capacity"` // Ego: self-control & cognitive flexibility
	InternalTension    float64 `json:"internal_tension"`
}

func ComputePsychodynamicSnapshot(driveAvg, approachAvg, oughtGap, shame, guilt, realityTest, cogFlex float64) PsychodynamicSnapshot {
	idP := drives.Clamp01(0.55*driveAvg + 0.45*approachAvg)
	supP := drives.Clamp01(0.35*oughtGap + 0.35*shame + 0.30*guilt)
	reg := drives.Clamp01(0.55*realityTest + 0.45*cogFlex)
	tension := drives.Clamp01(math.Min(idP, supP) * (1.1 - 0.4*reg))
	return PsychodynamicSnapshot{
		DrivePressure:      idP,
		NormativePressure:  supP,
		RealityConstraint:  drives.Clamp01(realityTest),
		RegulationCapacity: reg,
		InternalTension:    tension,
	}
}

// EvaluateImplicitMotivation computes bounded motivation from latent attraction/salience
// even when the agent is not explicitly aware of it (never bypassing explicit rejections).
func EvaluateImplicitMotivation(rep *PsychologicalRepresentation, maxImplicit float64) float64 {
	if rep == nil || rep.Latent == nil {
		return 0
	}
	if maxImplicit <= 0 {
		maxImplicit = 0.12
	}
	// If already explicitly aware and interpreted, implicit channel shrinks to avoid double-counting
	awareFactor := 1.0
	if rep.Perceived != nil && rep.Perceived.DetectionConfidence > 0.65 {
		awareFactor = 0.35
	}
	return math.Min(maxImplicit, rep.Latent.RawIntensity*rep.Latent.Salience*awareFactor*maxImplicit*1.8)
}

// EvaluateExplicitMotivation computes motivation from interpreted & endorsed beliefs.
func EvaluateExplicitMotivation(rep *PsychologicalRepresentation, maxTotal float64) float64 {
	if rep == nil || rep.Interpreted == nil || rep.Interpreted.IsUncertain {
		return 0
	}
	if maxTotal <= 0 {
		maxTotal = 0.28
	}
	topConf := 0.0
	if len(rep.Interpreted.Hypotheses) > 0 {
		topConf = rep.Interpreted.Hypotheses[0].Confidence
	}
	if rep.Interpreted.PrimaryHypothesis == "Rivalry" {
		return 0
	}
	return math.Min(maxTotal*0.75, topConf*0.20)
}

// CombineMotivation merges implicit + explicit channels under a strict ceiling without double-counting.
func CombineMotivation(implicitVal, explicitVal, maxTotal float64) float64 {
	if maxTotal <= 0 {
		maxTotal = 0.28
	}
	sum := implicitVal + explicitVal
	if sum > maxTotal {
		return maxTotal
	}
	if sum < 0 {
		return 0
	}
	return sum
}
