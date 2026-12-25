package conflict

// ConflictTriggerType represents 25 natural, non-scripted conflict triggers.
type ConflictTriggerType string

const (
	TriggerUnmetExpectation       ConflictTriggerType = "unmet_expectation"
	TriggerMissedPromise          ConflictTriggerType = "missed_promise"
	TriggerIgnoredMessage         ConflictTriggerType = "ignored_message"
	TriggerEmotionalNeglect       ConflictTriggerType = "emotional_neglect"
	TriggerBoundaryViolation      ConflictTriggerType = "boundary_violation"
	TriggerPerceivedDisrespect    ConflictTriggerType = "perceived_disrespect"
	TriggerResourceDispute        ConflictTriggerType = "resource_dispute"
	TriggerTimeAllocationImbalance ConflictTriggerType = "time_allocation_imbalance"
	TriggerJealousyTrigger        ConflictTriggerType = "jealousy_trigger"
	TriggerTrustBreach            ConflictTriggerType = "trust_breach"
	TriggerRumorMisunderstanding  ConflictTriggerType = "rumor_misunderstanding"
	TriggerValueClash             ConflictTriggerType = "value_clash"
	TriggerAutonomyRestriction    ConflictTriggerType = "autonomy_restriction"
	TriggerControlAttempt         ConflictTriggerType = "control_attempt"
	TriggerPublicEmbarrassment    ConflictTriggerType = "public_embarrassment"
	TriggerToneMisinterpretation  ConflictTriggerType = "tone_misinterpretation"
	TriggerStressSpillover        ConflictTriggerType = "stress_spillover"
	TriggerAccumulatedFatigue     ConflictTriggerType = "accumulated_fatigue"
	TriggerUnfairnessPerception   ConflictTriggerType = "unfairness_perception"
	TriggerExclusion              ConflictTriggerType = "exclusion"
	TriggerPrivacyViolation       ConflictTriggerType = "privacy_violation"
	TriggerBrokenRepairCommitment ConflictTriggerType = "broken_repair_commitment"
	TriggerUnclearExpectation     ConflictTriggerType = "unclear_expectation"
	TriggerThirdPartyInterference ConflictTriggerType = "third_party_interference"
	TriggerUnresolvedOldGrievance ConflictTriggerType = "unresolved_old_grievance"
)

// AllTriggerTypes lists all 25 conflict trigger types.
var AllTriggerTypes = []ConflictTriggerType{
	TriggerUnmetExpectation,
	TriggerMissedPromise,
	TriggerIgnoredMessage,
	TriggerEmotionalNeglect,
	TriggerBoundaryViolation,
	TriggerPerceivedDisrespect,
	TriggerResourceDispute,
	TriggerTimeAllocationImbalance,
	TriggerJealousyTrigger,
	TriggerTrustBreach,
	TriggerRumorMisunderstanding,
	TriggerValueClash,
	TriggerAutonomyRestriction,
	TriggerControlAttempt,
	TriggerPublicEmbarrassment,
	TriggerToneMisinterpretation,
	TriggerStressSpillover,
	TriggerAccumulatedFatigue,
	TriggerUnfairnessPerception,
	TriggerExclusion,
	TriggerPrivacyViolation,
	TriggerBrokenRepairCommitment,
	TriggerUnclearExpectation,
	TriggerThirdPartyInterference,
	TriggerUnresolvedOldGrievance,
}

// UnderlyingNeed represents 17 deeper psychological needs beneath surface issues.
type UnderlyingNeed string

const (
	NeedSafety         UnderlyingNeed = "safety"
	NeedRespect        UnderlyingNeed = "respect"
	NeedAutonomy       UnderlyingNeed = "autonomy"
	NeedBelonging      UnderlyingNeed = "belonging"
	NeedValidation     UnderlyingNeed = "validation"
	NeedFairness       UnderlyingNeed = "fairness"
	NeedTrust          UnderlyingNeed = "trust"
	NeedCloseness      UnderlyingNeed = "closeness"
	NeedSpace          UnderlyingNeed = "space"
	NeedControl        UnderlyingNeed = "control"
	NeedPredictability UnderlyingNeed = "predictability"
	NeedRecognition    UnderlyingNeed = "recognition"
	NeedLoyalty        UnderlyingNeed = "loyalty"
	NeedPrivacy        UnderlyingNeed = "privacy"
	NeedMutualCare     UnderlyingNeed = "mutual_care"
	NeedTruth          UnderlyingNeed = "truth"
	NeedHarmony        UnderlyingNeed = "harmony"
)

