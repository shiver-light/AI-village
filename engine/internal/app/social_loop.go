package app

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"

	"between-mountains/engine/internal/agent"
	"between-mountains/engine/internal/attraction"
	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/conflict"
	"between-mountains/engine/internal/groups"
	"between-mountains/engine/internal/relationship"
	"between-mountains/engine/internal/consent"
	"between-mountains/engine/internal/courtship"
	"between-mountains/engine/internal/drives"
	"between-mountains/engine/internal/event"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/longterm"
	"between-mountains/engine/internal/memory"
	"between-mountains/engine/internal/motivation"
	"between-mountains/engine/internal/perception"
	"between-mountains/engine/internal/psychology"
	"between-mountains/engine/internal/psychsexualadapter"
	"between-mountains/engine/internal/relcognition"
	"between-mountains/engine/internal/social"
	"between-mountains/engine/internal/socialinfo"
	"psychsexual"
)

func (e *Engine) stepSocialLocked(simDt float64, now int64, dayChanged bool) {
	if !e.Cfg.Social.Social.Enabled {
		return
	}

	hours := simDt / 3600.0
	for _, id := range e.AgentOrder {
		ag := e.Agents[id]
		if !e.IntMgr.IsBusy(id) {
			rec := e.Cfg.Social.Social.Cooldown.SocialFatigueRecoveryPerHour
			if rec <= 0 {
				rec = 0.30
			}
			ag.SocialFatigue = math.Max(0, ag.SocialFatigue-rec*hours)
		} else {
			ag.Stats.SocialSeconds += int64(math.Round(simDt))
		}
		ag.Stats.LonelinessSum += ag.Emotions.Loneliness
		ag.Stats.LonelinessSamples++
	}

	// Natural time-based decay (FPS & time-scale independent)
	e.RelMgr.DecayAll(simDt, now)
	e.MemStore.DecayAll(simDt, e.Cfg.Social.Social.Memory.DecayPerDay)
	if e.AttrGraph != nil {
		e.AttrGraph.StepDecayAll(simDt, now)
	}
	if e.ExpMgr != nil {
		e.ExpMgr.StepDelayedAndDecay(simDt, now)
	}
	if e.RelCog != nil {
		e.RelCog.StepDecay(hours, now)
	}
	if e.Courtship != nil {
		e.Courtship.StepLifecycle(hours, now)
	}
	if e.Intimacy != nil {
		e.Intimacy.StepAll(hours, now)
	}
	if e.Consent != nil {
		e.Consent.StepLifecycle(now)
	}
	if e.PostIntimacy != nil {
		e.PostIntimacy.StepDueEvaluations(now)
	}
	if e.RelForms != nil && dayChanged {
		e.RelForms.RefreshClassifications(e.RelCog, e.Intimacy)
	}
	if e.RelStructs != nil && dayChanged {
		e.RelStructs.ResetDailyResources()
		e.RelStructs.RefreshStructureStats()
	}
	if e.LongTerm != nil && dayChanged {
		e.LongTerm.StepDaily(e.Clock.Day()-1, 1.0, now)
	}
	if e.Conflict != nil && dayChanged {
		e.Conflict.StepDecay(24.0, now)
	}
	if dayChanged {
		e.RelMgr.StepDailyLifecycle(now)
		if e.Groups != nil {
			var allRels []relationship.Relationship
			for _, id := range e.AgentOrder {
				allRels = append(allRels, e.RelMgr.ForAgent(id)...)
			}
			e.Groups.StepDaily(e.AgentOrder, allRels, now)
		}
	}

	if dayChanged {
		day := e.Clock.Day() - 1
		if day < 1 {
			day = 1
		}
		snaps := e.RelMgr.RecordDailySnapshot(day)
		if e.Store != nil && len(snaps) > 0 {
			_ = e.Store.SaveDailyRelationshipSnapshots(snaps)
		}
		e.resetDailySocialCounters()
	}

	if e.PsychSexual != nil && e.PsychSexual.Enabled {
		e.stepPsychSexualShadowLocked(now, dayChanged)
		e.ReviewPendingCommitmentsLocked(now)
	}

	// Refresh perceptions every ~10 simulated seconds
	if now-e.LastPerceptionAt >= 10 {
		e.LastPerceptionAt = now
		e.updatePerceptionsLocked(now)
	}

	// Advance active interactions
	e.stepInteractionsLocked(now)

	// Advance commitments (fulfilled / missed)
	e.stepCommitmentsLocked(now)

	// Step Phase 3.5B-3 Metacognition every ~60 simulated seconds on salient targets
	if e.MetaMgr != nil && now-e.LastMetaAt >= 60 {
		dt := float64(now - e.LastMetaAt)
		e.LastMetaAt = now
		for _, id := range e.AgentOrder {
			ag := e.Agents[id]
			salient := e.AttrGraph.GetSalientTargets(id)
			var valNeed, shame, guilt, oughtGap, stress float64
			if pst, ok := e.Psych.GetState(id); ok {
				oughtGap = pst.LastDiscrepancy.OughtDiscrepancy
				if pst.Drives != nil && pst.Drives.Drives != nil {
					if d, ok2 := pst.Drives.Drives.Get("ValidationNeed"); ok2 {
						valNeed = d.Current
					}
				}
				if ep, ok2 := pst.Episodes["Shame|self"]; ok2 && ep.Active {
					shame = ep.Intensity
				}
				for _, ep := range pst.Episodes {
					if ep.Active && ep.EmotionType == "Guilt" {
						guilt = math.Max(guilt, ep.Intensity)
					}
				}
			}
			stress = ag.Emotions.Anxiety
			e.MetaMgr.StepAgent(id, ag.Personality, salient, 0.5, oughtGap, shame, guilt, ag.Emotions.Loneliness, valNeed, stress, stress*0.6, dt, now)
		}
	}
}

func (e *Engine) resetDailySocialCounters() {
	e.TodayInteractions = 0
	e.TodayFirstMeetings = 0
	e.TodayPositiveEvents = 0
	e.TodayNegativeEvents = 0
	e.TodayRejections = 0
	e.TodayCommitments = 0
	e.TodayMissedCommitments = 0
}

func (e *Engine) updatePerceptionsLocked(now int64) {
	obsList := make([]perception.ObservableAgent, 0, len(e.AgentOrder))
	for _, id := range e.AgentOrder {
		ag := e.Agents[id]
		actType := "Idle"
		if ag.CurrentAction != nil {
			actType = string(ag.CurrentAction.Type)
		}
		in, busy := e.IntMgr.ActiveForAgent(id)
		talking := busy && in.State == interaction.StateActive
		arguing := talking && in.Type == interaction.TypeArgue
		obsList = append(obsList, perception.ObservableAgent{
			ID:         ag.ID,
			Name:       ag.Name,
			X:          ag.X,
			Y:          ag.Y,
			Indoors:    ag.Indoors,
			BuildingID: ag.BuildingID,
			ActionType: actType,
			IsTalking:  talking,
			IsArguing:  arguing,
		})
	}

	for _, obs := range obsList {
		p := perception.ComputePerception(
			obs,
			obsList,
			e.Map,
			e.Weather,
			e.Clock.IsNight(),
			now,
			e.Cfg.Social,
		)
		e.Perceptions[obs.ID] = p
	}
}

