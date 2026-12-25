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
	OffloadCue           float64
	InputSource          string // e.g. "Attraction+RelCog", "Default", "Unavailable"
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

// TargetEval stores the latest directional target evaluation snapshot.
type TargetEval struct {
	TargetID             string                  `json:"target_id"`
	SexCue               float64                 `json:"sex_cue"`
	PerceivedReciprocity float64                 `json:"perceived_reciprocity"`
	UFan                 float64                 `json:"u_fan"`
	UAct                 float64                 `json:"u_act"`
	ActionThreshold      float64                 `json:"action_threshold"`
	BlockReason          psychsexual.BlockReason `json:"block_reason"`
	Intent               psychsexual.Action      `json:"intent"`
	InputSource          string                  `json:"input_source"`
	UpdatedAt            int64                   `json:"updated_at"`
}

// AgentRuntime holds one adult resident's isolated psychsexual engine and history.
type AgentRuntime struct {
	AgentID           string                  `json:"agent_id"`
	Traits            psychsexual.Traits      `json:"traits"`
	Engine            *psychsexual.Engine     `json:"-"`
	LastUpdateAt      int64                   `json:"last_update_at"`
	LastResult        psychsexual.ActionResult `json:"last_result"`
	LastAFree         float64                 `json:"last_a_free"`
	TraitSource       string                  `json:"trait_source"`
	ProcessedEvents   []string                `json:"processed_events,omitempty"`
	processedSet      map[string]bool
	TargetEvaluations map[string]*TargetEval  `json:"target_evaluations,omitempty"`
	WasActivated      bool                    `json:"was_activated"`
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
	Agents []PersistedAgentRuntime `json:"agents"`
	Stats  RuntimeStats            `json:"stats"`
	Seq    int64                   `json:"seq"`
}

type PersistedAgentRuntime struct {
	AgentID           string                           `json:"agent_id"`
	EngineState       psychsexual.PersistedEngineState `json:"engine_state"`
	LastUpdateAt      int64                            `json:"last_update_at"`
	LastResult        psychsexual.ActionResult         `json:"last_result"`
	LastAFree         float64                          `json:"last_a_free"`
	TraitSource       string                           `json:"trait_source"`
	ProcessedEvents   []string                         `json:"processed_events,omitempty"`
	TargetEvaluations map[string]*TargetEval           `json:"target_evaluations,omitempty"`
	WasActivated      bool                             `json:"was_activated"`
}

// DailyStateRow records per-agent daily snapshot for reports.
type DailyStateRow struct {
	Day          int
	WorldTime    int64
	AgentID      string
	APhys        float64
	C1           float64
	ECtrl        float64
	AFree        float64
	Refractory   float64
	Cooldown     float64
	LastIntent   string
	ActiveTargets int
}

// RuntimeManager manages all adult residents' psychsexual engines in Shadow Mode.
type RuntimeManager struct {
	mu                   sync.RWMutex
	Enabled              bool
	ShadowMode           bool
	UpdateIntervalSec    int64
	StateChangeThreshold float64
	PersistenceEnabled   bool
	MinAdultAge          int
	WorldSeed            int64
	ModCfg               config.PsychSexualModuleConfig
	Agents               map[string]*AgentRuntime
	Stats                RuntimeStats
	Telemetry            *TelemetrySink
	DailyRows            []DailyStateRow
}

func NewRuntimeManager(modCfg config.PsychSexualModuleConfig, worldSeed int64) *RuntimeManager {
	ps := modCfg.PsychSexual
	interval := ps.UpdateIntervalSimSeconds
	if interval <= 0 {
		interval = 300
	}
	minAge := ps.MinAdultAge
	if minAge <= 0 {
		minAge = 18
	}
	return &RuntimeManager{
		Enabled:              ps.Enabled,
		ShadowMode:           ps.ShadowMode || true, // Phase 3.7A-1 enforces Shadow Mode
		UpdateIntervalSec:    interval,
		StateChangeThreshold: ps.StateChangeThreshold,
		PersistenceEnabled:   ps.PersistenceEnabled,
		MinAdultAge:          minAge,
		WorldSeed:            worldSeed,
		ModCfg:               modCfg,
		Agents:               make(map[string]*AgentRuntime),
		Stats: RuntimeStats{
			IntentDistribution:      make(map[string]int64),
			BlockReasonDistribution: make(map[string]int64),
			InputSourceDistribution: make(map[string]int64),
		},
		Telemetry: NewTelemetrySink(ps.TelemetryEnabled, ps.TelemetryLevel),
	}
}

