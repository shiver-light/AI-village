package psychology

import (
	"fmt"
	"math"
	"sort"
	"sync"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/drives"
	"between-mountains/engine/internal/needs"
	"between-mountains/engine/internal/personality"
)

type PsychologicalTrace struct {
	ID                      string            `json:"id"`
	AgentID                 string            `json:"agent_id"`
	EventID                 string            `json:"event_id"`
	EventType               string            `json:"event_type"`
	Interpretations         []Interpretation  `json:"interpretations"`
	Appraisal               AppraisalResult   `json:"appraisal"`
	Attribution             Attribution       `json:"attribution"`
	Discrepancy             DiscrepancyReport `json:"discrepancy"`
	ActivatedSelfDimensions []string          `json:"activated_self_dimensions"`
	EmotionChanges          []EmotionDelta    `json:"emotion_changes"`
	SelfChanges             []SelfChangeRecord `json:"self_changes,omitempty"`
	ActionTendencies        []ActionTendency  `json:"action_tendencies"`
	ConflictIDs             []string          `json:"conflict_ids,omitempty"`
	SelectedActionID        string            `json:"selected_action_id,omitempty"`
	Summary                 string            `json:"summary"`
	WorldTime               int64             `json:"world_time"`
	ModelVersion            string            `json:"model_version"`
}

type AgentPsychState struct {
	AgentID          string                   `json:"agent_id"`
	SelfConcept      *SelfConcept             `json:"self_concept"`
	Mood             MoodState                `json:"mood"`
	Episodes         map[string]*EmotionEpisode `json:"episodes"`
	Tendencies       []ActionTendency         `json:"tendencies"`
	Conflicts        []*PsychologicalConflict `json:"conflicts"`
	LastDiscrepancy  DiscrepancyReport        `json:"last_discrepancy"`
	LastMotive       *MotiveExplanation       `json:"last_motive,omitempty"`
	LastTriggerAt    map[string]int64         `json:"last_trigger_at,omitempty"` // location/agent cooldown
	RecentTraces     []PsychologicalTrace     `json:"recent_traces,omitempty"`
	Drives           *drives.AgentDriveBundle `json:"drives,omitempty"`
}

type Engine struct {
	mu           sync.RWMutex
	cfg          config.PsychologyConfig
	drivesCfg    config.DrivesConfig
	seed         int64
	states       map[string]*AgentPsychState
	tracesByEv   map[string]PsychologicalTrace
	seenEvalKeys map[string]bool // idempotency: EventID|AgentID|TargetID|Version
	traceSeq     int64
}

func NewEngine(cfg config.PsychologyConfig, drivesCfg ...config.DrivesConfig) *Engine {
	var dc config.DrivesConfig
	if len(drivesCfg) > 0 {
		dc = drivesCfg[0]
	}
	return &Engine{
		cfg:          cfg,
		drivesCfg:    dc,
		seed:         cfg.Psychology.Experiment.Seed,
		states:       make(map[string]*AgentPsychState, 16),
		tracesByEv:   make(map[string]PsychologicalTrace, 256),
		seenEvalKeys: make(map[string]bool, 512),
	}
}

func (e *Engine) Config() config.PsychologyConfig {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.cfg
}

func (e *Engine) SetConfig(cfg config.PsychologyConfig) {
	e.mu.Lock()
	e.cfg = cfg
	e.mu.Unlock()
}

