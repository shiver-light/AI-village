package intimacy

import "math"

var MotivationTypes = []string{
	"PleasureSeeking",
	"LoveExpression",
	"EmotionalConnection",
	"ValidationSeeking",
	"ReassuranceSeeking",
	"LonelinessReduction",
	"StressRelief",
	"Curiosity",
	"NoveltySeeking",
	"AttachmentSeeking",
	"SelfExploration",
	"RelationshipMaintenance",
	"FearOfLoss",
	"SocialExpectation",
	"SelfWorthRepair",
	"EmotionalEscape",
	"AutonomyExpression",
	"DesireToFeelChosen",
	"DesireToFeelUnderstood",
	"DesireToFeelAccepted",
}

type IntimacyMotivationItem struct {
	Type       string  `json:"type"`
	Intensity  float64 `json:"intensity"`
	Awareness  float64 `json:"awareness"`
	Importance float64 `json:"importance"`
	Conflict   float64 `json:"internal_conflict"`
}

// IntimacyMotivations stores 4-layer representations of coexisting non-mutually-exclusive motivations.
type IntimacyMotivations struct {
	Latent      map[string]float64 `json:"latent,omitempty"`
	Perceived   map[string]float64 `json:"perceived,omitempty"`
	Interpreted map[string]float64 `json:"interpreted,omitempty"`
	Expressed   map[string]string  `json:"expressed,omitempty"`
}

// ComputeFourLayerMotivations computes coexisting latent motivations and derives
// Perceived / Interpreted / Expressed layers (allowing misattributions such as
// ValidationSeeking or LonelinessReduction interpreted as LoveExpression).
func ComputeFourLayerMotivations(
	st *TargetIntimacyState,
	prof IntimacyPsychologyProfile,
	loneliness, stress, selfAwareness float64,
) {
	latent := map[string]float64{
		"PleasureSeeking":        Clamp01(0.6*st.TargetSexualDesire + 0.4*st.Novelty),
		"LoveExpression":         Clamp01(0.65*st.RomanticInterest + 0.35*st.EmotionalIntimacy),
		"EmotionalConnection":    Clamp01(0.60*st.EmotionalIntimacy + 0.40*st.PhysicalAffectionDesire),
		"ValidationSeeking":      Clamp01(prof.ValidationSens * (0.5 + 0.5*(1.0-st.EmotionalSafety))),
		"ReassuranceSeeking":     Clamp01(st.Attachment.AttachmentAnxiety * (0.5 + 0.5*prof.SeparationSens)),
		"LonelinessReduction":    Clamp01(loneliness),
		"StressRelief":           Clamp01(stress * 0.8),
		"Curiosity":              Clamp01(st.Novelty * prof.NoveltySens),
		"NoveltySeeking":         Clamp01(st.Novelty * (1.0 - st.Habituation)),
		"AttachmentSeeking":      Clamp01(st.Attachment.ProximitySeeking),
		"SelfExploration":        Clamp01(0.5*prof.Orientation.RelationshipExploration + 0.5*st.Novelty),
		"RelationshipMaintenance": Clamp01(st.CommitmentDesire),
		"FearOfLoss":             Clamp01(st.Attachment.SeparationDistress * prof.FearOfAbandonment),
		"SocialExpectation":      Clamp01(0.35 * prof.CommitmentOrientation),
		"SelfWorthRepair":        Clamp01(prof.ValidationSens * stress),
		"EmotionalEscape":        Clamp01(stress * (1.0 - prof.EmotionalRegulation)),
		"AutonomyExpression":     Clamp01(prof.PersonalSpaceNeed),
		"DesireToFeelChosen":     Clamp01(0.5*st.ExclusivityNeed + 0.5*prof.ValidationSens),
		"DesireToFeelUnderstood": Clamp01(0.5*st.EmotionalIntimacy + 0.5*prof.EmotionalIntimacySens),
		"DesireToFeelAccepted":   Clamp01(0.5*prof.VulnerabilitySens + 0.5*(1.0-prof.IntimacySelfAcceptance)),
	}

	perceived := make(map[string]float64, len(latent))
	interpreted := make(map[string]float64, len(latent))
	for k, v := range latent {
		// Low self-awareness blurs recognition of defensive/validation motives
		aw := selfAwareness
		if k == "ValidationSeeking" || k == "SelfWorthRepair" || k == "FearOfLoss" {
			aw = Clamp01(selfAwareness * 0.7)
		}
		perceived[k] = Clamp01(v * (0.35 + 0.65*aw))
		interpreted[k] = perceived[k]
	}

	// Misattribution candidates (not mandatory, modulated by low self-awareness & high romantic salience)
	misattrib := (1.0 - selfAwareness) * 0.55
	if latent["ValidationSeeking"] > 0.55 || latent["LonelinessReduction"] > 0.55 {
		boost := misattrib * math.Max(latent["ValidationSeeking"], latent["LonelinessReduction"])
		interpreted["LoveExpression"] = Clamp01(interpreted["LoveExpression"] + boost)
	}
	if latent["FearOfLoss"] > 0.55 {
		interpreted["AttachmentSeeking"] = Clamp01(interpreted["AttachmentSeeking"] + misattrib*latent["FearOfLoss"])
	}

	expressed := map[string]string{
		"self":   "希望获得情感连接与被理解",
		"public": "保持友善与尊重",
	}
	if interpreted["LoveExpression"] >= 0.65 {
		expressed["target"] = "我在意你，希望能更亲近"
	} else {
		expressed["target"] = "和你相处很舒服"
	}

	st.Motivations = IntimacyMotivations{
		Latent:      latent,
		Perceived:   perceived,
		Interpreted: interpreted,
		Expressed:   expressed,
	}
}

