package storage

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"

	"between-mountains/engine/internal/event"
	"between-mountains/engine/internal/relationship"
)

const SchemaVersion = 1

type SnapshotType string

const (
	SnapshotRuntimeCheckpoint SnapshotType = "RuntimeCheckpoint"
	SnapshotAutomatic         SnapshotType = "AutomaticSnapshot"
	SnapshotMilestone         SnapshotType = "MilestoneSnapshot"
	SnapshotManual            SnapshotType = "ManualSnapshot"
)

type SnapshotRetentionPolicy struct {
	KeepRuntimeCheckpoints int   `json:"keep_runtime_checkpoints"`
	KeepAutomatic          int   `json:"keep_automatic"`
	KeepMilestones         int   `json:"keep_milestones"`
	KeepManual             int   `json:"keep_manual"` // 0 = keep all manual snapshots
	MaxDBBytes             int64 `json:"max_db_bytes"`
}

func DefaultSnapshotRetentionPolicy() SnapshotRetentionPolicy {
	return SnapshotRetentionPolicy{
		KeepRuntimeCheckpoints: 3,
		KeepAutomatic:          5,
		KeepMilestones:         10,
		KeepManual:             0,
		MaxDBBytes:             64 * 1024 * 1024, // 64 MiB soft cap triggers WAL checkpoint
	}
}

type DailyCountersSnapshot struct {
	TodayInteractions      int `json:"today_interactions"`
	TodayFirstMeetings     int `json:"today_first_meetings"`
	TodayPositiveEvents    int `json:"today_positive_events"`
	TodayNegativeEvents    int `json:"today_negative_events"`
	TodayRejections        int `json:"today_rejections"`
	TodayCommitments       int `json:"today_commitments"`
	TodayMissedCommitments int `json:"today_missed_commitments"`
}

type WorldSnapshot struct {
	WorldID          string                 `json:"world_id"`
	WorldName        string                 `json:"world_name"`
	WorldSeconds     int64                  `json:"world_seconds"`
	TimeScale        float64                `json:"time_scale"`
	Paused           bool                   `json:"paused"`
	Weather          string                 `json:"weather"`
	Seed             int64                  `json:"seed"`
	RNGCalls         int64                  `json:"rng_calls"`
	EventSeq         int64                  `json:"event_seq"`
	MapVersion       int                    `json:"map_version"`
	LastPerceptionAt int64                  `json:"last_perception_at,omitempty"`
	LastMetaAt       int64                  `json:"last_meta_at,omitempty"`
	ActionSeq        int64                  `json:"action_seq,omitempty"`
	PathFails        int64                  `json:"path_fails,omitempty"`
	DailyStats       *DailyCountersSnapshot `json:"daily_stats,omitempty"`
	PerceptionsJSON  json.RawMessage        `json:"perceptions,omitempty"`
	AgentsJSON       json.RawMessage        `json:"agents"`
	RelationshipsJSON json.RawMessage `json:"relationships,omitempty"`
	InteractionsJSON  json.RawMessage `json:"interactions,omitempty"`
	CommitmentsJSON   json.RawMessage `json:"commitments,omitempty"`
	MemoriesJSON      json.RawMessage `json:"memories,omitempty"`
	PsychologyJSON    json.RawMessage `json:"psychology,omitempty"`
	AttractionJSON    json.RawMessage `json:"attraction,omitempty"`
	MetacognitionJSON json.RawMessage `json:"metacognition,omitempty"`
	ExperienceJSON    json.RawMessage `json:"experience,omitempty"`
	RelCognitionJSON  json.RawMessage `json:"rel_cognition,omitempty"`
	CourtshipJSON     json.RawMessage `json:"courtship,omitempty"`
	IntimacyJSON      json.RawMessage `json:"intimacy,omitempty"`
	ConsentJSON       json.RawMessage `json:"consent,omitempty"`
	IntimateFormsJSON json.RawMessage `json:"intimate_forms,omitempty"`
	RelStructuresJSON json.RawMessage `json:"rel_structures,omitempty"`
	PostIntimacyJSON  json.RawMessage `json:"post_intimacy,omitempty"`
	SocialInfoJSON    json.RawMessage `json:"social_info,omitempty"`
	LongTermJSON      json.RawMessage `json:"long_term,omitempty"`
	ConflictJSON      json.RawMessage `json:"conflict,omitempty"`
	GoalsJSON         json.RawMessage `json:"goals,omitempty"`
	PlanningJSON      json.RawMessage `json:"planning,omitempty"`
	GroupsJSON        json.RawMessage `json:"groups,omitempty"`
	PsychSexualJSON   json.RawMessage `json:"psychsexual,omitempty"`
	PrivateSpaceJSON  json.RawMessage `json:"private_space,omitempty"`
	LivingJSON        json.RawMessage `json:"living,omitempty"`
}

