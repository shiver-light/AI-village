package motivation

import (
	"fmt"
	"sort"
	"sync"

	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/interaction"
)

type ModuleID string

const (
	ModPhysiology    ModuleID = "physiology"
	ModWork          ModuleID = "work"
	ModRest          ModuleID = "rest"
	ModSocial        ModuleID = "social"
	ModRomance       ModuleID = "romance"
	ModPsychsexual   ModuleID = "psychsexual"
	ModGoals         ModuleID = "goals"
	ModEntertainment ModuleID = "entertainment"
)

type ModuleMode string

const (
	ModeOff    ModuleMode = "off"
	ModeShadow ModuleMode = "shadow"
	ModeActive ModuleMode = "active"
)

// ModuleSpec configures one independent motivation module.
type ModuleSpec struct {
	ID        ModuleID   `json:"id"`
	Label     string     `json:"label"`
	Mode      ModuleMode `json:"mode"`
	Weight    float64    `json:"weight"`
	DependsOn []ModuleID `json:"depends_on,omitempty"`
}

// ModuleStats tracks runtime evaluation & competition wins per module.
type ModuleStats struct {
	ActiveEvaluations int64   `json:"active_evaluations"`
	ShadowEvaluations int64   `json:"shadow_evaluations"`
	Wins              int64   `json:"wins"`
	BlockedByDep      int64   `json:"blocked_by_dep"`
	ScoreCount        int64   `json:"score_count"`
	ScoreMin          float64 `json:"score_min"`
	ScoreMax          float64 `json:"score_max"`
	ScoreSum          float64 `json:"score_sum"`
}

// CandidateRecord captures one scored candidate in a unified Utility AI competition.
type CandidateRecord struct {
	Module     ModuleID   `json:"module"`
	Mode       ModuleMode `json:"mode"`
	ActionType string     `json:"action_type"`
	Target     string     `json:"target,omitempty"`
	RawScore   float64    `json:"raw_score"`
	Weighted   float64    `json:"weighted_score"`
}

// CompetitionLogEntry records one unified Utility AI competition across all modules.
type CompetitionLogEntry struct {
	WorldTime     int64             `json:"world_time"`
	AgentID       string            `json:"agent_id"`
	WinnerModule  ModuleID          `json:"winner_module"`
	WinnerAction  string            `json:"winner_action"`
	WinnerScore   float64           `json:"winner_score"`
	FallbackUsed  bool              `json:"fallback_used,omitempty"`
	ActiveCands   []CandidateRecord `json:"active_candidates,omitempty"`
	ShadowCands   []CandidateRecord `json:"shadow_candidates,omitempty"`
}

// Registry manages world-level, agent-level, and runtime motivation module configuration.
type Registry struct {
	mu             sync.RWMutex
	world          map[ModuleID]ModuleSpec
	agentOverrides map[string]map[ModuleID]ModuleSpec
	stats          map[ModuleID]*ModuleStats
	compLog        []CompetitionLogEntry
	maxLog         int
	activePreset   string
}

// AllModuleIDs returns all registered motivation module IDs in canonical order.
func AllModuleIDs() []ModuleID {
	return []ModuleID{
		ModPhysiology,
		ModWork,
		ModRest,
		ModSocial,
		ModRomance,
		ModPsychsexual,
		ModGoals,
		ModEntertainment,
	}
}

// NewRegistry creates a Registry with all 8 modules active at weight 1.0 (preserving default world behavior).
func NewRegistry() *Registry {
	r := &Registry{
		world:          make(map[ModuleID]ModuleSpec),
		agentOverrides: make(map[string]map[ModuleID]ModuleSpec),
		stats:          make(map[ModuleID]*ModuleStats),
		maxLog:         1000,
		activePreset:   "all_active",
	}
	defaults := []ModuleSpec{
		{ID: ModPhysiology, Label: "基础生理", Mode: ModeActive, Weight: 1.0},
		{ID: ModWork, Label: "工作", Mode: ModeActive, Weight: 1.0},
		{ID: ModRest, Label: "休息", Mode: ModeActive, Weight: 1.0},
		{ID: ModSocial, Label: "社交", Mode: ModeActive, Weight: 1.0},
		{ID: ModRomance, Label: "浪漫", Mode: ModeActive, Weight: 1.0, DependsOn: []ModuleID{ModSocial}},
		{ID: ModPsychsexual, Label: "Psychosexual", Mode: ModeActive, Weight: 1.0},
		{ID: ModGoals, Label: "个人目标", Mode: ModeActive, Weight: 1.0},
		{ID: ModEntertainment, Label: "娱乐", Mode: ModeActive, Weight: 1.0},
	}
	for _, s := range defaults {
		r.world[s.ID] = s
		r.stats[s.ID] = &ModuleStats{}
	}
	return r
}

