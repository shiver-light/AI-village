package psychsexualadapter

import (
	"math"

	"psychsexual"
)

// ActiveProposal represents an active-mode PsychSexual motivation candidate for Utility AI.
type ActiveProposal struct {
	AgentID         string                      `json:"agent_id"`
	TargetID        string                      `json:"target_id,omitempty"`
	Intent          psychsexual.Action          `json:"intent"`
	Concrete        *psychsexual.ConcreteAction `json:"concrete,omitempty"`
	DriveScore      float64                     `json:"drive_score"`
	RestBonus       float64                     `json:"rest_bonus"`
	UFan            float64                     `json:"u_fan"`
	UAct            float64                     `json:"u_act"`
	ActionThreshold float64                     `json:"action_threshold"`
	BlockReason     psychsexual.BlockReason     `json:"block_reason"`
	CausalID        string                      `json:"causal_id"`
}

// ComputeActiveProposal selects the highest-utility non-expired PsychSexual candidate
// for an adult agent in Active Mode, without mutating state.
func (m *RuntimeManager) ComputeActiveProposal(
	agentID string,
	worldTime int64,
	visibleTargets map[string]bool,
) *ActiveProposal {
	if !m.IsActiveMode() {
		return nil
	}
	m.mu.RLock()
	defer m.mu.RUnlock()

	ar, ok := m.Agents[agentID]
	if !ok {
		return nil
	}

	var best *TargetEval
	bestScore := -1.0
	for tid, ev := range ar.TargetEvaluations {
		if ev.ExpiresAt > 0 && worldTime > ev.ExpiresAt {
			continue
		}
		if visibleTargets != nil && !visibleTargets[tid] {
			continue
		}
		if ev.Intent == psychsexual.ActionIgnore {
			continue
		}
		score := ev.UAct
		if ev.Intent == psychsexual.ActionFantasy {
			score = ev.UFan * 0.5
		} else if ev.Intent == psychsexual.ActionWithdraw {
			score = 0.25
		}
		if best == nil || score > bestScore {
			best = ev
			bestScore = score
		}
	}

	if best == nil {
		// Fall back to any non-expired non-Ignore TargetEval (even if not currently visible) or SelfEvaluation
		for _, ev := range ar.TargetEvaluations {
			if (ev.ExpiresAt == 0 || worldTime <= ev.ExpiresAt) && ev.Intent != psychsexual.ActionIgnore {
				best = ev
				break
			}
		}
	}
	if best == nil {
		if ar.SelfEvaluation != nil && ar.SelfEvaluation.Intent != psychsexual.ActionIgnore {
			return &ActiveProposal{
				AgentID:    agentID,
				Intent:     ar.SelfEvaluation.Intent,
				DriveScore: math.Min(0.30, ar.SelfEvaluation.UFan*m.ActiveDriveWeight),
				UFan:       ar.SelfEvaluation.UFan,
				CausalID:   m.Telemetry.NextCausalID(),
			}
		}
		return nil
	}

	var driveScore, restBonus float64
	switch best.Intent {
	case psychsexual.ActionInitiate:
		net := math.Max(0.05, best.UAct-best.ActionThreshold+0.25)
		driveScore = math.Min(0.45, net*m.ActiveDriveWeight*1.4)
	case psychsexual.ActionProbe:
		net := math.Max(0.05, best.UAct+0.20)
		driveScore = math.Min(0.35, net*m.ActiveDriveWeight*1.1)
	case psychsexual.ActionWithdraw:
		restBonus = math.Min(0.30, 0.25*m.ActiveDriveWeight*2.0)
	case psychsexual.ActionFantasy:
		driveScore = math.Min(0.28, best.UFan*m.ActiveDriveWeight)
	}

	causalID := best.LastCausalID
	if causalID == "" {
		causalID = m.Telemetry.NextCausalID()
	}

	return &ActiveProposal{
		AgentID:         agentID,
		TargetID:        best.TargetID,
		Intent:          best.Intent,
		DriveScore:      driveScore,
		RestBonus:       restBonus,
		UFan:            best.UFan,
		UAct:            best.UAct,
		ActionThreshold: best.ActionThreshold,
		BlockReason:     best.BlockReason,
		CausalID:        causalID,
	}
}

