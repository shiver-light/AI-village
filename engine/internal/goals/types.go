package goals

import "between-mountains/engine/internal/behavior"

// GoalLevel represents the 6-tier hierarchy (Level 0 Values .. Level 5 Actions).
type GoalLevel int

const (
	LevelValue     GoalLevel = 0
	LevelLifeGoal  GoalLevel = 1
	LevelProject   GoalLevel = 2
	LevelMilestone GoalLevel = 3
	LevelTask      GoalLevel = 4
	LevelAction    GoalLevel = 5
)

// GoalSemantics distinguishes achievement, maintenance, development, and exploration goals.
type GoalSemantics string

const (
	SemanticsAchievement GoalSemantics = "achievement"
	SemanticsMaintenance GoalSemantics = "maintenance"
	SemanticsDevelopment GoalSemantics = "development"
	SemanticsExploration GoalSemantics = "exploration"
)

// GoalSource traces where a goal originated.
type GoalSource string

const (
	SourceInitialProfile      GoalSource = "initial_profile"
	SourcePersonalInterest    GoalSource = "personal_interest"
	SourceCurrentNeed         GoalSource = "current_need"
	SourceObservedOpportunity GoalSource = "observed_opportunity"
	SourcePriorExperience     GoalSource = "prior_experience"
	SourceDiscoveredProblem   GoalSource = "discovered_problem"
	SourceGoalCompletion      GoalSource = "goal_completion"
	SourceLegacyMigration     GoalSource = "legacy_migration"
)

// GoalStatus defines the legal lifecycle states of a Goal.
type GoalStatus string

const (
	GoalProposed  GoalStatus = "proposed"
	GoalAccepted  GoalStatus = "accepted"
	GoalActive    GoalStatus = "active"
	GoalBlocked   GoalStatus = "blocked"
	GoalSuspended GoalStatus = "suspended"
	GoalCompleted GoalStatus = "completed"
	GoalFailed    GoalStatus = "failed"
	GoalAbandoned GoalStatus = "abandoned"
	GoalArchived  GoalStatus = "archived"
)

// TaskStatus defines the lifecycle states of an executable Task.
type TaskStatus string

const (
	TaskPending   TaskStatus = "pending"
	TaskAvailable TaskStatus = "available"
	TaskSelected  TaskStatus = "selected"
	TaskExecuting TaskStatus = "executing"
	TaskPaused    TaskStatus = "paused"
	TaskBlocked   TaskStatus = "blocked"
	TaskCompleted TaskStatus = "completed"
	TaskFailed    TaskStatus = "failed"
	TaskCancelled TaskStatus = "cancelled"
)

// BlockedReason explains why a goal or task cannot currently advance.
type BlockedReason string

const (
	BlockNone                   BlockedReason = ""
	BlockMissingResource        BlockedReason = "missing_resource"
	BlockMissingLocation        BlockedReason = "missing_location"
	BlockMissingCapability      BlockedReason = "missing_capability"
	BlockLocationClosed         BlockedReason = "location_closed"
	BlockTargetUnavailable      BlockedReason = "target_unavailable"
	BlockInsufficientEnergy     BlockedReason = "insufficient_energy"
	BlockInsufficientInfo       BlockedReason = "insufficient_information"
	BlockPrerequisiteIncomplete BlockedReason = "prerequisite_incomplete"
	BlockUnreachable            BlockedReason = "unreachable"
	BlockInterrupted            BlockedReason = "interrupted"
	BlockWorldFeatureUnavailable BlockedReason = "world_feature_unavailable"
)

// EvidenceType enumerates verifiable real-world evidence produced by actions.
type EvidenceType string

const (
	EvLocationVisited         EvidenceType = "location_visited"
	EvNewLocationDiscovered   EvidenceType = "new_location_discovered"
	EvObservationCompleted    EvidenceType = "observation_completed"
	EvMaterialCollected       EvidenceType = "material_collected"
	EvReadingSessionCompleted EvidenceType = "reading_session_completed"
	EvProductiveTimeRecorded  EvidenceType = "productive_time_recorded"
	EvDraftCreated            EvidenceType = "draft_created"
	EvDraftRevised            EvidenceType = "draft_revised"
	EvArtifactCreated         EvidenceType = "artifact_created"
	EvProjectReviewed         EvidenceType = "project_reviewed"
	EvTaskCompleted           EvidenceType = "task_completed"
)

// ArtifactType enumerates lightweight structured personal outcomes.
type ArtifactType string

