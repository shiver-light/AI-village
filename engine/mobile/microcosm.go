package mobile

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"sync"

	"between-mountains/engine/internal/agentlib"
	"between-mountains/engine/internal/config"
	simruntime "between-mountains/engine/internal/runtime"
	"between-mountains/engine/internal/storage"
	"between-mountains/engine/internal/template"
)

// MicrocosmManager wraps runtime.WorldManager and template.TemplateManager
// for the Microcosm iOS app without duplicating any simulation logic.
type MicrocosmManager struct {
	mu         sync.Mutex
	configRoot string
	dataRoot   string
	wm         *simruntime.WorldManager
	tm         *template.TemplateManager
	agLib      *agentlib.AgentLibrary
}

func resolveConfigRoot(configRoot string) string {
	// If configRoot points directly to configs/ (contains world.yaml), step up one dir.
	if _, err := config.LoadAll(configRoot); err == nil {
		return configRoot
	}
	parent := filepath.Dir(configRoot)
	if _, err := config.LoadAll(parent); err == nil {
		return parent
	}
	return configRoot
}

// NewMicrocosmManager initializes a persistent WorldManager and TemplateManager rooted at dataRoot.
func NewMicrocosmManager(configRoot, dataRoot string) (*MicrocosmManager, error) {
	if configRoot == "" || dataRoot == "" {
		return nil, errors.New("configRoot and dataRoot must not be empty")
	}
	resolved := resolveConfigRoot(configRoot)
	wm, err := simruntime.NewWorldManager(filepath.Join(dataRoot, "worlds"))
	if err != nil {
		return nil, err
	}
	tm, err := template.NewTemplateManager(filepath.Join(dataRoot, "templates"))
	if err != nil {
		_ = wm.CloseAll()
		return nil, err
	}
	return &MicrocosmManager{
		configRoot: resolved,
		dataRoot:   dataRoot,
		wm:         wm,
		tm:         tm,
	}, nil
}

type WorldSummaryItem struct {
	simruntime.WorldMetadata
	Day          int     `json:"day"`
	Time         string  `json:"time"`
	WorldSeconds int64   `json:"world_seconds"`
	Archived     bool    `json:"archived"`
	LastEvent    string  `json:"last_event,omitempty"`
}

