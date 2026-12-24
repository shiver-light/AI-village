package intimacy

import (
	"math"

	"between-mountains/engine/internal/config"
)

type CouplingRuleSpec struct {
	Name   string
	Source string
	Target string
}

var StandardCouplingRules = []CouplingRuleSpec{
	{"LoveToDesire", "RomanticInterest", "TargetSexualDesire"},
	{"DesireToRomance", "TargetSexualDesire", "RomanticInterest"},
	{"IntimacyToAttachment", "EmotionalIntimacy", "AttachmentSecurity"},
	{"AttachmentToRomance", "AttachmentSecurity", "RomanticInterest"},
	{"SafetyToDesire", "EmotionalSafety", "TargetSexualDesire"},
	{"TrustToIntimacy", "Trust", "EmotionalIntimacy"},
	{"TouchToAttachment", "PhysicalAffectionDesire", "AttachmentSecurity"},
	{"AttachmentToExclusivity", "AttachmentAnxiety", "ExclusivityNeed"},
	{"SatisfactionToDistance", "EmotionalSafety", "AttachmentAvoidance"},
	{"ValidationToAffection", "Validation", "PhysicalAffectionDesire"},
	{"VulnerabilityToIntimacy", "EmotionalSafety", "EmotionalIntimacy"},
	{"IntimacyToAvoidance", "EmotionalIntimacy", "AutonomyThreat"},
	{"AttachmentToSecurity", "AttachmentSecurity", "EmotionalSafety"},
	{"SecurityToIntimacy", "EmotionalSafety", "EmotionalIntimacy"},
	{"RejectionToInhibition", "AttachmentAnxiety", "Inhibition"},
	{"NoveltyToDesire", "Novelty", "TargetSexualDesire"},
	{"FamiliarityToComfort", "Familiarity", "EmotionalSafety"},
	{"FamiliarityToHabituation", "Familiarity", "Habituation"},
	{"EmotionalSafetyToDisclosure", "EmotionalSafety", "EmotionalIntimacy"},
	{"AutonomyThreatToAvoidance", "AutonomyThreat", "AttachmentAvoidance"},
	{"IntimacyToTrust", "EmotionalIntimacy", "Trust"},
	{"RomanceToCommitment", "RomanticInterest", "CommitmentDesire"},
	{"AttachmentToCommitment", "AttachmentSecurity", "CommitmentDesire"},
	{"ValidationToSelfEsteem", "Validation", "EmotionalSafety"},
}

type CouplingTrace struct {
	RuleName     string  `json:"rule_name"`
	SourceDim    string  `json:"source_dim"`
	TargetDim    string  `json:"target_dim"`
	Weight       float64 `json:"weight"`
	Contribution float64 `json:"contribution"`
}

func readSnapshotDim(s *TargetIntimacyState, dim string) float64 {
	switch dim {
	case "RomanticInterest":
		return s.RomanticInterest
	case "TargetSexualDesire":
		return s.TargetSexualDesire
	case "EmotionalIntimacy":
		return s.EmotionalIntimacy
	case "PhysicalAffectionDesire":
		return s.PhysicalAffectionDesire
	case "Trust":
		return s.Trust
	case "EmotionalSafety":
		return s.EmotionalSafety
	case "AttachmentSecurity":
		return s.Attachment.AttachmentSecurity
	case "AttachmentAnxiety":
		return s.Attachment.AttachmentAnxiety
	case "AttachmentAvoidance":
		return s.Attachment.AttachmentAvoidance
	case "ExclusivityNeed":
		return s.ExclusivityNeed
	case "CommitmentDesire":
		return s.CommitmentDesire
	case "Validation":
		return s.Validation
	case "Novelty":
		return s.Novelty
	case "Familiarity":
		return s.Familiarity
	case "Habituation":
		return s.Habituation
	case "AutonomyThreat":
		return s.Conflict.PerceivedAutonomyThreat
	case "Inhibition":
		return s.DualControl.EmotionalInhibition
	default:
		return 0
	}
}

