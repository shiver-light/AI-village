package metacognition

import (
	"hash/fnv"
	"math/rand"

	"between-mountains/engine/internal/drives"
	"between-mountains/engine/internal/personality"
)

// MetacognitiveProfile holds 20 normalized [0,1] metacognitive & self-awareness traits.
// Actual ability (SelfAwareness, AttributionAccuracy) is independent of SelfKnowledgeConfidence.
type MetacognitiveProfile struct {
	SelfAwareness              float64 `json:"self_awareness"`
	IntrospectionAbility       float64 `json:"introspection_ability"`
	EmotionalAwareness         float64 `json:"emotional_awareness"`
	EmotionalGranularity       float64 `json:"emotional_granularity"`
	DesireAwareness            float64 `json:"desire_awareness"`
	AttributionAccuracy        float64 `json:"attribution_accuracy"`
	MetacognitiveAccuracy      float64 `json:"metacognitive_accuracy"`
	SelfKnowledgeConfidence    float64 `json:"self_knowledge_confidence"`
	CognitiveFlexibility       float64 `json:"cognitive_flexibility"`
	AmbiguityTolerance         float64 `json:"ambiguity_tolerance"`
	UncertaintyTolerance       float64 `json:"uncertainty_tolerance"`
	RealityTesting             float64 `json:"reality_testing"`
	SelfAcceptance             float64 `json:"self_acceptance"`
	ShameSensitivity           float64 `json:"shame_sensitivity"`
	DefensiveTendency          float64 `json:"defensive_tendency"`
	ReflectionTendency         float64 `json:"reflection_tendency"`
	RuminationTendency         float64 `json:"rumination_tendency"`
	ThoughtSuppressionTendency float64 `json:"thought_suppression_tendency"`
	NeedForConsistency         float64 `json:"need_for_consistency"`
	NeedForPositiveSelfImage   float64 `json:"need_for_positive_self_image"`
}

func NewMetacognitiveProfile(agentID string, t personality.Traits, seed int64, coreSelfAccept, coreEmoAware, coreShameSens float64) MetacognitiveProfile {
	h := fnv.New64a()
	_, _ = h.Write([]byte(agentID + "|meta"))
	rng := rand.New(rand.NewSource(seed ^ int64(h.Sum64())))
	j := func(base float64) float64 {
		return drives.Clamp01(base + (rng.Float64()*2-1)*0.12)
	}
	return MetacognitiveProfile{
		SelfAwareness:              j(0.40 + 0.30*t.Openness + 0.15*t.Independence),
		IntrospectionAbility:       j(0.40 + 0.35*t.Openness),
		EmotionalAwareness:         drives.Clamp01(coreEmoAware),
		EmotionalGranularity:       j(0.45 + 0.30*t.Openness),
		DesireAwareness:            j(0.42 + 0.25*t.Openness - 0.15*t.Neuroticism),
		AttributionAccuracy:        j(0.45 + 0.25*t.Openness - 0.15*t.Neuroticism),
		MetacognitiveAccuracy:      j(0.45 + 0.20*t.Conscientiousness),
		SelfKnowledgeConfidence:    j(0.40 + 0.35*t.SelfEsteem),
		CognitiveFlexibility:       j(0.45 + 0.30*t.Openness - 0.15*t.Neuroticism),
		AmbiguityTolerance:         j(0.40 + 0.35*t.Openness - 0.20*t.Neuroticism),
		UncertaintyTolerance:       j(0.40 + 0.30*t.Openness - 0.25*t.Neuroticism),
		RealityTesting:             j(0.50 + 0.25*t.Conscientiousness - 0.15*t.Neuroticism),
		SelfAcceptance:             drives.Clamp01(coreSelfAccept),
		ShameSensitivity:           drives.Clamp01(coreShameSens),
		DefensiveTendency:          j(0.30 + 0.35*t.Neuroticism + 0.15*(1.0-t.Openness)),
		ReflectionTendency:         j(0.45 + 0.35*t.Openness),
		RuminationTendency:         j(0.30 + 0.45*t.Neuroticism),
		ThoughtSuppressionTendency: j(0.25 + 0.35*t.Neuroticism + 0.15*t.Conscientiousness),
		NeedForConsistency:         j(0.45 + 0.30*t.Conscientiousness),
		NeedForPositiveSelfImage:   j(0.45 + 0.25*t.SelfEsteem + 0.15*t.Ambition),
	}
}

