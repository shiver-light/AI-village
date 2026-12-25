package dyadiclab

import "math"

// ComputeProfileMatch calculates how well target's observable profile matches
// observer's romantic and sexual preferences independently.
func ComputeProfileMatch(prefs AttractionPreferences, profile ObservableProfile) (romanticMatch float64, sexualMatch float64) {
	sim := func(ideal, actual float64) float64 {
		return Clamp01(1.0 - math.Abs(ideal-actual))
	}

	// Romantic match weights warmth, values, reliability, humor, and expressiveness.
	rRaw := 0.25*sim(prefs.IdealWarmth, profile.Warmth) +
		0.25*sim(prefs.IdealValues, profile.Values) +
		0.20*sim(prefs.IdealReliability, profile.Reliability) +
		0.15*sim(prefs.IdealHumor, profile.Humor) +
		0.15*sim(prefs.IdealExpressiveness, profile.Expressiveness)

	// Sexual match weights physical appeal, expressiveness, humor, and warmth independently.
	sRaw := 0.50*sim(prefs.IdealPhysicalAppeal, profile.PhysicalAppeal) +
		0.20*sim(prefs.IdealExpressiveness, profile.Expressiveness) +
		0.15*sim(prefs.IdealHumor, profile.Humor) +
		0.15*sim(prefs.IdealWarmth, profile.Warmth)

	return Clamp01(rRaw), Clamp01(sRaw)
}

// InitializeAttractionFromPerception computes initial RomanticAttraction and SexualAttraction
// strictly from observable profile-preference matching and observer sensitivity.
// Used in free-evolution mode so no romantic outcome is preset.
func InitializeAttractionFromPerception(observer *Agent, obs Observation, step int) []AttractionDeltaRecord {
	rMatch, sMatch := ComputeProfileMatch(observer.AttractionPreferences, obs.TargetProfile)

	rSens := observer.AttractionPreferences.RomanticSensitivity
	if rSens <= 0 {
		rSens = 0.65
	}
	sSens := observer.AttractionPreferences.SexualSensitivity
	if sSens <= 0 {
		sSens = 0.65
	}

	rBefore := observer.Psych.Relation.RomanticAttraction
	sBefore := observer.Psych.Relation.SexualAttraction

	// Initial attraction reflects preference match modulated by sensitivity, bounded well below 1.0.
	rInit := Clamp01(math.Max(0.05, (rMatch-0.25)*rSens*0.95))
	sInit := Clamp01(math.Max(0.05, (sMatch-0.25)*sSens*0.95))

	observer.Psych.Relation.RomanticAttraction = rInit
	observer.Psych.Relation.SexualAttraction = sInit
	observer.ClampAll()

	var deltas []AttractionDeltaRecord
	if rInit != rBefore {
		deltas = append(deltas, AttractionDeltaRecord{
			Step:    step,
			AgentID: observer.ID,
			Channel: "romantic",
			Before:  rBefore,
			After:   rInit,
			Delta:   rInit - rBefore,
			Reason:  "initial_perception_preference_match",
		})
	}
	if sInit != sBefore {
		deltas = append(deltas, AttractionDeltaRecord{
			Step:    step,
			AgentID: observer.ID,
			Channel: "sexual",
			Before:  sBefore,
			After:   sInit,
			Delta:   sInit - sBefore,
			Reason:  "initial_perception_preference_match",
		})
	}
	return deltas
}