const (
	ArtObservationNote   ArtifactType = "observation_note"
	ArtPhotographRecord  ArtifactType = "photograph_record"
	ArtWrittenDraft      ArtifactType = "written_draft"
	ArtIllustrationDraft ArtifactType = "illustration_draft"
	ArtDesignDraft       ArtifactType = "design_draft"
	ArtResearchNote      ArtifactType = "research_note"
	ArtCollectedMaterial ArtifactType = "collected_material"
	ArtProjectDocument   ArtifactType = "project_document"
	ArtGardenPlan        ArtifactType = "garden_plan"
	ArtEditedCollection  ArtifactType = "edited_collection"
)

// ArtifactStatus tracks the lifecycle of an Artifact.
type ArtifactStatus string

const (
	ArtDraft      ArtifactStatus = "draft"
	ArtInProgress ArtifactStatus = "in_progress"
	ArtCompleted  ArtifactStatus = "completed"
	ArtRevised    ArtifactStatus = "revised"
	ArtArchived   ArtifactStatus = "archived"
)

// Goal represents a node in the 6-level Goal Hierarchy (Value, LifeGoal, Project, Milestone).
type Goal struct {
	ID                           string        `json:"id"`
	OwnerAgentID                 string        `json:"owner_agent_id"`
	ParentGoalID                 string        `json:"parent_goal_id,omitempty"`
	TemplateID                   string        `json:"template_id,omitempty"`
	GoalType                     GoalSemantics `json:"goal_type"`
	GoalLevel                    GoalLevel     `json:"goal_level"`
	Category                     string        `json:"category"`
	Title                        string        `json:"title"`
	Description                  string        `json:"description"`
	Source                       GoalSource    `json:"source"`
	Status                       GoalStatus    `json:"status"`
	BaseImportance               float64       `json:"base_importance"`
	CurrentPriority              float64       `json:"current_priority"`
	PersonalMeaning              float64       `json:"personal_meaning"`
	Commitment                   float64       `json:"commitment"`
	ExpectedDifficulty           float64       `json:"expected_difficulty"`
	ExpectedSuccessProbability   float64       `json:"expected_success_probability"`
	CreatedAt                    int64         `json:"created_at"`
	ActivatedAt                  int64         `json:"activated_at,omitempty"`
	LastProgressAt               int64         `json:"last_progress_at,omitempty"`
	CompletedAt                  int64         `json:"completed_at,omitempty"`
	Progress                     float64       `json:"progress"`
	RequiredCount                int           `json:"required_count"`
	CompletedCount               int           `json:"completed_count"`
	ArtifactType                 ArtifactType  `json:"artifact_type,omitempty"`
	ChildGoalIDs                 []string      `json:"child_goal_ids,omitempty"`
	EvidenceIDs                  []string      `json:"evidence_ids,omitempty"`
	BlockedReason                BlockedReason `json:"blocked_reason,omitempty"`
	BlockedUntil                 int64         `json:"blocked_until,omitempty"`
	SuspensionReason             string        `json:"suspension_reason,omitempty"`
	CompletionReason             string        `json:"completion_reason,omitempty"`
	RewardSettled                bool          `json:"reward_settled"`
	UnmappedLegacy               bool          `json:"unmapped_legacy,omitempty"`
	SubjectiveSatisfaction       float64       `json:"subjective_satisfaction,omitempty"`
}

// Task represents an executable Level-4 task tied to a Milestone and Project.
type Task struct {
	ID                string              `json:"id"`
	OwnerAgentID      string              `json:"owner_agent_id"`
	LifeGoalID        string              `json:"life_goal_id"`
	ProjectID         string              `json:"project_id"`
	MilestoneID       string              `json:"milestone_id"`
	TaskType          string              `json:"task_type"`
	Title             string              `json:"title"`
	Status            TaskStatus          `json:"status"`
	ActionType        behavior.ActionType `json:"action_type"`
	TargetLocationID  string              `json:"target_location_id"`
	RequiredDuration  int64               `json:"required_duration"`
	CompletedDuration int64               `json:"completed_duration"`
	RequiredEvidence  EvidenceType        `json:"required_evidence"`
	CollectedEvidence []string            `json:"collected_evidence,omitempty"`
	Dependencies      []string            `json:"dependencies,omitempty"`
	AttemptCount      int                 `json:"attempt_count"`
	LastAttemptAt     int64               `json:"last_attempt_at,omitempty"`
	BlockedReason     BlockedReason       `json:"blocked_reason,omitempty"`
	BlockedUntil      int64               `json:"blocked_until,omitempty"`
	FailureReason     string              `json:"failure_reason,omitempty"`
	ArtifactID        string              `json:"artifact_id,omitempty"`
	CreatedAt         int64               `json:"created_at"`
	CompletedAt       int64               `json:"completed_at,omitempty"`
}

