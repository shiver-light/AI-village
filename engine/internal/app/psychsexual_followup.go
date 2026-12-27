package app

import (
	"fmt"

	"between-mountains/engine/internal/event"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/memory"
)

// schedulePsychsexualFollowUpLocked records positive probe memory and optionally schedules
// a deferred private-space meeting commitment without bypassing visit permission or consent.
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
			fmt.Sprintf("%s与%s约定稍后在%s小聚。", agA.Name, agB.Name, e.targetName(agB.HomeID)),
			map[string]any{"commitment_id": cmt.CommitmentID, "scheduled_at": schedAt}, nil)
	}
}
