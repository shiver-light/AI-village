package app

import (
	"fmt"
	"math"

	"between-mountains/engine/internal/agent"
	"between-mountains/engine/internal/event"
	"between-mountains/engine/internal/living"
	"between-mountains/engine/internal/relcognition"
)

func (e *Engine) effectiveHomeIDLocked(ag *agent.Agent) string {
	if ag == nil {
		return ""
	}
	if e.Living != nil && e.Living.Cfg.Enabled {
		if hid, _, _, ok := e.Living.EffectiveHomeFor(ag.ID); ok && hid != "" {
			return hid
		}
	}
	return ag.HomeID
}

// RequestLivingTransitionLocked evaluates a bilateral living arrangement transition
// using existing RelMgr, RelCog, Intimacy, LongTerm, and Conflict state.
func (e *Engine) RequestLivingTransitionLocked(
	initiatorID, responderID string,
	targetMode living.LivingMode,
	proposedHomeID, reason string,
	now int64,
) living.TransitionDecision {
	if e.Living == nil {
		return living.TransitionDecision{Accepted: false, NewMode: living.ModeIndependent, Reason: "living_disabled"}
	}
	initAg := e.Agents[initiatorID]
	respAg := e.Agents[responderID]
	if initAg == nil || respAg == nil {
		return living.TransitionDecision{Accepted: false, NewMode: living.ModeIndependent, Reason: "agent_not_found"}
	}

	relIR, _ := e.RelMgr.Get(initiatorID, responderID)
	relRI, _ := e.RelMgr.Get(responderID, initiatorID)

	romantic := false
	if e.RelCog != nil {
		if dir, ok := e.RelCog.GetDirection(initiatorID, responderID); ok && dir != nil {
			romantic = dir.Identity.HasRomantic(relcognition.RomanticPartner) ||
				dir.Identity.HasRomantic(relcognition.RomanticLongTermPartner) ||
				dir.Identity.HasRomantic(relcognition.RomanticMarried)
		}
	}
	sexual := false
	attachment := math.Max(0, (relIR.Affection+relRI.Affection)/200.0)
	if e.Intimacy != nil {
		if imSt, ok := e.Intimacy.GetState(initiatorID, responderID); ok {
			sexual = imSt.TargetSexualDesire >= 0.45
			attachment = math.Max(attachment, imSt.Motivations.Latent["EmotionalConnection"])
		}
	}
	commitment := math.Max(0, (relIR.Trust+relRI.Trust)/200.0)
	if romantic {
		commitment = math.Max(commitment, 0.70)
	}

	sharedInts := 0
	for _, in := range e.IntMgr.RecentHistory(500) {
		hasI, hasR := false, false
		for _, pid := range in.Participants {
			if pid == initiatorID {
				hasI = true
			} else if pid == responderID {
				hasR = true
			}
		}
		if hasI && hasR {
			sharedInts++
		}
	}

	hasConflict := e.Conflict != nil &&
		(e.Conflict.UtilityBonusForConflictAction(initiatorID, responderID) < -0.40 ||
			e.Conflict.UtilityBonusForConflictAction(responderID, initiatorID) < -0.40)

	initAgrees := true
	respAgrees := relRI.Trust/100.0 >= 0.45 && relRI.Affection >= 10 && !hasConflict
	if targetMode == living.ModeSeparated || targetMode == living.ModeIndependent {
		respAgrees = true
	}
	if proposedHomeID == "" {
		proposedHomeID = respAg.HomeID
	}

	dec := e.Living.RequestTransition(living.TransitionInput{
		InitiatorID:       initiatorID,
		ResponderID:       responderID,
		TargetMode:        targetMode,
		ProposedHomeID:    proposedHomeID,
		WorldTime:         now,
		InitiatorTrust:    relIR.Trust / 100.0,
		ResponderTrust:    relRI.Trust / 100.0,
		RomanticConfirmed: romantic,
		SexualRelation:    sexual,
		AttachmentScore:   attachment,
		CommitmentLevel:   commitment,
		SharedIntCount:    sharedInts,
		HasConflict:       hasConflict,
		InitiatorAgrees:   initAgrees,
		ResponderAgrees:   respAgrees,
		Reason:            reason,
	})

	if dec.Accepted {
		e.Bus.Emit(now, event.RelationshipMilestone, []string{initiatorID, responderID},
			event.Location{Target: proposedHomeID},
			fmt.Sprintf("%s与%s的居住安排变更为「%s」（%s）。", initAg.Name, respAg.Name, dec.NewMode, reason),
			map[string]any{"living_mode": dec.NewMode, "shared_home": proposedHomeID, "reason": reason}, nil)
		if e.RunLogger != nil {
			e.RunLogger.LogRelationship("living_transition", map[string]any{
				"world_time":  now,
				"initiator":   initiatorID,
				"responder":   responderID,
				"new_mode":    dec.NewMode,
				"shared_home": proposedHomeID,
				"reason":      reason,
			})
		}
		if (dec.NewMode == living.ModeSeparated || dec.NewMode == living.ModeIndependent) && e.PrivateSpace != nil {
			if sid, ok := e.PrivateSpace.SpaceForOwner(responderID); ok {
				e.PrivateSpace.RevokeAccess(sid, initiatorID, reason, now)
			}
			if sid, ok := e.PrivateSpace.SpaceForOwner(initiatorID); ok {
				e.PrivateSpace.RevokeAccess(sid, responderID, reason, now)
			}
		}
	}
	return dec
}

// RecordLivingExpectationGapLocked applies expectation-gap feedback to Relationship, Emotions, and Living Arrangement.
func (e *Engine) RecordLivingExpectationGapLocked(a, b string, delta float64, reason string, now int64) (separated bool, gap float64) {
	if e.Living == nil {
		return false, 0
	}
	separated, gap = e.Living.RecordExpectationGap(a, b, delta, reason, now)
	e.applyAndEmitDelta(fmt.Sprintf("gap_%s_%d", a, now), a, b, "disappointment", delta*0.30, false, reason, now)
	if agA := e.Agents[a]; agA != nil {
		agA.Emotions.Sadness = math.Min(1.0, agA.Emotions.Sadness+delta*0.15)
	}
	if separated {
		e.Bus.Emit(now, event.RelationshipChanged, []string{a, b}, event.Location{},
			fmt.Sprintf("%s与%s因预期落差（%.2f）暂时分居，恢复独立居住（%s）。", e.agentName(a), e.agentName(b), gap, reason),
			map[string]any{"living_mode": living.ModeSeparated, "expectation_gap": gap, "reason": reason}, nil)
		if e.RunLogger != nil {
			e.RunLogger.LogRelationship("living_separated", map[string]any{
				"world_time":      now,
				"agent_a":         a,
				"agent_b":         b,
				"expectation_gap": gap,
				"reason":          reason,
			})
		}
	}
	return separated, gap
}