func (e *Engine) InitAgent(agentID string, traits personality.Traits, ageOpt ...int) *AgentPsychState {
	e.mu.Lock()
	defer e.mu.Unlock()
	if st, ok := e.states[agentID]; ok {
		return st
	}
	age := 28
	if len(ageOpt) > 0 && ageOpt[0] > 0 {
		age = ageOpt[0]
	}
	sc := NewSelfConcept(traits, e.cfg.Psychology.SelfConcept.DefaultLearningRate)
	var db *drives.AgentDriveBundle
	if e.drivesCfg.Drives.EnableDriveSystem {
		db = drives.GenerateDriveBundle(agentID, age, traits, e.seed, e.drivesCfg, sc.Core.SelfAcceptance, sc.Core.RejectionSensitivity)
	}
	st := &AgentPsychState{
		AgentID:       agentID,
		SelfConcept:   sc,
		Mood:          MoodState{Valence: 0.15 * (traits.Extraversion - traits.Neuroticism), Arousal: 0.35, Dominance: 0.45 + 0.25*traits.SelfEsteem},
		Episodes:      make(map[string]*EmotionEpisode),
		LastTriggerAt: make(map[string]int64),
		Drives:        db,
	}
	e.states[agentID] = st
	return st
}

func (e *Engine) GetState(agentID string) (*AgentPsychState, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	st, ok := e.states[agentID]
	return st, ok
}

func (e *Engine) AllStates() []*AgentPsychState {
	e.mu.RLock()
	defer e.mu.RUnlock()
	ids := make([]string, 0, len(e.states))
	for id := range e.states {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]*AgentPsychState, 0, len(ids))
	for _, id := range ids {
		out = append(out, e.states[id])
	}
	return out
}

func (e *Engine) RestoreStates(list []*AgentPsychState) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.states = make(map[string]*AgentPsychState, len(list))
	for _, st := range list {
		if st.Episodes == nil {
			st.Episodes = make(map[string]*EmotionEpisode)
		}
		if st.LastTriggerAt == nil {
			st.LastTriggerAt = make(map[string]int64)
		}
		e.states[st.AgentID] = st
		for _, tr := range st.RecentTraces {
			e.tracesByEv[tr.EventID] = tr
		}
	}
}

func (e *Engine) GetTraceByEvent(eventID string) (PsychologicalTrace, bool) {
	e.mu.RLock()
	defer e.mu.RUnlock()
	tr, ok := e.tracesByEv[eventID]
	return tr, ok
}

