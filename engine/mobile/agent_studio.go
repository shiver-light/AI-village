package mobile

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"

	"between-mountains/engine/internal/agentlib"
	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/storage"
)

func (m *MicrocosmManager) ensureAgentLibLocked() (*agentlib.AgentLibrary, error) {
	if m.agLib == nil {
		lib, err := agentlib.NewAgentLibrary(filepath.Join(m.dataRoot, "agents"), m.configRoot)
		if err != nil {
			return nil, err
		}
		m.agLib = lib
	}
	return m.agLib, nil
}

func (m *MicrocosmManager) ListAgentLibraryJSON(query string) (string, error) {
	m.mu.Lock()
	lib, err := m.ensureAgentLibLocked()
	m.mu.Unlock()
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(lib.List(query))
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func (m *MicrocosmManager) SaveAgentProfileJSON(profileJSON string) (string, error) {
	var p agentlib.AgentProfile
	if err := json.Unmarshal([]byte(profileJSON), &p); err != nil {
		return "", err
	}
	m.mu.Lock()
	lib, err := m.ensureAgentLibLocked()
	m.mu.Unlock()
	if err != nil {
		return "", err
	}
	if err := lib.Save(p); err != nil {
		return "", err
	}
	if saved, ok := lib.Get(p.ID); ok {
		p = saved
	}
	raw, _ := json.Marshal(p)
	return string(raw), nil
}

func (m *MicrocosmManager) CloneAgentProfile(srcID, newID, newName string) (string, error) {
	m.mu.Lock()
	lib, err := m.ensureAgentLibLocked()
	m.mu.Unlock()
	if err != nil {
		return "", err
	}
	p, err := lib.Clone(srcID, newID, newName)
	if err != nil {
		return "", err
	}
	raw, _ := json.Marshal(p)
	return string(raw), nil
}

func (m *MicrocosmManager) DeleteAgentProfile(id string) error {
	m.mu.Lock()
	lib, err := m.ensureAgentLibLocked()
	m.mu.Unlock()
	if err != nil {
		return err
	}
	return lib.Delete(id)
}

func (m *MicrocosmManager) GenerateAgentBatchJSON(reqJSON string) (string, error) {
	var req agentlib.BatchGenerateRequest
	if err := json.Unmarshal([]byte(reqJSON), &req); err != nil {
		return "", err
	}
	list, err := agentlib.GenerateBatch(req)
	if err != nil {
		return "", err
	}
	raw, _ := json.Marshal(list)
	return string(raw), nil
}

func (m *MicrocosmManager) ListAgentPresetsJSON() (string, error) {
	raw, _ := json.Marshal(agentlib.BuiltInPresets())
	return string(raw), nil
}

func (m *MicrocosmManager) GetAgentSchemaJSON() (string, error) {
	raw, _ := json.Marshal(agentlib.GetParameterSchema())
	return string(raw), nil
}

func (m *MicrocosmManager) ValidateAgentProfileJSON(profileJSON string) (string, error) {
	var p agentlib.AgentProfile
	if err := json.Unmarshal([]byte(profileJSON), &p); err != nil {
		return "", err
	}
	if err := agentlib.ValidateAgentProfile(p); err != nil {
		raw, _ := json.Marshal(map[string]any{"valid": false, "error": err.Error()})
		return string(raw), nil
	}
	return `{"valid":true}`, nil
}

func (m *MicrocosmManager) ImportAgentsData(rawData, format string) (string, error) {
	m.mu.Lock()
	lib, err := m.ensureAgentLibLocked()
	m.mu.Unlock()
	if err != nil {
		return "", err
	}
	var profiles []agentlib.AgentProfile
	if format == "json" {
		var single agentlib.AgentProfile
		if err := json.Unmarshal([]byte(rawData), &single); err != nil {
			return "", err
		}
		profiles = []agentlib.AgentProfile{single}
	} else {
		profiles, err = agentlib.ImportAgentsYAML([]byte(rawData))
		if err != nil {
			return "", err
		}
	}
	for _, p := range profiles {
		if err := lib.Save(p); err != nil {
			return "", err
		}
	}
	raw, _ := json.Marshal(profiles)
	return string(raw), nil
}

func (m *MicrocosmManager) ExportAgentData(id, format string) (string, error) {
	m.mu.Lock()
	lib, err := m.ensureAgentLibLocked()
	m.mu.Unlock()
	if err != nil {
		return "", err
	}
	p, ok := lib.Get(id)
	if !ok {
		return "", errors.New("agent not found")
	}
	if format == "json" {
		b, err := agentlib.ExportAgentJSON(p)
		return string(b), err
	}
	b, err := agentlib.ExportAgentYAML(p)
	return string(b), err
}

// AddAgentToWorldRequest adds an existing library profile or inline profile to a running world.
type AddAgentToWorldRequest struct {
	ProfileID string                 `json:"profile_id,omitempty"`
	Profile   *agentlib.AgentProfile `json:"profile,omitempty"`
}

func (m *MicrocosmManager) AddAgentToWorldJSON(worldID, requestJSON string) (string, error) {
	var req AddAgentToWorldRequest
	if err := json.Unmarshal([]byte(requestJSON), &req); err != nil {
		return "", fmt.Errorf("decode add agent request: %w", err)
	}
	var prof agentlib.AgentProfile
	if req.Profile != nil {
		prof = *req.Profile
		if prof.ProfileVersion <= 0 {
			prof.ProfileVersion = 1
		}
	} else if req.ProfileID != "" {
		m.mu.Lock()
		lib, err := m.ensureAgentLibLocked()
		m.mu.Unlock()
		if err != nil {
			return "", err
		}
		p, ok := lib.Get(req.ProfileID)
		if !ok {
			return "", fmt.Errorf("agent profile %q not found in library", req.ProfileID)
		}
		prof = p
	} else {
		return "", errors.New("profile_id or profile is required")
	}
	if err := agentlib.ValidateAgentProfile(prof); err != nil {
		return "", err
	}

	sess, err := m.wm.OpenWorld(worldID)
	if err != nil {
		return "", err
	}
	ch := prof.CharacterConfig
	meta := app.AgentInstanceMeta{
		SourceProfileID:     prof.ID,
		ProfileVersion:      prof.ProfileVersion,
		MotivationOverrides: prof.MotivationOverrides,
	}
	// If world already has an agent with the same ID, suffix a unique instance ID so the same profile can join safely if needed
	// (unless caller explicitly wants duplicate error? Actually unique instance ID per profile is super helpful, or if same profile_id is added twice).
	snap := sess.GetWorldState()
	for _, existing := range snap.Agents {
		if existing.ID == ch.ID {
			ch.ID = fmt.Sprintf("%s_%d", prof.ID, len(snap.Agents)+1)
			break
		}
	}
	if err := sess.AddAgent(ch, meta); err != nil {
		return "", err
	}
	_ = sess.SaveCheckpoint(storage.SnapshotManual)
	raw, _ := json.Marshal(sess.GetWorldState())
	return string(raw), nil
}

type GenerateAndAddRequest struct {
	Seed          int64  `json:"seed"`
	Preset        string `json:"preset,omitempty"`
	SaveToLibrary bool   `json:"save_to_library,omitempty"`
}

func (m *MicrocosmManager) GenerateAndAddAgentToWorldJSON(worldID, reqJSON string) (string, error) {
	var req GenerateAndAddRequest
	if reqJSON != "" {
		if err := json.Unmarshal([]byte(reqJSON), &req); err != nil {
			return "", fmt.Errorf("decode generate request: %w", err)
		}
	}
	sess, err := m.wm.OpenWorld(worldID)
	if err != nil {
		return "", err
	}
	snap := sess.GetWorldState()
	seed := req.Seed
	if seed == 0 {
		seed = snap.WorldSeconds + int64(len(snap.Agents)*977) + 1
	}
	batch, err := agentlib.GenerateBatch(agentlib.BatchGenerateRequest{
		Count:    1,
		Seed:     seed,
		PresetID: req.Preset,
		MinAge:   20,
		MaxAge:   45,
	})
	if err != nil || len(batch) == 0 {
		return "", fmt.Errorf("generate agent failed: %v", err)
	}
	prof := batch[0]
	prof.ID = fmt.Sprintf("resident_%d_%d", seed%100000, len(snap.Agents)+1)
	prof.ProfileVersion = 1
	if req.SaveToLibrary {
		m.mu.Lock()
		lib, lerr := m.ensureAgentLibLocked()
		m.mu.Unlock()
		if lerr == nil {
			_ = lib.Save(prof)
		}
	}
	meta := app.AgentInstanceMeta{
		SourceProfileID: prof.ID,
		ProfileVersion:  prof.ProfileVersion,
	}
	if err := sess.AddAgent(prof.CharacterConfig, meta); err != nil {
		return "", err
	}
	_ = sess.SaveCheckpoint(storage.SnapshotManual)
	raw, _ := json.Marshal(sess.GetWorldState())
	return string(raw), nil
}

func (m *MicrocosmManager) RemoveAgentFromWorld(worldID, agentID string) (string, error) {
	sess, err := m.wm.OpenWorld(worldID)
	if err != nil {
		return "", err
	}
	if err := sess.RemoveAgent(agentID); err != nil {
		return "", err
	}
	_ = sess.SaveCheckpoint(storage.SnapshotManual)
	raw, _ := json.Marshal(sess.GetWorldState())
	return string(raw), nil
}
