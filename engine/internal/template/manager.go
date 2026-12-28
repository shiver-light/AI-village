package template

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/relationship"
	"between-mountains/engine/internal/runtime"
)

type InstantiateWorldRequest struct {
	TemplateID string
	WorldID    string
	WorldName  string
	ConfigRoot string
	Population int   // 0 = template default
	Seed       int64 // 0 = default seed (20261224)
}

// TemplateManager manages built-in (read-only) and custom world templates,
// and instantiates isolated WorldSessions through runtime.WorldManager.
type TemplateManager struct {
	mu           sync.RWMutex
	templatesDir string
	builtins     map[string]WorldTemplate
	custom       map[string]WorldTemplate
}

func NewTemplateManager(templatesDir string) (*TemplateManager, error) {
	tm := &TemplateManager{
		templatesDir: templatesDir,
		builtins:     make(map[string]WorldTemplate),
		custom:       make(map[string]WorldTemplate),
	}
	for _, b := range BuiltInTemplates() {
		tm.builtins[b.Metadata.ID] = b
	}
	if templatesDir != "" {
		if err := os.MkdirAll(templatesDir, 0o755); err != nil {
			return nil, fmt.Errorf("create templatesDir: %w", err)
		}
		entries, err := os.ReadDir(templatesDir)
		if err == nil {
			for _, e := range entries {
				if e.IsDir() || (!strings.HasSuffix(e.Name(), ".yaml") && !strings.HasSuffix(e.Name(), ".yml")) {
					continue
				}
				raw, err := os.ReadFile(filepath.Join(templatesDir, e.Name()))
				if err != nil {
					continue
				}
				if t, err := ImportTemplateYAML(raw); err == nil {
					t.Metadata.BuiltIn = false
					tm.custom[t.Metadata.ID] = t
				}
			}
		}
	}
	return tm, nil
}

func (tm *TemplateManager) ListTemplates() []WorldTemplate {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	out := make([]WorldTemplate, 0, len(tm.builtins)+len(tm.custom))
	for _, t := range tm.builtins {
		out = append(out, t)
	}
	for _, t := range tm.custom {
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Metadata.BuiltIn != out[j].Metadata.BuiltIn {
			return out[i].Metadata.BuiltIn
		}
		return out[i].Metadata.ID < out[j].Metadata.ID
	})
	return out
}

func (tm *TemplateManager) GetTemplate(id string) (WorldTemplate, bool) {
	tm.mu.RLock()
	defer tm.mu.RUnlock()
	if t, ok := tm.builtins[id]; ok {
		return t, true
	}
	t, ok := tm.custom[id]
	return t, ok
}

func (tm *TemplateManager) ValidateTemplate(t WorldTemplate) error {
	return ValidateTemplate(t)
}

func (tm *TemplateManager) CreateTemplate(t WorldTemplate) error {
	t.Metadata.BuiltIn = false
	if err := ValidateTemplate(t); err != nil {
		return err
	}
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if _, exists := tm.builtins[t.Metadata.ID]; exists {
		return fmt.Errorf("cannot overwrite built-in template %q", t.Metadata.ID)
	}
	if _, exists := tm.custom[t.Metadata.ID]; exists {
		return fmt.Errorf("template %q already exists", t.Metadata.ID)
	}
	if err := tm.persistCustomLocked(t); err != nil {
		return err
	}
	tm.custom[t.Metadata.ID] = t
	return nil
}

func (tm *TemplateManager) CloneTemplate(srcID, newID, newName string) (WorldTemplate, error) {
	if newID == "" {
		return WorldTemplate{}, errors.New("newID must not be empty")
	}
	src, ok := tm.GetTemplate(srcID)
	if !ok {
		return WorldTemplate{}, fmt.Errorf("template %q not found", srcID)
	}
	cloned := src
	cloned.Metadata.ID = newID
	if newName != "" {
		cloned.Metadata.Name = newName
	} else {
		cloned.Metadata.Name = src.Metadata.Name + " (Custom)"
	}
	cloned.Metadata.BuiltIn = false
	if err := tm.CreateTemplate(cloned); err != nil {
		return WorldTemplate{}, err
	}
	return cloned, nil
}

