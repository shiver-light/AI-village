package dyadiclab

import "math"

// ExperienceEvaluation captures the causal learning record after an interaction.
type ExperienceEvaluation struct {
	Step             int        `json:"step"`
	AgentID          string     `json:"agent_id"`
	TargetID         string     `json:"target_id"`
	Action           ActionType `json:"action"`
	Outcome          string     `json:"outcome"`
	ExpectedOutcome  float64    `json:"expected_outcome"`
	ActualOutcome    float64    `json:"actual_outcome"`
	PredictionError  float64    `json:"prediction_error"`
	SubjectiveReward float64    `json:"subjective_reward"`
	QOld             float64    `json:"q_old"`
	QNew             float64    `json:"q_new"`
	Delta            StateDelta `json:"state_delta"`
}

// EvaluateAndLearn updates an agent's Q-values, predictions, needs, and target-specific
// relationship states after a real interaction outcome, using prediction-error learning:
// Q_new = Q_old + alpha * (reward - Q_old).
// Personality traits are NEVER mutated by single rejections or successes.
func EvaluateAndLearn(
	agent *Agent,
	action ActionType,
	outcome string,
	alpha float64,
	step int,
) (ExperienceEvaluation, []AttractionDeltaRecord) {
	before := agent.ClonePsychState()
	cat := ActionCategory(action)
	qOld := agent.QValues[cat]

	expected := agent.Psych.Predictions.ExpectedPositiveResponse
	actual := outcomeToScore(outcome)
	predErr := actual - expected

	// Subjective reward depends on both objective outcome and agent's needs/values.
	reward := computeSubjectiveReward(agent, action, outcome, actual)

	// Prediction-error Q-learning update (context/category specific).
	qNew := qOld + alpha*(reward-qOld)
	if qNew < -1.0 {
		qNew = -1.0
	}
	if qNew > 1.0 {
		qNew = 1.0
	}
	agent.QValues[cat] = qNew

	var attrDeltas []AttractionDeltaRecord

	// Update subjective predictions (bounded, gradual, context-appropriate).
	if IsInitiatingSocialOrRomantic(action) || action == ActionInvite || action == ActionProposeRelationship || action == ActionIntimateInteraction {
		if outcome == "accepted" || outcome == "executed" || outcome == "reciprocated" {
			agent.Psych.Predictions.ExpectedPositiveResponse = Clamp01(agent.Psych.Predictions.ExpectedPositiveResponse + 0.12*alpha*math.Max(0, predErr+0.3))
			agent.Psych.Predictions.PerceivedRejectionRisk = Clamp01(agent.Psych.Predictions.PerceivedRejectionRisk - 0.10*alpha)
		} else if outcome == "declined" || outcome == "rejected" || outcome == "boundary_blocked" {
			// Rejection updates prediction for this relational context without erasing all hope or mutating traits.
			agent.Psych.Predictions.ExpectedPositiveResponse = Clamp01(agent.Psych.Predictions.ExpectedPositiveResponse - 0.25*alpha)
			agent.Psych.Predictions.PerceivedRejectionRisk = Clamp01(agent.Psych.Predictions.PerceivedRejectionRisk + 0.30*alpha)
		}
	}

	// Selective psychological state updates (never mutating all variables indiscriminately).
	switch action {
	case ActionApproach:
		if outcome == "executed" {
			agent.Psych.Needs.IntimacyNeed = Clamp01(agent.Psych.Needs.IntimacyNeed - 0.03)
			agent.Psych.Relation.Trust = Clamp01(agent.Psych.Relation.Trust + 0.01)
		}

	case ActionStartConversation, ActionContinueConversation:
		if outcome == "executed" || outcome == "accepted" {
			agent.Psych.Needs.IntimacyNeed = Clamp01(agent.Psych.Needs.IntimacyNeed - 0.08)
			agent.Psych.Needs.SecurityNeed = Clamp01(agent.Psych.Needs.SecurityNeed - 0.04)
			agent.Psych.Relation.Trust = Clamp01(agent.Psych.Relation.Trust + 0.03)
			agent.Psych.Relation.Intimacy = Clamp01(agent.Psych.Relation.Intimacy + 0.03)
			// Note: Mere repeated conversation builds Trust & Intimacy,
			// but does NOT automatically generate RomanticAttraction.
		}

	case ActionSelfDisclosure:
		if outcome == "executed" || outcome == "accepted" {
			agent.Psych.Needs.IntimacyNeed = Clamp01(agent.Psych.Needs.IntimacyNeed - 0.14)
			agent.Psych.Relation.Intimacy = Clamp01(agent.Psych.Relation.Intimacy + 0.08)
			agent.Psych.Relation.Trust = Clamp01(agent.Psych.Relation.Trust + 0.06)
			agent.Psych.Relation.Attachment = Clamp01(agent.Psych.Relation.Attachment + 0.04)
			if agent.Psych.Traits.RomanticDrive > 0.45 && agent.Psych.Relation.RomanticAttraction >= 0.25 {
				if d := ApplyAttractionDelta(agent, "romantic", 0.02, "deep_self_disclosure_bond", step); d != nil {
					attrDeltas = append(attrDeltas, *d)
				}
			}
		}

	case ActionInvite, ActionAcceptInvitation:
		if outcome == "accepted" || outcome == "executed" {
			agent.Psych.Needs.RomanticNeed = Clamp01(agent.Psych.Needs.RomanticNeed - 0.10)
			agent.Psych.Needs.IntimacyNeed = Clamp01(agent.Psych.Needs.IntimacyNeed - 0.10)
			agent.Psych.Relation.Trust = Clamp01(agent.Psych.Relation.Trust + 0.05)
			agent.Psych.Relation.Intimacy = Clamp01(agent.Psych.Relation.Intimacy + 0.05)
			if agent.Psych.Traits.RomanticDrive > 0.45 && agent.Psych.Relation.RomanticAttraction >= 0.25 {
				if d := ApplyAttractionDelta(agent, "romantic", 0.02, "shared_invitation_accepted", step); d != nil {
					attrDeltas = append(attrDeltas, *d)
				}
			}
		} else if outcome == "declined" || outcome == "rejected" {
			agent.Psych.Needs.SecurityNeed = Clamp01(agent.Psych.Needs.SecurityNeed + 0.05)
			if d := ApplyAttractionDelta(agent, "romantic", -0.02, "invitation_declined", step); d != nil {
				attrDeltas = append(attrDeltas, *d)
			}
		}

	case ActionExpressRomanticInterest:
		if outcome == "accepted" || outcome == "reciprocated" {
			agent.Psych.Needs.RomanticNeed = Clamp01(agent.Psych.Needs.RomanticNeed - 0.18)
			agent.Psych.Needs.SecurityNeed = Clamp01(agent.Psych.Needs.SecurityNeed - 0.08)
			agent.Psych.Relation.Intimacy = Clamp01(agent.Psych.Relation.Intimacy + 0.07)
			agent.Psych.Relation.Trust = Clamp01(agent.Psych.Relation.Trust + 0.06)
			agent.Psych.Relation.Attachment = Clamp01(agent.Psych.Relation.Attachment + 0.06)
			if d := ApplyAttractionDelta(agent, "romantic", 0.05, "romantic_interest_reciprocated", step); d != nil {
				attrDeltas = append(attrDeltas, *d)
			}
		} else if outcome == "declined" || outcome == "rejected" {
			agent.Psych.Needs.SecurityNeed = Clamp01(agent.Psych.Needs.SecurityNeed + 0.08)
			agent.Psych.Relation.Attachment = Clamp01(agent.Psych.Relation.Attachment - 0.02)
			if d := ApplyAttractionDelta(agent, "romantic", -0.04, "romantic_interest_declined", step); d != nil {
				attrDeltas = append(attrDeltas, *d)
			}
		}

	case ActionExpressSexualInterest:
		if outcome == "accepted" || outcome == "reciprocated" {
			agent.Psych.Needs.SexualNeed = Clamp01(agent.Psych.Needs.SexualNeed - 0.14)
			agent.Psych.Relation.Trust = Clamp01(agent.Psych.Relation.Trust + 0.03)
			if d := ApplyAttractionDelta(agent, "sexual", 0.05, "sexual_interest_reciprocated", step); d != nil {
				attrDeltas = append(attrDeltas, *d)
			}
		} else if outcome == "declined" || outcome == "rejected" {
			agent.Psych.Needs.SecurityNeed = Clamp01(agent.Psych.Needs.SecurityNeed + 0.06)
			if d := ApplyAttractionDelta(agent, "sexual", -0.05, "sexual_interest_declined", step); d != nil {
				attrDeltas = append(attrDeltas, *d)
			}
		}

	case ActionIntimateInteraction:
		if outcome == "executed" || outcome == "accepted" {
			agent.Psych.Needs.SexualNeed = Clamp01(agent.Psych.Needs.SexualNeed - 0.25)
			agent.Psych.Needs.IntimacyNeed = Clamp01(agent.Psych.Needs.IntimacyNeed - 0.15)
			agent.Psych.Relation.Intimacy = Clamp01(agent.Psych.Relation.Intimacy + 0.08)
			agent.Psych.Relation.Trust = Clamp01(agent.Psych.Relation.Trust + 0.05)
			agent.Psych.Relation.Attachment = Clamp01(agent.Psych.Relation.Attachment + 0.06)
			if d := ApplyAttractionDelta(agent, "sexual", 0.03, "consensual_intimate_interaction", step); d != nil {
				attrDeltas = append(attrDeltas, *d)
			}
		}

	case ActionProposeRelationship, ActionAcceptProposal:
		if outcome == "accepted" || outcome == "executed" {
			agent.Psych.Needs.RomanticNeed = Clamp01(agent.Psych.Needs.RomanticNeed - 0.20)
			agent.Psych.Needs.SecurityNeed = Clamp01(agent.Psych.Needs.SecurityNeed - 0.15)
			agent.Psych.Needs.AutonomyNeed = Clamp01(agent.Psych.Needs.AutonomyNeed + 0.06)
			agent.Psych.Relation.Commitment = Clamp01(agent.Psych.Relation.Commitment + 0.25)
			agent.Psych.Relation.Attachment = Clamp01(agent.Psych.Relation.Attachment + 0.10)
			agent.Psych.Relation.Trust = Clamp01(agent.Psych.Relation.Trust + 0.08)
		} else if outcome == "declined" || outcome == "rejected" {
			agent.Psych.Needs.SecurityNeed = Clamp01(agent.Psych.Needs.SecurityNeed + 0.10)
			agent.Psych.Relation.Commitment = Clamp01(agent.Psych.Relation.Commitment - 0.08)
		}

	case ActionRequestSpace, ActionWithdraw:
		if outcome == "executed" {
			agent.Psych.Needs.AutonomyNeed = Clamp01(agent.Psych.Needs.AutonomyNeed - 0.18)
			agent.Psych.Needs.SecurityNeed = Clamp01(agent.Psych.Needs.SecurityNeed - 0.05)
		}

	case ActionEndRelationship:
		if outcome == "executed" {
			agent.Psych.Needs.AutonomyNeed = Clamp01(agent.Psych.Needs.AutonomyNeed - 0.25)
			agent.Psych.Relation.Commitment = 0.0
			agent.Psych.Relation.Attachment = Clamp01(agent.Psych.Relation.Attachment - 0.20)
		}
	}

	agent.ClampAll()
	after := agent.Psych

	delta := StateDelta{
		RomanticAttraction:       after.Relation.RomanticAttraction - before.Relation.RomanticAttraction,
		SexualAttraction:         after.Relation.SexualAttraction - before.Relation.SexualAttraction,
		Intimacy:                 after.Relation.Intimacy - before.Relation.Intimacy,
		Trust:                    after.Relation.Trust - before.Relation.Trust,
		Attachment:               after.Relation.Attachment - before.Relation.Attachment,
		Commitment:               after.Relation.Commitment - before.Relation.Commitment,
		ExpectedPositiveResponse: after.Predictions.ExpectedPositiveResponse - before.Predictions.ExpectedPositiveResponse,
		PerceivedRejectionRisk:   after.Predictions.PerceivedRejectionRisk - before.Predictions.PerceivedRejectionRisk,
		RomanticNeed:             after.Needs.RomanticNeed - before.Needs.RomanticNeed,
		SexualNeed:               after.Needs.SexualNeed - before.Needs.SexualNeed,
		IntimacyNeed:             after.Needs.IntimacyNeed - before.Needs.IntimacyNeed,
		SecurityNeed:             after.Needs.SecurityNeed - before.Needs.SecurityNeed,
		AutonomyNeed:             after.Needs.AutonomyNeed - before.Needs.AutonomyNeed,
	}

	eval := ExperienceEvaluation{
		Step:             step,
		AgentID:          agent.ID,
		Action:           action,
		Outcome:          outcome,
		ExpectedOutcome:  expected,
		ActualOutcome:    actual,
		PredictionError:  predErr,
		SubjectiveReward: reward,
		QOld:             qOld,
		QNew:             qNew,
		Delta:            delta,
	}
	agent.Memory = append(agent.Memory, MemoryEntry{
		Step:             step,
		Action:           action,
		Outcome:          outcome,
		SubjectiveReward: reward,
		PredictionError:  predErr,
	})
	if len(agent.Memory) > 200 {
		agent.Memory = agent.Memory[len(agent.Memory)-200:]
	}
	return eval, attrDeltas
}

func outcomeToScore(outcome string) float64 {
	switch outcome {
	case "accepted", "reciprocated":
		return 1.0
	case "executed":
		return 0.75
	case "deferred":
		return 0.35
	case "conflict_cancelled":
		return 0.25
	case "declined", "rejected":
		return 0.0
	case "boundary_blocked":
		return 0.0
	default:
		return 0.5
	}
}

func computeSubjectiveReward(agent *Agent, action ActionType, outcome string, actual float64) float64 {
	switch outcome {
	case "accepted", "reciprocated":
		return 0.65 + 0.35*agent.Psych.Relation.RomanticAttraction
	case "executed":
		if action == ActionRequestSpace || action == ActionWithdraw {
			return 0.30 + 0.50*agent.Psych.Needs.AutonomyNeed
		}
		if action == ActionObserve || action == ActionWait || action == ActionDoNothing {
			return 0.15
		}
		return 0.50
	case "declined", "rejected", "boundary_blocked":
		return -0.55 - 0.35*agent.Psych.Traits.AttachmentAnxiety
	default:
		return actual - 0.5
	}
}
