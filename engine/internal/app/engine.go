package app

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
	"sync"
	"time"

	"between-mountains/engine/internal/agent"
	"between-mountains/engine/internal/attraction"
	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/clock"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/consent"
	"between-mountains/engine/internal/courtship"
	"between-mountains/engine/internal/drives"
	"between-mountains/engine/internal/emotion"
	"between-mountains/engine/internal/event"
	"between-mountains/engine/internal/experience"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/intimacy"
	"between-mountains/engine/internal/living"
	"between-mountains/engine/internal/llm"
	"between-mountains/engine/internal/longterm"
	"between-mountains/engine/internal/conflict"
	"between-mountains/engine/internal/audit"
	"between-mountains/engine/internal/goals"
	"between-mountains/engine/internal/planning"
	"between-mountains/engine/internal/groups"
	"between-mountains/engine/internal/memory"
	"between-mountains/engine/internal/metacognition"
	"between-mountains/engine/internal/motivation"
	"between-mountains/engine/internal/pathfinding"
	"between-mountains/engine/internal/perception"
	"between-mountains/engine/internal/postintimacy"
	"between-mountains/engine/internal/privatespace"
	"between-mountains/engine/internal/psychology"
	"between-mountains/engine/internal/psychsexualadapter"
	"between-mountains/engine/internal/relationship"
	"between-mountains/engine/internal/relcognition"
	"between-mountains/engine/internal/relforms"
	"between-mountains/engine/internal/relstructures"
	"between-mountains/engine/internal/social"
	"between-mountains/engine/internal/socialinfo"
	"between-mountains/engine/internal/storage"
	"between-mountains/engine/internal/world"
	"psychsexual"
)

type OutboundMsg struct {
	Version   int    `json:"version"`
	Type      string `json:"type"`
	Sequence  int64  `json:"sequence"`
	WorldID   string `json:"worldId"`
	WorldTime int64  `json:"worldTime"`
	Payload   any    `json:"payload"`
}

type Engine struct {
	mu sync.RWMutex

	Cfg        *config.Bundle
	Clock      *clock.WorldClock
	Map        *world.Map
	Pathfinder *pathfinding.Pathfinder
	Bus        *event.Bus
	Store      *storage.SQLiteStore
	LLM        llm.LLMProvider
	Budget     *llm.BudgetTracker

	Agents      map[string]*agent.Agent
	AgentOrder  []string
	Weather     world.Weather
	Seed        int64
	RNG         *rand.Rand
	RNGCalls    int64
	ActionSeq   int64
	LastSnapAt  time.Time
	LastSnapSim int64
	PathFails   int64

	// Phase 3 Social Simulation modules
	RelMgr           *relationship.Manager
	MemStore         *memory.SocialStore
	IntMgr           *interaction.Manager
	Perceptions      map[string]perception.Perception
	SocialDecider    social.SocialDecisionProvider
	LastPerceptionAt int64

	// Phase 3.5A Psychology Engine
	Psych *psychology.Engine

	// Phase 3.5B-2 Multi-Dimensional Attraction Graph
	AttrGraph *attraction.SparseGraph

	// Phase 3.5B-3 Metacognition, 4-Layer Awareness, Misattribution & Self-Deception
	MetaMgr    *metacognition.Manager
	LastMetaAt int64

	// Phase 3.5B-4 Experience Learning, Self-Discovery & Preference Evolution
	ExpMgr *experience.Manager

	// Phase 3.5C-1 Relationship Perception, Definition & Mutual Expectations
	RelCog *relcognition.Manager

	// Phase 3.5C-2 Autonomous Courtship, Romantic Signaling & Relationship Formation
	Courtship *courtship.Manager

	// Phase 3.5C-3A Intimacy, Sexual Psychology & Emotional Coupling
	Intimacy *intimacy.Manager

	// Phase 3.5C-3B Autonomy, Willingness, Mutual Consent & Personal Boundaries
	Consent *consent.Manager

	// Phase 3.5C-3C Intimate Relationship Forms & Independent Evolution
	RelForms *relforms.Manager

	// Phase 3.5C-3D Relationship Structures, Exclusivity & Multi-Partner Networks
	RelStructs *relstructures.Manager

	// Phase 3.5C-3E Post-Intimacy Psychology & Delayed Emotional Evaluation
	PostIntimacy *postintimacy.Manager

	// Phase 3.5C-3F Privacy, Secrets, Social Identity & Information Diffusion
	SocialInfo *socialinfo.Manager

	// Phase 3.5C-4A Relationship Maintenance, Passion Dynamics & Companionate Love
	LongTerm *longterm.Manager

	// Phase 3.5C-4B Relationship Conflict, Escalation, Apology, Forgiveness & Repair
	Conflict *conflict.Manager

	// Phase 3.5Z Causal Audit, Decision Breakdown & Invariant Checker
	Causal         *audit.CausalRecorder
	Invariants     *audit.SimulationInvariantChecker
	LastBreakdowns map[string][]behavior.DecisionBreakdown

	// Phase 3.6A Life Goals, Goal Hierarchy, Tasks, Evidence & Artifacts
	Goals *goals.Manager

	// Phase 3.6B-3 Commitment, Scheduling & Autonomous Planning
	Planning *planning.Manager

	// Phase 3.6B-4 Social Networks & Group Dynamics
	Groups *groups.Manager

	// Phase 3.7A-1 Psychosexual Runtime Foundation (Shadow Mode)
	PsychSexual *psychsexualadapter.RuntimeManager

	// Psychsexual VillageAdapter & PromptTranslator (LLM-injected dyadic evolution)
	EnablePsychsexual  bool
	VillagePsych       *psychsexual.VillageAdapter
	villagePsychAgents map[string]bool

	// Phase 3.8 Unified Motivation Module Registry
	Motivation              *motivation.Registry
	FollowUpPlanningEnabled bool

	// Private Space & Home Visiting System
	PrivateSpace *privatespace.Manager

	// Relationship & Living Arrangement
	Living *living.Manager

	// Phase 3.7O Run Observability & Persistent Logs
	RunLogger      *RunLogger
	RunMeta        RunManifest
	SnapshotSource string

	TodayInteractions      int
	TodayFirstMeetings     int
	TodayPositiveEvents    int
	TodayNegativeEvents    int
	TodayRejections        int
	TodayCommitments       int
	TodayMissedCommitments int

	pendingEvents []event.Event
	wsBroadcast   func(OutboundMsg)
}

func NewEngine(cfg *config.Bundle, store *storage.SQLiteStore, newWorld bool) (*Engine, error) {
	m, err := world.NewMap(cfg.Map)
	if err != nil {
		return nil, fmt.Errorf("init map: %w", err)
	}
	clk, err := clock.NewWorldClock(
		cfg.World.Clock.StartTime,
		cfg.World.Clock.StartDay,
		cfg.World.Clock.TimeScale,
		cfg.World.Clock.TickRate,
		cfg.World.Clock.Paused,
	)
	if err != nil {
		return nil, fmt.Errorf("init clock: %w", err)
	}

	eng := &Engine{
		Cfg:        cfg,
		Clock:      clk,
		Map:        m,
		Pathfinder: pathfinding.NewPathfinder(m),
		Bus:        event.NewBus(cfg.World.World.ID, 0, 2000),
		Store:      store,
		LLM:        &llm.MockProvider{},
		Budget: llm.NewBudgetTracker(
			cfg.LLM.Budget.Enabled,
			cfg.LLM.Budget.MaxCostPerRealDay,
			cfg.LLM.Budget.MaxCostPerRealMonth,
			cfg.LLM.Budget.MaxTokensPerWorldDay,
			cfg.LLM.Budget.MaxCallsPerAgentPerWorldDay,
		),
		Agents:        make(map[string]*agent.Agent, len(cfg.Characters)),
		Weather:       world.Weather(cfg.World.Clock.StartWeather),
		Seed:          cfg.World.World.Seed,
		RNG:           rand.New(rand.NewSource(cfg.World.World.Seed)),
		LastSnapAt:    time.Now(),
		MemStore:      memory.NewSocialStore(cfg.Social.Social.Memory.MaxRecentMemories),
		IntMgr:        interaction.NewManager(cfg.Social),
		Perceptions:   make(map[string]perception.Perception, len(cfg.Characters)),
		SocialDecider: &social.RuleBasedSocialDecisionProvider{},
		Psych:         psychology.NewEngine(cfg.Psychology, cfg.Drives),
		AttrGraph:     attraction.NewSparseGraph(cfg.Attraction),
		MetaMgr:       metacognition.NewManager(cfg.Metacognition, cfg.World.World.Seed),
		ExpMgr:        experience.NewManager(cfg.Experience),
		RelCog:        relcognition.NewManager(cfg.RelCognition),
		Courtship:     courtship.NewManager(cfg.Courtship),
		Intimacy:      intimacy.NewManager(cfg.Intimacy),
		Consent:       consent.NewManager(cfg.Consent),
		RelForms:      relforms.NewManager(cfg.IntimateForms),
		RelStructs:    relstructures.NewManager(cfg.RelStructures),
		PostIntimacy:  postintimacy.NewManager(cfg.PostIntimacy),
		SocialInfo:     socialinfo.NewManager(cfg.SocialInfo),
		LongTerm:       longterm.NewManager(cfg.LongTerm),
		Conflict:       conflict.NewManager(cfg.Conflict),
		Causal:         audit.NewCausalRecorder(true, 1000),
		Invariants:     audit.NewInvariantChecker(audit.InvariantObserve, cfg.World.World.Seed),
		LastBreakdowns: make(map[string][]behavior.DecisionBreakdown),
		Goals:          goals.NewManager(cfg.Goals),
		Planning:       planning.NewManager(),
		Groups:            groups.NewManager(),
		PsychSexual:       psychsexualadapter.NewRuntimeManager(cfg.PsychSexual, cfg.World.World.Seed),
		EnablePsychsexual:  cfg.PsychSexual.PsychSexual.Enabled,
		VillagePsych:       psychsexual.NewVillageAdapter(cfg.World.World.Seed),
		villagePsychAgents: make(map[string]bool),
		Motivation:              motivation.NewRegistry(),
		FollowUpPlanningEnabled: true,
		PrivateSpace: privatespace.NewManager(privatespace.Config{
			Enabled:                cfg.PrivateSpace.PrivateSpace.Enabled,
			JointActivitiesEnabled: cfg.PrivateSpace.PrivateSpace.JointActivitiesEnabled,
			AllowPartnerAutoEntry:  cfg.PrivateSpace.PrivateSpace.AllowPartnerAutoEntry,
			VisitCooldownSeconds:   cfg.PrivateSpace.PrivateSpace.VisitCooldownSeconds,
			MaxGuestsPerHome:       cfg.PrivateSpace.PrivateSpace.MaxGuestsPerHome,
		}),
		Living: living.NewManager(living.Config{
			Enabled:                 cfg.LivingArrangement.LivingArrangement.Enabled,
			MinTrustForSleepover:    cfg.LivingArrangement.LivingArrangement.MinTrustForSleepover,
			MinTrustForCohabitation: cfg.LivingArrangement.LivingArrangement.MinTrustForCohabitation,
			MinInteractionsForCohab: cfg.LivingArrangement.LivingArrangement.MinInteractionsForCohab,
			ExpectationGapThreshold: cfg.LivingArrangement.LivingArrangement.ExpectationGapThreshold,
		}),
	}
	for _, ch := range cfg.Characters {
		if ch.Home != "" {
			eng.PrivateSpace.RegisterSpace(ch.Home, ch.ID, "residence", 0.90)
		}
	}
	if cfg.Motivation.Motivation.Preset != "" {
		_ = eng.Motivation.ApplyPreset(cfg.Motivation.Motivation.Preset)
	} else {
		for modID, entry := range cfg.Motivation.Motivation.Modules {
			w := entry.Weight
			if w == 0 && entry.Mode == string(motivation.ModeActive) {
				w = 1.0
			}
			_ = eng.Motivation.SetWorldModule(motivation.ModuleID(modID), motivation.ModuleMode(entry.Mode), w)
		}
	}
	for aid, mods := range cfg.Motivation.Motivation.AgentOverrides {
		for modID, entry := range mods {
			w := entry.Weight
			if w == 0 && entry.Mode == string(motivation.ModeActive) {
				w = 1.0
			}
			_ = eng.Motivation.SetAgentOverride(aid, motivation.ModuleID(modID), motivation.ModuleMode(entry.Mode), w)
		}
	}
	if !cfg.PsychSexual.PsychSexual.Enabled {
		_ = eng.Motivation.SetWorldModule(motivation.ModPsychsexual, motivation.ModeOff, 1.0)
	} else if cfg.PsychSexual.PsychSexual.ShadowMode {
		_ = eng.Motivation.SetWorldModule(motivation.ModPsychsexual, motivation.ModeShadow, 1.0)
	}

	eng.Bus.Subscribe(func(ev event.Event) {
		eng.pendingEvents = append(eng.pendingEvents, ev)
		if eng.RunLogger != nil {
			eng.RunLogger.LogEvent(ev)
		}
		if eng.wsBroadcast != nil {
			eng.wsBroadcast(OutboundMsg{
				Version:   1,
				Type:      "EVENT_CREATED",
				Sequence:  ev.Sequence,
				WorldID:   ev.WorldID,
				WorldTime: ev.WorldTime,
				Payload:   ev,
			})
		}
	})

	// Try restoring from SQLite unless --new-world is explicitly requested
	if !newWorld && store != nil {
		snap, err := store.LoadLatestSnapshot(cfg.World.World.ID)
		if err != nil {
			return nil, fmt.Errorf("load snapshot: %w", err)
		}
		if snap != nil {
			if err := eng.restoreSnapshot(snap); err != nil {
				return nil, fmt.Errorf("restore snapshot: %w", err)
			}
			eng.SnapshotSource = "restored_sqlite"
			return eng, nil
		}
	}
	eng.SnapshotSource = "new_world"

	// Fresh world initialization
	for _, ch := range cfg.Characters {
		if _, err := eng.initAgentLocked(ch, AgentInstanceMeta{}, true); err != nil {
			return nil, err
		}
	}
	eng.RelMgr = relationship.NewManager(eng.AgentOrder, cfg.Social)

	eng.Bus.Emit(
		eng.Clock.WorldSeconds,
		event.WorldStarted,
		nil,
		event.Location{},
		fmt.Sprintf("世界「%s」开始运行。", cfg.World.World.Name),
		map[string]any{"seed": eng.Seed},
		nil,
	)

	return eng, nil
}