type SQLiteStore struct {
	db   *sql.DB
	path string
}

func OpenSQLite(dbPath string) (*SQLiteStore, error) {
	if dbPath != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
			return nil, fmt.Errorf("mkdir db dir: %w", err)
		}
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	// Configure WAL & busy timeout
	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA synchronous=NORMAL;",
		"PRAGMA busy_timeout=5000;",
		"PRAGMA foreign_keys=ON;",
	}
	for _, p := range pragmas {
		if _, err := db.Exec(p); err != nil {
			_ = db.Close()
			return nil, fmt.Errorf("exec %s: %w", p, err)
		}
	}

	s := &SQLiteStore{db: db, path: dbPath}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *SQLiteStore) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

func (s *SQLiteStore) DBSizeBytes() int64 {
	if s.path == ":memory:" {
		return 0
	}
	st, err := os.Stat(s.path)
	if err != nil {
		return 0
	}
	return st.Size()
}

func (s *SQLiteStore) migrate() error {
	ddl := `
CREATE TABLE IF NOT EXISTS metadata (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS worlds (
	world_id TEXT PRIMARY KEY,
	name TEXT NOT NULL,
	seed INTEGER NOT NULL,
	world_seconds INTEGER NOT NULL,
	time_scale REAL NOT NULL,
	paused INTEGER NOT NULL,
	weather TEXT NOT NULL,
	updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS agents (
	agent_id TEXT PRIMARY KEY,
	world_id TEXT NOT NULL,
	name TEXT NOT NULL,
	age INTEGER NOT NULL,
	occupation TEXT NOT NULL,
	home_id TEXT NOT NULL,
	workplace_id TEXT NOT NULL,
	personality_json TEXT NOT NULL,
	appearance_json TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS agent_states (
	agent_id TEXT PRIMARY KEY,
	world_time INTEGER NOT NULL,
	x REAL NOT NULL,
	y REAL NOT NULL,
	indoors INTEGER NOT NULL,
	building_id TEXT,
	needs_json TEXT NOT NULL,
	emotions_json TEXT NOT NULL,
	current_action_json TEXT
);

CREATE TABLE IF NOT EXISTS actions (
	action_id TEXT PRIMARY KEY,
	agent_id TEXT NOT NULL,
	action_type TEXT NOT NULL,
	target TEXT NOT NULL,
	start_time INTEGER NOT NULL,
	end_time INTEGER NOT NULL,
	status TEXT NOT NULL,
	reason TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS events (
	event_id TEXT PRIMARY KEY,
	sequence INTEGER NOT NULL,
	world_id TEXT NOT NULL,
	world_time INTEGER NOT NULL,
	event_type TEXT NOT NULL,
	actor_ids_json TEXT NOT NULL,
	location_json TEXT NOT NULL,
	summary TEXT NOT NULL,
	payload_json TEXT,
	cause_ids_json TEXT
);
CREATE INDEX IF NOT EXISTS idx_events_seq ON events(sequence);

CREATE TABLE IF NOT EXISTS snapshots (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	world_id TEXT NOT NULL,
	world_seconds INTEGER NOT NULL,
	event_seq INTEGER NOT NULL,
	snapshot_json TEXT NOT NULL,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Phase 3-5 tables
CREATE TABLE IF NOT EXISTS relationships (
	source_id TEXT NOT NULL,
	target_id TEXT NOT NULL,
	data_json TEXT NOT NULL,
	PRIMARY KEY (source_id, target_id)
);
CREATE TABLE IF NOT EXISTS relationship_changes (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	event_id TEXT NOT NULL,
	source_id TEXT NOT NULL,
	target_id TEXT NOT NULL,
	dimension TEXT NOT NULL,
	old_value REAL NOT NULL,
	new_value REAL NOT NULL,
	delta REAL NOT NULL,
	reason TEXT NOT NULL,
	world_time INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS relationship_daily_snapshots (
	day INTEGER NOT NULL,
	source_id TEXT NOT NULL,
	target_id TEXT NOT NULL,
	affection REAL NOT NULL,
	trust REAL NOT NULL,
	respect REAL NOT NULL,
	attraction REAL NOT NULL,
	familiarity REAL NOT NULL,
	jealousy REAL NOT NULL,
	PRIMARY KEY (day, source_id, target_id)
);
CREATE TABLE IF NOT EXISTS interactions (
	interaction_id TEXT PRIMARY KEY,
	world_time INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS interaction_participants (
	interaction_id TEXT NOT NULL,
	agent_id TEXT NOT NULL,
	PRIMARY KEY (interaction_id, agent_id)
);
CREATE TABLE IF NOT EXISTS conversation_turns (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	interaction_id TEXT NOT NULL,
	turn_index INTEGER NOT NULL,
	speaker_id TEXT NOT NULL,
	topic TEXT NOT NULL,
	tone TEXT NOT NULL,
	summary TEXT NOT NULL,
	world_time INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS social_memories (
	memory_id TEXT PRIMARY KEY,
	owner_id TEXT NOT NULL,
	event_id TEXT NOT NULL,
	mem_type TEXT NOT NULL,
	world_time INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS commitments (
	commitment_id TEXT PRIMARY KEY,
	scheduled_time INTEGER NOT NULL,
	status TEXT NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS observations (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	observer_id TEXT NOT NULL,
	event_id TEXT NOT NULL,
	world_time INTEGER NOT NULL,
	summary TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS social_statistics (
	day INTEGER PRIMARY KEY,
	data_json TEXT NOT NULL
);

-- Phase 3.5A Psychology tables
CREATE TABLE IF NOT EXISTS psychological_states (
	agent_id TEXT PRIMARY KEY,
	world_time INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS self_dimensions (
	agent_id TEXT NOT NULL,
	dimension_id TEXT NOT NULL,
	actual REAL NOT NULL,
	ideal REAL NOT NULL,
	ought REAL NOT NULL,
	presented REAL NOT NULL,
	updated_at INTEGER NOT NULL,
	PRIMARY KEY (agent_id, dimension_id)
);
CREATE TABLE IF NOT EXISTS reflected_evaluations (
	agent_id TEXT NOT NULL,
	observer_id TEXT NOT NULL,
	dimension_id TEXT NOT NULL,
	value REAL NOT NULL,
	confidence REAL NOT NULL,
	updated_at INTEGER NOT NULL,
	PRIMARY KEY (agent_id, observer_id, dimension_id)
);
CREATE TABLE IF NOT EXISTS self_history (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	agent_id TEXT NOT NULL,
	dimension_id TEXT NOT NULL,
	old_value REAL NOT NULL,
	new_value REAL NOT NULL,
	reason TEXT NOT NULL,
	world_time INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS event_interpretations (
	id TEXT PRIMARY KEY,
	event_id TEXT NOT NULL,
	agent_id TEXT NOT NULL,
	hypothesis TEXT NOT NULL,
	confidence REAL NOT NULL,
	world_time INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS event_appraisals (
	id TEXT PRIMARY KEY,
	event_id TEXT NOT NULL,
	agent_id TEXT NOT NULL,
	data_json TEXT NOT NULL,
	world_time INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS event_attributions (
	id TEXT PRIMARY KEY,
	event_id TEXT NOT NULL,
	agent_id TEXT NOT NULL,
	data_json TEXT NOT NULL,
	world_time INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS emotion_episodes (
	id TEXT PRIMARY KEY,
	agent_id TEXT NOT NULL,
	emotion_type TEXT NOT NULL,
	target_id TEXT,
	intensity REAL NOT NULL,
	updated_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS emotion_history (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	agent_id TEXT NOT NULL,
	emotion_type TEXT NOT NULL,
	intensity REAL NOT NULL,
	world_time INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS mood_history (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	agent_id TEXT NOT NULL,
	valence REAL NOT NULL,
	arousal REAL NOT NULL,
	dominance REAL NOT NULL,
	world_time INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS psychological_conflicts (
	id TEXT PRIMARY KEY,
	agent_id TEXT NOT NULL,
	conflict_type TEXT NOT NULL,
	tension REAL NOT NULL,
	created_at INTEGER NOT NULL,
	resolved_at INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS psychological_traces (
	id TEXT PRIMARY KEY,
	agent_id TEXT NOT NULL,
	event_id TEXT NOT NULL,
	world_time INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_psych_traces_agent ON psychological_traces(agent_id, world_time);
CREATE TABLE IF NOT EXISTS psychology_daily_snapshots (
	day INTEGER NOT NULL,
	agent_id TEXT NOT NULL,
	data_json TEXT NOT NULL,
	PRIMARY KEY (day, agent_id)
);

-- Phase 3.5B-1 Drives, Sexual Psychology, Identity & Preferences tables
CREATE TABLE IF NOT EXISTS drive_profiles (
	agent_id TEXT PRIMARY KEY,
	world_time INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sexual_psychology (
	agent_id TEXT PRIMARY KEY,
	world_time INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS identity_profiles (
	agent_id TEXT PRIMARY KEY,
	world_time INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS attraction_preferences (
	agent_id TEXT PRIMARY KEY,
	world_time INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS drive_conflicts (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	agent_id TEXT NOT NULL,
	drive_a TEXT NOT NULL,
	drive_b TEXT NOT NULL,
	intensity REAL NOT NULL,
	world_time INTEGER NOT NULL
);

-- Phase 3.5B-2 Multi-Dimensional Attraction tables
CREATE TABLE IF NOT EXISTS attraction_states (
	observer_id TEXT NOT NULL,
	target_id TEXT NOT NULL,
	world_time INTEGER NOT NULL,
	data_json TEXT NOT NULL,
	PRIMARY KEY (observer_id, target_id)
);
CREATE TABLE IF NOT EXISTS perceived_agent_profiles (
	observer_id TEXT NOT NULL,
	target_id TEXT NOT NULL,
	world_time INTEGER NOT NULL,
	data_json TEXT NOT NULL,
	PRIMARY KEY (observer_id, target_id)
);

-- Phase 3.5B-3 Metacognition, Dissonance & Self-Deception tables
CREATE TABLE IF NOT EXISTS metacognition_states (
	agent_id TEXT PRIMARY KEY,
	world_time INTEGER NOT NULL,
	data_json TEXT NOT NULL
);

-- Phase 3.5B-4 Experience Learning, Habits, Milestones & Preference Evolution
CREATE TABLE IF NOT EXISTS experience_records (
	experience_id TEXT PRIMARY KEY,
	agent_id TEXT NOT NULL,
	world_time INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS life_milestones (
	milestone_id TEXT PRIMARY KEY,
	agent_id TEXT NOT NULL,
	occurred_at INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS habit_records (
	agent_id TEXT NOT NULL,
	habit_key TEXT NOT NULL,
	strength REAL NOT NULL,
	updated_at INTEGER NOT NULL,
	PRIMARY KEY (agent_id, habit_key)
);

-- Phase 3.5C-1 Relationship Cognition tables
CREATE TABLE IF NOT EXISTS relationship_pairs (
	pair_id TEXT PRIMARY KEY,
	agent_a TEXT NOT NULL,
	agent_b TEXT NOT NULL,
	updated_at INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS relationship_agreements (
	agreement_id TEXT PRIMARY KEY,
	pair_id TEXT NOT NULL,
	status TEXT NOT NULL,
	updated_at INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS relationship_boundaries (
	owner_id TEXT NOT NULL,
	target_id TEXT NOT NULL,
	boundary_type TEXT NOT NULL,
	data_json TEXT NOT NULL,
	PRIMARY KEY (owner_id, target_id, boundary_type)
);
CREATE TABLE IF NOT EXISTS third_party_beliefs (
	pair_id TEXT NOT NULL,
	observer_id TEXT NOT NULL,
	updated_at INTEGER NOT NULL,
	data_json TEXT NOT NULL,
	PRIMARY KEY (pair_id, observer_id)
);

-- Phase 3.5C-2 Courtship & Romantic Signaling tables
CREATE TABLE IF NOT EXISTS courtship_states (
	actor_id TEXT NOT NULL,
	target_id TEXT NOT NULL,
	updated_at INTEGER NOT NULL,
	data_json TEXT NOT NULL,
	PRIMARY KEY (actor_id, target_id)
);
CREATE TABLE IF NOT EXISTS courtship_invitations (
	invitation_id TEXT PRIMARY KEY,
	sender_id TEXT NOT NULL,
	status TEXT NOT NULL,
	proposed_time INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS courtship_rejections (
	rejection_id TEXT PRIMARY KEY,
	rejector_id TEXT NOT NULL,
	target_id TEXT NOT NULL,
	scope TEXT NOT NULL,
	active INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS courtship_signals (
	signal_id TEXT PRIMARY KEY,
	actor_id TEXT NOT NULL,
	recipient_id TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	data_json TEXT NOT NULL
);

-- Phase 3.5C-3A Intimacy Psychology & Emotional Coupling tables
CREATE TABLE IF NOT EXISTS intimacy_profiles (
	agent_id TEXT PRIMARY KEY,
	is_adult INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS target_intimacy_states (
	actor_id TEXT NOT NULL,
	target_id TEXT NOT NULL,
	updated_at INTEGER NOT NULL,
	data_json TEXT NOT NULL,
	PRIMARY KEY (actor_id, target_id)
);
CREATE TABLE IF NOT EXISTS coupling_traces (
	actor_id TEXT NOT NULL,
	target_id TEXT NOT NULL,
	rule_name TEXT NOT NULL,
	contribution REAL NOT NULL,
	PRIMARY KEY (actor_id, target_id, rule_name)
);

-- Phase 3.5C-3B Autonomy, Willingness & Mutual Consent tables
CREATE TABLE IF NOT EXISTS autonomy_profiles (
	agent_id TEXT PRIMARY KEY,
	is_adult INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS willingness_states (
	agent_id TEXT NOT NULL,
	counterparty_id TEXT NOT NULL,
	scope TEXT NOT NULL,
	evaluated_at INTEGER NOT NULL,
	data_json TEXT NOT NULL,
	PRIMARY KEY (agent_id, counterparty_id, scope)
);
CREATE TABLE IF NOT EXISTS consent_contexts (
	interaction_id TEXT PRIMARY KEY,
	current_status TEXT NOT NULL,
	context_version INTEGER NOT NULL,
	valid_until INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS consent_revocations (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	interaction_id TEXT NOT NULL,
	actor_id TEXT NOT NULL,
	revoked_at INTEGER NOT NULL,
	reason TEXT NOT NULL
);

-- Phase 3.5C-3C Intimate Relationship Forms & Timelines tables
CREATE TABLE IF NOT EXISTS relationship_structures (
	pair_id TEXT PRIMARY KEY,
	partnership_status TEXT NOT NULL,
	updated_at INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS intimate_experiences (
	experience_id TEXT PRIMARY KEY,
	experience_type TEXT NOT NULL,
	current_status TEXT NOT NULL,
	completed_at INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS relationship_timelines (
	timeline_entry_id TEXT PRIMARY KEY,
	pair_id TEXT NOT NULL,
	timeline_kind TEXT NOT NULL,
	occurred_at INTEGER NOT NULL,
	data_json TEXT NOT NULL
);

-- Phase 3.5C-3D Relationship Structures & Multi-Partner Network tables
CREATE TABLE IF NOT EXISTS network_agreements (
	agreement_id TEXT PRIMARY KEY,
	structure_type TEXT NOT NULL,
	status TEXT NOT NULL,
	version INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS structure_profiles (
	agent_id TEXT PRIMARY KEY,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS resource_allocations (
	agent_id TEXT PRIMARY KEY,
	remaining_hours REAL NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS agreement_assessments (
	assessment_id TEXT PRIMARY KEY,
	event_id TEXT NOT NULL,
	status TEXT NOT NULL,
	occurred_at INTEGER NOT NULL,
	data_json TEXT NOT NULL
);

-- Phase 3.5C-3E Post-Intimacy Psychology & Delayed Evaluation tables
CREATE TABLE IF NOT EXISTS post_intimacy_states (
	experience_id TEXT NOT NULL,
	agent_id TEXT NOT NULL,
	evaluation_stage TEXT NOT NULL,
	last_evaluated_at INTEGER NOT NULL,
	data_json TEXT NOT NULL,
	PRIMARY KEY (experience_id, agent_id)
);
CREATE TABLE IF NOT EXISTS delayed_eval_queue (
	task_id TEXT PRIMARY KEY,
	due_at INTEGER NOT NULL,
	data_json TEXT NOT NULL
);

-- Phase 3.5C-3F Social Information, Secrets & Reputation tables
CREATE TABLE IF NOT EXISTS social_propositions (
	proposition_id TEXT PRIMARY KEY,
	predicate TEXT NOT NULL,
	visibility TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS agent_beliefs (
	agent_id TEXT NOT NULL,
	proposition_id TEXT NOT NULL,
	belief_strength REAL NOT NULL,
	confidence REAL NOT NULL,
	data_json TEXT NOT NULL,
	PRIMARY KEY (agent_id, proposition_id)
);
CREATE TABLE IF NOT EXISTS secret_records (
	secret_id TEXT PRIMARY KEY,
	secret_type TEXT NOT NULL,
	privacy_scope TEXT NOT NULL,
	status TEXT NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS reputation_records (
	observer_id TEXT NOT NULL,
	target_id TEXT NOT NULL,
	group_id TEXT NOT NULL,
	updated_at INTEGER NOT NULL,
	data_json TEXT NOT NULL,
	PRIMARY KEY (observer_id, target_id, group_id)
);

-- Phase 3.5C-4A Long-Term Relationship Maintenance & Passion Dynamics tables
CREATE TABLE IF NOT EXISTS long_term_relations (
	actor_id TEXT NOT NULL,
	target_id TEXT NOT NULL,
	phase TEXT NOT NULL,
	updated_at INTEGER NOT NULL,
	data_json TEXT NOT NULL,
	PRIMARY KEY (actor_id, target_id)
);
CREATE TABLE IF NOT EXISTS shared_routines (
	routine_id TEXT PRIMARY KEY,
	activity_type TEXT NOT NULL,
	repetition_count INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS shared_milestones (
	milestone_id TEXT PRIMARY KEY,
	category TEXT NOT NULL,
	occurred_at INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS conflict_episodes (
	episode_id TEXT PRIMARY KEY,
	pair_key TEXT NOT NULL,
	stage TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS grievance_memories (
	grievance_id TEXT PRIMARY KEY,
	pair_key TEXT NOT NULL,
	holder_id TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS apology_records (
	apology_id TEXT PRIMARY KEY,
	episode_id TEXT NOT NULL,
	sender_id TEXT NOT NULL,
	receiver_id TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS repair_commitments (
	commitment_id TEXT PRIMARY KEY,
	episode_id TEXT NOT NULL,
	promiser_id TEXT NOT NULL,
	due_at INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS life_goals (
	goal_id TEXT PRIMARY KEY,
	owner_id TEXT NOT NULL,
	goal_level INTEGER NOT NULL,
	status TEXT NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS goal_tasks (
	task_id TEXT PRIMARY KEY,
	owner_id TEXT NOT NULL,
	project_id TEXT NOT NULL,
	status TEXT NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS goal_evidence (
	evidence_id TEXT PRIMARY KEY,
	owner_id TEXT NOT NULL,
	goal_id TEXT NOT NULL,
	created_at INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS goal_artifacts (
	artifact_id TEXT PRIMARY KEY,
	owner_id TEXT NOT NULL,
	project_id TEXT NOT NULL,
	status TEXT NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS schedule_entries (
	entry_id TEXT PRIMARY KEY,
	agent_id TEXT NOT NULL,
	source_type TEXT NOT NULL,
	preferred_start INTEGER NOT NULL,
	status TEXT NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS social_groups (
	group_id TEXT PRIMARY KEY,
	creation_time INTEGER NOT NULL,
	active INTEGER NOT NULL,
	data_json TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS memories (
	memory_id TEXT PRIMARY KEY,
	agent_id TEXT NOT NULL,
	world_time INTEGER NOT NULL,
	kind TEXT NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS interactions (
	interaction_id TEXT PRIMARY KEY,
	world_time INTEGER NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS beliefs (
	belief_id TEXT PRIMARY KEY,
	agent_id TEXT NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS llm_requests (
	request_id TEXT PRIMARY KEY,
	agent_id TEXT NOT NULL,
	world_time INTEGER NOT NULL,
	status TEXT NOT NULL,
	data_json TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS token_usage (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	real_date TEXT NOT NULL,
	world_day INTEGER NOT NULL,
	input_tokens INTEGER NOT NULL,
	output_tokens INTEGER NOT NULL,
	cost REAL NOT NULL
);
`
	if _, err := s.db.Exec(ddl); err != nil {
		return fmt.Errorf("migrate schema: %w", err)
	}
	if err := s.ensureColumn("snapshots", "snapshot_type", "TEXT NOT NULL DEFAULT 'AutomaticSnapshot'"); err != nil {
		return fmt.Errorf("migrate snapshots.snapshot_type: %w", err)
	}
	_, err := s.db.Exec(`INSERT OR REPLACE INTO metadata(key, value) VALUES('schema_version', ?)`, fmt.Sprintf("%d", SchemaVersion))
	return err
}

