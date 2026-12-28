package app

import (
	"fmt"
	"math"
	"sort"

	"between-mountains/engine/internal/agent"
	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/consent"
	"between-mountains/engine/internal/event"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/motivation"
	"between-mountains/engine/internal/privatespace"
)

type PrivateActivityCandidate struct {
	Type            privatespace.PrivateActivityType `json:"type"`
	InteractionType interaction.InteractionType      `json:"interaction_type"`
	Score           float64                          `json:"score"`
	Motive          string                           `json:"motive"`
	Reason          string                           `json:"reason"`
	PsychIntent     string                           `json:"psych_intent,omitempty"`
}

// EvaluatePrivateActivityCandidatesLocked scores all 6 joint activity candidates inside a private residence
// using both parties' psychological states, needs, relationships, motives, and private environment.
func (e *Engine) EvaluatePrivateActivityCandidatesLocked(
	host, visitor *agent.Agent,
	sess *privatespace.VisitSession,
	now int64,
) []PrivateActivityCandidate {
	if host == nil || visitor == nil || sess == nil {
		return nil
	}
	relHV, _ := e.RelMgr.Get(host.ID, visitor.ID)
	relVH, _ := e.RelMgr.Get(visitor.ID, host.ID)
	avgTrust := (relHV.Trust + relVH.Trust) / 200.0
	avgAff := (relHV.Affection + relVH.Affection) / 200.0
	avgAttr := math.Max(e.dateInterest(host.ID, visitor.ID, now), e.dateInterest(visitor.ID, host.ID, now))

	lastAct := privatespace.PrivateActivityType("")
	if len(sess.Activities) > 0 {
		lastAct = sess.Activities[len(sess.Activities)-1].Activity
	}
	repeatPenalty := func(t privatespace.PrivateActivityType) float64 {
		if t == lastAct {
			return 0.25
		}
		return 0
	}

	cands := []PrivateActivityCandidate{
		{
			Type:            privatespace.ActPrivateTalk,
			InteractionType: interaction.TypeSmallTalk,
			Score:           0.40 + avgAff*0.20 + (1.0-visitor.Needs.Social)*0.15 - repeatPenalty(privatespace.ActPrivateTalk),
			Motive:          "social",
			Reason:          "在私人空间内轻松交谈",
		},
		{
			Type:            privatespace.ActConfide,
			InteractionType: interaction.TypeComfort,
			Score:           0.25 + avgTrust*0.30 + (visitor.Emotions.Anxiety+visitor.Emotions.Sadness+host.Emotions.Anxiety)*0.25 - repeatPenalty(privatespace.ActConfide),
			Motive:          "social",
			Reason:          "彼此倾诉近况与内心感受",
		},
		{
			Type:            privatespace.ActSharedMeal,
			InteractionType: interaction.TypeEatTogether,
			Score:           0.22 + (1.0-math.Min(host.Needs.Hunger, visitor.Needs.Hunger))*0.55 + avgAff*0.12 - repeatPenalty(privatespace.ActSharedMeal),
			Motive:          "physiology",
			Reason:          "一起在室内准备并共进简餐",
		},
		{
			Type:            privatespace.ActLeisureTogether,
			InteractionType: interaction.TypeDrinkTeaTogether,
			Score:           0.35 + (1.0-math.Min(host.Needs.Entertainment, visitor.Needs.Entertainment))*0.25 + avgAff*0.18 - repeatPenalty(privatespace.ActLeisureTogether),
			Motive:          "entertainment",
			Reason:          "在室内一起喝茶休闲放松",
		},
		{
			Type:            privatespace.ActRomanticMoment,
			InteractionType: interaction.TypeExpressInterest,
			Score:           0.18 + avgAttr*0.48 + avgAff*0.22 - repeatPenalty(privatespace.ActRomanticMoment),
			Motive:          "romance",
			Reason:          "在私密氛围中自然流露浪漫好感",
		},
	}

	// Abstract Intimacy candidate: only for adults when PsychSexual is active; target-bound PsychSexual params
	if e.PsychSexual != nil && e.PsychSexual.IsActiveMode() &&
		host.Age >= e.PsychSexual.MinAdultAge && visitor.Age >= e.PsychSexual.MinAdultAge {
		var uActV, aFreeV, sis1V, sis2V, alphaV float64
		if teV, okT := e.PsychSexual.GetTargetEval(visitor.ID, host.ID); okT {
			uActV = teV.UAct
		}
		if snapV, ok := e.PsychSexual.GetAgentSnapshot(visitor.ID); ok {
			aFreeV, _ = snapV["a_free"].(float64)
			sis1V, _ = snapV["sis1"].(float64)
			sis2V, _ = snapV["sis2"].(float64)
			alphaV, _ = snapV["curr_alpha_gap"].(float64)
		}
		var uActH, aFreeH float64
		if teH, okT := e.PsychSexual.GetTargetEval(host.ID, visitor.ID); okT {
			uActH = teH.UAct
		}
		if snapH, ok := e.PsychSexual.GetAgentSnapshot(host.ID); ok {
			aFreeH, _ = snapH["a_free"].(float64)
		}
		score := 0.20 + (uActV+uActH)*0.40 + (aFreeV+aFreeH)*0.22 + avgTrust*0.20 - sis1V*0.12 - sis2V*0.15 - alphaV*0.15 - repeatPenalty(privatespace.ActAbstractIntimacy)
		cands = append(cands, PrivateActivityCandidate{
			Type:            privatespace.ActAbstractIntimacy,
			InteractionType: interaction.TypePsychIntimacy,
			Score:           score,
			Motive:          "psychsexual",
			Reason:          "在高私密安全氛围下开展深入抽象亲密互动",
			PsychIntent:     "Initiate",
		})
	}

	var filtered []PrivateActivityCandidate
	for _, c := range cands {
		if e.Motivation != nil {
			mode, w, _ := e.Motivation.Resolve(visitor.ID, motivation.ModuleID(c.Motive))
			if mode != motivation.ModeActive {
				continue
			}
			c.Score *= w
		}
		filtered = append(filtered, c)
	}
	sort.Slice(filtered, func(i, j int) bool { return filtered[i].Score > filtered[j].Score })
	return filtered
}