// AgentInstanceMeta records provenance from AgentLibrary without coupling the world instance to library edits.
type AgentInstanceMeta struct {
	SourceProfileID     string
	ProfileVersion      int
	MotivationOverrides map[string]config.MotivationModuleEntry
}

func (e *Engine) initAgentLocked(ch config.CharacterConfig, meta AgentInstanceMeta, renameHome bool) (*agent.Agent, error) {
	startPt := config.Point{X: 30, Y: 28}
	if e.Map != nil {
		if target, ok := e.Map.GetTarget(ch.Home); ok {
			startPt = target.Entrance
		}
		if renameHome && ch.Home != "" {
			e.Map.RenameBuilding(ch.Home, ch.Name+"宅")
		}
	}
	ag := agent.NewFromConfig(ch, startPt)
	ag.SourceProfileID = meta.SourceProfileID
	ag.ProfileVersion = meta.ProfileVersion
	ag.JoinedAtWorldSec = e.Clock.WorldSeconds
	e.Agents[ag.ID] = ag
	e.AgentOrder = append(e.AgentOrder, ag.ID)
	pst := e.Psych.InitAgent(ag.ID, ag.Personality, ag.Age)
	if ch.Gender != "" && pst.Drives != nil && pst.Drives.Identity != nil {
		switch ch.Gender {
		case "Male":
			pst.Drives.Identity.GenderIdentity = drives.GenderMale
			pst.Drives.Identity.SexualAttraction = drives.AttractionSpectrum{Female: 0.85, Male: 0.10, NonBinary: 0.15, Known: true}
			pst.Drives.Identity.RomanticAttraction = drives.AttractionSpectrum{Female: 0.85, Male: 0.10, NonBinary: 0.15, Known: true}
		case "Female":
			pst.Drives.Identity.GenderIdentity = drives.GenderFemale
			pst.Drives.Identity.SexualAttraction = drives.AttractionSpectrum{Male: 0.85, Female: 0.10, NonBinary: 0.15, Known: true}
			pst.Drives.Identity.RomanticAttraction = drives.AttractionSpectrum{Male: 0.85, Female: 0.10, NonBinary: 0.15, Known: true}
		}
	}
	e.MetaMgr.InitAgent(ag.ID, ag.Personality, pst.SelfConcept.Core.SelfAcceptance, pst.SelfConcept.Core.EmotionalAwareness, pst.SelfConcept.Core.ShameSensitivity)
	var baseP *drives.AttractionPreferenceProfile
	if pst.Drives != nil {
		baseP = pst.Drives.Preferences
	}
	e.ExpMgr.InitAgent(ag.ID, baseP)
	e.Courtship.InitAgent(ag.ID, ag.Personality)
	e.Intimacy.InitAgent(ag.ID, ag.Age, ag.Personality)
	e.Consent.InitAgent(ag.ID, ag.Age, ag.Age > 0, ag.Personality)
	e.RelStructs.InitAgent(ag.ID, ag.Personality)
	e.SocialInfo.InitAgent(ag.ID, ag.Personality)
	e.LongTerm.InitAgent(ag.ID, ag.Personality)
	e.Conflict.InitAgent(ag.ID, ag.Personality)
	e.Goals.InitAgent(ag.ID, ag.Occupation, ag.Likes, ag.Personality, ag.HomeID, ag.WorkplaceID, e.validGoalLocations(), "", e.Clock.WorldSeconds)
	e.Planning.InitAgent(ag.ID, ag.Personality)
	e.Groups.InitAgent(ag.ID, ag.Personality)
	if e.PsychSexual != nil && e.PsychSexual.Enabled {
		chCopy := ch
		e.PsychSexual.InitAgent(ag, &chCopy, e.Clock.WorldSeconds)
	}
	if e.EnablePsychsexual && e.VillagePsych != nil {
		chCopy := ch
		e.InitVillagePsychAgentCfg(ag, chCopy.PsychSexual)
	}
	for modID, entry := range meta.MotivationOverrides {
		if e.Motivation != nil {
			w := entry.Weight
			if w == 0 && entry.Mode == string(motivation.ModeActive) {
				w = 1.0
			}
			_ = e.Motivation.SetAgentOverride(ag.ID, motivation.ModuleID(modID), motivation.ModuleMode(entry.Mode), w)
		}
	}
	e.Bus.Emit(
		e.Clock.WorldSeconds,
		event.AgentCreated,
		[]string{ag.ID},
		event.Location{X: ag.X, Y: ag.Y, Target: ch.Home},
		fmt.Sprintf("%s来到这个世界。", ag.Name),
		map[string]any{"source_profile_id": meta.SourceProfileID, "profile_version": meta.ProfileVersion},
		nil,
	)
	return ag, nil
}

// AddAgent safely adds a new adult resident at a simulation step boundary, checking capacity and initializing all subsystems.
func (e *Engine) AddAgent(ch config.CharacterConfig, meta AgentInstanceMeta) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	if strings.TrimSpace(ch.ID) == "" {
		return fmt.Errorf("agent id must not be empty")
	}
	if strings.TrimSpace(ch.Name) == "" {
		return fmt.Errorf("agent name must not be empty")
	}
	if ch.Age < 18 {
		return fmt.Errorf("agent %q must be adult (>=18), got %d", ch.ID, ch.Age)
	}
	if _, exists := e.Agents[ch.ID]; exists {
		return fmt.Errorf("agent %q already exists in world", ch.ID)
	}

	if e.Map != nil {
		occ := make(map[string]int, len(e.Agents))
		for _, existing := range e.Agents {
			if existing.HomeID != "" {
				occ[existing.HomeID]++
			}
		}
		var resIDs []string
		var workIDs []string
		totalCap := 0
		for id, b := range e.Map.Buildings {
			if b.Type == "residential" || strings.HasPrefix(id, "house_") {
				resIDs = append(resIDs, id)
				cap := b.Capacity
				if cap <= 0 {
					cap = 1
				}
				totalCap += cap
			} else {
				workIDs = append(workIDs, id)
			}
		}
		sort.Strings(resIDs)
		sort.Strings(workIDs)

		if len(resIDs) > 0 {
			if len(e.Agents) >= totalCap {
				return fmt.Errorf("residential capacity full (%d/%d): cannot add %s without removing a resident or expanding housing", len(e.Agents), totalCap, ch.Name)
			}
			if ch.Home != "" {
				b, ok := e.Map.Buildings[ch.Home]
				if !ok {
					return fmt.Errorf("home building %q does not exist on map", ch.Home)
				}
				cap := b.Capacity
				if cap <= 0 {
					cap = 1
				}
				if occ[ch.Home] >= cap {
					return fmt.Errorf("home %q is at capacity (%d/%d)", ch.Home, occ[ch.Home], cap)
				}
			} else {
				bestID := ""
				bestOcc := 1 << 30
				for _, rid := range resIDs {
					b := e.Map.Buildings[rid]
					cap := b.Capacity
					if cap <= 0 {
						cap = 1
					}
					if occ[rid] < cap && occ[rid] < bestOcc {
						bestOcc = occ[rid]
						bestID = rid
					}
				}
				if bestID == "" {
					return fmt.Errorf("no residential building with free capacity")
				}
				ch.Home = bestID
			}
		}
		if ch.Workplace == "" && len(workIDs) > 0 {
			ch.Workplace = workIDs[0]
		}
	}

	if ch.Schedule.WakeHour == 0 && ch.Schedule.SleepHour == 0 {
		ch.Schedule = config.CharacterSchedule{WakeHour: 7, SleepHour: 23, WorkStart: 9, WorkEnd: 17}
	}
	if ch.Appearance.WalkSpeed <= 0 {
		ch.Appearance.WalkSpeed = 1.85
	}
	if ch.Appearance.Height <= 0 {
		ch.Appearance.Height = 1.0
	}

	ag, err := e.initAgentLocked(ch, meta, false)
	if err != nil {
		return err
	}
	if e.PrivateSpace != nil && ch.Home != "" {
		e.PrivateSpace.RegisterSpace(ch.Home, ag.ID, "residence", 0.90)
	}
	if e.RelMgr != nil {
		e.RelMgr.EnsureAgents(e.AgentOrder)
	}
	return nil
}

// RemoveAgent safely removes a resident from the running world, cancelling active interactions and cleaning directed state while preserving historical events.
func (e *Engine) RemoveAgent(agentID string) error {
	e.mu.Lock()
	defer e.mu.Unlock()

	ag, ok := e.Agents[agentID]
	if !ok {
		return fmt.Errorf("agent %q not found in world", agentID)
	}
	if e.IntMgr != nil {
		partners := e.IntMgr.CancelAgentInteractions(agentID, e.Clock.WorldSeconds)
		for _, pid := range partners {
			if p := e.Agents[pid]; p != nil {
				p.InteractionID = ""
			}
		}
	}
	if e.RelMgr != nil {
		e.RelMgr.RemoveAgent(agentID)
	}
	delete(e.Agents, agentID)
	filtered := make([]string, 0, len(e.AgentOrder))
	for _, id := range e.AgentOrder {
		if id != agentID {
			filtered = append(filtered, id)
		}
	}
	e.AgentOrder = filtered
	delete(e.LastBreakdowns, agentID)
	delete(e.villagePsychAgents, agentID)

	e.Bus.Emit(
		e.Clock.WorldSeconds,
		event.Type("AGENT_REMOVED"),
		[]string{agentID},
		event.Location{X: ag.X, Y: ag.Y, Target: ag.HomeID},
		fmt.Sprintf("%s离开了这个世界。", ag.Name),
		map[string]any{"source_profile_id": ag.SourceProfileID},
		nil,
	)
	return nil
}

