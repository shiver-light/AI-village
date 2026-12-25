package dyadiclab

import (
	"fmt"
	"math/rand"
)

// DecisionLogEntry is the complete per-agent, per-step causal log written to decisions.jsonl.
type DecisionLogEntry struct {
	SimulationStep         int                    `json:"simulation_step"`
	Day                    int                    `json:"day"`
	Slot                   int                    `json:"slot"`
	AgentID                string                 `json:"agent_id"`
	TargetID               string                 `json:"target_id"`
	ObservationDigest      string                 `json:"observation_digest"`
	PsychologicalState     PsychologicalState     `json:"psychological_state"`
	CandidateActions       []ActionType           `json:"candidate_actions"`
	EligibilityResult      []CandidateEligibility `json:"eligibility_result"`
	UtilityBreakdown       []UtilityBreakdown     `json:"utility_breakdown"`
	SelectionProbability   map[ActionType]float64 `json:"selection_probability"`
	SelectedAction         ActionType             `json:"selected_action"`
	ExecutionResult        string                 `json:"execution_result"`
	BlockReason            string                 `json:"block_reason,omitempty"`
	Response               string                 `json:"response,omitempty"`
	StateBefore            PsychologicalState     `json:"state_before"`
	StateAfter             PsychologicalState     `json:"state_after"`
	CausalEventIDs         []string               `json:"causal_event_ids"`
}

// StateSnapshotRow represents one row in states.csv.
type StateSnapshotRow struct {
	Step                     int
	Day                      int
	Slot                     int
	AgentID                  string
	Status                   RelationshipStatus
	RomanticAttraction       float64
	SexualAttraction         float64
	Intimacy                 float64
	Trust                    float64
	Attachment               float64
	Commitment               float64
	RomanticNeed             float64
	SexualNeed               float64
	IntimacyNeed             float64
	SecurityNeed             float64
	AutonomyNeed             float64
	ExpectedPositiveResponse float64
	PerceivedRejectionRisk   float64
}

// Engine runs the discrete-time dyadic psychology simulation.
type Engine struct {
	Config           ScenarioConfig
	Agents           [2]*Agent
	PresetRom        [2]float64
	PresetSex        [2]float64
	RNG              *rand.Rand
	StepNum          int
	Day              int
	Slot             int
	Metrics          *Metrics
	Events           []CausalEvent
	DecisionLogs     []DecisionLogEntry
	StateRows        []StateSnapshotRow
	AttractionDeltas []AttractionDeltaRecord
	PsychUpdates     []PsychUpdateRecord
	RecentObservable []ObservableActionEvent
	eventSeq         int64
}

// NewEngine initializes a deterministic dyadic simulation engine from ScenarioConfig.
func NewEngine(cfg ScenarioConfig) (*Engine, error) {
	if cfg.Days <= 0 {
		cfg.Days = 30
	}
	if cfg.StepsPerDay <= 0 {
		cfg.StepsPerDay = 8
	}
	if cfg.SoftmaxTemperature <= 0 {
		cfg.SoftmaxTemperature = 0.10
	}
	if cfg.LearningRate <= 0 {
		cfg.LearningRate = 0.25
	}
	if cfg.AttractionEquilibriumRate <= 0 {
		cfg.AttractionEquilibriumRate = 0.35
	}
	cfg.Weights = cfg.Weights.MergeWithDefaults()

	var agents [2]*Agent
	for i := 0; i < 2; i++ {
		ac := cfg.Agents[i]
		if ac.ID == "" {
			ac.ID = fmt.Sprintf("agent_%d", i+1)
		}
		if ac.Age == 0 {
			ac.Age = 26 + i*2
		}
		psych := PsychologicalState{
			Traits:      ac.Traits,
			Needs:       ac.Needs,
			Relation:    ac.Relation,
			Predictions: ac.Predictions,
		}
		ag, err := NewAgent(ac.ID, ac.Age, ac.Profile, ac.Preferences, psych)
		if err != nil {
			return nil, err
		}
		if cfg.InitialStatus != "" {
			ag.Status = cfg.InitialStatus
		}
		for scopeStr, statusStr := range ac.Boundaries {
			ag.SetBoundary(BoundaryScope(scopeStr), BoundaryStatus(statusStr), "initial_config", 0)
		}
		agents[i] = ag
	}

	eng := &Engine{
		Config:    cfg,
		Agents:    agents,
		PresetRom: [2]float64{agents[0].Psych.Relation.RomanticAttraction, agents[1].Psych.Relation.RomanticAttraction},
		PresetSex: [2]float64{agents[0].Psych.Relation.SexualAttraction, agents[1].Psych.Relation.SexualAttraction},
		RNG:       rand.New(rand.NewSource(cfg.Seed)),
		Metrics:   NewMetrics(),
	}

	// In free_evolution mode (or when preset_initial_attraction is false),
	// initial attraction MUST emerge from observable perception & preference matching.
	if cfg.Mode == "free_evolution" || !cfg.PresetInitialAttract {
		obs0 := BuildObservation(eng.Agents[0], eng.Agents[1], 0, 1, 1, nil)
		obs1 := BuildObservation(eng.Agents[1], eng.Agents[0], 0, 1, 1, nil)
		d0 := InitializeAttractionFromPerception(eng.Agents[0], obs0, 0)
		d1 := InitializeAttractionFromPerception(eng.Agents[1], obs1, 0)
		eng.AttractionDeltas = append(eng.AttractionDeltas, d0...)
		eng.AttractionDeltas = append(eng.AttractionDeltas, d1...)
	}

	return eng, nil
}

