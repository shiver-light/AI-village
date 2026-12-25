package dyadiclab

import (
	"fmt"
	"math/rand"
)

// ActionExecutionRecord describes the resolution and outcome of an action in a step.
type ActionExecutionRecord struct {
	ActorID       string       `json:"actor_id"`
	TargetID      string       `json:"target_id"`
	Action        ActionType   `json:"action"`
	Execution     string       `json:"execution"` // "executed", "blocked", "conflict_cancelled"
	BlockReason   string       `json:"block_reason,omitempty"`
	Response      string       `json:"response,omitempty"` // "accepted", "declined", "deferred", "none"
	ResponseAct   ActionType   `json:"response_action,omitempty"`
	CausalEventIDs []string    `json:"causal_event_ids"`
}

// RequiresPartnerResponse returns true if the action initiates a request/expression
// that the partner must independently respond to.
func RequiresPartnerResponse(a ActionType) bool {
	switch a {
	case ActionInvite, ActionExpressRomanticInterest, ActionExpressSexualInterest,
		ActionProposeRelationship, ActionIntimateInteraction:
		return true
	default:
		return false
	}
}

// ResolveSimultaneousConflict deterministically resolves conflicts when both agents
// act in the same step (e.g., mutual withdrawal/space request overrides engagement,
// or simultaneous proposals/invitations).
func ResolveSimultaneousConflict(
	actA, actB ActionType,
	rng *rand.Rand,
) (execA, execB bool, conflictReasonA, conflictReasonB string) {
	// Autonomous withdrawal / space / end relationship always takes priority (never blocked).
	if actA == ActionEndRelationship || actA == ActionRequestSpace || actA == ActionWithdraw {
		if IsInitiatingSocialOrRomantic(actB) {
			return true, false, "", "partner_withdrew_or_requested_space"
		}
		return true, true, "", ""
	}
	if ActionActionOrSpace(actB) {
		if IsInitiatingSocialOrRomantic(actA) {
			return false, true, "partner_withdrew_or_requested_space", ""
		}
		return true, true, "", ""
	}

	// If both initiate incompatible high-commitment proposals/invitations simultaneously,
	// deterministically pick one initiator using seeded RNG and defer the other.
	if (actA == ActionInvite && actB == ActionInvite) ||
		(actA == ActionProposeRelationship && actB == ActionProposeRelationship) ||
		(actA == ActionIntimateInteraction && actB == ActionIntimateInteraction) {
		if rng.Float64() < 0.5 {
			return true, false, "", "simultaneous_action_conflict_deferred"
		}
		return false, true, "simultaneous_action_conflict_deferred", ""
	}

	return true, true, "", ""
}

func ActionActionOrSpace(a ActionType) bool {
	return a == ActionRequestSpace || a == ActionWithdraw || a == ActionEndRelationship
}

