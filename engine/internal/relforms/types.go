package relforms

import "between-mountains/engine/internal/relcognition"

type PartnershipStatus string

const (
	PartnerNone            PartnershipStatus = "None"
	PartnerProposed        PartnershipStatus = "Proposed"
	PartnerUnderDiscussion PartnershipStatus = "UnderDiscussion"
	PartnerDating          PartnershipStatus = "Dating"
	PartnerRomantic        PartnershipStatus = "RomanticPartner"
	PartnerLongTerm        PartnershipStatus = "LongTermPartner"
	PartnerPlatonic        PartnershipStatus = "PlatonicPartner"
	PartnerEngaged         PartnershipStatus = "Engaged"
	PartnerMarried         PartnershipStatus = "Married"
	PartnerSeparated       PartnershipStatus = "Separated"
	PartnerFormer          PartnershipStatus = "FormerPartner"
)

type RelationshipForm string

const (
	FormOrdinaryFriendship         RelationshipForm = "OrdinaryFriendship"
	FormCloseFriendship            RelationshipForm = "CloseFriendship"
	FormUnrequitedLove             RelationshipForm = "UnrequitedLove"
	FormMutualUnexpressedInterest  RelationshipForm = "MutualUnexpressedInterest"
	FormSituationship              RelationshipForm = "Situationship"
	FormRomanticPartnership        RelationshipForm = "RomanticPartnership"
	FormNonsexualPartnership       RelationshipForm = "NonsexualPartnership"
	FormPlatonicPartnership        RelationshipForm = "PlatonicPartnership"
	FormCasualIntimateRelationship RelationshipForm = "CasualIntimateRelationship"
	FormFriendsWithBenefits        RelationshipForm = "FriendsWithBenefits"
	FormOneTimeIntimateExperience  RelationshipForm = "OneTimeIntimateExperience"
	FormPostBreakupIntimacy        RelationshipForm = "PostBreakupIntimacy"
	FormPrivatePartnership         RelationshipForm = "PrivatePartnership"
	FormAsymmetricIntimate         RelationshipForm = "AsymmetricIntimateRelationship"
)

// SexualRelationshipHistory strictly separates past experiences from continuation agreements and current consent.
type SexualRelationshipHistory struct {
	HasSexualHistory               bool    `json:"has_sexual_history"`
	FirstIntimateExperienceAt      int64   `json:"first_intimate_experience_at,omitempty"`
	LastIntimateExperienceAt       int64   `json:"last_intimate_experience_at,omitempty"`
	CompletedExperienceCount       int     `json:"completed_experience_count"`
	RecentExperienceFrequency      float64 `json:"recent_experience_frequency"`
	MutualContinuationAgreement    bool    `json:"mutual_continuation_agreement"`
	PerceivedContinuationExpectA   float64 `json:"perceived_continuation_expectation_a"`
	PerceivedContinuationExpectB   float64 `json:"perceived_continuation_expectation_b"`
	CurrentRelationshipDescription string  `json:"current_relationship_description,omitempty"`
}

// ExclusivityProfile separates desired, expected, and mutually confirmed exclusivity.
type ExclusivityProfile struct {
	DesiredRomanticA   float64 `json:"desired_romantic_a"`
	DesiredRomanticB   float64 `json:"desired_romantic_b"`
	DesiredSexualA     float64 `json:"desired_sexual_a"`
	DesiredSexualB     float64 `json:"desired_sexual_b"`
	ExpectedRomanticA  float64 `json:"expected_romantic_a"`
	ExpectedRomanticB  float64 `json:"expected_romantic_b"`
	ExpectedSexualA    float64 `json:"expected_sexual_a"`
	ExpectedSexualB    float64 `json:"expected_sexual_b"`
	ConfirmedRomantic  bool    `json:"confirmed_romantic"`
	ConfirmedSexual    bool    `json:"confirmed_sexual"`
}

type MultiLayerTags struct {
	StructuralTags         []string `json:"structural_tags,omitempty"`
	ObservedBehaviorTags   []string `json:"observed_behavior_tags,omitempty"`
	MutuallyConfirmedTags  []string `json:"mutually_confirmed_tags,omitempty"`
	AgentAPerceivedTags    []string `json:"agent_a_perceived_tags,omitempty"`
	AgentBPerceivedTags    []string `json:"agent_b_perceived_tags,omitempty"`
	ThirdPartyPerceivedTags []string `json:"third_party_perceived_tags,omitempty"`
	SimulatorAnalyticalTags []string `json:"simulator_analytical_tags,omitempty"` // Simulator-only; never leaked to agents
}

type TimelineEntry struct {
	TimelineEntryID string   `json:"timeline_entry_id"`
	SourceEventID   string   `json:"source_event_id"`
	Timestamp       int64    `json:"timestamp"`
	Participants    []string `json:"participants"`
	Category        string   `json:"category"`
	PreviousState   string   `json:"previous_state"`
	CurrentState    string   `json:"current_state"`
	Visibility      string   `json:"visibility"` // SimulatorOnly, Private, ParticipantsOnly, Public
}

// Four independent timelines that never overwrite each other.
type RelationshipTimelines struct {
	Emotional []TimelineEntry `json:"emotional,omitempty"`
	Intimacy  []TimelineEntry `json:"intimacy,omitempty"`
	Identity  []TimelineEntry `json:"identity,omitempty"`
	Agreement []TimelineEntry `json:"agreement,omitempty"`
}

func appendBounded(list []TimelineEntry, e TimelineEntry, max int) []TimelineEntry {
	if max <= 0 {
		max = 64
	}
	list = append(list, e)
	if len(list) > max {
		list = list[len(list)-max:]
	}
	return list
}

// RelationshipStructure extends RelationshipPair with independent dimensions and 4 timelines.
type RelationshipStructure struct {
	PairID              string                    `json:"pair_id"`
	AgentA              string                    `json:"agent_a"`
	AgentB              string                    `json:"agent_b"`
	PartnershipStatus   PartnershipStatus         `json:"partnership_status"`
	IsNonsexualAgreed   bool                      `json:"is_nonsexual_agreed"`
	IsCasualAgreed      bool                      `json:"is_casual_agreed"`
	IsFWBAgreed         bool                      `json:"is_friends_with_benefits_agreed"`
	PrivacyScope        string                    `json:"privacy_scope"` // Private, ParticipantsOnly, Public
	SexualHistory       SexualRelationshipHistory `json:"sexual_history"`
	Exclusivity         ExclusivityProfile        `json:"exclusivity"`
	DescriptiveForms    []RelationshipForm        `json:"descriptive_forms,omitempty"`
	Tags                MultiLayerTags            `json:"tags"`
	Timelines           RelationshipTimelines     `json:"timelines"`
	LastUpdatedAt       int64                     `json:"last_updated_at"`
}

func NewRelationshipStructure(a, b string, now int64) *RelationshipStructure {
	ax, bx := relcognition.NormalizePair(a, b)
	return &RelationshipStructure{
		PairID:            ax + "|" + bx,
		AgentA:            ax,
		AgentB:            bx,
		PartnershipStatus: PartnerNone,
		PrivacyScope:      "Private",
		LastUpdatedAt:     now,
	}
}