func (e *Engine) nextEventID() string {
	e.eventSeq++
	return fmt.Sprintf("evt_%06d", e.eventSeq)
}

// Run executes the full simulation for Config.Days * Config.StepsPerDay steps.
func (e *Engine) Run() error {
	totalSteps := e.Config.Days * e.Config.StepsPerDay
	for s := 1; s <= totalSteps; s++ {
		if err := e.Step(); err != nil {
			return err
		}
	}
	return nil
}

// Step executes one complete 14-stage discrete-time decision opportunity.
func (e *Engine) Step() error {
	// 1. Advance simulation time.
	e.StepNum++
	e.Day = ((e.StepNum - 1) / e.Config.StepsPerDay) + 1
	e.Slot = ((e.StepNum - 1) % e.Config.StepsPerDay) + 1

	// 2. Update needs and short-term situational states (e.g. availability, cooldowns).
	e.updateNeedsAndAvailability()

	// 3. Generate isolated observable situational snapshots for both agents BEFORE any decision.
	obsA := BuildObservation(e.Agents[0], e.Agents[1], e.StepNum, e.Day, e.Slot, e.RecentObservable)
	obsB := BuildObservation(e.Agents[1], e.Agents[0], e.StepNum, e.Day, e.Slot, e.RecentObservable)

	// Update subjective beliefs strictly from Observation.
	UpdateBeliefFromObservation(e.Agents[0], obsA)
	UpdateBeliefFromObservation(e.Agents[1], obsB)

	// Continuous-time dynamic equilibrium update for RomanticAttraction & SexualAttraction.
	dt := 1.0 / float64(e.Config.StepsPerDay)
	usePreset := e.Config.Mode != "free_evolution" && e.Config.PresetInitialAttract
	eqEvtA := fmt.Sprintf("eq_%d_%s", e.StepNum, e.Agents[0].ID)
	eqEvtB := fmt.Sprintf("eq_%d_%s", e.StepNum, e.Agents[1].ID)
	adA, puA := UpdateAttractionEquilibrium(e.Agents[0], obsA, e.Config.AttractionEquilibriumRate, dt, e.StepNum, eqEvtA, usePreset, e.PresetRom[0], e.PresetSex[0])
	adB, puB := UpdateAttractionEquilibrium(e.Agents[1], obsB, e.Config.AttractionEquilibriumRate, dt, e.StepNum, eqEvtB, usePreset, e.PresetRom[1], e.PresetSex[1])
	e.AttractionDeltas = append(e.AttractionDeltas, adA...)
	e.AttractionDeltas = append(e.AttractionDeltas, adB...)
	e.PsychUpdates = append(e.PsychUpdates, puA...)
	e.PsychUpdates = append(e.PsychUpdates, puB...)

	stateBeforeA := e.Agents[0].ClonePsychState()
	stateBeforeB := e.Agents[1].ClonePsychState()

	// 4, 5, 6. Independently generate candidates, compute utility, and select action via seeded RNG.
	decA := DecideAction(e.Agents[0], obsA, e.Config.Weights, e.Config.SoftmaxTemperature, e.RNG, e.Config.Ablation)
	decB := DecideAction(e.Agents[1], obsB, e.Config.Weights, e.Config.SoftmaxTemperature, e.RNG, e.Config.Ablation)

	e.Metrics.RecordDecision(decA)
	e.Metrics.RecordDecision(decB)

	// 7. Deterministically resolve simultaneous actions & conflicts.
	execA, execB, conflictA, conflictB := ResolveSimultaneousConflict(decA.SelectedAction, decB.SelectedAction, e.RNG)

	var recA, recB ActionExecutionRecord
	var stepEvents []CausalEvent
	var newObservables []ObservableActionEvent

	// 8, 9, 10, 11. Independent response decisions, boundary/precondition verification,
	// execution, and causal event generation.
	if execA {
		var evs []CausalEvent
		recA, evs = VerifyAndExecuteAction(
			e.Agents[0], e.Agents[1], decA.SelectedAction, obsB,
			e.Config.Weights, e.Config.SoftmaxTemperature, e.RNG,
			e.StepNum, e.Day, e.Slot, e.nextEventID, e.Metrics,
		)
		stepEvents = append(stepEvents, evs...)
	} else {
		recA = ActionExecutionRecord{
			ActorID:     e.Agents[0].ID,
			TargetID:    e.Agents[1].ID,
			Action:      decA.SelectedAction,
			Execution:   "conflict_cancelled",
			BlockReason: conflictA,
		}
	}

	if execB {
		var evs []CausalEvent
		recB, evs = VerifyAndExecuteAction(
			e.Agents[1], e.Agents[0], decB.SelectedAction, obsA,
			e.Config.Weights, e.Config.SoftmaxTemperature, e.RNG,
			e.StepNum, e.Day, e.Slot, e.nextEventID, e.Metrics,
		)
		stepEvents = append(stepEvents, evs...)
	} else {
		recB = ActionExecutionRecord{
			ActorID:     e.Agents[1].ID,
			TargetID:    e.Agents[0].ID,
			Action:      decB.SelectedAction,
			Execution:   "conflict_cancelled",
			BlockReason: conflictB,
		}
	}

	e.Metrics.RecordExecution(recA)
	e.Metrics.RecordExecution(recB)

	// 12. Update both agents' psychological states and experience via prediction-error learning.
	e.applyLearning(e.Agents[0], e.Agents[1], recA)
	e.applyLearning(e.Agents[1], e.Agents[0], recB)

	// Track oscillation, repetition, saturation, and first-confirmation metrics.
	e.recordOscillationAndSaturation(decA.SelectedAction, decB.SelectedAction, puA, puB)

	e.Agents[0].LastAction = decA.SelectedAction
	e.Agents[1].LastAction = decB.SelectedAction
	e.Agents[0].ActionHistory = append(e.Agents[0].ActionHistory, ActionRecord{
		Step: e.StepNum, Action: decA.SelectedAction, Target: e.Agents[1].ID, Outcome: outcomeLabel(recA),
	})
	e.Agents[1].ActionHistory = append(e.Agents[1].ActionHistory, ActionRecord{
		Step: e.StepNum, Action: decB.SelectedAction, Target: e.Agents[0].ID, Outcome: outcomeLabel(recB),
	})

	newObservables = append(newObservables,
		ObservableActionEvent{Step: e.StepNum, ActorID: recA.ActorID, TargetID: recA.TargetID, Action: recA.Action, Outcome: outcomeLabel(recA)},
		ObservableActionEvent{Step: e.StepNum, ActorID: recB.ActorID, TargetID: recB.TargetID, Action: recB.Action, Outcome: outcomeLabel(recB)},
	)
	e.RecentObservable = newObservables
	e.Events = append(e.Events, stepEvents...)

	// 13. Runtime invariant checks.
	for _, ag := range e.Agents {
		if err := ag.ValidateInvariants(); err != nil {
			return fmt.Errorf("step %d invariant violation: %w", e.StepNum, err)
		}
	}

	// 14. Write decision & state logs.
	e.DecisionLogs = append(e.DecisionLogs,
		DecisionLogEntry{
			SimulationStep:       e.StepNum,
			Day:                  e.Day,
			Slot:                 e.Slot,
			AgentID:              e.Agents[0].ID,
			TargetID:             e.Agents[1].ID,
			ObservationDigest:    decA.ObservationDigest,
			PsychologicalState:   stateBeforeA,
			CandidateActions:     decA.CandidateActions,
			EligibilityResult:    decA.EligibilityResults,
			UtilityBreakdown:     decA.UtilityBreakdowns,
			SelectionProbability: decA.SelectionProbabilities,
			SelectedAction:       decA.SelectedAction,
			ExecutionResult:      recA.Execution,
			BlockReason:          recA.BlockReason,
			Response:             recA.Response,
			StateBefore:          stateBeforeA,
			StateAfter:           e.Agents[0].ClonePsychState(),
			CausalEventIDs:       recA.CausalEventIDs,
		},
		DecisionLogEntry{
			SimulationStep:       e.StepNum,
			Day:                  e.Day,
			Slot:                 e.Slot,
			AgentID:              e.Agents[1].ID,
			TargetID:             e.Agents[0].ID,
			ObservationDigest:    decB.ObservationDigest,
			PsychologicalState:   stateBeforeB,
			CandidateActions:     decB.CandidateActions,
			EligibilityResult:    decB.EligibilityResults,
			UtilityBreakdown:     decB.UtilityBreakdowns,
			SelectionProbability: decB.SelectionProbabilities,
			SelectedAction:       decB.SelectedAction,
			ExecutionResult:      recB.Execution,
			BlockReason:          recB.BlockReason,
			Response:             recB.Response,
			StateBefore:          stateBeforeB,
			StateAfter:           e.Agents[1].ClonePsychState(),
			CausalEventIDs:       recB.CausalEventIDs,
		},
	)

	for _, ag := range e.Agents {
		e.StateRows = append(e.StateRows, StateSnapshotRow{
			Step:                     e.StepNum,
			Day:                      e.Day,
			Slot:                     e.Slot,
			AgentID:                  ag.ID,
			Status:                   ag.Status,
			RomanticAttraction:       ag.Psych.Relation.RomanticAttraction,
			SexualAttraction:         ag.Psych.Relation.SexualAttraction,
			Intimacy:                 ag.Psych.Relation.Intimacy,
			Trust:                    ag.Psych.Relation.Trust,
			Attachment:               ag.Psych.Relation.Attachment,
			Commitment:               ag.Psych.Relation.Commitment,
			RomanticNeed:             ag.Psych.Needs.RomanticNeed,
			SexualNeed:               ag.Psych.Needs.SexualNeed,
			IntimacyNeed:             ag.Psych.Needs.IntimacyNeed,
			SecurityNeed:             ag.Psych.Needs.SecurityNeed,
			AutonomyNeed:             ag.Psych.Needs.AutonomyNeed,
			ExpectedPositiveResponse: ag.Psych.Predictions.ExpectedPositiveResponse,
			PerceivedRejectionRisk:   ag.Psych.Predictions.PerceivedRejectionRisk,
		})
	}

	return nil
}