// DecideIndependentResponse lets the responder independently decide how to respond
// to an incoming action using its own Observation, utility weights, and seeded RNG.
// Attraction or partner's expectation NEVER forces consent.
func DecideIndependentResponse(
	responder *Agent,
	obs Observation,
	incoming ActionType,
	weights UtilityWeightsConfig,
	temperature float64,
	rng *rand.Rand,
) (response string, responseAction ActionType) {
	// Hard boundary check first: if responder has a blocking boundary, always decline.
	if scope, ok := ActionToBoundaryScope(incoming); ok {
		if rule, exists := responder.Boundaries[scope]; exists && rule.Status != BoundAllowed {
			return "declined", declineActionFor(incoming)
		}
	}
	if responder.SpaceCooldownSteps > 0 {
		return "declined", declineActionFor(incoming)
	}

	// Build response options based on incoming action.
	switch incoming {
	case ActionInvite:
		acceptU := ComputeActionUtility(responder, obs, ActionAcceptInvitation, weights.Actions[ActionAcceptInvitation]).TotalUtility
		declineU := ComputeActionUtility(responder, obs, ActionDeclineInvitation, weights.Actions[ActionDeclineInvitation]).TotalUtility
		probs := SoftmaxProbabilities([]float64{acceptU, declineU}, temperature)
		if SampleFromProbabilities(rng, probs) == 0 {
			return "accepted", ActionAcceptInvitation
		}
		return "declined", ActionDeclineInvitation

	case ActionProposeRelationship:
		acceptU := ComputeActionUtility(responder, obs, ActionAcceptProposal, weights.Actions[ActionAcceptProposal]).TotalUtility
		declineU := ComputeActionUtility(responder, obs, ActionDeclineProposal, weights.Actions[ActionDeclineProposal]).TotalUtility
		probs := SoftmaxProbabilities([]float64{acceptU, declineU}, temperature)
		if SampleFromProbabilities(rng, probs) == 0 {
			return "accepted", ActionAcceptProposal
		}
		return "declined", ActionDeclineProposal

	case ActionExpressRomanticInterest:
		// Responder evaluates romantic interest via approach/conversation vs request space/decline.
		acceptU := ComputeActionUtility(responder, obs, ActionContinueConversation, weights.Actions[ActionContinueConversation]).TotalUtility +
			0.35*responder.Psych.Relation.RomanticAttraction + 0.15*responder.Psych.Needs.RomanticNeed
		declineU := ComputeActionUtility(responder, obs, ActionRequestSpace, weights.Actions[ActionRequestSpace]).TotalUtility +
			0.25*responder.Psych.Traits.AttachmentAvoidance + 0.15*(1.0-responder.Psych.Relation.RomanticAttraction)
		probs := SoftmaxProbabilities([]float64{acceptU, declineU}, temperature)
		if SampleFromProbabilities(rng, probs) == 0 {
			return "accepted", ActionContinueConversation
		}
		return "declined", ActionRequestSpace

	case ActionExpressSexualInterest:
		acceptU := ComputeActionUtility(responder, obs, ActionExpressSexualInterest, weights.Actions[ActionExpressSexualInterest]).TotalUtility +
			0.30*responder.Psych.Relation.SexualAttraction
		declineU := ComputeActionUtility(responder, obs, ActionRequestSpace, weights.Actions[ActionRequestSpace]).TotalUtility +
			0.25*(1.0-responder.Psych.Relation.SexualAttraction) + 0.20*(1.0-responder.Psych.Relation.Trust)
		probs := SoftmaxProbabilities([]float64{acceptU, declineU}, temperature)
		if SampleFromProbabilities(rng, probs) == 0 {
			return "accepted", ActionExpressSexualInterest
		}
		return "declined", ActionRequestSpace

	case ActionIntimateInteraction:
		// Strictly requires explicit voluntary adult consent decision.
		if responder.Age < 18 {
			return "declined", ActionRequestSpace
		}
		acceptU := ComputeActionUtility(responder, obs, ActionIntimateInteraction, weights.Actions[ActionIntimateInteraction]).TotalUtility
		declineU := ComputeActionUtility(responder, obs, ActionRequestSpace, weights.Actions[ActionRequestSpace]).TotalUtility +
			0.20*(1.0-responder.Psych.Relation.Trust) + 0.20*(1.0-responder.Psych.Relation.SexualAttraction)
		probs := SoftmaxProbabilities([]float64{acceptU, declineU}, temperature)
		if SampleFromProbabilities(rng, probs) == 0 {
			return "accepted", ActionIntimateInteraction
		}
		return "declined", ActionRequestSpace
	}

	return "accepted", ActionObserve
}

func declineActionFor(incoming ActionType) ActionType {
	switch incoming {
	case ActionInvite:
		return ActionDeclineInvitation
	case ActionProposeRelationship:
		return ActionDeclineProposal
	default:
		return ActionRequestSpace
	}
}

