package relcognition

import "math"

// Clamp01 clamps a float64 to [0, 1], treating NaN/Inf safely as 0.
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

// NormalizePair returns canonical unordered pair IDs (agentA <= agentB).
func NormalizePair(a, b string) (string, string) {
	if a <= b {
		return a, b
	}
	return b, a
}

// PairKey returns a stable unordered key for a pair of agents.
func PairKey(a, b string) string {
	x, y := NormalizePair(a, b)
	return x + "|" + y
}

// StructuralType describes structural/institutional relationship roles.
type StructuralType string

const (
	StructuralStranger        StructuralType = "Stranger"
	StructuralAcquaintance    StructuralType = "Acquaintance"
	StructuralNeighbor        StructuralType = "Neighbor"
	StructuralClassmate       StructuralType = "Classmate"
	StructuralColleague       StructuralType = "Colleague"
	StructuralTeammate        StructuralType = "Teammate"
	StructuralRoommate        StructuralType = "Roommate"
	StructuralFamily          StructuralType = "Family"
	StructuralMentor          StructuralType = "Mentor"
	StructuralStudent         StructuralType = "Student"
	StructuralBusinessPartner StructuralType = "BusinessPartner"
	StructuralOther           StructuralType = "Other"
)

// SocialType describes non-romantic social relationship classifications.
type SocialType string

const (
	SocialStranger     SocialType = "Stranger"
	SocialAcquaintance SocialType = "Acquaintance"
	SocialCasualFriend SocialType = "CasualFriend"
	SocialFriend       SocialType = "Friend"
	SocialCloseFriend  SocialType = "CloseFriend"
	SocialBestFriend   SocialType = "BestFriend"
	SocialConfidant    SocialType = "Confidant"
	SocialCompanion    SocialType = "Companion"
	SocialRival        SocialType = "Rival"
	SocialCompetitor   SocialType = "Competitor"
	SocialEnemy        SocialType = "Enemy"
	SocialEstranged    SocialType = "Estranged"
)

// RomanticType describes romantic perception or confirmed status.
type RomanticType string

const (
	RomanticNone                RomanticType = "None"
	RomanticInterested          RomanticType = "Interested"
	RomanticCrush               RomanticType = "Crush"
	RomanticUnrequitedInterest  RomanticType = "UnrequitedInterest"
	RomanticMutualInterestBelief RomanticType = "MutualInterestBelief"
	RomanticAmbiguous           RomanticType = "AmbiguousRomance"
	RomanticDating              RomanticType = "Dating"
	RomanticPartner             RomanticType = "RomanticPartner"
	RomanticLongTermPartner     RomanticType = "LongTermPartner"
	RomanticEngaged             RomanticType = "Engaged"
	RomanticMarried             RomanticType = "Married"
	RomanticFormerPartner       RomanticType = "FormerPartner"
	RomanticUnresolved          RomanticType = "Unresolved"
)

// IntimacyType describes intimacy relationship classifications (adults only).
type IntimacyType string

const (
	IntimacyEmotional       IntimacyType = "EmotionalIntimacy"
	IntimacyPhysical        IntimacyType = "PhysicalAffection"
	IntimacySexual          IntimacyType = "SexualRelationship"
	IntimacyNonRomantic     IntimacyType = "NonRomanticIntimacy"
	IntimacyFWB             IntimacyType = "FriendsWithBenefits"
	IntimacyPlatonicPartner IntimacyType = "PlatonicPartnership"
)

// HistoricalType preserves past relationship identities alongside current ones.
type HistoricalType string

const (
	HistFormerFriend    HistoricalType = "FormerFriend"
	HistFormerPartner   HistoricalType = "FormerPartner"
	HistFormerSpouse    HistoricalType = "FormerSpouse"
	HistFormerColleague HistoricalType = "FormerColleague"
	HistFormerRoommate  HistoricalType = "FormerRoommate"
	HistFormerMentor    HistoricalType = "FormerMentor"
)

// RelationshipIdentity holds non-mutually-exclusive multi-layer relationship identities.
type RelationshipIdentity struct {
	Structural []StructuralType `json:"structural,omitempty"`
	Social     []SocialType     `json:"social,omitempty"`
	Romantic   []RomanticType   `json:"romantic,omitempty"`
	Intimacy   []IntimacyType   `json:"intimacy,omitempty"`
	Historical []HistoricalType `json:"historical,omitempty"`
}

func (id *RelationshipIdentity) AddStructural(t StructuralType) {
	for _, x := range id.Structural {
		if x == t {
			return
		}
	}
	id.Structural = append(id.Structural, t)
}

func (id *RelationshipIdentity) AddSocial(t SocialType) {
	for _, x := range id.Social {
		if x == t {
			return
		}
	}
	id.Social = append(id.Social, t)
}

func (id *RelationshipIdentity) AddRomantic(t RomanticType) {
	for _, x := range id.Romantic {
		if x == t {
			return
		}
	}
	id.Romantic = append(id.Romantic, t)
}