func (tm *TemplateManager) UpdateTemplate(t WorldTemplate) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if _, isBuiltIn := tm.builtins[t.Metadata.ID]; isBuiltIn {
		return fmt.Errorf("built-in template %q is read-only; clone it first", t.Metadata.ID)
	}
	if _, exists := tm.custom[t.Metadata.ID]; !exists {
		return fmt.Errorf("custom template %q not found", t.Metadata.ID)
	}
	t.Metadata.BuiltIn = false
	if err := ValidateTemplate(t); err != nil {
		return err
	}
	if err := tm.persistCustomLocked(t); err != nil {
		return err
	}
	tm.custom[t.Metadata.ID] = t
	return nil
}

func (tm *TemplateManager) DeleteTemplate(id string) error {
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if _, isBuiltIn := tm.builtins[id]; isBuiltIn {
		return fmt.Errorf("cannot delete built-in template %q", id)
	}
	if _, exists := tm.custom[id]; !exists {
		return fmt.Errorf("custom template %q not found", id)
	}
	if tm.templatesDir != "" {
		_ = os.Remove(filepath.Join(tm.templatesDir, id+".yaml"))
	}
	delete(tm.custom, id)
	return nil
}

func (tm *TemplateManager) ImportTemplate(raw []byte, format string) (WorldTemplate, error) {
	var t WorldTemplate
	var err error
	switch strings.ToLower(format) {
	case "json":
		t, err = ImportTemplateJSON(raw)
	default:
		t, err = ImportTemplateYAML(raw)
	}
	if err != nil {
		return WorldTemplate{}, err
	}
	if err := tm.CreateTemplate(t); err != nil {
		return WorldTemplate{}, err
	}
	return t, nil
}

func (tm *TemplateManager) ExportTemplate(id, format string) ([]byte, error) {
	t, ok := tm.GetTemplate(id)
	if !ok {
		return nil, fmt.Errorf("template %q not found", id)
	}
	if strings.ToLower(format) == "json" {
		return ExportTemplateJSON(t)
	}
	return ExportTemplateYAML(t)
}

func (tm *TemplateManager) persistCustomLocked(t WorldTemplate) error {
	if tm.templatesDir == "" {
		return nil
	}
	raw, err := ExportTemplateYAML(t)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(tm.templatesDir, t.Metadata.ID+".yaml"), raw, 0o644)
}