func (s *SQLiteStore) ensureColumn(table, column, colDef string) error {
	rows, err := s.db.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		if name == column {
			return nil
		}
	}
	_, err = s.db.Exec(fmt.Sprintf("ALTER TABLE %s ADD COLUMN %s %s", table, column, colDef))
	return err
}

func (s *SQLiteStore) SaveSnapshot(snap WorldSnapshot) error {
	if err := s.SaveSnapshotWithType(snap, SnapshotAutomatic); err != nil {
		return err
	}
	_, _ = s.PruneSnapshots(snap.WorldID, DefaultSnapshotRetentionPolicy())
	return nil
}

func (s *SQLiteStore) SaveSnapshotWithType(snap WorldSnapshot, snapType SnapshotType) error {
	if snapType == "" {
		snapType = SnapshotAutomatic
	}
	raw, err := json.Marshal(snap)
	if err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	pausedInt := 0
	if snap.Paused {
		pausedInt = 1
	}
	if _, err := tx.Exec(`
		INSERT OR REPLACE INTO worlds(world_id, name, seed, world_seconds, time_scale, paused, weather, updated_at)
		VALUES(?, ?, ?, ?, ?, ?, ?, CURRENT_TIMESTAMP)`,
		snap.WorldID, snap.WorldName, snap.Seed, snap.WorldSeconds, snap.TimeScale, pausedInt, snap.Weather,
	); err != nil {
		return err
	}

	if _, err := tx.Exec(`
		INSERT INTO snapshots(world_id, world_seconds, event_seq, snapshot_json, snapshot_type)
		VALUES(?, ?, ?, ?, ?)`,
		snap.WorldID, snap.WorldSeconds, snap.EventSeq, string(raw), string(snapType),
	); err != nil {
		return err
	}

	return tx.Commit()
}