// SetAgentProvenance updates provenance metadata and per-agent motivation overrides after world creation.
func (e *Engine) SetAgentProvenance(agentID, sourceProfileID string, profileVersion int, overrides map[string]config.MotivationModuleEntry) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if ag, ok := e.Agents[agentID]; ok {
		ag.SourceProfileID = sourceProfileID
		ag.ProfileVersion = profileVersion
		ag.JoinedAtWorldSec = e.Clock.WorldSeconds
	}
	if e.Motivation != nil {
		for modID, entry := range overrides {
			w := entry.Weight
			if w == 0 && entry.Mode == "active" {
				w = 1.0
			}
			_ = e.Motivation.SetAgentOverride(agentID, motivation.ModuleID(modID), motivation.ModuleMode(entry.Mode), w)
		}
	}
}

// InitVillagePsychAgent registers an agent into VillageAdapter using an explicit preset or personality-derived preset.
func (e *Engine) InitVillagePsychAgent(ag *agent.Agent, preset string) {
	if preset == "" {
		e.InitVillagePsychAgentCfg(ag, nil)
		return
	}
	e.InitVillagePsychAgentCfg(ag, &config.PsychSexualTraitsConfig{Preset: preset})
}

// InitVillagePsychAgentCfg registers an agent into VillageAdapter, merging preset defaults with per-character YAML overrides (including "Custom").
func (e *Engine) InitVillagePsychAgentCfg(ag *agent.Agent, psCfg *config.PsychSexualTraitsConfig) {
	if ag == nil || e.VillagePsych == nil {
		return
	}
	presetName := ""
	if psCfg != nil {
		presetName = psCfg.Preset
	}
	if presetName == "" {
		switch {
		case ag.Personality.Neuroticism >= 0.70 && ag.Personality.Extraversion < 0.45:
			presetName = "SMCognitiveOffload"
		case ag.Personality.Extraversion >= 0.65 && ag.Personality.Conscientiousness >= 0.55:
			presetName = "SMDominantCaretaker"
		case ag.Personality.Openness >= 0.70 && ag.Personality.Neuroticism < 0.40:
			presetName = "HighArousalTransfer"
		default:
			presetName = "Balanced"
		}
	}

	var baseTraits psychsexual.Traits
	foundPreset := false
	for _, pr := range psychsexual.BuiltinPresets() {
		if pr.Name == presetName {
			baseTraits = pr.Traits
			foundPreset = true
			break
		}
	}
	if !foundPreset {
		baseTraits = psychsexual.BuiltinPresets()[0].Traits
	}
	if baseTraits.Preferences == nil {
		baseTraits.Preferences = make(map[psychsexual.PrefType]float64)
	}
	if baseTraits.HardLimits == nil {
		baseTraits.HardLimits = make(map[psychsexual.PrefType]bool)
	}

	if psCfg != nil {
		if psCfg.SES != nil {
			baseTraits.SES = *psCfg.SES
		}
		if psCfg.SIS1 != nil {
			baseTraits.SIS1 = *psCfg.SIS1
		}
		if psCfg.SIS2 != nil {
			baseTraits.SIS2 = *psCfg.SIS2
		}
		if psCfg.Wet != nil {
			baseTraits.Wet = *psCfg.Wet
		}
		if psCfg.Gamma != nil {
			baseTraits.Gamma = *psCfg.Gamma
		}
		if psCfg.AlphaGap != nil {
			baseTraits.AlphaGap = *psCfg.AlphaGap
		}
		if psCfg.LambdaP != nil {
			baseTraits.LambdaP = *psCfg.LambdaP
		}
		if psCfg.LambdaC != nil {
			baseTraits.LambdaC = *psCfg.LambdaC
		}
		if psCfg.Tau != nil {
			baseTraits.Tau = *psCfg.Tau
		}
		if psCfg.MinSIS1 != nil {
			baseTraits.MinSIS1 = *psCfg.MinSIS1
		}
		if psCfg.MinSIS2 != nil {
			baseTraits.MinSIS2 = *psCfg.MinSIS2
		}
		if psCfg.MinAlphaGap != nil {
			baseTraits.MinAlphaGap = *psCfg.MinAlphaGap
		}
		if psCfg.MinGroupSIS2 != nil {
			baseTraits.MinGroupSIS2 = *psCfg.MinGroupSIS2
		}
		if psCfg.Plasticity != nil {
			baseTraits.Plasticity = *psCfg.Plasticity
		}
		if psCfg.Preferences != nil {
			prefs := make(map[psychsexual.PrefType]float64, len(psCfg.Preferences))
			for k, v := range psCfg.Preferences {
				prefs[psychsexual.PrefType(k)] = v
			}
			baseTraits.Preferences = prefs
		}
		if psCfg.HardLimits != nil {
			limits := make(map[psychsexual.PrefType]bool, len(psCfg.HardLimits))
			for k, v := range psCfg.HardLimits {
				limits[psychsexual.PrefType(k)] = v
			}
			baseTraits.HardLimits = limits
		}
	}

	e.VillagePsych.RegisterAgentWithTraits(ag.ID, ag.Name, psychsexual.PresetName(presetName), baseTraits)
	if e.villagePsychAgents == nil {
		e.villagePsychAgents = make(map[string]bool)
	}
	e.villagePsychAgents[ag.ID] = true
}

func (e *Engine) SetBroadcaster(fn func(OutboundMsg)) {
	e.mu.Lock()
	e.wsBroadcast = fn
	e.mu.Unlock()
}

func (e *Engine) randSource() *rand.Rand {
	e.RNGCalls++
	return e.RNG
}

func (e *Engine) restoreSnapshot(snap *storage.WorldSnapshot) error {
	e.Clock.WorldSeconds = snap.WorldSeconds
	e.Clock.TimeScale = snap.TimeScale
	e.Clock.Paused = snap.Paused
	e.Weather = world.Weather(snap.Weather)
	e.Seed = snap.Seed
	e.RNG = rand.New(rand.NewSource(snap.Seed))
	for i := int64(0); i < snap.RNGCalls; i++ {
		_ = e.RNG.Int63()
	}
	e.RNGCalls = snap.RNGCalls
	e.LastPerceptionAt = snap.LastPerceptionAt
	e.LastMetaAt = snap.LastMetaAt
	e.ActionSeq = snap.ActionSeq
	e.PathFails = snap.PathFails
	if snap.DailyStats != nil {
		e.TodayInteractions = snap.DailyStats.TodayInteractions
		e.TodayFirstMeetings = snap.DailyStats.TodayFirstMeetings
		e.TodayPositiveEvents = snap.DailyStats.TodayPositiveEvents
		e.TodayNegativeEvents = snap.DailyStats.TodayNegativeEvents
		e.TodayRejections = snap.DailyStats.TodayRejections
		e.TodayCommitments = snap.DailyStats.TodayCommitments
		e.TodayMissedCommitments = snap.DailyStats.TodayMissedCommitments
	}
	if len(snap.PerceptionsJSON) > 0 {
		var percs map[string]perception.Perception
		if err := json.Unmarshal(snap.PerceptionsJSON, &percs); err == nil && percs != nil {
			e.Perceptions = percs
		}
	}
	e.Bus = event.NewBus(e.Cfg.World.World.ID, snap.EventSeq, 2000)
	e.Bus.Subscribe(func(ev event.Event) {
		e.pendingEvents = append(e.pendingEvents, ev)
		if e.RunLogger != nil {
			e.RunLogger.LogEvent(ev)
		}
		if e.wsBroadcast != nil {
			e.wsBroadcast(OutboundMsg{
				Version:   1,
				Type:      "EVENT_CREATED",
				Sequence:  ev.Sequence,
				WorldID:   ev.WorldID,
				WorldTime: ev.WorldTime,
				Payload:   ev,
			})
		}
	})

	var list []*agent.Agent
	if err := json.Unmarshal(snap.AgentsJSON, &list); err != nil {
		return err
	}
	e.Agents = make(map[string]*agent.Agent, len(list))
	e.AgentOrder = e.AgentOrder[:0]
	for _, ag := range list {
		if ag.Cooldowns == nil {
			ag.Cooldowns = make(map[behavior.ActionType]int64)
		}
		if ag.Stats.VisitedLocations == nil {
			ag.Stats.VisitedLocations = make(map[string]int)
		}
		e.Map.RenameBuilding(ag.HomeID, ag.Name+"宅")
		e.Agents[ag.ID] = ag
		e.AgentOrder = append(e.AgentOrder, ag.ID)
	}
	e.RelMgr = relationship.NewManager(e.AgentOrder, e.Cfg.Social)
	if len(snap.RelationshipsJSON) > 0 {
		var rels []relationship.Relationship
		if err := json.Unmarshal(snap.RelationshipsJSON, &rels); err == nil {
			for _, r := range rels {
				e.RelMgr.Set(r)
			}
		}
	}
	var activeInts []*interaction.Interaction
	if len(snap.InteractionsJSON) > 0 {
		_ = json.Unmarshal(snap.InteractionsJSON, &activeInts)
	}
	var commits []*interaction.Commitment
	if len(snap.CommitmentsJSON) > 0 {
		_ = json.Unmarshal(snap.CommitmentsJSON, &commits)
	}
	e.IntMgr.Restore(activeInts, commits)
	if len(snap.MemoriesJSON) > 0 {
		var mems []memory.SocialMemory
		if err := json.Unmarshal(snap.MemoriesJSON, &mems); err == nil {
			e.MemStore.Restore(mems)
		}
	}
	if len(snap.PsychologyJSON) > 0 {
		var pstates []*psychology.AgentPsychState
		if err := json.Unmarshal(snap.PsychologyJSON, &pstates); err == nil {
			e.Psych.RestoreStates(pstates)
		}
	} else {
		for _, id := range e.AgentOrder {
			e.Psych.InitAgent(id, e.Agents[id].Personality, e.Agents[id].Age)
		}
	}
	if len(snap.AttractionJSON) > 0 {
		var astates []*attraction.AttractionState
		if err := json.Unmarshal(snap.AttractionJSON, &astates); err == nil {
			e.AttrGraph.RestoreStates(astates)
		}
	}
	if len(snap.MetacognitionJSON) > 0 {
		var mstates []*metacognition.AgentMetaState
		if err := json.Unmarshal(snap.MetacognitionJSON, &mstates); err == nil {
			e.MetaMgr.RestoreStates(mstates)
		}
	} else {
		for _, id := range e.AgentOrder {
			if pst, ok := e.Psych.GetState(id); ok {
				e.MetaMgr.InitAgent(id, e.Agents[id].Personality, pst.SelfConcept.Core.SelfAcceptance, pst.SelfConcept.Core.EmotionalAwareness, pst.SelfConcept.Core.ShameSensitivity)
			}
		}
	}
	if len(snap.ExperienceJSON) > 0 {
		var ests []*experience.AgentDevState
		if err := json.Unmarshal(snap.ExperienceJSON, &ests); err == nil {
			e.ExpMgr.RestoreStates(ests)
		}
	} else {
		for _, id := range e.AgentOrder {
			var baseP *drives.AttractionPreferenceProfile
			if pst, ok := e.Psych.GetState(id); ok && pst.Drives != nil {
				baseP = pst.Drives.Preferences
			}
			e.ExpMgr.InitAgent(id, baseP)
		}
	}
	if len(snap.RelCognitionJSON) > 0 && e.RelCog != nil {
		var rcState relcognition.PersistedState
		if err := json.Unmarshal(snap.RelCognitionJSON, &rcState); err == nil {
			e.RelCog.RestoreState(rcState)
		}
	}
	if len(snap.CourtshipJSON) > 0 && e.Courtship != nil {
		var csState courtship.PersistedState
		if err := json.Unmarshal(snap.CourtshipJSON, &csState); err == nil {
			e.Courtship.RestoreState(csState)
		}
	} else if e.Courtship != nil {
		for _, id := range e.AgentOrder {
			e.Courtship.InitAgent(id, e.Agents[id].Personality)
		}
	}
	if len(snap.IntimacyJSON) > 0 && e.Intimacy != nil {
		var imState intimacy.PersistedState
		if err := json.Unmarshal(snap.IntimacyJSON, &imState); err == nil {
			e.Intimacy.RestoreState(imState)
		}
	} else if e.Intimacy != nil {
		for _, id := range e.AgentOrder {
			e.Intimacy.InitAgent(id, e.Agents[id].Age, e.Agents[id].Personality)
		}
	}
	if len(snap.ConsentJSON) > 0 && e.Consent != nil {
		var cState consent.PersistedState
		if err := json.Unmarshal(snap.ConsentJSON, &cState); err == nil {
			e.Consent.RestoreState(cState)
		}
	} else if e.Consent != nil {
		for _, id := range e.AgentOrder {
			e.Consent.InitAgent(id, e.Agents[id].Age, e.Agents[id].Age > 0, e.Agents[id].Personality)
		}
	}
	if len(snap.IntimateFormsJSON) > 0 && e.RelForms != nil {
		var rfState relforms.PersistedState
		if err := json.Unmarshal(snap.IntimateFormsJSON, &rfState); err == nil {
			e.RelForms.RestoreState(rfState)
		}
	}
	if len(snap.RelStructuresJSON) > 0 && e.RelStructs != nil {
		var rsState relstructures.PersistedState
		if err := json.Unmarshal(snap.RelStructuresJSON, &rsState); err == nil {
			e.RelStructs.RestoreState(rsState)
		}
	} else if e.RelStructs != nil {
		for _, id := range e.AgentOrder {
			e.RelStructs.InitAgent(id, e.Agents[id].Personality)
		}
	}
	if len(snap.PostIntimacyJSON) > 0 && e.PostIntimacy != nil {
		var piState postintimacy.PersistedState
		if err := json.Unmarshal(snap.PostIntimacyJSON, &piState); err == nil {
			e.PostIntimacy.RestoreState(piState)
		}
	}
	if len(snap.SocialInfoJSON) > 0 && e.SocialInfo != nil {
		var siState socialinfo.PersistedState
		if err := json.Unmarshal(snap.SocialInfoJSON, &siState); err == nil {
			e.SocialInfo.RestoreState(siState)
		}
	} else if e.SocialInfo != nil {
		for _, id := range e.AgentOrder {
			e.SocialInfo.InitAgent(id, e.Agents[id].Personality)
		}
	}
	if len(snap.LongTermJSON) > 0 && e.LongTerm != nil {
		var ltState longterm.PersistedState
		if err := json.Unmarshal(snap.LongTermJSON, &ltState); err == nil {
			e.LongTerm.RestoreState(ltState)
		}
	} else if e.LongTerm != nil {
		for _, id := range e.AgentOrder {
			e.LongTerm.InitAgent(id, e.Agents[id].Personality)
		}
	}
	if len(snap.ConflictJSON) > 0 && e.Conflict != nil {
		var cState conflict.SnapshotPayload
		if err := json.Unmarshal(snap.ConflictJSON, &cState); err == nil {
			e.Conflict.RestoreState(cState)
		}
	} else if e.Conflict != nil {
		for _, id := range e.AgentOrder {
			e.Conflict.InitAgent(id, e.Agents[id].Personality)
		}
	}
	if len(snap.GoalsJSON) > 0 && e.Goals != nil {
		var gState goals.SnapshotPayload
		if err := json.Unmarshal(snap.GoalsJSON, &gState); err == nil {
			e.Goals.RestoreState(gState)
		}
	} else if e.Goals != nil {
		locs := e.validGoalLocations()
		for _, id := range e.AgentOrder {
			ag := e.Agents[id]
			e.Goals.InitAgent(id, ag.Occupation, ag.Likes, ag.Personality, ag.HomeID, ag.WorkplaceID, locs, "", e.Clock.WorldSeconds)
		}
	}
	if len(snap.PlanningJSON) > 0 && e.Planning != nil {
		var pState planning.SnapshotPayload
		if err := json.Unmarshal(snap.PlanningJSON, &pState); err == nil {
			e.Planning.RestoreState(pState)
		}
	} else if e.Planning != nil {
		for _, id := range e.AgentOrder {
			e.Planning.InitAgent(id, e.Agents[id].Personality)
		}
	}
	if len(snap.GroupsJSON) > 0 && e.Groups != nil {
		var gState groups.SnapshotPayload
		if err := json.Unmarshal(snap.GroupsJSON, &gState); err == nil {
			e.Groups.RestoreState(gState)
		}
	} else if e.Groups != nil {
		for _, id := range e.AgentOrder {
			e.Groups.InitAgent(id, e.Agents[id].Personality)
		}
	}
	if len(snap.PrivateSpaceJSON) > 0 && e.PrivateSpace != nil {
		var ps privatespace.PersistedState
		if err := json.Unmarshal(snap.PrivateSpaceJSON, &ps); err == nil {
			e.PrivateSpace.RestoreState(ps)
		}
	}
	if len(snap.LivingJSON) > 0 && e.Living != nil {
		var lv living.PersistedState
		if err := json.Unmarshal(snap.LivingJSON, &lv); err == nil {
			e.Living.RestoreState(lv)
		}
	}
	if e.PsychSexual != nil && e.PsychSexual.Enabled {
		if len(snap.PsychSexualJSON) > 0 && e.PsychSexual.PersistenceEnabled {
			var psState psychsexualadapter.PersistedRuntimeState
			if err := json.Unmarshal(snap.PsychSexualJSON, &psState); err == nil {
				e.PsychSexual.RestoreState(psState)
			}
		} else {
			charByID := make(map[string]config.CharacterConfig, len(e.Cfg.Characters))
			for _, ch := range e.Cfg.Characters {
				charByID[ch.ID] = ch
			}
			for _, id := range e.AgentOrder {
				var chPtr *config.CharacterConfig
				if ch, ok := charByID[id]; ok {
					chCopy := ch
					chPtr = &chCopy
				}
				e.PsychSexual.InitAgent(e.Agents[id], chPtr, e.Clock.WorldSeconds)
			}
		}
	}
	if e.EnablePsychsexual && e.VillagePsych != nil {
		charByID := make(map[string]config.CharacterConfig, len(e.Cfg.Characters))
		for _, ch := range e.Cfg.Characters {
			charByID[ch.ID] = ch
		}
		for _, id := range e.AgentOrder {
			var psCfg *config.PsychSexualTraitsConfig
			if ch, ok := charByID[id]; ok {
				psCfg = ch.PsychSexual
			}
			e.InitVillagePsychAgentCfg(e.Agents[id], psCfg)
		}
	}
	return nil
}

