package relstructures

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

type RelationshipStructureType string

const (
	StructMonogamy           RelationshipStructureType = "Monogamy"
	StructOpenRelationship   RelationshipStructureType = "OpenRelationship"
	StructPolyamory          RelationshipStructureType = "Polyamory"
	StructPolyfidelity       RelationshipStructureType = "Polyfidelity"
	StructRelAnarchy         RelationshipStructureType = "RelationshipAnarchy"
	StructCustom             RelationshipStructureType = "CustomRelationshipStructure"
	StructUndefined          RelationshipStructureType = "UndefinedStructure"
	StructUnknownConflicting RelationshipStructureType = "UnknownOrConflicting"
)

type ExclusivityDimension string

const (
	DimRomanticExclusivity  ExclusivityDimension = "RomanticExclusivity"
	DimSexualExclusivity    ExclusivityDimension = "SexualExclusivity"
	DimEmotionalBoundaries  ExclusivityDimension = "EmotionalBoundaries"
	DimTimeCommitment       ExclusivityDimension = "TimeCommitment"
	DimCohabitation         ExclusivityDimension = "Cohabitation"
	DimPublicRecognition    ExclusivityDimension = "PublicRecognition"
	DimFinancialAgreement   ExclusivityDimension = "FinancialAgreement"
	DimFutureCommitment     ExclusivityDimension = "FutureCommitment"
	DimDisclosureAgreement  ExclusivityDimension = "DisclosureAgreement"
	DimSharedResponsibility ExclusivityDimension = "SharedResponsibility"
)

type DisclosurePolicy string

const (
	DiscNoSpecific       DisclosurePolicy = "NoSpecificAgreement"
	DiscBefore           DisclosurePolicy = "DisclosureBefore"
	DiscAfter            DisclosurePolicy = "DisclosureAfter"
	DiscWhenRelevant     DisclosurePolicy = "DisclosureWhenRelevant"
	DiscPrivacyPreserving DisclosurePolicy = "PrivacyPreservingDisclosure"
	DiscCustom           DisclosurePolicy = "CustomAgreement"
)

type RuleStatus string

const (
	RuleUnspecified       RuleStatus = "Unspecified"
	RuleUnderDiscussion   RuleStatus = "UnderDiscussion"
	RuleMutuallyConfirmed RuleStatus = "MutuallyConfirmed"
	RuleActive            RuleStatus = "Active"
	RuleSuspended         RuleStatus = "Suspended"
	RuleRejected          RuleStatus = "Rejected"
	RuleWithdrawn         RuleStatus = "Withdrawn"
	RuleExpired           RuleStatus = "Expired"
	RuleSuperseded        RuleStatus = "Superseded"
)

type ExclusivityRule struct {
	RuleID                string               `json:"rule_id"`
	AgreementID           string               `json:"agreement_id"`
	Version               uint64               `json:"version"`
	Dimension             ExclusivityDimension `json:"dimension"`
	Participants          []string             `json:"participants"`
	Scope                 string               `json:"scope"`
	AllowedActions        []string             `json:"allowed_actions,omitempty"`
	RestrictedActions     []string             `json:"restricted_actions,omitempty"`
	DisclosureRequirement DisclosurePolicy     `json:"disclosure_requirement"`
	EffectiveAt           int64                `json:"effective_at"`
	ExpiresAt             int64                `json:"expires_at,omitempty"`
	Status                RuleStatus           `json:"status"`
}

// RelationshipAcceptanceProfile separates intellectual, moral, social, and emotional acceptance.
type RelationshipAcceptanceProfile struct {
	StructureType                  RelationshipStructureType `json:"structure_type"`
	IntellectualAcceptance         float64                   `json:"intellectual_acceptance"`
	MoralAcceptance                float64                   `json:"moral_acceptance"`
	SocialAcceptance               float64                   `json:"social_acceptance"`
	PersonalParticipationInterest  float64                   `json:"personal_participation_interest"`
	ExpectedEmotionalAcceptance    float64                   `json:"expected_emotional_acceptance"`
	ExperiencedEmotionalAcceptance float64                   `json:"experienced_emotional_acceptance"`
	AcceptancePredictionError      float64                   `json:"acceptance_prediction_error"`
	CurrentWillingness             float64                   `json:"current_willingness"`
	PublicDisclosureComfort        float64                   `json:"public_disclosure_comfort"`
	Confidence                     float64                   `json:"confidence"`
}

