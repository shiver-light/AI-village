package attraction

import (
	"math"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/drives"
	"between-mountains/engine/internal/personality"
)

type InteractionSignal struct {
	EventID             string
	IsPositive          bool
	IsNegative          bool
	IsMeaningful        bool
	IsNovelActivity     bool
	IsRejection         bool
	IsPoliteOnly        bool
	SelfExpansionGain   float64 // [0, 1] new knowledge/experience gained
	ObservedReciprocity float64 // [0, 1] perceived friendliness/interest signal
	EmotionalIntensity  float64 // [0, 1]
	EmotionalValence    float64 // [-1, 1]
	DurationSeconds     float64
	ObservedTraits      map[string]float64 // Only directly observable traits
	TraitReliability    float64
	WorldTime           int64
}

type ObserverContext struct {
	ObserverID       string
	IsAdult          bool
	Traits           personality.Traits
	DriveBundle      *drives.AgentDriveBundle
	Psych            drives.PsychContext
	Arousal          float64
	ArousalUncertain float64 // [0,1] uncertainty about true source of arousal
	ValueSimilarity  float64 // [0,1] perceived value similarity
}

// ProcessEncounter updates PerceivedTraits, Familiarity, Novelty, Habituation, Idealization,
// Reciprocity, ExpectancyViolation, 7D Attraction Targets, TargetDesireState, and Approach/Avoidance.
func ProcessEncounter(
	st *AttractionState,
	obs ObserverContext,
	sig InteractionSignal,
	cfg config.AttractionConfig,
) {
	if st == nil || !cfg.Attraction.Enabled {
		return
	}
	mech := cfg.Attraction.Mechanisms
	wt := cfg.Attraction.Weights

	st.EncounterCount++
	if sig.IsMeaningful {
		st.MeaningfulInteractionCount++
	}
	dtHours := math.Max(0.05, sig.DurationSeconds/3600.0)
	gapDays := float64(sig.WorldTime-st.LastEncounterAt) / 86400.0
	st.LastEncounterAt = sig.WorldTime
	st.LastUpdatedAt = sig.WorldTime

	// 1. Update PerceivedTraits strictly from observable signals (deduplicated)
	for attr, val := range sig.ObservedTraits {
		st.Perceived.ObserveTrait(sig.EventID, attr, val, sig.TraitReliability, "direct_observation", sig.WorldTime)
	}

	// 2. Familiarity (saturated growth, does not automatically create liking on negative events)
	if mech.Familiarity {
		gain := 0.08
		if sig.IsMeaningful {
			gain = 0.16
		}
		st.Familiarity = drives.Clamp01(st.Familiarity + (1.0-st.Familiarity)*gain)
	}

	// 3. Novelty & Habituation
	if mech.Novelty {
		if sig.IsNovelActivity {
			st.Novelty = drives.Clamp01(st.Novelty + 0.28*(1.0-st.Novelty))
		} else if gapDays > 5.0 {
			st.Novelty = drives.Clamp01(st.Novelty + math.Min(0.35, gapDays*wt.NoveltyRecoveryPerDay))
		} else {
			st.Novelty = drives.Clamp01(st.Novelty - wt.NoveltyDecayPerContact)
		}
	}
	if mech.Habituation {
		if !sig.IsNovelActivity && st.Familiarity > 0.45 {
			st.Habituation = drives.Clamp01(st.Habituation + 0.035*(1.0-st.Habituation))
		} else if sig.IsNovelActivity {
			st.Habituation = drives.Clamp01(st.Habituation * 0.80)
		}
	}

	// 4. Uncertainty & Idealization (decreases as confirmed evidence grows)
	avgUnc := st.Perceived.AverageUncertainty()
	st.Uncertainty = drives.Clamp01(0.6*avgUnc + 0.4*(1.0-st.ReciprocityConfidence))

	if mech.Idealization {
		romNeed := 0.4
		if obs.DriveBundle != nil && obs.DriveBundle.Drives != nil {
			if d, ok := obs.DriveBundle.Drives.Get("RomanceNeed"); ok {
				romNeed = d.Current
			}
		}
		posBias := 0.0
		if sig.IsPositive {
			posBias = 0.45
		} else if sig.IsNegative {
			posBias = -0.50
		}
		rawIdeal := avgUnc * (0.4 + 0.6*obs.Traits.Openness) * (0.3 + 0.7*romNeed) * (0.4 + posBias)
		st.Idealization = drives.Clamp01(rawIdeal)
	} else {
		st.Idealization = 0
	}

	// 5. Halo Effect (bounded boost from Aesthetic/positive impression on unknown traits)
	haloBoost := 0.0
	if mech.HaloEffect && st.Dim("Aesthetic") > 0.65 {
		haloBoost = math.Min(wt.HaloEffectMaxBoost, (st.Dim("Aesthetic")-0.5)*0.30)
	}

	// 6. Expectancy Violation & Prediction Error
	obsOutcome := 0.5
	if sig.IsPositive {
		obsOutcome = 0.80
	} else if sig.IsNegative || sig.IsRejection {
		obsOutcome = 0.15
	}
	if mech.ExpectancyViolation {
		st.PredictionError = obsOutcome - st.ExpectedOutcome
		lr := 0.25
		if st.PredictionError < 0 {
			lr = 0.35 // negative violations update expectations slightly faster
		}
		st.ExpectedOutcome = drives.Clamp01(st.ExpectedOutcome + lr*st.PredictionError)
	}

	// 7. Reciprocal Liking (purely from observable signals; never reads target's real attraction)
	if mech.ReciprocalLiking {
		recSignal := sig.ObservedReciprocity
		// Positive attribution bias can misinterpret mere politeness as romantic interest
		if sig.IsPoliteOnly && obs.Traits.Extraversion > 0.65 && obs.Psych.SelfEsteem > 0.60 {
			recSignal = math.Max(recSignal, 0.55)
		}
		lr := 0.28
		st.PerceivedReciprocity = drives.Clamp01(st.PerceivedReciprocity*(1.0-lr) + recSignal*lr)
		if !sig.IsPoliteOnly {
			st.ReciprocityConfidence = drives.Clamp01(st.ReciprocityConfidence + (1.0-st.ReciprocityConfidence)*0.18)
		}
	}

	// 8. Emotional Association & Weak Arousal Misattribution
	if mech.EmotionalAssociation && sig.EmotionalIntensity > 0.1 {
		assocDelta := sig.EmotionalValence * sig.EmotionalIntensity * 0.35
		st.EmotionalAssociation = drives.Clamp01(0.5 + (st.EmotionalAssociation-0.5)*0.75 + assocDelta)
		if sig.EmotionalIntensity > 0.5 {
			st.ImportantMemoryStrength = math.Max(st.ImportantMemoryStrength, sig.EmotionalIntensity)
		}
	}
	arousalBonus := 0.0
	if mech.MisattributionOfArousal && obs.Arousal > 0.55 && obs.ArousalUncertain > 0.45 && !sig.IsNegative {
		// Weak modulation when arousal source is uncertain; never converts fear/harm directly into love
		awareFactor := 1.0 - 0.7*obs.Psych.EmotionalAwareness
		arousalBonus = obs.Arousal * obs.ArousalUncertain * awareFactor * wt.ArousalMisattributionWt
	}

	// 9. Self Expansion
	if mech.SelfExpansion && sig.SelfExpansionGain > 0 {
		expDrive := 0.5
		if obs.DriveBundle != nil && obs.DriveBundle.Drives != nil {
			if d, ok := obs.DriveBundle.Drives.Get("ExplorationNeed"); ok {
				expDrive = d.Current
			}
		}
		st.SelfExpansion = drives.Clamp01(st.SelfExpansion*(1.0-0.2) + sig.SelfExpansionGain*(0.5+0.5*expDrive)*0.5)
	}

	// 10. Similarity & Complementarity
	if mech.Similarity {
		st.PerceivedSimilarity = drives.Clamp01(0.5*obs.ValueSimilarity + 0.5*st.PerceivedSimilarity)
	}
	if mech.Complementarity {
		comp := 0.0
		if obs.Traits.Neuroticism > 0.55 {
			if est, ok := st.Perceived.PerceivedTraits["EmotionalStability"]; ok {
				comp += est.EstimatedValue * 0.5
			}
		}
		if obs.Traits.Independence > 0.60 {
			if est, ok := st.Perceived.PerceivedTraits["Independence"]; ok {
				comp += est.EstimatedValue * 0.4
			}
		}
		st.PerceivedComplementarity = drives.Clamp01(comp)
	}

	// 11. Psychological Reactance & Rejection Respect
	if sig.IsRejection || sig.IsNegative {
		st.Aversion = drives.Clamp01(st.Aversion + 0.20*(1.0-obs.Traits.Agreeableness*0.4))
		st.Avoidance = drives.Clamp01(st.Avoidance + 0.25*(0.5+obs.Psych.RejectionSensitivity))
	} else if sig.IsPositive {
		st.Aversion = drives.Clamp01(st.Aversion * 0.85)
		st.Avoidance = drives.Clamp01(st.Avoidance * 0.88)
	}

	// 12. Compute 7D Target Attractions using Preference Matching + Orientation + Dynamic Mechanisms
	var prefs *drives.AttractionPreferenceProfile
	var sexOrient, romOrient float64 = 0.5, 0.5
	var sexPsych *drives.SexualPsychologyProfile
	if obs.DriveBundle != nil {
		prefs = obs.DriveBundle.Preferences
		sexPsych = obs.DriveBundle.Sexual
		if obs.DriveBundle.Identity != nil {
			sexOrient = orientationFactor(obs.DriveBundle.Identity.SexualAttraction, st.Perceived.ObservedGender)
			romOrient = orientationFactor(obs.DriveBundle.Identity.RomanticAttraction, st.Perceived.ObservedGender)
		}
	}
	perceivedTraits := st.Perceived.EffectivePerceivedTraits(prefs, haloBoost, st.Idealization, mech.HaloEffect, mech.Idealization)

	mereExp := 0.0
	if mech.MereExposure && !sig.IsNegative {
		mereExp = math.Min(0.18, float64(st.EncounterCount)*wt.MereExposureGain) * (1.0 - 0.5*st.Habituation)
	}

	for _, dimName := range SevenDimensions {
		dim := st.Dimensions[dimName]
		prefKey := dimName + "Attraction"
		matchRes := drives.EvaluatePreference(prefs, perceivedTraits, prefKey)

		var contribs []Contribution
		target := matchRes.Score * (0.4 + 0.6*matchRes.Confidence)
		contribs = append(contribs, Contribution{Mechanism: "PreferenceMatch", Delta: round3(target)})

		if mech.MereExposure && mereExp > 0 {
			target += mereExp * 0.6
			contribs = append(contribs, Contribution{Mechanism: "MereExposure", Delta: round3(mereExp * 0.6)})
		}
		if mech.ReciprocalLiking && st.PerceivedReciprocity > 0.3 {
			recDelta := (st.PerceivedReciprocity - 0.3) * wt.ReciprocityWeight
			target += recDelta
			contribs = append(contribs, Contribution{Mechanism: "ReciprocalLiking", Delta: round3(recDelta)})
		}
		if mech.Idealization && st.Idealization > 0.05 && (dimName == "Romantic" || dimName == "Aesthetic") {
			idDelta := st.Idealization * wt.IdealizationWeight
			target += idDelta
			contribs = append(contribs, Contribution{Mechanism: "Idealization", Delta: round3(idDelta)})
		}
		if mech.SelfExpansion && st.SelfExpansion > 0.05 && (dimName == "Intellectual" || dimName == "Romantic" || dimName == "Emotional") {
			seDelta := st.SelfExpansion * wt.SelfExpansionWeight
			target += seDelta
			contribs = append(contribs, Contribution{Mechanism: "SelfExpansion", Delta: round3(seDelta)})
		}
		if arousalBonus > 0 && (dimName == "Sexual" || dimName == "Romantic") {
			target += arousalBonus
			contribs = append(contribs, Contribution{Mechanism: "ArousalMisattribution", Delta: round3(arousalBonus)})
		}
		if mech.Habituation && st.Habituation > 0.1 && (dimName == "Sexual" || dimName == "Aesthetic") {
			habDrop := st.Habituation * 0.18
			target -= habDrop
			contribs = append(contribs, Contribution{Mechanism: "Habituation", Delta: round3(-habDrop)})
		}
		if st.Aversion > 0.1 {
			target -= st.Aversion * 0.45
			contribs = append(contribs, Contribution{Mechanism: "Aversion", Delta: round3(-st.Aversion * 0.45)})
		}

		// Dimension-specific gating
		switch dimName {
		case "Sexual":
			// Strict adult-only guard for both observer and target
			if !obs.IsAdult || !st.Perceived.TargetAgeKnown || !st.Perceived.TargetIsAdult {
				target = 0
				dim.Current = 0
			} else {
				target *= (0.10 + 0.90*sexOrient)
				if sexPsych != nil && sexPsych.Enabled {
					// Emotional & trust prerequisites modulate sexual attraction
					reqTrust := sexPsych.TrustPrerequisite
					if st.Familiarity < reqTrust*0.5 {
						target *= 0.65
					}
					target *= (0.55 + 0.45*(1.0-sexPsych.RawInhibition))
				}
			}
		case "Romantic":
			target *= (0.10 + 0.90*romOrient)
			if st.PerceivedSimilarity > 0.5 {
				target += (st.PerceivedSimilarity - 0.5) * 0.15
			}
		case "Emotional":
			target += st.Familiarity*0.18 + st.EmotionalAssociation*0.15
		case "Social":
			target += st.Familiarity*0.15 + obs.Traits.Extraversion*0.10
		}

		dim.Target = drives.Clamp01(target)
		dim.Confidence = matchRes.Confidence
		dim.Contributions = contribs
		if sig.IsPositive {
			dim.PositiveEvidence += 1
		} else if sig.IsNegative {
			dim.NegativeEvidence += 1
		}

		rate := dim.GrowthRate
		if dim.Target < dim.Current {
			rate = dim.DecayRate * 24.0 // convert daily decay rate to hourly when dropping
		}
		if rate <= 0 {
			rate = 0.25
		}
		dim.Current = drives.Clamp01(dim.Target + (dim.Current-dim.Target)*math.Exp(-rate*dtHours))
		dim.LastUpdatedAt = sig.WorldTime
	}

	updateSalienceAndDesires(st, obs)
}