func validMode(m ModuleMode) bool {
	return m == ModeOff || m == ModeShadow || m == ModeActive
}

func normalizeModuleID(id ModuleID) ModuleID {
	if id == "romantic" {
		return ModRomance
	}
	return id
}

// SetWorldModule updates a module's world-level mode and weight at runtime.
func (r *Registry) SetWorldModule(id ModuleID, mode ModuleMode, weight float64) error {
	id = normalizeModuleID(id)
	if !validMode(mode) {
		return fmt.Errorf("invalid module mode %q", mode)
	}
	if weight < 0 {
		weight = 0
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	spec, ok := r.world[id]
	if !ok {
		return fmt.Errorf("unknown motivation module %q", id)
	}
	spec.Mode = mode
	spec.Weight = weight
	r.world[id] = spec
	return nil
}

// SetAgentOverride sets an agent-specific override for a motivation module.
func (r *Registry) SetAgentOverride(agentID string, id ModuleID, mode ModuleMode, weight float64) error {
	id = normalizeModuleID(id)
	if !validMode(mode) {
		return fmt.Errorf("invalid module mode %q", mode)
	}
	if weight < 0 {
		weight = 0
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	base, ok := r.world[id]
	if !ok {
		return fmt.Errorf("unknown motivation module %q", id)
	}
	if r.agentOverrides[agentID] == nil {
		r.agentOverrides[agentID] = make(map[ModuleID]ModuleSpec)
	}
	base.Mode = mode
	base.Weight = weight
	r.agentOverrides[agentID][id] = base
	return nil
}

// ClearAgentOverride removes an agent-specific module override.
func (r *Registry) ClearAgentOverride(agentID string, id ModuleID) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if ov, ok := r.agentOverrides[agentID]; ok {
		delete(ov, id)
		if len(ov) == 0 {
			delete(r.agentOverrides, agentID)
		}
	}
}

// ApplyPreset applies one of the built-in experiment presets.
func (r *Registry) ApplyPreset(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	setAll := func(mode ModuleMode, weight float64) {
		for id, s := range r.world {
			s.Mode = mode
			s.Weight = weight
			r.world[id] = s
		}
	}

	switch name {
	case "all_active":
		setAll(ModeActive, 1.0)
	case "physiology_only":
		setAll(ModeOff, 1.0)
		s := r.world[ModPhysiology]
		s.Mode = ModeActive
		r.world[ModPhysiology] = s
	case "no_work":
		setAll(ModeActive, 1.0)
		s := r.world[ModWork]
		s.Mode = ModeOff
		r.world[ModWork] = s
	case "no_social":
		setAll(ModeActive, 1.0)
		s := r.world[ModSocial]
		s.Mode = ModeOff
		r.world[ModSocial] = s
	case "no_romance":
		setAll(ModeActive, 1.0)
		s := r.world[ModRomance]
		s.Mode = ModeOff
		r.world[ModRomance] = s
	case "no_goals":
		setAll(ModeActive, 1.0)
		s := r.world[ModGoals]
		s.Mode = ModeOff
		r.world[ModGoals] = s
	case "no_entertainment":
		setAll(ModeActive, 1.0)
		s := r.world[ModEntertainment]
		s.Mode = ModeOff
		r.world[ModEntertainment] = s
	case "psychsexual_off":
		setAll(ModeActive, 1.0)
		s := r.world[ModPsychsexual]
		s.Mode = ModeOff
		r.world[ModPsychsexual] = s
	case "psychsexual_shadow":
		setAll(ModeActive, 1.0)
		s := r.world[ModPsychsexual]
		s.Mode = ModeShadow
		r.world[ModPsychsexual] = s
	case "psychsexual_minimal":
		setAll(ModeOff, 1.0)
		for _, id := range []ModuleID{ModPhysiology, ModPsychsexual} {
			s := r.world[id]
			s.Mode = ModeActive
			s.Weight = 1.0
			r.world[id] = s
		}
	case "psychsexual_only":
		setAll(ModeOff, 1.0)
		for _, id := range []ModuleID{ModPhysiology, ModWork, ModRest, ModPsychsexual} {
			s := r.world[id]
			s.Mode = ModeActive
			s.Weight = 1.0
			r.world[id] = s
		}
	case "psychsexual_adaptive":
		setAll(ModeOff, 1.0)
		for _, id := range []ModuleID{ModPhysiology, ModWork, ModRest, ModPsychsexual} {
			s := r.world[id]
			s.Mode = ModeActive
			s.Weight = 1.0
			r.world[id] = s
		}
		soc := r.world[ModSocial]
		soc.Mode = ModeActive
		soc.Weight = 0.35
		r.world[ModSocial] = soc
		ent := r.world[ModEntertainment]
		ent.Mode = ModeActive
		ent.Weight = 0.45
		r.world[ModEntertainment] = ent
	case "psychsexual_social_assisted":
		setAll(ModeActive, 1.0)
		soc := r.world[ModSocial]
		soc.Weight = 0.55
		r.world[ModSocial] = soc
		rom := r.world[ModRomance]
		rom.Weight = 0.50
		r.world[ModRomance] = rom
		gl := r.world[ModGoals]
		gl.Weight = 0.70
		r.world[ModGoals] = gl
	case "shadow_non_physiology":
		setAll(ModeShadow, 1.0)
		s := r.world[ModPhysiology]
		s.Mode = ModeActive
		r.world[ModPhysiology] = s
	default:
		return fmt.Errorf("unknown motivation preset %q", name)
	}
	r.activePreset = name
	return nil
}

// Resolve returns the effective mode and weight for an agent's module, enforcing dependencies.
func (r *Registry) Resolve(agentID string, id ModuleID) (mode ModuleMode, weight float64, depBlocked bool) {
	if r == nil {
		return ModeActive, 1.0, false
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.resolveLocked(agentID, id)
}

func (r *Registry) resolveLocked(agentID string, id ModuleID) (ModuleMode, float64, bool) {
	id = normalizeModuleID(id)
	spec, ok := r.world[id]
	if !ok {
		return ModeOff, 0.0, true
	}
	if ov, ok2 := r.agentOverrides[agentID]; ok2 {
		if oSpec, ok3 := ov[id]; ok3 {
			spec = oSpec
		}
	}
	if spec.Mode == ModeActive && len(spec.DependsOn) > 0 {
		for _, dep := range spec.DependsOn {
			dMode, _, _ := r.resolveLocked(agentID, dep)
			if dMode == ModeOff {
				return ModeShadow, spec.Weight, true
			}
		}
	}
	return spec.Mode, spec.Weight, false
}

// RecordCompetition records one unified Utility AI competition entry and updates per-module stats.
func (r *Registry) RecordCompetition(entry CompetitionLogEntry) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	seenActive := make(map[ModuleID]bool)
	for _, c := range entry.ActiveCands {
		if st := r.stats[c.Module]; st != nil {
			if st.ScoreCount == 0 || c.Weighted < st.ScoreMin {
				st.ScoreMin = c.Weighted
			}
			if st.ScoreCount == 0 || c.Weighted > st.ScoreMax {
				st.ScoreMax = c.Weighted
			}
			st.ScoreSum += c.Weighted
			st.ScoreCount++
		}
		if !seenActive[c.Module] {
			seenActive[c.Module] = true
			if st := r.stats[c.Module]; st != nil {
				st.ActiveEvaluations++
			}
		}
	}
	seenShadow := make(map[ModuleID]bool)
	for _, c := range entry.ShadowCands {
		if !seenShadow[c.Module] {
			seenShadow[c.Module] = true
			if st := r.stats[c.Module]; st != nil {
				st.ShadowEvaluations++
			}
		}
	}
	if !entry.FallbackUsed && entry.WinnerModule != "" {
		if st := r.stats[entry.WinnerModule]; st != nil {
			st.Wins++
		}
	}
	r.compLog = append(r.compLog, entry)
	if len(r.compLog) > r.maxLog {
		r.compLog = r.compLog[len(r.compLog)-r.maxLog:]
	}
}

// RecordDepBlocked increments the dependency-blocked counter for a module.
func (r *Registry) RecordDepBlocked(id ModuleID) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if st := r.stats[id]; st != nil {
		st.BlockedByDep++
	}
}

