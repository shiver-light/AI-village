package app

import (
	"fmt"
	"math"

	"between-mountains/engine/internal/agent"
	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/event"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/psychsexualadapter"
)

func (e *Engine) recordUtilityAICompetitionLocked(
	ag *agent.Agent,
	candidates []behavior.Candidate,
	best behavior.Candidate,
	mappedPsych []psychsexualadapter.MappedBehaviorCandidate,
	now int64,
) {
	if ag == nil || e.PsychSexual == nil {
		return
	}
	var bestNonPsych *behavior.Candidate
	for i := range candidates {
		c := &candidates[i]
		if behavior.IsPsychsexualAction(c.Type) {
			continue
		}
		if bestNonPsych == nil || c.Score > bestNonPsych.Score {
			bestNonPsych = c
		}
	}

	nonPsychAct := "None"
	nonPsychTgt := ""
	nonPsychScore := 0.0
	if bestNonPsych != nil {
		nonPsychAct = string(bestNonPsych.Type)
		nonPsychTgt = bestNonPsych.Target
		nonPsychScore = bestNonPsych.Score
	}

	won := behavior.IsPsychsexualAction(best.Type)
	causalID := best.PsychCausalID
	targetID := best.TargetAgentID
	if causalID == "" && len(mappedPsych) > 0 {
		bestM := mappedPsych[0]
		for _, m := range mappedPsych[1:] {
			if m.Score > bestM.Score {
				bestM = m
			}
		}
		causalID = bestM.CausalID
		targetID = bestM.TargetAgentID
	}

	e.PsychSexual.RecordCompetitionAndCounterfactual(
		ag.ID,
		targetID,
		causalID,
		string(best.Type),
		nonPsychAct,
		best.TargetAgentID,
		nonPsychTgt,
		best.Score,
		nonPsychScore,
		won,
		now,
	)

	if e.RunLogger != nil {
		candLabels := make([]string, 0, len(mappedPsych)+1)
		if bestNonPsych != nil {
			candLabels = append(candLabels, fmt.Sprintf("world:%s(%.2f)", bestNonPsych.Type, bestNonPsych.Score))
		}
		for _, m := range mappedPsych {
			candLabels = append(candLabels, fmt.Sprintf("psych:%s[%s]->%s(%.2f)", m.ActionType, m.SubType, m.TargetAgentID, m.Score))
		}
		var ses, sis1, sis2, aPhys, aFree, uFan, uAct float64
		var shameMode string
		var dep float64
		if snap, ok := e.PsychSexual.GetAgentSnapshot(ag.ID); ok {
			ses, _ = snap["ses"].(float64)
			sis1, _ = snap["sis1"].(float64)
			sis2, _ = snap["sis2"].(float64)
			aPhys, _ = snap["a_phys"].(float64)
			aFree, _ = snap["a_free"].(float64)
			uFan, _ = snap["u_fan"].(float64)
			uAct, _ = snap["u_act"].(float64)
			shameMode, _ = snap["shame_mode"].(string)
			dep, _ = snap["dependence"].(float64)
		}
		e.RunLogger.LogPsych(PsychLogEntry{
			WorldTime:        now,
			AgentID:          ag.ID,
			AgentName:        ag.Name,
			TargetID:         targetID,
			Source:           "utility_ai",
			SES:              ses,
			SIS1:             sis1,
			SIS2:             sis2,
			APhys:            aPhys,
			AFree:            aFree,
			UFan:             uFan,
			UAct:             uAct,
			ShameMode:        shameMode,
			Dependence:       dep,
			CandidateIntents: candLabels,
			SelectedAction:   string(best.Type),
			ConcreteID:       best.PsychSubType,
			Summary:          fmt.Sprintf("utility_winner=%s psych_won=%v score=%.2f vs %.2f", best.Type, won, best.Score, nonPsychScore),
		})
	}
}

