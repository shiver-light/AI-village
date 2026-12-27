package app

import (
	"testing"

	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/living"
	"between-mountains/engine/internal/relcognition"
	"between-mountains/engine/internal/storage"
)

func TestLivingArrangement_TransitionsSleepLocationGapAndPersistence(t *testing.T) {
	eng := loadTest12World(t, true, false)
	now := eng.Clock.WorldSeconds + 36000

	vis := eng.Agents["npc_01"]
	host := eng.Agents["npc_02"]

	// 1. Single interaction or low trust must NOT auto-create cohabitation
	decEarly := eng.RequestLivingTransitionLocked(vis.ID, host.ID, living.ModeCohabiting, host.HomeID, "early_try", now)
	if decEarly.Accepted {
		t.Fatalf("expected cohabitation rejected without sufficient interactions/trust")
	}

	// Build mutual trust, 3 shared interactions, and confirmed RomanticPartner
	for i := 0; i < 12; i++ {
		ts := now + int64(i*3600)
		eng.RelMgr.ApplyDelta("lv_fam_"+string(rune('a'+i)), host.ID, vis.ID, "familiarity", 15, false, "test", ts)
		eng.RelMgr.ApplyDelta("lv_tr_"+string(rune('a'+i)), host.ID, vis.ID, "trust", 15, false, "test", ts)
		eng.RelMgr.ApplyDelta("lv_af_"+string(rune('a'+i)), host.ID, vis.ID, "affection", 15, false, "test", ts)
		eng.RelMgr.ApplyDelta("lv_fam2_"+string(rune('a'+i)), vis.ID, host.ID, "familiarity", 15, false, "test", ts)
		eng.RelMgr.ApplyDelta("lv_tr2_"+string(rune('a'+i)), vis.ID, host.ID, "trust", 15, false, "test", ts)
		eng.RelMgr.ApplyDelta("lv_af2_"+string(rune('a'+i)), vis.ID, host.ID, "affection", 15, false, "test", ts)
	}
	for i := 0; i < 3; i++ {
		in, err := eng.IntMgr.Propose(interaction.TypeSmallTalk, vis.ID, []string{host.ID}, host.HomeID, "许知遥宅", host.GridPos(), 2, "shared", now+int64(i*100))
		if err != nil {
			t.Fatalf("Propose failed: %v", err)
		}
		eng.IntMgr.Accept(in.ID, now+int64(i*100))
		eng.IntMgr.Finish(in.ID, interaction.StateCompleted, now+int64(i*100+50))
	}
	if dir, ok := eng.RelCog.GetDirection(vis.ID, host.ID); ok {
		dir.Identity.AddRomantic(relcognition.RomanticPartner)
	}

	// 2. Sleepover -> Cohabiting accepted
	decSleep := eng.RequestLivingTransitionLocked(vis.ID, host.ID, living.ModeSleepover, host.HomeID, "留宿约定", now+1000)
	if !decSleep.Accepted || decSleep.NewMode != living.ModeSleepover {
		t.Fatalf("expected sleepover accepted, got %+v", decSleep)
	}
	decCohab := eng.RequestLivingTransitionLocked(vis.ID, host.ID, living.ModeCohabiting, host.HomeID, "共同生活", now+2000)
	if !decCohab.Accepted || decCohab.NewMode != living.ModeCohabiting {
		t.Fatalf("expected cohabiting accepted, got %+v", decCohab)
	}
	eng.Living.AddAgreement(vis.ID, host.ID, "cohabitation", now+2000)

	// 3. Living arrangement must affect sleep location in Utility AI
	vis.Needs.Energy = 0.05
	vis.CurrentAction = nil
	vis.Indoors = false
	vis.BuildingID = ""
	eng.decideNextActionLocked(vis, now+2100, nil)
	if vis.CurrentAction == nil || vis.CurrentAction.Type != behavior.ActionSleep || vis.CurrentAction.Target != host.HomeID {
		t.Fatalf("expected cohabiting agent to sleep at shared home %s, got %+v", host.HomeID, vis.CurrentAction)
	}

	// 4. Snapshot persistence & restore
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
	if err != nil || snap == nil || len(snap.LivingJSON) == 0 {
		t.Fatalf("expected LivingJSON in snapshot, err=%v", err)
	}
	eng2 := loadTest12World(t, true, false)
	if err := eng2.restoreSnapshot(snap); err != nil {
		t.Fatalf("restoreSnapshot failed: %v", err)
	}
	if hid, _, mode, ok := eng2.Living.EffectiveHomeFor(vis.ID); !ok || mode != living.ModeCohabiting || hid != host.HomeID {
		t.Fatalf("expected restored cohabiting state at %s, got mode=%s hid=%s ok=%v", host.HomeID, mode, hid, ok)
	}

	// 5. Expectation gap -> temporary separation -> restore independent
	sep, gap := eng.RecordLivingExpectationGapLocked(vis.ID, host.ID, 0.50, "爽约导致预期落差", now+3000)
	if !sep || gap < 0.45 {
		t.Fatalf("expected separation on high expectation gap, sep=%v gap=%v", sep, gap)
	}
	if _, _, _, ok := eng.Living.EffectiveHomeFor(vis.ID); ok {
		t.Fatalf("expected shared home cleared after separation")
	}
	decIndep := eng.RequestLivingTransitionLocked(vis.ID, host.ID, living.ModeIndependent, "", "恢复独立居住", now+4000)
	if !decIndep.Accepted || decIndep.NewMode != living.ModeIndependent {
		t.Fatalf("expected restore independent accepted, got %+v", decIndep)
	}
}

func TestLivingArrangement_LongTermSimulation(t *testing.T) {
	eng := loadTest12World(t, true, false)
	eng.RunHeadlessDays(3)
	if eng.Living == nil || !eng.Living.Cfg.Enabled {
		t.Fatalf("expected Living manager active during 3-day simulation")
	}
}