// EvaluatePrivateActivityConsentLocked independently checks bilateral consent for a specific private joint activity.
// Space access permission NEVER substitutes for activity or intimate consent.
func (e *Engine) EvaluatePrivateActivityConsentLocked(
	host, visitor *agent.Agent,
	cand PrivateActivityCandidate,
	now int64,
) (hostOK, visitorOK bool, reason string) {
	if host == nil || visitor == nil {
		return false, false, "participant_missing"
	}
	if host.Needs.Energy < 0.16 || visitor.Needs.Energy < 0.16 {
		return false, false, "体力不足以继续活动"
	}

	if cand.Type == privatespace.ActAbstractIntimacy {
		if e.PsychSexual == nil || host.Age < e.PsychSexual.MinAdultAge || visitor.Age < e.PsychSexual.MinAdultAge {
			return false, false, "未达到成年人年龄门槛"
		}
		if e.RelCog != nil {
			if okB, rB := e.RelCog.CheckActionAllowed(visitor.ID, host.ID, "Initiate"); !okB {
				return false, true, rB
			}
			if okB2, rB2 := e.RelCog.CheckActionAllowed(host.ID, visitor.ID, "Initiate"); !okB2 {
				return true, false, rB2
			}
		}
		if e.Consent != nil && e.Intimacy != nil {
			relHV, _ := e.RelMgr.Get(host.ID, visitor.ID)
			var targetDesire, emoConn, valSeek, imTrust float64
			if imSt, ok := e.Intimacy.GetState(host.ID, visitor.ID); ok && imSt != nil {
				targetDesire = imSt.TargetSexualDesire
				emoConn = imSt.Motivations.Latent["EmotionalConnection"]
				valSeek = imSt.Motivations.Latent["ValidationSeeking"]
				imTrust = imSt.Trust
			}
			res := e.Consent.EvaluateSevenLayers(
				host.ID, visitor.ID, string(cand.Type), "priv_"+cand.Motive, "private_space",
				relHV.Attraction/100.0, targetDesire,
				emoConn,
				valSeek,
				consent.PowerAsymmetryAssessment{ObserverID: host.ID, CounterpartyID: visitor.ID, AbilityToDeclineSafely: 0.90},
				consent.ReadinessState{
					EmotionalReadiness:     0.65,
					PsychologicalReadiness: 0.65,
					TrustReadiness:         math.Max(imTrust, relHV.Trust/100.0),
					CurrentEnergy:          host.Needs.Energy,
				},
				now,
			)
			if res.ConsentStatus == consent.StatusDeclined || res.ConsentStatus == consent.StatusWithdrawn ||
				res.ConsentStatus == consent.StatusSuspended || res.ConsentStatus == consent.StatusInvalidated {
				return false, true, "双方当前同意层级未满足"
			}
		}
		okH, rejH := e.PsychSexual.EvaluateTargetResponse(host.ID, visitor.ID, "Initiate", now)
		if !okH {
			return false, true, rejH
		}
		okV, rejV := e.PsychSexual.EvaluateTargetResponse(visitor.ID, host.ID, "Initiate", now)
		if !okV {
			return true, false, rejV
		}
		return true, true, "双方持续同意开展抽象亲密互动"
	}

	return true, true, "双方同意开展室内共同活动"
}

