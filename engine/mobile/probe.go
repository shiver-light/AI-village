package mobile

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/storage"
)

const Version = "0.1.0-m0"

// Session encapsulates an isolated world engine and SQLite store instance
// so multiple sessions or tests do not share mutable global state.
type Session struct {
	mu       sync.Mutex
	engine   *app.Engine
	store    *storage.SQLiteStore
	dataRoot string
	dbPath   string
	steps    int64
}

var defaultSession = NewSession()

// NewSession creates a new isolated simulation session.
func NewSession() *Session {
	return &Session{}
}

// EngineVersion returns the mobile bridge and engine compatibility version.
func EngineVersion() string {
	return Version
}

// OpenWorld opens or initializes a world using the default session.
func OpenWorld(configRoot string, dataRoot string) error {
	return defaultSession.OpenWorld(configRoot, dataRoot)
}

// StepSimulation advances the default session by the given simulated seconds.
func StepSimulation(seconds int64) error {
	return defaultSession.StepSimulation(seconds)
}

// GetWorldStateJSON returns the current world state JSON from the default session.
func GetWorldStateJSON() (string, error) {
	return defaultSession.GetWorldStateJSON()
}

// GetAgentsJSON returns the current agents list JSON from the default session.
func GetAgentsJSON() (string, error) {
	return defaultSession.GetAgentsJSON()
}

// SaveCheckpoint persists a world snapshot to SQLite in the default session.
func SaveCheckpoint() error {
	return defaultSession.SaveCheckpoint()
}

// CloseWorld saves no extra state and closes the SQLite database and engine in the default session.
func CloseWorld() error {
	return defaultSession.CloseWorld()
}

// GetMemoryStatsJSON returns Go runtime memory and goroutine stats for the probe UI.
func GetMemoryStatsJSON() (string, error) {
	return defaultSession.GetMemoryStatsJSON()
}

// OpenWorld loads configs from configRoot, opens SQLite in dataRoot, and initializes/restores the engine.
func (s *Session) OpenWorld(configRoot string, dataRoot string) error {
	return s.OpenWorldWithOptions(configRoot, dataRoot, false, 0, 0)
}

// OpenWorldWithOptions opens a world with explicit newWorld, population cap (0 = config default), and seed (0 = config default).
func (s *Session) OpenWorldWithOptions(configRoot string, dataRoot string, newWorld bool, population int, seed int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.engine != nil || s.store != nil {
		return errors.New("world already open; call CloseWorld first")
	}
	if configRoot == "" {
		return errors.New("configRoot must not be empty")
	}
	if dataRoot == "" {
		return errors.New("dataRoot must not be empty")
	}

	resolvedRoot := configRoot
	if _, err := os.Stat(filepath.Join(resolvedRoot, "configs", "world.yaml")); err != nil {
		if _, err2 := os.Stat(filepath.Join(resolvedRoot, "world.yaml")); err2 == nil {
			resolvedRoot = filepath.Dir(resolvedRoot)
		}
	}

	cfg, err := config.LoadAll(resolvedRoot)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// Enforce offline/no-LLM mode on mobile M0 probe.
	cfg.LLM.LLM.Enabled = false
	cfg.LLM.LLM.Provider = "mock"
	if population > 0 && population < len(cfg.Characters) {
		cfg.Characters = cfg.Characters[:population]
	}
	if seed != 0 {
		cfg.World.World.Seed = seed
	}

	if err := os.MkdirAll(dataRoot, 0o755); err != nil {
		return fmt.Errorf("create dataRoot: %w", err)
	}
	dbPath := filepath.Join(dataRoot, "between_mountains.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		return fmt.Errorf("open sqlite: %w", err)
	}

	eng, err := app.NewEngine(cfg, store, newWorld)
	if err != nil {
		_ = store.Close()
		return fmt.Errorf("init engine: %w", err)
	}
	// Headless/mobile stepping advances explicitly via StepSim; keep Paused=false in snapshot.
	eng.SetPaused(false)

	s.engine = eng
	s.store = store
	s.dataRoot = dataRoot
	s.dbPath = dbPath
	s.steps = 0
	return nil
}

// StepSimulation advances the simulation by `seconds` using fixed 10s simulation ticks.
func (s *Session) StepSimulation(seconds int64) error {
	return s.StepSimulationWithTick(seconds, 10.0)
}

// StepSimulationWithTick advances the simulation by `seconds` using `tickSec` per step.
func (s *Session) StepSimulationWithTick(seconds int64, tickSec float64) error {
	s.mu.Lock()
	eng := s.engine
	s.mu.Unlock()
	if eng == nil {
		return errors.New("world is not open")
	}
	if seconds < 0 {
		return errors.New("seconds must be non-negative")
	}
	if tickSec <= 0 {
		tickSec = 10.0
	}

	remaining := float64(seconds)
	var executed int64
	for remaining > 1e-9 {
		dt := tickSec
		if remaining < dt {
			dt = remaining
		}
		eng.StepSim(dt)
		remaining -= dt
		executed++
	}

	s.mu.Lock()
	s.steps += executed
	s.mu.Unlock()
	return nil
}

