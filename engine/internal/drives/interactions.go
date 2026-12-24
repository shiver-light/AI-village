package drives

import (
	"math"

	"between-mountains/engine/internal/config"
)

type DriveConflict struct {
	DriveA                    string  `json:"drive_a"`
	DriveB                    string  `json:"drive_b"`
	IntensityA                float64 `json:"intensity_a"`
	IntensityB                float64 `json:"intensity_b"`
	ContextualIncompatibility float64 `json:"contextual_incompatibility"`
	ConflictIntensity         float64 `json:"conflict_intensity"`
	CreatedAt                 int64   `json:"created_at"`
	Duration                  int64   `json:"duration"`
	Reason                    string  `json:"reason"`
}

// ComputeDriveInteractions computes snapshot-based offsets & explainability contributions
// from PsychContext and DriveProfile, bounded by MaxStepInteractionDelta to prevent runaway feedback.
func ComputeDriveInteractions(
	dp *DriveProfile,
	ctx PsychContext,
	cfg config.DrivesConfig,
) (offsets map[string]float64, contribs map[string][]Contribution) {
	offsets = make(map[string]float64, len(AllDriveNames))
	contribs = make(map[string][]Contribution, len(AllDriveNames))
	if !cfg.Drives.EnableDriveInteractions {
		return offsets, contribs
	}

	avgFrust := dp.AverageFrustration()
	sources := map[string]float64{
		"loneliness":             ctx.Loneliness,
		"low_self_esteem":        math.Max(0, 0.55-ctx.SelfEsteem),
		"perceived_control_loss": math.Max(0, 0.55-ctx.PerceivedControl),
		"boredom":                ctx.Boredom,
		"emotional_safety":       ctx.EmotionalSafety,
		"fatigue":                ctx.Fatigue,
		"stress":                 ctx.Anxiety,
		"frustration_avg":        avgFrust,
	}
	if ctx.HasRejectionRecent {
		sources["recent_rejection"] = 0.65
	}

	maxDelta := cfg.Drives.Defaults.MaxStepInteractionDelta
	if maxDelta <= 0 {
		maxDelta = 0.20
	}

	for _, rule := range cfg.Drives.Interactions {
		if !rule.Enabled {
			continue
		}
		srcVal, ok := sources[rule.Source]
		if !ok || srcVal <= 0.01 {
			continue
		}
		delta := srcVal * rule.Weight
		offsets[rule.Target] += delta
		contribs[rule.Target] = append(contribs[rule.Target], Contribution{
			Source: rule.Source,
			Delta:  math.Round(delta*1000) / 1000,
		})
	}

	for k, v := range offsets {
		if v > maxDelta {
			offsets[k] = maxDelta
		} else if v < -maxDelta {
			offsets[k] = -maxDelta
		}
	}
	return offsets, contribs
}

type ConflictContext struct {
	SocialCrowding        float64 // [0,1] high crowding makes Intimacy vs Autonomy less compatible
	EnvironmentSafety     float64 // [0,1] low safety makes Security vs Novelty/Exploration less compatible
	SocialEvaluationRisk  float64 // [0,1] high risk makes Validation vs FearOfRejection conflict
}

// DetectDriveConflicts checks 8 potential drive/internal conflict pairs modulated by ContextualIncompatibility.
// Two high drives do NOT conflict unless ContextualIncompatibility > 0.
func DetectDriveConflicts(
	dp *DriveProfile,
	sp *SexualPsychologyProfile,
	ctx PsychContext,
	cctx ConflictContext,
	existing []DriveConflict,
	cfg config.DrivesConfig,
	now int64,
) []DriveConflict {
	if dp == nil || !cfg.Drives.EnableDriveConflicts {
		return nil
	}
	th := cfg.Drives.Conflict.Threshold
	if th <= 0 {
		th = 0.25
	}

	getVal := func(name string) float64 {
		if d, ok := dp.Get(name); ok {
			return d.Current
		}
		return 0
	}

	prevCreated := make(map[string]int64, len(existing))
	for _, ex := range existing {
		prevCreated[ex.DriveA+"|"+ex.DriveB] = ex.CreatedAt
	}

	var out []DriveConflict
	check := func(a, b string, valA, valB, incomp float64, reason string) {
		incomp = Clamp01(incomp)
		intensity := Clamp01(math.Min(valA, valB) * incomp)
		if intensity < th {
			return
		}
		created := now
		if pc, ok := prevCreated[a+"|"+b]; ok {
			created = pc
		}
		out = append(out, DriveConflict{
			DriveA:                    a,
			DriveB:                    b,
			IntensityA:                math.Round(valA*1000) / 1000,
			IntensityB:                math.Round(valB*1000) / 1000,
			ContextualIncompatibility: math.Round(incomp*1000) / 1000,
			ConflictIntensity:         math.Round(intensity*1000) / 1000,
			CreatedAt:                 created,
			Duration:                  now - created,
			Reason:                    reason,
		})
	}

	check("IntimacyNeed", "AutonomyNeed", getVal("IntimacyNeed"), getVal("AutonomyNeed"), cctx.SocialCrowding, "渴望亲密连接但当前空间需要保持独立")
	check("SecurityNeed", "NoveltySeeking", getVal("SecurityNeed"), getVal("NoveltySeeking"), 1.0-cctx.EnvironmentSafety, "追求新鲜体验但环境安全感不足")
	check("ExplorationNeed", "SecurityNeed", getVal("ExplorationNeed"), getVal("SecurityNeed"), 1.0-cctx.EnvironmentSafety, "想探索未知但同时担忧风险")
	check("ExclusivityNeed", "AutonomyNeed", getVal("ExclusivityNeed"), getVal("AutonomyNeed"), cctx.SocialCrowding*0.8, "对排他关系的需求与自身自由空间存在拉扯")
	check("ControlNeed", "AttachmentNeed", getVal("ControlNeed"), getVal("AttachmentNeed"), 0.5*(1.0-ctx.PerceivedControl), "希望掌控局面但同时渴望依恋他人")
	check("ValidationNeed", "FearOfRejection", getVal("ValidationNeed"), ctx.RejectionSensitivity, cctx.SocialEvaluationRisk, "渴望获得认可同时害怕遭到拒绝")
	if sp != nil && sp.Enabled {
		check("Desire", "Inhibition", sp.RawExcitation, sp.RawInhibition, 0.85, "性兴奋与抑制系统同时激活产生内部张力")
		check("Desire", "Shame", sp.RawExcitation, sp.SexualShame, 0.80, "内在欲望与羞耻感之间存在冲突")
	}

	return out
}