// RecordCompetitionAndCounterfactual logs Utility AI motivation competition and
// local counterfactual comparison (with vs without PsychSexual drive).
func (m *RuntimeManager) RecordCompetitionAndCounterfactual(
	agentID, targetID, causalID string,
	winnerWithPS, winnerWithoutPS string,
	targetWithPS, targetWithoutPS string,
	scoreWith, scoreWithout float64,
	won bool,
	worldTime int64,
) {
	if !m.IsActiveMode() {
		return
	}
	m.mu.Lock()
	m.Stats.CompetitionCount++
	if won {
		m.Stats.CompetitionWins++
		m.markCausalStageLocked(causalID, 1)
	}
	actionChanged := winnerWithPS != winnerWithoutPS
	targetChanged := targetWithPS != targetWithoutPS
	if actionChanged {
		m.Stats.CounterfactualActionChg++
	}
	if targetChanged {
		m.Stats.CounterfactualTargetChg++
	}
	m.mu.Unlock()

	if m.CounterfactualEnabled && (won || actionChanged || targetChanged || m.Telemetry.level == "Debug") {
		m.Telemetry.Emit(CausalLogEntry{
			EventType:       "PsychSexualCompetition",
			CausalID:        causalID,
			MechanismID:     "M19_PSYCHSEXUAL_DRIVE",
			WorldTime:       worldTime,
			AgentID:         agentID,
			TargetID:        targetID,
			Mode:            "active",
			IntegrationMode: "active",
			ExecutionStatus: map[bool]string{true: "Submitted", false: "CompetitionLost"}[won],
			Details: map[string]any{
				"winner_with_psychsexual":    winnerWithPS,
				"winner_without_psychsexual": winnerWithoutPS,
				"target_with_psychsexual":    targetWithPS,
				"target_without_psychsexual": targetWithoutPS,
				"action_changed":             actionChanged,
				"target_changed":             targetChanged,
				"score_delta":                scoreWith - scoreWithout,
			},
		})
	}
}

// EvaluateTargetResponse lets target independently evaluate an incoming PsychSexual-tagged
// interaction using ONLY target's own HardLimits and subjective evaluation.
func (m *RuntimeManager) EvaluateTargetResponse(
	targetID, initiatorID string,
	intentStr string,
	worldTime int64,
) (bool, string) {
	if !m.Enabled {
		return true, ""
	}
	m.mu.RLock()
	defer m.mu.RUnlock()

	ar, ok := m.Agents[targetID]
	if !ok {
		return true, ""
	}
	// Check target's own HardLimits for vanilla/romantic initiation if any
	if intentStr == string(psychsexual.ActionInitiate) && ar.BaselineTraits.HardLimits[psychsexual.PrefVanilla] {
		return false, "target_hard_limit"
	}
	if ev, ok := ar.TargetEvaluations[initiatorID]; ok && (ev.ExpiresAt == 0 || worldTime <= ev.ExpiresAt) {
		if ev.BlockReason == psychsexual.BlockCooldown || ev.BlockReason == psychsexual.BlockRefractory {
			return false, string(ev.BlockReason)
		}
		if intentStr == string(psychsexual.ActionInitiate) && ev.UAct < -0.15 {
			return false, "target_low_uact"
		}
	}
	return true, ""
}