func (a *RelationshipAcceptanceProfile) RecordExperience(actualComfort float64) {
	a.ExperiencedEmotionalAcceptance = Clamp01(actualComfort)
	a.AcceptancePredictionError = a.ExperiencedEmotionalAcceptance - a.ExpectedEmotionalAcceptance
	a.Confidence = Clamp01(a.Confidence + 0.10)
}

// RelationshipStructureProfile keeps self-freedom separate from partner-freedom acceptance.
type RelationshipStructureProfile struct {
	AgentID                        string                                             `json:"agent_id"`
	DesiredRomanticPartnerCount    int                                                `json:"desired_romantic_partner_count"`
	DesiredIntimatePartnerCount    int                                                `json:"desired_intimate_partner_count"`
	SelfRomanticFreedom            float64                                            `json:"self_romantic_freedom"`
	SelfSexualFreedom              float64                                            `json:"self_sexual_freedom"`
	SelfEmotionalFreedom           float64                                            `json:"self_emotional_freedom"`
	SelfTimeAutonomy               float64                                            `json:"self_time_autonomy"`
	PartnerRomanticFreedomAccept   float64                                            `json:"partner_romantic_freedom_acceptance"`
	PartnerSexualFreedomAccept     float64                                            `json:"partner_sexual_freedom_acceptance"`
	PartnerEmotionalFreedomAccept  float64                                            `json:"partner_emotional_freedom_acceptance"`
	PartnerTimeAutonomyAccept      float64                                            `json:"partner_time_autonomy_acceptance"`
	ReciprocityPreference          float64                                            `json:"reciprocity_preference"`
	SymmetryPreference             float64                                            `json:"symmetry_preference"`
	FairnessSensitivity            float64                                            `json:"fairness_sensitivity"`
	DoubleStandardAwareness        float64                                            `json:"double_standard_awareness"`
	NegotiationFlexibility         float64                                            `json:"negotiation_flexibility"`
	FearOfReplacement              float64                                            `json:"fear_of_replacement"`
	NeedForSpecialness             float64                                            `json:"need_for_specialness"`
	NeedForPriority                float64                                            `json:"need_for_priority"`
	RelationshipSecurity           float64                                            `json:"relationship_security"`
	ComparisonSensitivity          float64                                            `json:"comparison_sensitivity"`
	CompersionSensitivity          float64                                            `json:"compersion_sensitivity"`
	EmotionalAdaptability          float64                                            `json:"emotional_adaptability"`
	AcceptanceByType               map[RelationshipStructureType]*RelationshipAcceptanceProfile `json:"acceptance_by_type,omitempty"`
}

