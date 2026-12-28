package psychsexualadapter

import (
	"fmt"
	"math"
	"sort"
	"sync"

	"between-mountains/engine/internal/agent"
	"between-mountains/engine/internal/config"
	"psychsexual"
)

// TargetObservation carries strictly isolated, legally observable target-level inputs
// for directional target evaluation (never target's private psychological state).
type TargetObservation struct {
	TargetID             string
	TargetAge            int
	SexCue               float64
	PerceivedReciprocity float64
	Trust                float64
	HasCostumeCue        bool
	HasFetishCue         bool
	OffloadCue           float64
	InputSource          string
	InputMissingReasons  []string
	SourceEventID        string
}

// NegativeStimulusEvent represents an observable negative world event with a unique EventID.
type NegativeStimulusEvent struct {
	EventID     string
	Intensity   float64
	InputSource string
}

// WorldAgentContext aggregates one adult agent's legitimate observable inputs at worldTime.
type WorldAgentContext struct {
	Agent         *agent.Agent
	WorldTime     int64
	Privacy       float64
	PrivacySource string
	NegEvents     []NegativeStimulusEvent
	Targets       []TargetObservation
}

// TargetEval stores directional adaptive & evaluation state per (ActorID, TargetID).
type TargetEval struct {
	TargetID             string                  `json:"target_id"`
	SexCue               float64                 `json:"sex_cue"`
	PerceivedReciprocity float64                 `json:"perceived_reciprocity"`
	TrustSnapshot        float64                 `json:"trust_snapshot"`
	DirectionalHabit     float64                 `json:"directional_habituation"`
	DirectionalDepend    float64                 `json:"directional_dependence"`
	SituationalShameMode psychsexual.ShameMode   `json:"situational_shame_mode"`
	UFan                 float64                 `json:"u_fan"`
	UAct                 float64                 `json:"u_act"`
	ActionThreshold      float64                 `json:"action_threshold"`
	BlockReason          psychsexual.BlockReason `json:"block_reason"`
	Intent               psychsexual.Action      `json:"intent"`
	InputSource          string                  `json:"input_source"`
	InputMissingReasons  []string                `json:"input_missing_reasons,omitempty"`
	UpdatedAt            int64                   `json:"updated_at"`
	ExpiresAt            int64                   `json:"expires_at"`
	WasActivated         bool                    `json:"was_activated"`
	LastCausalID         string                  `json:"last_causal_id,omitempty"`
}

// AgentRuntime holds one adult resident's isolated psychsexual engine with explicit ownership:
// - BaselineTraits: immutable initial traits
// - Engine.State: RuntimeState (APhys/C1/ECtrl/Cooldowns) + AdaptiveState (CurrSIS1/2/AlphaGap/Prefs/Stages/ShameMode)
// - TargetEvaluations: DirectionalAdaptiveState per TargetID
type AgentRuntime struct {
	AgentID           string                   `json:"agent_id"`
	BaselineTraits    psychsexual.Traits       `json:"baseline_traits"`
	Traits            psychsexual.Traits       `json:"traits"` // kept for report compatibility; mirrors BaselineTraits
	Engine            *psychsexual.Engine      `json:"-"`
	LastUpdateAt      int64                    `json:"last_update_at"`
	LastResult        psychsexual.ActionResult `json:"last_result"`
	SelfEvaluation    *TargetEval              `json:"self_evaluation,omitempty"`
	LastAFree         float64                  `json:"last_a_free"`
	TraitSource       string                   `json:"trait_source"`
	ProcessedEvents   []string                 `json:"processed_events,omitempty"`
	processedSet      map[string]bool
	TargetEvaluations map[string]*TargetEval   `json:"target_evaluations,omitempty"`
}

func (ar *AgentRuntime) markEventProcessed(eventID string) bool {
	if eventID == "" {
		return true
	}
	if ar.processedSet == nil {
		ar.processedSet = make(map[string]bool)
	}
	if ar.processedSet[eventID] {
		return false
	}
	ar.processedSet[eventID] = true
	ar.ProcessedEvents = append(ar.ProcessedEvents, eventID)
	if len(ar.ProcessedEvents) > 2048 {
		oldest := ar.ProcessedEvents[0]
		ar.ProcessedEvents = ar.ProcessedEvents[1:]
		delete(ar.processedSet, oldest)
	}
	return true
}

// PersistedRuntimeState is serialized into WorldSnapshot.PsychSexualJSON.
type PersistedRuntimeState struct {
	SchemaVersion    int                        `json:"schema_version"`
	LastEventSeq     int64                      `json:"last_event_seq"`
	EvolutionEnabled bool                       `json:"evolution_enabled"`
	EvolutionFlags   psychsexual.EvolutionConfig `json:"evolution_flags"`
	Agents           []PersistedAgentRuntime    `json:"agents"`
	Stats            RuntimeStats               `json:"stats"`
	Seq              int64                      `json:"seq"`
	AppliedOutcomes  []string                   `json:"applied_outcomes,omitempty"`
}

type PersistedAgentRuntime struct {
	AgentID           string                           `json:"agent_id"`
	EngineState       psychsexual.PersistedEngineState `json:"engine_state"`
	LastUpdateAt      int64                            `json:"last_update_at"`
	LastResult        psychsexual.ActionResult         `json:"last_result"`
	SelfEvaluation    *TargetEval                      `json:"self_evaluation,omitempty"`
	LastAFree         float64                          `json:"last_a_free"`
	TraitSource       string                           `json:"trait_source"`
	ProcessedEvents   []string                         `json:"processed_events,omitempty"`
	TargetEvaluations map[string]*TargetEval           `json:"target_evaluations,omitempty"`
}

