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

	// Sensitivity modulates how strongly preference match translates into initial attraction.
	// Note: SexualDrive does NOT automatically create target-specific SexualAttraction without match.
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

	// Only positive match above baseline (0.45) produces initial pull; below that stays low.
	rInit := Clamp01(math.Max(0.05, (rMatch-0.30)*rSens*1.15))
	sInit := Clamp01(math.Max(0.05, (sMatch-0.30)*sSens*1.15))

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

// ApplyAttractionDelta updates one specific attraction channel with a documented reason.
// Romantic and sexual channels are updated independently and never equated.
func ApplyAttractionDelta(agent *Agent, channel string, delta float64, reason string, step int) *AttractionDeltaRecord {
	if math.Abs(delta) < 1e-6 || reason == "" {
		return nil
	}
	var before, after float64
	switch channel {
	case "romantic":
		before = agent.Psych.Relation.RomanticAttraction
		after = Clamp01(before + delta)
		agent.Psych.Relation.RomanticAttraction = after
	case "sexual":
		before = agent.Psych.Relation.SexualAttraction
		after = Clamp01(before + delta)
		agent.Psych.Relation.SexualAttraction = after
	default:
		return nil
	}
	if math.Abs(after-before) < 1e-6 {
		return nil
	}
	return &AttractionDeltaRecord{
		Step:    step,
		AgentID: agent.ID,
		Channel: channel,
		Before:  before,
		After:   after,
		Delta:   after - before,
		Reason:  reason,
	}
}
