package drives

import (
	"hash/fnv"
	"math"
	"math/rand"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/personality"
)

func seedForAgent(baseSeed int64, agentID string) int64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(agentID))
	return baseSeed ^ int64(h.Sum64())
}

func truncNormal(rng *rand.Rand, mean, std float64) float64 {
	return Clamp01(mean + rng.NormFloat64()*std)
}

func betaApprox(rng *rand.Rand, a, b float64) float64 {
	// Kumaraswamy/Gamma approximation using two uniform draws or normal fallback
	if a <= 0 || b <= 0 {
		return rng.Float64()
	}
	u := math.Max(1e-6, rng.Float64())
	v := math.Max(1e-6, rng.Float64())
	x := math.Pow(u, 1.0/a)
	y := math.Pow(v, 1.0/b)
	return Clamp01(x / (x + y))
}

func GenerateDriveBundle(
	agentID string,
	age int,
	traits personality.Traits,
	baseSeed int64,
	cfg config.DrivesConfig,
	coreSelfAcceptance float64,
	coreRejectionSens float64,
) *AgentDriveBundle {
	rng := rand.New(rand.NewSource(seedForAgent(baseSeed, agentID)))
	minAge := cfg.Drives.PopulationDistribution.MinAdultAge
	if minAge <= 0 {
		minAge = 18
	}
	isAdult := age >= minAge

	def := cfg.Drives.Defaults
	rec := def.RecoveryRatePerHour
	if rec <= 0 {
		rec = 0.08
	}
	dec := def.DecayRatePerHour
	if dec <= 0 {
		dec = 0.14
	}
	adapt := def.AdaptationRatePerDay
	if adapt <= 0 {
		adapt = 0.02
	}

	drvMap := make(map[string]*Drive, len(AllDriveNames))
	for _, name := range AllDriveNames {
		base := 0.35 + 0.30*betaApprox(rng, 2.0, 2.0)
		// Weak personality correlations (never deterministic mapping)
		switch name {
		case "CompanionshipNeed", "IntimacyNeed":
			base = Clamp01(base*0.7 + 0.3*traits.Extraversion)
		case "AutonomyNeed":
			base = Clamp01(base*0.7 + 0.3*traits.Independence)
		case "NoveltySeeking", "ExplorationNeed":
			base = Clamp01(base*0.65 + 0.35*traits.Curiosity)
		case "SecurityNeed":
			base = Clamp01(base*0.7 + 0.3*traits.Neuroticism)
		case "ValidationNeed":
			base = Clamp01(base*0.7 + 0.3*(1.0-traits.SelfEsteem))
		case "ControlNeed":
			base = Clamp01(base*0.7 + 0.3*traits.Ambition)
		}
		sat := truncNormal(rng, 0.65, 0.12)
		if !isAdult && name == "Libido" {
			base = 0
			sat = 0
		}
		drvMap[name] = &Drive{
			Name:           name,
			Baseline:       base,
			Current:        base,
			Satisfaction:   sat,
			Frustration:    0.05 * rng.Float64(),
			Importance:     truncNormal(rng, 0.55, 0.18),
			RecoveryRate:   rec * (0.75 + 0.5*rng.Float64()),
			DecayRate:      dec * (0.75 + 0.5*rng.Float64()),
			Sensitivity:    truncNormal(rng, 0.50, 0.16),
			AdaptationRate: adapt,
		}
	}

	dp := &DriveProfile{
		AgentID: agentID,
		IsAdult: isAdult,
		Drives:  drvMap,
	}

	sp := &SexualPsychologyProfile{
		Enabled:                     isAdult && cfg.Drives.EnableSexualPsychology,
		SexualExcitationSensitivity: truncNormal(rng, 0.50, 0.18),
		SexualInhibitionSensitivity: truncNormal(rng, 0.45+0.15*traits.Neuroticism, 0.16),
		DesireAwareness:             truncNormal(rng, 0.55+0.20*traits.Openness, 0.15),
		DesireAcceptance:            truncNormal(rng, coreSelfAcceptance, 0.12),
		SexualShame:                 truncNormal(rng, 0.25+0.20*traits.Neuroticism, 0.14),
		SexualCuriosity:             truncNormal(rng, 0.45+0.25*traits.Curiosity, 0.18),
		EmotionalPrerequisite:       truncNormal(rng, 0.55+0.20*traits.Empathy, 0.18),
		TrustPrerequisite:           truncNormal(rng, 0.55+0.20*traits.Honesty, 0.16),
		SafetyPrerequisite:          truncNormal(rng, 0.60, 0.15),
		NoveltySensitivity:          truncNormal(rng, 0.45+0.25*traits.Openness, 0.18),
		FamiliarityPreference:       truncNormal(rng, 0.55, 0.16),
		LoveToDesire:                truncNormal(rng, 0.55+0.20*traits.Empathy, 0.16),
		IntimacyToAttachment:        truncNormal(rng, 0.60, 0.15),
		RejectionSensitivity:        coreRejectionSens,
		SexualAutonomy:              truncNormal(rng, 0.60+0.20*traits.Independence, 0.15),
		PrivacyPreference:           truncNormal(rng, 0.65, 0.15),
		ExclusivityPreference:       truncNormal(rng, 0.60, 0.20),
	}

	// Independent GenderIdentity and independent Sexual/Romantic Attraction
	gWeights := cfg.Drives.PopulationDistribution.GenderWeights
	gender := sampleGender(rng, gWeights)
	sexAttr := sampleAttraction(rng, gender)
	romAttr := sampleAttraction(rng, gender)
	// Allow divergence between sexual and romantic attraction independently
	if rng.Float64() < 0.25 {
		romAttr.Male = Clamp01(romAttr.Male*0.6 + 0.4*rng.Float64())
		romAttr.Female = Clamp01(romAttr.Female*0.6 + 0.4*rng.Float64())
	}

	idProf := &IdentityProfile{
		GenderIdentity: gender,
		GenderExpression: GenderExpression{
			Masculinity: truncNormal(rng, 0.50, 0.22),
			Femininity:  truncNormal(rng, 0.50, 0.22),
			Androgyny:   truncNormal(rng, 0.35, 0.20),
		},
		SexualAttraction:          sexAttr,
		RomanticAttraction:        romAttr,
		SexualIdentityLabel:       deriveOrientationLabel(gender, sexAttr, false),
		RomanticIdentityLabel:     deriveOrientationLabel(gender, romAttr, true),
		SelfPerceivedIdentity:     string(gender),
		PublicIdentity:            string(gender),
		IdentityCertainty:         truncNormal(rng, 0.72, 0.16),
		IdentityAwareness:         truncNormal(rng, 0.70, 0.15),
		SelfAcceptance:            coreSelfAcceptance,
		DisclosureWillingness:     truncNormal(rng, 0.65, 0.18),
		PerceivedSocialAcceptance: 0.70,
	}

	prefs := generatePreferences(rng, traits)
	return &AgentDriveBundle{
		Drives:      dp,
		Sexual:      sp,
		Identity:    idProf,
		Preferences: prefs,
	}
}