// StartNextPrivateActivityLocked runs dynamic motivation competition for the next stage of a private visit,
// or ends the visit and lets the visitor leave autonomously.
func (e *Engine) StartNextPrivateActivityLocked(sess *privatespace.VisitSession, now int64) bool {
	if sess == nil || sess.State != "active" || e.PrivateSpace == nil || !e.PrivateSpace.Cfg.JointActivitiesEnabled {
		return false
	}
	host := e.Agents[sess.HostID]
	visitor := e.Agents[sess.VisitorID]
	if host == nil || visitor == nil {
		e.PrivateSpace.EndSession(sess.SessionID, "ended", "participant_missing", now)
		return false
	}

	// Autonomous leave / interruption conditions
	leaveReason := ""
	switch {
	case !host.Indoors || host.BuildingID != sess.SpaceID:
		leaveReason = "主人已离开住宅"
	case !visitor.Indoors || visitor.BuildingID != sess.SpaceID:
		leaveReason = "访客已离开住宅"
	case sess.StageCount >= 3:
		leaveReason = "拜访多阶段活动自然结束"
	case host.Needs.Energy < 0.20 || host.Needs.Solitude < 0.20 || host.SocialFatigue > 0.78:
		leaveReason = "主人精力或独处需求达到阈值"
	case visitor.Needs.Energy < 0.20 || visitor.Needs.Solitude < 0.20 || visitor.SocialFatigue > 0.78:
		leaveReason = "访客精力或独处需求达到阈值"
	}
	if leaveReason != "" {
		e.endPrivateVisitAndExitLocked(sess, host, visitor, "ended", leaveReason, now)
		return false
	}

	if e.IntMgr.IsBusy(host.ID) || e.IntMgr.IsBusy(visitor.ID) {
		return false
	}

	cands := e.EvaluatePrivateActivityCandidatesLocked(host, visitor, sess, now)
	for _, cand := range cands {
		hostOK, visOK, cReason := e.EvaluatePrivateActivityConsentLocked(host, visitor, cand, now)
		hDec := "accepted"
		if !hostOK {
			hDec = "rejected"
		}
		vDec := "accepted"
		if !visOK {
			vDec = "rejected"
		}
		if !hostOK || !visOK {
			e.PrivateSpace.AddActivityRecord(sess.SessionID, privatespace.ActivityRecord{
				Activity:        cand.Type,
				Motive:          cand.Motive,
				Score:           cand.Score,
				StartedAt:       now,
				EndedAt:         now,
				HostDecision:    hDec,
				VisitorDecision: vDec,
				Outcome:         "rejected",
				Reason:          cReason,
			})
			if cand.Type == privatespace.ActAbstractIntimacy && e.PsychSexual != nil && e.PsychSexual.IsActiveMode() {
				e.PsychSexual.RecordExecutionOutcome("priv_rej_"+sess.SessionID, visitor.ID, host.ID, "", "Initiate", "rejected", cReason, now)
				e.syncRuntimeToVillagePsychLocked(visitor.ID)
				e.syncRuntimeToVillagePsychLocked(host.ID)
			}
			continue
		}

		in, err := e.IntMgr.Propose(cand.InteractionType, visitor.ID, []string{host.ID}, sess.SpaceID, e.targetName(sess.SpaceID), visitor.GridPos(), 3, cand.Reason, now)
		if err != nil {
			continue
		}
		if cand.PsychIntent != "" {
			in.PsychSexualIntent = cand.PsychIntent
		}
		e.IntMgr.Accept(in.ID, now)
		visitor.InteractionID = in.ID
		host.InteractionID = in.ID

		e.PrivateSpace.AddActivityRecord(sess.SessionID, privatespace.ActivityRecord{
			Activity:        cand.Type,
			InteractionID:   in.ID,
			Motive:          cand.Motive,
			Score:           cand.Score,
			StartedAt:       now,
			HostDecision:    "accepted",
			VisitorDecision: "accepted",
			Outcome:         "active",
			Reason:          cReason,
		})
		if e.RunLogger != nil {
			e.RunLogger.LogInteraction("private_activity_started", map[string]any{
				"session_id":     sess.SessionID,
				"interaction_id": in.ID,
				"space_id":       sess.SpaceID,
				"host_id":        host.ID,
				"visitor_id":     visitor.ID,
				"activity":       cand.Type,
				"motive":         cand.Motive,
				"score":          cand.Score,
				"host_decision":  "accepted",
				"visitor_dec":    "accepted",
			})
		}
		e.Bus.Emit(now, event.InteractionStarted, []string{visitor.ID, host.ID},
			event.Location{X: visitor.X, Y: visitor.Y, Target: sess.SpaceID},
			fmt.Sprintf("%s与%s在%s开始「%s」。", visitor.Name, host.Name, e.targetName(sess.SpaceID), cand.Reason),
			map[string]any{"session_id": sess.SessionID, "activity": cand.Type, "motive": cand.Motive}, nil)
		return true
	}

	e.endPrivateVisitAndExitLocked(sess, host, visitor, "ended", "无双方同意的共同活动", now)
	return false
}