// DailyStateRow records per-agent daily snapshot for reports.
type DailyStateRow struct {
	Day           int
	WorldTime     int64
	AgentID       string
	APhys         float64
	C1            float64
	ECtrl         float64
	AFree         float64
	Refractory    float64
	Cooldown      float64
	LastIntent    string
	ActiveTargets int
}

// RuntimeManager manages all adult residents' psychsexual engines in Shadow Mode.
type RuntimeManager struct {
	mu                    sync.RWMutex
	Enabled               bool
	IntegrationMode       string // "off" | "shadow" | "active"
	ShadowMode            bool
	ActiveDriveWeight     float64
	CounterfactualEnabled bool
	EvolutionEnabled      bool
	EvolutionFlags        psychsexual.EvolutionConfig
	UpdateIntervalSec     int64
	StateChangeThreshold  float64
	PersistenceEnabled    bool
	MinAdultAge           int
	WorldSeed             int64
	LastEventSeq          int64
	ModCfg                config.PsychSexualModuleConfig
	Agents                map[string]*AgentRuntime
	AppliedOutcomes       map[string]bool
	causalStages          map[string]uint8
	Stats                 RuntimeStats
	Telemetry             *TelemetrySink
	DailyRows             []DailyStateRow
}

func NewRuntimeManager(modCfg config.PsychSexualModuleConfig, worldSeed int64) *RuntimeManager {
	ps := modCfg.PsychSexual
	mode := ps.IntegrationMode
	if mode == "" {
		if ps.Enabled || ps.ShadowMode {
			mode = "shadow"
		} else {
			mode = "off"
		}
	}
	enabled := ps.Enabled && mode != "off"
	interval := ps.UpdateIntervalSimSeconds
	if interval <= 0 {
		interval = 300
	}
	minAge := ps.MinAdultAge
	if minAge <= 0 {
		minAge = 18
	}
	evoFlags := psychsexual.EvolutionConfig{
		IndividualAdaptationEnabled:  ps.Evolution.IndividualAdaptationEnabled,
		DirectionalAdaptationEnabled: ps.Evolution.DirectionalAdaptationEnabled,
		CoupledEvolutionEnabled:      ps.Evolution.CoupledEvolutionEnabled,
		ShameModeEnabled:             ps.Evolution.ShameModeEnabled,
	}
	activeW := ps.ActiveDriveWeight
	if activeW <= 0 {
		activeW = 0.35
	}
	return &RuntimeManager{
		Enabled:               enabled,
		IntegrationMode:       mode,
		ShadowMode:            mode == "shadow",
		ActiveDriveWeight:     activeW,
		CounterfactualEnabled: ps.CounterfactualEnabled,
		EvolutionEnabled:      ps.EvolutionEnabled,
		EvolutionFlags:        evoFlags,
		UpdateIntervalSec:     interval,
		StateChangeThreshold:  ps.StateChangeThreshold,
		PersistenceEnabled:    ps.PersistenceEnabled,
		MinAdultAge:           minAge,
		WorldSeed:             worldSeed,
		ModCfg:                modCfg,
		Agents:                make(map[string]*AgentRuntime),
		AppliedOutcomes:       make(map[string]bool),
		Stats: RuntimeStats{
			IntentDistribution:      make(map[string]int64),
			BlockReasonDistribution: make(map[string]int64),
			InputSourceDistribution: make(map[string]int64),
		},
		Telemetry: NewTelemetrySink(ps.TelemetryEnabled, ps.TelemetryLevel),
	}
}

func (m *RuntimeManager) IsActiveMode() bool {
	return m != nil && m.Enabled && m.IntegrationMode == "active"
}

func (m *RuntimeManager) modeLabel() string {
	if m.IsActiveMode() {
		return "active"
	}
	return "shadow"
}

func (m *RuntimeManager) GetLastEventSeq() int64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.LastEventSeq
}

func (m *RuntimeManager) SetLastEventSeq(seq int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if seq > m.LastEventSeq {
		m.LastEventSeq = seq
	}
}

