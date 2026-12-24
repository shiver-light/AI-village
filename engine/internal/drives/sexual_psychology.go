package drives

import "math"

// SexualPsychologyProfile models adult-only Dual Control sexual psychology.
// RejectionSensitivity & DesireAcceptance reference/sync with CoreSelfParams to avoid duplicate truth.
type SexualPsychologyProfile struct {
	Enabled                     bool    `json:"enabled"`
	SexualExcitationSensitivity float64 `json:"sexual_excitation_sensitivity"`
	SexualInhibitionSensitivity float64 `json:"sexual_inhibition_sensitivity"`
	DesireAwareness             float64 `json:"desire_awareness"`
	DesireAcceptance            float64 `json:"desire_acceptance"`
	SexualShame                 float64 `json:"sexual_shame"`
	SexualCuriosity             float64 `json:"sexual_curiosity"`
	EmotionalPrerequisite       float64 `json:"emotional_prerequisite"`
	TrustPrerequisite           float64 `json:"trust_prerequisite"`
	SafetyPrerequisite          float64 `json:"safety_prerequisite"`
	NoveltySensitivity          float64 `json:"novelty_sensitivity"`
	FamiliarityPreference       float64 `json:"familiarity_preference"`
	LoveToDesire                float64 `json:"love_to_desire"`
	IntimacyToAttachment        float64 `json:"intimacy_to_attachment"`
	RejectionSensitivity        float64 `json:"rejection_sensitivity"`
	SexualAutonomy              float64 `json:"sexual_autonomy"`
	PrivacyPreference           float64 `json:"privacy_preference"`
	ExclusivityPreference       float64 `json:"exclusivity_preference"`

	// Dual Control dynamic outputs (preserved independently)
	RawExcitation   float64 `json:"raw_excitation"`
	RawInhibition   float64 `json:"raw_inhibition"`
	EffectiveDesire float64 `json:"effective_desire"`
	InternalTension float64 `json:"internal_tension"`
	UpdatedAt       int64   `json:"updated_at"`
}

// UpdateDualControl computes RawExcitation, RawInhibition, EffectiveDesire, and InternalTension
// independently. Disabled automatically for non-adults or unknown age.
func (sp *SexualPsychologyProfile) UpdateDualControl(
	isAdult bool,
	enabled bool,
	dp *DriveProfile,
	ctx PsychContext,
	now int64,
) {
	if sp == nil {
		return
	}
	if !isAdult || !enabled {
		sp.Enabled = false
		sp.RawExcitation = 0
		sp.RawInhibition = 0
		sp.EffectiveDesire = 0
		sp.InternalTension = 0
		sp.UpdatedAt = now
		return
	}
	sp.Enabled = true
	// Sync shared sensitivity from Phase 3.5A CoreSelfParams
	sp.RejectionSensitivity = Clamp01(ctx.RejectionSensitivity)

	libido := 0.3
	novelty := 0.3
	if dp != nil {
		if d, ok := dp.Get("Libido"); ok {
			libido = d.Current
		}
		if d, ok := dp.Get("NoveltySeeking"); ok {
			novelty = d.Current
		}
	}

	posMood := math.Max(0, ctx.MoodValence)
	rawExc := (0.45*libido + 0.20*novelty*sp.NoveltySensitivity + 0.15*posMood + 0.20*ctx.EmotionalSafety) * (0.45 + 0.75*sp.SexualExcitationSensitivity)
	rawExc *= (1.0 - 0.35*ctx.Fatigue)

	lackSafety := math.Max(0, sp.SafetyPrerequisite-ctx.Safety)
	rawInh := (0.28*ctx.Anxiety + 0.28*sp.SexualShame + 0.18*ctx.Shame + 0.16*lackSafety + 0.15*ctx.Fatigue + 0.15*sp.RejectionSensitivity*(1.0-ctx.EmotionalSafety)) * (0.45 + 0.75*sp.SexualInhibitionSensitivity)

	sp.RawExcitation = Clamp01(rawExc)
	sp.RawInhibition = Clamp01(rawInh)
	// Effective desire reflects excitation modulated by inhibition without erasing either
	sp.EffectiveDesire = Clamp01(sp.RawExcitation * (1.0 - 0.75*sp.RawInhibition))
	// Internal tension peaks when both excitation and inhibition are simultaneously high
	sp.InternalTension = Clamp01(math.Min(sp.RawExcitation, sp.RawInhibition))
	sp.UpdatedAt = now
}