func updateSalienceAndDesires(st *AttractionState, obs ObserverContext) {
	maxAttr := 0.0
	for _, dName := range SevenDimensions {
		if v := st.Dim(dName); v > maxAttr {
			maxAttr = v
		}
	}
	// High salience can come from high attraction, high uncertainty, OR high aversion/conflict!
	uncPart := st.Uncertainty * (0.4 + 0.6*obs.Psych.RejectionSensitivity) * 0.35
	negPart := (st.Aversion + math.Abs(st.PredictionError)) * 0.30
	st.Salience = drives.Clamp01(maxAttr*0.50 + st.Novelty*0.20 + uncPart + negPart)
	st.Rumination = drives.Clamp01(st.Uncertainty*obs.Psych.RejectionSensitivity*0.65 + st.Aversion*0.25)

	rom := st.Dim("Romantic")
	sex := st.Dim("Sexual")
	emo := st.Dim("Emotional")
	soc := st.Dim("Social")
	intl := st.Dim("Intellectual")
	sens := st.Dim("Sensual")

	libido, romNeed, compNeed, valNeed := 0.3, 0.4, 0.5, 0.4
	if obs.DriveBundle != nil && obs.DriveBundle.Drives != nil {
		if d, ok := obs.DriveBundle.Drives.Get("Libido"); ok {
			libido = d.Current
		}
		if d, ok := obs.DriveBundle.Drives.Get("RomanceNeed"); ok {
			romNeed = d.Current
		}
		if d, ok := obs.DriveBundle.Drives.Get("CompanionshipNeed"); ok {
			compNeed = d.Current
		}
		if d, ok := obs.DriveBundle.Drives.Get("ValidationNeed"); ok {
			valNeed = d.Current
		}
	}

	st.Desires = TargetDesireState{
		DesireToMeet:                drives.Clamp01((soc*0.5 + rom*0.5) * (0.5 + 0.5*compNeed)),
		DesireToTalk:                drives.Clamp01((soc*0.4 + intl*0.4 + emo*0.2) * (0.5 + 0.5*compNeed)),
		DesireToUnderstand:          drives.Clamp01(intl*0.5 + emo*0.5),
		DesireToShare:               drives.Clamp01(emo*0.7 + soc*0.3),
		DesireToImpress:             drives.Clamp01((rom*0.5 + soc*0.3 + sex*0.2) * (0.4 + 0.6*valNeed)),
		DesireToBeLiked:             drives.Clamp01((soc*0.4 + rom*0.6) * (0.4 + 0.6*valNeed)),
		DesireToBeClose:             drives.Clamp01(sens*0.6 + emo*0.4),
		DesireForRomance:            drives.Clamp01(rom * (0.4 + 0.6*romNeed)),
		SexualDesire:                drives.Clamp01(sex * (0.4 + 0.6*libido)),
		DesireForExclusiveAttention: drives.Clamp01(rom*0.6 + st.Idealization*0.4),
		DesireForValidation:         drives.Clamp01(valNeed * (0.4 + 0.6*st.Uncertainty)),
		DesireToAvoid:               drives.Clamp01(st.Avoidance*0.6 + st.Aversion*0.4),
	}

	st.ApproachMotivation = drives.Clamp01(maxAttr*0.6 + compNeed*0.25 + st.Novelty*0.15)
	st.AvoidanceMotivation = drives.Clamp01(st.Avoidance*0.45 + obs.Psych.RejectionSensitivity*st.Uncertainty*0.35 + obs.Psych.Shame*0.20)
	st.ApproachAvoidConflict = drives.Clamp01(math.Min(st.ApproachMotivation, st.AvoidanceMotivation))
}

