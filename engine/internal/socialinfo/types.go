package socialinfo

import (
	"math"

	"between-mountains/engine/internal/personality"
)

func Clamp01(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

type TruthStatus string

const (
	TruthTrue       TruthStatus = "True"
	TruthFalse      TruthStatus = "False"
	TruthUnknown    TruthStatus = "Unknown"
	TruthPartial    TruthStatus = "PartiallySpecified"
	TruthSubjective TruthStatus = "NotObjectivelyVerifiable"
)

// SocialProposition is a structured, non-natural-language fact/claim unit.
// TruthStatus is simulator-only; agents may NEVER read it directly.
type SocialProposition struct {
	PropositionID string      `json:"proposition_id"`
	EventID       string      `json:"event_id,omitempty"`
	SubjectIDs    []string    `json:"subject_ids"`
	Predicate     string      `json:"predicate"` // SharedActivity, RomanticInterest, RelationshipStatus, etc.
	ObjectID      string      `json:"object_id,omitempty"`
	Value         string      `json:"value,omitempty"`
	Context       string      `json:"context,omitempty"`
	Visibility    string      `json:"visibility"` // SimulatorOnly, Private, ParticipantsOnly, Public
	TruthStatus   TruthStatus `json:"truth_status,omitempty"`
	CreatedAt     int64       `json:"created_at"`
}

type SourceType string

const (
	SrcDirectObservation  SourceType = "DirectObservation"
	SrcDirectComm         SourceType = "DirectCommunication"
	SrcWitnessReport      SourceType = "WitnessReport"
	SrcSecondhand         SourceType = "SecondhandInformation"
	SrcRumor              SourceType = "Rumor"
	SrcPublicAnnouncement SourceType = "PublicAnnouncement"
	SrcInference          SourceType = "Inference"
	SrcRecalledMemory     SourceType = "RecalledMemory"
	SrcGroupOpinion       SourceType = "GroupOpinion"
)

type KnowledgeEvidence struct {
	EvidenceID           string     `json:"evidence_id"`
	RecipientID          string     `json:"recipient_id"`
	SourceAgentID        string     `json:"source_agent_id"`
	ObservedContent      string     `json:"observed_content"`
	SourceType           SourceType `json:"source_type"`
	ActualSourceType     SourceType `json:"actual_source_type"` // Simulator record; never overwritten by RememberedSource
	RememberedSourceType SourceType `json:"remembered_source_type"`
	SourceReliability    float64    `json:"source_reliability"`
	PerceivedCredibility float64    `json:"perceived_credibility"`
	Directness           float64    `json:"directness"`
	Direction            float64    `json:"direction"` // +1 supporting, -1 contradicting
	OriginReference      string     `json:"origin_reference"`
	ParentEvidenceIDs    []string   `json:"parent_evidence_ids,omitempty"`
	Timestamp            int64      `json:"timestamp"`
}

// BeliefRecord stores an agent's subjective belief; unknown != false.
type BeliefRecord struct {
	BeliefID              string              `json:"belief_id"`
	OwnerAgentID          string              `json:"owner_agent_id"`
	PropositionID         string              `json:"proposition_id"`
	BelievedPredicate     string              `json:"believed_predicate"`
	BeliefStrength        float64             `json:"belief_strength"` // [0,1] (~0.5 = uncertain/unknown)
	Confidence            float64             `json:"confidence"`      // [0,1]
	Uncertainty           float64             `json:"uncertainty"`
	Familiarity           float64             `json:"familiarity"` // Separate from factual evidence strength
	LogOdds               float64             `json:"log_odds"`
	SupportingCount       int                 `json:"supporting_count"`
	ContradictingCount    int                 `json:"contradicting_count"`
	SeenOrigins           map[string]struct{} `json:"seen_origins,omitempty"`
	Evidence              []KnowledgeEvidence `json:"evidence,omitempty"`
	FirstLearnedAt        int64               `json:"first_learned_at"`
	LastUpdatedAt         int64               `json:"last_updated_at"`
}

type InformationTransmission struct {
	TransmissionID        string   `json:"transmission_id"`
	SenderID              string   `json:"sender_id"`
	RecipientIDs          []string `json:"recipient_ids"`
	PropositionID         string   `json:"proposition_id"`
	CommunicatedPredicate string   `json:"communicated_predicate"`
	ExpressedConfidence   float64  `json:"expressed_confidence"`
	DistortionApplied     string   `json:"distortion_applied,omitempty"` // DetailLoss, InterpretationSubstitution, CertaintyShift
	OriginReference       string   `json:"origin_reference"`
	ParentTransmissionIDs []string `json:"parent_transmission_ids,omitempty"`
	Visibility            string   `json:"visibility"`
	Timestamp             int64    `json:"timestamp"`
}

// SocialIdentityProfile represents context-specific personas sharing one underlying personality.
type PersonaContext string

const (
	PersonaFamily     PersonaContext = "FamilyIdentity"
	PersonaWorkplace  PersonaContext = "WorkplaceIdentity"
	PersonaFriendship PersonaContext = "FriendshipIdentity"
	PersonaRomantic   PersonaContext = "RomanticIdentity"
	PersonaPublic     PersonaContext = "PublicIdentity"
	PersonaPrivate    PersonaContext = "PrivateIdentity"
)

type ContextPersona struct {
	Context                PersonaContext `json:"context"`
	EmotionalOpenness      float64        `json:"emotional_openness"`
	RelationshipDisclosure float64        `json:"relationship_disclosure"`
	Authenticity           float64        `json:"authenticity"`
	MaintenanceCost        float64        `json:"maintenance_cost"`
}

type SocialIdentityProfile struct {
	AgentID  string                            `json:"agent_id"`
	Personas map[PersonaContext]ContextPersona `json:"personas"`
}

func DeriveSocialIdentity(agentID string, t personality.Traits) SocialIdentityProfile {
	return SocialIdentityProfile{
		AgentID: agentID,
		Personas: map[PersonaContext]ContextPersona{
			PersonaPrivate:    {Context: PersonaPrivate, EmotionalOpenness: 0.90, RelationshipDisclosure: 0.90, Authenticity: 0.95, MaintenanceCost: 0.05},
			PersonaRomantic:   {Context: PersonaRomantic, EmotionalOpenness: Clamp01(0.5 + 0.4*t.Empathy), RelationshipDisclosure: 0.85, Authenticity: Clamp01(0.6 + 0.3*t.Honesty), MaintenanceCost: 0.15},
			PersonaFriendship: {Context: PersonaFriendship, EmotionalOpenness: Clamp01(0.4 + 0.4*t.Extraversion), RelationshipDisclosure: 0.65, Authenticity: 0.80, MaintenanceCost: 0.10},
			PersonaWorkplace:  {Context: PersonaWorkplace, EmotionalOpenness: 0.25, RelationshipDisclosure: 0.20, Authenticity: 0.65, MaintenanceCost: 0.30},
			PersonaFamily:     {Context: PersonaFamily, EmotionalOpenness: 0.50, RelationshipDisclosure: 0.45, Authenticity: 0.70, MaintenanceCost: 0.25},
			PersonaPublic:     {Context: PersonaPublic, EmotionalOpenness: 0.20, RelationshipDisclosure: 0.15, Authenticity: 0.55, MaintenanceCost: 0.35},
		},
	}
}

// SecretRecord tracks personal or shared secrets; KnownBy is simulator-only.
type SecretRecord struct {
	SecretID           string   `json:"secret_id"`
	SecretType         string   `json:"secret_type"` // PersonalSecret, SharedSecret, RelationshipSecret, etc.
	OwnerIDs           []string `json:"owner_ids"`
	RelatedPropIDs     []string `json:"related_proposition_ids,omitempty"`
	PrivacyScope       string   `json:"privacy_scope"` // Private, CloseFriends, Public
	KnownBy            []string `json:"known_by"`      // Simulator-only actual index
	PerceivedKnownBy   []string `json:"perceived_known_by,omitempty"`
	SecrecyBurden      float64  `json:"secrecy_burden"`
	ExposureAnxiety    float64  `json:"exposure_anxiety"`
	PrivateSatisfaction float64 `json:"private_satisfaction"`
	CreatedAt          int64    `json:"created_at"`
	Status             string   `json:"status"` // Concealed, PartiallyDisclosed, PubliclyDisclosed
}

func (s *SecretRecord) IsOwner(id string) bool {
	for _, o := range s.OwnerIDs {
		if o == id {
			return true
		}
	}
	return false
}

func (s *SecretRecord) IsKnownBy(id string) bool {
	for _, k := range s.KnownBy {
		if k == id {
			return true
		}
	}
	return false
}

// ObserverReputation holds observer-specific & group-specific reputation (no global shared score).
type ObserverReputation struct {
	ObserverID      string  `json:"observer_id"`
	TargetID        string  `json:"target_id"`
	GroupID         string  `json:"group_id"`
	Honesty         float64 `json:"honesty"`
	Reliability     float64 `json:"reliability"`
	Kindness        float64 `json:"kindness"`
	Competence      float64 `json:"competence"`
	Confidentiality float64 `json:"confidentiality"`
	MoralAlignment  float64 `json:"moral_alignment"`
	UpdatedAt       int64   `json:"updated_at"`
}

// CollectiveBeliefSummary aggregates Layer 5 group beliefs & pluralistic ignorance.
type CollectiveBeliefSummary struct {
	PropositionID              string  `json:"proposition_id"`
	GroupID                    string  `json:"group_id"`
	PrivateSupportRate         float64 `json:"private_support_rate"`
	PublicSupportRate          float64 `json:"public_support_rate"`
	SilenceRate                float64 `json:"silence_rate"`
	UnknownRate                float64 `json:"unknown_rate"`
	AverageConfidence          float64 `json:"average_confidence"`
	PluralisticIgnoranceActive bool    `json:"pluralistic_ignorance_active"`
}

// RealityComparison exposes the 5-layer view for simulator debugging ONLY.
type RealityComparison struct {
	Proposition    *SocialProposition       `json:"layer1_objective"`
	Beliefs        map[string]*BeliefRecord `json:"layer3_beliefs"`
	Transmissions  []InformationTransmission `json:"layer4_transmissions"`
	Collective     *CollectiveBeliefSummary `json:"layer5_collective"`
}