// PruneSnapshots enforces tiered snapshot retention while never deleting the latest snapshot
// overall or any ManualSnapshot (unless KeepManual > 0).
func (s *SQLiteStore) PruneSnapshots(worldID string, policy SnapshotRetentionPolicy) (int64, error) {
	var latestID int64
	if err := s.db.QueryRow(`SELECT COALESCE(MAX(id), 0) FROM snapshots WHERE world_id = ?`, worldID).Scan(&latestID); err != nil {
		return 0, err
	}
	if latestID == 0 {
		return 0, nil
	}

	limits := map[SnapshotType]int{
		SnapshotRuntimeCheckpoint: policy.KeepRuntimeCheckpoints,
		SnapshotAutomatic:         policy.KeepAutomatic,
		SnapshotMilestone:         policy.KeepMilestones,
		SnapshotManual:            policy.KeepManual,
	}

	var totalDeleted int64
	for st, keep := range limits {
		if keep <= 0 {
			continue
		}
		res, err := s.db.Exec(`
			DELETE FROM snapshots
			WHERE world_id = ?
			  AND snapshot_type = ?
			  AND id != ?
			  AND id NOT IN (
				SELECT id FROM snapshots
				WHERE world_id = ? AND snapshot_type = ?
				ORDER BY id DESC LIMIT ?
			  )`, worldID, string(st), latestID, worldID, string(st), keep)
		if err != nil {
			return totalDeleted, err
		}
		if n, err := res.RowsAffected(); err == nil {
			totalDeleted += n
		}
	}

	if totalDeleted > 0 || (policy.MaxDBBytes > 0 && s.DBSizeBytes() > policy.MaxDBBytes) {
		_, _ = s.db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`)
	}
	return totalDeleted, nil
}

func (s *SQLiteStore) SnapshotCounts(worldID string) (map[SnapshotType]int, error) {
	rows, err := s.db.Query(`SELECT snapshot_type, COUNT(*) FROM snapshots WHERE world_id = ? GROUP BY snapshot_type`, worldID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[SnapshotType]int)
	for rows.Next() {
		var st string
		var cnt int
		if err := rows.Scan(&st, &cnt); err != nil {
			return nil, err
		}
		out[SnapshotType(st)] = cnt
	}
	return out, nil
}

func (s *SQLiteStore) UpdateLatestSnapshotType(worldID string, snapType SnapshotType) error {
	_, err := s.db.Exec(`
		UPDATE snapshots SET snapshot_type = ?
		WHERE id = (SELECT MAX(id) FROM snapshots WHERE world_id = ?)`,
		string(snapType), worldID)
	return err
}

func (s *SQLiteStore) WALCheckpointTruncate() error {
	_, err := s.db.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`)
	return err
}