// InitAgent initializes an adult resident's independent psychsexual runtime using NewEngine.
// Underage residents (< MinAdultAge) are never activated.
func (m *RuntimeManager) InitAgent(ag *agent.Agent, charCfg *config.CharacterConfig, worldTime int64) bool {
	if !m.Enabled || ag == nil || ag.Age < m.MinAdultAge {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.Agents[ag.ID]; exists {
		return false
	}

	var explicit *config.PsychSexualTraitsConfig
	if charCfg != nil {
		explicit = charCfg.PsychSexual
	}
	traits, source := ResolveTraits(ag, explicit, m.ModCfg)
	seed := DeriveAgentSeed(m.WorldSeed, ag.ID)
	eng := psychsexual.NewEngine(traits, seed)
	eng.EnableEvolution = m.EvolutionEnabled
	eng.EvolutionFlags = m.EvolutionFlags

	ar := &AgentRuntime{
		AgentID:           ag.ID,
		BaselineTraits:    eng.Traits,
		Traits:            eng.Traits,
		Engine:            eng,
		LastUpdateAt:      worldTime,
		TraitSource:       source,
		processedSet:      make(map[string]bool),
		TargetEvaluations: make(map[string]*TargetEval),
	}
	m.Agents[ag.ID] = ar
	m.Stats.InitializedAgents = len(m.Agents)
	m.Stats.EligibleAgents = len(m.Agents)

	m.Telemetry.Emit(CausalLogEntry{
		EventType:       "PsychSexualInitialized",
		WorldTime:       worldTime,
		AgentID:         ag.ID,
		Mode:            "shadow",
		IntegrationMode: m.IntegrationMode,
		MechanismID:     "M19_PSYCHSEXUAL_DRIVE",
		Details: map[string]any{
			"trait_source":   source,
			"ses":            traits.SES,
			"sis1":           traits.SIS1,
			"sis2":           traits.SIS2,
			"wet":            traits.Wet,
			"gamma":          traits.Gamma,
			"alpha_gap":      traits.AlphaGap,
			"lambda_p":       traits.LambdaP,
			"lambda_c":       traits.LambdaC,
			"tau":            traits.Tau,
			"min_sis1":       traits.MinSIS1,
			"min_sis2":       traits.MinSIS2,
			"min_alpha_gap":  traits.MinAlphaGap,
			"min_group_sis2": traits.MinGroupSIS2,
			"plasticity":     traits.Plasticity,
		},
	})
	return true
}

// RemoveAgent safely removes a resident from the runtime without affecting others.
func (m *RuntimeManager) RemoveAgent(agentID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.Agents, agentID)
	m.Stats.InitializedAgents = len(m.Agents)
	m.Stats.EligibleAgents = len(m.Agents)
}

// ApplyObservedExperience runs the transactional evolution pipeline for a verified experience
// and emits PsychSexualEvolutionEvaluated / AdaptiveStateChanged / StageChanged / Deferred / Blocked.
func (m *RuntimeManager) ApplyObservedExperience(exp ObservedExperience) EvolutionTransactionResult {
	m.mu.Lock()
	defer m.mu.Unlock()
	ar, ok := m.Agents[exp.ActorID]
	if !ok {
		return EvolutionTransactionResult{Blocked: true, Reason: "agent_not_found"}
	}
	tx := EvaluateEvolutionTransaction(ar, &exp, m.EvolutionEnabled, m.EvolutionFlags)
	causalID := m.Telemetry.NextCausalID()

	m.Telemetry.Emit(CausalLogEntry{
		EventType:       "PsychSexualEvolutionEvaluated",
		CausalID:        causalID,
		SourceEventID:   exp.EventID,
		MechanismID:     "M19A_INDIVIDUAL_ADAPTATION",
		WorldTime:       exp.WorldTime,
		AgentID:         exp.ActorID,
		TargetID:        exp.TargetID,
		Mode:            "shadow",
		IntegrationMode: m.IntegrationMode,
		StateBefore:     &tx.StateBefore,
		StateAfter:      &tx.StateAfter,
		ProposedDelta:   tx.Proposed,
		CommittedDelta:  tx.CommittedDelta,
		Reason:          tx.Reason,
	})

	if tx.InvariantBreach {
		m.Telemetry.Emit(CausalLogEntry{
			EventType:       "PsychSexualBoundaryInvariantViolation",
			CausalID:        causalID,
			SourceEventID:   exp.EventID,
			MechanismID:     "M19A_INDIVIDUAL_ADAPTATION",
			WorldTime:       exp.WorldTime,
			AgentID:         exp.ActorID,
			TargetID:        exp.TargetID,
			Mode:            "shadow",
			IntegrationMode: m.IntegrationMode,
			Reason:          tx.Reason,
		})
	}
	if tx.Blocked {
		m.Telemetry.Emit(CausalLogEntry{
			EventType:       "PsychSexualEvolutionBlocked",
			CausalID:        causalID,
			SourceEventID:   exp.EventID,
			MechanismID:     "M19A_INDIVIDUAL_ADAPTATION",
			WorldTime:       exp.WorldTime,
			AgentID:         exp.ActorID,
			TargetID:        exp.TargetID,
			Mode:            "shadow",
			IntegrationMode: m.IntegrationMode,
			Reason:          tx.Reason,
		})
	} else if tx.Deferred {
		m.Telemetry.Emit(CausalLogEntry{
			EventType:       "PsychSexualEvolutionDeferred",
			CausalID:        causalID,
			SourceEventID:   exp.EventID,
			MechanismID:     "M19A_INDIVIDUAL_ADAPTATION",
			WorldTime:       exp.WorldTime,
			AgentID:         exp.ActorID,
			TargetID:        exp.TargetID,
			Mode:            "shadow",
			IntegrationMode: m.IntegrationMode,
			Reason:          tx.Reason,
		})
	} else if tx.Committed {
		m.Telemetry.Emit(CausalLogEntry{
			EventType:       "PsychSexualAdaptiveStateChanged",
			CausalID:        causalID,
			SourceEventID:   exp.EventID,
			MechanismID:     "M19A_INDIVIDUAL_ADAPTATION",
			WorldTime:       exp.WorldTime,
			AgentID:         exp.ActorID,
			TargetID:        exp.TargetID,
			Mode:            "shadow",
			IntegrationMode: m.IntegrationMode,
			StateBefore:     &tx.StateBefore,
			StateAfter:      &tx.StateAfter,
			ProposedDelta:   tx.Proposed,
			CommittedDelta:  tx.CommittedDelta,
			Reason:          tx.Reason,
		})
		if tx.StateAfter.Stage != tx.StateBefore.Stage {
			m.Telemetry.Emit(CausalLogEntry{
				EventType:       "PsychSexualStageChanged",
				CausalID:        causalID,
				SourceEventID:   exp.EventID,
				MechanismID:     "M19A_INDIVIDUAL_ADAPTATION",
				WorldTime:       exp.WorldTime,
				AgentID:         exp.ActorID,
				TargetID:        exp.TargetID,
				Mode:            "shadow",
				IntegrationMode: m.IntegrationMode,
				StateBefore:     &tx.StateBefore,
				StateAfter:      &tx.StateAfter,
				Reason:          fmt.Sprintf("stage_%d_to_%d", tx.StateBefore.Stage, tx.StateAfter.Stage),
			})
		}
	}
	return tx
}