func (e *Engine) trySocialDecisionLocked(ag *agent.Agent, now int64, occupied map[config.Point]bool) bool {
	if !e.Cfg.Social.Social.Enabled || e.IntMgr.IsBusy(ag.ID) {
		return false
	}

	// Check if there is an upcoming commitment needing travel-budget departure
	for _, c := range e.IntMgr.PendingCommitmentsFor(ag.ID) {
		dx := float64(c.TargetPoint.X - ag.GridPos().X)
		dy := float64(c.TargetPoint.Y - ag.GridPos().Y)
		dTiles := math.Sqrt(dx*dx + dy*dy)
		if dTiles <= 2 {
			continue
		}
		if e.Planning != nil {
			if dep, _, _ := e.Planning.ComputeDepartureUtility(ag.ID, c.ScheduledTime, c.Importance, dTiles, ag.Appearance.WalkSpeed, ag.Needs.Energy, ag.Needs.Hunger, now); dep {
				ag.SocialGoal = fmt.Sprintf("前往%s赴约", c.LocationName)
				e.startWalkActionLocked(ag, behavior.ActionApproach, c.LocationID, c.TargetPoint, ag.SocialGoal, now, occupied)
				return true
			}
		} else if c.ScheduledTime-now <= 1500 && c.ScheduledTime+600 >= now {
			ag.SocialGoal = fmt.Sprintf("前往%s赴约", c.LocationName)
			e.startWalkActionLocked(ag, behavior.ActionApproach, c.LocationID, c.TargetPoint, ag.SocialGoal, now, occupied)
			return true
		}
	}

	perc := e.Perceptions[ag.ID]
	visSet := make(map[string]bool, len(perc.VisibleAgents))
	for _, vid := range perc.VisibleAgents {
		visSet[vid] = true
	}

	// Chance to join a nearby active SmallTalk/GroupTalk
	for _, vid := range perc.VisibleAgents {
		if in, ok := e.IntMgr.ActiveForAgent(vid); ok && in.State == interaction.StateActive {
			if (in.Type == interaction.TypeSmallTalk || in.Type == interaction.TypeGroupTalk) &&
				len(in.Participants) < e.Cfg.Social.Social.Interaction.MaxParticipants &&
				ag.Personality.Extraversion > 0.55 && ag.SocialFatigue < 0.5 {
				rel, _ := e.RelMgr.Get(ag.ID, vid)
				if rel.Affection >= 10 && e.IntMgr.JoinGroup(in.ID, ag.ID) {
					ag.InteractionID = in.ID
					ag.SocialGoal = "加入附近居民的交谈"
					if pos, ok := in.Positions[ag.ID]; ok {
						pt := config.Point{X: int(math.Round(pos.X)), Y: int(math.Round(pos.Y))}
						if e.Map.IsWalkable(pt.X, pt.Y) {
							e.startWalkActionLocked(ag, behavior.ActionSmallTalk, in.LocationID, pt, ag.SocialGoal, now, occupied)
						}
					}
					e.broadcastMsg("INTERACTION_UPDATED", now, in)
					return true
				}
			}
		}
	}

	cands := make([]social.CandidateAgent, 0, len(e.AgentOrder))
	for _, oid := range e.AgentOrder {
		if oid == ag.ID {
			continue
		}
		other := e.Agents[oid]
		rel, _ := e.RelMgr.Get(ag.ID, oid)
		// Candidate copy only. Do not overwrite the persisted attraction dimension.
		rel.Attraction = 100 * e.dateInterest(ag.ID, oid, now)
		isSleeping := other.CurrentAction != nil && other.CurrentAction.Type == behavior.ActionSleep
		cands = append(cands, social.CandidateAgent{
			ID:          other.ID,
			Name:        other.Name,
			HomeID:      other.HomeID,
			WorkplaceID: other.WorkplaceID,
			Likes:       other.Likes,
			IsVisible:   visSet[oid],
			X:           other.X,
			Y:           other.Y,
			IsBusy:      e.IntMgr.IsBusy(oid),
			IsSleeping:  isSleeping,
			Relation:    rel,
		})
	}

	socialMode, socialWeight, _ := e.Motivation.Resolve(ag.ID, motivation.ModSocial)
	psychMode, psychWeight, _ := e.Motivation.Resolve(ag.ID, motivation.ModPsychsexual)
	if socialMode != motivation.ModeActive && psychMode != motivation.ModeActive {
		return false
	}
	if ag.CurrentAction != nil && (ag.CurrentAction.Type == behavior.ActionSleep ||
		ag.CurrentAction.Type == behavior.ActionWork ||
		behavior.IsPsychsexualAction(ag.CurrentAction.Type) ||
		(ag.CurrentAction.Type != behavior.ActionIdle && !ag.CurrentAction.Interruptible)) {
		return false
	}

	var psychProps []social.PsychProposal
	var activeProp *psychsexualadapter.ActiveProposal
	if e.PsychSexual != nil && e.PsychSexual.IsActiveMode() && psychMode == motivation.ModeActive {
		if prop := e.PsychSexual.ComputeActiveProposal(ag.ID, now, visSet); prop != nil {
			activeProp = prop
			tgtAg := e.Agents[prop.TargetID]
			tgtName := prop.TargetID
			if tgtAg != nil {
				tgtName = tgtAg.Name
			}
			tgtBusy := prop.TargetID != "" && e.IntMgr.IsBusy(prop.TargetID)
			tgtSleep := tgtAg != nil && tgtAg.CurrentAction != nil && tgtAg.CurrentAction.Type == behavior.ActionSleep
			adultOK := prop.Intent == psychsexual.ActionFantasy || prop.Intent == psychsexual.ActionWithdraw ||
				(tgtAg != nil && ag.Age >= e.PsychSexual.MinAdultAge && tgtAg.Age >= e.PsychSexual.MinAdultAge)
			boundaryOK := true
			if e.RelCog != nil && prop.TargetID != "" {
				if okB, _ := e.RelCog.CheckActionAllowed(ag.ID, prop.TargetID, string(prop.Intent)); !okB {
					boundaryOK = false
				}
			}
			mappedType := interaction.TypePsychProbe
			if prop.Intent == psychsexual.ActionInitiate {
				mappedType = interaction.TypePsychIntimacy
			}
			psychProps = append(psychProps, social.PsychProposal{
				TargetID:        prop.TargetID,
				TargetName:      tgtName,
				Intent:          string(prop.Intent),
				DriveScore:      prop.DriveScore * psychWeight,
				RestBonus:       prop.RestBonus * psychWeight,
				CausalID:        prop.CausalID,
				AdultOK:         adultOK,
				BoundaryOK:      boundaryOK,
				TargetBusy:      tgtBusy,
				TargetSleeping:  tgtSleep,
				InteractionType: mappedType,
			})
		}
	}

	if socialMode != motivation.ModeActive {
		cands = nil
	}
	out, err := e.SocialDecider.Decide(context.Background(), social.SocialDecisionInput{
		ObserverID:     ag.ID,
		ObserverName:   ag.Name,
		ObserverTraits: ag.Personality,
		ObserverNeeds:  ag.Needs,
		ObserverEmo:    ag.Emotions,
		ObserverLikes:  ag.Likes,
		SocialFatigue:  ag.SocialFatigue,
		Pos:            ag.GridPos(),
		Hour:           e.Clock.Hour(),
		IsNight:        e.Clock.IsNight(),
		WorldTime:      now,
		Perception:     perc,
		Candidates:     cands,
		PsychProposals: psychProps,
		Memories:       e.MemStore,
		SocialCfg:      e.Cfg.Social,
		RNG:            e.randSource(),
	})
	if err == nil && out.ShouldSocialize && out.WinningPsychIntent == "" && socialWeight < 1.0 && out.Score*socialWeight < 0.28 {
		out.ShouldSocialize = false
		out.Reason = "低权重基础社交未达阈值"
	}
	var psIntent, psCausalID string
	if err == nil && activeProp != nil && out.Competition != nil {
		comp := out.Competition
		psIntent = out.WinningPsychIntent
		psCausalID = out.WinningPsychCausalID
		won := comp.WinnerSource == "psychsexual" || comp.WinnerSource == "combined"
		e.PsychSexual.RecordCompetitionAndCounterfactual(
			ag.ID, activeProp.TargetID, activeProp.CausalID,
			comp.WinnerAction, comp.NormalBestAction, comp.WinnerTarget, comp.NormalBestTarget,
			comp.WinnerScore, comp.NormalBestScore, won, now,
		)
		switch {
		case comp.BlockedReason != "":
			e.PsychSexual.RecordExecutionOutcome(
				fmt.Sprintf("blk_%s_%s_%d", ag.ID, activeProp.TargetID, now),
				ag.ID, activeProp.TargetID, activeProp.CausalID,
				string(activeProp.Intent), "environment_blocked", comp.BlockedReason, now,
			)
		case psIntent == "Fantasy":
			e.PsychSexual.RecordExecutionOutcome(
				fmt.Sprintf("fant_%s_%d", ag.ID, now),
				ag.ID, activeProp.TargetID, activeProp.CausalID,
				"Fantasy", "committed_internal", "private_fantasy", now,
			)
		case psIntent == "Withdraw":
			e.PsychSexual.RecordExecutionOutcome(
				fmt.Sprintf("withd_%s_%d", ag.ID, now),
				ag.ID, activeProp.TargetID, activeProp.CausalID,
				"Withdraw", "committed_internal", "psychsexual_withdraw", now,
			)
		case !won && (activeProp.Intent == psychsexual.ActionProbe || activeProp.Intent == psychsexual.ActionInitiate):
			e.PsychSexual.RecordExecutionOutcome(
				fmt.Sprintf("lost_%s_%s_%d", ag.ID, activeProp.TargetID, now),
				ag.ID, activeProp.TargetID, activeProp.CausalID,
				string(activeProp.Intent), "competition_lost", "normal_motivation_won", now,
			)
		}
		if e.RunLogger != nil {
			candsSummary := []string{}
			if comp.NormalBestAction != "" && comp.NormalBestAction != "None" {
				candsSummary = append(candsSummary, fmt.Sprintf("normal:%s->%s(%.2f)", comp.NormalBestAction, comp.NormalBestTarget, comp.NormalBestScore))
			}
			if comp.PsychBestIntent != "" {
				candsSummary = append(candsSummary, fmt.Sprintf("psych:%s->%s(%.2f)", comp.PsychBestIntent, comp.PsychBestTarget, comp.PsychBestScore))
			}
			e.RunLogger.LogPsych(PsychLogEntry{
				WorldTime:        now,
				AgentID:          ag.ID,
				AgentName:        ag.Name,
				TargetID:         comp.WinnerTarget,
				Source:           "competition",
				UAct:             activeProp.UAct,
				UFan:             activeProp.UFan,
				CandidateIntents: candsSummary,
				SelectedAction:   comp.WinnerAction,
				BlockReason:      comp.BlockedReason,
				Summary:          fmt.Sprintf("winner=%s source=%s score=%.2f", comp.WinnerAction, comp.WinnerSource, comp.WinnerScore),
			})
		}
	}

	if err != nil || !out.ShouldSocialize {
		if out.Reason != "" {
			ag.SocialGoal = out.Reason
		}
		return false
	}
	if socialMode == motivation.ModeShadow && out.WinningPsychIntent == "" {
		if e.Motivation != nil {
			e.Motivation.RecordCompetition(motivation.CompetitionLogEntry{
				WorldTime:    now,
				AgentID:      ag.ID,
				WinnerModule: motivation.ModSocial,
				WinnerAction: "ShadowSkip:" + string(out.InteractionType),
				WinnerScore:  out.Score,
				ShadowCands: []motivation.CandidateRecord{{
					Module:     motivation.ModSocial,
					Mode:       motivation.ModeShadow,
					ActionType: string(out.InteractionType),
					Target:     out.TargetID,
					RawScore:   out.Score,
					Weighted:   out.Score,
				}},
			})
		}
		return false
	}
	if socialMode == motivation.ModeOff && out.WinningPsychIntent == "" {
		return false
	}
	if e.Conflict != nil && out.TargetID != "" {
		if bonus := e.Conflict.UtilityBonusForConflictAction(ag.ID, out.TargetID); bonus < -0.45 {
			ag.SocialGoal = "尊重距离边界，暂不主动打扰"
			return false
		}
	}
	if e.SocialInfo != nil && out.TargetID != "" {
		if rep, ok := e.SocialInfo.GetReputation(ag.ID, out.TargetID, "village"); ok && rep.Honesty < 0.25 && rep.Reliability < 0.35 && ag.Personality.Conscientiousness > 0.60 {
			ag.SocialGoal = "对对方声誉存疑，暂保持观望"
			return false
		}
	}
	if e.Groups != nil && out.TargetID != "" {
		_ = e.Groups.UtilityBonusForTarget(ag.ID, out.TargetID)
	}

	ag.SocialGoal = out.Reason
	if out.UseKnownLocID != "" {
		// Target is not currently visible; head to their known home/workplace
		if t, ok := e.Map.GetTarget(out.UseKnownLocID); ok {
			pos := ag.GridPos()
			dx := pos.X - t.Entrance.X
			if dx < 0 {
				dx = -dx
			}
			dy := pos.Y - t.Entrance.Y
			if dy < 0 {
				dy = -dy
			}
			if dx+dy <= 2 {
				// Already at their known location and didn't see them: record short-term miss so we don't loop
				e.MemStore.Add(memory.SocialMemory{
					OwnerID:       ag.ID,
					OtherAgentIDs: []string{out.TargetID},
					Type:          "search_miss",
					Summary:       fmt.Sprintf("在%s未见到%s", t.Name, out.TargetName),
					Importance:    0.20,
					CreatedAt:     now,
				})
				return false
			}
			e.startWalkActionLocked(ag, behavior.ActionApproach, t.ID, t.Entrance, fmt.Sprintf("前往%s寻找%s", t.Name, out.TargetName), now, occupied)
			return true
		}
		return false
	}

	target := e.Agents[out.TargetID]
	if target == nil {
		return false
	}
	center := target.GridPos()
	locID := "village"
	locName := "村中"
	if target.Indoors && target.BuildingID != "" {
		if t, ok := e.Map.GetTarget(target.BuildingID); ok {
			locID = t.ID
			locName = t.Name
		}
	}
	maxTurns := 4
	if out.InteractionType == interaction.TypeGreeting {
		maxTurns = 1
	} else if ag.Personality.Extraversion > 0.65 {
		maxTurns = 5
	}

	var romanticIntent courtship.RomanticActionIntent
	romMode, _, romDepBlocked := e.Motivation.Resolve(ag.ID, motivation.ModRomance)
	if romDepBlocked {
		e.Motivation.RecordDepBlocked(motivation.ModRomance)
	}
	if romMode == motivation.ModeActive && !romDepBlocked &&
		out.InteractionType != interaction.TypePsychProbe && out.InteractionType != interaction.TypePsychIntimacy &&
		e.Courtship != nil && e.RelCog != nil && e.Cfg.Courtship.Enabled && e.availableForDate(ag.ID, target.ID, now) {
		var percRecip, uncert float64 = 0.40, 0.50
		if dir, ok := e.RelCog.GetDirection(ag.ID, target.ID); ok {
			percRecip = dir.MetaPerception.BelievedTargetRomantic
			if percRecip < 0.25 {
				percRecip = 0.30 + 0.35*dir.MetaPerception.BelievedTargetAffection
			}
			uncert = dir.Uncertainty.Overall
		}
		opp := &courtship.SocialOpportunity{
			OpportunityID: fmt.Sprintf("opp_%s_%s_%d", ag.ID, target.ID, now),
			InitiatorID:   ag.ID,
			TargetID:      target.ID,
			Location:      locName,
			Activity:      string(out.InteractionType),
			PrivacyLevel:  0.65,
			Accessibility: 0.85,
			CreatedAt:     now,
			ExpiresAt:     now + 3600,
		}
		romanticIntent = e.Courtship.GenerateRomanticIntent(ag.ID, target.ID, percRecip, uncert, 0.5, 0.2, opp, e.RelCog.GetBoundaries(target.ID), nil, now)
		if romanticIntent.Executable && romanticIntent.ActionType == courtship.ActAskForDate {
			out.InteractionType = interaction.TypeExpressInterest
		}
	}

	in, err := e.IntMgr.Propose(out.InteractionType, ag.ID, []string{target.ID}, locID, locName, center, maxTurns, out.Reason, now)
	if err != nil {
		return false
	}
	if romanticIntent.Executable {
		in.RomanticAction = string(romanticIntent.ActionType)
		in.RomanticDecisionID = romanticIntent.DecisionID
	}
	if psIntent != "" {
		in.PsychSexualIntent = psIntent
		in.PsychSexualCausalID = psCausalID
	}
	if in.Type == interaction.TypeExpressInterest {
		inv, err := e.Courtship.CreateInvitation(courtship.InvExplicitDate, ag.ID, []string{target.ID}, "交谈", "约会", "约会", locName, now, 0.5, now)
		if err != nil {
			if in.RomanticAction != "" && e.Courtship != nil {
				e.Courtship.RecordActionOutcome(in.ID, "Failed", courtship.RomanticActionType(in.RomanticAction), ag.ID, target.ID, now)
			}
			e.IntMgr.Finish(in.ID, interaction.StateFailed, now)
			return false
		}
		in.InvitationID = inv.InvitationID
		e.dateEvent(in, now, "date_invited", "发起了约会邀请")
	}
	ag.InteractionID = in.ID
	target.InteractionID = in.ID
	ag.Stats.InitiatedCount++
	target.Stats.InvitedCount++

	e.Bus.Emit(now, event.InvitationSent, []string{ag.ID, target.ID},
		event.Location{X: ag.X, Y: ag.Y, Target: locID},
		fmt.Sprintf("%s向%s发起%s。", ag.Name, target.Name, interactionLabel(in.Type)),
		map[string]any{"interaction_id": in.ID, "type": in.Type}, nil)
	if e.RunLogger != nil {
		e.RunLogger.LogInteraction("proposed", in)
	}
	e.broadcastMsg("INTERACTION_PROPOSED", now, in)
	return true
}