func (e *Engine) updateNeedsAndAvailability() {
	dt := 1.0 / float64(e.Config.StepsPerDay)
	for _, ag := range e.Agents {
		if ag.SpaceCooldownSteps > 0 {
			ag.SpaceCooldownSteps--
		}
		if !e.Config.Ablation.DisableNeedFeedback {
			// Homeostatic need dynamics: needs drift toward trait-modulated baselines
			// rather than unboundedly accumulating like pure hunger counters.
			romBase := 0.25 + 0.45*ag.Psych.Traits.RomanticDrive
			sexBase := 0.20 + 0.45*ag.Psych.Traits.SexualDrive
			intimBase := 0.45
			autoBase := 0.25 + 0.45*ag.Psych.Traits.AttachmentAvoidance
			if ag.InConversation {
				autoBase = Clamp01(autoBase + 0.15*ag.Psych.Traits.AttachmentAvoidance)
			}
			ag.Psych.Needs.RomanticNeed = EquilibriumStep(ag.Psych.Needs.RomanticNeed, romBase, 0.20, dt)
			ag.Psych.Needs.SexualNeed = EquilibriumStep(ag.Psych.Needs.SexualNeed, sexBase, 0.20, dt)
			ag.Psych.Needs.IntimacyNeed = EquilibriumStep(ag.Psych.Needs.IntimacyNeed, intimBase, 0.22, dt)
			ag.Psych.Needs.AutonomyNeed = EquilibriumStep(ag.Psych.Needs.AutonomyNeed, autoBase, 0.22, dt)
		}
		// Situational availability: occasional busy slots (~12% chance) using deterministic RNG.
		if e.RNG.Float64() < 0.12 {
			ag.Availability = 0.15
		} else {
			ag.Availability = 0.85 + 0.15*e.RNG.Float64()
		}
		ag.ClampAll()
	}
}

