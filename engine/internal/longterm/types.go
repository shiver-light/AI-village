package longterm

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

func DirKey(actorID, targetID string) string {
	return actorID + "->" + targetID
}

type MaintenanceStyle string

const (
	StyleVerbalAffection    MaintenanceStyle = "VerbalAffection"
	StyleSharedTime         MaintenanceStyle = "SharedTime"
	StylePracticalSupport   MaintenanceStyle = "PracticalSupport"
	StyleEmotionalListening MaintenanceStyle = "EmotionalListening"
	StylePhysicalAffection  MaintenanceStyle = "PhysicalAffection"
	StyleThoughtfulRecog    MaintenanceStyle = "ThoughtfulRecognition"
	StylePersonalSpace      MaintenanceStyle = "PersonalSpace"
	StyleReliability        MaintenanceStyle = "Reliability"
	StyleSharedGoals        MaintenanceStyle = "SharedGoals"
	StyleIntellectualConv   MaintenanceStyle = "IntellectualConversation"
	StyleEmotionalOpenness  MaintenanceStyle = "EmotionalOpenness"
	StyleUnexpectedGesture  MaintenanceStyle = "UnexpectedPositiveGesture"
)

// MaintenancePreference separates how an agent prefers to RECEIVE vs GIVE care.
type MaintenancePreference struct {
	AgentID          string                       `json:"agent_id"`
	DesiredNovelty   float64                      `json:"desired_novelty"`
	PassionSens      float64                      `json:"passion_sensitivity"`
	HabituationRate  float64                      `json:"habituation_rate"`
	ReceivingWeights map[MaintenanceStyle]float64 `json:"receiving_weights"`
	GivingWeights    map[MaintenanceStyle]float64 `json:"giving_weights"`
}

func DeriveMaintenancePreference(agentID string, t personality.Traits) MaintenancePreference {
	return MaintenancePreference{
		AgentID:         agentID,
		DesiredNovelty:  Clamp01(0.55*t.Curiosity + 0.45*t.Openness),
		PassionSens:     Clamp01(0.50*t.Openness + 0.30*t.Extraversion + 0.20*t.Empathy),
		HabituationRate: Clamp01(0.50*t.Curiosity + 0.50*(1.0-t.Conscientiousness)),
		ReceivingWeights: map[MaintenanceStyle]float64{
			StyleEmotionalListening: Clamp01(0.5 + 0.4*t.Empathy),
			StylePracticalSupport:   Clamp01(0.4 + 0.4*t.Conscientiousness),
			StyleSharedTime:         Clamp01(0.4 + 0.4*t.Extraversion),
			StylePersonalSpace:      Clamp01(0.3 + 0.6*t.Independence),
			StyleVerbalAffection:    Clamp01(0.4 + 0.3*t.Agreeableness),
			StyleIntellectualConv:   Clamp01(0.3 + 0.6*t.Openness),
		},
		GivingWeights: map[MaintenanceStyle]float64{
			StyleEmotionalListening: Clamp01(0.4 + 0.5*t.Empathy),
			StylePracticalSupport:   Clamp01(0.4 + 0.5*t.Conscientiousness),
			StyleSharedTime:         Clamp01(0.4 + 0.4*t.Agreeableness),
			StylePersonalSpace:      Clamp01(0.3 + 0.5*t.Independence),
			StyleVerbalAffection:    Clamp01(0.3 + 0.5*t.Extraversion),
			StyleIntellectualConv:   Clamp01(0.3 + 0.5*t.Curiosity),
		},
	}
}

type LoveTriangleLabel string

const (
	TriLowConnection    LoveTriangleLabel = "LowConnection"
	TriLiking           LoveTriangleLabel = "Liking"
	TriInfatuation      LoveTriangleLabel = "Infatuation"
	TriEmptyLove        LoveTriangleLabel = "EmptyLove"
	TriRomanticLove     LoveTriangleLabel = "RomanticLove"
	TriCompanionateLove LoveTriangleLabel = "CompanionateLove"
	TriFatuousLove      LoveTriangleLabel = "FatuousLove"
	TriConsummateLove   LoveTriangleLabel = "ConsummateLove"
)

// LoveTriangle is an analytical read-only view; it never mutates underlying state.
type LoveTriangle struct {
	Passion    float64           `json:"passion"`
	Intimacy   float64           `json:"intimacy"`
	Commitment float64           `json:"commitment"`
	Label      LoveTriangleLabel `json:"label"`
}

type RelationshipPhase string