// InstantiateWorld builds a complete config.Bundle from the template, applies population,
// environment, motivation, psychology, evolution, and initial state, and creates an isolated WorldSession.
func (tm *TemplateManager) InstantiateWorld(wm *runtime.WorldManager, req InstantiateWorldRequest) (*runtime.WorldSession, error) {
	if wm == nil {
		return nil, errors.New("WorldManager must not be nil")
	}
	tmpl, ok := tm.GetTemplate(req.TemplateID)
	if !ok {
		return nil, fmt.Errorf("template %q not found", req.TemplateID)
	}
	if req.Population > 0 {
		tmpl.Population.Count = req.Population
	}
	if err := ValidateTemplate(tmpl); err != nil {
		return nil, err
	}

	baseBundle, err := config.LoadAll(req.ConfigRoot)
	if err != nil {
		return nil, fmt.Errorf("load base config: %w", err)
	}

	seed := req.Seed
	if seed == 0 {
		seed = baseBundle.World.World.Seed
	}
	if seed == 0 {
		seed = 20261224
	}

	chars, err := GenerateTemplatePopulation(baseBundle, tmpl, seed)
	if err != nil {
		return nil, fmt.Errorf("generate population: %w", err)
	}
	baseBundle.Characters = chars
	baseBundle.World.World.Population = len(chars)
	baseBundle.World.World.Seed = seed

	if tmpl.Runtime.TimeScale > 0 {
		baseBundle.World.Clock.TimeScale = tmpl.Runtime.TimeScale
	}
	if tmpl.Runtime.DisableLLM {
		baseBundle.LLM.LLM.Enabled = false
		baseBundle.LLM.LLM.Provider = "mock"
	}

	// Apply Motivation configuration
	if tmpl.Motivation.Preset != "" {
		baseBundle.Motivation.Motivation.Preset = tmpl.Motivation.Preset
	}
	if len(tmpl.Motivation.Modules) > 0 {
		if baseBundle.Motivation.Motivation.Modules == nil {
			baseBundle.Motivation.Motivation.Modules = make(map[string]config.MotivationModuleEntry)
		}
		for k, v := range tmpl.Motivation.Modules {
			baseBundle.Motivation.Motivation.Modules[k] = v
		}
	}
	if len(tmpl.Motivation.AgentOverrides) > 0 {
		baseBundle.Motivation.Motivation.AgentOverrides = tmpl.Motivation.AgentOverrides
	}
	if tmpl.Motivation.PsychSexualMode != "" {
		baseBundle.PsychSexual.PsychSexual.IntegrationMode = tmpl.Motivation.PsychSexualMode
		baseBundle.PsychSexual.PsychSexual.Enabled = tmpl.Motivation.PsychSexualMode != "off"
	}
	if tmpl.Motivation.PsychSexualActiveWeight > 0 {
		baseBundle.PsychSexual.PsychSexual.ActiveDriveWeight = tmpl.Motivation.PsychSexualActiveWeight
	}

	// Apply Evolution flags
	baseBundle.PsychSexual.PsychSexual.EvolutionEnabled = tmpl.Evolution.EvolutionEnabled
	baseBundle.PsychSexual.PsychSexual.Evolution.IndividualAdaptationEnabled = tmpl.Evolution.IndividualAdaptation
	baseBundle.PsychSexual.PsychSexual.Evolution.DirectionalAdaptationEnabled = tmpl.Evolution.DirectionalAdaptation
	baseBundle.PsychSexual.PsychSexual.Evolution.CoupledEvolutionEnabled = tmpl.Evolution.CoupledEvolution
	baseBundle.PsychSexual.PsychSexual.Evolution.ShameModeEnabled = tmpl.Evolution.ShameMode

	// Apply Psychology toggles
	baseBundle.Attraction.Attraction.Enabled = tmpl.Psychology.AttractionEnabled
	baseBundle.Metacognition.Metacognition.EnableSelfAwareness = tmpl.Psychology.MetacognitionEnabled
	baseBundle.Courtship.Enabled = tmpl.Psychology.CourtshipEnabled
	baseBundle.Intimacy.Enabled = tmpl.Psychology.IntimacyEnabled
	baseBundle.Consent.Enabled = tmpl.Psychology.ConsentEnabled

	worldID := req.WorldID
	if worldID == "" {
		worldID = fmt.Sprintf("%s_%d", tmpl.Metadata.ID, seed)
	}
	worldName := req.WorldName
	if worldName == "" {
		worldName = tmpl.Metadata.Name
	}

	sess, err := wm.CreateWorld(runtime.CreateWorldOptions{
		WorldID:    worldID,
		WorldName:  worldName,
		Bundle:     baseBundle,
		Population: len(chars),
		Seed:       seed,
		DisableLLM: tmpl.Runtime.DisableLLM,
	})
	if err != nil {
		return nil, err
	}

	// Apply InitialState relationships (never pre-sets romantic/sexual outcomes)
	if eng := sess.Engine(); eng != nil && eng.RelMgr != nil {
		applyInitialRelationships(eng.RelMgr, chars, tmpl.InitialState)
	}
	return sess, nil
}