func (id *RelationshipIdentity) AddHistorical(t HistoricalType) {
	for _, x := range id.Historical {
		if x == t {
			return
		}
	}
	id.Historical = append(id.Historical, t)
}

func (id *RelationshipIdentity) HasSocial(t SocialType) bool {
	for _, x := range id.Social {
		if x == t {
			return true
		}
	}
	return false
}

func (id *RelationshipIdentity) HasRomantic(t RomanticType) bool {
	for _, x := range id.Romantic {
		if x == t {
			return true
		}
	}
	return false
}

func (id *RelationshipIdentity) HasHistorical(t HistoricalType) bool {
	for _, x := range id.Historical {
		if x == t {
			return true
		}
	}
	return false
}

// AttractionSnapshot is a read-only adapter view referencing Phase 3.5B-2 attraction.AttractionState.
// It is never stored as a separate mutable truth.
type AttractionSnapshot struct {
	Aesthetic    float64 `json:"aesthetic"`
	Sexual       float64 `json:"sexual"`
	Romantic     float64 `json:"romantic"`
	Emotional    float64 `json:"emotional"`
	Intellectual float64 `json:"intellectual"`
	Sensual      float64 `json:"sensual"`
	Social       float64 `json:"social"`
}

// DirectionalDimensions holds normalized [0,1] extension dimensions for A->B beyond Phase 3's
// Affection/Trust/Respect/Familiarity/Interest. Positive and negative dimensions coexist independently.
type DirectionalDimensions struct {
	// Affective
	EmotionalCloseness  float64 `json:"emotional_closeness"`
	Attachment          float64 `json:"attachment"`
	Compassion          float64 `json:"compassion"`
	EmotionalSafety     float64 `json:"emotional_safety"`
	EmotionalDependence float64 `json:"emotional_dependence"`
	Gratitude           float64 `json:"gratitude"`

	// Multi-faceted Trust
	GeneralTrust         float64 `json:"general_trust"`
	HonestyTrust         float64 `json:"honesty_trust"`
	ReliabilityTrust     float64 `json:"reliability_trust"`
	EmotionalTrust       float64 `json:"emotional_trust"`
	ConfidentialityTrust float64 `json:"confidentiality_trust"`
	BenevolenceTrust     float64 `json:"benevolence_trust"`
	Predictability       float64 `json:"predictability"`
	PerceivedResponsiveness float64 `json:"perceived_responsiveness"`

	// Investment & Commitment
	Commitment             float64 `json:"commitment"`
	TimeInvestment         float64 `json:"time_investment"`
	EmotionalInvestment    float64 `json:"emotional_investment"`
	ResourceInvestment     float64 `json:"resource_investment"`
	SharedHistory          float64 `json:"shared_history"`
	PerceivedIrreplaceability float64 `json:"perceived_irreplaceability"`
	WillingnessToMaintain  float64 `json:"willingness_to_maintain"`
	WillingnessToSacrifice float64 `json:"willingness_to_sacrifice"`

	// Negative / Cost Dimensions (coexist independently with positive dimensions)
	Resentment          float64 `json:"resentment"`
	Disappointment      float64 `json:"disappointment"`
	Distrust            float64 `json:"distrust"`
	Grievance           float64 `json:"grievance"`
	PerceivedUnfairness float64 `json:"perceived_unfairness"`
	EmotionalExhaustion float64 `json:"emotional_exhaustion"`
	Avoidance           float64 `json:"avoidance"`

	// Autonomy & Dependency
	Dependency         float64 `json:"dependency"`
	AutonomyComfort    float64 `json:"autonomy_comfort"`
	SeparationAnxiety  float64 `json:"separation_anxiety"`
	FearOfAbandonment  float64 `json:"fear_of_abandonment"`
	NeedForReassurance float64 `json:"need_for_reassurance"`
	PersonalSpaceNeed  float64 `json:"personal_space_need"`
	PerceivedFreedom   float64 `json:"perceived_freedom"`
}

func DefaultDirectionalDimensions() DirectionalDimensions {
	return DirectionalDimensions{
		GeneralTrust:         0.5,
		HonestyTrust:         0.5,
		ReliabilityTrust:     0.5,
		EmotionalTrust:       0.35,
		ConfidentialityTrust: 0.35,
		BenevolenceTrust:     0.5,
		Predictability:       0.2,
		EmotionalSafety:      0.5,
		AutonomyComfort:      0.6,
		PersonalSpaceNeed:    0.5,
		PerceivedFreedom:     0.7,
	}
}