// StepDecayAll decays attraction, novelty recovery, and salience over simSeconds.
// Important memories slow down decay.
func (g *SparseGraph) StepDecayAll(simSeconds float64, now int64) {
	days := simSeconds / 86400.0
	if days <= 0 || !g.cfg.Attraction.Enabled {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, m := range g.byObs {
		for _, st := range m {
			memProt := 1.0 - 0.60*st.ImportantMemoryStrength
			if memProt < 0.25 {
				memProt = 0.25
			}
			for _, dName := range SevenDimensions {
				dim := st.Dimensions[dName]
				if dim.Current <= dim.Baseline {
					continue
				}
				factor := math.Exp(-dim.DecayRate * memProt * days)
				dim.Current = drives.Clamp01(dim.Baseline + (dim.Current-dim.Baseline)*factor)
				dim.LastUpdatedAt = now
			}
			st.Salience = drives.Clamp01(st.Salience * math.Exp(-0.08*memProt*days))
			st.Novelty = drives.Clamp01(st.Novelty + (0.75-st.Novelty)*(1.0-math.Exp(-g.cfg.Attraction.Weights.NoveltyRecoveryPerDay*days)))
			st.LastUpdatedAt = now
		}
	}
}

func orientationFactor(sp drives.AttractionSpectrum, g drives.GenderIdentity) float64 {
	if !sp.Known {
		return 0.35 // unknown orientation yields cautious prior, never forced 0
	}
	switch g {
	case drives.GenderMale:
		return sp.Male
	case drives.GenderFemale:
		return sp.Female
	case drives.GenderNonBinary:
		return sp.NonBinary
	default:
		return sp.MaxIntensity()
	}
}

func round3(v float64) float64 {
	return math.Round(v*1000) / 1000
}