// CompletePrivateActivityStageLocked records stage completion effects and advances to the next stage or exits.
func (e *Engine) CompletePrivateActivityStageLocked(in *interaction.Interaction, st interaction.State, now int64, reason string) {
	if e.PrivateSpace == nil || in == nil {
		return
	}
	sess := e.PrivateSpace.ActiveSessionByInteraction(in.ID)
	if sess == nil {
		return
	}
	e.PrivateSpace.CompleteLastActivity(sess.SessionID, in.ID, string(st), reason, now)

	host := e.Agents[sess.HostID]
	visitor := e.Agents[sess.VisitorID]
	if st == interaction.StateCompleted && len(sess.Activities) > 0 && host != nil && visitor != nil {
		last := sess.Activities[len(sess.Activities)-1]
		switch last.Activity {
		case privatespace.ActSharedMeal:
			host.Needs.Hunger = math.Min(1.0, host.Needs.Hunger+0.18)
			visitor.Needs.Hunger = math.Min(1.0, visitor.Needs.Hunger+0.18)
		case privatespace.ActConfide:
			host.Emotions.Calm = math.Min(1.0, host.Emotions.Calm+0.06)
			visitor.Emotions.Anxiety = math.Max(0.0, visitor.Emotions.Anxiety-0.06)
		case privatespace.ActLeisureTogether:
			host.Needs.Entertainment = math.Min(1.0, host.Needs.Entertainment+0.10)
			visitor.Needs.Entertainment = math.Min(1.0, visitor.Needs.Entertainment+0.10)
		}
		if e.RunLogger != nil {
			e.RunLogger.LogInteraction("private_activity_completed", last)
		}
	}

	if st == interaction.StateCancelled || st == interaction.StateInterrupted || st == interaction.StateRejected {
		e.endPrivateVisitAndExitLocked(sess, host, visitor, "interrupted", reason, now)
		return
	}
	// Trigger next stage competition in the same visit
	e.StartNextPrivateActivityLocked(sess, now)
}

func (e *Engine) endPrivateVisitAndExitLocked(sess *privatespace.VisitSession, host, visitor *agent.Agent, state, reason string, now int64) {
	if sess == nil || e.PrivateSpace == nil {
		return
	}
	e.PrivateSpace.EndSession(sess.SessionID, state, reason, now)
	if visitor != nil && visitor.Indoors && visitor.BuildingID == sess.SpaceID {
		e.PrivateSpace.LeaveSpace(sess.SpaceID, visitor.ID)
		visitor.Indoors = false
		visitor.BuildingID = ""
		visitor.CurrentAction = &behavior.Action{
			ActionID:   fmt.Sprintf("leave_%s_%d", visitor.ID, now),
			AgentID:    visitor.ID,
			Type:       behavior.ActionLeaveHome,
			Target:     sess.SpaceID,
			StartTime:  now,
			EndTime:    now,
			Status:     behavior.StatusCompleted,
			Reason:     reason,
		}
		e.Bus.Emit(now, event.AgentExitedBuilding, []string{visitor.ID},
			event.Location{X: visitor.X, Y: visitor.Y, Target: sess.SpaceID},
			fmt.Sprintf("%s结束了在%s的拜访并离开（%s）。", visitor.Name, e.targetName(sess.SpaceID), reason),
			map[string]any{"building_id": sess.SpaceID, "session_id": sess.SessionID, "reason": reason}, nil)
	}
}
