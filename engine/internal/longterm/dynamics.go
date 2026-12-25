package longterm

import (
	"math"

	"between-mountains/engine/internal/config"
)

// UpdatePassionEquilibrium evolves Passion toward a dynamic target equilibrium
// rather than InitialPassion * exp(-Time), allowing passion to persist, dip under stress,
// or recover via shared growth / rediscovery.
func UpdatePassionEquilibrium(
	st *LongTermRelationState,
	pref MaintenancePreference,
	romanticAttraction, sexualAttraction, admiration float64,
	dtDays float64,
	cfg config.LongTermConfig,
) {
	if !cfg.Modules.PassionDynamics || dtDays <= 0 {
		return
	}
	habPenalty := 0.0
	if cfg.Modules.RelationshipHabituation {
		habPenalty = 0.35 * st.Habituation
	}
	boredomPenalty := 0.0
	if cfg.Modules.RelationshipBoredom {
		boredomPenalty = 0.30 * st.RelationshipBoredom
	}
	growthBoost := 0.0
	if cfg.Modules.SharedGrowth {
		growthBoost = 0.25 * st.SharedGrowth
	}
	stressPenalty := cfg.Passion.StressDampeningWeight * st.ExternalStressSpillover

	baseAttr := 0.55*romanticAttraction + 0.45*sexualAttraction
	target := Clamp01(0.45*baseAttr + 0.25*st.Novelty + 0.15*admiration + growthBoost - habPenalty - boredomPenalty - stressPenalty)
	target = Clamp01(target * (0.70 + 0.30*pref.PassionSens))

	rate := cfg.Passion.RecoveryRatePerDay
	if rate <= 0 {
		rate = 0.12
	}
	decay := math.Exp(-rate * dtDays)
	st.Passion = Clamp01(target + (st.Passion-target)*decay)
}

// UpdateCompanionateAndBoredom updates CompanionateLove (independent of Passion and duration)
// and computes RelationshipBoredom from NoveltyGap = max(0, DesiredNovelty - Novelty).
func UpdateCompanionateAndBoredom(
	st *LongTermRelationState,
	pref MaintenancePreference,
	safety, responsiveness, gratitude float64,
	dtDays float64,
	cfg config.LongTermConfig,
) {
	if cfg.Modules.CompanionateLove && dtDays > 0 {
		targetComp := Clamp01(0.35*st.Intimacy + 0.25*st.Trust + 0.20*safety + 0.10*responsiveness + 0.10*gratitude)
		rate := 0.08
		st.CompanionateLove = Clamp01(targetComp + (st.CompanionateLove-targetComp)*math.Exp(-rate*dtDays))
	}

	if cfg.Modules.RelationshipBoredom {
		noveltyGap := math.Max(0, pref.DesiredNovelty-st.Novelty)
		st.RelationshipBoredom = Clamp01(noveltyGap*(0.6+0.4*st.Habituation) - 0.3*st.SharedGrowth)
	}
	st.Comfort = Clamp01(0.5*st.RelationshipRoutine + 0.5*safety)
}

// UpdateMultiTimescaleSatisfaction applies exponential smoothing across Daily, Weekly, and LongTerm tau.
func UpdateMultiTimescaleSatisfaction(st *LongTermRelationState, dtHours float64, cfg config.LongTermConfig) {
	if !cfg.Modules.RelationshipSatisfaction || dtHours <= 0 {
		return
	}
	curEval := Clamp01(
		0.30*st.MomentarySatisfaction +
			0.25*st.CompanionateLove +
			0.20*st.Trust +
			0.15*st.SharedGrowth +
			0.10*st.Passion -
			0.25*st.RelationshipFatigue -
			0.20*st.RelationshipBoredom,
	)

	smooth := func(oldVal, tau float64) float64 {
		if tau <= 0 {
			tau = 24.0
		}
		alpha := 1.0 - math.Exp(-dtHours/tau)
		return Clamp01(oldVal + alpha*(curEval-oldVal))
	}

	st.DailySatisfaction = smooth(st.DailySatisfaction, cfg.Satisfaction.TauDailyHours)
	st.WeeklySatisfaction = smooth(st.WeeklySatisfaction, cfg.Satisfaction.TauWeeklyHours)
	st.LongTermSatisfaction = smooth(st.LongTermSatisfaction, cfg.Satisfaction.TauLongTermHours)
}

// ClassifyLoveTriangle returns the read-only Sternberg triangular classification.
func ClassifyLoveTriangle(passion, intimacy, commitment float64) LoveTriangle {
	hp := passion >= 0.55
	hi := intimacy >= 0.55
	hc := commitment >= 0.55
	var lbl LoveTriangleLabel
	switch {
	case hp && hi && hc:
		lbl = TriConsummateLove
	case hp && hi && !hc:
		lbl = TriRomanticLove
	case !hp && hi && hc:
		lbl = TriCompanionateLove
	case hp && !hi && hc:
		lbl = TriFatuousLove
	case hp && !hi && !hc:
		lbl = TriInfatuation
	case !hp && hi && !hc:
		lbl = TriLiking
	case !hp && !hi && hc:
		lbl = TriEmptyLove
	default:
		lbl = TriLowConnection
	}
	return LoveTriangle{Passion: passion, Intimacy: intimacy, Commitment: commitment, Label: lbl}
}

// ClassifyPhaseWithHysteresis assigns a descriptive RelationshipPhase respecting minimum duration.
func ClassifyPhaseWithHysteresis(st *LongTermRelationState, day int, minDays int) RelationshipPhase {
	if minDays <= 0 {
		minDays = 3
	}
	if day-st.PhaseChangedDay < minDays && st.Phase != "" {
		return st.Phase
	}
	next := PhaseExploration
	switch {
	case st.RelationshipFatigue >= 0.65 || st.ExternalStressSpillover >= 0.65:
		next = PhaseStrained
	case st.Passion >= 0.65 && st.SharedGrowth >= 0.50:
		next = PhaseRenewedPassion
	case st.Passion >= 0.65 && st.Intimacy < 0.45:
		next = PhaseInfatuation
	case st.CompanionateLove >= 0.65 && st.Trust >= 0.60:
		next = PhaseCompanionate
	case st.SharedGrowth >= 0.55:
		next = PhaseGrowth
	case st.RelationshipRoutine >= 0.60 && st.RelationshipBoredom < 0.45:
		next = PhaseRoutine
	case st.LongTermSatisfaction < 0.35 && st.Intimacy < 0.35:
		next = PhaseEmotionalDistance
	case st.Trust >= 0.60 && st.Intimacy >= 0.55:
		next = PhaseSecureBond
	}
	if next != st.Phase {
		st.Phase = next
		st.PhaseChangedDay = day
	}
	return st.Phase
}
