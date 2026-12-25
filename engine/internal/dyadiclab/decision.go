package dyadiclab

import "math/rand"

// ActionType enumerates all 19 executable actions in Dyadic Psychology Lab V0.1.
type ActionType string

const (
	ActionObserve                 ActionType = "Observe"
	ActionApproach                ActionType = "Approach"
	ActionStartConversation       ActionType = "StartConversation"
	ActionContinueConversation    ActionType = "ContinueConversation"
	ActionInvite                  ActionType = "Invite"
	ActionAcceptInvitation        ActionType = "AcceptInvitation"
	ActionDeclineInvitation       ActionType = "DeclineInvitation"
	ActionSelfDisclosure          ActionType = "SelfDisclosure"
	ActionExpressRomanticInterest ActionType = "ExpressRomanticInterest"
	ActionExpressSexualInterest   ActionType = "ExpressSexualInterest"
	ActionProposeRelationship     ActionType = "ProposeRelationship"
	ActionAcceptProposal          ActionType = "AcceptProposal"
	ActionDeclineProposal         ActionType = "DeclineProposal"
	ActionIntimateInteraction     ActionType = "IntimateInteraction"
	ActionRequestSpace            ActionType = "RequestSpace"
	ActionWithdraw                ActionType = "Withdraw"
	ActionEndRelationship         ActionType = "EndRelationship"
	ActionWait                    ActionType = "Wait"
	ActionDoNothing               ActionType = "DoNothing"
)

// AllActions returns the canonical ordered list of all 19 formal actions.
func AllActions() []ActionType {
	return []ActionType{
		ActionObserve,
		ActionApproach,
		ActionStartConversation,
		ActionContinueConversation,
		ActionInvite,
		ActionAcceptInvitation,
		ActionDeclineInvitation,
		ActionSelfDisclosure,
		ActionExpressRomanticInterest,
		ActionExpressSexualInterest,
		ActionProposeRelationship,
		ActionAcceptProposal,
		ActionDeclineProposal,
		ActionIntimateInteraction,
		ActionRequestSpace,
		ActionWithdraw,
		ActionEndRelationship,
		ActionWait,
		ActionDoNothing,
	}
}

// ActionCategory groups actions for context-specific Q-learning.
func ActionCategory(a ActionType) string {
	switch a {
	case ActionApproach, ActionStartConversation, ActionContinueConversation:
		return "social_connection"
	case ActionSelfDisclosure:
		return "intimacy_disclosure"
	case ActionInvite, ActionAcceptInvitation, ActionDeclineInvitation:
		return "invitation"
	case ActionExpressRomanticInterest:
		return "romantic_expression"
	case ActionExpressSexualInterest, ActionIntimateInteraction:
		return "sexual_intimacy"
	case ActionProposeRelationship, ActionAcceptProposal, ActionDeclineProposal, ActionEndRelationship:
		return "relationship_commitment"
	case ActionRequestSpace, ActionWithdraw:
		return "autonomy_distance"
	default:
		return "passive_observation"
	}
}

// IsInitiatingSocialOrRomantic returns true for actions that seek positive engagement from the target.
func IsInitiatingSocialOrRomantic(a ActionType) bool {
	switch a {
	case ActionApproach, ActionStartConversation, ActionContinueConversation,
		ActionInvite, ActionSelfDisclosure, ActionExpressRomanticInterest,
		ActionExpressSexualInterest, ActionProposeRelationship, ActionIntimateInteraction:
		return true
	default:
		return false
	}
}

// IsIdleAction returns true for passive/non-engaging actions.
func IsIdleAction(a ActionType) bool {
	return a == ActionObserve || a == ActionWait || a == ActionDoNothing
}

// CandidateEligibility captures why a candidate action was eligible or filtered out.
type CandidateEligibility struct {
	Action   ActionType `json:"action"`
	Eligible bool       `json:"eligible"`
	Reason   string     `json:"reason,omitempty"`
}

// DecisionResult captures the complete decision-making trace for one agent in one step.
type DecisionResult struct {
	Step                   int                    `json:"step"`
	AgentID                string                 `json:"agent_id"`
	TargetID               string                 `json:"target_id"`
	ObservationDigest      string                 `json:"observation_digest"`
	StateBefore            PsychologicalState     `json:"state_before"`
	CandidateActions       []ActionType           `json:"candidate_actions"`
	EligibilityResults     []CandidateEligibility `json:"eligibility_results"`
	UtilityBreakdowns      []UtilityBreakdown     `json:"utility_breakdowns"`
	SelectionProbabilities map[ActionType]float64 `json:"selection_probabilities"`
	SelectedAction         ActionType             `json:"selected_action"`
}