// StepReal advances the simulation by realDt seconds (used by the real-time server loop).
// Sub-steps large simulated deltas and releases e.mu between chunks so HTTP/WS handlers are never starved.
func (e *Engine) StepReal(realDt float64) {
	if realDt <= 0 {
		return
	}
	if realDt > 0.15 {
		realDt = 0.15
	}
	e.mu.RLock()
	paused := e.Clock.Paused
	scale := e.Clock.TimeScale
	e.mu.RUnlock()
	if paused || scale <= 0 {
		return
	}

	remaining := realDt * scale
	const maxSubStep = 15.0
	const maxChunks = 10
	for i := 0; i < maxChunks && remaining > 1e-6; i++ {
		chunk := remaining
		if chunk > maxSubStep {
			chunk = maxSubStep
		}
		e.mu.Lock()
		simDt, dayChanged := e.Clock.AdvanceSim(chunk)
		if simDt > 0 {
			e.stepSimLocked(simDt, dayChanged)
		}
		e.mu.Unlock()
		remaining -= chunk
	}
}

// StepSim advances the simulation by exact simDt seconds (used by headless simulation and /control/step).
func (e *Engine) StepSim(simDt float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	_, dayChanged := e.Clock.AdvanceSim(simDt)
	e.stepSimLocked(simDt, dayChanged)
}