// StepAgent advances one adult agent's global state at most once per UpdateIntervalSec
// (or when new negative events arrive), prunes expired target evaluations, and evaluates
// eligible targets (or self-state when no target is present) against the updated snapshot.
func (m *RuntimeManager) StepAgent(ctx WorldAgentContext) {
	if !m.Enabled || ctx.Agent == nil || ctx.Agent.Age < m.MinAdultAge {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	ar, ok := m.Agents[ctx.Agent.ID]
	if !ok {
		return
	}

	dtSec := ctx.WorldTime - ar.LastUpdateAt
	if dtSec < 0 {
		dtSec = 0
	}
	if dtSec < m.UpdateIntervalSec && len(ctx.NegEvents) == 0 {
		return
	}

	// Prune expired directional target evaluations
	for tid, ev := range ar.TargetEvaluations {
		if ev.ExpiresAt > 0 && ctx.WorldTime > ev.ExpiresAt {
			delete(ar.TargetEvaluations, tid)
		}
	}

	// 1. Deduplicate one-time negative events
	negIntensity := 0.0
	var primaryEventID string
	for _, nev := range ctx.NegEvents {
		if ar.markEventProcessed(nev.EventID) {
			negIntensity += nev.Intensity
			if primaryEventID == "" {
				primaryEventID = nev.EventID
			}
			m.Stats.StimulusEventCount++
			m.Stats.InputSourceDistribution[nev.InputSource]++
			m.Telemetry.Emit(CausalLogEntry{
				EventType:       "PsychSexualStimulus",
				SourceEventID:   nev.EventID,
				MechanismID:     "M19_PSYCHSEXUAL_DRIVE",
				WorldTime:       ctx.WorldTime,
				AgentID:         ctx.Agent.ID,
				Mode:            "shadow",
				IntegrationMode: m.IntegrationMode,
				Context: map[string]any{
					"stimulus_type":  "negative_event",
					"stimulus_value": nev.Intensity,
					"input_source":   nev.InputSource,
					"privacy":        ctx.Privacy,
				},
			})
		} else {
			m.Stats.DuplicateStimulusCount++
		}
	}
	if negIntensity > 1.0 {
		negIntensity = 1.0
	}

	// 2. Advance global state ONCE for this simulated time delta
	before := ar.Engine.State
	dtMinutes := float64(dtSec) / 60.0
	disinhibition := clamp01(0.5*ctx.Agent.SocialFatigue + 0.3*(1.0-ctx.Agent.Needs.Energy))
	if disinhibition > 0.8 {
		disinhibition = 0.8
	}
	ar.Engine.AdvanceState(dtMinutes, negIntensity, disinhibition)
	ar.LastUpdateAt = ctx.WorldTime
	after := ar.Engine.State

	if err := validateStateRange(after); err != nil {
		m.Stats.StateRangeViolations++
	}
	m.Stats.StateUpdateCount++

	aFreeAfter := after.APhys * (1.0 - (1.0-ar.BaselineTraits.Gamma)*after.C1)
	maxDelta := math.Max(math.Abs(after.APhys-before.APhys), math.Abs(after.C1-before.C1))
	maxDelta = math.Max(maxDelta, math.Abs(after.ECtrl-before.ECtrl))

	if maxDelta >= m.StateChangeThreshold || negIntensity > 0 || m.Telemetry.level == "Debug" {
		reason := "natural_decay"
		if negIntensity > 0 {
			reason = "negative_stimulus"
		}
		m.Telemetry.Emit(CausalLogEntry{
			EventType:       "PsychSexualStateChanged",
			SourceEventID:   primaryEventID,
			MechanismID:     "M19_PSYCHSEXUAL_DRIVE",
			WorldTime:       ctx.WorldTime,
			AgentID:         ctx.Agent.ID,
			Mode:            "shadow",
			IntegrationMode: m.IntegrationMode,
			StateBefore:     &before,
			StateAfter:      &after,
			Reason:          reason,
			Details: map[string]any{
				"simulated_delta_time_sec": dtSec,
				"a_free_before":            ar.LastAFree,
				"a_free_after":             aFreeAfter,
			},
		})
	}
	ar.LastAFree = aFreeAfter

	perfAnx := clamp01(0.4*ctx.Agent.Emotions.Fear + 0.6*ctx.Agent.Emotions.Anxiety)
	m.Stats.InputSourceDistribution[ctx.PrivacySource]++

	// 3. No-target internal psychological evaluation path
	if len(ctx.Targets) == 0 {
		sig := psychsexual.ContextSignal{
			Dt:               dtMinutes,
			SexCue:           0.0,
			Privacy:          ctx.Privacy,
			PerceivedConsent: 0.35,
			Disinhibition:    disinhibition,
			PerfAnxiety:      perfAnx,
		}
		intent := ar.Engine.EvaluateIntent(sig, false)
		drv := intent.Drive
		ar.SelfEvaluation = &TargetEval{
			TargetID:             "",
			SexCue:               0.0,
			PerceivedReciprocity: 0.35,
			SituationalShameMode: drv.ShameMode,
			UFan:                 drv.Metrics.UFan,
			UAct:                 drv.Metrics.UAct,
			ActionThreshold:      drv.Metrics.ActionThreshold,
			BlockReason:          drv.BlockReason,
			Intent:               intent.SelectedIntent,
			InputSource:          "SelfOnly",
			UpdatedAt:            ctx.WorldTime,
		}
		return
	}

	// 4. Per-target directional evaluation (strictly read-only on global state, per-target WasActivated & ShameMode)
	for _, tgt := range ctx.Targets {
		if tgt.TargetAge < m.MinAdultAge || tgt.TargetID == ctx.Agent.ID {
			continue
		}
		m.Stats.InputSourceDistribution[tgt.InputSource]++
		sig := psychsexual.ContextSignal{
			Dt:               dtMinutes,
			SexCue:           tgt.SexCue,
			Privacy:          ctx.Privacy,
			PerceivedConsent: tgt.PerceivedReciprocity,
			Disinhibition:    disinhibition,
			PerfAnxiety:      perfAnx,
			OffloadCue:       tgt.OffloadCue,
			Trust:            tgt.Trust,
			HasCostumeCue:    tgt.HasCostumeCue,
			HasFetishCue:     tgt.HasFetishCue,
		}

		intent := ar.Engine.EvaluateIntent(sig, true)
		drv := intent.Drive
		m.Stats.DriveEvaluationCount++
		m.Stats.IntentEvaluationCount++
		m.Stats.IntentDistribution[string(intent.SelectedIntent)]++
		if drv.BlockReason != psychsexual.BlockNone {
			m.Stats.BlockReasonDistribution[string(drv.BlockReason)]++
		}

		prevEval := ar.TargetEvaluations[tgt.TargetID]
		prevUFan := 0.0
		prevActivated := false
		prevShame := psychsexual.ShameNormal
		dirHabit := 0.0
		dirDepend := 0.0
		if prevEval != nil {
			prevUFan = prevEval.UFan
			prevActivated = prevEval.WasActivated
			prevShame = prevEval.SituationalShameMode
			dirHabit = prevEval.DirectionalHabit
			dirDepend = prevEval.DirectionalDepend
		}
		if (prevUFan <= 0.4 && drv.Metrics.UFan > 0.4) || (prevUFan > 0.4 && drv.Metrics.UFan <= 0.4) {
			m.Stats.ThresholdCrossingCount++
		}

		activated := drv.Metrics.UFan > 0.4
		if activated {
			m.Stats.DriveActivationCount++
		}

		causalID := m.Telemetry.NextCausalID()
		stateCopy := after
		metricsCopy := drv.Metrics

		if m.EvolutionFlags.ShameModeEnabled && drv.ShameMode != prevShame {
			m.Telemetry.Emit(CausalLogEntry{
				EventType:       "PsychSexualShameModeChanged",
				CausalID:        causalID,
				SourceEventID:   tgt.SourceEventID,
				MechanismID:     "M19C_SHAME_MODE",
				WorldTime:       ctx.WorldTime,
				AgentID:         ctx.Agent.ID,
				TargetID:        tgt.TargetID,
				Mode:            "shadow",
				IntegrationMode: m.IntegrationMode,
				Reason:          fmt.Sprintf("%s_to_%s", prevShame, drv.ShameMode),
				Details: map[string]any{
					"shame_before": prevShame,
					"shame_after":  drv.ShameMode,
					"trust":        tgt.Trust,
				},
			})
		}

		ar.TargetEvaluations[tgt.TargetID] = &TargetEval{
			TargetID:             tgt.TargetID,
			SexCue:               tgt.SexCue,
			PerceivedReciprocity: tgt.PerceivedReciprocity,
			TrustSnapshot:        tgt.Trust,
			DirectionalHabit:     dirHabit,
			DirectionalDepend:    dirDepend,
			SituationalShameMode: drv.ShameMode,
			UFan:                 drv.Metrics.UFan,
			UAct:                 drv.Metrics.UAct,
			ActionThreshold:      drv.Metrics.ActionThreshold,
			BlockReason:          drv.BlockReason,
			Intent:               intent.SelectedIntent,
			InputSource:          tgt.InputSource,
			InputMissingReasons:  append([]string(nil), tgt.InputMissingReasons...),
			UpdatedAt:            ctx.WorldTime,
			ExpiresAt:            ctx.WorldTime + 1800,
			WasActivated:         activated,
			LastCausalID:         causalID,
		}
		ar.LastResult = psychsexual.ActionResult{
			Action:      intent.SelectedIntent,
			BlockReason: drv.BlockReason,
			Metrics:     drv.Metrics,
		}

		if activated && !prevActivated {
			m.Telemetry.Emit(CausalLogEntry{
				EventType:       "PsychSexualDriveActivated",
				CausalID:        causalID,
				SourceEventID:   tgt.SourceEventID,
				MechanismID:     "M19_PSYCHSEXUAL_DRIVE",
				WorldTime:       ctx.WorldTime,
				AgentID:         ctx.Agent.ID,
				TargetID:        tgt.TargetID,
				Mode:            "shadow",
				IntegrationMode: m.IntegrationMode,
				State:           &stateCopy,
				Metrics:         &metricsCopy,
				Intent:          string(intent.SelectedIntent),
				ExecutionStatus: "NotSubmitted",
			})
		}

		if activated || intent.SelectedIntent != psychsexual.ActionIgnore || m.Telemetry.level == "Debug" {
			m.Telemetry.Emit(CausalLogEntry{
				EventType:       "PsychSexualDriveEvaluated",
				CausalID:        causalID,
				SourceEventID:   tgt.SourceEventID,
				MechanismID:     "M19_PSYCHSEXUAL_DRIVE",
				WorldTime:       ctx.WorldTime,
				AgentID:         ctx.Agent.ID,
				TargetID:        tgt.TargetID,
				Mode:            "shadow",
				IntegrationMode: m.IntegrationMode,
				Context: map[string]any{
					"sex_cue":         tgt.SexCue,
					"privacy":         ctx.Privacy,
					"perf_anxiety":    perfAnx,
					"trust":           tgt.Trust,
					"input_source":    tgt.InputSource,
					"missing_reasons": tgt.InputMissingReasons,
					"shame_mode":      drv.ShameMode,
				},
				State:   &stateCopy,
				Metrics: &metricsCopy,
				Breakdown: map[string]float64{
					"ses_contribution":       drv.SESContribution,
					"wet_contribution":       drv.WetContribution,
					"sis1_penalty":           drv.SIS1Penalty,
					"sis2_penalty":           drv.SIS2Penalty,
					"alpha_gap_contribution": drv.AlphaGapContribution,
					"baseline_sis1":          drv.BaselineSIS1,
					"dynamic_sis1":           drv.DynamicSIS1,
					"effective_sis1":         drv.EffectiveSIS1,
					"baseline_sis2":          drv.BaselineSIS2,
					"dynamic_sis2":           drv.DynamicSIS2,
					"baseline_alpha_gap":     drv.BaselineAlphaGap,
					"dynamic_alpha_gap":      drv.DynamicAlphaGap,
				},
				Intent:          string(intent.SelectedIntent),
				BlockReason:     string(drv.BlockReason),
				ExecutionStatus: "NotSubmitted",
			})

			m.Telemetry.Emit(CausalLogEntry{
				EventType:       "PsychSexualIntentEvaluated",
				CausalID:        causalID,
				SourceEventID:   tgt.SourceEventID,
				MechanismID:     "M19_PSYCHSEXUAL_DRIVE",
				WorldTime:       ctx.WorldTime,
				AgentID:         ctx.Agent.ID,
				TargetID:        tgt.TargetID,
				Mode:            "shadow",
				IntegrationMode: m.IntegrationMode,
				Intent:          string(intent.SelectedIntent),
				ExecutionStatus: "NotSubmitted",
				Details: map[string]any{
					"candidate_actions":   intent.CandidateActions,
					"candidate_utilities": intent.CandidateUtilities,
					"eligibility":         intent.Eligibility,
					"block_reasons":       intent.BlockReasons,
				},
			})

			if drv.BlockReason != psychsexual.BlockNone {
				m.Telemetry.Emit(CausalLogEntry{
					EventType:       "PsychSexualBlocked",
					CausalID:        causalID,
					SourceEventID:   tgt.SourceEventID,
					MechanismID:     "M19_PSYCHSEXUAL_DRIVE",
					WorldTime:       ctx.WorldTime,
					AgentID:         ctx.Agent.ID,
					TargetID:        tgt.TargetID,
					Mode:            "shadow",
					IntegrationMode: m.IntegrationMode,
					BlockReason:     string(drv.BlockReason),
					ExecutionStatus: "NotSubmitted",
				})
			}
		}
	}
}

// RecordDailySnapshot appends per-agent daily states for CSV reporting.
func (m *RuntimeManager) RecordDailySnapshot(day int, worldTime int64) {
	if !m.Enabled {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	ids := make([]string, 0, len(m.Agents))
	for id := range m.Agents {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		ar := m.Agents[id]
		st := ar.Engine.State
		m.DailyRows = append(m.DailyRows, DailyStateRow{
			Day:           day,
			WorldTime:     worldTime,
			AgentID:       id,
			APhys:         st.APhys,
			C1:            st.C1,
			ECtrl:         st.ECtrl,
			AFree:         ar.LastAFree,
			Refractory:    st.RefractorySec,
			Cooldown:      st.CooldownSec,
			LastIntent:    string(ar.LastResult.Action),
			ActiveTargets: len(ar.TargetEvaluations),
		})
	}
}

// SnapshotState exports the complete runtime state for SQLite persistence.
func (m *RuntimeManager) SnapshotState() PersistedRuntimeState {
	m.mu.RLock()
	defer m.mu.RUnlock()

	ids := make([]string, 0, len(m.Agents))
	for id := range m.Agents {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	agents := make([]PersistedAgentRuntime, 0, len(ids))
	for _, id := range ids {
		ar := m.Agents[id]
		pe := make([]string, len(ar.ProcessedEvents))
		copy(pe, ar.ProcessedEvents)
		te := make(map[string]*TargetEval, len(ar.TargetEvaluations))
		for k, v := range ar.TargetEvaluations {
			cp := *v
			te[k] = &cp
		}
		var selfEval *TargetEval
		if ar.SelfEvaluation != nil {
			cp := *ar.SelfEvaluation
			selfEval = &cp
		}
		agents = append(agents, PersistedAgentRuntime{
			AgentID:           ar.AgentID,
			EngineState:       ar.Engine.ExportState(),
			LastUpdateAt:      ar.LastUpdateAt,
			LastResult:        ar.LastResult,
			SelfEvaluation:    selfEval,
			LastAFree:         ar.LastAFree,
			TraitSource:       ar.TraitSource,
			ProcessedEvents:   pe,
			TargetEvaluations: te,
		})
	}

	m.Telemetry.mu.Lock()
	seq := m.Telemetry.seq
	m.Telemetry.mu.Unlock()

	appliedKeys := make([]string, 0, len(m.AppliedOutcomes))
	for k, ok := range m.AppliedOutcomes {
		if ok {
			appliedKeys = append(appliedKeys, k)
		}
	}
	sort.Strings(appliedKeys)

	return PersistedRuntimeState{
		SchemaVersion:    psychsexual.SnapshotSchemaVersion,
		LastEventSeq:     m.LastEventSeq,
		EvolutionEnabled: m.EvolutionEnabled,
		EvolutionFlags:   m.EvolutionFlags,
		Agents:           agents,
		Stats:            m.Stats,
		Seq:              seq,
		AppliedOutcomes:  appliedKeys,
	}
}

// RestoreState restores the complete runtime state from a snapshot (migrating v1/3.7A-1 safely).
func (m *RuntimeManager) RestoreState(ps PersistedRuntimeState) {
	if !m.Enabled {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	if ps.SchemaVersion >= psychsexual.SnapshotSchemaVersion {
		m.LastEventSeq = ps.LastEventSeq
		m.EvolutionEnabled = ps.EvolutionEnabled
		m.EvolutionFlags = ps.EvolutionFlags
	}
	m.AppliedOutcomes = make(map[string]bool, len(ps.AppliedOutcomes))
	for _, k := range ps.AppliedOutcomes {
		m.AppliedOutcomes[k] = true
	}

	m.Agents = make(map[string]*AgentRuntime, len(ps.Agents))
	for _, pa := range ps.Agents {
		eng := psychsexual.RestoreEngine(pa.EngineState)
		// Ensure runtime evolution flags align with module config on v1 migration
		if ps.SchemaVersion < psychsexual.SnapshotSchemaVersion {
			eng.EnableEvolution = m.EvolutionEnabled
			eng.EvolutionFlags = m.EvolutionFlags
		}
		pset := make(map[string]bool, len(pa.ProcessedEvents))
		for _, eid := range pa.ProcessedEvents {
			pset[eid] = true
		}
		te := make(map[string]*TargetEval, len(pa.TargetEvaluations))
		for k, v := range pa.TargetEvaluations {
			cp := *v
			te[k] = &cp
		}
		var selfEval *TargetEval
		if pa.SelfEvaluation != nil {
			cp := *pa.SelfEvaluation
			selfEval = &cp
		}
		m.Agents[pa.AgentID] = &AgentRuntime{
			AgentID:           pa.AgentID,
			BaselineTraits:    eng.Traits,
			Traits:            eng.Traits,
			Engine:            eng,
			LastUpdateAt:      pa.LastUpdateAt,
			LastResult:        pa.LastResult,
			SelfEvaluation:    selfEval,
			LastAFree:         pa.LastAFree,
			TraitSource:       pa.TraitSource,
			ProcessedEvents:   append([]string(nil), pa.ProcessedEvents...),
			processedSet:      pset,
			TargetEvaluations: te,
		}
	}
	m.Stats = ps.Stats
	if m.Stats.IntentDistribution == nil {
		m.Stats.IntentDistribution = make(map[string]int64)
	}
	if m.Stats.BlockReasonDistribution == nil {
		m.Stats.BlockReasonDistribution = make(map[string]int64)
	}
	if m.Stats.InputSourceDistribution == nil {
		m.Stats.InputSourceDistribution = make(map[string]int64)
	}
	m.Stats.PersistenceRestoreCount++
	m.Stats.InitializedAgents = len(m.Agents)
	m.Stats.EligibleAgents = len(m.Agents)

	m.Telemetry.mu.Lock()
	m.Telemetry.seq = ps.Seq
	m.Telemetry.mu.Unlock()
}

func validateStateRange(st psychsexual.State) error {
	for _, chk := range []struct {
		n string
		v float64
		l float64
		h float64
	}{
		{"APhys", st.APhys, 0, 1.5},
		{"C1", st.C1, 0, 1},
		{"ECtrl", st.ECtrl, 0.2, 1.0},
		{"CurrSIS1", st.CurrSIS1, 0, 1},
		{"CurrSIS2", st.CurrSIS2, 0, 1},
		{"CurrAlphaGap", st.CurrAlphaGap, 0, 1.5},
		{"CurrExhPref", st.CurrExhPref, 0, 1},
		{"CurrNTRPref", st.CurrNTRPref, 0, 1},
		{"CurrGroupPref", st.CurrGroupPref, 0, 1},
		{"Habituation", st.Habituation, 0, 1},
		{"Dependence", st.Dependence, 0, 1},
	} {
		if math.IsNaN(chk.v) || math.IsInf(chk.v, 0) || chk.v < chk.l || chk.v > chk.h {
			return fmt.Errorf("%s=%v out of range [%v,%v]", chk.n, chk.v, chk.l, chk.h)
		}
	}
	if st.Stage < 0 || st.Stage > 3 || st.NTRStage < 0 || st.NTRStage > 3 || st.GroupStage < 0 || st.GroupStage > 3 {
		return fmt.Errorf("stage out of range [0,3]: stage=%d ntr=%d group=%d", st.Stage, st.NTRStage, st.GroupStage)
	}
	switch st.ShameMode {
	case "", psychsexual.ShameNormal, psychsexual.ShameInverted, psychsexual.ShameBroken:
	default:
		return fmt.Errorf("invalid ShameMode %q", st.ShameMode)
	}
	return nil
}

// GetAgentSnapshot returns a read-only observer snapshot of an agent's psychsexual runtime state.
func (m *RuntimeManager) GetAgentSnapshot(agentID string) (map[string]any, bool) {
	if m == nil || !m.Enabled {
		return nil, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	ar, ok := m.Agents[agentID]
	if !ok || ar == nil || ar.Engine == nil {
		return nil, false
	}
	st := ar.Engine.State
	tr := ar.BaselineTraits
	targets := make([]*TargetEval, 0, len(ar.TargetEvaluations))
	for _, te := range ar.TargetEvaluations {
		if te == nil {
			continue
		}
		cp := *te
		targets = append(targets, &cp)
	}
	sort.Slice(targets, func(i, j int) bool { return targets[i].TargetID < targets[j].TargetID })

	var uFan, uAct float64
	var blockReason string
	if ar.SelfEvaluation != nil {
		uFan = ar.SelfEvaluation.UFan
		uAct = ar.SelfEvaluation.UAct
		blockReason = string(ar.SelfEvaluation.BlockReason)
	}
	if len(targets) > 0 {
		best := targets[0]
		for _, te := range targets[1:] {
			if te.UAct > best.UAct || (te.UAct == best.UAct && te.UFan > best.UFan) {
				best = te
			}
		}
		uFan = best.UFan
		uAct = best.UAct
		if best.BlockReason != "" {
			blockReason = string(best.BlockReason)
		}
	}
	if ar.LastResult.BlockReason != "" {
		blockReason = string(ar.LastResult.BlockReason)
	}

	return map[string]any{
		"enabled":            m.Enabled,
		"mode":               m.modeLabel(),
		"agent_id":           agentID,
		"trait_source":       ar.TraitSource,
		"last_update_at":     ar.LastUpdateAt,
		"ses":                tr.SES,
		"sis1":               st.CurrSIS1,
		"sis2":               st.CurrSIS2,
		"baseline_sis1":      tr.SIS1,
		"baseline_sis2":      tr.SIS2,
		"a_phys":             st.APhys,
		"a_free":             ar.LastAFree,
		"c1":                 st.C1,
		"e_ctrl":             st.ECtrl,
		"u_fan":              uFan,
		"u_act":              uAct,
		"curr_alpha_gap":     st.CurrAlphaGap,
		"habituation":        st.Habituation,
		"dependence":         st.Dependence,
		"shame_mode":         string(st.ShameMode),
		"stage":              st.Stage,
		"ntr_stage":          st.NTRStage,
		"group_stage":        st.GroupStage,
		"refractory_sec":     st.RefractorySec,
		"cooldown_sec":       st.CooldownSec,
		"last_action":        string(ar.LastResult.Action),
		"block_reason":       blockReason,
		"last_result":        ar.LastResult,
		"target_evaluations": targets,
	}, true
}

// GetTargetEval returns a copy of the actor's directional TargetEval for a specific targetID.
func (m *RuntimeManager) GetTargetEval(agentID, targetID string) (TargetEval, bool) {
	if m == nil || !m.Enabled {
		return TargetEval{}, false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	ar, ok := m.Agents[agentID]
	if !ok || ar == nil || ar.TargetEvaluations == nil {
		return TargetEval{}, false
	}
	te, ok2 := ar.TargetEvaluations[targetID]
	if !ok2 || te == nil {
		return TargetEval{}, false
	}
	return *te, true
}

// GetAgentStateCopy returns a copy of an agent's psychsexual.State for synchronization with VillageAdapter.
func (m *RuntimeManager) GetAgentStateCopy(agentID string) (psychsexual.State, bool) {
	if m == nil || !m.Enabled {
		return psychsexual.State{}, false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	ar, ok := m.Agents[agentID]
	if !ok || ar == nil || ar.Engine == nil {
		return psychsexual.State{}, false
	}
	return ar.Engine.State, true
}

// SyncFromExternalState merges evolved slow-variable state from VillageAdapter back into RuntimeManager
// after bounded validation.
func (m *RuntimeManager) SyncFromExternalState(agentID string, ext psychsexual.State) bool {
	if m == nil || !m.Enabled {
		return false
	}
	if err := validateStateRange(ext); err != nil {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	ar, ok := m.Agents[agentID]
	if !ok || ar == nil || ar.Engine == nil {
		return false
	}
	ar.Engine.State.CurrSIS1 = ext.CurrSIS1
	ar.Engine.State.CurrSIS2 = ext.CurrSIS2
	ar.Engine.State.CurrAlphaGap = ext.CurrAlphaGap
	ar.Engine.State.CurrExhPref = ext.CurrExhPref
	ar.Engine.State.CurrNTRPref = ext.CurrNTRPref
	ar.Engine.State.CurrGroupPref = ext.CurrGroupPref
	ar.Engine.State.Habituation = ext.Habituation
	ar.Engine.State.Dependence = ext.Dependence
	ar.Engine.State.ShameMode = ext.ShameMode
	ar.Engine.State.Stage = ext.Stage
	ar.Engine.State.NTRStage = ext.NTRStage
	ar.Engine.State.GroupStage = ext.GroupStage
	return true
}