// ListWorldsJSON returns all persisted worlds with runtime/archive metadata.
func (m *MicrocosmManager) ListWorldsJSON() (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	list, err := m.wm.ListWorlds()
	if err != nil {
		return "", err
	}
	out := make([]WorldSummaryItem, 0, len(list))
	for _, item := range list {
		ws := WorldSummaryItem{WorldMetadata: item}
		if item.IsOpen {
			if sess, err := m.wm.OpenWorld(item.WorldID); err == nil {
				view := sess.GetWorldState()
				ws.Day = view.Day
				ws.Time = view.Time
				ws.WorldSeconds = view.WorldSeconds
				if evs := sess.GetEvents(1); len(evs) > 0 {
					ws.LastEvent = evs[len(evs)-1].Summary
				}
			}
		}
		out = append(out, ws)
	}
	raw, err := json.Marshal(out)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

type CreateWorldRequest struct {
	TemplateID        string                                      `json:"template_id"`
	WorldID           string                                      `json:"world_id"`
	WorldName         string                                      `json:"world_name"`
	Population        int                                         `json:"population"`
	Seed              int64                                       `json:"seed"`
	RelationshipMode  string                                      `json:"relationship_mode"`
	PersonalityMode   string                                      `json:"personality_mode"`
	MotivationPreset  string                                      `json:"motivation_preset"`
	PsychSexualMode   string                                      `json:"psychsexual_mode"`
	PsychSexualWeight float64                                     `json:"psychsexual_weight"`
	TimeScale          float64                                     `json:"time_scale"`
	DefaultDays        int                                         `json:"default_days"`
	GenerationMode     string                                      `json:"generation_mode,omitempty"`
	SelectedProfileIDs []string                                    `json:"selected_profile_ids,omitempty"`
	PartialAgents      []config.CharacterConfig                    `json:"partial_agents,omitempty"`
	Modules            map[string]config.MotivationModuleEntry     `json:"modules,omitempty"`
}

// CreateWorldJSON creates a new isolated world from a template and options JSON, saves an initial checkpoint, and returns its metadata JSON.
func (m *MicrocosmManager) CreateWorldJSON(requestJSON string) (string, error) {
	var req CreateWorldRequest
	if err := json.Unmarshal([]byte(requestJSON), &req); err != nil {
		return "", fmt.Errorf("decode create world request: %w", err)
	}
	if req.TemplateID == "" {
		req.TemplateID = "village"
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	tmpl, ok := m.tm.GetTemplate(req.TemplateID)
	if !ok {
		return "", fmt.Errorf("template %q not found", req.TemplateID)
	}
	if req.Population > 0 {
		tmpl.Population.Count = req.Population
	}
	if req.RelationshipMode != "" {
		tmpl.InitialState.RelationshipMode = req.RelationshipMode
	}
	if req.PersonalityMode != "" {
		tmpl.Population.PersonalityMode = req.PersonalityMode
	}
	if req.MotivationPreset != "" {
		tmpl.Motivation.Preset = req.MotivationPreset
	}
	if req.PsychSexualMode != "" {
		tmpl.Motivation.PsychSexualMode = req.PsychSexualMode
	}
	if req.PsychSexualWeight > 0 {
		tmpl.Motivation.PsychSexualActiveWeight = req.PsychSexualWeight
	}
	if req.TimeScale > 0 {
		tmpl.Runtime.TimeScale = req.TimeScale
	}
	if req.DefaultDays > 0 {
		tmpl.Runtime.DefaultDays = req.DefaultDays
	}
	if req.GenerationMode != "" {
		tmpl.Population.GenerationMode = req.GenerationMode
	}
	selectedProfiles := make(map[string]agentlib.AgentProfile)
	if len(req.SelectedProfileIDs) > 0 {
		lib, lerr := m.ensureAgentLibLocked()
		if lerr != nil {
			return "", lerr
		}
		resolved := make([]config.CharacterConfig, 0, len(req.SelectedProfileIDs))
		for _, pid := range req.SelectedProfileIDs {
			p, ok := lib.Get(pid)
			if !ok {
				return "", fmt.Errorf("selected agent profile %q not found in library", pid)
			}
			selectedProfiles[p.ID] = p
			resolved = append(resolved, p.CharacterConfig)
		}
		tmpl.Population.PartialAgents = resolved
		if req.GenerationMode == "" {
			if len(resolved) >= tmpl.Population.Count {
				tmpl.Population.GenerationMode = "manual"
			} else {
				tmpl.Population.GenerationMode = "hybrid"
			}
		}
	} else if len(req.PartialAgents) > 0 {
		tmpl.Population.PartialAgents = req.PartialAgents
		if req.GenerationMode == "" {
			if len(req.PartialAgents) >= tmpl.Population.Count {
				tmpl.Population.GenerationMode = "manual"
			} else {
				tmpl.Population.GenerationMode = "hybrid"
			}
		}
	}
	if len(req.Modules) > 0 {
		if tmpl.Motivation.Modules == nil {
			tmpl.Motivation.Modules = make(map[string]config.MotivationModuleEntry)
		}
		for k, v := range req.Modules {
			tmpl.Motivation.Modules[k] = v
		}
	}

	customID := fmt.Sprintf("_inst_%s_%d", req.TemplateID, req.Seed)
	if req.WorldID != "" {
		customID = "_inst_" + req.WorldID
	}
	tmpl.Metadata.ID = customID
	tmpl.Metadata.BuiltIn = false
	if err := m.tm.CreateTemplate(tmpl); err != nil {
		_ = m.tm.UpdateTemplate(tmpl)
	}
	defer func() { _ = m.tm.DeleteTemplate(customID) }()

	sess, err := m.tm.InstantiateWorld(m.wm, template.InstantiateWorldRequest{
		TemplateID: customID,
		WorldID:    req.WorldID,
		WorldName:  req.WorldName,
		ConfigRoot: m.configRoot,
		Population: req.Population,
		Seed:       req.Seed,
	})
	if err != nil {
		return "", err
	}
	for id, prof := range selectedProfiles {
		ver := prof.ProfileVersion
		if ver <= 0 {
			ver = 1
		}
		sess.SetAgentProvenance(id, prof.ID, ver, prof.MotivationOverrides)
	}
	_ = sess.SaveCheckpoint(storage.SnapshotManual)
	ws := sess.GetWorldState()
	out := WorldSummaryItem{
		WorldMetadata: simruntime.WorldMetadata{
			WorldID:    sess.WorldID(),
			WorldName:  ws.WorldName,
			Seed:       req.Seed,
			Population: ws.Population,
			IsOpen:     true,
			State:      string(sess.State()),
		},
		Day:          ws.Day,
		Time:         ws.Time,
		WorldSeconds: ws.WorldSeconds,
	}
	_ = m.wm.CloseWorld(sess.WorldID())
	raw, _ := json.Marshal(out)
	return string(raw), nil
}

// OpenWorldSession opens an existing world and returns a *Session bound to it.
func (m *MicrocosmManager) OpenWorldSession(worldID string) (*Session, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	rt, err := m.wm.OpenWorld(worldID)
	if err != nil {
		return nil, err
	}
	return &Session{
		rt:       rt,
		dataRoot: m.dataRoot,
		dbPath:   filepath.Join(m.dataRoot, "worlds", worldID, "world.db"),
	}, nil
}

func (m *MicrocosmManager) CloseWorldByID(worldID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.wm.CloseWorld(worldID)
}

func (m *MicrocosmManager) RenameWorld(worldID, newName string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.wm.RenameWorld(worldID, newName)
}

func (m *MicrocosmManager) CloneWorld(srcWorldID, newWorldID, newName string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	meta, err := m.wm.CloneWorld(srcWorldID, newWorldID, newName)
	if err != nil {
		return "", err
	}
	raw, _ := json.Marshal(meta)
	return string(raw), nil
}

func (m *MicrocosmManager) DeleteWorld(worldID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.wm.DeleteWorld(worldID)
}

func (m *MicrocosmManager) ListTemplatesJSON() (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	raw, err := json.Marshal(m.tm.ListTemplates())
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func (m *MicrocosmManager) CloneTemplate(srcID, newID, newName string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, err := m.tm.CloneTemplate(srcID, newID, newName)
	if err != nil {
		return "", err
	}
	raw, _ := json.Marshal(t)
	return string(raw), nil
}

func (m *MicrocosmManager) CreateBlankTemplateJSON(id, name string) (string, error) {
	if id == "" || name == "" {
		return "", errors.New("id and name are required")
	}
	t := template.WorldTemplate{
		SchemaVersion: template.TemplateSchemaVersion,
		Metadata:      template.Metadata{ID: id, Name: name, Description: "自定义微型社会模板", Version: 1, BuiltIn: false},
		Population: template.PopulationConfig{
			Count: 6, MinAge: 20, MaxAge: 40, PersonalityMode: "diverse", GenerationMode: "random",
		},
		Environment: template.EnvironmentConfig{
			MapID: "custom_64x64", MapFile: "configs/map.json", Enclosure: "closed",
			Locations: []template.LocationSpec{
				{ID: "tea_house", Name: "公共客厅", Type: "social", Capacity: 8, Privacy: 0.30, Accessible: true, AllowedActivities: []string{"socialize", "rest"}},
				{ID: "house_01", Name: "一号居所", Type: "residential", Capacity: 3, Privacy: 0.90, Accessible: true, AllowedActivities: []string{"sleep", "rest"}},
				{ID: "house_02", Name: "二号居所", Type: "residential", Capacity: 3, Privacy: 0.90, Accessible: true, AllowedActivities: []string{"sleep", "rest"}},
			},
		},
		ScenarioRules: template.ScenarioRules{
			DailyScheduleMode: "standard", AllowCooperation: true, FreeGrouping: true, ResourceLimits: "abundant", EndCondition: "fixed_days", MaxDays: 30,
		},
		Motivation: template.MotivationTemplateConfig{Preset: "balanced", PsychSexualMode: "active", PsychSexualActiveWeight: 0.35},
		Psychology: template.PsychologyTemplateConfig{DualControlEnabled: true, AttractionEnabled: true, MetacognitionEnabled: true, CourtshipEnabled: true, IntimacyEnabled: true, ConsentEnabled: true},
		Runtime:    template.RuntimeTemplateConfig{DefaultDays: 30, TimeScale: 60, StepSeconds: 10.0, DisableLLM: true},
		InitialState: template.InitialStateConfig{RelationshipMode: "strangers", MemoryMode: "empty", ResourceDistribution: "balanced"},
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.tm.CreateTemplate(t); err != nil {
		return "", err
	}
	raw, _ := json.Marshal(t)
	return string(raw), nil
}

func (m *MicrocosmManager) SaveCustomTemplateJSON(templateJSON string) (string, error) {
	var t template.WorldTemplate
	if err := json.Unmarshal([]byte(templateJSON), &t); err != nil {
		return "", fmt.Errorf("decode template json: %w", err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if existing, ok := m.tm.GetTemplate(t.Metadata.ID); ok {
		if existing.Metadata.BuiltIn {
			return "", fmt.Errorf("built-in template %q is read-only", t.Metadata.ID)
		}
		t.Metadata.Version = existing.Metadata.Version + 1
		t.Metadata.BuiltIn = false
		if err := m.tm.UpdateTemplate(t); err != nil {
			return "", err
		}
	} else {
		if t.Metadata.Version <= 0 {
			t.Metadata.Version = 1
		}
		t.Metadata.BuiltIn = false
		if err := m.tm.CreateTemplate(t); err != nil {
			return "", err
		}
	}
	raw, _ := json.Marshal(t)
	return string(raw), nil
}

func (m *MicrocosmManager) RenameCustomTemplate(id, newName string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, ok := m.tm.GetTemplate(id)
	if !ok {
		return fmt.Errorf("template %q not found", id)
	}
	if t.Metadata.BuiltIn {
		return fmt.Errorf("built-in template %q is read-only", id)
	}
	t.Metadata.Name = newName
	t.Metadata.Version++
	return m.tm.UpdateTemplate(t)
}

func (m *MicrocosmManager) DeleteCustomTemplate(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.tm.DeleteTemplate(id)
}

func (m *MicrocosmManager) ValidateTemplateJSON(templateJSON string) (string, error) {
	var t template.WorldTemplate
	if err := json.Unmarshal([]byte(templateJSON), &t); err != nil {
		return "", fmt.Errorf("decode template json: %w", err)
	}
	rep := template.ValidateTemplateDetailed(t)
	raw, _ := json.Marshal(rep)
	return string(raw), nil
}

func (m *MicrocosmManager) ImportTemplateData(rawData, format string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t, err := m.tm.ImportTemplate([]byte(rawData), format)
	if err != nil {
		return "", err
	}
	raw, _ := json.Marshal(t)
	return string(raw), nil
}

func (m *MicrocosmManager) ExportTemplateData(id, format string) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b, err := m.tm.ExportTemplate(id, format)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (m *MicrocosmManager) TrialRunTemplateJSON(templateJSON string, seed int64) (string, error) {
	var t template.WorldTemplate
	if err := json.Unmarshal([]byte(templateJSON), &t); err != nil {
		return "", fmt.Errorf("decode template json: %w", err)
	}
	if seed == 0 {
		seed = 20261224
	}
	res := template.TrialRunTemplate(t, m.configRoot, seed)
	raw, _ := json.Marshal(res)
	return string(raw), nil
}

// GenerateAgentsJSON generates deterministic adult characters using TemplateManager & PopulationGenerator.
func (m *MicrocosmManager) GenerateAgentsJSON(templateID string, count int, seed int64) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if templateID == "" {
		templateID = "village"
	}
	tmpl, ok := m.tm.GetTemplate(templateID)
	if !ok {
		return "", fmt.Errorf("template %q not found", templateID)
	}
	if count > 0 {
		tmpl.Population.Count = count
	}
	base, err := config.LoadAll(m.configRoot)
	if err != nil {
		return "", err
	}
	chars, err := template.GenerateTemplatePopulation(base, tmpl, seed)
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(chars)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func (m *MicrocosmManager) CloseAll() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.wm.CloseAll()
}

// Session extensions for Microcosm UI

func (s *Session) GetEventsJSON(limit int) (string, error) {
	s.mu.Lock()
	rt := s.rt
	s.mu.Unlock()
	if rt == nil {
		return "", errors.New("world is not open")
	}
	if limit <= 0 {
		limit = 30
	}
	raw, err := json.Marshal(rt.GetEvents(limit))
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func (s *Session) PauseWorld() error {
	s.mu.Lock()
	rt := s.rt
	s.mu.Unlock()
	if rt == nil {
		return errors.New("world is not open")
	}
	return rt.Pause()
}

func (s *Session) ResumeWorld() error {
	s.mu.Lock()
	rt := s.rt
	s.mu.Unlock()
	if rt == nil {
		return errors.New("world is not open")
	}
	return rt.Resume()
}

func (s *Session) SetTimeScale(scale float64) error {
	s.mu.Lock()
	rt := s.rt
	s.mu.Unlock()
	if rt == nil || rt.Engine() == nil {
		return errors.New("world is not open")
	}
	rt.Engine().SetTimeScale(scale)
	return nil
}

func (s *Session) SaveManualCheckpoint() error {
	s.mu.Lock()
	rt := s.rt
	s.mu.Unlock()
	if rt == nil {
		return errors.New("world is not open")
	}
	return rt.SaveCheckpoint(storage.SnapshotManual)
}