func (e *Engine) stepInteractionsLocked(now int64) {
	list := e.IntMgr.ActiveList()
	for _, in := range list {
		switch in.State {
		case interaction.StatePendingResponse:
			// Allow target at least one evaluation even if simDt (e.g. 900s) exceeds inviteTimeout (600s)
			if now >= in.Deadline && now-in.CreatedAt > 1800 {
				e.finishAndClearInteractionLocked(in, interaction.StateExpired, now, "邀请已超时")
				continue
			}
			// Target evaluates invitation
			if len(in.Participants) < 2 {
				e.finishAndClearInteractionLocked(in, interaction.StateFailed, now, "参与者不足")
				continue
			}
			target := e.Agents[in.Participants[1]]
			initAg := e.Agents[in.InitiatorID]
			if target == nil || initAg == nil {
				e.finishAndClearInteractionLocked(in, interaction.StateFailed, now, "参与者不存在")
				continue
			}
			rel, _ := e.RelMgr.Get(target.ID, initAg.ID)
			isSleeping := target.CurrentAction != nil && target.CurrentAction.Type == behavior.ActionSleep
			hasConf := e.MemStore.HasRecentType(target.ID, initAg.ID, "conflict", now, 21600)

			accepted, rejReason := social.EvaluateInvitation(
				target.Personality, target.Needs, target.Emotions,
				target.SocialFatigue, isSleeping, rel, in.Type, hasConf, e.randSource(),
			)
			if in.InvitationID != "" && !e.answerDate(in, now, accepted) {
				if accepted {
					rejReason = "暂时不想约会"
				}
				accepted = false
			}
			if in.PsychSexualIntent != "" && e.PsychSexual != nil && e.PsychSexual.IsActiveMode() {
				if target.Age < e.PsychSexual.MinAdultAge || initAg.Age < e.PsychSexual.MinAdultAge {
					accepted = false
					rejReason = "age_requirement_failed"
				} else if okPS, psRej := e.PsychSexual.EvaluateTargetResponse(target.ID, initAg.ID, in.PsychSexualIntent, now); !okPS {
					accepted = false
					rejReason = psRej
				}
			}
			if !accepted {
				if in.PsychSexualIntent != "" && e.PsychSexual != nil && e.PsychSexual.IsActiveMode() {
					e.PsychSexual.RecordExecutionOutcome("rej_"+in.ID, initAg.ID, target.ID, in.PsychSexualCausalID, in.PsychSexualIntent, "rejected", rejReason, now)
				}
				target.Stats.RejectedCount++
				e.TodayRejections++
				ev := e.Bus.Emit(now, event.InvitationRejected, []string{target.ID, initAg.ID},
					event.Location{X: target.X, Y: target.Y},
					fmt.Sprintf("%s婉拒了%s的%s（%s）。", target.Name, initAg.Name, interactionLabel(in.Type), rejReason),
					map[string]any{"interaction_id": in.ID}, nil)
				e.MemStore.Add(memory.SocialMemory{
					OwnerID:       initAg.ID,
					EventID:       ev.EventID,
					OtherAgentIDs: []string{target.ID},
					Type:          "rejected_invite",
					Summary:       rejReason,
					Importance:    0.35,
					Valence:       -0.2,
					CreatedAt:     now,
				})
				// Mild emotion feedback without forced hostility
				if initAg.Personality.Neuroticism > 0.55 {
					initAg.Emotions.Sadness = math.Min(1.0, initAg.Emotions.Sadness+0.08)
				}
				e.Psych.ProcessPerceivedEvent(psychology.PerceivedEvent{
					EventID:         ev.EventID,
					EventType:       "InvitationRejected",
					AgentID:         initAg.ID,
					OtherAgentID:    target.ID,
					ExpectedOutcome: 0.65,
					ActualOutcome:   0.20,
					Importance:      0.45,
					RelAffection:    rel.Affection / 100.0,
					RelTrust:        rel.Trust / 100.0,
					RelImportance:   math.Max(0.2, rel.Familiarity/100.0),
					Summary:         rejReason,
					WorldTime:       now,
				}, initAg.Personality, initAg.Needs, nil, 1)
				e.updateAttractionOnEncounterLocked(initAg, target, ev.EventID, false, true, true, 0.1, 0, now)
				e.broadcastMsg("INTERACTION_REJECTED", now, in)
				e.finishAndClearInteractionLocked(in, interaction.StateRejected, now, rejReason)
				continue
			}

			// Accepted!
			e.IntMgr.Accept(in.ID, now)
			if e.RunLogger != nil {
				e.RunLogger.LogInteraction("accepted", in)
			}
			e.Bus.Emit(now, event.InvitationAccepted, []string{target.ID, initAg.ID},
				event.Location{X: target.X, Y: target.Y},
				fmt.Sprintf("%s接受了%s的%s。", target.Name, initAg.Name, interactionLabel(in.Type)),
				map[string]any{"interaction_id": in.ID}, nil)
			if in.Type == interaction.TypePsychProbe || in.Type == interaction.TypePsychIntimacy {
				e.Bus.Emit(now, event.PsychSexualEvent, []string{initAg.ID, target.ID},
					event.Location{X: target.X, Y: target.Y, Target: in.LocationID},
					fmt.Sprintf("%s与%s开启了%s。", initAg.Name, target.Name, interactionLabel(in.Type)),
					map[string]any{"phase": "dyadic_accepted", "interaction_id": in.ID, "type": in.Type, "intent": in.PsychSexualIntent}, nil)
			}
			e.broadcastMsg("INTERACTION_ACCEPTED", now, in)

			// Move participants to arc positions
			for _, pid := range in.Participants {
				pag := e.Agents[pid]
				if pag == nil {
					continue
				}
				if pos, ok := in.Positions[pid]; ok {
					pt := config.Point{X: int(math.Round(pos.X)), Y: int(math.Round(pos.Y))}
					if !e.Map.IsWalkable(pt.X, pt.Y) {
						if alt, ok2 := e.Pathfinder.NearestWalkable(pt); ok2 {
							pt = alt
						}
					}
					if distPoints(pag.GridPos(), pt) > 1 {
						e.startWalkActionLocked(pag, behavior.ActionApproach, in.LocationID, pt, "走近准备交流", now, nil)
					} else {
						pag.CurrentAction = nil
					}
				}
			}

		case interaction.StateWaitingForParticipants:
			if now >= in.Deadline {
				e.finishAndClearInteractionLocked(in, interaction.StateExpired, now, "等待参与者超时")
				continue
			}
			allNear := true
			for _, pid := range in.Participants {
				pag := e.Agents[pid]
				if pag == nil {
					allNear = false
					break
				}
				if pos, ok := in.Positions[pid]; ok {
					dx := pag.X - pos.X
					dy := pag.Y - pos.Y
					if dx*dx+dy*dy > 3.5 {
						allNear = false
						break
					}
				}
			}
			if allNear {
				// Face each other and start active interaction
				for _, pid := range in.Participants {
					pag := e.Agents[pid]
					if fac, ok := in.Facing[pid]; ok {
						pag.FacingX = fac.X
						pag.FacingY = fac.Y
					}
					pag.CurrentAction = &behavior.Action{
						ActionID:      fmt.Sprintf("soc_%s_%s", in.ID, pid),
						AgentID:       pid,
						Type:          mapInteractionToAction(in.Type),
						Target:        in.LocationID,
						StartTime:     now,
						ArriveTime:    now,
						EndTime:       now + int64(in.MaxTurns*120),
						Status:        behavior.StatusRunning,
						Interruptible: true,
						Reason:        in.Reason,
					}
				}
				e.IntMgr.StartActive(in.ID, now)
				if in.RomanticAction != "" && e.Courtship != nil && len(in.Participants) >= 2 {
					e.Courtship.RecordActionOutcome(in.ID, "Started", courtship.RomanticActionType(in.RomanticAction), in.InitiatorID, in.Participants[1], now)
				}
				e.TodayInteractions++
				e.Bus.Emit(now, event.ConversationStarted, in.Participants,
					event.Location{X: e.Agents[in.InitiatorID].X, Y: e.Agents[in.InitiatorID].Y, Target: in.LocationID},
					fmt.Sprintf("%s与%s开始%s。", e.Agents[in.InitiatorID].Name, e.Agents[in.Participants[1]].Name, interactionLabel(in.Type)),
					map[string]any{"interaction_id": in.ID, "type": in.Type}, nil)
				e.broadcastMsg("INTERACTION_STARTED", now, in)
			}

		case interaction.StateActive:
			// Check urgent interruption or distance separation
			interrupted := false
			for _, pid := range in.Participants {
				pag := e.Agents[pid]
				if pag == nil || pag.Needs.Hunger < 0.14 || pag.Needs.Energy < 0.14 {
					interrupted = true
					break
				}
				if pos, ok := in.Positions[pid]; ok {
					dx := pag.X - pos.X
					dy := pag.Y - pos.Y
					if dx*dx+dy*dy > 20.0 { // > ~4.5 tiles apart
						interrupted = true
						break
					}
				}
			}
			if interrupted {
				e.settleInteractionLocked(in, now)
				e.finishAndClearInteractionLocked(in, interaction.StateInterrupted, now, "因紧急需求或离开而中断")
				continue
			}

			if now >= in.NextTurnAt && in.CurrentTurn < in.MaxTurns {
				e.advanceDialogueTurnLocked(in, now)
			}
			if in.CurrentTurn >= in.MaxTurns || now >= in.EndTime {
				e.settleInteractionLocked(in, now)
				e.finishAndClearInteractionLocked(in, interaction.StateCompleted, now, "交流自然结束")
			}
		}
	}
}

func (e *Engine) advanceDialogueTurnLocked(in *interaction.Interaction, now int64) {
	speakerIdx := in.CurrentTurn % len(in.Participants)
	listenerIdx := (speakerIdx + 1) % len(in.Participants)
	sp := e.Agents[in.Participants[speakerIdx]]
	ls := e.Agents[in.Participants[listenerIdx]]
	if sp == nil || ls == nil {
		return
	}
	rel, _ := e.RelMgr.Get(sp.ID, ls.ID)
	var psychBlock string
	var dirSp, dirLs psychsexual.PsychDirective
	var psychActive bool
	isPsychInteraction := in.Type == interaction.TypePsychProbe || in.Type == interaction.TypePsychIntimacy || in.PsychSexualIntent != ""
	if isPsychInteraction && e.EnablePsychsexual && e.VillagePsych != nil {
		e.InitVillagePsychAgentIfMissing(sp)
		e.InitVillagePsychAgentIfMissing(ls)
		e.syncRuntimeToVillagePsychLocked(sp.ID)
		e.syncRuntimeToVillagePsychLocked(ls.ID)
		worldCtx := e.buildPsychWorldContextLocked(in, sp, ls, rel)
		if dA, dB, err := e.VillagePsych.TickDyad(sp.ID, ls.ID, worldCtx); err == nil {
			dirSp, dirLs = dA, dB
			psychBlock = dA.PromptBlock
			psychActive = true
		}
	}

	out := e.IntMgr.Dialogue.GenerateTurn(interaction.DialogueInput{
		InteractionID:    in.ID,
		Type:             in.Type,
		TurnIndex:        in.CurrentTurn,
		SpeakerID:        sp.ID,
		SpeakerName:      sp.Name,
		ListenerName:     ls.Name,
		LocationName:     in.LocationName,
		SpeakerTraits:    sp.Personality,
		SpeakerEmo:       sp.Emotions,
		Relation:         rel,
		SharedLikes:      sharedStrings(sp.Likes, ls.Likes),
		PrevTopic:        in.Topic,
		PrevTone:         in.Tone,
		WorldTime:        now,
		RNG:              e.randSource(),
		PsychPromptBlock: psychBlock,
	})

	in.CurrentTurn++
	in.SpeakerID = sp.ID
	in.Topic = out.Topic
	// Escalation needs observed friction and stress, never a random fight.
	if in.CurrentTurn == 1 && in.Type != interaction.TypeApologize && e.MemStore.HasRecentType(sp.ID, ls.ID, "missed_promise", now, 86400) && sp.Personality.Agreeableness < 0.5 {
		out.Tone = interaction.ToneCritical
		out.Summary = sp.Name + "向" + ls.Name + "追问了上次失约的原因。"
		out.Intent = "追问未履行的约定"
		out.Outcome = "conflict_shift"
	} else if in.CurrentTurn >= 2 && in.Type != interaction.TypeApologize && in.Type != interaction.TypeHelp && in.Type != interaction.TypeComfort && (out.Tone == interaction.ToneImpatient || in.Tone == interaction.ToneImpatient || (sp.Needs.Solitude < 0.35 && sp.SocialFatigue > 0.45)) {
		if sp.Personality.Agreeableness < 0.5 && (sp.Emotions.Anger > 0.25 || sp.Needs.Solitude < 0.3 || in.Tone == interaction.ToneImpatient) {
			out.Tone = interaction.ToneCritical
			out.Outcome = "conflict_shift"
			out.Intent = "表达不满"
			out.Summary = sp.Name + "对" + ls.Name + "表达了不满。"
		} else {
			out.Tone = interaction.ToneImpatient
			out.Summary = sp.Name + "有些不耐烦。"
		}
	}
	in.Tone = out.Tone
	turnDur := int64(e.Cfg.Social.Social.Interaction.TurnDurationSeconds)
	if turnDur <= 0 {
		turnDur = 120
	}
	in.NextTurnAt = now + turnDur

	turn := interaction.ConversationTurn{
		InteractionID:    in.ID,
		TurnIndex:        in.CurrentTurn,
		SpeakerID:        sp.ID,
		SpeakerName:      sp.Name,
		Topic:            out.Topic,
		Tone:             out.Tone,
		Intent:           out.Intent,
		Outcome:          out.Outcome,
		Summary:          out.Summary,
		WorldTime:        now,
		PsychPromptBlock: psychBlock,
	}
	in.Turns = append(in.Turns, turn)
	if e.RunLogger != nil {
		e.RunLogger.LogInteraction("turn", turn)
	}
	e.broadcastMsg("CONVERSATION_TURN", now, turn)

	if psychActive {
		outcomeSp, outcomeLs := mapTurnOutcomeToPsych(out.Outcome)
		_ = e.VillagePsych.ApplyLLMOutcome(sp.ID, ls.ID, outcomeSp, outcomeLs)
		e.syncVillagePsychToRuntimeLocked(sp.ID)
		e.syncVillagePsychToRuntimeLocked(ls.ID)
		e.recordPsychEvoMemoryLocked(sp, ls, in.LocationID, dirSp, now)
		e.recordPsychEvoMemoryLocked(ls, sp, in.LocationID, dirLs, now)
		if e.RunLogger != nil {
			e.logVillagePsychDirectiveLocked(sp, ls.ID, dirSp, now)
			e.logVillagePsychDirectiveLocked(ls, sp.ID, dirLs, now)
		}
	}

	if !out.Continue {
		in.EndTime = now
	}
}

