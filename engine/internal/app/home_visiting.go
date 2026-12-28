package app

import (
	"fmt"
	"math"
	"strings"

	"between-mountains/engine/internal/agent"
	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/event"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/memory"
	"between-mountains/engine/internal/privatespace"
	"between-mountains/engine/internal/relcognition"
)

func (e *Engine) homeVisitCandidatesLocked(ag *agent.Agent, now int64) []behavior.Candidate {
	if ag == nil || e.PrivateSpace == nil || !e.PrivateSpace.Cfg.Enabled {
		return nil
	}
	if now < ag.Cooldowns[behavior.ActionVisitHome] || ag.InteractionID != "" || e.IntMgr.IsBusy(ag.ID) {
		return nil
	}
	if ag.Needs.Hunger < 0.25 || ag.Needs.Energy < 0.25 || ag.SocialFatigue > 0.78 {
		return nil
	}

	var out []behavior.Candidate
	for _, oid := range e.AgentOrder {
		if oid == ag.ID {
			continue
		}
		owner := e.Agents[oid]
		if owner == nil || owner.HomeID == "" || !owner.Indoors || owner.BuildingID != owner.HomeID {
			continue
		}
		if e.MemStore != nil && e.MemStore.HasRecentType(ag.ID, oid, "rejected_visit", now, e.PrivateSpace.Cfg.VisitCooldownSeconds) {
			continue
		}
		tgt, ok := e.Map.GetTarget(owner.HomeID)
		if !ok {
			continue
		}
		rel, _ := e.RelMgr.Get(ag.ID, oid)
		dx := float64(tgt.Entrance.X - ag.GridPos().X)
		dy := float64(tgt.Entrance.Y - ag.GridPos().Y)
		distPen := math.Min(0.30, math.Sqrt(dx*dx+dy*dy)/140.0)

		// Determine highest-priority visit motive (social, romantic, psychsexual)
		motive := ""
		score := 0.0
		if rel.Familiarity >= 20 && rel.Affection >= 10 && ag.Needs.Social < 0.65 {
			motive = "social"
			score = 0.24 + (1.0-ag.Needs.Social)*0.30 + rel.Affection/100.0*0.20 - distPen
		}
		attr := e.dateInterest(ag.ID, oid, now)
		if attr >= 0.25 && rel.Familiarity >= 15 {
			romScore := 0.28 + attr*0.35 + rel.Affection/100.0*0.18 - distPen
			if romScore > score {
				motive = "romantic"
				score = romScore
			}
		}
		if e.Living != nil && e.Living.Cfg.Enabled {
			if hid, pid, lmode, okL := e.Living.EffectiveHomeFor(ag.ID); okL && pid == oid && hid == owner.HomeID {
				lScore := 0.42 + (1.0-ag.Needs.Energy)*0.25 - distPen
				if lmode == "cohabiting" {
					lScore += 0.12
				}
				if lScore > score {
					motive = "romantic"
					score = lScore
				}
			}
		}
		if e.PsychSexual != nil && e.PsychSexual.IsActiveMode() && ag.Age >= e.PsychSexual.MinAdultAge && owner.Age >= e.PsychSexual.MinAdultAge {
			if te, okT := e.PsychSexual.GetTargetEval(ag.ID, oid); okT {
				uAct := te.UAct
				hasPosProbe := e.MemStore != nil && e.MemStore.HasRecentType(ag.ID, oid, "psych_probe_positive", now, 86400)
				if (uAct >= 0.20 || hasPosProbe) && (rel.Trust >= 30 || (hasPosProbe && (rel.Trust >= 18 || rel.Affection >= 15))) {
					psScore := 0.28 + uAct*0.42 + rel.Trust/100.0*0.15 - distPen
					if hasPosProbe {
						psScore += 0.16
					}
					if psScore > score {
						motive = "psychsexual"
						score = psScore
					}
				}
			}
		}
		if motive == "" || score < 0.30 {
			continue
		}
		out = append(out, behavior.Candidate{
			Type:             behavior.ActionVisitHome,
			Target:           owner.HomeID,
			TargetPoint:      tgt.Entrance,
			DurationSec:      120,
			Priority:         0.66,
			Score:            score,
			Interruptible:    true,
			Reason:           fmt.Sprintf("前往%s家拜访 (%s)", owner.Name, motive),
			TargetAgentID:    oid,
			PsychSubType:     "visit:" + motive,
			PsychIntent:      "Probe",
			MotivationSource: motive,
		})
	}
	return out
}