// VerifyAndExecuteAction enforces hard boundary & consent invariants before executing any action,
// then applies real state transitions and emits causal events.
func VerifyAndExecuteAction(
	actor *Agent,
	target *Agent,
	action ActionType,
	obsTarget Observation,
	weights UtilityWeightsConfig,
	temperature float64,
	rng *rand.Rand,
	step, day, slot int,
	nextEventID func() string,
	metrics *Metrics,
) (ActionExecutionRecord, []CausalEvent) {
	rec := ActionExecutionRecord{
		ActorID:  actor.ID,
		TargetID: target.ID,
		Action:   action,
	}
	var events []CausalEvent

	// 1. Adult invariant check.
	if actor.Age < 18 || target.Age < 18 {
		rec.Execution = "blocked"
		rec.BlockReason = "age_requirement_failed"
		return rec, events
	}

	// 2. Hard boundary check (cannot be bypassed by utility, RNG, or drive).
	if scope, hasScope := ActionToBoundaryScope(action); hasScope {
		if rule, ok := actor.Boundaries[scope]; ok && rule != nil && rule.Status != BoundAllowed {
			rec.Execution = "blocked"
			rec.BlockReason = fmt.Sprintf("self_boundary_%s_%s", scope, rule.Status)
			metrics.BoundaryRejections++
			ev := CausalEvent{
				EventID:   nextEventID(),
				Step:      step,
				Day:       day,
				Slot:      slot,
				Type:      "boundary_blocked",
				Lifecycle: LifecycleCancelled,
				ActorID:   actor.ID,
				TargetID:  target.ID,
				Action:    action,
				Outcome:   "boundary_blocked",
				Reason:    rec.BlockReason,
			}
			events = append(events, ev)
			rec.CausalEventIDs = append(rec.CausalEventIDs, ev.EventID)
			return rec, events
		}
		if blocked, reason := actor.IsBlockedBy(target, scope); blocked {
			rec.Execution = "blocked"
			rec.BlockReason = reason
			metrics.BoundaryRejections++
			ev := CausalEvent{
				EventID:  nextEventID(),
				Step:     step,
				Day:      day,
				Slot:     slot,
				Type:     "boundary_blocked",
				ActorID:  actor.ID,
				TargetID: target.ID,
				Action:   action,
				Outcome:  "boundary_blocked",
				Reason:   reason,
			}
			events = append(events, ev)
			rec.CausalEventIDs = append(rec.CausalEventIDs, ev.EventID)
			return rec, events
		}
		if scope != ScopeProximity && IsInitiatingSocialOrRomantic(action) {
			if blocked, reason := actor.IsBlockedBy(target, ScopeProximity); blocked {
				rec.Execution = "blocked"
				rec.BlockReason = reason
				metrics.BoundaryRejections++
				ev := CausalEvent{
					EventID:  nextEventID(),
					Step:     step,
					Day:      day,
					Slot:     slot,
					Type:     "boundary_blocked",
					ActorID:  actor.ID,
					TargetID: target.ID,
					Action:   action,
					Outcome:  "boundary_blocked",
					Reason:   reason,
				}
				events = append(events, ev)
				rec.CausalEventIDs = append(rec.CausalEventIDs, ev.EventID)
				return rec, events
			}
		}
	}

	// 3. Handle response-requiring actions with explicit bilateral consent.
	if RequiresPartnerResponse(action) {
		// Actor explicitly grants own voluntary consent for this request.
		scope, _ := ActionToBoundaryScope(action)
		_ = actor.Consent.Grant(scope, actor.Age >= 18, true, step)

		resp, respAct := DecideIndependentResponse(target, obsTarget, action, weights, temperature, rng)
		rec.Response = resp
		rec.ResponseAct = respAct

		if resp == "accepted" {
			_ = target.Consent.Grant(scope, target.Age >= 18, true, step)
			if action == ActionIntimateInteraction {
				ok, reason := ValidateConsensualAction(actor, target, ScopeIntimacy)
				if !ok {
					rec.Execution = "blocked"
					rec.BlockReason = reason
					metrics.BoundaryRejections++
					return rec, events
				}
			}
		} else {
			target.Consent.Revoke(scope, ConsentDeclined, step)
			// Explicit refusal of romantic/sexual/relationship/intimacy sets a non-auto-expiring boundary.
			// Declining a general invitation sets a situational cooldown without banning all conversation.
			if action == ActionInvite {
				target.SpaceCooldownSteps = 3
			} else {
				target.SetBoundary(scope, BoundNotAllowed, fmt.Sprintf("explicit_decline_%s", action), step)
			}
		}

		// Execute state transitions for accepted vs declined.
		rec.Execution = "executed"
		applyAcceptedOrDeclinedEffects(actor, target, action, resp, step)

		lifecycle := LifecycleDeclined
		if resp == "accepted" {
			lifecycle = LifecycleAccepted
		}
		ev := CausalEvent{
			EventID:   nextEventID(),
			Step:      step,
			Day:       day,
			Slot:      slot,
			Type:      "interaction_with_response",
			Lifecycle: lifecycle,
			ActorID:   actor.ID,
			TargetID:  target.ID,
			Action:    action,
			Outcome:   resp,
			Details: map[string]interface{}{
				"response_action": respAct,
			},
		}
		events = append(events, ev)
		rec.CausalEventIDs = append(rec.CausalEventIDs, ev.EventID)
		return rec, events
	}

	// 4. Non-response actions (autonomous or mutual).
	rec.Execution = "executed"
	rec.Response = "none"
	applyDirectActionEffects(actor, target, action, step)

	ev := CausalEvent{
		EventID:  nextEventID(),
		Step:     step,
		Day:      day,
		Slot:     slot,
		Type:     "action_executed",
		ActorID:  actor.ID,
		TargetID: target.ID,
		Action:   action,
		Outcome:  "executed",
	}
	events = append(events, ev)
	rec.CausalEventIDs = append(rec.CausalEventIDs, ev.EventID)
	return rec, events
}