// GoalEvidence records verifiable proof of real execution.
type GoalEvidence struct {
	EvidenceID       string       `json:"evidence_id"`
	OwnerAgentID     string       `json:"owner_agent_id"`
	GoalID           string       `json:"goal_id"`
	TaskID           string       `json:"task_id"`
	ActionInstanceID string       `json:"action_instance_id"`
	WorldEventID     string       `json:"world_event_id,omitempty"`
	EvidenceType     EvidenceType `json:"evidence_type"`
	CreatedAt        int64        `json:"created_at"`
	LocationID       string       `json:"location_id"`
	Quantity         float64      `json:"quantity"`
	Quality          float64      `json:"quality"`
	ArtifactID       string       `json:"artifact_id,omitempty"`
}

// Artifact represents a structured outcome created or revised through real work.
type Artifact struct {
	ID                    string         `json:"id"`
	OwnerAgentID          string         `json:"owner_agent_id"`
	ProjectID             string         `json:"project_id"`
	ArtifactType          ArtifactType   `json:"artifact_type"`
	Title                 string         `json:"title"`
	Status                ArtifactStatus `json:"status"`
	CreatedAt             int64          `json:"created_at"`
	UpdatedAt             int64          `json:"updated_at"`
	SourceEvidenceIDs     []string       `json:"source_evidence_ids,omitempty"`
	WorkSessions          int            `json:"work_sessions"`
	EffectiveWorkDuration int64          `json:"effective_work_duration"`
	RevisionCount         int            `json:"revision_count"`
	QualityScore          float64        `json:"quality_score"`
}

// GoalHistoryEntry tracks lifecycle transitions for Godot and audit inspection.
type GoalHistoryEntry struct {
	WorldTime int64  `json:"world_time"`
	GoalID    string `json:"goal_id"`
	Event     string `json:"event"`
	Detail    string `json:"detail"`
}

// GoalTraceRecord links a goal-driven action from LifeGoal down to Evidence and Artifact.
type GoalTraceRecord struct {
	WorldTime        int64  `json:"world_time"`
	AgentID          string `json:"agent_id"`
	LifeGoalID       string `json:"life_goal_id"`
	ProjectID        string `json:"project_id"`
	MilestoneID      string `json:"milestone_id"`
	TaskID           string `json:"task_id"`
	ActionInstanceID string `json:"action_instance_id"`
	WorldEventID     string `json:"world_event_id,omitempty"`
	EvidenceID       string `json:"evidence_id,omitempty"`
	ArtifactID       string `json:"artifact_id,omitempty"`
	Summary          string `json:"summary"`
}

// GoalActionCandidate is returned to the Behavior Utility AI evaluator.
type GoalActionCandidate struct {
	TaskID           string
	LifeGoalID       string
	ProjectID        string
	MilestoneID      string
	ActionType       behavior.ActionType
	TargetLocationID string
	DurationSec      int64
	Reason           string
	GoalContribution float64
}

// AgentGoalStats summarizes goal metrics for one agent.
type AgentGoalStats struct {
	AgentID                string  `json:"agent_id"`
	ActiveGoalCount        int     `json:"active_goal_count"`
	CompletedGoalCount     int     `json:"completed_goal_count"`
	BlockedGoalCount       int     `json:"blocked_goal_count"`
	SuspendedGoalCount     int     `json:"suspended_goal_count"`
	TaskCompletionCount    int     `json:"task_completion_count"`
	TaskInterruptionCount  int     `json:"task_interruption_count"`
	TaskFailureCount       int     `json:"task_failure_count"`
	ProductiveTimeSec      int64   `json:"productive_time_sec"`
	ArtifactCount          int     `json:"artifact_count"`
	UniqueEvidenceCount    int     `json:"unique_evidence_count"`
	DuplicateEvidenceCount int     `json:"duplicate_evidence_count"`
	InvalidProgressCount   int     `json:"invalid_progress_count"`
	GoalActionCount        int     `json:"goal_action_count"`
	GoalUtilitySum         float64 `json:"goal_utility_sum"`
}

// WorldGoalStats aggregates goal metrics across all agents.
type WorldGoalStats struct {
	TotalGoals             int `json:"total_goals"`
	ActiveGoals            int `json:"active_goals"`
	CompletedGoals         int `json:"completed_goals"`
	BlockedGoals           int `json:"blocked_goals"`
	SuspendedGoals         int `json:"suspended_goals"`
	TotalTasks             int `json:"total_tasks"`
	CompletedTasks         int `json:"completed_tasks"`
	BlockedTasks           int `json:"blocked_tasks"`
	TotalArtifacts         int `json:"total_artifacts"`
	CompletedArtifacts     int `json:"completed_artifacts"`
	UniqueEvidenceCount    int `json:"unique_evidence_count"`
	DuplicateEvidenceCount int `json:"duplicate_evidence_count"`
	InvalidProgressCount   int `json:"invalid_progress_count"`
	TotalGoalActions       int `json:"total_goal_actions"`
}