const (
	PhaseEmerging          RelationshipPhase = "Emerging"
	PhaseInfatuation       RelationshipPhase = "Infatuation"
	PhaseExploration       RelationshipPhase = "Exploration"
	PhaseAdjustment        RelationshipPhase = "Adjustment"
	PhaseSecureBond        RelationshipPhase = "SecureBond"
	PhaseCompanionate      RelationshipPhase = "Companionate"
	PhaseRoutine           RelationshipPhase = "Routine"
	PhaseRenewedPassion    RelationshipPhase = "RenewedPassion"
	PhaseGrowth            RelationshipPhase = "Growth"
	PhaseStagnation        RelationshipPhase = "Stagnation"
	PhaseEmotionalDistance RelationshipPhase = "EmotionalDistance"
	PhaseStrained          RelationshipPhase = "Strained"
	PhaseAmbivalent        RelationshipPhase = "Ambivalent"
)

type CapitalizationResponse string

const (
	CapActiveConstructive  CapitalizationResponse = "ActiveConstructive"
	CapPassiveConstructive CapitalizationResponse = "PassiveConstructive"
	CapActiveDestructive   CapitalizationResponse = "ActiveDestructive"
	CapPassiveDestructive  CapitalizationResponse = "PassiveDestructive"
)

type TrajectoryPoint struct {
	Day                  int     `json:"day"`
	Passion              float64 `json:"passion"`
	CompanionateLove     float64 `json:"companionate_love"`
	LongTermSatisfaction float64 `json:"long_term_satisfaction"`
	RelationshipFatigue  float64 `json:"relationship_fatigue"`
	SharedGrowth         float64 `json:"shared_growth"`
}

type SharedRoutine struct {
	RoutineID         string   `json:"routine_id"`
	ParticipantIDs    []string `json:"participant_ids"`
	ActivityType      string   `json:"activity_type"`
	RepetitionCount   int      `json:"repetition_count"`
	Strength          float64  `json:"strength"`
	ImportanceA       float64  `json:"importance_a"`
	ImportanceB       float64  `json:"importance_b"`
	SharedRecognition bool     `json:"shared_recognition"`
	LastCompletedAt   int64    `json:"last_completed_at"`
}

type SharedMilestone struct {
	MilestoneID   string   `json:"milestone_id"`
	ParticipantIDs []string `json:"participant_ids"`
	Category      string   `json:"category"` // FirstEncounter, RelationshipConfirmation, MutualSupport, etc.
	OccurredAt    int64    `json:"occurred_at"`
	Summary       string   `json:"summary"`
	ImportanceA   float64  `json:"importance_a"`
	ImportanceB   float64  `json:"importance_b"`
	MemoryStrength float64 `json:"memory_strength"`
}

// LongTermRelationState holds directional long-term dynamics for ActorID -> TargetID.
type LongTermRelationState struct {
	ActorID                 string            `json:"actor_id"`
	TargetID                string            `json:"target_id"`
	Passion                 float64           `json:"passion"`
	RomanticLove            float64           `json:"romantic_love"`
	CompanionateLove        float64           `json:"companionate_love"`
	Intimacy                float64           `json:"intimacy"`
	Trust                   float64           `json:"trust"`
	Attachment              float64           `json:"attachment"`
	Commitment              float64           `json:"commitment"`
	Novelty                 float64           `json:"novelty"`
	Habituation             float64           `json:"habituation"`
	Comfort                 float64           `json:"comfort"`
	RelationshipRoutine     float64           `json:"relationship_routine"`
	RelationshipBoredom     float64           `json:"relationship_boredom"`
	SharedGrowth            float64           `json:"shared_growth"`
	SelfExpansion           float64           `json:"self_expansion"`
	IdealSelfSupport        float64           `json:"ideal_self_support"`
	RelationshipFatigue     float64           `json:"relationship_fatigue"`
	ExternalStressSpillover float64           `json:"external_stress_spillover"`
	MomentarySatisfaction   float64           `json:"momentary_satisfaction"`
	DailySatisfaction       float64           `json:"daily_satisfaction"`
	WeeklySatisfaction      float64           `json:"weekly_satisfaction"`
	LongTermSatisfaction    float64           `json:"long_term_satisfaction"`
	PerceivedWeIdentity     float64           `json:"perceived_we_identity"`
	IndependentSelfCont     float64           `json:"independent_self_continuity"`
	LearnedExpectation      float64           `json:"learned_expectation"`
	MaintenanceCount        int               `json:"maintenance_count"`
	QualityTimeHours        float64           `json:"quality_time_hours"`
	Triangle                LoveTriangle      `json:"triangle"`
	Phase                   RelationshipPhase `json:"phase"`
	PhaseChangedDay         int               `json:"phase_changed_day"`
	Trajectory              []TrajectoryPoint `json:"trajectory,omitempty"`
	LastUpdatedAt           int64             `json:"last_updated_at"`
}