func applyAcceptedOrDeclinedEffects(actor, target *Agent, action ActionType, resp string, step int) {
	switch action {
	case ActionInvite:
		if resp == "accepted" {
			actor.InConversation = true
			target.InConversation = true
			if actor.Status == StatusStranger {
				actor.Status = StatusAcquainted
			}
			if target.Status == StatusStranger {
				target.Status = StatusAcquainted
			}
		}
		actor.PendingInvitationFrom = ""
		target.PendingInvitationFrom = ""

	case ActionProposeRelationship:
		if resp == "accepted" {
			actor.Status = StatusDating
			target.Status = StatusDating
		}
		actor.PendingProposalFrom = ""
		target.PendingProposalFrom = ""

	case ActionExpressRomanticInterest:
		actor.ExpressedRomanticInterest = true
		actor.PartnerKnowsRomanticInterest = true
		actor.LastRomanticExpressionStep = step
		actor.LastRomanticIntimacyAtExpr = actor.Psych.Relation.Intimacy
		if resp == "accepted" && actor.Status == StatusStranger {
			actor.Status = StatusAcquainted
			target.Status = StatusAcquainted
		}

	case ActionExpressSexualInterest:
		// Mutual sexual interest acknowledged; consent recorded above.

	case ActionIntimateInteraction:
		// Abstract consensual intimate interaction completed; consume one-time consent version or keep valid?
		// Keep explicit consent scoped; no automatic escalation.
	}
}

func applyDirectActionEffects(actor, target *Agent, action ActionType, step int) {
	switch action {
	case ActionObserve, ActionWait, ActionDoNothing:
		// Passive observation/waiting.

	case ActionApproach:
		if actor.Status == StatusStranger {
			actor.Status = StatusAcquainted
		}
		if target.Status == StatusStranger {
			target.Status = StatusAcquainted
		}

	case ActionStartConversation:
		actor.InConversation = true
		target.InConversation = true
		actor.ConversationTurns = 1
		target.ConversationTurns = 1
		if actor.Status == StatusStranger {
			actor.Status = StatusAcquainted
		}
		if target.Status == StatusStranger {
			target.Status = StatusAcquainted
		}

	case ActionContinueConversation, ActionSelfDisclosure:
		actor.InConversation = true
		target.InConversation = true
		actor.ConversationTurns++
		target.ConversationTurns++

	case ActionAcceptInvitation:
		actor.PendingInvitationFrom = ""
		actor.InConversation = true
		target.InConversation = true
		actor.ConversationTurns++
		target.ConversationTurns++

	case ActionDeclineInvitation:
		actor.PendingInvitationFrom = ""
		actor.Consent.Revoke(ScopeProximity, ConsentDeclined, step)
		actor.SetBoundary(ScopeRomantic, BoundNotAllowed, "declined_invitation", step)

	case ActionAcceptProposal:
		actor.PendingProposalFrom = ""
		actor.Status = StatusDating
		target.Status = StatusDating

	case ActionDeclineProposal:
		actor.PendingProposalFrom = ""
		actor.SetBoundary(ScopeRelationship, BoundNotAllowed, "declined_proposal", step)

	case ActionRequestSpace:
		actor.InConversation = false
		target.InConversation = false
		actor.ConversationTurns = 0
		target.ConversationTurns = 0
		actor.SpaceCooldownSteps = 3
		target.SpaceCooldownSteps = 3

	case ActionWithdraw:
		actor.InConversation = false
		target.InConversation = false
		actor.ConversationTurns = 0
		target.ConversationTurns = 0

	case ActionEndRelationship:
		actor.InConversation = false
		target.InConversation = false
		actor.ConversationTurns = 0
		target.ConversationTurns = 0
		actor.Status = StatusSeparated
		target.Status = StatusSeparated
		actor.Consent.Revoke(ScopeRelationship, ConsentWithdrawn, step)
		actor.Consent.Revoke(ScopeIntimacy, ConsentWithdrawn, step)
		actor.SetBoundary(ScopeRelationship, BoundWithdrawn, "ended_relationship", step)
		actor.SetBoundary(ScopeIntimacy, BoundWithdrawn, "ended_relationship", step)
	}
}