func sampleGender(rng *rand.Rand, w map[string]float64) GenderIdentity {
	if len(w) == 0 {
		if rng.Float64() < 0.5 {
			return GenderMale
		}
		return GenderFemale
	}
	total := 0.0
	for _, v := range w {
		total += v
	}
	r := rng.Float64() * total
	acc := 0.0
	for _, g := range []GenderIdentity{GenderMale, GenderFemale, GenderNonBinary, GenderOther, GenderUnspecified} {
		acc += w[string(g)]
		if r <= acc {
			return g
		}
	}
	return GenderMale
}

func sampleAttraction(rng *rand.Rand, g GenderIdentity) AttractionSpectrum {
	roll := rng.Float64()
	sp := AttractionSpectrum{Known: true}
	switch {
	case roll < 0.70: // primarily other-gender
		if g == GenderMale {
			sp.Female = truncNormal(rng, 0.80, 0.12)
			sp.Male = truncNormal(rng, 0.12, 0.08)
			sp.NonBinary = truncNormal(rng, 0.30, 0.18)
		} else {
			sp.Male = truncNormal(rng, 0.80, 0.12)
			sp.Female = truncNormal(rng, 0.15, 0.10)
			sp.NonBinary = truncNormal(rng, 0.32, 0.18)
		}
	case roll < 0.86: // bi/pan spectrum
		sp.Male = truncNormal(rng, 0.70, 0.15)
		sp.Female = truncNormal(rng, 0.72, 0.15)
		sp.NonBinary = truncNormal(rng, 0.65, 0.18)
	case roll < 0.95: // same-gender
		if g == GenderMale {
			sp.Male = truncNormal(rng, 0.82, 0.12)
			sp.Female = truncNormal(rng, 0.10, 0.08)
		} else {
			sp.Female = truncNormal(rng, 0.82, 0.12)
			sp.Male = truncNormal(rng, 0.10, 0.08)
		}
		sp.NonBinary = truncNormal(rng, 0.35, 0.20)
	default: // ace/aro spectrum
		sp.Male = truncNormal(rng, 0.08, 0.05)
		sp.Female = truncNormal(rng, 0.08, 0.05)
		sp.NonBinary = truncNormal(rng, 0.08, 0.05)
	}
	return sp
}

