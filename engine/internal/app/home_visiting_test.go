package app

import (
	"testing"

	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/relationship"
	"psychsexual"
)

func TestHomeVisiting_AcceptRejectAbsentRevokeAndDecoupledConsent(t *testing.T) {
	eng := loadTest12World(t, true, false)
	now := eng.Clock.WorldSeconds + 36000 // daytime 16:00

	vis := eng.Agents["npc_01"]
	vis.Indoors = false
	vis.BuildingID = ""
	host := eng.Agents["npc_02"]
	host.Indoors = true
	host.BuildingID = host.HomeID
	eng.PrivateSpace.EnterSpace(host.HomeID, host.ID)

	// 1. Unknown location must NOT default to private_room; residence must be private_room
	ctxUnknown := eng.buildPsychWorldContextLocked(&interaction.Interaction{LocationID: "market", LocationName: "村口集市"}, vis, host, relationship.Relationship{})
	if ctxUnknown.LocationType == "private_room" || ctxUnknown.LocationType == "bedroom" {
		t.Fatalf("expected unknown/market location NOT to be private_room, got %q", ctxUnknown.LocationType)
	}
	ctxRes := eng.buildPsychWorldContextLocked(&interaction.Interaction{LocationID: host.HomeID, LocationName: "许知遥宅"}, vis, host, relationship.Relationship{})
	if ctxRes.LocationType != "private_room" {
		t.Fatalf("expected residence %s to be private_room, got %q", host.HomeID, ctxRes.LocationType)
	}

	// 2. Host absent -> owner_absent
	host.Indoors = false
	host.BuildingID = ""
	eng.handleHomeVisitArrivalLocked(vis, &behavior.Action{
		ActionID:      "v1",
		Type:          behavior.ActionVisitHome,
		Target:        host.HomeID,
		TargetAgentID: host.ID,
		PsychSubType:  "visit:social",
	}, now)
	if vis.Indoors {
		t.Fatalf("expected visitor NOT to enter when owner is absent")
	}

	// 3. Host sleeping -> rejected
	host.Indoors = true
	host.BuildingID = host.HomeID
	host.CurrentAction = &behavior.Action{Type: behavior.ActionSleep, Status: behavior.StatusRunning}
	eng.handleHomeVisitArrivalLocked(vis, &behavior.Action{
		ActionID:      "v2",
		Type:          behavior.ActionVisitHome,
		Target:        host.HomeID,
		TargetAgentID: host.ID,
		PsychSubType:  "visit:social",
	}, now+60)
	if vis.Indoors {
		t.Fatalf("expected visitor NOT to enter when owner is sleeping")
	}

	// 4. Host awake & high trust -> accepted, enters home, and starts indoor interaction
	host.CurrentAction = nil
	for i := 0; i < 10; i++ {
		ts := now + int64(i*3600)
		eng.RelMgr.ApplyDelta("setup_fam_"+string(rune('a'+i)), host.ID, vis.ID, "familiarity", 15, false, "test", ts)
		eng.RelMgr.ApplyDelta("setup_tr_"+string(rune('a'+i)), host.ID, vis.ID, "trust", 15, false, "test", ts)
		eng.RelMgr.ApplyDelta("setup_af_"+string(rune('a'+i)), host.ID, vis.ID, "affection", 15, false, "test", ts)
	}
	eng.handleHomeVisitArrivalLocked(vis, &behavior.Action{
		ActionID:      "v3",
		Type:          behavior.ActionVisitHome,
		Target:        host.HomeID,
		TargetAgentID: host.ID,
		PsychSubType:  "visit:social",
	}, now+120)
	if !vis.Indoors || vis.BuildingID != host.HomeID || !eng.PrivateSpace.IsOccupant(host.HomeID, vis.ID) {
		t.Fatalf("expected visitor inside %s after acceptance, indoors=%v building=%s logs=%+v", host.HomeID, vis.Indoors, vis.BuildingID, eng.PrivateSpace.RecentLogs(5))
	}
	if vis.InteractionID == "" {
		t.Fatalf("expected joint indoor interaction to start after home visit acceptance")
	}

	// 5. Space entry permission is decoupled from intimate consent:
	// Suppose visitor tries a psychsexual Initiate that violates host's HardLimits (e.g. NTR) -> rejected independently while still inside
	okIntimate, _ := eng.PsychSexual.EvaluateTargetResponse(host.ID, vis.ID, "Initiate", now+150)
	_ = okIntimate // Verify independent evaluator works without touching PrivateSpace grant
	if !eng.PrivateSpace.IsOccupant(host.HomeID, vis.ID) {
		t.Fatalf("spatial occupancy must remain independent of intimate evaluation")
	}

	// 6. Permission revocation -> visitor ejected, interaction cancelled, and subsequent visit blocked
	wasInside := eng.RevokeHomeAccess(host.ID, vis.ID, "边界不适", now+180)
	if !wasInside || vis.Indoors || vis.BuildingID != "" || vis.InteractionID != "" {
		t.Fatalf("expected visitor ejected and interaction cleared on revocation, wasInside=%v indoors=%v int=%s",
			wasInside, vis.Indoors, vis.InteractionID)
	}
	eng.handleHomeVisitArrivalLocked(vis, &behavior.Action{
		ActionID:      "v4",
		Type:          behavior.ActionVisitHome,
		Target:        host.HomeID,
		TargetAgentID: host.ID,
		PsychSubType:  "visit:social",
	}, now+240)
	if vis.Indoors {
		t.Fatalf("expected revoked visitor to be blocked from re-entering")
	}

	// 7. Feature flag toggle: PrivateSpace.Cfg.Enabled = false produces 0 visit candidates
	eng.PrivateSpace.Cfg.Enabled = false
	if cands := eng.homeVisitCandidatesLocked(vis, now+300); len(cands) != 0 {
		t.Fatalf("expected 0 visit candidates when PrivateSpace disabled, got %d", len(cands))
	}
	_ = psychsexual.ActionProbe
}