func DeriveStructureProfile(agentID string, t personality.Traits) RelationshipStructureProfile {
	selfFree := Clamp01(0.55*t.Independence + 0.45*t.Openness)
	partnerFree := Clamp01(0.50*t.Openness + 0.30*t.SelfEsteem + 0.20*(1.0-t.Jealousy))
	compSens := Clamp01(0.55*t.Empathy + 0.45*t.SelfEsteem - 0.25*t.Jealousy)
	return RelationshipStructureProfile{
		AgentID:                       agentID,
		DesiredRomanticPartnerCount:   1,
		DesiredIntimatePartnerCount:   1,
		SelfRomanticFreedom:           selfFree,
		SelfSexualFreedom:             selfFree,
		SelfEmotionalFreedom:          Clamp01(0.6*t.Openness + 0.4*t.Extraversion),
		SelfTimeAutonomy:              t.Independence,
		PartnerRomanticFreedomAccept:  partnerFree,
		PartnerSexualFreedomAccept:    partnerFree,
		PartnerEmotionalFreedomAccept: Clamp01(0.6*t.Empathy + 0.4*t.Openness),
		PartnerTimeAutonomyAccept:     Clamp01(0.5*t.Independence + 0.5*t.Agreeableness),
		ReciprocityPreference:         Clamp01(0.6*t.Agreeableness + 0.4*t.Honesty),
		SymmetryPreference:            Clamp01(0.55*t.Honesty + 0.45*t.Agreeableness),
		FairnessSensitivity:           Clamp01(0.50*t.Honesty + 0.50*t.Neuroticism),
		DoubleStandardAwareness:       Clamp01(0.60*t.Honesty + 0.40*t.Openness),
		NegotiationFlexibility:        Clamp01(0.55*t.Agreeableness + 0.45*t.Openness),
		FearOfReplacement:             Clamp01(0.60*t.Jealousy + 0.40*t.Neuroticism),
		NeedForSpecialness:            Clamp01(0.55*t.Jealousy + 0.45*(1.0-t.SelfEsteem)),
		NeedForPriority:               Clamp01(0.50*t.Jealousy + 0.50*(1.0-t.Independence)),
		RelationshipSecurity:          Clamp01(0.60*t.SelfEsteem + 0.40*(1.0-t.Neuroticism)),
		ComparisonSensitivity:         Clamp01(0.55*t.Jealousy + 0.45*t.Neuroticism),
		CompersionSensitivity:         compSens,
		EmotionalAdaptability:         Clamp01(0.60*t.Openness + 0.40*(1.0-t.Neuroticism)),
		AcceptanceByType: map[RelationshipStructureType]*RelationshipAcceptanceProfile{
			StructMonogamy: {
				StructureType:                 StructMonogamy,
				IntellectualAcceptance:        0.85,
				MoralAcceptance:               0.85,
				SocialAcceptance:              0.90,
				PersonalParticipationInterest: Clamp01(1.0 - 0.5*selfFree),
				ExpectedEmotionalAcceptance:   0.75,
				Confidence:                    0.60,
			},
			StructOpenRelationship: {
				StructureType:                 StructOpenRelationship,
				IntellectualAcceptance:        Clamp01(0.4 + 0.5*t.Openness),
				MoralAcceptance:               Clamp01(0.4 + 0.4*t.Openness),
				SocialAcceptance:              Clamp01(0.5 + 0.4*t.Openness),
				PersonalParticipationInterest: Clamp01(0.4*selfFree + 0.3*partnerFree),
				ExpectedEmotionalAcceptance:   Clamp01(0.5*partnerFree + 0.3*t.SelfEsteem),
				Confidence:                    0.35,
			},
			StructPolyamory: {
				StructureType:                 StructPolyamory,
				IntellectualAcceptance:        Clamp01(0.4 + 0.5*t.Openness),
				MoralAcceptance:               Clamp01(0.4 + 0.4*t.Openness),
				SocialAcceptance:              Clamp01(0.5 + 0.4*t.Openness),
				PersonalParticipationInterest: Clamp01(0.4*selfFree + 0.4*t.Empathy),
				ExpectedEmotionalAcceptance:   Clamp01(0.5*partnerFree + 0.3*compSens),
				Confidence:                    0.30,
			},
		},
	}
}

// CompersionState is strictly independent of Jealousy and FearOfReplacement.
type CompersionState struct {
	AgentID                  string  `json:"agent_id"`
	PartnerID                string  `json:"partner_id"`
	PerceivedPartnerHappiness float64 `json:"perceived_partner_happiness"`
	Compersion               float64 `json:"compersion"`
	FearOfReplacement        float64 `json:"fear_of_replacement"`
	UpdatedAt                int64   `json:"updated_at"`
}

// ComputeCompersion calculates Compersion from observable partner happiness + security + empathy,
// independent of FearOfReplacement (high compersion & high fear can coexist).
func ComputeCompersion(
	prof RelationshipStructureProfile,
	empathy, security, perceivedPartnerHappiness float64,
	now int64,
) CompersionState {
	c := Clamp01(prof.CompersionSensitivity * (0.45*perceivedPartnerHappiness + 0.35*empathy + 0.20*security))
	return CompersionState{
		AgentID:                   prof.AgentID,
		PerceivedPartnerHappiness: Clamp01(perceivedPartnerHappiness),
		Compersion:                c,
		FearOfReplacement:         prof.FearOfReplacement,
		UpdatedAt:                 now,
	}
}

// MetamourView is derived on-demand from ONLY what the observer actually knows.
type MetamourView struct {
	ObserverID              string  `json:"observer_id"`
	SharedPartnerID         string  `json:"shared_partner_id"`
	MetamourID              string  `json:"metamour_id"`
	KnowsExistence          bool    `json:"knows_existence"`
	KnowsIdentity           bool    `json:"knows_identity"`
	HasMet                  bool    `json:"has_met"`
	PerceivedCompetition    float64 `json:"perceived_competition"`
	Compersion              float64 `json:"compersion"`
	DesiredDistance         float64 `json:"desired_distance"`
}