// GetWorldStateJSON returns a compact JSON summary of the world state.
func (s *Session) GetWorldStateJSON() (string, error) {
	s.mu.Lock()
	eng := s.engine
	store := s.store
	steps := s.steps
	s.mu.Unlock()
	if eng == nil {
		return "", errors.New("world is not open")
	}

	view := eng.SnapshotView()
	var dbSize int64
	if store != nil {
		dbSize = store.DBSizeBytes()
	}
	out := struct {
		WorldID      string  `json:"world_id"`
		WorldName    string  `json:"world_name"`
		Day          int     `json:"day"`
		Date         string  `json:"date"`
		Time         string  `json:"time"`
		WorldSeconds int64   `json:"world_seconds"`
		Season       string  `json:"season"`
		Phase        string  `json:"phase"`
		Weather      string  `json:"weather"`
		Population   int     `json:"population"`
		EventSeq     int64   `json:"event_seq"`
		StepsRun     int64   `json:"steps_run"`
		DBSizeBytes  int64   `json:"db_size_bytes"`
		Seed         int64   `json:"seed"`
		RNGCalls     int64   `json:"rng_calls"`
		Paused       bool    `json:"paused"`
		TimeScale    float64 `json:"time_scale"`
	}{
		WorldID:      view.WorldID,
		WorldName:    view.WorldName,
		Day:          view.Day,
		Date:         view.Date,
		Time:         view.Time,
		WorldSeconds: view.WorldSeconds,
		Season:       string(view.Season),
		Phase:        string(view.Phase),
		Weather:      string(view.Weather),
		Population:   view.Population,
		EventSeq:     eng.Bus.Sequence(),
		StepsRun:     steps,
		DBSizeBytes:  dbSize,
		Seed:         eng.Seed,
		RNGCalls:     eng.RNGCalls,
		Paused:       view.Paused,
		TimeScale:    view.TimeScale,
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// GetAgentsJSON returns the current agents snapshot as a JSON array.
func (s *Session) GetAgentsJSON() (string, error) {
	s.mu.Lock()
	eng := s.engine
	s.mu.Unlock()
	if eng == nil {
		return "", errors.New("world is not open")
	}
	view := eng.SnapshotView()
	raw, err := json.Marshal(view.Agents)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// GetNormalizedSnapshotJSON returns the persisted WorldSnapshot JSON (excluding wall-clock metadata)
// for determinism and restore-consistency verification.
func (s *Session) GetNormalizedSnapshotJSON() (string, error) {
	s.mu.Lock()
	eng := s.engine
	store := s.store
	s.mu.Unlock()
	if eng == nil || store == nil {
		return "", errors.New("world or store is not open")
	}
	if err := eng.SaveSnapshot(); err != nil {
		return "", err
	}
	snap, err := store.LoadLatestSnapshot(eng.Cfg.World.World.ID)
	if err != nil {
		return "", err
	}
	if snap == nil {
		return "", errors.New("no snapshot found after SaveSnapshot")
	}
	raw, err := json.Marshal(snap)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// SaveCheckpoint saves a SQLite snapshot and returns nil on success.
func (s *Session) SaveCheckpoint() error {
	s.mu.Lock()
	eng := s.engine
	s.mu.Unlock()
	if eng == nil {
		return errors.New("world is not open")
	}
	return eng.SaveSnapshot()
}

// CloseWorld closes the SQLite store and detaches the engine.
func (s *Session) CloseWorld() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var err error
	if s.store != nil {
		err = s.store.Close()
		s.store = nil
	}
	s.engine = nil
	return err
}

// ResetData closes any open world and removes SQLite files in dataRoot.
func (s *Session) ResetData(dataRoot string) error {
	if err := s.CloseWorld(); err != nil {
		return err
	}
	if dataRoot == "" {
		return nil
	}
	for _, suffix := range []string{"", "-wal", "-shm"} {
		p := filepath.Join(dataRoot, "between_mountains.db"+suffix)
		if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

// GetMemoryStatsJSON returns Go runtime memory, GC, and goroutine counts as JSON.
func (s *Session) GetMemoryStatsJSON() (string, error) {
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	s.mu.Lock()
	dbSize := int64(0)
	if s.store != nil {
		dbSize = s.store.DBSizeBytes()
	}
	s.mu.Unlock()
	out := struct {
		HeapAllocBytes uint64 `json:"heap_alloc_bytes"`
		HeapSysBytes   uint64 `json:"heap_sys_bytes"`
		SysBytes       uint64 `json:"sys_bytes"`
		NumGC          uint32 `json:"num_gc"`
		PauseTotalNs   uint64 `json:"pause_total_ns"`
		Goroutines     int    `json:"goroutines"`
		DBSizeBytes    int64  `json:"db_size_bytes"`
		TimestampUnix  int64  `json:"timestamp_unix"`
	}{
		HeapAllocBytes: ms.HeapAlloc,
		HeapSysBytes:   ms.HeapSys,
		SysBytes:       ms.Sys,
		NumGC:          ms.NumGC,
		PauseTotalNs:   ms.PauseTotalNs,
		Goroutines:     runtime.NumGoroutine(),
		DBSizeBytes:    dbSize,
		TimestampUnix:  time.Now().Unix(),
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}