func (e *Engine) InitVillagePsychAgentIfMissing(ag *agent.Agent) {
	if ag == nil || e.VillagePsych == nil {
		return
	}
	if e.villagePsychAgents != nil && e.villagePsychAgents[ag.ID] {
		return
	}
	var psCfg *config.PsychSexualTraitsConfig
	for _, ch := range e.Cfg.Characters {
		if ch.ID == ag.ID {
			psCfg = ch.PsychSexual
			break
		}
	}
	e.InitVillagePsychAgentCfg(ag, psCfg)
}

func (e *Engine) buildPsychWorldContextLocked(in *interaction.Interaction, sp, ls *agent.Agent, rel relationship.Relationship) psychsexual.WorldContext {
	locType := "street"
	locLower := strings.ToLower(in.LocationID + " " + in.LocationName)
	switch {
	case strings.Contains(locLower, "bedroom") || strings.Contains(locLower, "卧"):
		locType = "bedroom"
	case e.PrivateSpace != nil && e.PrivateSpace.IsResidence(in.LocationID):
		locType = "private_room"
	case strings.Contains(locLower, "private_room") || strings.HasPrefix(locLower, "house_"):
		locType = "private_room"
	case strings.Contains(locLower, "bar") || strings.Contains(locLower, "tavern") || strings.Contains(locLower, "cafe") || strings.Contains(locLower, "茶"):
		locType = "bar"
	case strings.Contains(locLower, "square") || strings.Contains(locLower, "广场"):
		locType = "public_square"
	case strings.Contains(locLower, "street") || strings.Contains(locLower, "路") || strings.Contains(locLower, "market") || strings.Contains(locLower, "village"):
		locType = "street"
	}
	nearby := 0
	for _, other := range e.Agents {
		if other == nil || other.ID == sp.ID || other.ID == ls.ID {
			continue
		}
		dx := other.X - sp.X
		if dx < 0 {
			dx = -dx
		}
		dy := other.Y - sp.Y
		if dy < 0 {
			dy = -dy
		}
		if dx+dy <= 5 {
			nearby++
		}
	}
	rom := 0.35 + rel.Affection/200.0
	if in.Type == interaction.TypeExpressInterest || in.Type == interaction.TypeComfort ||
		in.Type == interaction.TypePsychProbe || in.Type == interaction.TypePsychIntimacy {
		rom += 0.25
	}
	if rom < 0 {
		rom = 0
	}
	if rom > 1 {
		rom = 1
	}
	domTone := 0.25 + 0.50*ls.Personality.Extraversion
	return psychsexual.WorldContext{
		LocationType:         locType,
		NearbyCount:          nearby,
		PartnerDominanceTone: domTone,
		RomanticAtmosphere:   rom,
	}
}

func mapTurnOutcomeToPsych(outcome string) (string, string) {
	switch outcome {
	case "positive_shift":
		return "accepted", "accepted"
	case "conflict_shift", "end":
		return "rejected", "rejected"
	default:
		return "deflected", "deflected"
	}
}

func psychEvoSummaryText(ownerName, partnerName, evoEvent string) string {
	switch evoEvent {
	case "SubjectSnapback":
		return fmt.Sprintf("%s在与%s的投射互动后触发剧烈反噬，情绪急剧退缩。", ownerName, partnerName)
	case "NTRBacklash":
		return fmt.Sprintf("%s在与%s互动的余韵中触发贤者期反噬，防线骤然收紧。", ownerName, partnerName)
	case "CareFailureShock":
		return fmt.Sprintf("%s在高度依附%s时遭遇冷落冲击，安全感崩塌。", ownerName, partnerName)
	case "RealShameBreak":
		return fmt.Sprintf("%s在与%s的羞辱互动中触及心理底线破防。", ownerName, partnerName)
	case "AsymmetryRollback":
		return fmt.Sprintf("%s察觉与%s步调失衡，主动退回安全边界。", ownerName, partnerName)
	case "ExclusionRollback":
		return fmt.Sprintf("%s向%s敞开边界时遭冷遇，挫败回退。", ownerName, partnerName)
	case "TraumaRollback":
		return fmt.Sprintf("%s在与%s的冒险试探中受惊，退回保守状态。", ownerName, partnerName)
	default:
		return fmt.Sprintf("%s与%s的深层心理演化推进（%s）。", ownerName, partnerName, evoEvent)
	}
}

func (e *Engine) recordPsychEvoMemoryLocked(owner, partner *agent.Agent, locID string, dir psychsexual.PsychDirective, now int64) {
	if owner == nil || partner == nil || dir.EvoEvent == "" {
		return
	}
	summary := psychEvoSummaryText(owner.Name, partner.Name, dir.EvoEvent)
	if e.MemStore != nil {
		e.MemStore.Add(memory.SocialMemory{
			OwnerID:       owner.ID,
			OtherAgentIDs: []string{partner.ID},
			Type:          "psychsexual_evo_" + dir.EvoEvent,
			Summary:       summary,
			Importance:    0.75,
			CreatedAt:     now,
		})
	}
	if e.Bus != nil {
		e.Bus.Emit(
			now,
			event.PsychSexualEvent,
			[]string{owner.ID, partner.ID},
			event.Location{X: owner.X, Y: owner.Y, Target: locID},
			summary,
			map[string]any{
				"evo_event":     dir.EvoEvent,
				"action":        string(dir.Action),
				"concrete_id":   dir.ConcreteID,
				"shame_mode":    string(dir.ShameMode),
				"stage_summary": dir.StageSummary,
			},
			nil,
		)
	}
}