// ProcessEmotionalDisclosure updates directional emotional intimacy, trust, safety,
// shame, or avoidance based on self-disclosure depth and partner response quality.
// Never auto-increases intimacy if the response was invalidating.
func ProcessEmotionalDisclosure(
	st *TargetIntimacyState,
	prof IntimacyPsychologyProfile,
	disclosureDepth float64,
	responseQuality float64, // [-1, 1]: positive = understood/validated, negative = dismissed/invalidated
	now int64,
) {
	d := Clamp01(disclosureDepth)
	if responseQuality >= 0 {
		gain := d * responseQuality * (0.08 + 0.08*prof.EmotionalIntimacySens)
		st.EmotionalIntimacy = Clamp01(st.EmotionalIntimacy + gain)
		st.Trust = Clamp01(st.Trust + 0.7*gain)
		st.EmotionalSafety = Clamp01(st.EmotionalSafety + 0.8*gain)
		st.Attachment.TrustInAvailability = Clamp01(st.Attachment.TrustInAvailability + 0.6*gain)
		st.Attachment.AttachmentSecurity = Clamp01(st.Attachment.AttachmentSecurity + 0.5*gain)
		st.Timeline = append(st.Timeline, TimelineEntry{
			Timestamp: now,
			Category:  "EmotionalConnection",
			Summary:   "自我暴露获得理解与安全感提升",
		})
	} else {
		hurt := d * (-responseQuality) * (0.08 + 0.08*prof.VulnerabilitySens)
		st.Trust = Clamp01(st.Trust - 0.8*hurt)
		st.EmotionalSafety = Clamp01(st.EmotionalSafety - hurt)
		st.Shame = Clamp01(st.Shame + 0.6*hurt*prof.RejectionSens)
		st.Attachment.AttachmentAvoidance = Clamp01(st.Attachment.AttachmentAvoidance + 0.7*hurt)
		st.Timeline = append(st.Timeline, TimelineEntry{
			Timestamp: now,
			Category:  "IntimacyAvoidance",
			Summary:   "暴露未获回应导致安全感与信任下降",
		})
	}
	if len(st.Timeline) > 24 {
		st.Timeline = st.Timeline[len(st.Timeline)-24:]
	}
	st.Attachment.UpdateStyleLabel()
	st.LastUpdatedAt = now
}