// Layer 1: Simulator-internal Latent State (never directly exposed to Layer 2/3)
type LatentSignal struct {
	SignalID        string  `json:"signal_id"`
	TrueSourceType  string  `json:"true_source_type"` // Simulator-only! e.g. RomanticAttraction, SexualAttraction, Loneliness, ValidationNeed
	TargetID        string  `json:"target_id"`
	RawIntensity    float64 `json:"raw_intensity"`
	EmotionalValence float64 `json:"emotional_valence"`
	Arousal         float64 `json:"arousal"`
	Salience        float64 `json:"salience"`
	Ambiguity       float64 `json:"ambiguity"`
}

// Layer 2: Agent-perceived InternalSignal (notice NO TrueSourceType)
type InternalSignal struct {
	SignalID                 string   `json:"signal_id"`
	TargetID                 string   `json:"target_id"`
	PerceivedIntensity       float64  `json:"perceived_intensity"`
	DetectionConfidence      float64  `json:"detection_confidence"`
	IdentificationConfidence float64  `json:"identification_confidence"`
	EmotionalValence         float64  `json:"emotional_valence"`
	Arousal                  float64  `json:"arousal"`
	Salience                 float64  `json:"salience"`
	Ambiguity                float64  `json:"ambiguity"`
	NoticeCues               []string `json:"notice_cues"`
	EvidenceReferences       []string `json:"evidence_references,omitempty"`
	CreatedAt                int64    `json:"created_at"`
	LastUpdatedAt            int64    `json:"last_updated_at"`
}

// Layer 3: Subjective Interpretation & Attribution Hypotheses
type AttributionHypothesis struct {
	HypothesisType           string  `json:"hypothesis_type"` // RomanticAttraction, SexualAttraction, CompanionshipNeed, ValidationNeed, IntellectualAdmiration, Rivalry, Guilt, Unknown
	TargetID                 string  `json:"target_id"`
	PriorBelief              float64 `json:"prior_belief"`
	SupportingEvidence       float64 `json:"supporting_evidence"`
	ContradictingEvidence    float64 `json:"contradicting_evidence"`
	EmotionalCompatibility   float64 `json:"emotional_compatibility"`
	ContextCompatibility     float64 `json:"context_compatibility"`
	SelfConceptCompatibility float64 `json:"self_concept_compatibility"`
	MotivationalBias         float64 `json:"motivational_bias"`
	Confidence               float64 `json:"confidence"`
	LastUpdatedAt            int64   `json:"last_updated_at"`
}

type InterpretedState struct {
	SignalID          string                  `json:"signal_id"`
	TargetID          string                  `json:"target_id"`
	PrimaryHypothesis string                  `json:"primary_hypothesis"`
	Hypotheses        []AttributionHypothesis `json:"hypotheses"`
	CoexistingMotives []string                `json:"coexisting_motives"`
	IsUncertain       bool                    `json:"is_uncertain"`
	UpdatedAt         int64                   `json:"updated_at"`
}

// Layer 4: Context- and Audience-bound Expressed State
type ExpressionOutput struct {
	SpeakerID          string  `json:"speaker_id"`
	AudienceID         string  `json:"audience_id"`
	AudienceGroup      string  `json:"audience_group"` // self, close_friend, target, public, stranger
	ExpressionIntent   string  `json:"expression_intent"` // HonestDisclosure, PartialDisclosure, PrivacyProtection, UncertaintyExpression, TopicAvoidance, Concealment, DeliberateDeception
	DisclosureLevel    float64 `json:"disclosure_level"`
	ExpressedBelief    string  `json:"expressed_belief"`
	ExpressedEmotion   string  `json:"expressed_emotion"`
	OmittedInformation string  `json:"omitted_information,omitempty"`
	Confidence         float64 `json:"confidence"`
	SubjectivelyHonest bool    `json:"subjectively_honest"`
	Timestamp          int64   `json:"timestamp"`
}

type PsychologicalRepresentation struct {
	Key         string                      `json:"key"` // targetID
	Latent      *LatentSignal               `json:"latent"`
	Perceived   *InternalSignal             `json:"perceived"`
	Interpreted *InterpretedState           `json:"interpreted"`
	Expressed   map[string]ExpressionOutput `json:"expressed"`
}