func (e *Engine) stepSimLocked(simDt float64, dayChanged bool) {
	now := e.Clock.WorldSeconds
	if dayChanged {
		e.Bus.Emit(now, event.DayStarted, nil, event.Location{},
			fmt.Sprintf("第 %d 天开始了（%s）。", e.Clock.Day(), e.Clock.FormattedDate()),
			map[string]any{"day": e.Clock.Day()}, nil)
		e.maybeChangeWeatherLocked(now)
		if e.Planning != nil {
			dayStart := now - (now % 86400)
			for _, id := range e.AgentOrder {
				ag := e.Agents[id]
				var goalSched *planning.ScheduleEntry
				if e.Goals != nil {
					gc := e.Goals.CandidateActionsForAgent(id, 0.9, 0.9, nil, nil, now)
					if len(gc) > 0 {
						goalSched = &planning.ScheduleEntry{
							SourceID:         gc[0].TaskID,
							ActionType:       gc[0].ActionType,
							Title:            gc[0].Reason,
							ExpectedDuration: gc[0].DurationSec,
							LocationID:       gc[0].TargetLocationID,
						}
					}
				}
				e.Planning.GenerateDailySchedule(id, ag.HomeID, ag.WorkplaceID, ag.Schedule, e.Clock.Day(), dayStart, goalSched, now)
			}
		}
	}

	isBadWeather := e.Weather == world.WeatherRain

	// Count nearby agents for social/solitude dynamics
	nearbyCount := make(map[string]int, len(e.AgentOrder))
	for i, idA := range e.AgentOrder {
		a := e.Agents[idA]
		for j := i + 1; j < len(e.AgentOrder); j++ {
			idB := e.AgentOrder[j]
			b := e.Agents[idB]
			dx := a.X - b.X
			dy := a.Y - b.Y
			if dx*dx+dy*dy <= 25.0 { // within 5 tiles
				nearbyCount[idA]++
				nearbyCount[idB]++
			}
		}
	}

	// Build dynamic occupied positions map
	occupied := make(map[config.Point]bool, len(e.AgentOrder))
	for _, id := range e.AgentOrder {
		ag := e.Agents[id]
		if !ag.Indoors {
			occupied[ag.GridPos()] = true
		}
	}

	for _, id := range e.AgentOrder {
		ag := e.Agents[id]

		isSleeping := ag.CurrentAction != nil && ag.CurrentAction.Type == behavior.ActionSleep && ag.CurrentAction.Status == behavior.StatusRunning
		isResting := ag.CurrentAction != nil && (ag.CurrentAction.Type == behavior.ActionRest || ag.CurrentAction.Type == behavior.ActionSit) && ag.CurrentAction.Status == behavior.StatusRunning

		ag.Needs.UpdatePassive(
			simDt,
			e.Cfg.Behaviors,
			ag.Personality,
			isSleeping,
			isResting,
			nearbyCount[id],
			isBadWeather,
			ag.Indoors,
		)
		e.clampDisabledModuleNeedsLocked(ag)
		ag.Emotions.Update(
			simDt,
			e.Cfg.Behaviors.EmotionRates.BaselineRecoveryPerHour,
			ag.Personality,
			ag.Needs,
			isBadWeather,
		)

		// Process current action
		if ag.CurrentAction != nil && ag.CurrentAction.Status == behavior.StatusRunning {
			act := ag.CurrentAction
			arrived := ag.UpdatePositionFromPath(now)
			if arrived && act.EntersBuilding && !ag.Indoors && act.BuildingID != "" {
				canEnter := true
				if e.PrivateSpace != nil && e.PrivateSpace.Cfg.Enabled && e.PrivateSpace.IsResidence(act.BuildingID) {
					if !e.PrivateSpace.HasValidAccess(act.BuildingID, ag.ID, now) {
						canEnter = false
						act.EntersBuilding = false
						act.Status = behavior.StatusCancelled
						ag.CurrentAction = nil
						e.Bus.Emit(now, event.HomeVisitRejected, []string{ag.ID},
							event.Location{X: ag.X, Y: ag.Y, Target: act.BuildingID},
							fmt.Sprintf("%s未经许可无法进入私人住宅%s。", ag.Name, e.targetName(act.BuildingID)),
							map[string]any{"space_id": act.BuildingID, "outcome": "permission_required"}, nil)
					}
				}
				if canEnter {
					ag.Indoors = true
					ag.BuildingID = act.BuildingID
					if e.PrivateSpace != nil {
						e.PrivateSpace.EnterSpace(act.BuildingID, ag.ID)
					}
					e.Bus.Emit(now, event.AgentEnteredBuilding, []string{ag.ID},
						event.Location{X: ag.X, Y: ag.Y, Target: act.BuildingID},
						fmt.Sprintf("%s进入了%s。", ag.Name, e.targetName(act.BuildingID)),
						map[string]any{"building_id": act.BuildingID}, nil)
				}
			}

			// Track work/sleep stats
			if arrived {
				if act.Type == behavior.ActionSleep {
					ag.Stats.SleepSeconds += int64(math.Round(simDt))
				} else if act.Type == behavior.ActionWork || act.Type == behavior.ActionFarm || act.Type == behavior.ActionFish {
					ag.Stats.WorkSeconds += int64(math.Round(simDt))
				}
			}

			// Completion check
			if now >= act.EndTime {
				act.Status = behavior.StatusCompleted
				behavior.ApplyCompletionEffects(act.Type, &ag.Needs, &ag.Emotions, ag.Personality)
				if act.Type == behavior.ActionWork || act.Type == behavior.ActionFarm || act.Type == behavior.ActionFish {
					if pst, ok := e.Psych.GetState(ag.ID); ok {
						pst.SelfConcept.Objective.WorkSamples++
						n := float64(pst.SelfConcept.Objective.WorkSamples)
						pst.SelfConcept.Objective.WorkCompletionRate = ((pst.SelfConcept.Objective.WorkCompletionRate * (n - 1)) + 1.0) / n
					}
					e.Psych.ProcessPerceivedEvent(psychology.PerceivedEvent{
						EventID:         act.ActionID + "_done",
						EventType:       "WorkSucceeded",
						AgentID:         ag.ID,
						ExpectedOutcome: 0.70,
						ActualOutcome:   0.85,
						Importance:      0.45,
						Repairability:   0.70,
						Summary:         fmt.Sprintf("完成了%s", actionLabel(act.Type)),
						WorldTime:       now,
					}, ag.Personality, ag.Needs, nil, 1)
				}
				if act.Type == behavior.ActionEat {
					ag.Stats.EatCount++
				}
				if act.Target != "" {
					ag.Stats.VisitedLocations[act.Target]++
				}
				ag.RecordHistory(agent.HistoryEntry{
					WorldTime: now,
					Action:    act.Type,
					Target:    act.Target,
					Reason:    act.Reason,
					Status:    behavior.StatusCompleted,
				})
				evDone := e.Bus.Emit(now, event.ActionCompleted, []string{ag.ID},
					event.Location{X: ag.X, Y: ag.Y, Target: act.Target},
					fmt.Sprintf("%s完成了%s。", ag.Name, actionLabel(act.Type)),
					map[string]any{"action_id": act.ActionID, "action_type": act.Type}, nil)
				if e.Planning != nil {
					e.Planning.RecordExecutionLearning(ag.ID, act.Type, now-act.ArriveTime, true, now)
				}
				if act.TaskID != "" && e.Goals != nil {
					effDur := now - act.ArriveTime
					if effDur < 0 {
						effDur = 0
					}
					gres := e.Goals.OnActionProgressOrComplete(ag.ID, act.TaskID, act.ActionID, evDone.EventID, act.Target, effDur, false, now)
					if gres.ProjectCompleted && gres.RewardDelta > 0 {
						e.Psych.ProcessPerceivedEvent(psychology.PerceivedEvent{
							EventID:         act.ActionID + "_proj_done",
							EventType:       "GoalProjectCompleted",
							AgentID:         ag.ID,
							ExpectedOutcome: 0.70,
							ActualOutcome:   0.70 + gres.RewardDelta,
							Importance:      0.70,
							Repairability:   0.90,
							Summary:         fmt.Sprintf("完成项目：%s", gres.CompletedTitle),
							WorldTime:       now,
						}, ag.Personality, ag.Needs, nil, 1)
					}
				}
				e.broadcastMsg("ACTION_COMPLETE", now, act)
				if behavior.IsPsychsexualAction(act.Type) {
					e.completePsychsexualActionLocked(ag, act, now)
				} else if act.Type == behavior.ActionVisitHome {
					e.handleHomeVisitArrivalLocked(ag, act, now)
				} else if act.Type == behavior.ActionLeaveHome && ag.Indoors {
					prevB := ag.BuildingID
					ag.Indoors = false
					ag.BuildingID = ""
					if e.PrivateSpace != nil {
						e.PrivateSpace.LeaveSpace(prevB, ag.ID)
					}
					e.Bus.Emit(now, event.AgentExitedBuilding, []string{ag.ID},
						event.Location{X: ag.X, Y: ag.Y, Target: prevB},
						fmt.Sprintf("%s离开了%s。", ag.Name, e.targetName(prevB)),
						map[string]any{"building_id": prevB}, nil)
				}
				ag.Cooldowns[act.Type] = now + 300
				ag.CurrentAction = nil
			} else if act.Interruptible && e.needsUrgentInterruption(ag) && now-ag.LastDecisionAt >= int64(e.Cfg.Behaviors.Decision.MinReevaluateSeconds) {
				// Urgent need interrupts low-priority action
				act.Status = behavior.StatusCancelled
				if act.TaskID != "" && e.Goals != nil {
					effDur := now - act.ArriveTime
					if effDur < 0 {
						effDur = 0
					}
					e.Goals.OnActionProgressOrComplete(ag.ID, act.TaskID, act.ActionID, "", act.Target, effDur, true, now)
				}
				ag.RecordHistory(agent.HistoryEntry{
					WorldTime: now,
					Action:    act.Type,
					Target:    act.Target,
					Reason:    "紧急需求中断",
					Status:    behavior.StatusCancelled,
				})
				e.Bus.Emit(now, event.ActionCancelled, []string{ag.ID},
					event.Location{X: ag.X, Y: ag.Y, Target: act.Target},
					fmt.Sprintf("%s因紧急需求中断了%s。", ag.Name, actionLabel(act.Type)),
					map[string]any{"action_id": act.ActionID}, nil)
				e.broadcastMsg("ACTION_CANCEL", now, act)
				ag.CurrentAction = nil
			}
		}

		// Choose new action if idle
		if ag.CurrentAction == nil && now-ag.LastDecisionAt >= int64(e.Cfg.Behaviors.Decision.MinReevaluateSeconds) {
			if !e.trySocialDecisionLocked(ag, now, occupied) {
				e.decideNextActionLocked(ag, now, occupied)
			}
		}
	}

	// Step Phase 3 social simulation
	e.stepSocialLocked(simDt, now, dayChanged)
	// Step Phase 3.5A psychology dynamics
	e.Psych.StepDynamics(simDt, now)

	// Phase 3.5Z runtime invariant checks (finite & [0,1] bounds)
	if e.Invariants != nil {
		for _, id := range e.AgentOrder {
			ag := e.Agents[id]
			e.Invariants.CheckRange01(now, id, "Needs.Hunger", ag.Needs.Hunger)
			e.Invariants.CheckRange01(now, id, "Needs.Energy", ag.Needs.Energy)
			e.Invariants.CheckRange01(now, id, "Needs.Social", ag.Needs.Social)
			e.Invariants.CheckRange01(now, id, "Emotions.Anxiety", ag.Emotions.Anxiety)
			e.Invariants.CheckRange01(now, id, "Emotions.Loneliness", ag.Emotions.Loneliness)
		}
	}

	// Flush pending events periodically
	if e.Store != nil && len(e.pendingEvents) >= 50 {
		_ = e.Store.SaveEvents(e.pendingEvents)
		e.pendingEvents = e.pendingEvents[:0]
	}

	// Periodic snapshot
	if e.Store != nil && e.Cfg.World.Storage.SnapshotIntervalSeconds > 0 {
		if time.Since(e.LastSnapAt) >= time.Duration(e.Cfg.World.Storage.SnapshotIntervalSeconds)*time.Second {
			_ = e.saveSnapshotLocked()
			e.LastSnapAt = time.Now()
		}
	}
}

func (e *Engine) clampDisabledModuleNeedsLocked(ag *agent.Agent) {
	if ag == nil || e.Motivation == nil {
		return
	}
	if m, _, _ := e.Motivation.Resolve(ag.ID, motivation.ModPhysiology); m != motivation.ModeActive {
		ag.Needs.Hunger = 1.0
		ag.Needs.Energy = 1.0
	}
	if m, _, _ := e.Motivation.Resolve(ag.ID, motivation.ModRest); m != motivation.ModeActive {
		ag.Needs.Comfort = 1.0
		ag.Needs.Solitude = 1.0
	}
	if m, _, _ := e.Motivation.Resolve(ag.ID, motivation.ModEntertainment); m != motivation.ModeActive {
		ag.Needs.Entertainment = 1.0
	}
}

func (e *Engine) needsUrgentInterruption(ag *agent.Agent) bool {
	if e.Motivation != nil {
		if physMode, _, _ := e.Motivation.Resolve(ag.ID, motivation.ModPhysiology); physMode != motivation.ModeActive {
			return false
		}
	}
	th := e.Cfg.Behaviors.Decision.UrgentThreshold
	if ag.Needs.Hunger < th && ag.CurrentAction.Type != behavior.ActionEat {
		return true
	}
	if ag.Needs.Energy < th && ag.CurrentAction.Type != behavior.ActionSleep {
		return true
	}
	if e.Weather == world.WeatherRain && !ag.Indoors && ag.CurrentAction.Type != behavior.ActionSeekShelter {
		return true
	}
	return false
}