func (e *Engine) completePsychsexualActionLocked(ag *agent.Agent, act *behavior.Action, now int64) {
	if ag == nil || act == nil || e.PsychSexual == nil || !e.PsychSexual.IsActiveMode() {
		return
	}

	switch act.Type {
	case behavior.ActionPsychPrivateMoment, behavior.ActionPsychBoundaryWithdraw, behavior.ActionPsychVoyeurObserve:
		status := "completed"
		if act.Type == behavior.ActionPsychPrivateMoment || act.Type == behavior.ActionPsychBoundaryWithdraw {
			status = "committed_internal"
		}
		if act.Type == behavior.ActionPsychBoundaryWithdraw {
			ag.Needs.Solitude = math.Min(1.0, ag.Needs.Solitude+0.08)
		} else if act.Type == behavior.ActionPsychPrivateMoment {
			ag.Emotions.Calm = math.Min(1.0, ag.Emotions.Calm+0.05)
		} else if act.Type == behavior.ActionPsychVoyeurObserve {
			if p, okP := e.Perceptions[ag.ID]; okP {
				seen := 0
				for _, tgtID := range p.VisibleAgents {
					if tgtID == ag.ID {
						continue
					}
					tgtAg := e.Agents[tgtID]
					if tgtAg == nil || tgtAg.Age < e.PsychSexual.MinAdultAge {
						continue
					}
					e.updateAttractionOnEncounterLocked(ag, tgtAg, "obs_"+act.ActionID+"_"+tgtID, true, false, false, 0.45, 300, now)
					seen++
					if seen >= 3 {
						break
					}
				}
			}
		}
		e.PsychSexual.RecordExecutionOutcome(
			"exec_"+act.ActionID,
			ag.ID,
			act.TargetAgentID,
			act.PsychCausalID,
			act.PsychIntent,
			status,
			act.PsychSubType,
			now,
		)
		e.syncRuntimeToVillagePsychLocked(ag.ID)
		e.Bus.Emit(now, event.PsychSexualEvent, []string{ag.ID},
			event.Location{X: ag.X, Y: ag.Y, Target: act.Target},
			fmt.Sprintf("%s完成了心理行为「%s」（%s）", ag.Name, actionLabel(act.Type), act.PsychSubType),
			map[string]any{
				"phase":       "action_completed",
				"action_id":   act.ActionID,
				"action_type": act.Type,
				"sub_type":    act.PsychSubType,
				"status":      status,
			}, nil)
		if e.RunLogger != nil {
			if snap, ok := e.PsychSexual.GetAgentSnapshot(ag.ID); ok {
				e.logPsychRuntimeSnapshotLocked(ag, snap, now)
			}
		}

	case behavior.ActionPsychFlirtProbe, behavior.ActionPsychIntimateInvite:
		targetAg := e.Agents[act.TargetAgentID]
		e.proposePsychsexualInteractionLocked(ag, targetAg, act, now)
	}
}