// InitAgent initializes an adult resident's independent psychsexual runtime.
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
	eng := psychsexual.RestoreEngine(psychsexual.PersistedEngineState{
		Traits:  traits,
		State:   psychsexual.State{ECtrl: 1.0},
		RNGSeed: seed,
	})

	ar := &AgentRuntime{
		AgentID:           ag.ID,
		Traits:            traits,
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
		EventType: "PsychSexualInitialized",
		WorldTime: worldTime,
		AgentID:   ag.ID,
		Mode:      "shadow",
		Details: map[string]any{
			"trait_source": source,
			"ses":          traits.SES,
			"sis1":         traits.SIS1,
			"sis2":         traits.SIS2,
			"wet":          traits.Wet,
			"gamma":        traits.Gamma,
			"alpha_gap":    traits.AlphaGap,
			"lambda_p":     traits.LambdaP,
			"lambda_c":     traits.LambdaC,
			"tau":          traits.Tau,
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

// StepAgent advances one adult agent's global state at most once per UpdateIntervalSec
// (or when new negative events arrive), then evaluates any eligible target observations
// against the updated state snapshot without re-advancing global state.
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
				EventType:     "PsychSexualStimulus",
				SourceEventID: nev.EventID,
				WorldTime:     ctx.WorldTime,
				AgentID:       ctx.Agent.ID,
				Mode:          "shadow",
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

	aFreeAfter := after.APhys * (1.0 - (1.0-ar.Traits.Gamma)*after.C1)
	maxDelta := math.Max(math.Abs(after.APhys-before.APhys), math.Abs(after.C1-before.C1))
	maxDelta = math.Max(maxDelta, math.Abs(after.ECtrl-before.ECtrl))

	if maxDelta >= m.StateChangeThreshold || negIntensity > 0 || m.Telemetry.level == "Debug" {
		reason := "natural_decay"
		if negIntensity > 0 {
			reason = "negative_stimulus"
		}
		m.Telemetry.Emit(CausalLogEntry{
			EventType:     "PsychSexualStateChanged",
			SourceEventID: primaryEventID,
			WorldTime:     ctx.WorldTime,
			AgentID:       ctx.Agent.ID,
			Mode:          "shadow",
			StateBefore:   &before,
			StateAfter:    &after,
			Details: map[string]any{
				"simulated_delta_time_sec": dtSec,
				"a_free_before":            ar.LastAFree,
				"a_free_after":             aFreeAfter,
				"change_reason":            reason,
			},
		})
	}
	ar.LastAFree = aFreeAfter

	// 3. Directional target evaluation against the SAME updated state snapshot
	perfAnx := clamp01(0.4*ctx.Agent.Emotions.Fear + 0.6*ctx.Agent.Emotions.Anxiety)
	m.Stats.InputSourceDistribution[ctx.PrivacySource]++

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
		}

		// Read-only drive & intent evaluation (no state feedback in Shadow Mode)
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
		if prevEval != nil {
			prevUFan = prevEval.UFan
		}
		if (prevUFan <= 0.4 && drv.Metrics.UFan > 0.4) || (prevUFan > 0.4 && drv.Metrics.UFan <= 0.4) {
			m.Stats.ThresholdCrossingCount++
		}

		activated := drv.Metrics.UFan > 0.4
		if activated {
			m.Stats.DriveActivationCount++
		}

		ar.TargetEvaluations[tgt.TargetID] = &TargetEval{
			TargetID:             tgt.TargetID,
			SexCue:               tgt.SexCue,
			PerceivedReciprocity: tgt.PerceivedReciprocity,
			UFan:                 drv.Metrics.UFan,
			UAct:                 drv.Metrics.UAct,
			ActionThreshold:      drv.Metrics.ActionThreshold,
			BlockReason:          drv.BlockReason,
			Intent:               intent.SelectedIntent,
			InputSource:          tgt.InputSource,
			UpdatedAt:            ctx.WorldTime,
		}
		ar.LastResult = psychsexual.ActionResult{
			Action:      intent.SelectedIntent,
			BlockReason: drv.BlockReason,
			Metrics:     drv.Metrics,
		}

		causalID := m.Telemetry.NextCausalID()
		stateCopy := after
		metricsCopy := drv.Metrics

		if activated && !ar.WasActivated {
			ar.WasActivated = true
			m.Telemetry.Emit(CausalLogEntry{
				EventType:       "PsychSexualDriveActivated",
				CausalID:        causalID,
				SourceEventID:   tgt.SourceEventID,
				WorldTime:       ctx.WorldTime,
				AgentID:         ctx.Agent.ID,
				TargetID:        tgt.TargetID,
				Mode:            "shadow",
				State:           &stateCopy,
				Metrics:         &metricsCopy,
				Intent:          string(intent.SelectedIntent),
				ExecutionStatus: "NotSubmitted",
			})
		} else if !activated && ar.WasActivated {
			ar.WasActivated = false
		}

		// Emit DriveEvaluated & IntentEvaluated on significant events or Debug
		if activated || intent.SelectedIntent != psychsexual.ActionIgnore || m.Telemetry.level == "Debug" {
			m.Telemetry.Emit(CausalLogEntry{
				EventType:     "PsychSexualDriveEvaluated",
				CausalID:      causalID,
				SourceEventID: tgt.SourceEventID,
				WorldTime:     ctx.WorldTime,
				AgentID:       ctx.Agent.ID,
				TargetID:      tgt.TargetID,
				Mode:          "shadow",
				Context: map[string]any{
					"sex_cue":      tgt.SexCue,
					"privacy":      ctx.Privacy,
					"perf_anxiety": perfAnx,
					"input_source": tgt.InputSource,
				},
				State:   &stateCopy,
				Metrics: &metricsCopy,
				Breakdown: map[string]float64{
					"ses_contribution":       drv.SESContribution,
					"wet_contribution":       drv.WetContribution,
					"sis1_penalty":           drv.SIS1Penalty,
					"sis2_penalty":           drv.SIS2Penalty,
					"alpha_gap_contribution": drv.AlphaGapContribution,
				},
				Intent:          string(intent.SelectedIntent),
				BlockReason:     string(drv.BlockReason),
				ExecutionStatus: "NotSubmitted",
			})

			m.Telemetry.Emit(CausalLogEntry{
				EventType:       "PsychSexualIntentEvaluated",
				CausalID:        causalID,
				SourceEventID:   tgt.SourceEventID,
				WorldTime:       ctx.WorldTime,
				AgentID:         ctx.Agent.ID,
				TargetID:        tgt.TargetID,
				Mode:            "shadow",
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
					WorldTime:       ctx.WorldTime,
					AgentID:         ctx.Agent.ID,
					TargetID:        tgt.TargetID,
					Mode:            "shadow",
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
		agents = append(agents, PersistedAgentRuntime{
			AgentID:           ar.AgentID,
			EngineState:       ar.Engine.ExportState(),
			LastUpdateAt:      ar.LastUpdateAt,
			LastResult:        ar.LastResult,
			LastAFree:         ar.LastAFree,
			TraitSource:       ar.TraitSource,
			ProcessedEvents:   pe,
			TargetEvaluations: te,
			WasActivated:      ar.WasActivated,
		})
	}

	m.Telemetry.mu.Lock()
	seq := m.Telemetry.seq
	m.Telemetry.mu.Unlock()

	return PersistedRuntimeState{
		Agents: agents,
		Stats:  m.Stats,
		Seq:    seq,
	}
}

// RestoreState restores the complete runtime state from a snapshot.
func (m *RuntimeManager) RestoreState(ps PersistedRuntimeState) {
	if !m.Enabled {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	m.Agents = make(map[string]*AgentRuntime, len(ps.Agents))
	for _, pa := range ps.Agents {
		eng := psychsexual.RestoreEngine(pa.EngineState)
		pset := make(map[string]bool, len(pa.ProcessedEvents))
		for _, eid := range pa.ProcessedEvents {
			pset[eid] = true
		}
		te := make(map[string]*TargetEval, len(pa.TargetEvaluations))
		for k, v := range pa.TargetEvaluations {
			cp := *v
			te[k] = &cp
		}
		m.Agents[pa.AgentID] = &AgentRuntime{
			AgentID:           pa.AgentID,
			Traits:            pa.EngineState.Traits,
			Engine:            eng,
			LastUpdateAt:      pa.LastUpdateAt,
			LastResult:        pa.LastResult,
			LastAFree:         pa.LastAFree,
			TraitSource:       pa.TraitSource,
			ProcessedEvents:   append([]string(nil), pa.ProcessedEvents...),
			processedSet:      pset,
			TargetEvaluations: te,
			WasActivated:      pa.WasActivated,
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
	} {
		if math.IsNaN(chk.v) || math.IsInf(chk.v, 0) || chk.v < chk.l || chk.v > chk.h {
			return fmt.Errorf("%s=%v out of range [%v,%v]", chk.n, chk.v, chk.l, chk.h)
		}
	}
	return nil
}