func (e *Engine) decideNextActionLocked(ag *agent.Agent, now int64, occupied map[config.Point]bool) {
	ag.LastDecisionAt = now
	effHome := e.effectiveHomeIDLocked(ag)
	if effHome == "" {
		effHome = ag.HomeID
	}
	ctx := behavior.EvalContext{
		AgentID:      ag.ID,
		HomeID:       effHome,
		WorkplaceID:  ag.WorkplaceID,
		Occupation:   ag.Occupation,
		Schedule:     ag.Schedule,
		Personality:  ag.Personality,
		Needs:        ag.Needs,
		Emotions:     ag.Emotions,
		Pos:          ag.GridPos(),
		CurrentAct:   ag.CurrentAction,
		Hour:         e.Clock.Hour(),
		IsNight:      e.Clock.IsNight(),
		Weather:      e.Weather,
		WorldTime:    now,
		Cooldowns:    ag.Cooldowns,
		Map:          e.Map,
		BehaviorsCfg: e.Cfg.Behaviors,
		RNG:          e.randSource(),
	}
	candidates := behavior.EvaluateCandidates(ctx)
	if e.Goals != nil {
		gcands := e.Goals.CandidateActionsForAgent(ag.ID, ag.Needs.Energy, ag.Needs.Hunger, ag.Cooldowns, func(locID string) bool {
			_, ok := e.Map.GetTarget(locID)
			return ok
		}, now)
		for _, gc := range gcands {
			if tgt, ok := e.Map.GetTarget(gc.TargetLocationID); ok {
				dx := float64(tgt.Entrance.X - ag.GridPos().X)
				dy := float64(tgt.Entrance.Y - ag.GridPos().Y)
				distPen := math.Min(0.35, math.Sqrt(dx*dx+dy*dy)/120.0)
				enters := tgt.Kind == "building"
				bID := ""
				if enters {
					bID = tgt.ID
				}
				candidates = append(candidates, behavior.Candidate{
					Type:           gc.ActionType,
					Target:         tgt.ID,
					TargetPoint:    tgt.Entrance,
					DurationSec:    gc.DurationSec,
					Priority:       0.68,
					Score:          gc.GoalContribution - distPen,
					Interruptible:  true,
					Reason:         gc.Reason,
					EntersBuilding: enters,
					BuildingID:     bID,
					TaskID:         gc.TaskID,
					GoalID:         gc.ProjectID,
				})
			}
		}
	}
	if e.Planning != nil {
		for _, c := range e.IntMgr.PendingCommitmentsFor(ag.ID) {
			dx := float64(c.TargetPoint.X - ag.GridPos().X)
			dy := float64(c.TargetPoint.Y - ag.GridPos().Y)
			dTiles := math.Sqrt(dx*dx + dy*dy)
			if dTiles <= 2 {
				continue
			}
			if dep, u, _ := e.Planning.ComputeDepartureUtility(ag.ID, c.ScheduledTime, c.Importance, dTiles, ag.Appearance.WalkSpeed, ag.Needs.Energy, ag.Needs.Hunger, now); dep {
				candidates = append(candidates, behavior.Candidate{
					Type:          behavior.ActionApproach,
					Target:        c.LocationID,
					TargetPoint:   c.TargetPoint,
					DurationSec:   600,
					Priority:      0.85,
					Score:         u,
					Interruptible: true,
					Reason:        fmt.Sprintf("按计划前往%s赴约", c.LocationName),
				})
			}
		}
	}
	psychBiases := make(map[behavior.ActionType]float64, len(candidates))
	habitBiases := make(map[behavior.ActionType]float64, len(candidates))
	for i := range candidates {
		pb := e.Psych.TendencyBiasForBehavior(ag.ID, string(candidates[i].Type))
		psychBiases[candidates[i].Type] = pb
		candidates[i].Score += pb
		if e.ExpMgr != nil {
			hb := e.ExpMgr.HabitBonusForBehavior(ag.ID, string(e.Clock.Phase()), string(candidates[i].Type))
			habitBiases[candidates[i].Type] = hb
			candidates[i].Score += hb
		}
	}
	if e.PrivateSpace != nil && e.PrivateSpace.Cfg.Enabled {
		candidates = append(candidates, e.homeVisitCandidatesLocked(ag, now)...)
	}
	var mappedPsych []psychsexualadapter.MappedBehaviorCandidate
	if e.PsychSexual != nil && e.PsychSexual.IsActiveMode() {
		psychIsNight := e.Clock.IsNight()
		if e.Motivation != nil {
			if physMode, _, _ := e.Motivation.Resolve(ag.ID, motivation.ModPhysiology); physMode != motivation.ModeActive {
				psychIsNight = false
			}
		}
		mappedPsych = e.PsychSexual.MapBehaviorCandidates(ag.ID, now, psychIsNight, ag.Cooldowns, func(tid string) psychsexualadapter.TargetWorldView {
			tgtAg := e.Agents[tid]
			if tgtAg == nil {
				return psychsexualadapter.TargetWorldView{}
			}
			locID := tgtAg.BuildingID
			if locID == "" {
				locID = tgtAg.HomeID
			}
			dx := float64(tgtAg.GridPos().X - ag.GridPos().X)
			dy := float64(tgtAg.GridPos().Y - ag.GridPos().Y)
			boundaryOK := true
			if e.RelCog != nil {
				if okB, _ := e.RelCog.CheckActionAllowed(ag.ID, tid, "Initiate"); !okB {
					boundaryOK = false
				}
			}
			var disapp, attrSex float64
			if rel, ok := e.RelMgr.Get(ag.ID, tid); ok {
				disapp = rel.Disappointment
			}
			if e.AttrGraph != nil {
				if att, ok := e.AttrGraph.GetAttraction(ag.ID, tid); ok && att != nil {
					attrSex = att.Dim("Sexual")
				}
			}
			return psychsexualadapter.TargetWorldView{
				LocID:            locID,
				DistTiles:        math.Sqrt(dx*dx + dy*dy),
				Busy:             e.IntMgr.IsBusy(tid),
				Sleeping:         tgtAg.CurrentAction != nil && tgtAg.CurrentAction.Type == behavior.ActionSleep,
				Age:              tgtAg.Age,
				BoundaryOK:       boundaryOK,
				Disappointment:   disapp,
				AttractionSexual: attrSex,
			}
		})
		for _, mc := range mappedPsych {
			locID := mc.TargetLocID
			if locID == "" {
				locID = ag.HomeID
			}
			if mc.TargetAgentID != "" {
				if tgtAg := e.Agents[mc.TargetAgentID]; tgtAg != nil {
					if tgtAg.Indoors && tgtAg.BuildingID != "" {
						locID = tgtAg.BuildingID
					} else {
						pt := tgtAg.GridPos()
						candidates = append(candidates, behavior.Candidate{
							Type:             mc.ActionType,
							Target:           mc.TargetAgentID,
							TargetPoint:      pt,
							DurationSec:      mc.DurationSec,
							Priority:         0.72,
							Score:            mc.Score,
							Interruptible:    true,
							Reason:           mc.Reason,
							TargetAgentID:    mc.TargetAgentID,
							PsychCausalID:    mc.CausalID,
							PsychIntent:      string(mc.Intent),
							PsychSubType:     mc.SubType,
							MotivationSource: string(motivation.ModPsychsexual),
						})
						continue
					}
				}
			}
			if tgt, ok := e.Map.GetTarget(locID); ok {
				enters := tgt.Kind == "building"
				bID := ""
				if enters {
					bID = tgt.ID
					// Never bypass PrivateSpace access control for residences
					if e.PrivateSpace != nil && e.PrivateSpace.Cfg.Enabled && e.PrivateSpace.IsResidence(bID) && !e.PrivateSpace.HasValidAccess(bID, ag.ID, now) {
						enters = false
						bID = ""
					}
				}
				candidates = append(candidates, behavior.Candidate{
					Type:             mc.ActionType,
					Target:           tgt.ID,
					TargetPoint:      tgt.Entrance,
					DurationSec:      mc.DurationSec,
					Priority:         0.72,
					Score:            mc.Score,
					Interruptible:    true,
					Reason:           mc.Reason,
					EntersBuilding:   enters,
					BuildingID:       bID,
					TargetAgentID:    mc.TargetAgentID,
					PsychCausalID:    mc.CausalID,
					PsychIntent:      string(mc.Intent),
					PsychSubType:     mc.SubType,
					MotivationSource: string(motivation.ModPsychsexual),
				})
			}
		}
	}
	if e.Motivation != nil {
		var activeFiltered []behavior.Candidate
		var activeRecs []motivation.CandidateRecord
		var shadowRecs []motivation.CandidateRecord
		for _, c := range candidates {
			mod := motivation.ClassifyAction(c.Type)
			if c.MotivationSource != "" {
				mod = motivation.ModuleID(c.MotivationSource)
			}
			mode, weight, depBlocked := e.Motivation.Resolve(ag.ID, mod)
			if depBlocked {
				e.Motivation.RecordDepBlocked(mod)
			}
			switch mode {
			case motivation.ModeOff:
				continue
			case motivation.ModeShadow:
				shadowRecs = append(shadowRecs, motivation.CandidateRecord{
					Module:     mod,
					Mode:       mode,
					ActionType: string(c.Type),
					Target:     c.Target,
					RawScore:   c.Score,
					Weighted:   c.Score * weight,
				})
			case motivation.ModeActive:
				raw := c.Score
				c.Score = raw * weight
				activeRecs = append(activeRecs, motivation.CandidateRecord{
					Module:     mod,
					Mode:       mode,
					ActionType: string(c.Type),
					Target:     c.Target,
					RawScore:   raw,
					Weighted:   c.Score,
				})
				activeFiltered = append(activeFiltered, c)
			}
		}
		candidates = activeFiltered
		fallbackUsed := false
		if len(candidates) == 0 {
			fallbackUsed = true
			candidates = append(candidates, behavior.Candidate{
				Type:          behavior.ActionIdle,
				Target:        ag.HomeID,
				TargetPoint:   ag.GridPos(),
				DurationSec:   300,
				Priority:      0.1,
				Score:         0.01,
				Interruptible: true,
				Reason:        "所有动机模块关闭或处于观察模式，原地待机",
			})
		}
		bestPreview, _ := behavior.ChooseBest(candidates)
		e.Motivation.RecordCompetition(motivation.CompetitionLogEntry{
			WorldTime:    now,
			AgentID:      ag.ID,
			WinnerModule: motivation.ClassifyAction(bestPreview.Type),
			WinnerAction: string(bestPreview.Type),
			WinnerScore:  bestPreview.Score,
			FallbackUsed: fallbackUsed,
			ActiveCands:  activeRecs,
			ShadowCands:  shadowRecs,
		})
	}
	best, ok := behavior.ChooseBest(candidates)
	if !ok {
		return
	}
	if len(mappedPsych) > 0 && e.PsychSexual != nil && e.PsychSexual.IsActiveMode() {
		e.recordUtilityAICompetitionLocked(ag, candidates, best, mappedPsych, now)
	}
	e.LastBreakdowns[ag.ID] = behavior.BuildDecisionBreakdown(ctx, candidates, best.Type, psychBiases, habitBiases)
	if e.Causal != nil && e.Causal.Enabled() {
		candNames := make([]string, 0, len(candidates))
		contrib := make(map[string]float64, len(candidates))
		for _, c := range candidates {
			candNames = append(candNames, string(c.Type))
			contrib[string(c.Type)] = c.Score
		}
		e.Causal.Record(audit.CausalTrace{
			WorldTick:            now,
			SimulatedAt:          now,
			AgentID:              ag.ID,
			CandidateActions:     candNames,
			UtilityContributions: contrib,
			SelectedAction:       string(best.Type),
			ExecutionResult:      best.Reason,
			NeedChanges: map[string]float64{
				"hunger": ag.Needs.Hunger,
				"energy": ag.Needs.Energy,
				"social": ag.Needs.Social,
			},
			EmotionChanges: map[string]float64{
				"loneliness": ag.Emotions.Loneliness,
				"anxiety":    ag.Emotions.Anxiety,
				"joy":        ag.Emotions.Joy,
			},
		})
	}
	if pst, ok := e.Psych.GetState(ag.ID); ok {
		var expEmos []string
		for _, ep := range psychology.ActiveEmotionsSorted(pst.Episodes) {
			if len(expEmos) < 3 {
				expEmos = append(expEmos, fmt.Sprintf("%s(%.0f%%)", ep.EmotionType, ep.Intensity*100))
			}
		}
		var recMotives []string
		if pst.SelfConcept.Core.EmotionalAwareness > 0.35 && len(pst.Tendencies) > 0 {
			recMotives = append(recMotives, pst.Tendencies[0].Type)
		}
		pst.LastMotive = &psychology.MotiveExplanation{
			SelectedAction: string(best.Type),
			ActualFactors: map[string]float64{
				"utility_score":  math.Round(best.Score*100) / 100,
				"tendency_bias":  math.Round(e.Psych.TendencyBiasForBehavior(ag.ID, string(best.Type))*100) / 100,
				"mood_valence":   math.Round(pst.Mood.Valence*100) / 100,
			},
			ExperiencedEmo:    expEmos,
			RecognizedMotives: recMotives,
			SelfExplanation:   best.Reason,
			PublicExplanation: best.Reason,
			WorldTime:         now,
		}
	}

	// Leave building if moving elsewhere
	if ag.Indoors && (!best.EntersBuilding || best.BuildingID != ag.BuildingID) {
		prevB := ag.BuildingID
		ag.Indoors = false
		ag.BuildingID = ""
		if e.PrivateSpace != nil {
			e.PrivateSpace.LeaveSpace(prevB, ag.ID)
		}
		e.Bus.Emit(now, event.AgentExitedBuilding, []string{ag.ID},
			event.Location{X: ag.X, Y: ag.Y, Target: prevB},
			fmt.Sprintf("%s离开了%s。", ag.Name, e.targetName(prevB)),
			map[string]any{"building_id": prevB}, nil)
	}

	startPt := ag.GridPos()
	goalPt := best.TargetPoint
	path, found := e.Pathfinder.FindPath(startPt, goalPt, occupied)
	if !found {
		// Retry without dynamic occupancy
		path, found = e.Pathfinder.FindPath(startPt, goalPt, nil)
	}
	if !found {
		e.PathFails++
		ag.Stats.FailedActions++
		ag.Cooldowns[best.Type] = now + 120
		if best.TaskID != "" && e.Goals != nil {
			e.Goals.MarkLocationBlocked(ag.ID, best.Target, goals.BlockUnreachable, now)
		}
		return
	}

	speed := ag.Appearance.WalkSpeed
	if speed <= 0 {
		speed = 1.8
	}
	segDurs := make([]float64, 0, len(path))
	totalMoveSec := 0.0
	for i := 0; i+1 < len(path); i++ {
		dx := float64(path[i+1].X - path[i].X)
		dy := float64(path[i+1].Y - path[i].Y)
		d := math.Sqrt(dx*dx + dy*dy)
		dur := d / speed
		segDurs = append(segDurs, dur)
		totalMoveSec += dur
	}

	arriveTime := now + int64(math.Ceil(totalMoveSec))
	endTime := arriveTime + best.DurationSec

	e.ActionSeq++
	act := &behavior.Action{
		ActionID:         fmt.Sprintf("act_%08d", e.ActionSeq),
		AgentID:          ag.ID,
		Type:             best.Type,
		Target:           best.Target,
		TargetPoint:      goalPt,
		StartTime:        now,
		ArriveTime:       arriveTime,
		EndTime:          endTime,
		Priority:         best.Priority,
		Status:           behavior.StatusRunning,
		Interruptible:    best.Interruptible,
		Reason:           best.Reason,
		Path:             path,
		SegmentDurations: segDurs,
		Speed:            speed,
		EntersBuilding:   best.EntersBuilding,
		BuildingID:       best.BuildingID,
		TaskID:           best.TaskID,
		GoalID:           best.GoalID,
		TargetAgentID:    best.TargetAgentID,
		PsychCausalID:    best.PsychCausalID,
		PsychIntent:      best.PsychIntent,
		PsychSubType:     best.PsychSubType,
		MotivationSource: best.MotivationSource,
	}
	if best.TaskID != "" && e.Goals != nil {
		e.Goals.MarkTaskStarted(best.TaskID, now)
	}
	ag.CurrentAction = act
	ag.NextPlan = best.Reason
	ag.Stats.ActionCount++

	e.Bus.Emit(now, event.ActionStarted, []string{ag.ID},
		event.Location{X: ag.X, Y: ag.Y, Target: act.Target},
		fmt.Sprintf("%s：%s", ag.Name, act.Reason),
		map[string]any{"action_id": act.ActionID, "action_type": act.Type, "target": act.Target}, nil)
	if behavior.IsPsychsexualAction(act.Type) {
		actors := []string{ag.ID}
		if act.TargetAgentID != "" {
			actors = append(actors, act.TargetAgentID)
		}
		e.Bus.Emit(now, event.PsychSexualEvent, actors,
			event.Location{X: ag.X, Y: ag.Y, Target: act.Target},
			fmt.Sprintf("%s开始心理驱动行为「%s」（%s）", ag.Name, actionLabel(act.Type), act.PsychSubType),
			map[string]any{
				"phase":       "action_started",
				"action_id":   act.ActionID,
				"action_type": act.Type,
				"sub_type":    act.PsychSubType,
				"intent":      act.PsychIntent,
				"causal_id":   act.PsychCausalID,
				"target_id":   act.TargetAgentID,
			}, nil)
	}
	e.broadcastMsg("ACTION_START", now, act)
}

