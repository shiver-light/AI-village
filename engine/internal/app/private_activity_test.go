package app

import (
	"testing"

	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/privatespace"
	"between-mountains/engine/internal/psychsexualadapter"
	"between-mountains/engine/internal/storage"
)

func TestPrivateActivity_MultiStageConsentPersistenceAndDeterminism(t *testing.T) {
	eng := loadTest12World(t, true, false)
	now := eng.Clock.WorldSeconds + 36000

	vis := eng.Agents["npc_01"]
	host := eng.Agents["npc_02"]
	vis.Indoors = false
	vis.BuildingID = ""
	host.Indoors = true
	host.BuildingID = host.HomeID
	host.CurrentAction = nil
	eng.PrivateSpace.EnterSpace(host.HomeID, host.ID)

	for i := 0; i < 10; i++ {
		ts := now + int64(i*3600)
		eng.RelMgr.ApplyDelta("pa_fam_"+string(rune('a'+i)), host.ID, vis.ID, "familiarity", 15, false, "test", ts)
		eng.RelMgr.ApplyDelta("pa_tr_"+string(rune('a'+i)), host.ID, vis.ID, "trust", 15, false, "test", ts)
		eng.RelMgr.ApplyDelta("pa_af_"+string(rune('a'+i)), host.ID, vis.ID, "affection", 15, false, "test", ts)
	}

	// 1. Evaluate all 6 joint activity candidates & hunger-driven shared_meal boost
	vis.Needs.Hunger = 0.12
	sessTmp := &privatespace.VisitSession{SessionID: "tmp", SpaceID: host.HomeID, HostID: host.ID, VisitorID: vis.ID}
	candsHunger := eng.EvaluatePrivateActivityCandidatesLocked(host, vis, sessTmp, now)
	if len(candsHunger) != 6 {
		t.Fatalf("expected 6 joint activity candidates for adults, got %d", len(candsHunger))
	}
	if candsHunger[0].Type != privatespace.ActSharedMeal {
		t.Fatalf("expected ActSharedMeal to win under low hunger, got %s", candsHunger[0].Type)
	}

	// 2. Minor age gate blocks ActAbstractIntimacy
	origAge := host.Age
	host.Age = 16
	candsMinor := eng.EvaluatePrivateActivityCandidatesLocked(host, vis, sessTmp, now)
	for _, c := range candsMinor {
		if c.Type == privatespace.ActAbstractIntimacy {
			t.Fatalf("expected ActAbstractIntimacy excluded for minor host")
		}
	}
	host.Age = origAge

	// 3. Multi-stage continuous visit (Stage 1 -> complete -> Stage 2 -> Stage 3 -> autonomous leave)
	vis.Needs.Hunger = 0.85
	eng.PsychSexual.StepAgent(psychsexualadapter.WorldAgentContext{
		Agent:     vis,
		WorldTime: now,
		Privacy:   0.95,
		Targets: []psychsexualadapter.TargetObservation{
			{TargetID: host.ID, TargetAge: host.Age, SexCue: 0.90, PerceivedReciprocity: 0.85, Trust: 0.85, SourceEventID: "pa_stim"},
		},
	})
	eng.handleHomeVisitArrivalLocked(vis, &behavior.Action{
		ActionID:      "pa_v1",
		Type:          behavior.ActionVisitHome,
		Target:        host.HomeID,
		TargetAgentID: host.ID,
		PsychSubType:  "visit:social",
	}, now)

	sess := eng.PrivateSpace.ActiveSessionForVisitor(vis.ID)
	if sess == nil || sess.StageCount != 1 || vis.InteractionID == "" {
		t.Fatalf("expected active VisitSession stage 1, got sess=%+v int=%s", sess, vis.InteractionID)
	}

	// Complete stages 1, 2, 3 -> autonomous exit after stage 3
	for stage := 1; stage <= 3; stage++ {
		var curIn *interaction.Interaction
		for _, in := range eng.IntMgr.ActiveList() {
			if in.ID == vis.InteractionID {
				curIn = in
				break
			}
		}
		if curIn == nil {
			t.Fatalf("stage %d expected active interaction %s", stage, vis.InteractionID)
		}
		eng.finishAndClearInteractionLocked(curIn, interaction.StateCompleted, now+int64(stage*600), "stage_done")
	}
	if sess.State != "ended" || vis.Indoors || vis.InteractionID != "" {
		t.Fatalf("expected autonomous leave after 3 stages, state=%s indoors=%v int=%s", sess.State, vis.Indoors, vis.InteractionID)
	}

	// 4. Snapshot save & restore persistence check
	store, err := storage.OpenSQLite(":memory:")
	if err != nil {
		t.Fatalf("OpenSQLite failed: %v", err)
	}
	defer store.Close()
	eng.Store = store
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot failed: %v", err)
	}
	snap, err := store.LoadLatestSnapshot(eng.Cfg.World.World.ID)
	if err != nil || snap == nil || len(snap.PrivateSpaceJSON) == 0 {
		t.Fatalf("expected PrivateSpaceJSON in saved snapshot, err=%v", err)
	}
	eng2 := loadTest12World(t, true, false)
	if err := eng2.restoreSnapshot(snap); err != nil {
		t.Fatalf("restoreSnapshot failed: %v", err)
	}
	restored := eng2.PrivateSpace.RecentSessions(5)
	if len(restored) == 0 || len(restored[0].Activities) < 3 {
		t.Fatalf("expected restored VisitSession with >=3 activity records, got %+v", restored)
	}
}
