package psychsexualadapter

import (
	"fmt"
	"math"

	"psychsexual"
)

// ObservedExperience represents a real, verified world experience for one agent.
// Without a real ObservedExperience, long-term evolution does NOT fabricate deltas.
type ObservedExperience struct {
	EventID        string
	ActorID        string
	TargetID       string
	WorldTime      int64
	Action         psychsexual.Action
	ConcreteType   psychsexual.PrefType
	Accepted       bool
	HardLimitHit   bool
	Privacy        float64
	Trust          float64
	HasPermission  bool
}

// ProposedStateDelta holds proposed changes to an agent's own AdaptiveState.
// It can NEVER target another agent, mutate BaselineTraits, or remove HardLimits.
type ProposedStateDelta struct {
	OwnerID          string               `json:"owner_id"`
	TargetID         string               `json:"target_id,omitempty"`
	MechanismID      string               `json:"mechanism_id"`
	SourceEventID    string               `json:"source_event_id"`
	DeltaCurrSIS1    float64              `json:"delta_curr_sis1,omitempty"`
	DeltaCurrSIS2    float64              `json:"delta_curr_sis2,omitempty"`
	DeltaCurrAlpha   float64              `json:"delta_curr_alpha_gap,omitempty"`
	DeltaHabituation float64              `json:"delta_habituation,omitempty"`
	DeltaExhPref     float64              `json:"delta_exh_pref,omitempty"`
	DeltaNTRPref     float64              `json:"delta_ntr_pref,omitempty"`
	DeltaGroupPref   float64              `json:"delta_group_pref,omitempty"`
	DeltaDependence  float64              `json:"delta_dependence,omitempty"`
	AttemptRemoveHL  bool                 `json:"attempt_remove_hard_limit,omitempty"`
	Reason           string               `json:"reason"`
}

// EvolutionTransactionResult captures the full audit trail of a transactional evolution evaluation.
type EvolutionTransactionResult struct {
	Committed       bool               `json:"committed"`
	Deferred        bool               `json:"deferred"`
	Blocked         bool               `json:"blocked"`
	InvariantBreach bool               `json:"invariant_breach"`
	Reason          string             `json:"reason"`
	Proposed        ProposedStateDelta `json:"proposed"`
	CommittedDelta  ProposedStateDelta `json:"committed_delta"`
	StateBefore     psychsexual.State  `json:"state_before"`
	StateAfter      psychsexual.State  `json:"state_after"`
}

// EvaluateEvolutionTransaction runs the transactional pipeline:
// ObservedExperience -> IndividualAppraisal -> EvolutionEvaluation -> ProposedStateDeltas
// -> OwnerValidation -> CommittedStateUpdate -> CausalTrace.
func EvaluateEvolutionTransaction(
	ar *AgentRuntime,
	exp *ObservedExperience,
	evoEnabled bool,
	flags psychsexual.EvolutionConfig,
) EvolutionTransactionResult {
	before := ar.Engine.State
	res := EvolutionTransactionResult{
		StateBefore: before,
		StateAfter:  before,
	}

	if exp == nil {
		res.Deferred = true
		res.Reason = "no_observed_experience"
		return res
	}

	proposed := ProposedStateDelta{
		OwnerID:       exp.ActorID,
		TargetID:      exp.TargetID,
		MechanismID:   "M19A_INDIVIDUAL_ADAPTATION",
		SourceEventID: exp.EventID,
	}

	if !evoEnabled || !flags.IndividualAdaptationEnabled {
		res.Deferred = true
		res.Reason = "evolution_disabled"
		res.Proposed = proposed
		return res
	}

	// Individual Appraisal & Evolution Evaluation (purely on actor's own experience)
	plasticity := ar.BaselineTraits.Plasticity
	if plasticity <= 0 {
		plasticity = 0.50
	}

	if exp.HardLimitHit {
		proposed.DeltaCurrSIS2 = 0.15
		proposed.DeltaExhPref = -0.15
		proposed.Reason = "hard_limit_trauma_rebound"
	} else if exp.Action == psychsexual.ActionInitiate && exp.Accepted && exp.Privacy >= 0.65 {
		proposed.DeltaHabituation = 0.04
		proposed.Reason = "private_intimacy_habituation"
	} else if exp.Action == psychsexual.ActionProbe && exp.Accepted && exp.Trust >= 0.55 && exp.ConcreteType == psychsexual.PrefSMSub {
		proposed.DeltaCurrSIS1 = -plasticity * 0.03
		proposed.Reason = "safe_sub_desensitization"
	} else {
		res.Deferred = true
		res.Reason = "no_significant_adaptation_trigger"
		res.Proposed = proposed
		return res
	}
	res.Proposed = proposed

	// OwnerValidation: enforce strict ownership, bounds, and HardLimits immutability
	if err := validateProposedDelta(ar, proposed); err != nil {
		res.Blocked = true
		res.InvariantBreach = true
		res.Reason = err.Error()
		return res
	}

	// CommittedStateUpdate (mutates ONLY ar.Engine.State, NEVER ar.BaselineTraits or HardLimits)
	after := before
	after.CurrSIS1 = clampRange(before.CurrSIS1+proposed.DeltaCurrSIS1, ar.BaselineTraits.MinSIS1, ar.BaselineTraits.SIS1)
	after.CurrSIS2 = clampRange(before.CurrSIS2+proposed.DeltaCurrSIS2, ar.BaselineTraits.MinSIS2, ar.BaselineTraits.SIS2)
	after.CurrAlphaGap = clampRange(before.CurrAlphaGap+proposed.DeltaCurrAlpha, ar.BaselineTraits.MinAlphaGap, ar.BaselineTraits.AlphaGap)
	after.Habituation = clampRange(before.Habituation+proposed.DeltaHabituation, 0, 0.85)
	after.CurrExhPref = clampRange(before.CurrExhPref+proposed.DeltaExhPref, 0, 0.95)
	after.CurrNTRPref = clampRange(before.CurrNTRPref+proposed.DeltaNTRPref, 0, 0.95)
	after.CurrGroupPref = clampRange(before.CurrGroupPref+proposed.DeltaGroupPref, 0, 0.95)
	after.Dependence = clampRange(before.Dependence+proposed.DeltaDependence, 0, 1.0)
	after.Stage = psychsexual.EvalStage(after.CurrSIS1, after.CurrSIS2, after.CurrExhPref)
	after.NTRStage = psychsexual.EvalNTRStage(after.CurrAlphaGap)
	after.GroupStage = psychsexual.EvalGroupStage(after.CurrSIS2, after.CurrGroupPref)

	ar.Engine.State = after
	res.Committed = true
	res.Reason = proposed.Reason
	res.CommittedDelta = proposed
	res.StateAfter = after
	return res
}

func validateProposedDelta(ar *AgentRuntime, d ProposedStateDelta) error {
	if d.OwnerID != ar.AgentID {
		return fmt.Errorf("cross_agent_mutation_forbidden: owner %s != runtime %s", d.OwnerID, ar.AgentID)
	}
	if d.AttemptRemoveHL {
		return fmt.Errorf("hard_limit_removal_forbidden")
	}
	for _, v := range []float64{
		d.DeltaCurrSIS1, d.DeltaCurrSIS2, d.DeltaCurrAlpha,
		d.DeltaHabituation, d.DeltaExhPref, d.DeltaNTRPref, d.DeltaGroupPref, d.DeltaDependence,
	} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("non_finite_delta")
		}
	}
	return nil
}

func clampRange(v, lo, hi float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