func (e *Engine) maybeChangeWeatherLocked(now int64) {
	r := e.randSource().Float64()
	next := e.Weather
	switch {
	case r < 0.62:
		next = world.WeatherClear
	case r < 0.80:
		next = world.WeatherCloudy
	case r < 0.92:
		next = world.WeatherFog
	default:
		next = world.WeatherRain
	}
	if next != e.Weather {
		prev := e.Weather
		e.Weather = next
		e.Bus.Emit(now, event.WeatherChanged, nil, event.Location{},
			fmt.Sprintf("天气由 %s 转为 %s。", weatherLabel(prev), weatherLabel(next)),
			map[string]any{"from": prev, "to": next}, nil)
		e.broadcastMsg("WEATHER_CHANGED", now, map[string]any{"weather": next})
	}
}

func (e *Engine) broadcastMsg(typ string, worldTime int64, payload any) {
	if e.wsBroadcast == nil {
		return
	}
	e.wsBroadcast(OutboundMsg{
		Version:   1,
		Type:      typ,
		Sequence:  e.Bus.Sequence(),
		WorldID:   e.Cfg.World.World.ID,
		WorldTime: worldTime,
		Payload:   payload,
	})
}

func (e *Engine) SaveSnapshot() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.saveSnapshotLocked()
}

func (e *Engine) saveSnapshotLocked() error {
	if e.Store == nil {
		return nil
	}
	if len(e.pendingEvents) > 0 {
		if err := e.Store.SaveEvents(e.pendingEvents); err != nil {
			return err
		}
		e.pendingEvents = e.pendingEvents[:0]
	}
	agents := make([]*agent.Agent, 0, len(e.AgentOrder))
	for _, id := range e.AgentOrder {
		agents = append(agents, e.Agents[id])
	}
	rawAgents, err := json.Marshal(agents)
	if err != nil {
		return err
	}
	rawRels, _ := json.Marshal(e.RelMgr.All())
	allInts := append(e.IntMgr.RecentHistory(500), e.IntMgr.ActiveList()...)
	rawInts, _ := json.Marshal(allInts)
	rawCommits, _ := json.Marshal(e.IntMgr.AllCommitments())
	rawMems, _ := json.Marshal(e.MemStore.All())
	rawPsych, _ := json.Marshal(e.Psych.AllStates())
	rawAttr, _ := json.Marshal(e.AttrGraph.AllStates())
	rawMeta, _ := json.Marshal(e.MetaMgr.AllStates())
	rawExp, _ := json.Marshal(e.ExpMgr.AllStates())
	var rawRelCog json.RawMessage
	if e.RelCog != nil {
		rawRelCog, _ = json.Marshal(e.RelCog.SnapshotState())
	}
	var rawCourtship json.RawMessage
	if e.Courtship != nil {
		rawCourtship, _ = json.Marshal(e.Courtship.SnapshotState())
	}
	var rawIntimacy json.RawMessage
	if e.Intimacy != nil {
		rawIntimacy, _ = json.Marshal(e.Intimacy.SnapshotState())
	}
	var rawConsent json.RawMessage
	if e.Consent != nil {
		rawConsent, _ = json.Marshal(e.Consent.SnapshotState())
	}
	var rawRelForms json.RawMessage
	if e.RelForms != nil {
		rawRelForms, _ = json.Marshal(e.RelForms.SnapshotState())
	}
	var rawRelStructs json.RawMessage
	if e.RelStructs != nil {
		rawRelStructs, _ = json.Marshal(e.RelStructs.SnapshotState())
	}
	var rawPostIntimacy json.RawMessage
	if e.PostIntimacy != nil {
		rawPostIntimacy, _ = json.Marshal(e.PostIntimacy.SnapshotState())
	}
	var rawSocialInfo json.RawMessage
	if e.SocialInfo != nil {
		rawSocialInfo, _ = json.Marshal(e.SocialInfo.SnapshotState())
	}
	var rawLongTerm json.RawMessage
	if e.LongTerm != nil {
		rawLongTerm, _ = json.Marshal(e.LongTerm.SnapshotState())
	}
	var rawConflict json.RawMessage
	if e.Conflict != nil {
		rawConflict, _ = json.Marshal(e.Conflict.SnapshotState())
	}
	var rawGoals json.RawMessage
	if e.Goals != nil {
		rawGoals, _ = json.Marshal(e.Goals.SnapshotState())
	}
	var rawPlanning json.RawMessage
	if e.Planning != nil {
		rawPlanning, _ = json.Marshal(e.Planning.SnapshotState())
	}
	var rawGroups json.RawMessage
	if e.Groups != nil {
		rawGroups, _ = json.Marshal(e.Groups.SnapshotState())
	}
	var rawPsychSexual json.RawMessage
	if e.PsychSexual != nil && e.PsychSexual.Enabled && e.PsychSexual.PersistenceEnabled {
		rawPsychSexual, _ = json.Marshal(e.PsychSexual.SnapshotState())
	}
	var rawPrivateSpace json.RawMessage
	if e.PrivateSpace != nil {
		rawPrivateSpace, _ = json.Marshal(e.PrivateSpace.SnapshotState())
	}
	var rawLiving json.RawMessage
	if e.Living != nil {
		rawLiving, _ = json.Marshal(e.Living.SnapshotState())
	}
	var rawPerceptions json.RawMessage
	if len(e.Perceptions) > 0 {
		rawPerceptions, _ = json.Marshal(e.Perceptions)
	}
	snap := storage.WorldSnapshot{
		WorldID:          e.Cfg.World.World.ID,
		WorldName:        e.Cfg.World.World.Name,
		WorldSeconds:     e.Clock.WorldSeconds,
		TimeScale:        e.Clock.TimeScale,
		Paused:           e.Clock.Paused,
		Weather:          string(e.Weather),
		Seed:             e.Seed,
		RNGCalls:         e.RNGCalls,
		EventSeq:         e.Bus.Sequence(),
		MapVersion:       e.Map.Version,
		LastPerceptionAt: e.LastPerceptionAt,
		LastMetaAt:       e.LastMetaAt,
		ActionSeq:        e.ActionSeq,
		PathFails:        e.PathFails,
		DailyStats: &storage.DailyCountersSnapshot{
			TodayInteractions:      e.TodayInteractions,
			TodayFirstMeetings:     e.TodayFirstMeetings,
			TodayPositiveEvents:    e.TodayPositiveEvents,
			TodayNegativeEvents:    e.TodayNegativeEvents,
			TodayRejections:        e.TodayRejections,
			TodayCommitments:       e.TodayCommitments,
			TodayMissedCommitments: e.TodayMissedCommitments,
		},
		PerceptionsJSON:   rawPerceptions,
		AgentsJSON:        rawAgents,
		RelationshipsJSON: rawRels,
		InteractionsJSON:  rawInts,
		CommitmentsJSON:   rawCommits,
		MemoriesJSON:      rawMems,
		PsychologyJSON:    rawPsych,
		AttractionJSON:    rawAttr,
		MetacognitionJSON: rawMeta,
		ExperienceJSON:    rawExp,
		RelCognitionJSON:  rawRelCog,
		CourtshipJSON:     rawCourtship,
		IntimacyJSON:      rawIntimacy,
		ConsentJSON:       rawConsent,
		IntimateFormsJSON: rawRelForms,
		RelStructuresJSON: rawRelStructs,
		PostIntimacyJSON:  rawPostIntimacy,
		SocialInfoJSON:    rawSocialInfo,
		LongTermJSON:      rawLongTerm,
		ConflictJSON:      rawConflict,
		GoalsJSON:         rawGoals,
		PlanningJSON:      rawPlanning,
		GroupsJSON:        rawGroups,
		PsychSexualJSON:   rawPsychSexual,
		PrivateSpaceJSON:  rawPrivateSpace,
		LivingJSON:        rawLiving,
	}
	return e.Store.SaveSnapshot(snap)
}

type WorldStateView struct {
	WorldID       string                        `json:"world_id"`
	WorldName     string                        `json:"world_name"`
	Day           int                           `json:"day"`
	Date          string                        `json:"date"`
	Time          string                        `json:"time"`
	WorldSeconds  int64                         `json:"world_seconds"`
	Season        clock.Season                  `json:"season"`
	Phase         clock.DayPhase                `json:"phase"`
	Weather       world.Weather                 `json:"weather"`
	TimeScale     float64                       `json:"time_scale"`
	Paused        bool                          `json:"paused"`
	MapVersion    int                           `json:"map_version"`
	Population    int                           `json:"population"`
	Agents        []*agent.Agent                `json:"agents"`
	RecentEvents  []event.Event                 `json:"recent_events"`
	Relationships []relationship.Relationship   `json:"relationships"`
	Interactions  []*interaction.Interaction    `json:"interactions"`
	Commitments   []*interaction.Commitment     `json:"commitments"`
	Perceptions   map[string]perception.Perception `json:"perceptions"`
}

func (e *Engine) SnapshotView() WorldStateView {
	e.mu.RLock()
	defer e.mu.RUnlock()
	agents := make([]*agent.Agent, 0, len(e.AgentOrder))
	for _, id := range e.AgentOrder {
		ag := e.Agents[id]
		cp := *ag
		agents = append(agents, &cp)
	}
	percs := make(map[string]perception.Perception, len(e.Perceptions))
	for k, v := range e.Perceptions {
		percs[k] = v
	}
	return WorldStateView{
		WorldID:       e.Cfg.World.World.ID,
		WorldName:     e.Cfg.World.World.Name,
		Day:           e.Clock.Day(),
		Date:          e.Clock.FormattedDate(),
		Time:          e.Clock.FormattedTime(),
		WorldSeconds:  e.Clock.WorldSeconds,
		Season:        e.Clock.Season(),
		Phase:         e.Clock.Phase(),
		Weather:       e.Weather,
		TimeScale:     e.Clock.TimeScale,
		Paused:        e.Clock.Paused,
		MapVersion:    e.Map.Version,
		Population:    len(agents),
		Agents:        agents,
		RecentEvents:  e.Bus.Recent(50),
		Relationships: e.RelMgr.All(),
		Interactions:  e.IntMgr.ActiveList(),
		Commitments:   e.IntMgr.AllCommitments(),
		Perceptions:   percs,
	}
}