// ProcessPerceivedEvent runs the full psychological pipeline:
// PerceivedEvent -> Interpretation -> Appraisal -> Attribution -> Discrepancy ->
// Complex/Meta Emotions -> Action Tendencies -> Conflicts -> Self-Learning -> Trace.
func (e *Engine) ProcessPerceivedEvent(
	pe PerceivedEvent,
	traits personality.Traits,
	n needs.State,
	relImportance map[string]float64,
	evalVersion int,
) (PsychologicalTrace, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if !e.cfg.Psychology.Enabled {
		return PsychologicalTrace{}, false
	}
	st, ok := e.states[pe.AgentID]
	if !ok {
		return PsychologicalTrace{}, false
	}
	if evalVersion <= 0 {
		evalVersion = 1
	}
	idemKey := fmt.Sprintf("%s|%s|%s|%d", pe.EventID, pe.AgentID, pe.OtherAgentID, evalVersion)
	if pe.EventID != "" && e.seenEvalKeys[idemKey] {
		return PsychologicalTrace{}, false
	}

	// 1. Subjective Interpretation
	hyps := InterpretEvent(pe, st.SelfConcept, traits, st.Mood)

	// 2. Cognitive Appraisal (20 dims)
	var app AppraisalResult
	if e.cfg.Psychology.Appraisal.Enabled {
		app = AppraiseEvent(pe, hyps, st.SelfConcept, traits, st.Mood, evalVersion)
	} else {
		app = AppraisalResult{ID: "app_" + pe.EventID, EventID: pe.EventID, AgentID: pe.AgentID, Relevance: 0.5, Importance: pe.Importance, Repairability: 0.5, UpdatedAt: pe.WorldTime, Version: evalVersion}
	}
	if app.Relevance < e.cfg.Psychology.Appraisal.MinimumRelevance {
		return PsychologicalTrace{}, false
	}

	// 3. Attribution (4 dims)
	var attr Attribution
	if e.cfg.Psychology.Attribution.Enabled {
		attr = AttributeEvent(pe, hyps, app, st.SelfConcept, traits, st.Mood, e.cfg.Psychology.Attribution.AllowUnknownCause)
	} else {
		attr = Attribution{ID: "attr_" + pe.EventID, EventID: pe.EventID, AgentID: pe.AgentID, Internal: 0.5, Controllable: 0.5, CauseType: "Unknown"}
	}

	// 4. Self-Discrepancy (activated dimensions only)
	var disc DiscrepancyReport
	if e.cfg.Psychology.SelfConcept.DiscrepancyEnabled {
		disc = ComputeDiscrepancies(st.SelfConcept, app.ActivatedDimensions, relImportance)
		st.LastDiscrepancy = disc
	}

	// 5. Complex & Meta Emotions
	var emoDeltas []EmotionDelta
	if e.cfg.Psychology.Emotion.ComplexEmotionsEnabled {
		stims := EvaluateComplexEmotions(pe, app, attr, disc, st.SelfConcept, traits, n, e.cfg)
		for _, s := range stims {
			_, d := AccumulateEpisode(st.Episodes, pe.AgentID, pe.EventID, app.ID, s, pe.WorldTime, e.cfg)
			emoDeltas = append(emoDeltas, d)
		}
	}

	// 6. Action Tendencies
	st.Tendencies = DeriveActionTendencies(st.Episodes, app, st.SelfConcept, traits, pe.WorldTime)

	// 7. Psychological Conflicts
	var conflictIDs []string
	if e.cfg.Psychology.Conflict.Enabled {
		newConfs := DetectConflicts(pe.AgentID, st.Tendencies, disc, st.Episodes, pe.WorldTime, e.cfg.Psychology.Conflict.MaxHesitationMinutes)
		// Expire old conflicts and append distinct new ones
		kept := st.Conflicts[:0]
		for _, c := range st.Conflicts {
			if c.ResolvedAt == 0 && pe.WorldTime < c.ExpiresAt {
				kept = append(kept, c)
			}
		}
		for _, nc := range newConfs {
			dup := false
			for _, kc := range kept {
				if kc.ConflictType == nc.ConflictType {
					kc.Tension = nc.Tension
					kc.ExpiresAt = nc.ExpiresAt
					dup = true
					break
				}
			}
			if !dup {
				kept = append(kept, nc)
			}
			conflictIDs = append(conflictIDs, nc.ID)
		}
		st.Conflicts = kept
	}

	// 8. Self-Learning & Reflected Self Update
	selfChanges := UpdateSelfConceptFromEvent(st.SelfConcept, pe, app, attr, e.cfg)
	if pe.OtherAgentID != "" && pe.HasExplanation {
		if pe.EventType == "ComplimentReceived" || pe.EventType == "InvitationAccepted" || pe.EventType == "HelpReceived" {
			dim := "SocialCompetence"
			if len(app.ActivatedDimensions) > 0 {
				dim = app.ActivatedDimensions[0]
			}
			UpdateReflectedSelf(st.SelfConcept, pe.OtherAgentID, dim, 0.75, 0.65, pe.EventID, pe.WorldTime)
		} else if pe.EventType == "CriticismReceived" || pe.EventType == "SocialExclusion" {
			dim := "Respectability"
			if len(app.ActivatedDimensions) > 0 {
				dim = app.ActivatedDimensions[0]
			}
			UpdateReflectedSelf(st.SelfConcept, pe.OtherAgentID, dim, 0.30, 0.60, pe.EventID, pe.WorldTime)
		}
	}

	if pe.EventID != "" {
		e.seenEvalKeys[idemKey] = true
	}

	topEmo, topInt := "", 0.0
	for _, ep := range st.Episodes {
		if ep.Active && ep.Intensity > topInt {
			topInt = ep.Intensity
			topEmo = ep.EmotionType
		}
	}

	e.traceSeq++
	tr := PsychologicalTrace{
		ID:                      fmt.Sprintf("tr_%08d", e.traceSeq),
		AgentID:                 pe.AgentID,
		EventID:                 pe.EventID,
		EventType:               pe.EventType,
		Interpretations:         hyps,
		Appraisal:               app,
		Attribution:             attr,
		Discrepancy:             disc,
		ActivatedSelfDimensions: app.ActivatedDimensions,
		EmotionChanges:          emoDeltas,
		SelfChanges:             selfChanges,
		ActionTendencies:        st.Tendencies,
		ConflictIDs:             conflictIDs,
		Summary:                 FormatTraceSummary(pe.AgentID, pe.EventType, topEmo, topInt),
		WorldTime:               pe.WorldTime,
		ModelVersion:            e.cfg.Psychology.ModelVersion,
	}

	if e.cfg.Psychology.Trace.Enabled && pe.Importance >= e.cfg.Psychology.Trace.MinimumImportance {
		st.RecentTraces = append(st.RecentTraces, tr)
		if len(st.RecentTraces) > 80 {
			st.RecentTraces = st.RecentTraces[len(st.RecentTraces)-80:]
		}
		if len(e.tracesByEv) > 2000 {
			e.tracesByEv = make(map[string]PsychologicalTrace, 512)
		}
		e.tracesByEv[pe.EventID] = tr
	}

	return tr, true
}

