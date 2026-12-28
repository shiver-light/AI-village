package runtime

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/storage"
)

type WorldMetadata struct {
	WorldID       string `json:"world_id"`
	WorldName     string `json:"world_name"`
	Seed          int64  `json:"seed"`
	Population    int    `json:"population"`
	EngineVersion string `json:"engine_version"`
	ConfigVersion int    `json:"config_version"`
	CreatedAtUnix int64  `json:"created_at_unix"`
	UpdatedAtUnix int64  `json:"updated_at_unix"`
	IsOpen        bool   `json:"is_open"`
	State         string `json:"state,omitempty"`
}

type CreateWorldOptions struct {
	WorldID    string
	WorldName  string
	ConfigRoot string
	Bundle     *config.Bundle
	Population int
	Seed       int64
	DisableLLM bool
}

// WorldManager manages multiple isolated worlds, their ConfigSnapshots,
// SQLite databases, and active WorldSession instances.
type WorldManager struct {
	mu         sync.Mutex
	worldsRoot string
	sessions   map[string]*WorldSession
}

func NewWorldManager(worldsRoot string) (*WorldManager, error) {
	if worldsRoot == "" {
		return nil, errors.New("worldsRoot must not be empty")
	}
	if err := os.MkdirAll(worldsRoot, 0o755); err != nil {
		return nil, fmt.Errorf("create worldsRoot: %w", err)
	}
	return &WorldManager{
		worldsRoot: worldsRoot,
		sessions:   make(map[string]*WorldSession),
	}, nil
}

func (m *WorldManager) worldDir(worldID string) string {
	return filepath.Join(m.worldsRoot, worldID)
}

func (m *WorldManager) dbPath(worldID string) string {
	return filepath.Join(m.worldDir(worldID), "world.db")
}

func (m *WorldManager) configSnapPath(worldID string) string {
	return filepath.Join(m.worldDir(worldID), "config_snapshot.json")
}

func (m *WorldManager) metaPath(worldID string) string {
	return filepath.Join(m.worldDir(worldID), "meta.json")
}

func saveWorldMeta(path string, meta WorldMetadata) error {
	raw, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}

func loadWorldMeta(path string) (WorldMetadata, error) {
	var meta WorldMetadata
	raw, err := os.ReadFile(path)
	if err != nil {
		return meta, err
	}
	err = json.Unmarshal(raw, &meta)
	return meta, err
}