func applyTargetDim(s *TargetIntimacyState, dim string, targetVal, rate, dtHours float64) {
	decay := math.Exp(-rate * dtHours)
	step := func(cur float64) float64 {
		return Clamp01(targetVal + (cur-targetVal)*decay)
	}
	switch dim {
	case "RomanticInterest":
		s.RomanticInterest = step(s.RomanticInterest)
	case "TargetSexualDesire":
		s.TargetSexualDesire = step(s.TargetSexualDesire)
	case "EmotionalIntimacy":
		s.EmotionalIntimacy = step(s.EmotionalIntimacy)
	case "PhysicalAffectionDesire":
		s.PhysicalAffectionDesire = step(s.PhysicalAffectionDesire)
	case "Trust":
		s.Trust = step(s.Trust)
	case "EmotionalSafety":
		s.EmotionalSafety = step(s.EmotionalSafety)
	case "AttachmentSecurity":
		s.Attachment.AttachmentSecurity = step(s.Attachment.AttachmentSecurity)
	case "AttachmentAvoidance":
		s.Attachment.AttachmentAvoidance = step(s.Attachment.AttachmentAvoidance)
	case "ExclusivityNeed":
		s.ExclusivityNeed = step(s.ExclusivityNeed)
	case "CommitmentDesire":
		s.CommitmentDesire = step(s.CommitmentDesire)
	case "Habituation":
		s.Habituation = step(s.Habituation)
	case "AutonomyThreat":
		s.Conflict.PerceivedAutonomyThreat = step(s.Conflict.PerceivedAutonomyThreat)
	case "Inhibition":
		s.DualControl.EmotionalInhibition = step(s.DualControl.EmotionalInhibition)
	}
}

// StepCoupling performs snapshot-based, order-independent, bounded continuous-time updates.
// Closed loops cannot saturate to 1.0 due to tanh saturation, global damping, and baseline recovery.
func StepCoupling(
	st *TargetIntimacyState,
	prof IntimacyPsychologyProfile,
	dtHours float64,
	cfg config.IntimacyConfig,
) {
	if !cfg.Modules.EmotionalCoupling || dtHours <= 0 {
		return
	}
	// Take immutable snapshot of current step
	snap := *st

	damping := cfg.EmotionalCoupling.GlobalDamping
	if damping <= 0 {
		damping = 0.35
	}
	maxContrib := cfg.EmotionalCoupling.MaxContributionPerRule
	if maxContrib <= 0 {
		maxContrib = 0.35
	}
	satK := cfg.EmotionalCoupling.SaturationK
	if satK <= 0 {
		satK = 1.4
	}
	rate := cfg.EmotionalCoupling.BaselineRecoveryRatePerHour
	if rate <= 0 {
		rate = 0.04
	}

	accum := make(map[string]float64, 14)
	traces := make([]CouplingTrace, 0, len(StandardCouplingRules))

	for _, rule := range StandardCouplingRules {
		// Gate sexual desire rules for non-adults
		if !prof.IsAdult && (rule.Source == "TargetSexualDesire" || rule.Target == "TargetSexualDesire") {
			continue
		}
		w := prof.CouplingWeights[rule.Name]
		if w == 0 {
			continue
		}
		srcVal := readSnapshotDim(&snap, rule.Source)
		rawContrib := w * srcVal * (1.0 - damping)
		if rawContrib > maxContrib {
			rawContrib = maxContrib
		} else if rawContrib < -maxContrib {
			rawContrib = -maxContrib
		}
		accum[rule.Target] += rawContrib
		if len(traces) < cfg.Performance.MaxTracesPerTarget || cfg.Performance.MaxTracesPerTarget == 0 {
			traces = append(traces, CouplingTrace{
				RuleName:     rule.Name,
				SourceDim:    rule.Source,
				TargetDim:    rule.Target,
				Weight:       w,
				Contribution: rawContrib,
			})
		}
	}

	for tgtDim, driveSum := range accum {
		base := readSnapshotDim(&snap, tgtDim)
		// Bounded target using tanh around baseline so feedback loops never explode to 1.0
		boundedTarget := Clamp01(0.5*base + 0.5*math.Tanh(satK*(0.5*base+driveSum)))
		applyTargetDim(st, tgtDim, boundedTarget, rate, dtHours)
	}
	st.CouplingTraces = traces
	st.Attachment.UpdateStyleLabel()
}
