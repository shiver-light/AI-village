package courtship

import (
	"math"

	"between-mountains/engine/internal/config"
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

func DirKey(actorID, targetID string) string {
	return actorID + "->" + targetID
}

// CourtshipProfile captures individualized romantic signaling & risk tendencies derived from
// personality traits and psychological state. Never determined by gender or orientation.
type CourtshipProfile struct {
	AgentID                    string  `json:"agent_id"`
	Initiative                 float64 `json:"initiative"`
	RomanticExpressiveness     float64 `json:"romantic_expressiveness"`
	Directness                 float64 `json:"directness"`
	Shyness                    float64 `json:"shyness"`
	SocialConfidence           float64 `json:"social_confidence"`
	RejectionSensitivity       float64 `json:"rejection_sensitivity"`
	EmbarrassmentSensitivity   float64 `json:"embarrassment_sensitivity"`
	FearOfNegativeEvaluation   float64 `json:"fear_of_negative_evaluation"`
	VulnerabilityTolerance     float64 `json:"vulnerability_tolerance"`
	UncertaintyTolerance       float64 `json:"uncertainty_tolerance"`
	Patience                   float64 `json:"patience"`
	Impulsivity                float64 `json:"impulsivity"`
	RiskTolerance              float64 `json:"risk_tolerance"`
	LossAversion               float64 `json:"loss_aversion"`
	AnticipatedRegretSens      float64 `json:"anticipated_regret_sensitivity"`
	FriendshipPreservation     float64 `json:"friendship_preservation"`
	AuthenticityPreference     float64 `json:"authenticity_preference"`
	ImpressionManagement       float64 `json:"impression_management"`
	ReciprocityExpectation     float64 `json:"reciprocity_expectation"`
	SocialNormSensitivity      float64 `json:"social_norm_sensitivity"`
	PrivacyPreference          float64 `json:"privacy_preference"`
	RelationshipReadiness      float64 `json:"relationship_readiness"`
	CommitmentReadiness        float64 `json:"commitment_readiness"`
	ReasoningDepth             int     `json:"reasoning_depth"` // 0, 1, or 2
}

// DeriveCourtshipProfile derives an agent's profile from personality.Traits without using gender or orientation.
func DeriveCourtshipProfile(agentID string, t personality.Traits, cfg config.CourtshipConfig) CourtshipProfile {
	initiative := Clamp01(0.55*t.Extraversion + 0.25*t.SelfEsteem + 0.20*t.Openness - 0.15*t.Neuroticism)
	shyness := Clamp01(0.60*(1.0-t.Extraversion) + 0.40*t.Neuroticism)
	rejSens := Clamp01(0.60*t.Neuroticism + 0.40*(1.0-t.SelfEsteem))
	directness := Clamp01(0.45*t.Honesty + 0.35*t.Extraversion + 0.20*(1.0-shyness))
	riskTol := Clamp01(0.50*t.Openness + 0.30*t.SelfEsteem + 0.20*(1.0-t.Neuroticism))
	lossAv := cfg.RomanticRisk.DefaultLambda
	if lossAv <= 0 {
		lossAv = 1.85
	}
	lossAv = lossAv * (0.70 + 0.60*rejSens)
	depth := 1
	if t.Conscientiousness+t.Openness > 1.25 {
		depth = 2
	} else if t.Extraversion > 0.75 && t.Conscientiousness < 0.35 {
		depth = 0
	}
	return CourtshipProfile{
		AgentID:                  agentID,
		Initiative:               initiative,
		RomanticExpressiveness:   Clamp01(0.50*t.Extraversion + 0.30*t.Openness + 0.20*t.Empathy),
		Directness:               directness,
		Shyness:                  shyness,
		SocialConfidence:         Clamp01(0.60*t.SelfEsteem + 0.40*t.Extraversion),
		RejectionSensitivity:     rejSens,
		EmbarrassmentSensitivity: Clamp01(0.55*t.Neuroticism + 0.45*(1.0-t.SelfEsteem)),
		FearOfNegativeEvaluation: Clamp01(0.65*t.Neuroticism + 0.35*shyness),
		VulnerabilityTolerance:   Clamp01(0.50*t.SelfEsteem + 0.50*t.Openness),
		UncertaintyTolerance:     Clamp01(0.50*t.Openness + 0.50*(1.0-t.Neuroticism)),
		Patience:                 Clamp01(0.65*t.Conscientiousness + 0.35*(1.0-t.Neuroticism)),
		Impulsivity:              Clamp01(0.60*(1.0-t.Conscientiousness) + 0.40*t.Extraversion),
		RiskTolerance:            riskTol,
		LossAversion:             lossAv,
		AnticipatedRegretSens:    Clamp01(0.50*t.Openness + 0.50*t.Neuroticism),
		FriendshipPreservation:   Clamp01(0.55*t.Agreeableness + 0.45*t.Empathy),
		AuthenticityPreference:   Clamp01(0.70*t.Honesty + 0.30*t.Independence),
		ImpressionManagement:     Clamp01(0.50*(1.0-t.Honesty) + 0.50*t.Conscientiousness),
		ReciprocityExpectation:   Clamp01(0.50*t.SelfEsteem + 0.50*(1.0-rejSens)),
		SocialNormSensitivity:    Clamp01(0.60*t.Conscientiousness + 0.40*t.Agreeableness),
		PrivacyPreference:        Clamp01(0.60*(1.0-t.Extraversion) + 0.40*t.Independence),
		RelationshipReadiness:    Clamp01(0.50*cfg.CourtshipMotivation.ReadinessBaseline + 0.30*t.SelfEsteem + 0.20*(1.0-t.Neuroticism)),
		CommitmentReadiness:      Clamp01(0.60*t.Conscientiousness + 0.40*(1.0-t.Independence)),
		ReasoningDepth:           depth,
	}
}

// CourtshipMotivation separates attraction from romantic interest, relationship desire,
// pursuit intent, expression intent, and readiness.
type CourtshipMotivation struct {
	Attraction            float64 `json:"attraction"`
	SexualAttraction      float64 `json:"sexual_attraction"`
	RomanticInterest      float64 `json:"romantic_interest"`
	RelationshipDesire    float64 `json:"relationship_desire"`
	CourtshipIntent       float64 `json:"courtship_intent"`
	ExpressionIntent      float64 `json:"expression_intent"`
	RelationshipReadiness float64 `json:"relationship_readiness"`
	CommitmentReadiness   float64 `json:"commitment_readiness"`
}

// SocialOpportunity represents a real-world, legally observable opportunity to interact.
type SocialOpportunity struct {
	OpportunityID      string   `json:"opportunity_id"`
	InitiatorID        string   `json:"initiator_id"`
	TargetID           string   `json:"target_id"`
	Location           string   `json:"location"`
	Activity           string   `json:"activity"`
	AvailableDuration  int64    `json:"available_duration"` // seconds
	PrivacyLevel       float64  `json:"privacy_level"`      // [0,1] 1=private
	SocialAudience     []string `json:"social_audience,omitempty"`
	Accessibility      float64  `json:"accessibility"`
	MutualAvailability float64  `json:"mutual_availability"`
	InterruptionCost   float64  `json:"interruption_cost"`
	SocialRisk         float64  `json:"social_risk"`
	CreatedAt          int64    `json:"created_at"`
	ExpiresAt          int64    `json:"expires_at"`
}

// RomanticActionCategory classifies candidate courtship actions.
type RomanticActionCategory string

const (
	CatOrdinarySocial     RomanticActionCategory = "OrdinarySocial"
	CatProactiveAttention RomanticActionCategory = "ProactiveAttention"
	CatSelfPresentation   RomanticActionCategory = "SelfPresentation"
	CatIndirectExpression RomanticActionCategory = "IndirectExpression"
	CatDirectExpression   RomanticActionCategory = "DirectExpression"
	CatWithdrawalOrWait   RomanticActionCategory = "WithdrawalOrWait"
)

// RomanticActionType enumerates candidate actions.
type RomanticActionType string

const (
	// Ordinary social
	ActStartConversation RomanticActionType = "StartConversation"
	ActOfferHelp         RomanticActionType = "OfferHelp"
	ActSpendTimeTogether RomanticActionType = "SpendTimeTogether"
	// Proactive attention
	ActInitiateContact        RomanticActionType = "InitiateContact"
	ActGiveCompliment         RomanticActionType = "GiveCompliment"
	ActInviteToSharedActivity RomanticActionType = "InviteToSharedActivity"
	ActOfferEmotionalSupport  RomanticActionType = "OfferEmotionalSupport"
	// Self presentation
	ActPresentPreferredSelf RomanticActionType = "PresentPreferredSelf"
	ActExpressVulnerability RomanticActionType = "ExpressVulnerability"
	// Indirect expression
	ActExpressSpecialInterest    RomanticActionType = "ExpressSpecialInterest"
	ActExpressEnjoymentOfCompany RomanticActionType = "ExpressEnjoymentOfCompany"
	ActAskRelationshipPreference RomanticActionType = "AskAboutRelationshipPreference"
	// Direct expression
	ActExpressAttraction          RomanticActionType = "ExpressAttraction"
	ActExpressRomanticInterest    RomanticActionType = "ExpressRomanticInterest"
	ActAskForDate                 RomanticActionType = "AskForDate"
	ActDiscussMutualFeelings      RomanticActionType = "DiscussMutualFeelings"
	ActProposeRomanticRelationship RomanticActionType = "ProposeRomanticRelationship"
	// Withdrawal / Wait
	ActWait               RomanticActionType = "Wait"
	ActDelayExpression    RomanticActionType = "DelayExpression"
	ActMaintainFriendship RomanticActionType = "MaintainFriendship"
	ActReduceContact      RomanticActionType = "ReduceContact"
	ActWithdraw           RomanticActionType = "Withdraw"
	ActAbandonPursuit     RomanticActionType = "AbandonPursuit"
)

// Parallel courtship sub-states (never forced into a single linear state machine).
type InterestState string

const (
	InterestNone        InterestState = "None"
	InterestEmerging    InterestState = "Emerging"
	InterestEstablished InterestState = "Established"
	InterestDeclining   InterestState = "Declining"
)

type ExpressionState string

const (
	ExprUnexpressed         ExpressionState = "Unexpressed"
	ExprIndirectlyExpressed ExpressionState = "IndirectlyExpressed"
	ExprDirectlyExpressed   ExpressionState = "DirectlyExpressed"
	ExprAcknowledged        ExpressionState = "Acknowledged"
)

type OpportunityState string

const (
	OppNone      OpportunityState = "NoOpportunity"
	OppAvailable OpportunityState = "Available"
	OppWaiting   OpportunityState = "Waiting"
	OppExpired   OpportunityState = "Expired"
)

type ResponseState string

const (
	RespUnknown   ResponseState = "Unknown"
	RespPending   ResponseState = "Pending"
	RespPositive  ResponseState = "Positive"
	RespAmbiguous ResponseState = "Ambiguous"
	RespNegative  ResponseState = "Negative"
	RespDeclined  ResponseState = "Declined"
)

type PursuitState string

const (
	PursuitInactive    PursuitState = "Inactive"
	PursuitConsidering PursuitState = "Considering"
	PursuitActive      PursuitState = "Active"
	PursuitPaused      PursuitState = "Paused"
	PursuitWithdrawn   PursuitState = "Withdrawn"
	PursuitStopped     PursuitState = "Stopped"
)

type RelationshipProposalState string

const (
	PropNone            RelationshipProposalState = "None"
	PropProposed        RelationshipProposalState = "Proposed"
	PropUnderDiscussion RelationshipProposalState = "UnderDiscussion"
	PropAccepted        RelationshipProposalState = "Accepted"
	PropRejected        RelationshipProposalState = "Rejected"
	PropCancelled       RelationshipProposalState = "Cancelled"
)

// DecisionTimelineEntry records a meaningful courtship milestone for inspection.
type DecisionTimelineEntry struct {
	Timestamp int64  `json:"timestamp"`
	Stage     string `json:"stage"`
	Summary   string `json:"summary"`
}

// CourtshipState holds an agent's directional courtship state toward a specific target.
type CourtshipState struct {
	ActorID                 string                    `json:"actor_id"`
	TargetID                string                    `json:"target_id"`
	Motivation              CourtshipMotivation       `json:"motivation"`
	InterestState           InterestState             `json:"interest_state"`
	ExpressionState         ExpressionState           `json:"expression_state"`
	OpportunityState        OpportunityState          `json:"opportunity_state"`
	ResponseState           ResponseState             `json:"response_state"`
	PursuitState            PursuitState              `json:"pursuit_state"`
	ProposalState           RelationshipProposalState `json:"proposal_state"`
	PerceivedReciprocity    float64                   `json:"perceived_reciprocity"`
	Uncertainty             float64                   `json:"uncertainty"`
	ObservedPositiveSignals int                       `json:"observed_positive_signals"`
	WaitingSince            int64                     `json:"waiting_since,omitempty"`
	MissedOpportunities     int                       `json:"missed_opportunities"`
	LastEvaluatedAt         int64                     `json:"last_evaluated_at"`
	LastSelectedAction      RomanticActionType        `json:"last_selected_action,omitempty"`
	LastNoActionReason      string                    `json:"last_no_action_reason,omitempty"`
	LastRejectedAt          int64                     `json:"last_rejected_at,omitempty"`
	LastRejectionScope      RejectionScope            `json:"last_rejection_scope,omitempty"`
	NeedTimeUntil           int64                     `json:"need_time_until,omitempty"`
	LastEvaluations         []ActionUtilityResult     `json:"last_evaluations,omitempty"`
	Timeline                []DecisionTimelineEntry   `json:"timeline,omitempty"`
}

// RomanticActionIntent is the unified intent produced by Courtship and executed by the world behavior/social engine.
type RomanticActionIntent struct {
	ActorID          string             `json:"actor_id"`
	TargetID         string             `json:"target_id"`
	ActionType       RomanticActionType `json:"action_type"`
	Category         RomanticActionCategory `json:"category"`
	DecisionID       string             `json:"decision_id"`
	Motivation       float64            `json:"motivation"`
	Utility          float64            `json:"utility"`
	Prerequisites    []string           `json:"prerequisites,omitempty"`
	ExpectedDuration int64              `json:"expected_duration"`
	OpportunityID    string             `json:"opportunity_id,omitempty"`
	SourceEventIDs   []string           `json:"source_event_ids,omitempty"`
	NoActionReason   string             `json:"no_action_reason,omitempty"`
	Executable       bool               `json:"executable"`
}

// CourtshipDecisionTrace records one courtship decision for causal audit (bounded).
type CourtshipDecisionTrace struct {
	DecisionID         string             `json:"decision_id"`
	WorldTime          int64              `json:"world_time"`
	ActorID            string             `json:"actor_id"`
	TargetID           string             `json:"target_id"`
	CandidateActions   []string           `json:"candidate_actions"`
	SelectedAction     RomanticActionType `json:"selected_action"`
	ExpectedRewards    float64            `json:"expected_rewards"`
	ExpectedCosts      float64            `json:"expected_costs"`
	FinalUtility       float64            `json:"final_utility"`
	RejectedCandidates []string           `json:"rejected_candidates,omitempty"`
	BlockedReasons     map[string]string  `json:"blocked_reasons,omitempty"`
	ExecutionResult    string             `json:"execution_result"`
	NoActionReason     string             `json:"no_action_reason,omitempty"`
	SourceEventIDs     []string           `json:"source_event_ids,omitempty"`
}

// ActionLifecycleCounts separates Evaluated -> Selected -> Started -> Completed / Failed / Cancelled / Blocked.
type ActionLifecycleCounts struct {
	Evaluated int64 `json:"evaluated"`
	Selected  int64 `json:"selected"`
	Started   int64 `json:"started"`
	Completed int64 `json:"completed"`
	Failed    int64 `json:"failed"`
	Cancelled int64 `json:"cancelled"`
	Blocked   int64 `json:"blocked"`
}

// RejectionScope distinguishes activity/time rejections from romantic/contact rejections.
type RejectionScope string

const (
	RejectActivity         RejectionScope = "RejectionOfActivity"
	RejectSpecificTime     RejectionScope = "RejectionOfSpecificTime"
	RejectRomanticInterest RejectionScope = "RejectionOfRomanticInterest"
	RejectRelationship     RejectionScope = "RejectionOfRelationship"
	RejectRequestDistance  RejectionScope = "RequestForDistance"
	RejectNoContact        RejectionScope = "NoContactBoundary"
)

// RejectionRecord tracks an explicit boundary or rejection; romantic/contact rejections NEVER auto-expire.
type RejectionRecord struct {
	RejectionID   string         `json:"rejection_id"`
	RejectorID    string         `json:"rejector_id"`
	TargetID      string         `json:"target_id"`
	Scope         RejectionScope `json:"scope"`
	SourceEventID string         `json:"source_event_id"`
	EffectiveAt   int64          `json:"effective_at"`
	ExpiresAt     int64          `json:"expires_at,omitempty"` // Only non-zero for time/activity rejections
	Active        bool           `json:"active"`
}