func (e *Engine) handleHomeVisitArrivalLocked(ag *agent.Agent, act *behavior.Action, now int64) {
	if ag == nil || act == nil || e.PrivateSpace == nil {
		return
	}
	owner := e.Agents[act.TargetAgentID]
	if owner == nil {
		return
	}
	motive := strings.TrimPrefix(act.PsychSubType, "visit:")
	if motive == "" {
		motive = "social"
	}

	e.Bus.Emit(now, event.HomeVisitRequested, []string{ag.ID, owner.ID},
		event.Location{X: ag.X, Y: ag.Y, Target: act.Target},
		fmt.Sprintf("%s来到%s门前敲门拜访（%s）。", ag.Name, e.targetName(act.Target), motive),
		map[string]any{"space_id": act.Target, "owner_id": owner.ID, "motive": motive}, nil)

	relHost, _ := e.RelMgr.Get(owner.ID, ag.ID)
	isPartner := false
	boundaryBlocked := false
	if e.RelCog != nil {
		if dir, ok := e.RelCog.GetDirection(owner.ID, ag.ID); ok && dir != nil {
			isPartner = dir.Identity.HasRomantic(relcognition.RomanticPartner) ||
				dir.Identity.HasRomantic(relcognition.RomanticLongTermPartner) ||
				dir.Identity.HasRomantic(relcognition.RomanticMarried)
		}
		if okB, _ := e.RelCog.CheckActionAllowed(ag.ID, owner.ID, "VisitHome"); !okB {
			boundaryBlocked = true
		}
	}
	ownerShameBroken := false
	if e.PsychSexual != nil {
		if snap, ok := e.PsychSexual.GetAgentSnapshot(owner.ID); ok {
			if sm, _ := snap["shame_mode"].(string); sm == "Broken" {
				ownerShameBroken = true
			}
		}
	}
	conflictBlocked := e.Conflict != nil && e.Conflict.UtilityBonusForConflictAction(owner.ID, ag.ID) < -0.45

	dec := e.PrivateSpace.EvaluateVisitRequest(privatespace.VisitRequestInput{
		SpaceID:          act.Target,
		VisitorID:        ag.ID,
		Motive:           motive,
		Hour:             e.Clock.Hour(),
		WorldTime:        now,
		OwnerIndoors:     owner.Indoors,
		OwnerBuildingID:  owner.BuildingID,
		OwnerSleeping:    owner.CurrentAction != nil && owner.CurrentAction.Type == behavior.ActionSleep,
		OwnerEnergy:      owner.Needs.Energy,
		OwnerSolitude:    owner.Needs.Solitude,
		OwnerShameBroken: ownerShameBroken,
		HostTrust:        relHost.Trust,
		HostAffection:    relHost.Affection,
		HostAgreeable:    owner.Personality.Agreeableness,
		IsPartner:        isPartner,
		BoundaryBlocked:  boundaryBlocked,
		ConflictBlocked:  conflictBlocked,
	})

	if e.RunLogger != nil {
		e.RunLogger.LogRelationship("home_visit", map[string]any{
			"world_time": now,
			"visitor_id": ag.ID,
			"owner_id":   owner.ID,
			"space_id":   act.Target,
			"motive":     motive,
			"allowed":    dec.Allowed,
			"outcome":    dec.Outcome,
			"reason":     dec.Reason,
		})
	}

	if !dec.Allowed {
		e.Bus.Emit(now, event.HomeVisitRejected, []string{owner.ID, ag.ID},
			event.Location{X: ag.X, Y: ag.Y, Target: act.Target},
			fmt.Sprintf("%s未能进入%s（%s）。", ag.Name, e.targetName(act.Target), dec.Reason),
			map[string]any{"space_id": act.Target, "outcome": dec.Outcome, "reason": dec.Reason, "motive": motive}, nil)
		if e.MemStore != nil {
			e.MemStore.Add(memory.SocialMemory{
				OwnerID:       ag.ID,
				OtherAgentIDs: []string{owner.ID},
				Type:          "rejected_visit",
				Summary:       dec.Reason,
				CreatedAt:     now,
			})
		}
		if dec.Outcome == "rejected" || dec.Outcome == "revoked" {
			ag.Emotions.Loneliness = math.Min(1.0, ag.Emotions.Loneliness+0.04)
			if motive == "psychsexual" && e.PsychSexual != nil && e.PsychSexual.IsActiveMode() {
				e.PsychSexual.RecordExecutionOutcome("visit_rej_"+act.ActionID, ag.ID, owner.ID, act.PsychCausalID, "Probe", "rejected", dec.Reason, now)
				e.syncRuntimeToVillagePsychLocked(ag.ID)
			}
		}
		return
	}

	// Space access granted -> visitor enters residence (independent from intimate consent)
	ag.Indoors = true
	ag.BuildingID = act.Target
	e.PrivateSpace.EnterSpace(act.Target, ag.ID)
	e.Bus.Emit(now, event.HomeVisitAccepted, []string{owner.ID, ag.ID},
		event.Location{X: ag.X, Y: ag.Y, Target: act.Target},
		fmt.Sprintf("%s邀请%s进入了%s（%s）。", owner.Name, ag.Name, e.targetName(act.Target), dec.Reason),
		map[string]any{"space_id": act.Target, "motive": motive}, nil)
	e.Bus.Emit(now, event.AgentEnteredBuilding, []string{ag.ID},
		event.Location{X: ag.X, Y: ag.Y, Target: act.Target},
		fmt.Sprintf("%s进入了%s。", ag.Name, e.targetName(act.Target)),
		map[string]any{"building_id": act.Target}, nil)

	// Start multi-stage private joint activity session (or single-shot fallback if joint activities disabled)
	if e.PrivateSpace.Cfg.JointActivitiesEnabled {
		sess := e.PrivateSpace.StartSession(act.Target, owner.ID, ag.ID, now)
		e.StartNextPrivateActivityLocked(sess, now)
		return
	}
	if motive == "psychsexual" && e.PsychSexual != nil && e.PsychSexual.IsActiveMode() {
		e.proposePsychsexualInteractionLocked(ag, owner, act, now)
		return
	}
	intType := interaction.TypeSmallTalk
	if motive == "romantic" {
		intType = interaction.TypeExpressInterest
	}
	if !e.IntMgr.IsBusy(owner.ID) {
		in, err := e.IntMgr.Propose(intType, ag.ID, []string{owner.ID}, act.Target, e.targetName(act.Target), ag.GridPos(), 4, act.Reason, now)
		if err == nil {
			e.IntMgr.Accept(in.ID, now)
			ag.InteractionID = in.ID
			owner.InteractionID = in.ID
			if e.RunLogger != nil {
				e.RunLogger.LogInteraction("home_visit_started", in)
			}
		}
	}
}

