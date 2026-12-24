package drives

import (
	"math"
)

type MatchMode string

const (
	MatchContinuous  MatchMode = "Continuous"
	MatchCategorical MatchMode = "Categorical"
	MatchTagSet      MatchMode = "TagSet"
	MatchRange       MatchMode = "Range"
	MatchSimilarity  MatchMode = "Similarity"
)

var AttractionDimensions = []string{
	"AestheticAttraction",
	"SexualAttraction",
	"RomanticAttraction",
	"EmotionalAttraction",
	"IntellectualAttraction",
	"SensualAttraction",
	"SocialAttraction",
}

type Preference struct {
	Attribute     string    `json:"attribute"`
	Category      string    `json:"category"` // Appearance, Personality, Social, Interaction, Psychological
	Mode          MatchMode `json:"mode"`
	Ideal         float64   `json:"ideal"`
	IdealTag      string    `json:"ideal_tag,omitempty"`
	Tolerance     float64   `json:"tolerance"`
	Importance    float64   `json:"importance"`
	Plasticity    float64   `json:"plasticity"`
	Confidence    float64   `json:"confidence"`
	Source        string    `json:"source"`
	LastUpdatedAt int64     `json:"last_updated_at"`
}

// DimensionWeights maps each of the 7 attraction dimensions to category weights.
type DimensionWeights map[string]map[string]float64

type AttractionPreferenceProfile struct {
	Preferences map[string]*Preference `json:"preferences"`
	Weights     DimensionWeights       `json:"weights"`
}

type PerceivedTargetTraits struct {
	Numeric map[string]float64 `json:"numeric"`
	Tags    map[string]string  `json:"tags,omitempty"`
}

type PreferenceMatchResult struct {
	Score      float64 `json:"score"`
	Confidence float64 `json:"confidence"`
	KnownCount int     `json:"known_count"`
}

// MatchContinuousValue computes Gaussian match exp(-(x - ideal)^2 / (2 * tolerance^2)),
// safely handling tolerance <= 0 and NaN/Inf.
func MatchContinuousValue(x, ideal, tolerance float64) float64 {
	if math.IsNaN(x) || math.IsInf(x, 0) {
		return 0
	}
	if tolerance <= 0.0001 {
		if math.Abs(x-ideal) < 0.02 {
			return 1.0
		}
		return 0.0
	}
	diff := x - ideal
	return Clamp01(math.Exp(-(diff * diff) / (2.0 * tolerance * tolerance)))
}

// EvaluatePreference computes match score strictly from observer-perceived traits
// (never reading hidden traits) and dimension-specific category weights.
// Missing attributes are skipped rather than treated as 0.
func EvaluatePreference(
	profile *AttractionPreferenceProfile,
	perceived PerceivedTargetTraits,
	attractionDim string,
) PreferenceMatchResult {
	if profile == nil || len(profile.Preferences) == 0 {
		return PreferenceMatchResult{Score: 0.5, Confidence: 0, KnownCount: 0}
	}
	catWeights := profile.Weights[attractionDim]
	var weightedSum, weightTotal, confSum float64
	knownCount := 0

	for attr, pref := range profile.Preferences {
		if pref.Importance <= 0 {
			continue
		}
		catW := 1.0
		if catWeights != nil {
			if w, ok := catWeights[pref.Category]; ok {
				catW = w
			}
		}
		if catW <= 0 {
			continue
		}

		var m float64
		matched := false
		if pref.Mode == MatchCategorical {
			if tag, ok := perceived.Tags[attr]; ok && tag != "" {
				matched = true
				if tag == pref.IdealTag {
					m = 1.0
				} else {
					m = 0.25
				}
			}
		} else {
			if val, ok := perceived.Numeric[attr]; ok && !math.IsNaN(val) && !math.IsInf(val, 0) {
				matched = true
				m = MatchContinuousValue(val, pref.Ideal, pref.Tolerance)
			}
		}
		if !matched {
			continue
		}
		w := pref.Importance * catW
		weightedSum += w * m
		weightTotal += w
		confSum += pref.Confidence
		knownCount++
	}

	if weightTotal <= 0 || knownCount == 0 {
		return PreferenceMatchResult{Score: 0.5, Confidence: 0, KnownCount: 0}
	}
	return PreferenceMatchResult{
		Score:      Clamp01(weightedSum / weightTotal),
		Confidence: Clamp01(confSum / float64(knownCount)),
		KnownCount: knownCount,
	}
}