func (m *WorldManager) CreateWorld(opts CreateWorldOptions) (*WorldSession, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var bundle config.Bundle
	if opts.Bundle != nil {
		bundle = *opts.Bundle
	} else {
		if opts.ConfigRoot == "" {
			return nil, errors.New("ConfigRoot or Bundle is required")
		}
		loaded, err := config.LoadAll(opts.ConfigRoot)
		if err != nil {
			return nil, fmt.Errorf("load config: %w", err)
		}
		bundle = *loaded
	}

	worldID := opts.WorldID
	if worldID == "" {
		worldID = bundle.World.World.ID
	}
	if worldID == "" {
		worldID = fmt.Sprintf("world_%d", time.Now().UnixNano())
	}
	if _, exists := m.sessions[worldID]; exists {
		return nil, fmt.Errorf("world %q is already open", worldID)
	}
	if _, err := os.Stat(m.worldDir(worldID)); err == nil {
		return nil, fmt.Errorf("world %q already exists on disk", worldID)
	}

	worldName := opts.WorldName
	if worldName == "" {
		worldName = bundle.World.World.Name
	}
	if opts.Population > 0 && opts.Population < len(bundle.Characters) {
		chars := make([]config.CharacterConfig, opts.Population)
		copy(chars, bundle.Characters[:opts.Population])
		bundle.Characters = chars
	}
	if opts.Seed != 0 {
		bundle.World.World.Seed = opts.Seed
	}
	if opts.DisableLLM {
		bundle.LLM.LLM.Enabled = false
		bundle.LLM.LLM.Provider = "mock"
	}

	bundle.World.World.ID = worldID
	bundle.World.World.Name = worldName

	if err := os.MkdirAll(m.worldDir(worldID), 0o755); err != nil {
		return nil, err
	}

	cfgSnap := NewConfigSnapshot(worldID, worldName, bundle)
	if err := SaveConfigSnapshot(m.configSnapPath(worldID), cfgSnap); err != nil {
		return nil, err
	}

	meta := WorldMetadata{
		WorldID:       worldID,
		WorldName:     worldName,
		Seed:          cfgSnap.Seed,
		Population:    cfgSnap.Population,
		EngineVersion: cfgSnap.EngineVersion,
		ConfigVersion: cfgSnap.ConfigVersion,
		CreatedAtUnix: cfgSnap.CreatedAtUnix,
		UpdatedAtUnix: cfgSnap.CreatedAtUnix,
	}
	if err := saveWorldMeta(m.metaPath(worldID), meta); err != nil {
		return nil, err
	}

	store, err := storage.OpenSQLite(m.dbPath(worldID))
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	cfgCopy := cfgSnap.Bundle
	eng, err := app.NewEngine(&cfgCopy, store, true)
	if err != nil {
		_ = store.Close()
		return nil, fmt.Errorf("init engine: %w", err)
	}
	eng.SetPaused(false)

	sess := NewWorldSession(worldID, eng, store, &cfgCopy, &cfgSnap)
	m.sessions[worldID] = sess
	return sess, nil
}

func (m *WorldManager) OpenWorld(worldID string) (*WorldSession, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if sess, ok := m.sessions[worldID]; ok {
		return sess, nil
	}
	if _, err := os.Stat(m.worldDir(worldID)); err != nil {
		return nil, fmt.Errorf("world %q not found: %w", worldID, err)
	}

	cfgSnap, err := LoadConfigSnapshot(m.configSnapPath(worldID))
	if err != nil {
		return nil, fmt.Errorf("load config snapshot: %w", err)
	}
	store, err := storage.OpenSQLite(m.dbPath(worldID))
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	cfgCopy := cfgSnap.Bundle
	eng, err := app.NewEngine(&cfgCopy, store, false)
	if err != nil {
		_ = store.Close()
		return nil, fmt.Errorf("restore engine: %w", err)
	}

	sess := NewWorldSession(worldID, eng, store, &cfgCopy, cfgSnap)
	m.sessions[worldID] = sess
	return sess, nil
}

func (m *WorldManager) ListWorlds() ([]WorldMetadata, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	entries, err := os.ReadDir(m.worldsRoot)
	if err != nil {
		return nil, err
	}
	out := make([]WorldMetadata, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		id := e.Name()
		meta, err := loadWorldMeta(m.metaPath(id))
		if err != nil {
			continue
		}
		if sess, ok := m.sessions[id]; ok {
			meta.IsOpen = true
			meta.State = string(sess.State())
		}
		out = append(out, meta)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].WorldID < out[j].WorldID })
	return out, nil
}