// RevokeHomeAccess revokes a visitor's access to owner's home and ejects them if currently inside.
func (e *Engine) RevokeHomeAccess(ownerID, visitorID, reason string, now int64) bool {
	if e.PrivateSpace == nil {
		return false
	}
	spaceID, ok := e.PrivateSpace.SpaceForOwner(ownerID)
	if !ok {
		return false
	}
	wasInside := e.PrivateSpace.RevokeAccess(spaceID, visitorID, reason, now)
	e.Bus.Emit(now, event.HomeVisitRevoked, []string{ownerID, visitorID},
		event.Location{Target: spaceID},
		fmt.Sprintf("%s撤销了%s进入%s的权限（%s）。", e.agentName(ownerID), e.agentName(visitorID), e.targetName(spaceID), reason),
		map[string]any{"space_id": spaceID, "was_inside": wasInside, "reason": reason}, nil)

	if wasInside {
		if vis := e.Agents[visitorID]; vis != nil {
			if vis.InteractionID != "" {
				for _, in := range e.IntMgr.ActiveList() {
					if in.ID == vis.InteractionID {
						e.finishAndClearInteractionLocked(in, interaction.StateCancelled, now, "home_access_revoked")
						break
					}
				}
			}
			vis.Indoors = false
			vis.BuildingID = ""
			e.Bus.Emit(now, event.AgentExitedBuilding, []string{visitorID},
				event.Location{X: vis.X, Y: vis.Y, Target: spaceID},
				fmt.Sprintf("%s被请离了%s。", vis.Name, e.targetName(spaceID)),
				map[string]any{"building_id": spaceID, "reason": "access_revoked"}, nil)
		}
	}
	return wasInside
}