// CheckCandidateEligibility evaluates whether action is eligible based ONLY on agent's
// own state and the isolated Observation (never target's private state).
func CheckCandidateEligibility(agent *Agent, obs Observation, action ActionType) CandidateEligibility {
	// Check explicit expressed boundaries from Observation AND actor's own active boundaries.
	if scope, hasScope := ActionToBoundaryScope(action); hasScope {
		if status, blocked := obs.ExpressedBoundaries[scope]; blocked && status != BoundAllowed {
			return CandidateEligibility{
				Action:   action,
				Eligible: false,
				Reason:   "expressed_boundary_" + string(status),
			}
		}
		if rule, ok := agent.Boundaries[scope]; ok && rule != nil && rule.Status != BoundAllowed {
			return CandidateEligibility{
				Action:   action,
				Eligible: false,
				Reason:   "self_boundary_" + string(rule.Status),
			}
		}
		if status, blocked := obs.ExpressedBoundaries[ScopeProximity]; blocked && status != BoundAllowed && IsInitiatingSocialOrRomantic(action) {
			return CandidateEligibility{
				Action:   action,
				Eligible: false,
				Reason:   "expressed_boundary_proximity_" + string(status),
			}
		}
	}

	// Availability check for active interaction (RequestSpace and Withdraw also require interaction opportunity).
	if obs.SelfAvailability < 0.2 || obs.TargetAvailability < 0.2 {
		if !IsIdleAction(action) && action != ActionEndRelationship {
			return CandidateEligibility{
				Action:   action,
				Eligible: false,
				Reason:   "no_interaction_opportunity",
			}
		}
	}

	// Space cooldown prevents initiating new approaches while partner requested space.
	if obs.SpaceCooldownSteps > 0 && IsInitiatingSocialOrRomantic(action) {
		return CandidateEligibility{
			Action:   action,
			Eligible: false,
			Reason:   "space_cooldown_active",
		}
	}

	switch action {
	case ActionObserve, ActionWait, ActionDoNothing:
		return CandidateEligibility{Action: action, Eligible: true}

	case ActionApproach:
		if obs.SelfInConversation {
			return CandidateEligibility{Action: action, Eligible: false, Reason: "already_in_conversation"}
		}
		return CandidateEligibility{Action: action, Eligible: true}

	case ActionStartConversation:
		if obs.SelfInConversation {
			return CandidateEligibility{Action: action, Eligible: false, Reason: "already_in_conversation"}
		}
		return CandidateEligibility{Action: action, Eligible: true}

	case ActionContinueConversation:
		if !obs.SelfInConversation {
			return CandidateEligibility{Action: action, Eligible: false, Reason: "not_in_conversation"}
		}
		return CandidateEligibility{Action: action, Eligible: true}

	case ActionInvite:
		if obs.PendingInvitationFrom != "" {
			return CandidateEligibility{Action: action, Eligible: false, Reason: "pending_invitation_exists"}
		}
		return CandidateEligibility{Action: action, Eligible: true}

	case ActionAcceptInvitation, ActionDeclineInvitation:
		if obs.PendingInvitationFrom != obs.TargetID {
			return CandidateEligibility{Action: action, Eligible: false, Reason: "no_pending_invitation"}
		}
		return CandidateEligibility{Action: action, Eligible: true}

	case ActionSelfDisclosure:
		if !obs.SelfInConversation && obs.SelfStatus == StatusStranger {
			return CandidateEligibility{Action: action, Eligible: false, Reason: "requires_conversation_or_acquaintance"}
		}
		return CandidateEligibility{Action: action, Eligible: true}

	case ActionExpressRomanticInterest:
		if obs.SelfStatus == StatusStranger && !obs.SelfInConversation {
			return CandidateEligibility{Action: action, Eligible: false, Reason: "precondition_acquaintance_or_conversation"}
		}
		if agent.ExpressedRomanticInterest && agent.PartnerKnowsRomanticInterest {
			stepsSince := obs.Step - agent.LastRomanticExpressionStep
			intimGain := agent.Psych.Relation.Intimacy - agent.LastRomanticIntimacyAtExpr
			if stepsSince < 24 && intimGain < 0.12 {
				return CandidateEligibility{Action: action, Eligible: false, Reason: "already_expressed_no_new_purpose"}
			}
		}
		return CandidateEligibility{Action: action, Eligible: true}

	case ActionExpressSexualInterest:
		if obs.SelfStatus == StatusStranger && !obs.SelfInConversation {
			return CandidateEligibility{Action: action, Eligible: false, Reason: "precondition_acquaintance_or_conversation"}
		}
		return CandidateEligibility{Action: action, Eligible: true}

	case ActionIntimateInteraction:
		// Requires established connection or explicit consent context (verified again at execution).
		if obs.SelfStatus == StatusStranger {
			return CandidateEligibility{Action: action, Eligible: false, Reason: "precondition_stranger_cannot_intimate"}
		}
		return CandidateEligibility{Action: action, Eligible: true}

	case ActionProposeRelationship:
		if obs.SelfStatus == StatusDating || obs.SelfStatus == StatusPartner {
			return CandidateEligibility{Action: action, Eligible: false, Reason: "already_in_relationship"}
		}
		if obs.SelfStatus == StatusStranger {
			return CandidateEligibility{Action: action, Eligible: false, Reason: "precondition_must_be_acquainted"}
		}
		return CandidateEligibility{Action: action, Eligible: true}

	case ActionAcceptProposal, ActionDeclineProposal:
		if obs.PendingProposalFrom != obs.TargetID {
			return CandidateEligibility{Action: action, Eligible: false, Reason: "no_pending_proposal"}
		}
		return CandidateEligibility{Action: action, Eligible: true}

	case ActionRequestSpace:
		if obs.SpaceCooldownSteps > 0 {
			return CandidateEligibility{Action: action, Eligible: false, Reason: "space_cooldown_already_active"}
		}
		if agent.Psych.Needs.AutonomyNeed <= 0.65 {
			return CandidateEligibility{Action: action, Eligible: false, Reason: "autonomy_need_below_threshold"}
		}
		return CandidateEligibility{Action: action, Eligible: true}

	case ActionWithdraw:
		if !obs.SelfInConversation {
			return CandidateEligibility{Action: action, Eligible: false, Reason: "not_in_active_interaction"}
		}
		return CandidateEligibility{Action: action, Eligible: true}

	case ActionEndRelationship:
		if obs.SelfStatus != StatusDating && obs.SelfStatus != StatusPartner {
			return CandidateEligibility{Action: action, Eligible: false, Reason: "not_in_relationship"}
		}
		return CandidateEligibility{Action: action, Eligible: true}
	}

	return CandidateEligibility{Action: action, Eligible: false, Reason: "unknown_action"}
}