// ComputeAttractionTargets computes the dynamic equilibrium targets for RomanticAttraction
// and SexualAttraction independently from 4 explicit sources:
// 1. BaselinePreferenceMatch
// 2. SubjectiveEvaluation (ExpectedPositiveResponse)
// 3. RelevantExperience (RomanticExperience / SexualExperience)
// 4. ContextModifier (boundaries, cooldowns, formal status)
// Note: Trust and Intimacy do NOT directly convert into RomanticAttraction.
func ComputeAttractionTargets(
	agent *Agent,
	obs Observation,
	usePresetBaseline bool,
	presetRom, presetSex float64,
) (targetRom float64, targetSex float64) {
	rMatch, sMatch := ComputeProfileMatch(agent.AttractionPreferences, obs.TargetProfile)
	rSens := agent.AttractionPreferences.RomanticSensitivity
	if rSens <= 0 {
		rSens = 0.65
	}
	sSens := agent.AttractionPreferences.SexualSensitivity
	if sSens <= 0 {
		sSens = 0.65
	}

	baseRom := Clamp01(math.Max(0.05, (rMatch-0.25)*rSens*0.95))
	baseSex := Clamp01(math.Max(0.05, (sMatch-0.25)*sSens*0.95))
	if usePresetBaseline {
		baseRom = presetRom
		baseSex = presetSex
	}

	// Subjective evaluation contribution (centered around 0.50).
	subjEval := (agent.Psych.Predictions.ExpectedPositiveResponse - 0.50) * 0.20

	// Context modifiers.
	romCtx := 0.0
	sexCtx := 0.0
	if status, blocked := obs.ExpressedBoundaries[ScopeRomantic]; blocked && status != BoundAllowed {
		romCtx -= 0.12
	}
	if status, blocked := obs.ExpressedBoundaries[ScopeSexual]; blocked && status != BoundAllowed {
		sexCtx -= 0.12
	}
	if obs.SpaceCooldownSteps > 0 {
		romCtx -= 0.05
		sexCtx -= 0.05
	}
	if obs.SelfStatus == StatusDating || obs.SelfStatus == StatusPartner {
		romCtx += 0.04
	} else if obs.SelfStatus == StatusSeparated {
		romCtx -= 0.12
		sexCtx -= 0.12
	}

	targetRom = Clamp01(0.75*baseRom + subjEval + agent.RomanticExperience + romCtx)
	targetSex = Clamp01(0.75*baseSex + 0.5*subjEval + agent.SexualExperience + sexCtx)
	if baseRom > 0.05 && targetRom < 0.05 {
		targetRom = 0.05
	}
	if baseSex > 0.05 && targetSex < 0.05 {
		targetSex = 0.05
	}
	return targetRom, targetSex
}

// EquilibriumStep applies continuous-time target equilibrium:
// new = old + (target - old) * (1 - exp(-rate * deltaTime))
func EquilibriumStep(old, target, rate, deltaTime float64) float64 {
	if rate <= 0 || deltaTime <= 0 {
		return Clamp01(old)
	}
	alpha := 1.0 - math.Exp(-rate*deltaTime)
	return Clamp01(old + (target-old)*alpha)
}

// UpdateAttractionEquilibrium updates RomanticAttraction and SexualAttraction toward
// their respective dynamic targets using continuous-time equilibrium.
func UpdateAttractionEquilibrium(
	agent *Agent,
	obs Observation,
	rate float64,
	deltaTime float64,
	step int,
	causalEventID string,
	usePresetBaseline bool,
	presetRom, presetSex float64,
) ([]AttractionDeltaRecord, []PsychUpdateRecord) {
	targetRom, targetSex := ComputeAttractionTargets(agent, obs, usePresetBaseline, presetRom, presetSex)

	rBefore := agent.Psych.Relation.RomanticAttraction
	sBefore := agent.Psych.Relation.SexualAttraction

	rAfter := EquilibriumStep(rBefore, targetRom, rate, deltaTime)
	sAfter := EquilibriumStep(sBefore, targetSex, rate, deltaTime)

	agent.Psych.Relation.RomanticAttraction = rAfter
	agent.Psych.Relation.SexualAttraction = sAfter

	var attrDeltas []AttractionDeltaRecord
	var updates []PsychUpdateRecord

	if math.Abs(rAfter-rBefore) > 1e-6 {
		attrDeltas = append(attrDeltas, AttractionDeltaRecord{
			Step:    step,
			AgentID: agent.ID,
			Channel: "romantic",
			Before:  rBefore,
			After:   rAfter,
			Delta:   rAfter - rBefore,
			Reason:  "continuous_time_equilibrium",
		})
		updates = append(updates, PsychUpdateRecord{
			Step:          step,
			Function:      "UpdateAttractionEquilibrium",
			CausalEventID: causalEventID,
			AgentID:       agent.ID,
			Variable:      "RomanticAttraction",
			Before:        rBefore,
			Delta:         rAfter - rBefore,
			After:         rAfter,
			Target:        targetRom,
			Reason:        "continuous_time_equilibrium",
			Clamped:       rAfter == 0.0 || rAfter == 1.0,
		})
	}
	if math.Abs(sAfter-sBefore) > 1e-6 {
		attrDeltas = append(attrDeltas, AttractionDeltaRecord{
			Step:    step,
			AgentID: agent.ID,
			Channel: "sexual",
			Before:  sBefore,
			After:   sAfter,
			Delta:   sAfter - sBefore,
			Reason:  "continuous_time_equilibrium",
		})
		updates = append(updates, PsychUpdateRecord{
			Step:          step,
			Function:      "UpdateAttractionEquilibrium",
			CausalEventID: causalEventID,
			AgentID:       agent.ID,
			Variable:      "SexualAttraction",
			Before:        sBefore,
			Delta:         sAfter - sBefore,
			After:         sAfter,
			Target:        targetSex,
			Reason:        "continuous_time_equilibrium",
			Clamped:       sAfter == 0.0 || sAfter == 1.0,
		})
	}

	return attrDeltas, updates
}