func (e *Engine) applyLearning(actor, target *Agent, rec ActionExecutionRecord) {
	outcome := outcomeLabel(rec)
	evtID := fmt.Sprintf("step_%d_%s_%s", e.StepNum, actor.ID, rec.Action)
	if len(rec.CausalEventIDs) > 0 {
		evtID = rec.CausalEventIDs[0]
	}
	eval1, d1 := EvaluateAndLearn(actor, rec.Action, outcome, e.Config.LearningRate, e.StepNum, evtID, e.Config.Ablation)
	e.AttractionDeltas = append(e.AttractionDeltas, d1...)
	e.PsychUpdates = append(e.PsychUpdates, eval1.Updates...)

	// If target responded or experienced a mutual action, target also learns from its own perspective.
	if rec.Execution == "executed" && rec.Response != "" && rec.Response != "none" {
		tEvtID := evtID + "_resp"
		eval2, d2 := EvaluateAndLearn(target, rec.ResponseAct, rec.Response, e.Config.LearningRate, e.StepNum, tEvtID, e.Config.Ablation)
		e.AttractionDeltas = append(e.AttractionDeltas, d2...)
		e.PsychUpdates = append(e.PsychUpdates, eval2.Updates...)
	} else if rec.Execution == "executed" && (rec.Action == ActionStartConversation || rec.Action == ActionContinueConversation || rec.Action == ActionSelfDisclosure) {
		tEvtID := evtID + "_mutual"
		eval2, d2 := EvaluateAndLearn(target, rec.Action, "executed", e.Config.LearningRate*0.6, e.StepNum, tEvtID, e.Config.Ablation)
		e.AttractionDeltas = append(e.AttractionDeltas, d2...)
		e.PsychUpdates = append(e.PsychUpdates, eval2.Updates...)
	}
}