func (s *SQLiteStore) GetMetadata(key string) (string, error) {
	var val string
	err := s.db.QueryRow(`SELECT value FROM metadata WHERE key = ?`, key).Scan(&val)
	if err == sql.ErrNoRows {
		return "", nil
	}
	return val, err
}

func (s *SQLiteStore) SetMetadata(key, value string) error {
	_, err := s.db.Exec(`INSERT OR REPLACE INTO metadata(key, value) VALUES(?, ?)`, key, value)
	return err
}

func (s *SQLiteStore) RetagWorldID(oldWorldID, newWorldID, newWorldName string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.Exec(`UPDATE worlds SET world_id = ?, name = ? WHERE world_id = ?`, newWorldID, newWorldName, oldWorldID); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE snapshots SET world_id = ? WHERE world_id = ?`, newWorldID, oldWorldID); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE agents SET world_id = ? WHERE world_id = ?`, newWorldID, oldWorldID); err != nil {
		return err
	}
	if _, err := tx.Exec(`UPDATE events SET world_id = ? WHERE world_id = ?`, newWorldID, oldWorldID); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *SQLiteStore) LoadLatestSnapshot(worldID string) (*WorldSnapshot, error) {
	row := s.db.QueryRow(`
		SELECT snapshot_json FROM snapshots
		WHERE world_id = ?
		ORDER BY id DESC LIMIT 1`, worldID)
	var raw string
	if err := row.Scan(&raw); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}
	var snap WorldSnapshot
	if err := json.Unmarshal([]byte(raw), &snap); err != nil {
		return nil, err
	}
	return &snap, nil
}

