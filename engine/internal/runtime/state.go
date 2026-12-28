package runtime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/event"
	"between-mountains/engine/internal/relationship"
	"between-mountains/engine/internal/storage"
)

const (
	EngineVersion = "0.2.0-m1.2"
	ConfigVersion = 1
)

type RuntimeState string

const (
	StateCreated   RuntimeState = "Created"
	StateReady     RuntimeState = "Ready"
	StateRunning   RuntimeState = "Running"
	StatePaused    RuntimeState = "Paused"
	StateSaving    RuntimeState = "Saving"
	StateRestoring RuntimeState = "Restoring"
	StateCompleted RuntimeState = "Completed"
	StateFailed    RuntimeState = "Failed"
	StateClosed    RuntimeState = "Closed"
)

var (
	ErrInvalidStateTransition    = errors.New("invalid runtime state transition")
	ErrSimulationAlreadyRunning  = errors.New("simulation already running for this world")
	ErrWorldPaused               = errors.New("world is paused")
	ErrWorldClosed               = errors.New("world session is closed")
)

type Progress struct {
	State            RuntimeState `json:"state"`
	TargetSeconds    int64        `json:"target_seconds"`
	CompletedSeconds int64        `json:"completed_seconds"`
	Fraction         float64      `json:"fraction"`
	ElapsedMs        float64      `json:"elapsed_ms"`
	Running          bool         `json:"running"`
}

type ConfigSnapshot struct {
	EngineVersion string        `json:"engine_version"`
	ConfigVersion int           `json:"config_version"`
	WorldID       string        `json:"world_id"`
	WorldName     string        `json:"world_name"`
	Seed          int64         `json:"seed"`
	Population    int           `json:"population"`
	CreatedAtUnix int64         `json:"created_at_unix"`
	Bundle        config.Bundle `json:"bundle"`
}

func NewConfigSnapshot(worldID, worldName string, bundle config.Bundle) ConfigSnapshot {
	bCopy := bundle
	bCopy.RootDir = ""
	bCopy.World.World.ID = worldID
	bCopy.World.World.Name = worldName
	return ConfigSnapshot{
		EngineVersion: EngineVersion,
		ConfigVersion: ConfigVersion,
		WorldID:       worldID,
		WorldName:     worldName,
		Seed:          bCopy.World.World.Seed,
		Population:    len(bCopy.Characters),
		CreatedAtUnix: time.Now().Unix(),
		Bundle:        bCopy,
	}
}

func SaveConfigSnapshot(path string, snap ConfigSnapshot) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}

func LoadConfigSnapshot(path string) (*ConfigSnapshot, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var snap ConfigSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return nil, fmt.Errorf("decode config snapshot: %w", err)
	}
	return &snap, nil
}

// SimulationRuntime defines the unified runtime contract shared by CLI,
// Godot HTTP/WS, Headless Simulation, iOS Mobile Bridge, and future Remote Runtime.
type SimulationRuntime interface {
	WorldID() string
	State() RuntimeState
	Start() error
	Pause() error
	Resume() error
	Stop() error
	StepOnce(simDt float64) error
	AdvanceBy(ctx context.Context, seconds int64, tickSec float64) error
	RunUntilWorldTime(ctx context.Context, targetWorldSec int64, tickSec float64) error
	Cancel()
	GetProgress() Progress
	SaveCheckpoint(snapType storage.SnapshotType) error
	RestoreLatest() error
	GetWorldState() app.WorldStateView
	GetRelationships() []relationship.Relationship
	GetEvents(limit int) []event.Event
	GetMetrics() map[string]any
	Close() error
}

// RemoteRuntime reserves the transport-agnostic RPC surface for M2+ remote engines.
type RemoteRuntime interface {
	SimulationRuntime
	Endpoint() string
	IsConnected() bool
}