// RecordExecutionOutcome applies execution feedback strictly once per outcomeID,
// distinguishing competition_lost, environment_blocked, rejected, withdrawn, completed, and committed_internal.
func (m *RuntimeManager) RecordExecutionOutcome(
	outcomeID, agentID, targetID, causalID string,
	intentStr, outcome, reason string,
	worldTime int64,
) {
	if !m.IsActiveMode() {
		return
	}
	m.mu.Lock()
	if outcomeID != "" {
		if m.AppliedOutcomes[outcomeID] {
			m.mu.Unlock()
			return
		}
		m.AppliedOutcomes[outcomeID] = true
		if len(m.AppliedOutcomes) > 4096 {
			// Reset oldest batch when huge to bound memory
			for k := range m.AppliedOutcomes {
				delete(m.AppliedOutcomes, k)
				if len(m.AppliedOutcomes) <= 2048 {
					break
				}
			}
		}
	}

	ar, ok := m.Agents[agentID]
	if !ok {
		m.mu.Unlock()
		return
	}

	intent := psychsexual.Action(intentStr)
	before := ar.Engine.State
	feedbackApplied := false

	switch outcome {
	case "completed":
		m.markCausalStageLocked(causalID, 2)
		if intent == psychsexual.ActionInitiate {
			ar.Engine.ApplyExecutionFeedback(psychsexual.ActionInitiate, true, true)
			m.Stats.ExecutedInitiateCount++
			m.Stats.ExecutedIntimacyActions++
			feedbackApplied = true
		} else if intent == psychsexual.ActionProbe {
			m.Stats.ExecutedProbeCount++
			feedbackApplied = true
		}
	case "committed_internal":
		if intent == psychsexual.ActionFantasy {
			ar.Engine.ApplyExecutionFeedback(psychsexual.ActionFantasy, true, false)
			m.Stats.ExecutedFantasyCount++
			feedbackApplied = true
		} else if intent == psychsexual.ActionWithdraw {
			m.Stats.ExecutedWithdrawCount++
		}
	case "rejected":
		m.markCausalStageLocked(causalID, 4)
		ar.Engine.ApplyExecutionFeedback(intent, false, true)
		m.Stats.ActiveRejectedCount++
		feedbackApplied = true
	case "environment_blocked":
		m.markCausalStageLocked(causalID, 8)
		m.Stats.ActiveBlockedCount++
	case "competition_lost", "withdrawn":
		// Do NOT apply premature refractory or rejection cooldown
	}
	if feedbackApplied {
		m.Stats.FeedbackAppliedCount++
	}
	after := ar.Engine.State
	m.mu.Unlock()

	m.Telemetry.Emit(CausalLogEntry{
		EventType:       "PsychSexualOutcome",
		CausalID:        causalID,
		SourceEventID:   outcomeID,
		MechanismID:     "M19_PSYCHSEXUAL_DRIVE",
		WorldTime:       worldTime,
		AgentID:         agentID,
		TargetID:        targetID,
		Mode:            "active",
		IntegrationMode: "active",
		Intent:          intentStr,
		ExecutionStatus: outcome,
		Reason:          reason,
		StateBefore:     &before,
		StateAfter:      &after,
		Details: map[string]any{
			"feedback_applied": feedbackApplied,
		},
	})
}

func (m *RuntimeManager) markCausalStageLocked(causalID string, bit uint8) {
	if causalID == "" {
		return
	}
	if m.causalStages == nil {
		m.causalStages = make(map[string]uint8)
	}
	prev, seen := m.causalStages[causalID]
	if !seen {
		m.Stats.CausalUniqueCount++
	}
	if prev&bit != 0 {
		return
	}
	m.causalStages[causalID] = prev | bit
	switch bit {
	case 1:
		m.Stats.CausalProposedCount++
	case 2:
		m.Stats.CausalCompletedCount++
	case 4:
		m.Stats.CausalRejectedCount++
	case 8:
		m.Stats.CausalBlockedCount++
	case 16:
		m.Stats.CausalRelationChangedCount++
	}
}

func (m *RuntimeManager) RecordRelationChangedByCausalID(causalID string) {
	if !m.IsActiveMode() || causalID == "" {
		return
	}
	m.mu.Lock()
	m.markCausalStageLocked(causalID, 16)
	m.mu.Unlock()
}
