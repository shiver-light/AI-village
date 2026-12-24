package experience

import (
	"math"

	"between-mountains/engine/internal/drives"
)

type PreferenceEstimate struct {
	AttributeID      string   `json:"attribute_id"`
	PreferredValue   float64  `json:"preferred_value"`
	Tolerance        float64  `json:"tolerance"`
	Importance       float64  `json:"importance"`
	Confidence       float64  `json:"confidence"`
	EvidenceCount    int      `json:"evidence_count"`
	PositiveEvidence float64  `json:"positive_evidence"`
	NegativeEvidence float64  `json:"negative_evidence"`
	Variance         float64  `json:"variance"`
	Plasticity       float64  `json:"plasticity"`
	Context          string   `json:"context,omitempty"`
	LastUpdatedAt    int64    `json:"last_updated_at"`
	EvidenceRefs     []string `json:"evidence_refs,omitempty"`
}

// PreferenceRepresentation maintains 5 distinct preference layers + Baseline reference.
type PreferenceRepresentation struct {
	Baseline    map[string]*PreferenceEstimate `json:"baseline"`
	Declared    map[string]*PreferenceEstimate `json:"declared"`
	Perceived   map[string]*PreferenceEstimate `json:"perceived"`
	Revealed    map[string]*PreferenceEstimate `json:"revealed"`
	Experienced map[string]*PreferenceEstimate `json:"experienced"`
	Idealized   map[string]*PreferenceEstimate `json:"idealized"`
}

func NewPreferenceRepresentation(base *drives.AttractionPreferenceProfile) *PreferenceRepresentation {
	pr := &PreferenceRepresentation{
		Baseline:    make(map[string]*PreferenceEstimate),
		Declared:    make(map[string]*PreferenceEstimate),
		Perceived:   make(map[string]*PreferenceEstimate),
		Revealed:    make(map[string]*PreferenceEstimate),
		Experienced: make(map[string]*PreferenceEstimate),
		Idealized:   make(map[string]*PreferenceEstimate),
	}
	if base == nil {
		return pr
	}
	for attr, p := range base.Preferences {
		mk := func(conf, plast float64) *PreferenceEstimate {
			return &PreferenceEstimate{
				AttributeID:    attr,
				PreferredValue: p.Ideal,
				Tolerance:      p.Tolerance,
				Importance:     p.Importance,
				Confidence:     conf,
				Plasticity:     plast,
			}
		}
		pr.Baseline[attr] = mk(p.Confidence, 0.0)
		pr.Declared[attr] = mk(p.Confidence*0.8, p.Plasticity)
		pr.Perceived[attr] = mk(p.Confidence*0.85, p.Plasticity)
		pr.Revealed[attr] = &PreferenceEstimate{AttributeID: attr, PreferredValue: 0.5, Tolerance: p.Tolerance, Importance: p.Importance, Confidence: 0.0, Plasticity: p.Plasticity}
		pr.Experienced[attr] = &PreferenceEstimate{AttributeID: attr, PreferredValue: 0.5, Tolerance: p.Tolerance, Importance: p.Importance, Confidence: 0.0, Plasticity: p.Plasticity}
		pr.Idealized[attr] = mk(p.Confidence*0.75, p.Plasticity*0.5)
	}
	return pr
}

type ChoiceRecord struct {
	ChoiceID           string             `json:"choice_id"`
	AgentID            string             `json:"agent_id"`
	Context            string             `json:"context"`
	CandidateCount     int                `json:"candidate_count"`
	AvailableTargets   int                `json:"available_targets"`
	PerceivedFeatures  map[string]float64 `json:"perceived_features"`
	EstimatedCost      float64            `json:"estimated_cost"`
	WasConstrained     bool               `json:"was_constrained"`
	SelectedAction     string             `json:"selected_action"`
	SelectedTarget     string             `json:"selected_target"`
	DecisionConfidence float64            `json:"decision_confidence"`
	Timestamp          int64              `json:"timestamp"`
}

// UpdateRevealedFromChoice updates RevealedPreference ONLY when genuine alternatives existed
// (never treating forced single-option or constrained choices as strong preference evidence).
func UpdateRevealedFromChoice(pr *PreferenceRepresentation, ch ChoiceRecord) {
	if pr == nil || ch.CandidateCount <= 1 || ch.WasConstrained {
		return // Forced or single-option choice cannot be inferred as strong preference
	}
	// Opportunity-adjusted weight: more alternatives = stronger revealed signal
	oppWeight := drives.Clamp01(float64(ch.CandidateCount-1) / 4.0)
	if ch.AvailableTargets > 1 {
		oppWeight = math.Max(oppWeight, drives.Clamp01(float64(ch.AvailableTargets-1)/4.0))
	}

	for attr, val := range ch.PerceivedFeatures {
		est, ok := pr.Revealed[attr]
		if !ok {
			est = &PreferenceEstimate{AttributeID: attr, PreferredValue: 0.5, Tolerance: 0.28, Importance: 0.5, Plasticity: 0.3}
			pr.Revealed[attr] = est
		}
		lr := drives.Clamp01(0.18 * oppWeight * (1.0 - 0.5*est.Confidence))
		est.PreferredValue = drives.Clamp01(est.PreferredValue*(1.0-lr) + val*lr)
		est.EvidenceCount++
		est.Confidence = drives.Clamp01(est.Confidence + 0.08*oppWeight*(1.0-est.Confidence))
		est.LastUpdatedAt = ch.Timestamp
	}
}
