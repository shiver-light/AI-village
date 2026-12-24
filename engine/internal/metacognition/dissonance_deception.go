package metacognition

import (
	"fmt"
	"math"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/drives"
)

type DissonanceRecord struct {
	DissonanceID       string  `json:"dissonance_id"`
	SourceA            string  `json:"source_a"`
	SourceB            string  `json:"source_b"`
	TargetID           string  `json:"target_id,omitempty"`
	Inconsistency      float64 `json:"inconsistency"`
	PersonalImportance float64 `json:"personal_importance"`
	Awareness          float64 `json:"awareness"`
	EmotionalCost      float64 `json:"emotional_cost"`
	ResolutionStrategy string  `json:"resolution_strategy,omitempty"`
	ResolutionProgress float64 `json:"resolution_progress"`
	CreatedAt          int64   `json:"created_at"`
	LastUpdatedAt      int64   `json:"last_updated_at"`
}

type EpistemicState string

const (
	EpistemicLackOfAwareness     EpistemicState = "LackOfAwareness"
	EpistemicUncertainty         EpistemicState = "Uncertainty"
	EpistemicMisinterpretation   EpistemicState = "Misinterpretation"
	EpistemicMotivatedAvoidance  EpistemicState = "MotivatedAvoidance"
	EpistemicSelfDeception       EpistemicState = "SelfDeception"
	EpistemicConsciousConceal    EpistemicState = "ConsciousConcealment"
	EpistemicDeliberateDeception EpistemicState = "DeliberateDeception"
)

type SelfDeceptionRecord struct {
	TargetID                   string         `json:"target_id"`
	PsychologicalDomain        string         `json:"psychological_domain"`
	State                      EpistemicState `json:"state"`
	PreferredInterpretation    string         `json:"preferred_interpretation"`
	AlternativeInterpretations []string       `json:"alternative_interpretations,omitempty"`
	AvoidedEvidenceCount       int            `json:"avoided_evidence_count"`
	MaintenanceCost            float64        `json:"maintenance_cost"`
	Stability                  float64        `json:"stability"`
	ThreatLevel                float64        `json:"threat_level"`
	ContradictionCount         int            `json:"contradiction_count"`
	CreatedAt                  int64          `json:"created_at"`
	LastUpdatedAt              int64          `json:"last_updated_at"`
}

type ThoughtSuppressionRecord struct {
	TargetID            string  `json:"target_id"`
	ThoughtTopic        string  `json:"thought_topic"`
	SuppressionStrength float64 `json:"suppression_strength"`
	SuppressionEffort   float64 `json:"suppression_effort"`
	TriggerSensitivity  float64 `json:"trigger_sensitivity"`
	MonitoringIntensity float64 `json:"monitoring_intensity"`
	CurrentCogLoad      float64 `json:"current_cognitive_load"`
	SuppressionDuration int64   `json:"suppression_duration"`
	ReboundPotential    float64 `json:"rebound_potential"`
	ReboundTriggered    bool    `json:"rebound_triggered"`
	LastActivatedAt     int64   `json:"last_activated_at"`
}

type RuminationRecord struct {
	TargetID           string          `json:"target_id"`
	Topic              string          `json:"topic"`
	TriggerEventID     string          `json:"trigger_event_id"`
	IsReflection       bool            `json:"is_reflection"` // true=evidence-seeking reflection, false=repetitive rumination
	Intensity          float64         `json:"intensity"`
	RepetitionCount    int             `json:"repetition_count"`
	EmotionalCost      float64         `json:"emotional_cost"`
	Uncertainty        float64         `json:"uncertainty"`
	ResolutionProgress float64         `json:"resolution_progress"`
	RecalledEventIDs   map[string]bool `json:"-"` // Prevents same event recall from inflating fact count
	LastRecalledAt     int64           `json:"last_recalled_at"`
}

type AmbivalenceState struct {
	TargetID               string  `json:"target_id"`
	PositiveIntensity      float64 `json:"positive_intensity"`
	NegativeIntensity      float64 `json:"negative_intensity"`
	SimultaneousActivation float64 `json:"simultaneous_activation"`
	ConflictIntensity      float64 `json:"conflict_intensity"`
	SubjectiveConfusion    float64 `json:"subjective_confusion"`
	EmotionalComplexity    float64 `json:"emotional_complexity"`
}

func ComputeAmbivalence(targetID string, pos, neg, awareness float64) AmbivalenceState {
	pos = drives.Clamp01(pos)
	neg = drives.Clamp01(neg)
	sim := math.Min(pos, neg)
	return AmbivalenceState{
		TargetID:               targetID,
		PositiveIntensity:      pos,
		NegativeIntensity:      neg,
		SimultaneousActivation: sim,
		ConflictIntensity:      drives.Clamp01(sim * 1.25),
		SubjectiveConfusion:    drives.Clamp01(sim * (1.1 - 0.5*awareness)),
		EmotionalComplexity:    drives.Clamp01((pos + neg) * 0.5 * (0.4 + 0.6*sim)),
	}
}