func deriveOrientationLabel(g GenderIdentity, sp AttractionSpectrum, romantic bool) string {
	if !sp.Known {
		return "未确定"
	}
	if sp.MaxIntensity() < 0.20 {
		if romantic {
			return "无浪漫倾向"
		}
		return "无性吸引"
	}
	if sp.Male >= 0.5 && sp.Female >= 0.5 {
		return "双性/泛性吸引"
	}
	if (g == GenderMale && sp.Male >= 0.5) || (g == GenderFemale && sp.Female >= 0.5) {
		return "同性吸引"
	}
	return "异性吸引"
}

func generatePreferences(rng *rand.Rand, t personality.Traits) *AttractionPreferenceProfile {
	prefs := make(map[string]*Preference)
	add := func(attr, cat string, ideal, tol, imp float64) {
		prefs[attr] = &Preference{
			Attribute:  attr,
			Category:   cat,
			Mode:       MatchContinuous,
			Ideal:      Clamp01(ideal),
			Tolerance:  math.Max(0.10, tol),
			Importance: Clamp01(imp),
			Plasticity: truncNormal(rng, 0.30, 0.12),
			Confidence: truncNormal(rng, 0.65, 0.15),
			Source:     "initial",
		}
	}

	// A. Appearance
	add("AppearanceStyle", "Appearance", rng.Float64(), 0.28, 0.55)
	add("BodyTypePreference", "Appearance", rng.Float64(), 0.32, 0.45)
	add("VoicePreference", "Appearance", rng.Float64(), 0.30, 0.40)

	// B. Personality
	add("Kindness", "Personality", 0.65+0.25*t.Agreeableness, 0.25, 0.75)
	add("Honesty", "Personality", 0.65+0.25*t.Honesty, 0.25, 0.70)
	add("EmotionalStability", "Personality", 0.60+0.20*(1-t.Neuroticism), 0.28, 0.65)
	add("Intelligence", "Personality", 0.55+0.30*t.Curiosity, 0.30, 0.60)
	add("Empathy", "Personality", 0.60+0.25*t.Empathy, 0.28, 0.65)
	add("Independence", "Personality", 0.45+0.35*t.Independence, 0.32, 0.55)

	// C. Social
	add("ValueSimilarity", "Social", 0.70, 0.28, 0.65)
	add("ProfessionalAbility", "Social", 0.55+0.25*t.Conscientiousness, 0.32, 0.50)

	// D. Interaction
	add("Understanding", "Interaction", 0.75, 0.25, 0.80)
	add("EmotionalSafety", "Interaction", 0.75, 0.25, 0.80)
	add("Listening", "Interaction", 0.70, 0.28, 0.70)

	// E. Psychological
	add("PerceivedUnderstanding", "Psychological", 0.75, 0.25, 0.75)
	add("AdmirationPotential", "Psychological", 0.60, 0.30, 0.55)

	weights := DimensionWeights{
		"AestheticAttraction":    {"Appearance": 1.0, "Personality": 0.2, "Social": 0.2, "Interaction": 0.1, "Psychological": 0.1},
		"SexualAttraction":       {"Appearance": 0.9, "Personality": 0.4, "Social": 0.2, "Interaction": 0.5, "Psychological": 0.4},
		"RomanticAttraction":     {"Appearance": 0.5, "Personality": 0.9, "Social": 0.6, "Interaction": 0.8, "Psychological": 0.8},
		"EmotionalAttraction":    {"Appearance": 0.1, "Personality": 0.8, "Social": 0.3, "Interaction": 1.0, "Psychological": 0.9},
		"IntellectualAttraction": {"Appearance": 0.1, "Personality": 0.9, "Social": 0.7, "Interaction": 0.6, "Psychological": 0.7},
		"SensualAttraction":      {"Appearance": 0.8, "Personality": 0.3, "Social": 0.1, "Interaction": 0.7, "Psychological": 0.3},
		"SocialAttraction":       {"Appearance": 0.3, "Personality": 0.7, "Social": 0.9, "Interaction": 0.8, "Psychological": 0.5},
	}

	return &AttractionPreferenceProfile{
		Preferences: prefs,
		Weights:     weights,
	}
}

