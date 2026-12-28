package mobile

import (
	"context"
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
	simruntime "between-mountains/engine/internal/runtime"
	"between-mountains/engine/internal/scheduler"
	"between-mountains/engine/internal/storage"
	"between-mountains/engine/internal/template"
)

const Version = "0.2.0-m1.2"

// Session is a thin gomobile-compatible adapter over runtime.WorldSession.
type Session struct {
	mu       sync.Mutex
	rt       *simruntime.WorldSession
	sc       *scheduler.Scheduler
	dataRoot string
	dbPath   string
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

// CloseWorld closes the SQLite database and engine in the default session.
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

	if s.rt != nil {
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

	// Enforce offline/no-LLM mode on mobile probe.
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
	eng.SetPaused(false)

	cfgSnap := simruntime.NewConfigSnapshot(cfg.World.World.ID, cfg.World.World.Name, *cfg)
	s.rt = simruntime.NewWorldSession(cfg.World.World.ID, eng, store, cfg, &cfgSnap)
	s.dataRoot = dataRoot
	s.dbPath = dbPath
	return nil
}

// StepSimulation advances the simulation by `seconds` using fixed 10s simulation ticks.
func (s *Session) StepSimulation(seconds int64) error {
	return s.StepSimulationWithTick(seconds, 10.0)
}

// StepSimulationWithTick advances the simulation by `seconds` using `tickSec` per step.
func (s *Session) StepSimulationWithTick(seconds int64, tickSec float64) error {
	s.mu.Lock()
	rt := s.rt
	s.mu.Unlock()
	if rt == nil {
		return errors.New("world is not open")
	}
	return rt.AdvanceBy(context.Background(), seconds, tickSec)
}

// GetWorldStateJSON returns a compact JSON summary of the world state.
func (s *Session) GetWorldStateJSON() (string, error) {
	s.mu.Lock()
	rt := s.rt
	s.mu.Unlock()
	if rt == nil {
		return "", errors.New("world is not open")
	}

	eng := rt.Engine()
	store := rt.Store()
	view := rt.GetWorldState()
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
		StepsRun:     rt.StepsRun(),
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
	rt := s.rt
	s.mu.Unlock()
	if rt == nil {
		return "", errors.New("world is not open")
	}
	view := rt.GetWorldState()
	raw, err := json.Marshal(view.Agents)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// GetNormalizedSnapshotJSON returns the persisted WorldSnapshot JSON for determinism verification.
func (s *Session) GetNormalizedSnapshotJSON() (string, error) {
	s.mu.Lock()
	rt := s.rt
	s.mu.Unlock()
	if rt == nil {
		return "", errors.New("world or store is not open")
	}
	if err := rt.SaveCheckpoint(storage.SnapshotRuntimeCheckpoint); err != nil {
		return "", err
	}
	snap, err := rt.Store().LoadLatestSnapshot(rt.WorldID())
	if err != nil {
		return "", err
	}
	if snap == nil {
		return "", errors.New("no snapshot found after SaveCheckpoint")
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
	rt := s.rt
	s.mu.Unlock()
	if rt == nil {
		return errors.New("world is not open")
	}
	return rt.SaveCheckpoint(storage.SnapshotRuntimeCheckpoint)
}

// CloseWorld closes the SQLite store and detaches the engine.
func (s *Session) CloseWorld() error {
	s.mu.Lock()
	rt := s.rt
	s.rt = nil
	s.sc = nil
	s.mu.Unlock()
	if rt == nil {
		return nil
	}
	return rt.Close()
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
	rt := s.rt
	s.mu.Unlock()
	dbSize := int64(0)
	if rt != nil && rt.Store() != nil {
		dbSize = rt.Store().DBSizeBytes()
	}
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

// ListTemplatesJSON returns the available built-in world templates as JSON.
func ListTemplatesJSON() (string, error) {
	tm, err := template.NewTemplateManager("")
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(tm.ListTemplates())
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// OpenWorldFromTemplate instantiates a world from a built-in template in dataRoot.
func (s *Session) OpenWorldFromTemplate(configRoot, dataRoot, templateID string, population int, seed int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.rt != nil {
		return errors.New("world already open; call CloseWorld first")
	}
	resolvedRoot := configRoot
	if _, err := os.Stat(filepath.Join(resolvedRoot, "configs", "world.yaml")); err != nil {
		if _, err2 := os.Stat(filepath.Join(resolvedRoot, "world.yaml")); err2 == nil {
			resolvedRoot = filepath.Dir(resolvedRoot)
		}
	}
	tm, err := template.NewTemplateManager("")
	if err != nil {
		return err
	}
	wm, err := simruntime.NewWorldManager(filepath.Join(dataRoot, "worlds"))
	if err != nil {
		return err
	}
	rt, err := tm.InstantiateWorld(wm, template.InstantiateWorldRequest{
		TemplateID: templateID,
		WorldID:    templateID + "_mobile",
		ConfigRoot: resolvedRoot,
		Population: population,
		Seed:       seed,
	})
	if err != nil {
		_ = wm.CloseAll()
		return err
	}
	s.rt = rt
	s.dataRoot = dataRoot
	s.dbPath = filepath.Join(dataRoot, "worlds", templateID+"_mobile", "world.db")
	return nil
}