func (e *Engine) GetAgent(id string) (*agent.Agent, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	ag, ok := e.Agents[id]
	if !ok {
		return nil, false
	}
	cp := *ag
	return &cp, true
}

func (e *Engine) SetPaused(paused bool) {
	e.mu.Lock()
	e.Clock.SetPaused(paused)
	now := e.Clock.WorldSeconds
	typ := "WORLD_RESUMED"
	if paused {
		typ = "WORLD_PAUSED"
	}
	e.broadcastMsg(typ, now, map[string]any{"paused": paused})
	e.mu.Unlock()
}

func (e *Engine) SetTimeScale(scale float64) {
	e.mu.Lock()
	e.Clock.SetTimeScale(scale)
	now := e.Clock.WorldSeconds
	e.broadcastMsg("WORLD_SPEED_CHANGED", now, map[string]any{
		"time_scale": e.Clock.TimeScale,
		"paused":     e.Clock.Paused,
	})
	e.mu.Unlock()
}

func (e *Engine) Metrics() map[string]any {
	e.mu.RLock()
	defer e.mu.RUnlock()
	active, pending := 0, 0
	for _, ag := range e.Agents {
		if ag.CurrentAction != nil {
			if ag.CurrentAction.Status == behavior.StatusRunning {
				active++
			} else if ag.CurrentAction.Status == behavior.StatusPending {
				pending++
			}
		}
	}
	var dbSize int64
	if e.Store != nil {
		dbSize = e.Store.DBSizeBytes()
	}
	netStats := e.RelMgr.ComputeNetworkStats(e.AgentOrder)
	activeInts := e.IntMgr.ActiveList()
	interactingAgents := 0
	for _, in := range activeInts {
		interactingAgents += len(in.Participants)
	}
	return map[string]any{
		"world_tick_rate":          e.Clock.TickRate,
		"world_day":                e.Clock.Day(),
		"world_time":               e.Clock.FormattedTime(),
		"world_seconds":            e.Clock.WorldSeconds,
		"time_scale":               e.Clock.TimeScale,
		"paused":                   e.Clock.Paused,
		"population":               len(e.Agents),
		"active_actions":           active,
		"pending_actions":          pending,
		"pathfinding_requests":     e.Pathfinder.RequestCount(),
		"pathfinding_failures":     e.PathFails,
		"event_count":              e.Bus.Sequence(),
		"database_size_bytes":      dbSize,
		"llm_status":               "Disabled",
		"interacting_agents":       interactingAgents,
		"run_meta":                 e.RunMeta,
		"run_id":                   e.RunMeta.RunID,
		"snapshot_source":          e.SnapshotSource,
		"psychsexual_mode":         e.RunMeta.PsychSexualMode,
		"motivation_registry":      e.Motivation.Snapshot(),
		"active_interactions":      len(activeInts),
		"today_interactions":       e.TodayInteractions,
		"today_first_meetings":     e.TodayFirstMeetings,
		"today_positive_events":    e.TodayPositiveEvents,
		"today_negative_events":    e.TodayNegativeEvents,
		"today_rejections":         e.TodayRejections,
		"today_commitments":        e.TodayCommitments,
		"today_missed_commitments": e.TodayMissedCommitments,
		"friend_edges":             netStats.FriendEdges,
		"mutual_friend_pairs":      netStats.MutualFriendPairs,
		"isolated_agents":          len(netStats.IsolatedAgents),
		"avg_familiarity":          netStats.AvgFamiliarity,
		"avg_trust":                netStats.AvgTrust,
		"network_density":          netStats.NetworkDensity,
		"relationship_changes":     e.RelMgr.TotalChangesCount(),
	}
}

type SimulationReport struct {
	DaysSimulated   int                      `json:"days_simulated"`
	TotalEvents     int64                    `json:"total_events"`
	PathFailures    int64                    `json:"path_failures"`
	OutOfBounds     int                      `json:"out_of_bounds"`
	OnWaterOrWall   int                      `json:"on_water_or_wall"`
	ValueOutOfRange int                      `json:"value_out_of_range"`
	Agents          []map[string]any         `json:"agents"`
}

func (e *Engine) RunHeadlessDays(days int) SimulationReport {
	stepSec := 10.0 // Fixed 10s simulated step per tick for fast deterministic simulation
	totalSteps := int(float64(days*86400) / stepSec)
	oob := 0
	wall := 0
	valErr := 0

	for i := 0; i < totalSteps; i++ {
		e.StepSim(stepSec)
		if i%60 == 0 {
			e.mu.RLock()
			for _, ag := range e.Agents {
				gp := ag.GridPos()
				if !e.Map.InBounds(gp.X, gp.Y) {
					oob++
				} else if !ag.Indoors && !e.Map.IsWalkable(gp.X, gp.Y) {
					wall++
				}
				if ag.Needs.Hunger < 0 || ag.Needs.Hunger > 1 || ag.Needs.Energy < 0 || ag.Needs.Energy > 1 {
					valErr++
				}
			}
			e.mu.RUnlock()
		}
	}

	e.mu.RLock()
	defer e.mu.RUnlock()
	rep := SimulationReport{
		DaysSimulated:   days,
		TotalEvents:     e.Bus.Sequence(),
		PathFailures:    e.PathFails,
		OutOfBounds:     oob,
		OnWaterOrWall:   wall,
		ValueOutOfRange: valErr,
	}
	for _, id := range e.AgentOrder {
		ag := e.Agents[id]
		locs := make([]string, 0, len(ag.Stats.VisitedLocations))
		for k := range ag.Stats.VisitedLocations {
			locs = append(locs, k)
		}
		sort.Strings(locs)
		domEmo, _ := ag.Emotions.Dominant()
		rep.Agents = append(rep.Agents, map[string]any{
			"id":                ag.ID,
			"name":              ag.Name,
			"action_count":      ag.Stats.ActionCount,
			"sleep_hours":       math.Round(float64(ag.Stats.SleepSeconds)/3600.0*100) / 100,
			"eat_count":         ag.Stats.EatCount,
			"work_hours":        math.Round(float64(ag.Stats.WorkSeconds)/3600.0*100) / 100,
			"visited_locations": locs,
			"failed_actions":    ag.Stats.FailedActions,
			"dominant_emotion":  domEmo,
			"hunger":            math.Round(ag.Needs.Hunger*100) / 100,
			"energy":            math.Round(ag.Needs.Energy*100) / 100,
		})
	}
	return rep
}

func (e *Engine) targetName(id string) string {
	if t, ok := e.Map.GetTarget(id); ok {
		return t.Name
	}
	return id
}

func actionLabel(t behavior.ActionType) string {
	switch t {
	case behavior.ActionSleep:
		return "睡眠"
	case behavior.ActionEat:
		return "用餐"
	case behavior.ActionDrink:
		return "喝茶"
	case behavior.ActionWork:
		return "工作"
	case behavior.ActionFarm:
		return "农作"
	case behavior.ActionFish:
		return "垂钓"
	case behavior.ActionRest:
		return "休整"
	case behavior.ActionSit:
		return "小坐"
	case behavior.ActionVisitTeaHouse:
		return "茶馆小聚"
	case behavior.ActionVisitMarket:
		return "逛集市"
	case behavior.ActionVisitLibrary, behavior.ActionRead:
		return "阅读"
	case behavior.ActionVisitSquare:
		return "广场散步"
	case behavior.ActionObserve:
		return "观察"
	case behavior.ActionRelaxByRiver:
		return "河边放松"
	case behavior.ActionExplore:
		return "山林探幽"
	case behavior.ActionApproach:
		return "前往寻人"
	case behavior.ActionSeekShelter:
		return "避雨"
	case behavior.ActionPsychPrivateMoment:
		return "私密独处"
	case behavior.ActionPsychFlirtProbe:
		return "隐晦试探"
	case behavior.ActionPsychIntimateInvite:
		return "亲密邀约"
	case behavior.ActionPsychBoundaryWithdraw:
		return "边界抽离"
	case behavior.ActionPsychVoyeurObserve:
		return "公共观察"
	case behavior.ActionVisitHome:
		return "登门拜访"
	case behavior.ActionLeaveHome:
		return "离开住宅"
	default:
		return string(t)
	}
}

func weatherLabel(w world.Weather) string {
	switch w {
	case world.WeatherClear:
		return "晴"
	case world.WeatherCloudy:
		return "多云"
	case world.WeatherRain:
		return "雨"
	case world.WeatherFog:
		return "薄雾"
	default:
		return string(w)
	}
}

// Keep unused emotion import satisfied if needed
var _ = emotion.State{}

// MindInspectorForAgent returns a unified, observer-isolated Mind Inspector view for one agent.
func (e *Engine) MindInspectorForAgent(agentID string) (map[string]any, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	ag, ok := e.Agents[agentID]
	if !ok {
		return nil, false
	}
	pst, _ := e.Psych.GetState(agentID)
	var traces []audit.CausalTrace
	if e.Causal != nil {
		traces = e.Causal.QueryByAgent(agentID, 12)
	}
	var knownRels []map[string]any
	for _, oid := range e.AgentOrder {
		if oid == agentID {
			continue
		}
		if r, ok := e.RelMgr.Get(agentID, oid); ok && r.FirstMetAt > 0 {
			knownRels = append(knownRels, map[string]any{
				"target_id":   oid,
				"affection":   r.Affection,
				"trust":       r.Trust,
				"familiarity": r.Familiarity,
			})
		}
	}
	var beliefs any
	if e.SocialInfo != nil {
		beliefs = e.SocialInfo.AgentKnowledgeSummary(agentID)
	}
	var experiences any
	if e.ExpMgr != nil {
		if st, ok := e.ExpMgr.GetState(agentID); ok {
			experiences = st
		}
	}
	return map[string]any{
		"agent_id":           ag.ID,
		"name":               ag.Name,
		"personality":        ag.Personality,
		"needs":              ag.Needs,
		"emotions":           ag.Emotions,
		"psych_state":        pst,
		"decision_breakdown": e.LastBreakdowns[agentID],
		"known_relations":    knownRels,
		"knowledge":          beliefs,
		"experiences":        experiences,
		"recent_memories":    e.MemStore.ForAgent(agentID, 10),
		"causal_traces":      traces,
	}, true
}

// MindGroupOverview returns population-level social network, action distribution, and invariant health.
func (e *Engine) MindGroupOverview() map[string]any {
	e.mu.RLock()
	defer e.mu.RUnlock()
	actionCounts := make(map[string]int)
	isolates := make([]string, 0)
	metPairs := 0
	totalPairs := 0
	for i, idA := range e.AgentOrder {
		ag := e.Agents[idA]
		if ag.CurrentAction != nil {
			actionCounts[string(ag.CurrentAction.Type)]++
		} else {
			actionCounts["Idle"]++
		}
		deg := 0
		for j, idB := range e.AgentOrder {
			if idA == idB {
				continue
			}
			if r, ok := e.RelMgr.Get(idA, idB); ok && r.FirstMetAt > 0 {
				deg++
				if j > i {
					metPairs++
				}
			}
			if j > i {
				totalPairs++
			}
		}
		if deg == 0 {
			isolates = append(isolates, idA)
		}
	}
	density := 0.0
	if totalPairs > 0 {
		density = float64(metPairs) / float64(totalPairs)
	}
	invCount := 0
	if e.Invariants != nil {
		invCount = e.Invariants.Count()
	}
	return map[string]any{
		"day":                  e.Clock.Day(),
		"agent_count":          len(e.AgentOrder),
		"network_density":      density,
		"met_pairs":            metPairs,
		"total_pairs":          totalPairs,
		"isolates":             isolates,
		"action_distribution":  actionCounts,
		"invariant_violations": invCount,
	}
}

func (e *Engine) validGoalLocations() []string {
	cands := []string{"square", "library", "market", "tea_house", "forest_north", "farm_east_1", "carpenter_shop", "clinic"}
	var out []string
	for _, id := range cands {
		if _, ok := e.Map.GetTarget(id); ok {
			out = append(out, id)
		}
	}
	return out
}