// StepDynamics advances continuous emotion decay, mood smoothing, and conflict expiration.
func (e *Engine) StepDynamics(simSeconds float64, worldTime int64) {
	if simSeconds <= 0 {
		return
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.cfg.Psychology.Enabled {
		return
	}
	minInt := e.cfg.Psychology.Emotion.MinimumIntensity
	if minInt <= 0 {
		minInt = 0.02
	}
	halfLifeMood := e.cfg.Psychology.Mood.SmoothingHalfLifeMinutes
	for _, st := range e.states {
		DecayEpisodes(st.Episodes, simSeconds, worldTime, minInt)
		if e.cfg.Psychology.Mood.Enabled {
			UpdateMood(&st.Mood, st.Episodes, st.SelfConcept, simSeconds, worldTime, halfLifeMood)
		}
		if st.Drives != nil && e.drivesCfg.Drives.EnableDriveSystem {
			var anx, shm float64
			if ep, ok := st.Episodes["Shame|self"]; ok && ep.Active {
				shm = ep.Intensity
			}
			for _, ep := range st.Episodes {
				if ep.Active && (ep.EmotionType == "Embarrassment" || ep.EmotionType == "Humiliation") {
					anx = math.Max(anx, ep.Intensity*0.7)
				}
			}
			ctx := drives.PsychContext{
				SelfEsteem:           st.SelfConcept.Core.SelfEsteem,
				SelfAcceptance:       st.SelfConcept.Core.SelfAcceptance,
				RejectionSensitivity: st.SelfConcept.Core.RejectionSensitivity,
				ShameSensitivity:     st.SelfConcept.Core.ShameSensitivity,
				PerceivedControl:     st.SelfConcept.Core.PerceivedControl,
				EmotionalAwareness:   st.SelfConcept.Core.EmotionalAwareness,
				MoodValence:          st.Mood.Valence,
				MoodArousal:          st.Mood.Arousal,
				Anxiety:              anx,
				Shame:                shm,
				Safety:               0.75,
				EmotionalSafety:      0.65,
			}
			cctx := drives.ConflictContext{
				SocialCrowding:       0.25,
				EnvironmentSafety:    0.80,
				SocialEvaluationRisk: 0.30,
			}
			st.Drives.Step(simSeconds, worldTime, ctx, cctx, e.drivesCfg)
		}
		// Expire tendencies and conflicts
		keptT := st.Tendencies[:0]
		for _, t := range st.Tendencies {
			if worldTime < t.ExpiresAt {
				keptT = append(keptT, t)
			}
		}
		st.Tendencies = keptT
		for _, c := range st.Conflicts {
			if c.ResolvedAt == 0 && worldTime >= c.ExpiresAt {
				c.ResolvedAt = worldTime
				c.Resolution = "自然平复"
			}
		}
	}
}

// TriggerCueReactivation reactivates a past emotion episode when visiting a cue location/person,
// strictly respecting cooldown_minutes so it never loops every tick.
func (e *Engine) TriggerCueReactivation(agentID, cueKey, emotionType, targetID, reason string, memStrength float64, now int64) bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	if !e.cfg.Psychology.Enabled || !e.cfg.Psychology.MemoryTrigger.Enabled {
		return false
	}
	st, ok := e.states[agentID]
	if !ok {
		return false
	}
	cdSec := int64(e.cfg.Psychology.MemoryTrigger.CooldownMinutes) * 60
	if cdSec <= 0 {
		cdSec = 7200
	}
	if last, ok := st.LastTriggerAt[cueKey]; ok && now-last < cdSec {
		return false
	}
	if memStrength < e.cfg.Psychology.MemoryTrigger.MinimumSimilarity {
		return false
	}
	st.LastTriggerAt[cueKey] = now
	stim := EmotionStimulus{
		EmotionType: emotionType,
		TargetID:    targetID,
		Intensity:   Clamp01(0.35 * memStrength),
		Reason:      reason,
		MetaDepth:   0,
	}
	AccumulateEpisode(st.Episodes, agentID, "cue_"+cueKey, "", stim, now, e.cfg)
	return true
}