// AllUnderlyingNeeds lists all 17 underlying needs.
var AllUnderlyingNeeds = []UnderlyingNeed{
	NeedSafety, NeedRespect, NeedAutonomy, NeedBelonging, NeedValidation,
	NeedFairness, NeedTrust, NeedCloseness, NeedSpace, NeedControl,
	NeedPredictability, NeedRecognition, NeedLoyalty, NeedPrivacy,
	NeedMutualCare, NeedTruth, NeedHarmony,
}

// AttributionCandidate represents 12 causal attributions for a conflict event.
type AttributionCandidate string

const (
	AttrOtherMalice         AttributionCandidate = "other_malice"
	AttrOtherSelfishness    AttributionCandidate = "other_selfishness"
	AttrOtherCarelessness   AttributionCandidate = "other_carelessness"
	AttrOtherStress         AttributionCandidate = "other_stress"
	AttrOtherIgnorance      AttributionCandidate = "other_ignorance"
	AttrSelfMistake         AttributionCandidate = "self_mistake"
	AttrSelfSensitivity     AttributionCandidate = "self_sensitivity"
	AttrMiscommunication    AttributionCandidate = "miscommunication"
	AttrSituationalPressure AttributionCandidate = "situational_pressure"
	AttrValueDifference     AttributionCandidate = "value_difference"
	AttrThirdPartyInfluence AttributionCandidate = "third_party_influence"
	AttrBadTiming           AttributionCandidate = "bad_timing"
)

// AllAttributionCandidates lists all 12 attribution candidates.
var AllAttributionCandidates = []AttributionCandidate{
	AttrOtherMalice, AttrOtherSelfishness, AttrOtherCarelessness, AttrOtherStress,
	AttrOtherIgnorance, AttrSelfMistake, AttrSelfSensitivity, AttrMiscommunication,
	AttrSituationalPressure, AttrValueDifference, AttrThirdPartyInfluence, AttrBadTiming,
}

// GottmanPattern represents the four destructive communication patterns.
type GottmanPattern string

const (
	PatternCriticism     GottmanPattern = "criticism"
	PatternContempt      GottmanPattern = "contempt"
	PatternDefensiveness GottmanPattern = "defensiveness"
	PatternWithdrawal    GottmanPattern = "withdrawal"
)

// WithdrawalReason represents 8 distinct reasons an agent withdraws from communication.
type WithdrawalReason string

const (
	WithdrawalEmotionalFlooding         WithdrawalReason = "emotional_flooding"
	WithdrawalAvoidEscalation           WithdrawalReason = "avoid_escalation"
	WithdrawalFearOfRejection           WithdrawalReason = "fear_of_rejection"
	WithdrawalResentmentSilent          WithdrawalReason = "resentment_silent"
	WithdrawalNeedSpaceToThink          WithdrawalReason = "need_space_to_think"
	WithdrawalBoundaryRequestedDistance WithdrawalReason = "boundary_requested_distance"
	WithdrawalHopelessness              WithdrawalReason = "hopelessness"
	WithdrawalPunitiveSilence           WithdrawalReason = "punitive_silence"
)

// AllWithdrawalReasons lists all 8 withdrawal reasons.
var AllWithdrawalReasons = []WithdrawalReason{
	WithdrawalEmotionalFlooding, WithdrawalAvoidEscalation, WithdrawalFearOfRejection,
	WithdrawalResentmentSilent, WithdrawalNeedSpaceToThink, WithdrawalBoundaryRequestedDistance,
	WithdrawalHopelessness, WithdrawalPunitiveSilence,
}

// ConflictStage represents 11 stages of a conflict lifecycle.
type ConflictStage string

const (
	StageLatentTension         ConflictStage = "latent_tension"
	StageTriggered             ConflictStage = "triggered"
	StageEscalating            ConflictStage = "escalating"
	StageFlooded               ConflictStage = "flooded"
	StageStalemate             ConflictStage = "stalemate"
	StageWithdrawn             ConflictStage = "withdrawn"
	StageCooling               ConflictStage = "cooling"
	StageRepairAttempted       ConflictStage = "repair_attempted"
	StageNegotiating           ConflictStage = "negotiating"
	StageSurfaceReconciliation ConflictStage = "surface_reconciliation"
	StageResolved              ConflictStage = "resolved"
)

// AllConflictStages lists all 11 conflict stages.
var AllConflictStages = []ConflictStage{
	StageLatentTension, StageTriggered, StageEscalating, StageFlooded,
	StageStalemate, StageWithdrawn, StageCooling, StageRepairAttempted,
	StageNegotiating, StageSurfaceReconciliation, StageResolved,
}