// settleInteractionLocked applies asymmetric relationship deltas, memories, emotions,
// commitments, and third-party observations idempotently.
func (e *Engine) settleInteractionLocked(in *interaction.Interaction, now int64) {
	if in.Settled {
		return
	}
	in.Settled = true

	tone := outcomeTone(in)
	isConflict := in.Type == interaction.TypeArgue || tone == interaction.ToneAngry || tone == interaction.ToneCritical
	if isConflict && in.Type != interaction.TypeArgue {
		in.Reason = "交谈中发生言语冲突"
	}
	isPositive := !isConflict && (tone == interaction.ToneFriendly || tone == interaction.ToneSupportive || tone == interaction.ToneEnthusiastic || tone == interaction.ToneApologetic)
	isMinor := in.Type == interaction.TypeGreeting

	// Base deltas by interaction type
	baseAff, baseTrust, baseResp, baseFam, baseGuilt := 2.5, 1.2, 0.8, 4.0, 0.0
	switch in.Type {
	case interaction.TypeGreeting:
		baseAff, baseTrust, baseResp, baseFam = 1.2, 0.4, 0.3, 2.5
	case interaction.TypeHelp:
		baseAff, baseTrust, baseResp, baseFam = 4.5, 6.5, 5.5, 4.5
	case interaction.TypeComfort:
		baseAff, baseTrust, baseResp, baseFam = 5.0, 4.5, 3.0, 4.0
	case interaction.TypeDrinkTeaTogether, interaction.TypeWalkTogether, interaction.TypeEatTogether:
		baseAff, baseTrust, baseResp, baseFam = 4.2, 2.5, 1.8, 5.5
	case interaction.TypeExpressInterest:
		baseAff, baseTrust, baseResp, baseFam = 3.5, 1.5, 1.5, 3.5
	case interaction.TypePsychProbe:
		baseAff, baseTrust, baseResp, baseFam = 2.0, 1.8, 1.0, 2.8
	case interaction.TypePsychIntimacy:
		baseAff, baseTrust, baseResp, baseFam = 3.8, 2.5, 1.5, 3.8
	case interaction.TypeArgue:
		baseAff, baseTrust, baseResp, baseFam, baseGuilt = -7.5, -5.0, -3.5, 2.0, 2.0
	case interaction.TypeApologize:
		// Apology no longer grants unconditional affection/trust; evaluated by Conflict/RespondToApology
		baseAff, baseTrust, baseResp, baseFam, baseGuilt = 0.5, 0.0, 0.5, 1.5, -3.0
	}

	if isConflict && in.Type != interaction.TypeArgue {
		baseAff, baseTrust, baseResp = -3, -1.5, -1
	}
	fatigueCost := e.Cfg.Social.Social.Cooldown.SocialFatiguePerInteraction
	if fatigueCost <= 0 {
		fatigueCost = 0.22
	}

	var mainEventID string
	evType := event.ConversationEnded
	if isConflict {
		evType = event.ConflictStarted
		e.TodayNegativeEvents++
	} else if in.Type == interaction.TypeHelp {
		evType = event.HelpOffered
		e.TodayPositiveEvents++
	} else if in.Type == interaction.TypeApologize {
		evType = event.ApologyAccepted
		e.TodayPositiveEvents++
	} else if isPositive {
		e.TodayPositiveEvents++
	}

	summary := fmt.Sprintf("%s结束了%s。", e.participantNames(in.Participants), interactionLabel(in.Type))
	if len(in.Turns) > 0 {
		summary = in.Turns[len(in.Turns)-1].Summary
	}
	mainEv := e.Bus.Emit(now, evType, in.Participants,
		event.Location{X: e.Agents[in.InitiatorID].X, Y: e.Agents[in.InitiatorID].Y, Target: in.LocationID},
		summary, map[string]any{"interaction_id": in.ID, "type": in.Type, "turns": len(in.Turns)}, nil)
	mainEventID = mainEv.EventID

	// Update each directed pair asymmetrically
	for _, srcID := range in.Participants {
		src := e.Agents[srcID]
		if src == nil {
			continue
		}
		quality := contactQuality(in, tone, src, isConflict)
		isPositive := quality > 0
		aff, trust, respect := baseAff, baseTrust, baseResp
		if !isConflict {
			aff *= quality
			trust *= quality
			respect *= quality
		}
		src.SocialFatigue = math.Min(1.0, src.SocialFatigue+fatigueCost*(1.2-0.5*src.Personality.Extraversion))
		if isPositive {
			src.Needs.Social = math.Min(1.0, src.Needs.Social+0.22)
			src.Emotions.Loneliness = math.Max(0.0, src.Emotions.Loneliness-0.18)
			src.Emotions.Joy = math.Min(1.0, src.Emotions.Joy+0.08)
		} else if isConflict {
			src.Emotions.Anger = math.Min(1.0, src.Emotions.Anger+0.18*(0.5+src.Personality.Neuroticism))
			src.Emotions.Calm = math.Max(0.0, src.Emotions.Calm-0.15)
		}

		for _, dstID := range in.Participants {
			if srcID == dstID {
				continue
			}
			dst := e.Agents[dstID]
			if dst == nil {
				continue
			}
			firstMet := e.RelMgr.MarkContact(srcID, dstID, now, isPositive, isConflict, summary)
			if firstMet {
				e.TodayFirstMeetings++
				e.Bus.Emit(now, event.FirstMeeting, []string{srcID, dstID},
					event.Location{X: src.X, Y: src.Y, Target: in.LocationID},
					fmt.Sprintf("%s与%s在%s初次相识。", src.Name, dst.Name, in.LocationName),
					nil, []string{mainEventID})
			}

			// Asymmetric individual interpretation factor
			pFactor := 0.75 + 0.5*src.Personality.Agreeableness
			if in.Type == interaction.TypeHelp && srcID != in.InitiatorID {
				// Receiver of help gains significantly more trust/respect than helper
				pFactor *= 1.45
				src.Stats.HelpReceivedCount++
				dst.Stats.HelpedCount++
			}
			shared := len(sharedStrings(src.Likes, dst.Likes))
			ctxFactor := 1.0 + float64(shared)*0.15

			e.applyAndEmitDelta(mainEventID, srcID, dstID, "familiarity", baseFam*ctxFactor, isMinor, summary, now)
			e.applyAndEmitDelta(mainEventID, srcID, dstID, "affection", aff*pFactor*ctxFactor, isMinor, summary, now)
			e.applyAndEmitDelta(mainEventID, srcID, dstID, "trust", trust*pFactor, isMinor, summary, now)
			e.applyAndEmitDelta(mainEventID, srcID, dstID, "respect", respect*pFactor, isMinor, summary, now)
			if baseGuilt != 0 {
				e.applyAndEmitDelta(mainEventID, srcID, dstID, "guilt", baseGuilt*(0.6+0.6*src.Personality.Empathy), false, summary, now)
			}

			memType := "conversation"
			val := 0.4 * quality
			imp := 0.45
			if isConflict {
				memType = "conflict"
				val = -0.65
				imp = 0.75
			} else if in.Type == interaction.TypeHelp {
				if srcID != in.InitiatorID {
					memType = "helped_by"
				} else {
					memType = "helped_other"
				}
				val = 0.7
				imp = 0.7
			} else if in.Type == interaction.TypeApologize {
				memType = "apology"
				val = 0.35
				imp = 0.65
			}
			e.MemStore.Add(memory.SocialMemory{
				OwnerID:       srcID,
				EventID:       mainEventID,
				OtherAgentIDs: []string{dstID},
				Type:          memType,
				Summary:       summary,
				Importance:    imp,
				Valence:       val,
				CreatedAt:     now,
			})

			// Feed perceived social outcome into Psychology Engine
			peType := "ConversationCompleted"
			expOut, actOut := 0.55, 0.55+0.17*quality
			if isConflict {
				peType = "Argument"
				expOut, actOut = 0.55, 0.15
			} else if in.Type == interaction.TypeHelp {
				if srcID != in.InitiatorID {
					peType = "HelpReceived"
				} else {
					peType = "HelpOffered"
				}
				expOut, actOut = 0.50, 0.85
			} else if in.Type == interaction.TypeApologize {
				peType = "ApologyAccepted"
				expOut, actOut = 0.50, 0.78
			}
			rSD, _ := e.RelMgr.Get(srcID, dstID)
			e.Psych.ProcessPerceivedEvent(psychology.PerceivedEvent{
				EventID:         mainEventID,
				EventType:       peType,
				AgentID:         srcID,
				OtherAgentID:    dstID,
				WitnessCount:    len(in.Participants) - 2,
				IsPublic:        len(in.Participants) > 2,
				HasExplanation:  true,
				ExpectedOutcome: expOut,
				ActualOutcome:   actOut,
				Importance:      imp,
				Repairability:   0.65,
				RelAffection:    rSD.Affection / 100.0,
				RelTrust:        rSD.Trust / 100.0,
				RelImportance:   math.Max(0.2, rSD.Familiarity/100.0),
				Summary:         summary,
				EvidenceIDs:     []string{mainEventID},
				WorldTime:       now,
			}, src.Personality, src.Needs, nil, 1)
			e.updateAttractionOnEncounterLocked(src, dst, mainEventID, isPositive, quality < 0, false, 0.5+0.15*quality, float64(now-in.StartTime), now)
			if e.ExpMgr != nil {
				liking, sat, meaning, wb, cost := 0.5+0.2*quality, 0.5+0.22*quality, 0.45, 0.5+0.18*quality, 0.10
				if isConflict {
					liking, sat, meaning, wb, cost = 0.20, 0.22, 0.55, 0.35, 0.65
				}
				var selfAw, cogFl, defT, selfAc, moodB float64 = 0.5, 0.5, 0.3, 0.6, 0.0
				if mst, ok := e.MetaMgr.GetState(srcID); ok {
					selfAw = mst.Profile.SelfAwareness
					cogFl = mst.Profile.CognitiveFlexibility
					defT = mst.Profile.DefensiveTendency
					selfAc = mst.Profile.SelfAcceptance
				}
				if pst, ok := e.Psych.GetState(srcID); ok {
					moodB = pst.Mood.Valence
				}
				e.ExpMgr.RecordExperience(srcID, src.Name, src.Age, mainEventID, string(in.Type), string(e.Clock.Phase()), []string{dstID},
					map[string]float64{"Kindness": liking, "Understanding": sat},
					0.60, liking, sat, meaning, wb, cost, moodB, 0.35, selfAw, cogFl, defT, selfAc, now)
			}
			if e.RelCog != nil && srcID < dstID {
				val := 0.55
				hint := "friend"
				evType := "direct_conversation"
				if isConflict {
					val = -0.60
					hint = "avoidance"
					evType = "explicit_rejection"
				} else if in.Type == interaction.TypeHelp || in.Type == interaction.TypeComfort {
					val = 0.70
					hint = "trust"
					evType = "emotional_support"
				}
				var srcAttr, dstAttr relcognition.AttractionSnapshot
				if e.AttrGraph != nil {
					if st, ok := e.AttrGraph.GetAttraction(srcID, dstID); ok {
						srcAttr = attrSnapFromState(st)
					}
					if st, ok := e.AttrGraph.GetAttraction(dstID, srcID); ok {
						dstAttr = attrSnapFromState(st)
					}
				}
				e.RelCog.RecordSharedInteraction(mainEventID, srcID, dstID, evType, hint, val, 0.65, srcAttr, dstAttr, now)
			}
			if e.Courtship != nil && e.AttrGraph != nil {
				if st, ok := e.AttrGraph.GetAttraction(srcID, dstID); ok {
					snap := attrSnapFromState(st)
					current, _ := e.RelMgr.Get(srcID, dstID)
					e.applyAndEmitDelta(mainEventID, srcID, dstID, "attraction", 100*snap.Romantic-current.Attraction, false, "更新浪漫吸引", now)
					e.Courtship.UpdateMotivation(srcID, dstID, snap.Romantic, snap.Sexual, snap.Emotional, now)
					var percRecip, uncert float64 = 0.5, 0.5
					if e.RelCog != nil {
						if dir, ok2 := e.RelCog.GetDirection(srcID, dstID); ok2 {
							percRecip = dir.MetaPerception.BelievedTargetRomantic
							uncert = dir.Uncertainty.Overall
						}
					}
					var bounds []relcognition.PersonalRelationshipBoundary
					if e.RelCog != nil {
						bounds = e.RelCog.GetBoundaries(dstID)
					}
					opp := &courtship.SocialOpportunity{
						OpportunityID: "opp_" + mainEventID,
						InitiatorID:   srcID,
						TargetID:      dstID,
						Location:      in.LocationName,
						Activity:      string(in.Type),
						PrivacyLevel:  0.65,
						Accessibility: 0.85,
						CreatedAt:     now,
						ExpiresAt:     now + 3600,
					}
					var chosen courtship.ActionUtilityResult
					if in.RomanticAction != "" && srcID == in.InitiatorID {
						chosen = courtship.ActionUtilityResult{
							Action:   courtship.RomanticActionType(in.RomanticAction),
							Category: courtship.CatProactiveAttention,
							Allowed:  true,
						}
						if chosen.Action == courtship.ActExpressSpecialInterest || chosen.Action == courtship.ActAskRelationshipPreference || chosen.Action == courtship.ActExpressEnjoymentOfCompany || chosen.Action == courtship.ActExpressVulnerability {
							chosen.Category = courtship.CatIndirectExpression
						} else if chosen.Action == courtship.ActAskForDate || chosen.Action == courtship.ActExpressRomanticInterest || chosen.Action == courtship.ActProposeRomanticRelationship || chosen.Action == courtship.ActDiscussMutualFeelings {
							chosen.Category = courtship.CatDirectExpression
						}
					} else {
						chosen = e.Courtship.EvaluateAndSelectAction(srcID, dstID, percRecip, uncert, 0.5, 0.2, opp, bounds, now)
					}
					if chosen.Allowed && chosen.Category != courtship.CatWithdrawalOrWait {
						intent := "Friendly"
						clarity := 0.25
						if chosen.Category == courtship.CatIndirectExpression || chosen.Category == courtship.CatDirectExpression {
							intent = "Romantic"
							clarity = 0.65
						}
						e.Courtship.SendAndInterpretSignal(courtship.SocialSignal{
							SignalID:            "sig_" + mainEventID + "_" + srcID,
							ActorID:             srcID,
							RecipientID:         dstID,
							SignalType:          string(chosen.Action),
							SourceActionID:      mainEventID,
							Context:             in.LocationName,
							ObservableContent:   string(chosen.Action),
							Intensity:           0.60,
							Clarity:             clarity,
							Ambiguity:           1.0 - clarity,
							Cost:                chosen.EffortCost,
							PersonalSpecificity: 0.60,
							Visibility:          courtship.VisParticipantsOnly,
							Timestamp:           now,
							ExpiresAt:           now + 86400,
							ActualIntent:        intent,
						}, 0.25, 0.45, 0.30)
					}
					if e.Intimacy != nil {
						var libido, selfAw float64 = 0.45, 0.50
						if pst, ok3 := e.Psych.GetState(srcID); ok3 && pst.Drives != nil && pst.Drives.Drives != nil {
							if ld, ok4 := pst.Drives.Drives.Get("Libido"); ok4 {
								libido = ld.Current
							}
						}
						if mst, ok3 := e.MetaMgr.GetState(srcID); ok3 {
							selfAw = mst.Profile.SelfAwareness
						}
						imSt := e.Intimacy.UpdateTargetPsychology(srcID, dstID,
							libido, snap.Sexual, snap.Romantic, snap.Emotional, snap.Sensual,
							st.Novelty, st.Familiarity, st.Habituation,
							src.Emotions.Anxiety, 1.0-src.Needs.Energy, src.Emotions.Loneliness, selfAw, now)
						if e.Consent != nil {
							e.Consent.EvaluateSevenLayers(
								srcID, dstID, string(in.Type), mainEventID, "social_interaction",
								snap.Romantic, imSt.TargetSexualDesire,
								imSt.Motivations.Latent["EmotionalConnection"],
								imSt.Motivations.Latent["ValidationSeeking"],
								consent.PowerAsymmetryAssessment{ObserverID: srcID, CounterpartyID: dstID, AbilityToDeclineSafely: 0.85},
								consent.ReadinessState{
									EmotionalReadiness:     0.65,
									PsychologicalReadiness: 0.65,
									TrustReadiness:         imSt.Trust,
									CurrentEnergy:          src.Needs.Energy,
								},
								now,
							)
						}
						if e.RelForms != nil && srcID < dstID {
							e.RelForms.GetOrCreateStructure(srcID, dstID, now)
						}
						if e.LongTerm != nil {
							respQ := 0.55 * quality
							if isConflict {
								respQ = -0.50
							}
							durHrs := float64(in.EndTime-in.StartTime) / 3600.0
							e.LongTerm.RecordMaintenanceInteraction(srcID, dstID, longterm.StyleSharedTime, respQ, durHrs, false, in.Type == interaction.TypeHelp, longterm.CapActiveConstructive, src.Emotions.Anxiety, now)
							if !isConflict && srcID < dstID {
								e.LongTerm.RecordRoutineActivity(srcID, dstID, string(in.Type), now)
							}
						}
						if e.Conflict != nil && isConflict && srcID < dstID {
							rSD, _ := e.RelMgr.Get(srcID, dstID)
							rDS, _ := e.RelMgr.Get(dstID, srcID)
							e.Conflict.TriggerOrMergeConflict(conflict.TriggerInput{
								InitiatorID:       srcID,
								ResponderID:       dstID,
								TriggerType:       conflict.TriggerToneMisinterpretation,
								SurfaceIssue:      in.Reason,
								ObjectiveSeverity: 0.45,
								Ambiguity:         0.50,
								UnderlyingNeeds:   []conflict.UnderlyingNeed{conflict.NeedRespect, conflict.NeedMutualCare},
								TrustAtoB:         rSD.Trust / 100.0,
								TrustBtoA:         rDS.Trust / 100.0,
								SentimentAtoB:     rSD.Affection / 100.0,
								SentimentBtoA:     rDS.Affection / 100.0,
								StressA:           src.Emotions.Anxiety,
								StressB:           dst.Emotions.Anxiety,
								Now:               now,
							})
						}
						// Phase 3.6B-2: Update multi-dimensional evaluation & repair without unconditional trust recovery
						if isConflict {
							e.applyAndEmitDelta(mainEventID, srcID, dstID, "disappointment", 0.12, false, "冲突失望", now)
							e.applyAndEmitDelta(mainEventID, srcID, dstID, "resentment", 0.10, false, "冲突怨恨", now)
							e.applyAndEmitDelta(mainEventID, srcID, dstID, "emotional_safety", -0.08, false, "情感安全下降", now)
							e.applyAndEmitDelta(mainEventID, srcID, dstID, "avoidance", 0.08, false, "回避倾向增加", now)
							e.applyAndEmitDelta(mainEventID, srcID, dstID, "reliability_trust", -0.04, false, "可靠性受损", now)
						} else if in.Type == interaction.TypeHelp || in.Type == interaction.TypeComfort {
							e.applyAndEmitDelta(mainEventID, srcID, dstID, "benevolence_trust", 0.06, false, "真实帮助与支持", now)
							e.applyAndEmitDelta(mainEventID, srcID, dstID, "emotional_safety", 0.05, false, "安全感提升", now)
							e.applyAndEmitDelta(mainEventID, srcID, dstID, "disappointment", -0.04, false, "失望缓解", now)
						}
						if in.Type == interaction.TypeApologize && e.Conflict != nil && srcID == in.InitiatorID {
							sum := e.Conflict.ForAgent(dstID)
							for _, ep := range sum.Episodes {
								if !ep.Resolved && (ep.AgentA == srcID || ep.AgentB == srcID) {
									rDS, _ := e.RelMgr.Get(dstID, srcID)
									ap := e.Conflict.OfferApology(conflict.ApologyInput{
										EpisodeID: ep.ID, SenderID: srcID, ReceiverID: dstID,
										InternalMotivation: conflict.MotivationGenuineRemorse,
										AcknowledgesHarm: 0.70, AcceptsResponsibility: 0.70,
										OffersRepair: 0.65, ExpressesRegret: 0.75,
										ReceiverTrust: max(0, rDS.Trust/100.0),
										CommitmentDesc: "今后守约并尊重边界", CommitmentDueAt: now + 86400, Now: now,
									})
									if ap != nil {
										e.Conflict.RespondToApology(ap.ID, 0.45, false, now)
										if ap.Accepted {
											e.applyAndEmitDelta(mainEventID, dstID, srcID, "resentment", -0.18, false, "接受道歉后怨恨缓和", now)
											e.applyAndEmitDelta(mainEventID, dstID, srcID, "disappointment", -0.10, false, "接受道歉", now)
											e.MemStore.ResolveWith(dstID, srcID, "")
										} else {
											e.applyAndEmitDelta(mainEventID, dstID, srcID, "disappointment", 0.06, false, "道歉未获认可", now)
										}
									}
									break
								}
							}
						}
						if in.Type == interaction.TypeComfort || in.Type == interaction.TypeHelp {
							respQ := 0.65
							if isConflict {
								respQ = -0.55
							}
							e.Intimacy.ProcessDisclosure(srcID, dstID, 0.55, respQ, now)
						}
					}
				}
			}
		}
	}

	// Occasionally create a future commitment after positive interaction (negotiated via both agents' schedules)
	schedHour := (e.Clock.Hour() + 4) % 24
	if isPositive && !isMinor && len(in.Participants) == 2 && schedHour >= 7 && schedHour <= 20 && e.randSource().Float64() < 0.14 {
		if tea, ok := e.Map.GetTarget("tea_house"); ok {
			sched := now + 14400 // 4 hours later
			agreedTime := sched
			accepted := true
			if e.Planning != nil {
				neg := e.Planning.NegotiateCommitment(in.Participants[0], in.Participants[1], tea.ID, "茶馆相聚", sched, 1800, 300, 300, true, now)
				accepted = neg.Outcome == "Accept" || neg.Outcome == "CounterProposal"
				agreedTime = neg.AgreedTime
			}
			if accepted {
				c := e.IntMgr.CreateCommitment(in.InitiatorID, in.Participants, tea.ID, tea.Name, tea.Entrance, agreedTime, 1800, 0.6, "相约稍后在茶馆一叙", now)
				e.TodayCommitments++
				e.Bus.Emit(now, event.PromiseCreated, in.Participants,
					event.Location{X: float64(tea.Entrance.X), Y: float64(tea.Entrance.Y), Target: tea.ID},
					fmt.Sprintf("%s与%s约定稍后在%s相聚。", e.Agents[in.Participants[0]].Name, e.Agents[in.Participants[1]].Name, tea.Name),
					map[string]any{"commitment_id": c.CommitmentID}, []string{mainEventID})
				e.broadcastMsg("COMMITMENT_UPDATED", now, c)
			}
		}
	}

	// Phase 3.6B-4: Multi-agent group participation, reputation & social info diffusion
	if e.Groups != nil && len(in.Participants) >= 3 {
		modes := make(map[string]groups.ParticipationMode, len(in.Participants))
		qualities := make(map[string]float64, len(in.Participants))
		speakerCount := make(map[string]int)
		for _, turn := range in.Turns {
			speakerCount[turn.SpeakerID]++
		}
		for _, pid := range in.Participants {
			if pid == in.InitiatorID {
				modes[pid] = groups.PartInitiate
			} else if isConflict {
				modes[pid] = groups.PartDissent
			} else if speakerCount[pid] > 0 {
				modes[pid] = groups.PartActive
			} else {
				modes[pid] = groups.PartListen
			}
			if pag := e.Agents[pid]; pag != nil {
				qualities[pid] = contactQuality(in, tone, pag, isConflict)
			}
		}
		e.Groups.RecordGroupInteraction(in.Participants, modes, in.LocationName, qualities, now)
	}
	if e.SocialInfo != nil && len(in.Participants) == 2 {
		a, b := in.Participants[0], in.Participants[1]
		if in.Type == interaction.TypeHelp {
			e.SocialInfo.UpdateReputation(b, a, "village", 0.04, 0.06, 0.06, 0.08, now)
		} else if isConflict {
			e.SocialInfo.UpdateReputation(b, a, "village", -0.04, -0.05, -0.06, 0.06, now)
		}
		if isPositive && !isMinor {
			e.SocialInfo.TransmitMessage("tx_"+mainEventID, a, b, "prop_"+mainEventID, "SharedActivity", mainEventID, 0.70, 0.75, false, 0.20, now)
		}
	}

	// Third-party observations (only agents who actually perceived the interaction)
	e.handleThirdPartyObservationsLocked(in, mainEventID, isConflict, now)
}