type TrialRunResult struct {
	TemplateID          string           `json:"template_id"`
	Valid               bool             `json:"valid"`
	Validation          ValidationReport `json:"validation"`
	Initialized         bool             `json:"initialized"`
	Population          int              `json:"population"`
	AgentsActive        int              `json:"agents_active"`
	EventCount          int64            `json:"event_count"`
	LocationsVisited    []string         `json:"locations_visited"`
	InvariantViolations int              `json:"invariant_violations"`
	ElapsedMs           float64          `json:"elapsed_ms"`
	Error               string           `json:"error,omitempty"`
}

// TrialRunTemplate creates an isolated temporary world, executes 1 simulated day (86400s),
// collects diagnostics, and deletes all temporary files without touching formal worlds.
func TrialRunTemplate(tmpl WorldTemplate, configRoot string, seed int64) TrialRunResult {
	rep := ValidateTemplateDetailed(tmpl)
	res := TrialRunResult{
		TemplateID: tmpl.Metadata.ID,
		Valid:      rep.Valid,
		Validation: rep,
	}
	if !rep.Valid {
		res.Error = rep.Errors[0].Message
		return res
	}
	tmpRoot, err := os.MkdirTemp("", "microcosm_trial_*")
	if err != nil {
		res.Error = err.Error()
		return res
	}
	defer os.RemoveAll(tmpRoot)

	tm, err := NewTemplateManager(filepath.Join(tmpRoot, "tpls"))
	if err != nil {
		res.Error = err.Error()
		return res
	}
	wm, err := runtime.NewWorldManager(filepath.Join(tmpRoot, "worlds"))
	if err != nil {
		res.Error = err.Error()
		return res
	}
	defer func() { _ = wm.CloseAll() }()

	tmpl.Metadata.BuiltIn = false
	tmpl.Metadata.ID = "trial_" + tmpl.Metadata.ID
	if err := tm.CreateTemplate(tmpl); err != nil {
		res.Error = err.Error()
		return res
	}

	t0 := time.Now()
	sess, err := tm.InstantiateWorld(wm, InstantiateWorldRequest{
		TemplateID: tmpl.Metadata.ID,
		WorldID:    "trial_world",
		ConfigRoot: configRoot,
		Seed:       seed,
	})
	if err != nil {
		res.Error = err.Error()
		return res
	}
	res.Initialized = true
	res.Population = sess.GetWorldState().Population

	step := tmpl.Runtime.StepSeconds
	if step <= 0 {
		step = 10.0
	}
	if err := sess.AdvanceBy(context.Background(), 86400, step); err != nil {
		res.Error = err.Error()
		return res
	}
	res.ElapsedMs = float64(time.Since(t0).Microseconds()) / 1000.0

	eng := sess.Engine()
	res.EventCount = eng.Bus.Sequence()
	if eng.Invariants != nil {
		res.InvariantViolations = len(eng.Invariants.Violations)
	}
	locSet := make(map[string]bool)
	for _, ag := range sess.GetWorldState().Agents {
		if ag.Stats.ActionCount > 0 {
			res.AgentsActive++
		}
		for loc := range ag.Stats.VisitedLocations {
			locSet[loc] = true
		}
	}
	for loc := range locSet {
		res.LocationsVisited = append(res.LocationsVisited, loc)
	}
	sort.Strings(res.LocationsVisited)
	return res
}

func applyInitialRelationships(rm *relationship.Manager, chars []config.CharacterConfig, init InitialStateConfig) {
	switch init.RelationshipMode {
	case "strangers":
		for _, a := range chars {
			for _, b := range chars {
				if a.ID == b.ID {
					continue
				}
				r, ok := rm.Get(a.ID, b.ID)
				if !ok {
					continue
				}
				r.Familiarity = 0
				r.Trust = 0
				r.Affection = 0
				r.Attraction = 0
				rm.Set(r)
			}
		}
	case "custom":
		for _, spec := range init.InitialRelationships {
			r, ok := rm.Get(spec.SourceID, spec.TargetID)
			if !ok {
				continue
			}
			r.Familiarity = spec.Familiarity
			r.Trust = spec.Trust
			r.Affection = spec.Affection
			rm.Set(r)
		}
	}
}