func (m *WorldManager) RenameWorld(worldID, newName string) error {
	if newName == "" {
		return errors.New("newName must not be empty")
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	meta, err := loadWorldMeta(m.metaPath(worldID))
	if err != nil {
		return err
	}
	meta.WorldName = newName
	meta.UpdatedAtUnix = time.Now().Unix()
	if err := saveWorldMeta(m.metaPath(worldID), meta); err != nil {
		return err
	}

	if snap, err := LoadConfigSnapshot(m.configSnapPath(worldID)); err == nil {
		snap.WorldName = newName
		snap.Bundle.World.World.Name = newName
		_ = SaveConfigSnapshot(m.configSnapPath(worldID), *snap)
	}
	if sess, ok := m.sessions[worldID]; ok {
		sess.mu.Lock()
		if sess.cfg != nil {
			sess.cfg.World.World.Name = newName
		}
		if sess.cfgSnap != nil {
			sess.cfgSnap.WorldName = newName
		}
		sess.mu.Unlock()
	}
	return nil
}

func (m *WorldManager) CloseWorld(worldID string) error {
	m.mu.Lock()
	sess, ok := m.sessions[worldID]
	if ok {
		delete(m.sessions, worldID)
	}
	m.mu.Unlock()
	if !ok {
		return nil
	}
	return sess.Close()
}

func (m *WorldManager) DeleteWorld(worldID string) error {
	if err := m.CloseWorld(worldID); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return os.RemoveAll(m.worldDir(worldID))
}

func (m *WorldManager) CloneWorld(srcWorldID, newWorldID, newName string) (WorldMetadata, error) {
	if newWorldID == "" {
		return WorldMetadata{}, errors.New("newWorldID must not be empty")
	}

	m.mu.Lock()
	srcSess := m.sessions[srcWorldID]
	if _, err := os.Stat(m.worldDir(newWorldID)); err == nil {
		m.mu.Unlock()
		return WorldMetadata{}, fmt.Errorf("target world %q already exists", newWorldID)
	}
	m.mu.Unlock()

	if srcSess != nil {
		if err := srcSess.SaveCheckpoint(storage.SnapshotRuntimeCheckpoint); err != nil {
			return WorldMetadata{}, fmt.Errorf("checkpoint source world: %w", err)
		}
		if st := srcSess.Store(); st != nil {
			_ = st.WALCheckpointTruncate()
		}
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	snap, err := LoadConfigSnapshot(m.configSnapPath(srcWorldID))
	if err != nil {
		return WorldMetadata{}, fmt.Errorf("load source config snapshot: %w", err)
	}
	if newName == "" {
		newName = snap.WorldName + " (Clone)"
	}
	snap.WorldID = newWorldID
	snap.WorldName = newName
	snap.Bundle.World.World.ID = newWorldID
	snap.Bundle.World.World.Name = newName
	snap.CreatedAtUnix = time.Now().Unix()

	if err := os.MkdirAll(m.worldDir(newWorldID), 0o755); err != nil {
		return WorldMetadata{}, err
	}
	if err := SaveConfigSnapshot(m.configSnapPath(newWorldID), *snap); err != nil {
		return WorldMetadata{}, err
	}
	if err := copyFile(m.dbPath(srcWorldID), m.dbPath(newWorldID)); err != nil {
		return WorldMetadata{}, fmt.Errorf("copy world db: %w", err)
	}

	// Re-tag cloned DB rows to newWorldID so snapshots/worlds are isolated from srcWorldID.
	clonedStore, err := storage.OpenSQLite(m.dbPath(newWorldID))
	if err != nil {
		return WorldMetadata{}, err
	}
	err = clonedStore.RetagWorldID(srcWorldID, newWorldID, newName)
	_ = clonedStore.Close()
	if err != nil {
		return WorldMetadata{}, err
	}

	meta := WorldMetadata{
		WorldID:       newWorldID,
		WorldName:     newName,
		Seed:          snap.Seed,
		Population:    snap.Population,
		EngineVersion: snap.EngineVersion,
		ConfigVersion: snap.ConfigVersion,
		CreatedAtUnix: snap.CreatedAtUnix,
		UpdatedAtUnix: snap.CreatedAtUnix,
	}
	if err := saveWorldMeta(m.metaPath(newWorldID), meta); err != nil {
		return WorldMetadata{}, err
	}
	return meta, nil
}

func (m *WorldManager) CloseAll() error {
	m.mu.Lock()
	list := make([]*WorldSession, 0, len(m.sessions))
	for id, s := range m.sessions {
		list = append(list, s)
		delete(m.sessions, id)
	}
	m.mu.Unlock()

	var firstErr error
	for _, s := range list {
		if err := s.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}
