package dyadiclab

import "math"

// ExperienceEvaluation captures the causal learning record after an interaction.
type ExperienceEvaluation struct {
	Step             int                 `json:"step"`
	CausalEventID    string              `json:"causal_event_id"`
	AgentID          string              `json:"agent_id"`
	TargetID         string              `json:"target_id"`
	Action           ActionType          `json:"action"`
	Outcome          string              `json:"outcome"`
	ExpectedOutcome  float64             `json:"expected_outcome"`
	ActualOutcome    float64             `json:"actual_outcome"`
	PredictionError  float64             `json:"prediction_error"`
	SubjectiveReward float64             `json:"subjective_reward"`
	QOld             float64             `json:"q_old"`
	QNew             float64             `json:"q_new"`
	Delta            StateDelta          `json:"state_delta"`
	Updates          []PsychUpdateRecord `json:"updates,omitempty"`
}

func ApproachTargetUpward(current, target, rate, dt float64) float64 {
	if current >= target {
		return Clamp01(current)
	}
	return EquilibriumStep(current, target, rate, dt)
}

func clampExp(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	if v < -0.35 {
		return -0.35
	}
	if v > 0.35 {
		return 0.35
	}
	return v
}

// EvaluateAndLearn updates an agent's Q-values, predictions, needs, and target-specific
// relationship states after a real interaction outcome, strictly idempotent per causalEventID.
// Personality traits are NEVER mutated by single rejections or successes.
func EvaluateAndLearn(
	agent *Agent,
	action ActionType,
	outcome string,
	alpha float64,
	step int,
	causalEventID string,
	ablation AblationFlags,
) (ExperienceEvaluation, []AttractionDeltaRecord) {
	if causalEventID != "" {
		if agent.ConsumedEventIDs == nil {
			agent.ConsumedEventIDs = make(map[string]bool)
		}
		if agent.ConsumedEventIDs[causalEventID] {
			return ExperienceEvaluation{
				Step:          step,
				CausalEventID: causalEventID,
				AgentID:       agent.ID,
				Action:        action,
				Outcome:       "duplicate_event_ignored",
			}, nil
		}
		agent.ConsumedEventIDs[causalEventID] = true
	}

	before := agent.ClonePsychState()
	cat := ActionCategory(action)
	qOld := agent.QValues[cat]

	expected := agent.Psych.Predictions.ExpectedPositiveResponse
	actual := outcomeToScore(outcome)
	predErr := actual - expected
	reward := computeSubjectiveReward(agent, action, outcome, actual)

	qNew := qOld
	if !ablation.DisableLearning {
		qNew = qOld + alpha*(reward-qOld)
		if qNew < -1.0 {
			qNew = -1.0
		}
		if qNew > 1.0 {
			qNew = 1.0
		}
		agent.QValues[cat] = qNew

		if IsInitiatingSocialOrRomantic(action) || action == ActionInvite || action == ActionProposeRelationship || action == ActionIntimateInteraction {
			if outcome == "accepted" || outcome == "executed" || outcome == "reciprocated" {
				agent.Psych.Predictions.ExpectedPositiveResponse = Clamp01(agent.Psych.Predictions.ExpectedPositiveResponse + 0.12*alpha*math.Max(0, predErr+0.2))
				agent.Psych.Predictions.PerceivedRejectionRisk = Clamp01(agent.Psych.Predictions.PerceivedRejectionRisk - 0.10*alpha)
			} else if outcome == "declined" || outcome == "rejected" || outcome == "boundary_blocked" {
				agent.Psych.Predictions.ExpectedPositiveResponse = Clamp01(agent.Psych.Predictions.ExpectedPositiveResponse - 0.25*alpha)
				agent.Psych.Predictions.PerceivedRejectionRisk = Clamp01(agent.Psych.Predictions.PerceivedRejectionRisk + 0.30*alpha)
			}
		}
	}

	// State Transition Matrix: each action updates only its causally justified dimensions.
	// Trust and Intimacy approach bounded situational targets rather than saturating at 1.0.
	switch action {
	case ActionApproach:
		if outcome == "executed" {
			if !ablation.DisableNeedFeedback {
				agent.Psych.Needs.IntimacyNeed = Clamp01(agent.Psych.Needs.IntimacyNeed - 0.02)
			}
			agent.SocialExperience = clampExp(agent.SocialExperience + 0.01)
		}

	case ActionStartConversation, ActionContinueConversation:
		if outcome == "executed" || outcome == "accepted" {
			if !ablation.DisableNeedFeedback {
				agent.Psych.Needs.IntimacyNeed = Clamp01(agent.Psych.Needs.IntimacyNeed - 0.07)
				agent.Psych.Needs.SecurityNeed = Clamp01(agent.Psych.Needs.SecurityNeed - 0.03)
			}
			agent.SocialExperience = clampExp(agent.SocialExperience + 0.02)
			trustTarget := Clamp01(0.55 + agent.SocialExperience*0.60)
			intimTarget := Clamp01(0.38 + agent.SocialExperience*0.50)
			agent.Psych.Relation.Trust = ApproachTargetUpward(agent.Psych.Relation.Trust, trustTarget, 0.20, 1.0)
			agent.Psych.Relation.Intimacy = ApproachTargetUpward(agent.Psych.Relation.Intimacy, intimTarget, 0.15, 1.0)
			// Ordinary conversation NEVER directly increases RomanticAttraction or SexualAttraction.
		}

	case ActionSelfDisclosure:
		if outcome == "executed" || outcome == "accepted" {
			if !ablation.DisableNeedFeedback {
				agent.Psych.Needs.IntimacyNeed = Clamp01(agent.Psych.Needs.IntimacyNeed - 0.12)
			}
			agent.SocialExperience = clampExp(agent.SocialExperience + 0.03)
			intimTarget := Clamp01(0.65 + agent.SocialExperience*0.60)
			trustTarget := Clamp01(0.65 + agent.SocialExperience*0.60)
			agent.Psych.Relation.Intimacy = ApproachTargetUpward(agent.Psych.Relation.Intimacy, intimTarget, 0.25, 1.0)
			agent.Psych.Relation.Trust = ApproachTargetUpward(agent.Psych.Relation.Trust, trustTarget, 0.20, 1.0)
			attachTarget := Clamp01(0.55*agent.Psych.Relation.Intimacy + 0.35*agent.Psych.Relation.Trust)
			agent.Psych.Relation.Attachment = ApproachTargetUpward(agent.Psych.Relation.Attachment, attachTarget, 0.15, 1.0)
		}

	case ActionInvite, ActionAcceptInvitation:
		if outcome == "accepted" || outcome == "executed" {
			if !ablation.DisableNeedFeedback {
				agent.Psych.Needs.RomanticNeed = Clamp01(agent.Psych.Needs.RomanticNeed - 0.08)
				agent.Psych.Needs.IntimacyNeed = Clamp01(agent.Psych.Needs.IntimacyNeed - 0.08)
			}
			agent.SocialExperience = clampExp(agent.SocialExperience + 0.025)
			if agent.Psych.Traits.RomanticDrive > 0.45 && agent.Psych.Relation.RomanticAttraction >= 0.30 {
				agent.RomanticExperience = clampExp(agent.RomanticExperience + 0.015)
			}
			trustTarget := Clamp01(0.62 + agent.SocialExperience*0.60)
			agent.Psych.Relation.Trust = ApproachTargetUpward(agent.Psych.Relation.Trust, trustTarget, 0.18, 1.0)
		} else if outcome == "declined" || outcome == "rejected" {
			if !ablation.DisableNeedFeedback {
				agent.Psych.Needs.SecurityNeed = Clamp01(agent.Psych.Needs.SecurityNeed + 0.05)
			}
			agent.RomanticExperience = clampExp(agent.RomanticExperience - 0.03)
		}

	case ActionExpressRomanticInterest:
		if outcome == "accepted" || outcome == "reciprocated" {
			if !ablation.DisableNeedFeedback {
				agent.Psych.Needs.RomanticNeed = Clamp01(agent.Psych.Needs.RomanticNeed - 0.16)
				agent.Psych.Needs.SecurityNeed = Clamp01(agent.Psych.Needs.SecurityNeed - 0.06)
			}
			agent.RomanticExperience = clampExp(agent.RomanticExperience + 0.04)
			intimTarget := Clamp01(0.68 + agent.RomanticExperience*0.50)
			trustTarget := Clamp01(0.68 + agent.SocialExperience*0.50)
			agent.Psych.Relation.Intimacy = ApproachTargetUpward(agent.Psych.Relation.Intimacy, intimTarget, 0.20, 1.0)
			agent.Psych.Relation.Trust = ApproachTargetUpward(agent.Psych.Relation.Trust, trustTarget, 0.15, 1.0)
			attachTarget := Clamp01(0.50*agent.Psych.Relation.Intimacy + 0.35*agent.Psych.Relation.Trust)
			agent.Psych.Relation.Attachment = ApproachTargetUpward(agent.Psych.Relation.Attachment, attachTarget, 0.18, 1.0)
		} else if outcome == "declined" || outcome == "rejected" {
			if !ablation.DisableNeedFeedback {
				agent.Psych.Needs.SecurityNeed = Clamp01(agent.Psych.Needs.SecurityNeed + 0.08)
			}
			agent.RomanticExperience = clampExp(agent.RomanticExperience - 0.07)
			agent.Psych.Relation.Attachment = Clamp01(agent.Psych.Relation.Attachment - 0.03)
		}

	case ActionExpressSexualInterest:
		if outcome == "accepted" || outcome == "reciprocated" {
			if !ablation.DisableNeedFeedback {
				agent.Psych.Needs.SexualNeed = Clamp01(agent.Psych.Needs.SexualNeed - 0.14)
			}
			agent.SexualExperience = clampExp(agent.SexualExperience + 0.04)
			trustTarget := Clamp01(0.62 + agent.SocialExperience*0.40)
			agent.Psych.Relation.Trust = EquilibriumStep(agent.Psych.Relation.Trust, trustTarget, 0.12, 1.0)
		} else if outcome == "declined" || outcome == "rejected" {
			if !ablation.DisableNeedFeedback {
				agent.Psych.Needs.SecurityNeed = Clamp01(agent.Psych.Needs.SecurityNeed + 0.06)
			}
			agent.SexualExperience = clampExp(agent.SexualExperience - 0.07)
		}

	case ActionIntimateInteraction:
		if outcome == "executed" || outcome == "accepted" {
			if !ablation.DisableNeedFeedback {
				agent.Psych.Needs.SexualNeed = Clamp01(agent.Psych.Needs.SexualNeed - 0.24)
				agent.Psych.Needs.IntimacyNeed = Clamp01(agent.Psych.Needs.IntimacyNeed - 0.14)
			}
			agent.SexualExperience = clampExp(agent.SexualExperience + 0.05)
			intimTarget := Clamp01(0.75 + agent.SocialExperience*0.40)
			agent.Psych.Relation.Intimacy = EquilibriumStep(agent.Psych.Relation.Intimacy, intimTarget, 0.20, 1.0)
			attachTarget := Clamp01(0.55*agent.Psych.Relation.Intimacy + 0.35*agent.Psych.Relation.Trust)
			agent.Psych.Relation.Attachment = EquilibriumStep(agent.Psych.Relation.Attachment, attachTarget, 0.18, 1.0)
		}

	case ActionProposeRelationship, ActionAcceptProposal:
		if outcome == "accepted" || outcome == "executed" {
			if !ablation.DisableNeedFeedback {
				agent.Psych.Needs.RomanticNeed = Clamp01(agent.Psych.Needs.RomanticNeed - 0.18)
				agent.Psych.Needs.SecurityNeed = Clamp01(agent.Psych.Needs.SecurityNeed - 0.14)
				agent.Psych.Needs.AutonomyNeed = Clamp01(agent.Psych.Needs.AutonomyNeed + 0.05)
			}
			agent.RomanticExperience = clampExp(agent.RomanticExperience + 0.03)
			commTarget := Clamp01(0.65 + 0.25*agent.Psych.Relation.Trust - 0.20*agent.Psych.Traits.AttachmentAvoidance)
			agent.Psych.Relation.Commitment = EquilibriumStep(agent.Psych.Relation.Commitment, commTarget, 0.45, 1.0)
			attachTarget := Clamp01(0.60 + 0.20*agent.Psych.Relation.Intimacy)
			agent.Psych.Relation.Attachment = EquilibriumStep(agent.Psych.Relation.Attachment, attachTarget, 0.30, 1.0)
		} else if outcome == "declined" || outcome == "rejected" {
			if !ablation.DisableNeedFeedback {
				agent.Psych.Needs.SecurityNeed = Clamp01(agent.Psych.Needs.SecurityNeed + 0.10)
			}
			agent.Psych.Relation.Commitment = Clamp01(agent.Psych.Relation.Commitment - 0.08)
		}

	case ActionRequestSpace:
		if outcome == "executed" {
			if !ablation.DisableNeedFeedback {
				agent.Psych.Needs.AutonomyNeed = Clamp01(agent.Psych.Needs.AutonomyNeed - 0.28)
				agent.Psych.Needs.SecurityNeed = Clamp01(agent.Psych.Needs.SecurityNeed - 0.05)
			}
		}

	case ActionWithdraw:
		if outcome == "executed" {
			if !ablation.DisableNeedFeedback {
				agent.Psych.Needs.AutonomyNeed = Clamp01(agent.Psych.Needs.AutonomyNeed - 0.18)
				agent.Psych.Needs.SecurityNeed = Clamp01(agent.Psych.Needs.SecurityNeed - 0.04)
			}
		}

	case ActionEndRelationship:
		if outcome == "executed" {
			if !ablation.DisableNeedFeedback {
				agent.Psych.Needs.AutonomyNeed = Clamp01(agent.Psych.Needs.AutonomyNeed - 0.25)
			}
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

	updates := collectDeltaRecords(step, causalEventID, agent.ID, before, after, string(action)+":"+outcome)

	eval := ExperienceEvaluation{
		Step:             step,
		CausalEventID:    causalEventID,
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
		Updates:          updates,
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
	return eval, nil
}

func collectDeltaRecords(step int, eventID, agentID string, before, after PsychologicalState, reason string) []PsychUpdateRecord {
	var out []PsychUpdateRecord
	add := func(name string, b, a float64) {
		if math.Abs(a-b) > 1e-6 {
			out = append(out, PsychUpdateRecord{
				Step:          step,
				Function:      "EvaluateAndLearn",
				CausalEventID: eventID,
				AgentID:       agentID,
				Variable:      name,
				Before:        b,
				Delta:         a - b,
				After:         a,
				Reason:        reason,
				Clamped:       a == 0.0 || a == 1.0,
			})
		}
	}
	add("Intimacy", before.Relation.Intimacy, after.Relation.Intimacy)
	add("Trust", before.Relation.Trust, after.Relation.Trust)
	add("Attachment", before.Relation.Attachment, after.Relation.Attachment)
	add("Commitment", before.Relation.Commitment, after.Relation.Commitment)
	add("ExpectedPositiveResponse", before.Predictions.ExpectedPositiveResponse, after.Predictions.ExpectedPositiveResponse)
	add("PerceivedRejectionRisk", before.Predictions.PerceivedRejectionRisk, after.Predictions.PerceivedRejectionRisk)
	return out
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
	case "declined", "rejected", "boundary_blocked":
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