// RecentCompetitions returns the most recent competition log entries.
func (r *Registry) RecentCompetitions(limit int) []CompetitionLogEntry {
	if r == nil {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	if limit <= 0 || limit > len(r.compLog) {
		limit = len(r.compLog)
	}
	out := make([]CompetitionLogEntry, limit)
	copy(out, r.compLog[len(r.compLog)-limit:])
	return out
}

// Snapshot returns a serializable view of the registry configuration, overrides, and stats.
func (r *Registry) Snapshot() map[string]any {
	if r == nil {
		return nil
	}
	r.mu.RLock()
	defer r.mu.RUnlock()
	mods := make([]ModuleSpec, 0, len(r.world))
	for _, id := range AllModuleIDs() {
		mods = append(mods, r.world[id])
	}
	statsOut := make(map[ModuleID]ModuleStats, len(r.stats))
	for k, v := range r.stats {
		statsOut[k] = *v
	}
	ovAgents := make([]string, 0, len(r.agentOverrides))
	for aid := range r.agentOverrides {
		ovAgents = append(ovAgents, aid)
	}
	sort.Strings(ovAgents)
	return map[string]any{
		"active_preset":   r.activePreset,
		"modules":         mods,
		"stats":           statsOut,
		"override_agents": ovAgents,
	}
}

// ClassifyAction maps a behavior.ActionType to its owning Motivation Module.
func ClassifyAction(t behavior.ActionType) ModuleID {
	switch t {
	case behavior.ActionEat, behavior.ActionDrink, behavior.ActionSleep, behavior.ActionWakeUp, behavior.ActionSeekShelter:
		return ModPhysiology
	case behavior.ActionWork, behavior.ActionGoToWork, behavior.ActionFarm, behavior.ActionFish:
		return ModWork
	case behavior.ActionRest, behavior.ActionSit, behavior.ActionRelaxByRiver, behavior.ActionReturnHome, behavior.ActionIdle, behavior.ActionWait:
		return ModRest
	case behavior.ActionApproach, behavior.ActionGreet, behavior.ActionSmallTalk,
		behavior.ActionWalkTogether, behavior.ActionDrinkTeaTogether, behavior.ActionHelp,
		behavior.ActionComfort, behavior.ActionArgue, behavior.ActionApologize, behavior.ActionAvoid,
		behavior.ActionVisitHome, behavior.ActionLeaveHome:
		return ModSocial
	case behavior.ActionExpressInterest:
		return ModRomance
	case behavior.ActionPsychPrivateMoment, behavior.ActionPsychFlirtProbe,
		behavior.ActionPsychIntimateInvite, behavior.ActionPsychBoundaryWithdraw,
		behavior.ActionPsychVoyeurObserve:
		return ModPsychsexual
	case behavior.ActionCollectMaterial, behavior.ActionRecordObservation, behavior.ActionCreateDraft,
		behavior.ActionContinueProject, behavior.ActionReviseArtifact, behavior.ActionOrganizeMaterial,
		behavior.ActionReviewProject, behavior.ActionPracticeActivity:
		return ModGoals
	default:
		return ModEntertainment
	}
}

// ClassifyInteraction maps an interaction.InteractionType to its owning Motivation Module.
func ClassifyInteraction(t interaction.InteractionType) ModuleID {
	switch t {
	case interaction.TypeExpressInterest:
		return ModRomance
	case interaction.TypePsychProbe, interaction.TypePsychIntimacy:
		return ModPsychsexual
	default:
		return ModSocial
	}
}