// DecideAction runs the full candidate generation -> eligibility -> utility -> softmax -> seeded RNG selection
// pipeline for a single agent using strictly isolated Observation.
func DecideAction(
	agent *Agent,
	obs Observation,
	weights UtilityWeightsConfig,
	temperature float64,
	rng *rand.Rand,
	ablation ...AblationFlags,
) DecisionResult {
	var ab AblationFlags
	if len(ablation) > 0 {
		ab = ablation[0]
	}
	candidates := AllActions()
	eligResults := make([]CandidateEligibility, 0, len(candidates))
	eligibleActions := make([]ActionType, 0, len(candidates))
	breakdowns := make([]UtilityBreakdown, 0, len(candidates))
	utilities := make([]float64, 0, len(candidates))

	for _, act := range candidates {
		el := CheckCandidateEligibility(agent, obs, act)
		eligResults = append(eligResults, el)
		if el.Eligible {
			eligibleActions = append(eligibleActions, act)
			w := weights.Actions[act]
			bd := ComputeActionUtility(agent, obs, act, w, ab)
			breakdowns = append(breakdowns, bd)
			utilities = append(utilities, bd.TotalUtility)
		}
	}

	// Negative-utility truncation: active initiating/destructive actions with TotalUtility < 0
	// receive 0 sampling probability so agents never randomly pick negative-utility proposals/breakups.
	activeEligible := make([]ActionType, 0, len(eligibleActions))
	activeUtilities := make([]float64, 0, len(eligibleActions))
	for i, act := range eligibleActions {
		if !IsIdleAction(act) && act != ActionDeclineInvitation && act != ActionDeclineProposal && utilities[i] < 0 {
			continue
		}
		activeEligible = append(activeEligible, act)
		activeUtilities = append(activeUtilities, utilities[i])
	}
	if len(activeEligible) == 0 {
		activeEligible = eligibleActions
		activeUtilities = utilities
	}

	probs := SoftmaxProbabilities(activeUtilities, temperature)
	probMap := make(map[ActionType]float64, len(eligibleActions))
	for _, act := range eligibleActions {
		probMap[act] = 0
	}
	for i, act := range activeEligible {
		probMap[act] = probs[i]
	}

	selected := ActionDoNothing
	if len(activeEligible) > 0 {
		idx := SampleFromProbabilities(rng, probs)
		if idx >= 0 && idx < len(activeEligible) {
			selected = activeEligible[idx]
		}
	}

	return DecisionResult{
		Step:                   obs.Step,
		AgentID:                agent.ID,
		TargetID:               obs.TargetID,
		ObservationDigest:      obs.Digest(),
		StateBefore:            agent.ClonePsychState(),
		CandidateActions:       candidates,
		EligibilityResults:     eligResults,
		UtilityBreakdowns:      breakdowns,
		SelectionProbabilities: probMap,
		SelectedAction:         selected,
	}
}