func (e *Engine) proposePsychsexualInteractionLocked(ag, target *agent.Agent, act *behavior.Action, now int64) {
	if ag == nil || target == nil || ag.InteractionID != "" || e.IntMgr.IsBusy(ag.ID) {
		return
	}
	if ag.Age < e.PsychSexual.MinAdultAge || target.Age < e.PsychSexual.MinAdultAge {
		e.PsychSexual.RecordExecutionOutcome(
			"blk_age_"+act.ActionID,
			ag.ID, target.ID, act.PsychCausalID, act.PsychIntent,
			"environment_blocked", "minor_age_gate", now,
		)
		return
	}
	if e.RelCog != nil {
		if okB, reasonB := e.RelCog.CheckActionAllowed(ag.ID, target.ID, act.PsychIntent); !okB {
			e.PsychSexual.RecordExecutionOutcome(
				"blk_bnd_"+act.ActionID,
				ag.ID, target.ID, act.PsychCausalID, act.PsychIntent,
				"environment_blocked", reasonB, now,
			)
			return
		}
	}
	if e.IntMgr.IsBusy(target.ID) || (target.CurrentAction != nil && target.CurrentAction.Type == behavior.ActionSleep) {
		e.PsychSexual.RecordExecutionOutcome(
			"busy_"+act.ActionID,
			ag.ID, target.ID, act.PsychCausalID, act.PsychIntent,
			"environment_blocked", "target_busy_or_sleeping", now,
		)
		return
	}

	// Independent Psychsexual consent & boundary evaluation (never delegates to ordinary Greeting/SmallTalk)
	accepted, rejReason := e.PsychSexual.EvaluateTargetResponse(target.ID, ag.ID, act.PsychIntent, now)
	if !accepted {
		e.PsychSexual.RecordExecutionOutcome(
			"rej_"+act.ActionID,
			ag.ID, target.ID, act.PsychCausalID, act.PsychIntent,
			"rejected", rejReason, now,
		)
		e.syncRuntimeToVillagePsychLocked(ag.ID)
		e.syncRuntimeToVillagePsychLocked(target.ID)
		e.Bus.Emit(now, event.PsychSexualEvent, []string{ag.ID, target.ID},
			event.Location{X: ag.X, Y: ag.Y, Target: act.Target},
			fmt.Sprintf("%s婉拒了%s的「%s」（%s）", target.Name, ag.Name, actionLabel(act.Type), rejReason),
			map[string]any{
				"phase":       "dyadic_rejected",
				"action_type": act.Type,
				"sub_type":    act.PsychSubType,
				"reason":      rejReason,
			}, nil)
		if e.RunLogger != nil {
			if snap, ok := e.PsychSexual.GetAgentSnapshot(ag.ID); ok {
				e.logPsychRuntimeSnapshotLocked(ag, snap, now)
			}
			if snapT, ok := e.PsychSexual.GetAgentSnapshot(target.ID); ok {
				e.logPsychRuntimeSnapshotLocked(target, snapT, now)
			}
		}
		return
	}

	intType := interaction.TypePsychProbe
	maxTurns := 3
	if act.Type == behavior.ActionPsychIntimateInvite {
		intType = interaction.TypePsychIntimacy
		maxTurns = 4
	}
	locID := ag.BuildingID
	if locID == "" {
		locID = "village"
	}
	locName := e.targetName(locID)
	center := ag.GridPos()

	in, err := e.IntMgr.Propose(intType, ag.ID, []string{target.ID}, locID, locName, center, maxTurns, act.Reason, now)
	if err != nil {
		return
	}
	in.PsychSexualIntent = act.PsychIntent
	in.PsychSexualCausalID = act.PsychCausalID
	e.IntMgr.Accept(in.ID, now)

	ag.InteractionID = in.ID
	target.InteractionID = in.ID
	if pos, ok := in.Positions[target.ID]; ok {
		pt := config.Point{X: int(math.Round(pos.X)), Y: int(math.Round(pos.Y))}
		if e.Map.IsWalkable(pt.X, pt.Y) && distPoints(target.GridPos(), pt) > 1 {
			e.startWalkActionLocked(target, behavior.ActionApproach, in.LocationID, pt, "走近回应交流", now, nil)
		}
	}

	if e.RunLogger != nil {
		e.RunLogger.LogInteraction("psych_accepted", in)
	}
	e.Bus.Emit(now, event.PsychSexualEvent, []string{ag.ID, target.ID},
		event.Location{X: ag.X, Y: ag.Y, Target: locID},
		fmt.Sprintf("%s与%s开始了%s（%s）", ag.Name, target.Name, interactionLabel(intType), act.PsychSubType),
		map[string]any{
			"phase":          "dyadic_started",
			"interaction_id": in.ID,
			"type":           intType,
			"sub_type":       act.PsychSubType,
			"causal_id":      act.PsychCausalID,
		}, nil)
	e.broadcastMsg("INTERACTION_ACCEPTED", now, in)
}