// TendencyBiasForBehavior returns a Utility AI score adjustment from active ActionTendencies & Mood.
func (e *Engine) TendencyBiasForBehavior(agentID, actionType string) float64 {
	e.mu.RLock()
	defer e.mu.RUnlock()
	st, ok := e.states[agentID]
	if !ok || !e.cfg.Psychology.Enabled {
		return 0
	}
	bias := 0.0
	for _, t := range st.Tendencies {
		switch actionType {
		case "Work", "Farm", "Fish", "Read":
			if t.Type == "Improve" || t.Type == "Repair" {
				bias += t.Strength * 0.25
			}
		case "Rest", "ReturnHome", "Sleep":
			if t.Type == "Withdraw" || t.Type == "Hide" || t.Type == "Rest" {
				bias += t.Strength * 0.25
			}
		case "VisitTeaHouse", "VisitSquare", "VisitMarket", "SmallTalk":
			if t.Type == "Share" || t.Type == "Approach" || t.Type == "SeekSupport" {
				bias += t.Strength * 0.22
			} else if t.Type == "Avoid" || t.Type == "Withdraw" {
				bias -= t.Strength * 0.25
			}
		}
	}
	// Mood gently modulates exploration & work drive
	bias += math.Max(-0.10, math.Min(0.10, st.Mood.Valence*0.08))
	// Phase 3.5B-1 Drive motivation contribution (never forces behavior)
	if st.Drives != nil && st.Drives.Drives != nil && e.drivesCfg.Drives.EnableDriveSystem {
		switch actionType {
		case "VisitTeaHouse", "VisitSquare", "VisitMarket", "SmallTalk":
			if d, ok := st.Drives.Drives.Get("CompanionshipNeed"); ok {
				bias += (d.Current - 0.5) * 0.16
			}
		case "Explore", "Wander":
			if d, ok := st.Drives.Drives.Get("ExplorationNeed"); ok {
				bias += (d.Current - 0.5) * 0.16
			}
			if d, ok := st.Drives.Drives.Get("NoveltySeeking"); ok {
				bias += (d.Current - 0.5) * 0.12
			}
		case "Rest", "ReturnHome":
			if d, ok := st.Drives.Drives.Get("AutonomyNeed"); ok {
				bias += (d.Current - 0.5) * 0.14
			}
		}
	}
	return bias
}