func attrSnapFromState(st *attraction.AttractionState) relcognition.AttractionSnapshot {
	if st == nil || st.Dimensions == nil {
		return relcognition.AttractionSnapshot{}
	}
	get := func(k string) float64 {
		if d, ok := st.Dimensions[k]; ok && d != nil {
			return d.Current
		}
		return 0
	}
	return relcognition.AttractionSnapshot{
		Aesthetic:    get("Aesthetic"),
		Sexual:       get("Sexual"),
		Romantic:     get("Romantic"),
		Emotional:    get("Emotional"),
		Intellectual: get("Intellectual"),
		Sensual:      get("Sensual"),
		Social:       get("Social"),
	}
}

func (e *Engine) applyAndEmitDelta(evID, srcID, dstID, dim string, raw float64, isMinor bool, reason string, now int64) {
	rd, ok := e.RelMgr.ApplyDelta(evID, srcID, dstID, dim, raw, isMinor, reason, now)
	if ok {
		if e.RunLogger != nil {
			e.RunLogger.LogRelationship("delta", rd)
		}
		if math.Abs(rd.Delta) >= 0.02 {
			e.Bus.Emit(now, event.RelationshipChanged, []string{srcID, dstID}, event.Location{},
				fmt.Sprintf("%s对%s的%s变化 %+.3f（%s）", e.agentName(srcID), e.agentName(dstID), dim, rd.Delta, reason),
				map[string]any{"dimension": dim, "delta": rd.Delta, "reason": reason}, nil)
		}
		e.broadcastMsg("RELATIONSHIP_UPDATED", now, rd)
	}
}

func (e *Engine) handleThirdPartyObservationsLocked(in *interaction.Interaction, causeEvID string, isConflict bool, now int64) {
	inSet := make(map[string]bool, len(in.Participants))
	for _, pid := range in.Participants {
		inSet[pid] = true
	}
	if len(in.Participants) < 2 {
		return
	}
	aID, bID := in.Participants[0], in.Participants[1]

	for _, obsID := range e.AgentOrder {
		if inSet[obsID] {
			continue
		}
		perc := e.Perceptions[obsID]
		seesBoth := false
		sawA, sawB := false, false
		for _, v := range perc.VisibleAgents {
			if v == aID {
				sawA = true
			} else if v == bID {
				sawB = true
			}
		}
		seesBoth = sawA && sawB
		if !seesBoth {
			continue
		}
		obs := e.Agents[obsID]
		relToA, _ := e.RelMgr.Get(obsID, aID)
		relToB, _ := e.RelMgr.Get(obsID, bID)

		// Jealousy if observer has attraction/affection toward A or B and sees them close
		if !isConflict && (relToA.Attraction >= 20 || relToB.Attraction >= 20) && obs.Personality.Jealousy > 0.25 {
			rivalID := bID
			if relToB.Attraction >= 20 {
				rivalID = aID
			}
			e.applyAndEmitDelta(causeEvID, obsID, rivalID, "jealousy", 4.5*obs.Personality.Jealousy, false, "亲眼见到在意的人与他人亲近交流", now)
		}
		// Admiration if observer witnesses Help
		if in.Type == interaction.TypeHelp {
			e.applyAndEmitDelta(causeEvID, obsID, aID, "respect", 2.5*obs.Personality.Empathy, false, "目睹对方热心助人", now)
		}
		if e.RelCog != nil {
			obsType := "Friend"
			if isConflict {
				obsType = "Rival"
			}
			e.RelCog.RecordThirdPartyObservation(obsID, aID, bID, obsType, 0.15, now)
		}
		if e.SocialInfo != nil {
			propID := "prop_" + causeEvID
			e.SocialInfo.RecordObjectiveFact(socialinfo.SocialProposition{
				PropositionID: propID,
				EventID:       causeEvID,
				SubjectIDs:    []string{aID, bID},
				Predicate:     "SharedActivity",
				Context:       in.LocationName,
				Visibility:    "Public",
				TruthStatus:   socialinfo.TruthTrue,
				CreatedAt:     now,
			})
			e.SocialInfo.ObserveFact(obsID, propID, "SharedActivity", 0.75, 0.85, 0.30, now)
		}
		e.MemStore.Add(memory.SocialMemory{
			OwnerID:       obsID,
			EventID:       causeEvID,
			OtherAgentIDs: in.Participants,
			Type:          "third_party_observation",
			Summary:       fmt.Sprintf("在%s看到%s与%s交流", in.LocationName, e.Agents[aID].Name, e.Agents[bID].Name),
			Importance:    0.30,
			Valence:       0.0,
			CreatedAt:     now,
		})
		e.Bus.Emit(now, event.ThirdPartyObservation, []string{obsID},
			event.Location{X: obs.X, Y: obs.Y, Target: in.LocationID},
			fmt.Sprintf("%s注意到%s与%s正在%s交谈。", obs.Name, e.Agents[aID].Name, e.Agents[bID].Name, in.LocationName),
			map[string]any{"observed": in.Participants}, []string{causeEvID})
	}
}