// NewExperimentalAgent builds one of the 12 predefined test profiles (A..L) for controlled experiments.
func NewExperimentalAgent(code string, cfg config.DrivesConfig) *AgentDriveBundle {
	base := GenerateDriveBundle("exp_"+code, 28, personality.Traits{Openness: 0.6, Conscientiousness: 0.6, Extraversion: 0.5, Agreeableness: 0.6, SelfEsteem: 0.55}, 20261224, cfg, 0.6, 0.3)
	setD := func(name string, v float64) {
		if d, ok := base.Drives.Get(name); ok {
			d.Baseline = v
			d.Current = v
		}
	}
	switch code {
	case "A": // High intimacy, high security, low novelty
		setD("IntimacyNeed", 0.88)
		setD("SecurityNeed", 0.86)
		setD("NoveltySeeking", 0.15)
	case "B": // High libido, low romance, low emotional prerequisite
		setD("Libido", 0.88)
		setD("RomanceNeed", 0.15)
		base.Sexual.EmotionalPrerequisite = 0.12
	case "C": // Low sexual attraction, high romance, high emotional intimacy
		base.Identity.SexualAttraction = AttractionSpectrum{Male: 0.10, Female: 0.10, NonBinary: 0.10, Known: true}
		setD("RomanceNeed", 0.88)
		setD("IntimacyNeed", 0.85)
	case "D": // High autonomy + high intimacy simultaneously
		setD("AutonomyNeed", 0.88)
		setD("IntimacyNeed", 0.88)
	case "E": // High validation, low self-esteem, high rejection sensitivity
		setD("ValidationNeed", 0.90)
		base.Sexual.RejectionSensitivity = 0.88
	case "F": // High exploration, high excitation, high inhibition
		setD("ExplorationNeed", 0.88)
		base.Sexual.SexualExcitationSensitivity = 0.88
		base.Sexual.SexualInhibitionSensitivity = 0.88
	case "G": // High novelty, low exclusivity, high autonomy
		setD("NoveltySeeking", 0.90)
		setD("ExclusivityNeed", 0.15)
		setD("AutonomyNeed", 0.85)
	case "H": // High attachment, high security, high emotional prerequisite
		setD("AttachmentNeed", 0.90)
		setD("SecurityNeed", 0.88)
		base.Sexual.EmotionalPrerequisite = 0.90
	case "I": // Same-gender attraction, high self-acceptance
		base.Identity.GenderIdentity = GenderFemale
		base.Identity.SexualAttraction = AttractionSpectrum{Male: 0.08, Female: 0.88, NonBinary: 0.30, Known: true}
		base.Identity.SelfAcceptance = 0.90
	case "J": // Bi/pan sexual attraction, divergent romantic attraction
		base.Identity.SexualAttraction = AttractionSpectrum{Male: 0.80, Female: 0.82, NonBinary: 0.78, Known: true}
		base.Identity.RomanticAttraction = AttractionSpectrum{Male: 0.18, Female: 0.90, NonBinary: 0.45, Known: true}
	case "K": // Low identity certainty, high exploration
		base.Identity.IdentityCertainty = 0.20
		base.Identity.IdentityExploration = 0.88
	case "L": // High desire, high shame, high inhibition, high tension
		setD("Libido", 0.88)
		base.Sexual.SexualExcitationSensitivity = 0.85
		base.Sexual.SexualInhibitionSensitivity = 0.85
		base.Sexual.SexualShame = 0.85
	}
	return base
}
