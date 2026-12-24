package attraction

import (
	"math"

	"between-mountains/engine/internal/drives"
)

type PerceivedTraitEstimate struct {
	EstimatedValue float64 `json:"estimated_value"`
	Confidence     float64 `json:"confidence"`
	EvidenceCount  int     `json:"evidence_count"`
	Source         string  `json:"source"` // direct_observation, dialogue, shared_experience, reputation, halo, idealization
	LastUpdatedAt  int64   `json:"last_updated_at"`
	Uncertainty    float64 `json:"uncertainty"`
}

// PerceivedAgentProfile holds strictly subjective observer beliefs about a target.
// It NEVER reads target's hidden personality, orientation, or internal desires.
type PerceivedAgentProfile struct {
	ObserverID      string                             `json:"observer_id"`
	TargetID        string                             `json:"target_id"`
	ObservedGender  drives.GenderIdentity              `json:"observed_gender"`
	TargetAgeKnown  bool                               `json:"target_age_known"`
	TargetIsAdult   bool                               `json:"target_is_adult"`
	PerceivedTraits map[string]*PerceivedTraitEstimate `json:"perceived_traits"`
	InferredTraits  map[string]float64                 `json:"inferred_traits"`
	IdealizedTraits map[string]float64                 `json:"idealized_traits"`
	SeenEventIDs    map[string]bool                    `json:"seen_event_ids,omitempty"`
}

func NewPerceivedAgentProfile(observerID, targetID string, gender drives.GenderIdentity, ageKnown, isAdult bool) *PerceivedAgentProfile {
	return &PerceivedAgentProfile{
		ObserverID:      observerID,
		TargetID:        targetID,
		ObservedGender:  gender,
		TargetAgeKnown:  ageKnown,
		TargetIsAdult:   isAdult,
		PerceivedTraits: make(map[string]*PerceivedTraitEstimate),
		InferredTraits:  make(map[string]float64),
		IdealizedTraits: make(map[string]float64),
		SeenEventIDs:    make(map[string]bool),
	}
}

// ObserveTrait updates PerceivedTraits from an observable signal, deduplicated by eventID+attr
// so the same event is never counted multiple times across channels.
func (p *PerceivedAgentProfile) ObserveTrait(eventID, attr string, observedVal, reliability float64, source string, now int64) bool {
	if p == nil || attr == "" || math.IsNaN(observedVal) || math.IsInf(observedVal, 0) {
		return false
	}
	if eventID != "" {
		if p.SeenEventIDs == nil {
			p.SeenEventIDs = make(map[string]bool)
		}
		k := eventID + "|" + attr
		if p.SeenEventIDs[k] {
			return false
		}
		p.SeenEventIDs[k] = true
		if len(p.SeenEventIDs) > 200 {
			p.SeenEventIDs = make(map[string]bool)
		}
	}

	observedVal = drives.Clamp01(observedVal)
	reliability = drives.Clamp01(reliability)
	est, ok := p.PerceivedTraits[attr]
	if !ok {
		p.PerceivedTraits[attr] = &PerceivedTraitEstimate{
			EstimatedValue: observedVal,
			Confidence:     drives.Clamp01(0.25 + 0.45*reliability),
			EvidenceCount:  1,
			Source:         source,
			LastUpdatedAt:  now,
			Uncertainty:    drives.Clamp01(0.75 - 0.45*reliability),
		}
		return true
	}

	// Incremental Bayesian-like update: subsequent evidence refines initial impression
	lr := drives.Clamp01(0.25*reliability + 0.15/float64(est.EvidenceCount+1))
	est.EstimatedValue = drives.Clamp01(est.EstimatedValue*(1.0-lr) + observedVal*lr)
	est.EvidenceCount++
	est.Confidence = drives.Clamp01(est.Confidence + (1.0-est.Confidence)*0.22*reliability)
	est.Uncertainty = drives.Clamp01(1.0 - est.Confidence)
	est.Source = source
	est.LastUpdatedAt = now
	return true
}

// EffectivePerceivedTraits builds PerceivedTargetTraits for Preference matching,
// combining confirmed PerceivedTraits with bounded Halo & Idealization ONLY on uncertain/missing traits.
func (p *PerceivedAgentProfile) EffectivePerceivedTraits(
	prefs *drives.AttractionPreferenceProfile,
	haloBoost float64,
	idealizationStrength float64,
	enableHalo bool,
	enableIdealization bool,
) drives.PerceivedTargetTraits {
	out := drives.PerceivedTargetTraits{
		Numeric: make(map[string]float64, len(p.PerceivedTraits)+4),
		Tags:    make(map[string]string),
	}
	for attr, est := range p.PerceivedTraits {
		out.Numeric[attr] = est.EstimatedValue
	}

	if prefs == nil {
		return out
	}

	// Halo & Idealization only fill/nudge traits that lack high-confidence direct evidence
	for attr, pref := range prefs.Preferences {
		if est, ok := p.PerceivedTraits[attr]; ok && est.Confidence >= 0.70 {
			continue // Never override well-confirmed direct evidence
		}
		baseVal, hasBase := out.Numeric[attr]
		if enableIdealization && idealizationStrength > 0.05 {
			if !hasBase {
				// Imagine unconfirmed trait closer to ideal
				idealized := drives.Clamp01(0.5 + (pref.Ideal-0.5)*idealizationStrength)
				p.IdealizedTraits[attr] = idealized
				out.Numeric[attr] = idealized
			} else {
				est := p.PerceivedTraits[attr]
				blend := idealizationStrength * (1.0 - est.Confidence) * 0.5
				idealized := drives.Clamp01(baseVal*(1.0-blend) + pref.Ideal*blend)
				p.IdealizedTraits[attr] = idealized
				out.Numeric[attr] = idealized
			}
		} else if enableHalo && haloBoost > 0.02 && !hasBase {
			inferred := drives.Clamp01(0.55 + haloBoost)
			p.InferredTraits[attr] = inferred
			out.Numeric[attr] = inferred
		}
	}
	return out
}

// AverageUncertainty returns mean uncertainty across known traits (1.0 if none observed yet).
func (p *PerceivedAgentProfile) AverageUncertainty() float64 {
	if p == nil || len(p.PerceivedTraits) == 0 {
		return 1.0
	}
	sum := 0.0
	for _, est := range p.PerceivedTraits {
		sum += est.Uncertainty
	}
	return drives.Clamp01(sum / float64(len(p.PerceivedTraits)))
}