func (e *Engine) stepCommitmentsLocked(now int64) {
	grace := int64(e.Cfg.Social.Social.Commitments.LateGraceMinutes) * 60
	if grace <= 0 {
		grace = 1500
	}
	for _, c := range e.IntMgr.AllCommitments() {
		if c.Status != interaction.CommitAccepted {
			continue
		}
		if now < c.ScheduledTime-300 {
			continue
		}
		allArrived := true
		for _, pid := range c.Participants {
			ag := e.Agents[pid]
			if ag == nil || distPoints(ag.GridPos(), c.TargetPoint) > 3 {
				allArrived = false
				break
			}
		}
		if allArrived {
			e.IntMgr.UpdateCommitmentStatus(c.CommitmentID, interaction.CommitFulfilled)
			ev := e.Bus.Emit(now, event.PromiseFulfilled, c.Participants,
				event.Location{X: float64(c.TargetPoint.X), Y: float64(c.TargetPoint.Y), Target: c.LocationID},
				fmt.Sprintf("%s按约在%s相聚。", e.participantNames(c.Participants), c.LocationName),
				map[string]any{"commitment_id": c.CommitmentID}, nil)
			for _, s := range c.Participants {
				for _, d := range c.Participants {
					if s != d {
						e.applyAndEmitDelta(ev.EventID, s, d, "trust", e.Cfg.Social.Social.Commitments.FulfilledTrustBonus, false, "如约相聚", now)
						e.applyAndEmitDelta(ev.EventID, s, d, "affection", e.Cfg.Social.Social.Commitments.FulfilledAffectionBonus, false, "如约相聚", now)
						e.applyAndEmitDelta(ev.EventID, s, d, "reliability_trust", 0.06, false, "履约", now)
						e.applyAndEmitDelta(ev.EventID, s, d, "disappointment", -0.08, false, "如约相聚缓解失望", now)
						e.MemStore.ResolveWith(s, d, "missed_promise")
					}
				}
			}
			e.broadcastMsg("COMMITMENT_UPDATED", now, c)
			continue
		}
		if now > c.ScheduledTime+grace {
			e.IntMgr.UpdateCommitmentStatus(c.CommitmentID, interaction.CommitMissed)
			e.TodayMissedCommitments++
			waitingCount := 0
			for _, pid := range c.Participants {
				if pag := e.Agents[pid]; pag != nil && distPoints(pag.GridPos(), c.TargetPoint) <= 3 {
					waitingCount++
				}
			}
			missedReason := "both_absent"
			if waitingCount > 0 {
				missedReason = "unilateral_no_show"
			}
			ev := e.Bus.Emit(now, event.PromiseBroken, c.Participants,
				event.Location{X: float64(c.TargetPoint.X), Y: float64(c.TargetPoint.Y), Target: c.LocationID},
				fmt.Sprintf("约定未按时成行：%s（%s）。", c.Reason, c.LocationName),
				map[string]any{"commitment_id": c.CommitmentID, "missed_reason": missedReason, "waiting_count": waitingCount}, nil)
			// Only penalize when someone actually waited; mutual no-show is a schedule collision, not intentional harm
			if waitingCount == 0 {
				if e.Planning != nil {
					e.Planning.RecordFailure("both_absent")
				}
				e.broadcastMsg("COMMITMENT_UPDATED", now, c)
				continue
			}
			for _, waitingID := range c.Participants {
				wag := e.Agents[waitingID]
				if wag == nil || distPoints(wag.GridPos(), c.TargetPoint) > 3 {
					continue
				}
				for _, otherID := range c.Participants {
					if otherID == waitingID {
						continue
					}
					oag := e.Agents[otherID]
					if oag != nil && distPoints(oag.GridPos(), c.TargetPoint) > 3 {
						perceivedIntent := 0.65
						if oag.CurrentAction != nil && (oag.CurrentAction.Type == behavior.ActionSleep || oag.CurrentAction.Type == behavior.ActionEat || oag.CurrentAction.Type == behavior.ActionSeekShelter) {
							perceivedIntent = 0.25 // urgent physiological interruption lowers hostile intent attribution
							if e.Planning != nil {
								e.Planning.RecordFailure("urgent_need")
							}
						} else if e.Planning != nil {
							e.Planning.RecordFailure("task_conflict")
						}
						e.applyAndEmitDelta(ev.EventID, waitingID, otherID, "trust", e.Cfg.Social.Social.Commitments.MissedTrustPenalty, false, "对方未按约定到达", now)
						e.applyAndEmitDelta(ev.EventID, waitingID, otherID, "affection", e.Cfg.Social.Social.Commitments.MissedAffectionPenalty, false, "对方未按约定到达", now)
						e.applyAndEmitDelta(ev.EventID, waitingID, otherID, "reliability_trust", -0.12, false, "失约导致可靠性下降", now)
						e.applyAndEmitDelta(ev.EventID, waitingID, otherID, "disappointment", 0.16, false, "等待落空感到失望", now)
						e.applyAndEmitDelta(ev.EventID, waitingID, otherID, "resentment", 0.10*perceivedIntent, false, "失约产生怨恨", now)
						if e.Conflict != nil {
							rWO, _ := e.RelMgr.Get(waitingID, otherID)
							rOW, _ := e.RelMgr.Get(otherID, waitingID)
							episode := e.Conflict.TriggerOrMergeConflict(conflict.TriggerInput{
								InitiatorID:       otherID,
								ResponderID:       waitingID,
								TriggerType:       conflict.TriggerMissedPromise,
								SurfaceIssue:      fmt.Sprintf("未按约在%s相聚", c.LocationName),
								ObjectiveSeverity: 0.55,
								Ambiguity:         0.40,
								UnderlyingNeeds:   []conflict.UnderlyingNeed{conflict.NeedTrust, conflict.NeedPredictability},
								TrustAtoB:         rOW.Trust / 100.0,
								TrustBtoA:         rWO.Trust / 100.0,
								SentimentAtoB:     rOW.Affection / 100.0,
								SentimentBtoA:     rWO.Affection / 100.0,
								StressA:           oag.Emotions.Anxiety,
								StressB:           wag.Emotions.Anxiety,
								Now:               now,
							})
							if episode != nil && episode.CreatedAt == now {
								e.TodayNegativeEvents++
								e.Bus.Emit(now, event.ConflictStarted, []string{waitingID, otherID}, event.Location{Target: c.LocationID}, fmt.Sprintf("%s因%s未赴约而产生不满。", wag.Name, oag.Name), map[string]any{"episode_id": episode.ID, "trigger": "missed_promise"}, []string{ev.EventID})
							}

						}
						e.MemStore.Add(memory.SocialMemory{
							OwnerID:       waitingID,
							EventID:       ev.EventID,
							OtherAgentIDs: []string{otherID},
							Type:          "missed_promise",
							Summary:       fmt.Sprintf("%s未按约前往%s", oag.Name, c.LocationName),
							Importance:    0.70,
							Valence:       -0.60,
							CreatedAt:     now,
						})
					}
				}
			}
			e.broadcastMsg("COMMITMENT_UPDATED", now, c)
		}
	}
}

func (e *Engine) finishAndClearInteractionLocked(in *interaction.Interaction, st interaction.State, now int64, reason string) {
	finished, ok := e.IntMgr.Finish(in.ID, st, now)
	if !ok {
		return
	}
	if finished.RomanticAction != "" && e.Courtship != nil && len(finished.Participants) >= 2 {
		stageStr := "Cancelled"
		if st == interaction.StateCompleted {
			stageStr = "Completed"
		} else if st == interaction.StateFailed {
			stageStr = "Failed"
		}
		e.Courtship.RecordActionOutcome(finished.ID, stageStr, courtship.RomanticActionType(finished.RomanticAction), finished.InitiatorID, finished.Participants[1], now)
		if st == interaction.StateCompleted && finished.InvitationID == "" &&
			(finished.RomanticAction == string(courtship.ActExpressRomanticInterest) || finished.RomanticAction == string(courtship.ActProposeRomanticRelationship)) {
			e.finishDate(finished, now)
		}
	}
	if finished.InvitationID != "" {
		if st == interaction.StateCompleted {
			e.finishDate(finished, now)
		} else if st != interaction.StateRejected {
			_ = e.Courtship.CancelInvitation(finished.InvitationID)
			e.dateEvent(finished, now, "date_cancelled", "约会未能完成")
		}
	}
	if finished.PsychSexualIntent != "" && e.PsychSexual != nil && e.PsychSexual.IsActiveMode() && len(finished.Participants) >= 2 {
		if st == interaction.StateCompleted {
			e.PsychSexual.RecordExecutionOutcome("done_"+finished.ID, finished.InitiatorID, finished.Participants[1], finished.PsychSexualCausalID, finished.PsychSexualIntent, "completed", reason, now)
		} else if st != interaction.StateRejected {
			e.PsychSexual.RecordExecutionOutcome("end_"+finished.ID, finished.InitiatorID, finished.Participants[1], finished.PsychSexualCausalID, finished.PsychSexualIntent, "withdrawn", reason, now)
		}
		e.syncRuntimeToVillagePsychLocked(finished.InitiatorID)
		e.syncRuntimeToVillagePsychLocked(finished.Participants[1])
		if e.RunLogger != nil {
			if snap, ok := e.PsychSexual.GetAgentSnapshot(finished.InitiatorID); ok {
				e.logPsychRuntimeSnapshotLocked(e.Agents[finished.InitiatorID], snap, now)
			}
		}
	}
	for _, pid := range finished.Participants {
		if ag := e.Agents[pid]; ag != nil {
			ag.InteractionID = ""
			if ag.CurrentAction != nil && (ag.CurrentAction.ActionID == fmt.Sprintf("soc_%s_%s", finished.ID, pid)) {
				ag.CurrentAction = nil
			}
		}
	}
	if e.RunLogger != nil {
		e.RunLogger.LogInteraction(string(st), finished)
	}
	if st == interaction.StateCompleted {
		e.broadcastMsg("INTERACTION_COMPLETED", now, finished)
	} else {
		e.broadcastMsg("INTERACTION_CANCELLED", now, finished)
	}
	e.applyPsychsexualRelationEvolutionLocked(finished, st, now, reason)
	e.CompletePrivateActivityStageLocked(finished, st, now, reason)
}

func (e *Engine) startWalkActionLocked(ag *agent.Agent, actType behavior.ActionType, targetID string, goal config.Point, reason string, now int64, occupied map[config.Point]bool) {
	path, found := e.Pathfinder.FindPath(ag.GridPos(), goal, occupied)
	if !found {
		path, found = e.Pathfinder.FindPath(ag.GridPos(), goal, nil)
	}
	if !found {
		return
	}
	speed := ag.Appearance.WalkSpeed
	if speed <= 0 {
		speed = 1.8
	}
	segDurs := make([]float64, 0, len(path))
	totalMoveSec := 0.0
	for i := 0; i+1 < len(path); i++ {
		dx := float64(path[i+1].X - path[i].X)
		dy := float64(path[i+1].Y - path[i].Y)
		dur := math.Sqrt(dx*dx+dy*dy) / speed
		segDurs = append(segDurs, dur)
		totalMoveSec += dur
	}
	arriveTime := now + int64(math.Ceil(totalMoveSec))
	e.ActionSeq++
	act := &behavior.Action{
		ActionID:         fmt.Sprintf("act_%08d", e.ActionSeq),
		AgentID:          ag.ID,
		Type:             actType,
		Target:           targetID,
		TargetPoint:      goal,
		StartTime:        now,
		ArriveTime:       arriveTime,
		EndTime:          arriveTime + 60,
		Priority:         0.65,
		Status:           behavior.StatusRunning,
		Interruptible:    true,
		Reason:           reason,
		Path:             path,
		SegmentDurations: segDurs,
		Speed:            speed,
	}
	ag.CurrentAction = act
	e.broadcastMsg("ACTION_START", now, act)
}

func (e *Engine) updateAttractionOnEncounterLocked(obs, tgt *agent.Agent, evID string, pos, neg, rej bool, recSignal, durSec float64, now int64) {
	if e.AttrGraph == nil || !e.Cfg.Attraction.Attraction.Enabled || obs == nil || tgt == nil {
		return
	}
	var tgtGender drives.GenderIdentity = drives.GenderUnspecified
	if pstT, ok := e.Psych.GetState(tgt.ID); ok && pstT.Drives != nil && pstT.Drives.Identity != nil {
		// Only observable public gender presentation, never hidden orientation/desire
		tgtGender = pstT.Drives.Identity.GenderIdentity
	}
	st := e.AttrGraph.GetOrCreateAttraction(obs.ID, tgt.ID, tgtGender, tgt.Age > 0, tgt.Age >= 18, now)
	if st == nil {
		return
	}
	var obsBundle *drives.AgentDriveBundle
	var pCtx drives.PsychContext
	var arousal float64 = 0.35
	if pstO, ok := e.Psych.GetState(obs.ID); ok {
		obsBundle = pstO.Drives
		arousal = pstO.Mood.Arousal
		pCtx = drives.PsychContext{
			SelfEsteem:           pstO.SelfConcept.Core.SelfEsteem,
			SelfAcceptance:       pstO.SelfConcept.Core.SelfAcceptance,
			RejectionSensitivity: pstO.SelfConcept.Core.RejectionSensitivity,
			EmotionalAwareness:   pstO.SelfConcept.Core.EmotionalAwareness,
		}
	}
	// Only observable behavioral cues (never read target's hidden personality directly)
	obsTraits := map[string]float64{
		"AppearanceStyle": 0.55,
	}
	if pos {
		obsTraits["Kindness"] = 0.72
		obsTraits["Understanding"] = 0.68
	} else if neg {
		obsTraits["Kindness"] = 0.30
		obsTraits["EmotionalStability"] = 0.35
	}
	shared := float64(len(sharedStrings(obs.Likes, tgt.Likes))) / 3.0
	if shared > 1 {
		shared = 1
	}
	evValence := 0.0
	if pos {
		evValence = 0.35
	}
	if neg || rej {
		evValence = -0.45
	}
	attraction.ProcessEncounter(st, attraction.ObserverContext{
		ObserverID:      obs.ID,
		IsAdult:         obs.Age >= 18,
		Traits:          obs.Personality,
		DriveBundle:     obsBundle,
		Psych:           pCtx,
		Arousal:         arousal,
		ValueSimilarity: shared,
	}, attraction.InteractionSignal{
		EventID:             evID,
		IsPositive:          pos,
		IsNegative:          neg,
		IsMeaningful:        durSec >= 240,
		IsRejection:         rej,
		ObservedReciprocity: recSignal,
		EmotionalIntensity:  0.45,
		EmotionalValence:    evValence,
		DurationSeconds:     durSec,
		ObservedTraits:      obsTraits,
		TraitReliability:    0.45,
		WorldTime:           now,
	}, e.Cfg.Attraction)
}