func (d *DirectionalDimensions) ClampAll() {
	d.EmotionalCloseness = Clamp01(d.EmotionalCloseness)
	d.Attachment = Clamp01(d.Attachment)
	d.Compassion = Clamp01(d.Compassion)
	d.EmotionalSafety = Clamp01(d.EmotionalSafety)
	d.EmotionalDependence = Clamp01(d.EmotionalDependence)
	d.Gratitude = Clamp01(d.Gratitude)
	d.GeneralTrust = Clamp01(d.GeneralTrust)
	d.HonestyTrust = Clamp01(d.HonestyTrust)
	d.ReliabilityTrust = Clamp01(d.ReliabilityTrust)
	d.EmotionalTrust = Clamp01(d.EmotionalTrust)
	d.ConfidentialityTrust = Clamp01(d.ConfidentialityTrust)
	d.BenevolenceTrust = Clamp01(d.BenevolenceTrust)
	d.Predictability = Clamp01(d.Predictability)
	d.PerceivedResponsiveness = Clamp01(d.PerceivedResponsiveness)
	d.Commitment = Clamp01(d.Commitment)
	d.TimeInvestment = Clamp01(d.TimeInvestment)
	d.EmotionalInvestment = Clamp01(d.EmotionalInvestment)
	d.ResourceInvestment = Clamp01(d.ResourceInvestment)
	d.SharedHistory = Clamp01(d.SharedHistory)
	d.PerceivedIrreplaceability = Clamp01(d.PerceivedIrreplaceability)
	d.WillingnessToMaintain = Clamp01(d.WillingnessToMaintain)
	d.WillingnessToSacrifice = Clamp01(d.WillingnessToSacrifice)
	d.Resentment = Clamp01(d.Resentment)
	d.Disappointment = Clamp01(d.Disappointment)
	d.Distrust = Clamp01(d.Distrust)
	d.Grievance = Clamp01(d.Grievance)
	d.PerceivedUnfairness = Clamp01(d.PerceivedUnfairness)
	d.EmotionalExhaustion = Clamp01(d.EmotionalExhaustion)
	d.Avoidance = Clamp01(d.Avoidance)
	d.Dependency = Clamp01(d.Dependency)
	d.AutonomyComfort = Clamp01(d.AutonomyComfort)
	d.SeparationAnxiety = Clamp01(d.SeparationAnxiety)
	d.FearOfAbandonment = Clamp01(d.FearOfAbandonment)
	d.NeedForReassurance = Clamp01(d.NeedForReassurance)
	d.PersonalSpaceNeed = Clamp01(d.PersonalSpaceNeed)
	d.PerceivedFreedom = Clamp01(d.PerceivedFreedom)
}

// SharedEventRecord stores a single objective event once at the RelationshipPair level.
type SharedEventRecord struct {
	EventID   string  `json:"event_id"`
	EventType string  `json:"event_type"`
	ActorID   string  `json:"actor_id"`
	TargetID  string  `json:"target_id"`
	Timestamp int64   `json:"timestamp"`
	Intensity float64 `json:"intensity"`
	Context   string  `json:"context,omitempty"`
}

// DirectionalRelationship holds one agent's independent directional state toward another.
type DirectionalRelationship struct {
	ObserverID     string                  `json:"observer_id"`
	TargetID       string                  `json:"target_id"`
	Dimensions     DirectionalDimensions   `json:"dimensions"`
	Identity       RelationshipIdentity    `json:"identity"`
	Belief         RelationshipBelief      `json:"belief"`
	MetaPerception MetaRelationshipPerception `json:"meta_perception"`
	Expectations   RelationshipExpectation `json:"expectations"`
	Uncertainty    RelationshipUncertainty `json:"uncertainty"`
	Evaluation     RelationshipEvaluation  `json:"evaluation"`
	Disclosures    []SocialDisclosure      `json:"disclosures,omitempty"`
	EvidenceLog    []RelationshipEvidence  `json:"evidence_log,omitempty"`
	LastUpdatedAt  int64                   `json:"last_updated_at"`
}

// RelationshipPair is the unordered shared relationship entity for (AgentA, AgentB).
type RelationshipPair struct {
	PairID            string                   `json:"pair_id"`
	AgentA            string                   `json:"agent_a"`
	AgentB            string                   `json:"agent_b"`
	DirectionAtoB     *DirectionalRelationship `json:"direction_a_to_b"`
	DirectionBtoA     *DirectionalRelationship `json:"direction_b_to_a"`
	Agreements        []RelationshipAgreement  `json:"agreements,omitempty"`
	SharedEvents      []SharedEventRecord      `json:"shared_events,omitempty"`
	Discrepancy       RelationshipDiscrepancy  `json:"discrepancy"`
	CreatedAt         int64                    `json:"created_at"`
	LastInteractionAt int64                    `json:"last_interaction_at"`
	LastUpdatedAt     int64                    `json:"last_updated_at"`
}

// RelationshipRepresentation exposes the 4 distinct layers of relationship cognition.
type RelationshipRepresentation struct {
	PairID            string                     `json:"pair_id"`
	APerception       *RelationshipBelief        `json:"a_perception"`
	BPerception       *RelationshipBelief        `json:"b_perception"`
	MutualAgreement   []RelationshipAgreement    `json:"mutual_agreement"`
	ThirdPartyBeliefs []ThirdPartyRelationshipBelief `json:"third_party_beliefs,omitempty"`
}
