package drives

import "math"

type GenderIdentity string

const (
	GenderMale        GenderIdentity = "Male"
	GenderFemale      GenderIdentity = "Female"
	GenderNonBinary   GenderIdentity = "NonBinary"
	GenderOther       GenderIdentity = "Other"
	GenderUnspecified GenderIdentity = "Unspecified"
)

type GenderExpression struct {
	Masculinity float64 `json:"masculinity"`
	Femininity  float64 `json:"femininity"`
	Androgyny   float64 `json:"androgyny"`
}

// AttractionSpectrum stores independent [0, 1] attraction intensities per gender.
// Values are NEVER forced to sum to 1. Known=false distinguishes unconfigured/unknown from 0 (asexual/aromantic).
type AttractionSpectrum struct {
	Male      float64 `json:"male"`
	Female    float64 `json:"female"`
	NonBinary float64 `json:"non_binary"`
	Known     bool    `json:"known"`
}

type IdentityProfile struct {
	GenderIdentity            GenderIdentity     `json:"gender_identity"`
	IsTransgender             bool               `json:"is_transgender"`
	GenderExpression          GenderExpression   `json:"gender_expression"`
	SexualAttraction          AttractionSpectrum `json:"sexual_attraction"`
	RomanticAttraction        AttractionSpectrum `json:"romantic_attraction"`
	SexualIdentityLabel       string             `json:"sexual_identity_label"`
	RomanticIdentityLabel     string             `json:"romantic_identity_label"`
	SelfPerceivedIdentity     string             `json:"self_perceived_identity"`
	PublicIdentity            string             `json:"public_identity"`
	IdentityCertainty         float64            `json:"identity_certainty"`
	IdentityAwareness         float64            `json:"identity_awareness"`
	SelfAcceptance            float64            `json:"self_acceptance"`
	DisclosureWillingness     float64            `json:"disclosure_willingness"`
	PerceivedSocialAcceptance float64            `json:"perceived_social_acceptance"`
	IdentityConflict          float64            `json:"identity_conflict"`
	IdentityExploration       float64            `json:"identity_exploration"`
}

// UpdateSocialExpression updates identity expression, disclosure willingness, and conflict
// under social environment perception—NEVER altering internal sexual or romantic orientation.
func (id *IdentityProfile) UpdateSocialExpression(perceivedSocialAcceptance float64, coreSelfAcceptance float64) {
	if id == nil {
		return
	}
	id.PerceivedSocialAcceptance = Clamp01(perceivedSocialAcceptance)
	id.SelfAcceptance = Clamp01(0.6*id.SelfAcceptance + 0.4*coreSelfAcceptance)
	id.DisclosureWillingness = Clamp01(0.45*id.SelfAcceptance + 0.35*id.PerceivedSocialAcceptance + 0.20*id.IdentityCertainty)
	id.IdentityConflict = Clamp01((1.0 - id.SelfAcceptance) * (1.0 - id.PerceivedSocialAcceptance) * 0.85)
	if id.DisclosureWillingness >= 0.55 && id.IdentityCertainty >= 0.50 {
		id.PublicIdentity = id.SelfPerceivedIdentity
	} else {
		id.PublicIdentity = "未公开"
	}
}

func (a AttractionSpectrum) MaxIntensity() float64 {
	if !a.Known {
		return -1
	}
	return math.Max(a.Male, math.Max(a.Female, a.NonBinary))
}
