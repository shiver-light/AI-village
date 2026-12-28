package mobile

import (
	"encoding/json"
	"errors"
	"path/filepath"

	"between-mountains/engine/internal/agentlib"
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