// EvaluateDissonance checks inconsistency between latent/behaved reality and self-image/values,
// modulated by Awareness and NeedForConsistency.
func EvaluateDissonance(
	sourceA, sourceB, targetID string,
	inconsistency, personalImp, awareness float64,
	meta MetacognitiveProfile,
	stress float64,
	now int64,
) (*DissonanceRecord, bool) {
	inconsistency = drives.Clamp01(inconsistency)
	personalImp = drives.Clamp01(personalImp)
	awareness = drives.Clamp01(awareness)
	cost := drives.Clamp01(inconsistency * personalImp * awareness * meta.NeedForConsistency)
	if cost < 0.12 {
		return nil, false
	}

	strategy := "AcceptContradiction"
	if meta.DefensiveTendency > 0.55 && meta.CognitiveFlexibility < 0.50 {
		strategy = "Rationalize"
	} else if stress > 0.60 && meta.ThoughtSuppressionTendency > 0.50 {
		strategy = "AvoidReflection"
	} else if meta.RealityTesting > 0.65 && meta.CognitiveFlexibility > 0.55 {
		strategy = "ReviseSelfConcept"
	} else if meta.ReflectionTendency > 0.55 {
		strategy = "SeekAdditionalEvidence"
	}

	return &DissonanceRecord{
		DissonanceID:       fmt.Sprintf("dis_%s_%s_%d", sourceA, targetID, now),
		SourceA:            sourceA,
		SourceB:            sourceB,
		TargetID:           targetID,
		Inconsistency:      inconsistency,
		PersonalImportance: personalImp,
		Awareness:          awareness,
		EmotionalCost:      cost,
		ResolutionStrategy: strategy,
		CreatedAt:          now,
		LastUpdatedAt:      now,
	}, true
}

// EvaluateEpistemicState classifies Layer 1..3 discrepancy into LackOfAwareness, Uncertainty,
// Misinterpretation, MotivatedAvoidance, or SelfDeception—never labeling ignorance as deception.
func EvaluateEpistemicState(
	rep *PsychologicalRepresentation,
	meta MetacognitiveProfile,
	threatLevel float64,
	counterEvidenceStrength float64,
	cfg config.MetacognitionConfig,
	now int64,
) *SelfDeceptionRecord {
	if rep == nil || rep.Latent == nil {
		return nil
	}
	if rep.Perceived == nil || rep.Perceived.DetectionConfidence < 0.30 {
		return &SelfDeceptionRecord{
			TargetID:            rep.Latent.TargetID,
			PsychologicalDomain: rep.Latent.TrueSourceType,
			State:               EpistemicLackOfAwareness,
			LastUpdatedAt:       now,
		}
	}
	if rep.Interpreted == nil || rep.Interpreted.IsUncertain || rep.Interpreted.PrimaryHypothesis == "Unknown" {
		return &SelfDeceptionRecord{
			TargetID:            rep.Latent.TargetID,
			PsychologicalDomain: rep.Latent.TrueSourceType,
			State:               EpistemicUncertainty,
			LastUpdatedAt:       now,
		}
	}

	matches := rep.Interpreted.PrimaryHypothesis == rep.Latent.TrueSourceType
	if matches {
		return nil // Accurate self-knowledge
	}

	// Mismatch exists: distinguish honest Misinterpretation vs MotivatedAvoidance vs SelfDeception
	state := EpistemicMisinterpretation
	if cfg.Metacognition.EnableSelfDeception && threatLevel > 0.45 && meta.DefensiveTendency > 0.45 {
		if counterEvidenceStrength > 0.65 && meta.RealityTesting > 0.65 {
			state = EpistemicMotivatedAvoidance
		} else {
			state = EpistemicSelfDeception
		}
	}

	var alts []string
	for _, h := range rep.Interpreted.Hypotheses {
		if h.HypothesisType != rep.Interpreted.PrimaryHypothesis {
			alts = append(alts, h.HypothesisType)
		}
	}

	maintCost := drives.Clamp01(threatLevel*0.4 + counterEvidenceStrength*0.6)
	stability := drives.Clamp01(0.65 - counterEvidenceStrength*0.4*meta.RealityTesting)
	return &SelfDeceptionRecord{
		TargetID:                   rep.Latent.TargetID,
		PsychologicalDomain:        rep.Latent.TrueSourceType,
		State:                      state,
		PreferredInterpretation:    rep.Interpreted.PrimaryHypothesis,
		AlternativeInterpretations: alts,
		MaintenanceCost:            maintCost,
		Stability:                  stability,
		ThreatLevel:                threatLevel,
		CreatedAt:                  now,
		LastUpdatedAt:              now,
	}
}

// StepSuppression updates thought suppression effort and checks conditional rebound under cognitive load.
func StepSuppression(
	rec *ThoughtSuppressionRecord,
	cognitiveLoad float64,
	hasCue bool,
	meta MetacognitiveProfile,
	dtSec float64,
	cfg config.MetacognitionConfig,
	now int64,
) {
	if rec == nil || !cfg.Metacognition.EnableThoughtSuppression || dtSec <= 0 {
		return
	}
	rec.SuppressionDuration += int64(dtSec)
	rec.CurrentCogLoad = cognitiveLoad
	rec.MonitoringIntensity = drives.Clamp01(rec.SuppressionStrength * (0.4 + 0.6*meta.ThoughtSuppressionTendency))
	rec.ReboundPotential = drives.Clamp01(rec.MonitoringIntensity * (0.5 + 0.5*cognitiveLoad))

	loadTh := cfg.Metacognition.Suppression.ReboundLoadThreshold
	if loadTh <= 0 {
		loadTh = 0.55
	}
	if cfg.Metacognition.EnableReboundEffect && (cognitiveLoad >= loadTh || (hasCue && rec.ReboundPotential > 0.45)) && meta.ThoughtSuppressionTendency > 0.40 {
		rec.ReboundTriggered = true
	} else {
		rec.ReboundTriggered = false
	}
	rec.LastActivatedAt = now
}
