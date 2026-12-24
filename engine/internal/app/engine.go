package app

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"sort"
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
	"between-mountains/engine/internal/llm"
	"between-mountains/engine/internal/memory"
	"between-mountains/engine/internal/metacognition"
	"between-mountains/engine/internal/pathfinding"
	"between-mountains/engine/internal/perception"
	"between-mountains/engine/internal/postintimacy"
	"between-mountains/engine/internal/psychology"
	"between-mountains/engine/internal/relationship"
	"between-mountains/engine/internal/relcognition"
	"between-mountains/engine/internal/relforms"
	"between-mountains/engine/internal/relstructures"
	"between-mountains/engine/internal/social"
	"between-mountains/engine/internal/socialinfo"
	"between-mountains/engine/internal/storage"
	"between-mountains/engine/internal/world"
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
		Bus:        event.NewBus(cfg.World.World.ID, 0, 1000),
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
		SocialInfo:    socialinfo.NewManager(cfg.SocialInfo),
	}

	eng.Bus.Subscribe(func(ev event.Event) {
		eng.pendingEvents = append(eng.pendingEvents, ev)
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
			return eng, nil
		}
	}

	// Fresh world initialization
	for _, ch := range cfg.Characters {
		startPt := config.Point{X: 30, Y: 28}
		if target, ok := m.GetTarget(ch.Home); ok {
			startPt = target.Entrance
		}
		ag := agent.NewFromConfig(ch, startPt)
		eng.Agents[ag.ID] = ag
		eng.AgentOrder = append(eng.AgentOrder, ag.ID)
		pst := eng.Psych.InitAgent(ag.ID, ag.Personality, ag.Age)
		eng.MetaMgr.InitAgent(ag.ID, ag.Personality, pst.SelfConcept.Core.SelfAcceptance, pst.SelfConcept.Core.EmotionalAwareness, pst.SelfConcept.Core.ShameSensitivity)
		var baseP *drives.AttractionPreferenceProfile
		if pst.Drives != nil {
			baseP = pst.Drives.Preferences
		}
		eng.ExpMgr.InitAgent(ag.ID, baseP)
		eng.Courtship.InitAgent(ag.ID, ag.Personality)
		eng.Intimacy.InitAgent(ag.ID, ag.Age, ag.Personality)
		eng.Consent.InitAgent(ag.ID, ag.Age, ag.Age > 0, ag.Personality)
		eng.RelStructs.InitAgent(ag.ID, ag.Personality)
		eng.SocialInfo.InitAgent(ag.ID, ag.Personality)
		eng.Bus.Emit(
			eng.Clock.WorldSeconds,
			event.AgentCreated,
			[]string{ag.ID},
			event.Location{X: ag.X, Y: ag.Y, Target: ch.Home},
			fmt.Sprintf("%s在山间村落醒来。", ag.Name),
			nil,
			nil,
		)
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
	e.Bus = event.NewBus(e.Cfg.World.World.ID, snap.EventSeq, 1000)
	e.Bus.Subscribe(func(ev event.Event) {
		e.pendingEvents = append(e.pendingEvents, ev)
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
	return nil
}

// StepReal advances the simulation by realDt seconds (used by the real-time server loop).
func (e *Engine) StepReal(realDt float64) {
	e.mu.Lock()
	defer e.mu.Unlock()
	simDt, dayChanged := e.Clock.Advance(realDt)
	if simDt <= 0 {
		return
	}
	e.stepSimLocked(simDt, dayChanged)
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
				ag.Indoors = true
				ag.BuildingID = act.BuildingID
				e.Bus.Emit(now, event.AgentEnteredBuilding, []string{ag.ID},
					event.Location{X: ag.X, Y: ag.Y, Target: act.BuildingID},
					fmt.Sprintf("%s进入了%s。", ag.Name, e.targetName(act.BuildingID)),
					map[string]any{"building_id": act.BuildingID}, nil)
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
				e.Bus.Emit(now, event.ActionCompleted, []string{ag.ID},
					event.Location{X: ag.X, Y: ag.Y, Target: act.Target},
					fmt.Sprintf("%s完成了%s。", ag.Name, actionLabel(act.Type)),
					map[string]any{"action_id": act.ActionID, "action_type": act.Type}, nil)
				e.broadcastMsg("ACTION_COMPLETE", now, act)
				ag.Cooldowns[act.Type] = now + 300
				ag.CurrentAction = nil
			} else if act.Interruptible && e.needsUrgentInterruption(ag) && now-ag.LastDecisionAt >= int64(e.Cfg.Behaviors.Decision.MinReevaluateSeconds) {
				// Urgent need interrupts low-priority action
				act.Status = behavior.StatusCancelled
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

func (e *Engine) needsUrgentInterruption(ag *agent.Agent) bool {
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
	ctx := behavior.EvalContext{
		AgentID:      ag.ID,
		HomeID:       ag.HomeID,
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
	for i := range candidates {
		candidates[i].Score += e.Psych.TendencyBiasForBehavior(ag.ID, string(candidates[i].Type))
		if e.ExpMgr != nil {
			candidates[i].Score += e.ExpMgr.HabitBonusForBehavior(ag.ID, string(e.Clock.Phase()), string(candidates[i].Type))
		}
	}
	best, ok := behavior.ChooseBest(candidates)
	if !ok {
		return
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
	}
	ag.CurrentAction = act
	ag.NextPlan = best.Reason
	ag.Stats.ActionCount++

	e.Bus.Emit(now, event.ActionStarted, []string{ag.ID},
		event.Location{X: ag.X, Y: ag.Y, Target: act.Target},
		fmt.Sprintf("%s：%s", ag.Name, act.Reason),
		map[string]any{"action_id": act.ActionID, "action_type": act.Type, "target": act.Target}, nil)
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
	rawInts, _ := json.Marshal(e.IntMgr.ActiveList())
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
	snap := storage.WorldSnapshot{
		WorldID:           e.Cfg.World.World.ID,
		WorldName:         e.Cfg.World.World.Name,
		WorldSeconds:      e.Clock.WorldSeconds,
		TimeScale:         e.Clock.TimeScale,
		Paused:            e.Clock.Paused,
		Weather:           string(e.Weather),
		Seed:              e.Seed,
		RNGCalls:          e.RNGCalls,
		EventSeq:          e.Bus.Sequence(),
		MapVersion:        e.Map.Version,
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
	case behavior.ActionSeekShelter:
		return "避雨"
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