func (e *Engine) recordOscillationAndSaturation(actA, actB ActionType, puA, puB []PsychUpdateRecord) {
	pairs := []struct {
		prev ActionType
		cur  ActionType
	}{
		{e.Agents[0].LastAction, actA},
		{e.Agents[1].LastAction, actB},
	}
	for _, p := range pairs {
		if p.prev == "" {
			continue
		}
		if p.prev == p.cur {
			e.Metrics.RepeatActionCount++
		}
		if p.prev == ActionApproach && p.cur == ActionWithdraw {
			e.Metrics.ApproachWithdrawCount++
		}
		if p.prev == ActionWithdraw && p.cur == ActionApproach {
			e.Metrics.WithdrawApproachCount++
		}
		if p.prev == ActionWithdraw && p.cur == ActionWithdraw {
			e.Metrics.WithdrawWithdrawCount++
		}
		if p.prev == ActionRequestSpace && p.cur == ActionRequestSpace {
			e.Metrics.SpaceSpaceCount++
		}
	}
	if e.Metrics.SelectedActions > 0 {
		e.Metrics.RepeatActionRatio = float64(e.Metrics.RepeatActionCount) / float64(e.Metrics.SelectedActions)
	}
	for _, ag := range e.Agents {
		if ag.Psych.Relation.RomanticAttraction > e.Metrics.MaxRomanticAttraction {
			e.Metrics.MaxRomanticAttraction = ag.Psych.Relation.RomanticAttraction
		}
		if ag.Psych.Relation.SexualAttraction > e.Metrics.MaxSexualAttraction {
			e.Metrics.MaxSexualAttraction = ag.Psych.Relation.SexualAttraction
		}
		if ag.Psych.Relation.RomanticAttraction >= 0.95 {
			e.Metrics.StepsAt095Plus++
		}
		if ag.Psych.Relation.RomanticAttraction >= 1.0-1e-9 {
			e.Metrics.StepsAt10++
		}
		if (ag.Status == StatusDating || ag.Status == StatusPartner) && e.Metrics.RelationshipFirstStep == 0 {
			e.Metrics.RelationshipFirstStep = e.StepNum
		}
	}
	for _, u := range puA {
		if u.Clamped {
			e.Metrics.UpperClampCount++
		}
	}
	for _, u := range puB {
		if u.Clamped {
			e.Metrics.UpperClampCount++
		}
	}
}

func outcomeLabel(rec ActionExecutionRecord) string {
	if rec.Execution == "blocked" {
		return "boundary_blocked"
	}
	if rec.Execution == "conflict_cancelled" {
		return "conflict_cancelled"
	}
	if rec.Response != "" && rec.Response != "none" {
		return rec.Response
	}
	return "executed"
}
