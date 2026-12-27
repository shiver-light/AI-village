package app

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"between-mountains/engine/internal/event"
)

// RunManifest records immutable startup metadata for a simulation run.
type RunManifest struct {
	RunID            string `json:"run_id"`
	StartedAt        string `json:"started_at"`
	GitCommit        string `json:"git_commit"`
	CharactersConfig string `json:"characters_config"`
	Population       int    `json:"population"`
	PsychSexualMode  string `json:"psychsexual_mode"`
	Seed             int64  `json:"seed"`
	SnapshotSource   string `json:"snapshot_source"`
	LogDir           string `json:"log_dir"`
}

// PsychLogEntry captures one structured psychological observation record for an agent.
type PsychLogEntry struct {
	WorldTime        int64             `json:"world_time"`
	AgentID          string            `json:"agent_id"`
	AgentName        string            `json:"agent_name"`
	TargetID         string            `json:"target_id,omitempty"`
	Source           string            `json:"source"` // "runtime" | "village_adapter" | "decision"
	SES              float64           `json:"ses,omitempty"`
	SIS1             float64           `json:"sis1,omitempty"`
	SIS2             float64           `json:"sis2,omitempty"`
	APhys            float64           `json:"a_phys,omitempty"`
	AFree            float64           `json:"a_free,omitempty"`
	UFan             float64           `json:"u_fan,omitempty"`
	UAct             float64           `json:"u_act,omitempty"`
	ShameMode        string            `json:"shame_mode,omitempty"`
	Dependence       float64           `json:"dependence,omitempty"`
	CandidateIntents []string          `json:"candidate_intents,omitempty"`
	SelectedAction   string            `json:"selected_action,omitempty"`
	ConcreteID       string            `json:"concrete_id,omitempty"`
	BlockReason      string            `json:"block_reason,omitempty"`
	EvoEvent         string            `json:"evo_event,omitempty"`
	Emotions         map[string]float64 `json:"emotions,omitempty"`
	Summary          string            `json:"summary,omitempty"`
}

// RunLogger persists structured per-run JSONL logs under logs/runs/<run_id>/.
type RunLogger struct {
	mu       sync.Mutex
	dir      string
	manifest RunManifest

	eventsFile *os.File
	psychFile  *os.File
	interFile  *os.File
	relFile    *os.File

	recentPsych map[string][]PsychLogEntry
}

// NewRunLogger creates a new run log directory and writes run_manifest.json.
func NewRunLogger(baseDir string, manifest RunManifest) (*RunLogger, error) {
	if baseDir == "" {
		return nil, nil
	}
	runDir := filepath.Join(baseDir, "logs", "runs", manifest.RunID)
	if err := os.MkdirAll(runDir, 0o755); err != nil {
		return nil, fmt.Errorf("create run log dir: %w", err)
	}
	manifest.LogDir = runDir

	mBytes, err := json.MarshalIndent(manifest, "", "  ")
	if err == nil {
		_ = os.WriteFile(filepath.Join(runDir, "run_manifest.json"), mBytes, 0o644)
	}

	openAppend := func(name string) *os.File {
		f, _ := os.OpenFile(filepath.Join(runDir, name), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		return f
	}

	return &RunLogger{
		dir:         runDir,
		manifest:    manifest,
		eventsFile:  openAppend("events.jsonl"),
		psychFile:   openAppend("psych.jsonl"),
		interFile:   openAppend("interactions.jsonl"),
		relFile:     openAppend("relationships.jsonl"),
		recentPsych: make(map[string][]PsychLogEntry),
	}, nil
}

func (l *RunLogger) Manifest() RunManifest {
	if l == nil {
		return RunManifest{}
	}
	return l.manifest
}

func (l *RunLogger) LogEvent(ev event.Event) {
	if l == nil || l.eventsFile == nil {
		return
	}
	b, err := json.Marshal(ev)
	if err != nil {
		return
	}
	l.mu.Lock()
	_, _ = l.eventsFile.Write(append(b, '\n'))
	l.mu.Unlock()
}

func (l *RunLogger) LogPsych(entry PsychLogEntry) {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	list := append(l.recentPsych[entry.AgentID], entry)
	if len(list) > 60 {
		list = list[len(list)-60:]
	}
	l.recentPsych[entry.AgentID] = list
	if l.psychFile != nil {
		if b, err := json.Marshal(entry); err == nil {
			_, _ = l.psychFile.Write(append(b, '\n'))
		}
	}
}

func (l *RunLogger) RecentPsych(agentID string, limit int) []PsychLogEntry {
	if l == nil {
		return nil
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	list := l.recentPsych[agentID]
	if len(list) == 0 {
		return nil
	}
	if limit <= 0 || limit > len(list) {
		limit = len(list)
	}
	out := make([]PsychLogEntry, limit)
	copy(out, list[len(list)-limit:])
	return out
}

func (l *RunLogger) LogInteraction(kind string, payload any) {
	if l == nil || l.interFile == nil {
		return
	}
	rec := map[string]any{
		"ts":   time.Now().UTC().Format(time.RFC3339),
		"kind": kind,
		"data": payload,
	}
	if b, err := json.Marshal(rec); err == nil {
		l.mu.Lock()
		_, _ = l.interFile.Write(append(b, '\n'))
		l.mu.Unlock()
	}
}

func (l *RunLogger) LogRelationship(kind string, payload any) {
	if l == nil || l.relFile == nil {
		return
	}
	rec := map[string]any{
		"ts":   time.Now().UTC().Format(time.RFC3339),
		"kind": kind,
		"data": payload,
	}
	if b, err := json.Marshal(rec); err == nil {
		l.mu.Lock()
		_, _ = l.relFile.Write(append(b, '\n'))
		l.mu.Unlock()
	}
}

func (l *RunLogger) Close() {
	if l == nil {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, f := range []*os.File{l.eventsFile, l.psychFile, l.interFile, l.relFile} {
		if f != nil {
			_ = f.Close()
		}
	}
}

// InitRunLogger initializes per-run persistent JSONL logging on Engine.
func (e *Engine) InitRunLogger(baseDir, gitCommit, charsConfig string) error {
	psychMode := "disabled"
	if e.Cfg != nil && e.Cfg.PsychSexual.PsychSexual.Enabled {
		if e.Cfg.PsychSexual.PsychSexual.ShadowMode {
			psychMode = "shadow"
		} else {
			psychMode = "active"
		}
	}
	runID := fmt.Sprintf("run-%s-%d", time.Now().UTC().Format("20060102-150405"), e.Seed)
	manifest := RunManifest{
		RunID:            runID,
		StartedAt:        time.Now().UTC().Format(time.RFC3339),
		GitCommit:        gitCommit,
		CharactersConfig: charsConfig,
		Population:       len(e.Agents),
		PsychSexualMode:  psychMode,
		Seed:             e.Seed,
		SnapshotSource:   e.SnapshotSource,
	}
	rl, err := NewRunLogger(baseDir, manifest)
	if err != nil {
		e.RunMeta = manifest
		return err
	}
	e.mu.Lock()
	e.RunLogger = rl
	if rl != nil {
		e.RunMeta = rl.Manifest()
	} else {
		e.RunMeta = manifest
	}
	e.mu.Unlock()
	return nil
}

// CloseRunLogger flushes and closes open run log files.
func (e *Engine) CloseRunLogger() {
	if e != nil && e.RunLogger != nil {
		e.RunLogger.Close()
	}
}