func (e *Engine) participantNames(ids []string) string {
	out := ""
	for i, id := range ids {
		if i > 0 {
			out += "、"
		}
		if ag := e.Agents[id]; ag != nil {
			out += ag.Name
		} else {
			out += id
		}
	}
	return out
}

func sharedStrings(a, b []string) []string {
	var out []string
	for _, x := range a {
		for _, y := range b {
			if x == y {
				out = append(out, x)
				break
			}
		}
	}
	return out
}

func distPoints(a, b config.Point) float64 {
	dx := float64(a.X - b.X)
	dy := float64(a.Y - b.Y)
	return math.Sqrt(dx*dx + dy*dy)
}

func interactionLabel(t interaction.InteractionType) string {
	switch t {
	case interaction.TypeGreeting:
		return "打招呼"
	case interaction.TypeSmallTalk:
		return "闲聊"
	case interaction.TypeWalkTogether:
		return "一起散步"
	case interaction.TypeDrinkTeaTogether:
		return "一起喝茶"
	case interaction.TypeEatTogether:
		return "一起用餐"
	case interaction.TypeHelp:
		return "互相帮忙"
	case interaction.TypeComfort:
		return "安慰"
	case interaction.TypeArgue:
		return "争执"
	case interaction.TypeApologize:
		return "道歉"
	case interaction.TypeGroupTalk:
		return "多人交谈"
	case interaction.TypeExpressInterest:
		return "约会"
	case interaction.TypePsychProbe:
		return "试探交流"
	case interaction.TypePsychIntimacy:
		return "亲密互动"
	default:
		return string(t)
	}
}

func mapInteractionToAction(t interaction.InteractionType) behavior.ActionType {
	switch t {
	case interaction.TypeGreeting:
		return behavior.ActionGreet
	case interaction.TypeWalkTogether:
		return behavior.ActionWalkTogether
	case interaction.TypeDrinkTeaTogether:
		return behavior.ActionDrinkTeaTogether
	case interaction.TypeHelp:
		return behavior.ActionHelp
	case interaction.TypeComfort:
		return behavior.ActionComfort
	case interaction.TypeArgue:
		return behavior.ActionArgue
	case interaction.TypeApologize:
		return behavior.ActionApologize
	case interaction.TypeExpressInterest, interaction.TypePsychProbe, interaction.TypePsychIntimacy:
		return behavior.ActionExpressInterest
	default:
		return behavior.ActionSmallTalk
	}
}

// stepPsychSexualShadowLocked advances the Phase 3.7A-1 Psychosexual Runtime in Shadow Mode
// using strictly observable / actor-owned inputs without altering Utility AI or RNG.
func (e *Engine) stepPsychSexualShadowLocked(now int64, dayChanged bool) {
	if dayChanged {
		day := e.Clock.Day() - 1
		if day < 1 {
			day = 1
		}
		e.PsychSexual.RecordDailySnapshot(day, now)
	}

	// Reliable monotonic event cursor instead of fixed-window Recent(30)
	negByAgent := make(map[string][]psychsexualadapter.NegativeStimulusEvent)
	lastSeq := e.PsychSexual.GetLastEventSeq()
	maxSeq := lastSeq
	for _, ev := range e.Bus.Since(lastSeq) {
		if ev.Sequence > maxSeq {
			maxSeq = ev.Sequence
		}
		var intensity float64
		switch ev.EventType {
		case event.ConflictStarted, event.PromiseBroken:
			intensity = 0.45
		case event.InvitationRejected:
			intensity = 0.30
		default:
			continue
		}
		for _, aid := range ev.ActorIDs {
			negByAgent[aid] = append(negByAgent[aid], psychsexualadapter.NegativeStimulusEvent{
				EventID:     ev.EventID,
				Intensity:   intensity,
				InputSource: "WorldEvent:" + string(ev.EventType),
			})
		}
	}
	if maxSeq > lastSeq {
		e.PsychSexual.SetLastEventSeq(maxSeq)
	}

	for _, id := range e.AgentOrder {
		ag := e.Agents[id]
		if ag == nil || ag.Age < e.PsychSexual.MinAdultAge {
			continue
		}

		p := e.Perceptions[id]
		nearby := len(p.VisibleAgents)
		privacy := 0.25
		privSrc := "Environment:Outdoors"
		if ag.Indoors {
			privacy = 0.70
			privSrc = "Environment:IndoorsPublic"
			if ag.BuildingID == ag.HomeID {
				privacy = 0.90
				privSrc = "Environment:OwnHome"
			}
		}
		if nearby > 0 {
			adj := 0.08 * float64(nearby)
			if adj > 0.40 {
				adj = 0.40
			}
			privacy -= adj
			if privacy < 0.05 {
				privacy = 0.05
			}
		}

		const maxPsychTargets = 5
		seenTargets := make(map[string]bool)
		var targets []psychsexualadapter.TargetObservation
		addTarget := func(tgtID string, srcTag string) {
			if len(targets) >= maxPsychTargets || seenTargets[tgtID] || tgtID == id {
				return
			}
			tgtAg := e.Agents[tgtID]
			if tgtAg == nil || tgtAg.Age < e.PsychSexual.MinAdultAge {
				return
			}
			seenTargets[tgtID] = true

			sexCue := 0.25
			cueSrc := "Default"
			if e.AttrGraph != nil {
				if attr, ok := e.AttrGraph.GetAttraction(id, tgtID); ok && attr != nil {
					if val := attr.Dim("Sexual"); val > sexCue {
						sexCue = val
						cueSrc = "Attraction"
					}
				}
			}

			reciprocity := 0.35
			recSrc := "Default"
			var missing []string
			if e.RelCog != nil {
				if rc, ok := e.RelCog.GetDirection(id, tgtID); ok && rc != nil {
					if rc.MetaPerception.BelievedTargetAffection > 0 {
						reciprocity = math.Max(0, math.Min(1, rc.MetaPerception.BelievedTargetAffection))
						recSrc = "RelCog"
					} else {
						missing = append(missing, "uninitialized_rel_cognition")
					}
				} else {
					missing = append(missing, "no_rel_cognition")
				}
			} else {
				missing = append(missing, "rel_cog_unavailable")
			}

			trustVal := 0.35
			trustSrc := "Default"
			if e.RelMgr != nil {
				if r, ok := e.RelMgr.Get(id, tgtID); ok {
					// Normalize RelMgr.Trust [-100, 100] (0=stranger) to [0, 1]
					if r.Trust >= 0 {
						trustVal = math.Max(0, math.Min(1, 0.35+r.Trust/100.0*0.65))
					} else {
						trustVal = math.Max(0, math.Min(1, 0.35+r.Trust/100.0*0.35))
					}
					trustSrc = "RelMgr"
				} else {
					missing = append(missing, "no_rel_trust")
				}
			}

			targets = append(targets, psychsexualadapter.TargetObservation{
				TargetID:             tgtID,
				TargetAge:            tgtAg.Age,
				SexCue:               sexCue,
				PerceivedReciprocity: reciprocity,
				Trust:                trustVal,
				HasCostumeCue:        false,
				HasFetishCue:         false,
				OffloadCue:           0.0,
				InputSource:          fmt.Sprintf("%s+%s+%s+%s", srcTag, cueSrc, recSrc, trustSrc),
				InputMissingReasons:  missing,
			})
		}

		for _, tgtID := range p.VisibleAgents {
			addTarget(tgtID, "Perception")
		}
		if len(targets) < maxPsychTargets && e.RelMgr != nil {
			rels := e.RelMgr.ForAgent(id)
			sort.Slice(rels, func(i, j int) bool {
				si := rels[i].Affection + rels[i].Attraction*0.8 + rels[i].Trust*0.2
				sj := rels[j].Affection + rels[j].Attraction*0.8 + rels[j].Trust*0.2
				if si != sj {
					return si > sj
				}
				return rels[i].TargetID < rels[j].TargetID
			})
			for _, r := range rels {
				if r.Familiarity > 0.2 || r.Affection > 0.1 {
					addTarget(r.TargetID, "Relationship")
				}
			}
		}

		e.PsychSexual.StepAgent(psychsexualadapter.WorldAgentContext{
			Agent:         ag,
			WorldTime:     now,
			Privacy:       privacy,
			PrivacySource: privSrc,
			NegEvents:     negByAgent[id],
			Targets:       targets,
		})
		if e.RunLogger != nil {
			if snap, ok := e.PsychSexual.GetAgentSnapshot(id); ok {
				e.logPsychRuntimeSnapshotLocked(ag, snap, now)
			}
		}
	}
}

func (e *Engine) agentName(id string) string {
	if ag, ok := e.Agents[id]; ok && ag != nil {
		return ag.Name
	}
	return id
}

func (e *Engine) logVillagePsychDirectiveLocked(ag *agent.Agent, targetID string, dir psychsexual.PsychDirective, now int64) {
	if e.RunLogger == nil || ag == nil {
		return
	}
	var ses, sis1, sis2, aPhys, aFree, uFan, uAct float64
	if sum, ok := e.VillagePsych.GetAgentSummary(ag.ID); ok {
		ses, _ = sum["ses"].(float64)
		sis1, _ = sum["curr_sis1"].(float64)
		sis2, _ = sum["curr_sis2"].(float64)
		aPhys, _ = sum["a_phys"].(float64)
		aFree, _ = sum["a_free"].(float64)
		uFan, _ = sum["u_fan"].(float64)
		uAct, _ = sum["u_act"].(float64)
	}
	e.RunLogger.LogPsych(PsychLogEntry{
		WorldTime:      now,
		AgentID:        ag.ID,
		AgentName:      ag.Name,
		TargetID:       targetID,
		Source:         "village_adapter",
		SES:            ses,
		SIS1:           sis1,
		SIS2:           sis2,
		APhys:          aPhys,
		AFree:          aFree,
		UFan:           uFan,
		UAct:           uAct,
		ShameMode:      string(dir.ShameMode),
		Dependence:     dir.Dependence,
		SelectedAction: string(dir.Action),
		ConcreteID:     dir.ConcreteID,
		BlockReason:    string(dir.BlockReason),
		EvoEvent:       dir.EvoEvent,
		Emotions: map[string]float64{
			"joy": ag.Emotions.Joy, "sadness": ag.Emotions.Sadness, "anxiety": ag.Emotions.Anxiety,
			"fear": ag.Emotions.Fear, "loneliness": ag.Emotions.Loneliness, "anger": ag.Emotions.Anger,
			"curiosity": ag.Emotions.Curiosity, "calm": ag.Emotions.Calm,
		},
		Summary: dir.StageSummary,
	})
}

func (e *Engine) logPsychRuntimeSnapshotLocked(ag *agent.Agent, snap map[string]any, now int64) {
	if e.RunLogger == nil || ag == nil || snap == nil {
		return
	}
	f := func(k string) float64 { v, _ := snap[k].(float64); return v }
	s := func(k string) string { v, _ := snap[k].(string); return v }
	e.RunLogger.LogPsych(PsychLogEntry{
		WorldTime:      now,
		AgentID:        ag.ID,
		AgentName:      ag.Name,
		Source:         "runtime",
		SES:            f("ses"),
		SIS1:           f("sis1"),
		SIS2:           f("sis2"),
		APhys:          f("a_phys"),
		AFree:          f("a_free"),
		UFan:           f("u_fan"),
		UAct:           f("u_act"),
		ShameMode:      s("shame_mode"),
		Dependence:     f("dependence"),
		SelectedAction: s("last_action"),
		BlockReason:    s("block_reason"),
		Emotions: map[string]float64{
			"joy": ag.Emotions.Joy, "sadness": ag.Emotions.Sadness, "anxiety": ag.Emotions.Anxiety,
			"fear": ag.Emotions.Fear, "loneliness": ag.Emotions.Loneliness, "anger": ag.Emotions.Anger,
			"curiosity": ag.Emotions.Curiosity, "calm": ag.Emotions.Calm,
		},
	})
}

func (e *Engine) syncRuntimeToVillagePsychLocked(agentID string) {
	if e.PsychSexual == nil || e.VillagePsych == nil {
		return
	}
	if st, ok := e.PsychSexual.GetAgentStateCopy(agentID); ok {
		e.VillagePsych.SyncAgentState(agentID, st)
	}
}

func (e *Engine) syncVillagePsychToRuntimeLocked(agentID string) {
	if e.PsychSexual == nil || e.VillagePsych == nil {
		return
	}
	if st, ok := e.VillagePsych.GetAgentState(agentID); ok {
		e.PsychSexual.SyncFromExternalState(agentID, st)
	}
}