// DirectionalConflictAppraisal holds one agent's subjective view of a conflict toward the other.
type DirectionalConflictAppraisal struct {
	SourceID                   string                           `json:"source_id"`
	TargetID                   string                           `json:"target_id"`
	PairKey                    string                           `json:"pair_key"`
	EpisodeID                  string                           `json:"episode_id"`
	SurfaceIssue               string                           `json:"surface_issue"`
	UnderlyingNeeds            []UnderlyingNeed                 `json:"underlying_needs,omitempty"`
	PerceivedSeverity          float64                          `json:"perceived_severity"`
	PerceivedIntentionality    float64                          `json:"perceived_intentionality"`
	ThreatToIdentity           float64                          `json:"threat_to_identity"`
	ThreatToRelationship       float64                          `json:"threat_to_relationship"`
	FundamentalAttributionBias float64                          `json:"fundamental_attribution_bias"`
	ActorObserverBias          float64                          `json:"actor_observer_bias"`
	HostileAttributionBias     float64                          `json:"hostile_attribution_bias"`
	SelfServingBias            float64                          `json:"self_serving_bias"`
	NegativeSentimentOverride  float64                          `json:"negative_sentiment_override"`
	PrimaryAttribution         AttributionCandidate             `json:"primary_attribution"`
	AttributionScores          map[AttributionCandidate]float64 `json:"attribution_scores,omitempty"`
	Anger                      float64                          `json:"anger"`
	Hurt                       float64                          `json:"hurt"`
	Fear                       float64                          `json:"fear"`
	Shame                      float64                          `json:"shame"`
	Guilt                      float64                          `json:"guilt"`
	Resentment                 float64                          `json:"resentment"`
	FloodingLevel              float64                          `json:"flooding_level"`
	IsFlooded                  bool                             `json:"is_flooded"`
	EmpathyTowardOther         float64                          `json:"empathy_toward_other"`
	ReadinessToRepair          float64                          `json:"readiness_to_repair"`
	UpdatedAt                  int64                            `json:"updated_at"`
}

// GrievanceMemory records an unresolved or remembered grievance.
// Rumination increments RuminationCount; only a new occurrence increments RecurrenceCount.
type GrievanceMemory struct {
	ID                string              `json:"id"`
	PairKey           string              `json:"pair_key"`
	HolderID          string              `json:"holder_id"`
	TargetID          string              `json:"target_id"`
	EpisodeID         string              `json:"episode_id"`
	TriggerType       ConflictTriggerType `json:"trigger_type"`
	SurfaceIssue      string              `json:"surface_issue"`
	InitialSeverity   float64             `json:"initial_severity"`
	CurrentWeight     float64             `json:"current_weight"`
	UnresolvedPortion float64             `json:"unresolved_portion"`
	RuminationCount   int                 `json:"rumination_count"`
	RecurrenceCount   int                 `json:"recurrence_count"`
	LastReactivatedAt int64               `json:"last_reactivated_at"`
	CreatedAt         int64               `json:"created_at"`
	Forgiven          bool                `json:"forgiven"`
	Resolved          bool                `json:"resolved"`
}

// CommunicationWithdrawalState tracks active withdrawal between two agents.
// BoundaryRequestedDistance is never auto-cleared by time decay.
type CommunicationWithdrawalState struct {
	PairKey                   string           `json:"pair_key"`
	WithdrawerID              string           `json:"withdrawer_id"`
	TargetID                  string           `json:"target_id"`
	Active                    bool             `json:"active"`
	Reason                    WithdrawalReason `json:"reason"`
	Intensity                 float64          `json:"intensity"`
	StartedAt                 int64            `json:"started_at"`
	CooldownUntil             int64            `json:"cooldown_until"`
	BoundaryRequestedDistance bool             `json:"boundary_requested_distance"`
}

// ApologyMotivation represents the sender's private motivation (never leaked to receiver).
type ApologyMotivation string

const (
	MotivationGenuineRemorse     ApologyMotivation = "genuine_remorse"
	MotivationEmpathyForHurt     ApologyMotivation = "empathy_for_hurt"
	MotivationRestoreHarmony     ApologyMotivation = "restore_harmony"
	MotivationFearOfLoss         ApologyMotivation = "fear_of_loss"
	MotivationGuiltRelief        ApologyMotivation = "guilt_relief"
	MotivationSocialPressure     ApologyMotivation = "social_pressure"
	MotivationStrategicAvoidance ApologyMotivation = "strategic_avoidance"
)

