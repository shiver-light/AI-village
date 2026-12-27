package app

import (
	"fmt"

	"between-mountains/engine/internal/event"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/memory"
)

// schedulePsychsexualFollowUpLocked records positive probe memory and negotiates
// a deferred private-space meeting commitment only if BOTH parties independently agree.
func (e *Engine) schedulePsychsexualFollowUpLocked(in *interaction.Interaction, aID, bID string, satA, satB float64, now int64) {
	if in == nil || in.Type != interaction.TypePsychProbe || satA <= 0.15 || satB <= 0.15 {
		return
	}
	agA, agB := e.Agents[aID], e.Agents[bID]
	if agA == nil || agB == nil {
		return
	}
	if e.MemStore != nil {
		e.MemStore.Add(memory.SocialMemory{
			OwnerID:       aID,
			OtherAgentIDs: []string{bID},
			Type:          "psych_probe_positive",
			Summary:       fmt.Sprintf("与%s的试探交流氛围融洽", agB.Name),
			Valence:       satA,
			CreatedAt:     now,
		})
		e.MemStore.Add(memory.SocialMemory{
			OwnerID:       bID,
			OtherAgentIDs: []string{aID},
			Type:          "psych_probe_positive",
			Summary:       fmt.Sprintf("与%s的试探交流氛围融洽", agA.Name),
			Valence:       satB,
			CreatedAt:     now,
		})
	}
	if !e.FollowUpPlanningEnabled || e.IntMgr == nil || agB.HomeID == "" {
		return
	}
	// Bilateral negotiation: target bID must independently agree before confirming commitment
	if e.PsychSexual != nil && e.PsychSexual.IsActiveMode() {
		if okB, rej := e.PsychSexual.EvaluateTargetResponse(bID, aID, "Probe", now); !okB {
			e.Bus.Emit(now, event.InvitationRejected, []string{bID, aID},
				event.Location{Target: agB.HomeID},
				fmt.Sprintf("%s暂不愿约定后续独处小聚（%s）。", agB.Name, rej),
				map[string]any{"reason": rej}, nil)
			return
		}
	}
	if e.Conflict != nil && e.Conflict.UtilityBonusForConflictAction(bID, aID) < -0.35 {
		return
	}
	if agB.Needs.Energy < 0.25 || agB.Needs.Solitude < 0.22 {
		return
	}
	// Avoid duplicating pending commitments between the same pair
	for _, c := range e.IntMgr.PendingCommitmentsFor(aID) {
		for _, pid := range c.Participants {
			if pid == bID {
				return
			}
		}
	}
	tgt, ok := e.Map.GetTarget(agB.HomeID)
	if !ok {
		return
	}
	schedAt := now + 5400 // 1.5h later
	cmt := e.IntMgr.CreateCommitment(
		aID,
		[]string{aID, bID},
		agB.HomeID,
		e.targetName(agB.HomeID),
		tgt.Entrance,
		schedAt,
		900,
		0.68,
		fmt.Sprintf("约定稍后前往%s小聚延续交流", e.targetName(agB.HomeID)),
		now,
	)
	if cmt != nil {
		e.Bus.Emit(now, event.PromiseCreated, []string{aID, bID},
			event.Location{Target: agB.HomeID},
			fmt.Sprintf("%s与%s协商约定稍后在%s小聚。", agA.Name, agB.Name, e.targetName(agB.HomeID)),
			map[string]any{"commitment_id": cmt.CommitmentID, "scheduled_at": schedAt}, nil)
	}
}

// ReviewPendingCommitmentsLocked dynamically withdraws pending commitments if either party
// enters ShameBroken, develops a conflict, or loses sufficient trust before the scheduled time.
func (e *Engine) ReviewPendingCommitmentsLocked(now int64) {
	if e.IntMgr == nil {
		return
	}
	for _, c := range e.IntMgr.AllCommitments() {
		if c == nil || (c.Status != interaction.CommitProposed && c.Status != interaction.CommitAccepted) || len(c.Participants) < 2 {
			continue
		}
		aID, bID := c.Participants[0], c.Participants[1]
		withdrawReason := ""
		for _, pid := range c.Participants {
			if e.PsychSexual != nil {
				if snap, ok := e.PsychSexual.GetAgentSnapshot(pid); ok {
					if sm, _ := snap["shame_mode"].(string); sm == "Broken" {
						withdrawReason = "心理防线受挫撤回约定"
						break
					}
				}
			}
		}
		if withdrawReason == "" && e.Conflict != nil &&
			(e.Conflict.UtilityBonusForConflictAction(aID, bID) < -0.40 || e.Conflict.UtilityBonusForConflictAction(bID, aID) < -0.40) {
			withdrawReason = "关系冲突撤回约定"
		}
		if withdrawReason != "" {
			e.IntMgr.UpdateCommitmentStatus(c.CommitmentID, interaction.CommitCancelled)
			e.Bus.Emit(now, event.PromiseBroken, c.Participants,
				event.Location{Target: c.LocationID},
				fmt.Sprintf("%s与%s的约定已动态撤回（%s）。", e.agentName(aID), e.agentName(bID), withdrawReason),
				map[string]any{"commitment_id": c.CommitmentID, "reason": withdrawReason}, nil)
		}
	}
}