func (s *SQLiteStore) SaveEvents(events []event.Event) error {
	if len(events) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	stmt, err := tx.Prepare(`
		INSERT OR IGNORE INTO events(event_id, sequence, world_id, world_time, event_type, actor_ids_json, location_json, summary, payload_json, cause_ids_json)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, ev := range events {
		actors, _ := json.Marshal(ev.ActorIDs)
		loc, _ := json.Marshal(ev.Location)
		payload, _ := json.Marshal(ev.Payload)
		causes, _ := json.Marshal(ev.CauseEventIDs)
		if _, err := stmt.Exec(
			ev.EventID, ev.Sequence, ev.WorldID, ev.WorldTime, string(ev.EventType),
			string(actors), string(loc), ev.Summary, string(payload), string(causes),
		); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *SQLiteStore) SaveDailyRelationshipSnapshots(snaps []relationship.DailySnapshot) error {
	if len(snaps) == 0 {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	stmt, err := tx.Prepare(`
		INSERT OR REPLACE INTO relationship_daily_snapshots(day, source_id, target_id, affection, trust, respect, attraction, familiarity, jealousy)
		VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	if err != nil {
		return err
	}
	defer stmt.Close()
	for _, sn := range snaps {
		if _, err := stmt.Exec(sn.Day, sn.SourceID, sn.TargetID, sn.Affection, sn.Trust, sn.Respect, sn.Attraction, sn.Familiarity, sn.Jealousy); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *SQLiteStore) CountEvents() int64 {
	var cnt int64
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM events`).Scan(&cnt)
	return cnt
}

func (s *SQLiteStore) QueryEvents(worldID string, offset, limit int, actorFilter, locationFilter string) ([]event.Event, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := s.db.Query(`
		SELECT event_id, sequence, world_id, world_time, event_type, actor_ids_json, location_json, summary, payload_json, cause_ids_json
		FROM events
		WHERE world_id = ?
		ORDER BY sequence DESC
		LIMIT ? OFFSET ?`, worldID, limit*4, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanEvents(rows, actorFilter, locationFilter, limit)
}

func (s *SQLiteStore) QueryEventsByTimeRange(worldID string, startTime, endTime int64) ([]event.Event, error) {
	rows, err := s.db.Query(`
		SELECT event_id, sequence, world_id, world_time, event_type, actor_ids_json, location_json, summary, payload_json, cause_ids_json
		FROM events
		WHERE world_id = ? AND world_time >= ? AND world_time < ?
		ORDER BY sequence ASC
		LIMIT 500`, worldID, startTime, endTime)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanEvents(rows, "", "", 500)
}

func scanEvents(rows *sql.Rows, actorFilter, locationFilter string, limit int) ([]event.Event, error) {
	var out []event.Event
	for rows.Next() {
		var ev event.Event
		var actorsRaw, locRaw string
		var payloadRaw, causeRaw sql.NullString
		if err := rows.Scan(&ev.EventID, &ev.Sequence, &ev.WorldID, &ev.WorldTime, &ev.EventType, &actorsRaw, &locRaw, &ev.Summary, &payloadRaw, &causeRaw); err != nil {
			return nil, err
		}
		_ = json.Unmarshal([]byte(actorsRaw), &ev.ActorIDs)
		_ = json.Unmarshal([]byte(locRaw), &ev.Location)
		if payloadRaw.Valid && payloadRaw.String != "" {
			_ = json.Unmarshal([]byte(payloadRaw.String), &ev.Payload)
		}
		if causeRaw.Valid && causeRaw.String != "" {
			_ = json.Unmarshal([]byte(causeRaw.String), &ev.CauseEventIDs)
		}
		if actorFilter != "" {
			matched := false
			for _, a := range ev.ActorIDs {
				if a == actorFilter {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		if locationFilter != "" && ev.Location.Target != locationFilter {
			continue
		}
		out = append(out, ev)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out, nil
}