// ApologyRecord captures an apology attempt, keeping InternalMotivation strictly isolated from PerceivedSincerity.
type ApologyRecord struct {
	ID                    string            `json:"id"`
	EpisodeID             string            `json:"episode_id"`
	PairKey               string            `json:"pair_key"`
	SenderID              string            `json:"sender_id"`
	ReceiverID            string            `json:"receiver_id"`
	InternalMotivation    ApologyMotivation `json:"internal_motivation"`
	AcknowledgesHarm      float64           `json:"acknowledges_harm"`
	AcceptsResponsibility float64           `json:"accepts_responsibility"`
	OffersRepair          float64           `json:"offers_repair"`
	ExpressesRegret       float64           `json:"expresses_regret"`
	DefensiveQualifier    float64           `json:"defensive_qualifier"`
	PerceivedSincerity    float64           `json:"perceived_sincerity"`
	Accepted              bool              `json:"accepted"`
	Conditional           bool              `json:"conditional"`
	Rejected              bool              `json:"rejected"`
	CreatedAt             int64             `json:"created_at"`
}

// RepairCommitment tracks a behavioral promise made during conflict repair.
type RepairCommitment struct {
	ID            string `json:"id"`
	EpisodeID     string `json:"episode_id"`
	PairKey       string `json:"pair_key"`
	PromiserID    string `json:"promiser_id"`
	BeneficiaryID string `json:"beneficiary_id"`
	Description   string `json:"description"`
	DueAt         int64  `json:"due_at"`
	CreatedAt     int64  `json:"created_at"`
	Fulfilled     bool   `json:"fulfilled"`
	Broken        bool   `json:"broken"`
	EvaluatedAt   int64  `json:"evaluated_at"`
}

// ConflictHandlingProfile defines an agent's baseline conflict style and emotional regulation parameters.
type ConflictHandlingProfile struct {
	AgentID               string  `json:"agent_id"`
	Collaborating         float64 `json:"collaborating"`
	Compromising          float64 `json:"compromising"`
	Competing             float64 `json:"competing"`
	Avoiding              float64 `json:"avoiding"`
	Accommodating         float64 `json:"accommodating"`
	FloodingThreshold     float64 `json:"flooding_threshold"`
	CoolingRate           float64 `json:"cooling_rate"`
	RepairTendency        float64 `json:"repair_tendency"`
	ForgivenessPropensity float64 `json:"forgiveness_propensity"`
	ResentmentRetention   float64 `json:"resentment_retention"`
}

// ConflictEpisode represents a shared conflict between AgentA and AgentB.
type ConflictEpisode struct {
	ID                    string                         `json:"id"`
	PairKey               string                         `json:"pair_key"`
	AgentA                string                         `json:"agent_a"`
	AgentB                string                         `json:"agent_b"`
	InitiatorID           string                         `json:"initiator_id"`
	TriggerType           ConflictTriggerType            `json:"trigger_type"`
	SurfaceIssue          string                         `json:"surface_issue"`
	ObjectiveSeverity     float64                        `json:"objective_severity"`
	Stage                 ConflictStage                  `json:"stage"`
	AppraisalAtoB         *DirectionalConflictAppraisal  `json:"appraisal_a_to_b,omitempty"`
	AppraisalBtoA         *DirectionalConflictAppraisal  `json:"appraisal_b_to_a,omitempty"`
	GottmanCounts         map[string]map[GottmanPattern]int `json:"gottman_counts,omitempty"`
	DemandWithdrawCycles  int                            `json:"demand_withdraw_cycles"`
	ActiveDemanderID      string                         `json:"active_demander_id,omitempty"`
	ActiveWithdrawerID    string                         `json:"active_withdrawer_id,omitempty"`
	ForgivenessAtoB       float64                        `json:"forgiveness_a_to_b"`
	ForgivenessBtoA       float64                        `json:"forgiveness_b_to_a"`
	TrustRecoveryAtoB     float64                        `json:"trust_recovery_a_to_b"`
	TrustRecoveryBtoA     float64                        `json:"trust_recovery_b_to_a"`
	SurfaceReconciliation bool                           `json:"surface_reconciliation"`
	Resolved              bool                           `json:"resolved"`
	CreatedAt             int64                          `json:"created_at"`
	LastActivityAt        int64                          `json:"last_activity_at"`
	ResolvedAt            int64                          `json:"resolved_at,omitempty"`
}

// ResilienceSnapshot is a read-only analysis metric for a pair's conflict resilience.
type ResilienceSnapshot struct {
	PairKey                 string  `json:"pair_key"`
	ResilienceScore         float64 `json:"resilience_score"`
	ConstructiveRepairRatio float64 `json:"constructive_repair_ratio"`
	PostConflictGrowth      float64 `json:"post_conflict_growth"`
	ChronicStrain           float64 `json:"chronic_strain"`
}
