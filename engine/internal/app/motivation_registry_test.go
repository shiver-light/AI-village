package app

import (
	"path/filepath"
	"testing"

	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/motivation"
)

func TestMotivationRegistry_DefaultConfigFileLoad(t *testing.T) {
	cfg, err := config.LoadAll(filepath.Join("..", "..", ".."))
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	if cfg.Motivation.Motivation.Preset == "" && len(cfg.Motivation.Motivation.Modules) != 8 {
		t.Fatalf("expected non-empty preset or 8 modules in configs/motivation.yaml, got preset=%q modules=%d",
			cfg.Motivation.Motivation.Preset, len(cfg.Motivation.Motivation.Modules))
	}
}

func TestMotivationRegistry_ConfigOverridesAndDependencies(t *testing.T) {
	reg := motivation.NewRegistry()

	// Default: all 8 modules active at weight 1.0
	for _, id := range motivation.AllModuleIDs() {
		m, w, blk := reg.Resolve("npc_01", id)
		if m != motivation.ModeActive || w != 1.0 || blk {
			t.Fatalf("expected default %s active/1.0, got %s/%v/blk=%v", id, m, w, blk)
		}
	}

	// Agent override
	if err := reg.SetAgentOverride("npc_01", motivation.ModWork, motivation.ModeShadow, 0.5); err != nil {
		t.Fatalf("SetAgentOverride failed: %v", err)
	}
	if m, w, _ := reg.Resolve("npc_01", motivation.ModWork); m != motivation.ModeShadow || w != 0.5 {
		t.Fatalf("expected npc_01 override shadow/0.5, got %s/%v", m, w)
	}
	if m, _, _ := reg.Resolve("npc_02", motivation.ModWork); m != motivation.ModeActive {
		t.Fatalf("expected npc_02 unaffected (active), got %s", m)
	}
	reg.ClearAgentOverride("npc_01", motivation.ModWork)

	// Dependency: turning off ModSocial downgrades ModRomance to Shadow with depBlocked=true
	if err := reg.SetWorldModule(motivation.ModSocial, motivation.ModeOff, 1.0); err != nil {
		t.Fatalf("SetWorldModule failed: %v", err)
	}
	m, _, blk := reg.Resolve("npc_01", motivation.ModRomance)
	if m != motivation.ModeShadow || !blk {
		t.Fatalf("expected ModRomance downgraded to shadow & depBlocked when ModSocial=off, got %s blk=%v", m, blk)
	}

	// Alias "romantic" must map to ModRomance, and unknown modules must default to ModeOff
	mAlias, _, blkAlias := reg.Resolve("npc_01", "romantic")
	if mAlias != motivation.ModeShadow || !blkAlias {
		t.Fatalf("expected romantic alias to match ModRomance, got %s blk=%v", mAlias, blkAlias)
	}
	mUnk, wUnk, blkUnk := reg.Resolve("npc_01", "unknown_mod_xyz")
	if mUnk != motivation.ModeOff || wUnk != 0 || !blkUnk {
		t.Fatalf("expected unknown module to default to ModeOff/0/blocked, got %s/%v/%v", mUnk, wUnk, blkUnk)
	}
}

func TestMotivationRegistry_AllOffFallbackAndShadowIsolation(t *testing.T) {
	eng := loadTest12World(t, true, false)
	if err := eng.Motivation.ApplyPreset("shadow_non_physiology"); err != nil {
		t.Fatalf("ApplyPreset failed: %v", err)
	}
	// Also turn off physiology so zero modules are active -> must trigger ActionIdle fallback
	_ = eng.Motivation.SetWorldModule(motivation.ModPhysiology, motivation.ModeOff, 1.0)

	ag := eng.Agents["npc_01"]
	ag.CurrentAction = nil
	eng.decideNextActionLocked(ag, eng.Clock.WorldSeconds+36000, nil)
	if ag.CurrentAction == nil || ag.CurrentAction.Type != behavior.ActionIdle {
		t.Fatalf("expected ActionIdle fallback when all modules off/shadow, got %+v", ag.CurrentAction)
	}
	comps := eng.Motivation.RecentCompetitions(5)
	if len(comps) == 0 || !comps[len(comps)-1].FallbackUsed {
		t.Fatalf("expected FallbackUsed=true in competition log, got %+v", comps)
	}
	if len(comps[len(comps)-1].ShadowCands) == 0 {
		t.Fatalf("expected ShadowCands to be recorded in shadow mode")
	}
}

func TestMotivationRegistry_ControlledCombinationsSameSeed(t *testing.T) {
	runPreset := func(preset string) (*Engine, map[behavior.ActionType]int, int) {
		eng := loadTest12World(t, true, false)
		if err := eng.Motivation.ApplyPreset(preset); err != nil {
			t.Fatalf("ApplyPreset(%s) failed: %v", preset, err)
		}
		eng.RunHeadlessDays(1)

		actCounts := make(map[behavior.ActionType]int)
		for _, id := range eng.AgentOrder {
			for _, h := range eng.Agents[id].History {
				actCounts[h.Action]++
			}
			if eng.Agents[id].CurrentAction != nil {
				actCounts[eng.Agents[id].CurrentAction.Type]++
			}
		}
		totalInts := len(eng.IntMgr.RecentHistory(500)) + len(eng.IntMgr.ActiveList())
		return eng, actCounts, totalInts
	}

	_, actsAll, intsAll := runPreset("all_active")
	_, actsNoWork, _ := runPreset("no_work")
	engNoSoc, _, intsNoSoc := runPreset("no_social")
	engShadowNonPhys, actsShadowNP, intsShadowNP := runPreset("shadow_non_physiology")

	t.Logf("all_active: Work=%d Ints=%d", actsAll[behavior.ActionWork], intsAll)
	t.Logf("no_work: Work=%d", actsNoWork[behavior.ActionWork])
	t.Logf("no_social: Ints=%d", intsNoSoc)
	t.Logf("shadow_non_physiology: Work=%d Ints=%d", actsShadowNP[behavior.ActionWork], intsShadowNP)

	if actsAll[behavior.ActionWork] == 0 {
		t.Fatalf("expected all_active to have Work actions")
	}
	if actsNoWork[behavior.ActionWork] != 0 {
		t.Fatalf("expected no_work to have 0 Work actions, got %d", actsNoWork[behavior.ActionWork])
	}
	if intsNoSoc != 0 {
		normalInts := 0
		for _, in := range engNoSoc.IntMgr.RecentHistory(500) {
			if in.Type != interaction.TypePsychProbe && in.Type != interaction.TypePsychIntimacy {
				normalInts++
			}
		}
		for _, in := range engNoSoc.IntMgr.ActiveList() {
			if in.Type != interaction.TypePsychProbe && in.Type != interaction.TypePsychIntimacy {
				normalInts++
			}
		}
		if normalInts != 0 {
			t.Fatalf("expected no_social to have 0 normal social interactions, got %d (total=%d)", normalInts, intsNoSoc)
		}
	}
	snapNoSoc := engNoSoc.Motivation.Snapshot()
	t.Logf("no_social snapshot: %v", snapNoSoc["stats"])

	if actsShadowNP[behavior.ActionWork] != 0 || intsShadowNP != 0 {
		t.Fatalf("expected shadow_non_physiology to have 0 Work and 0 social interactions, got Work=%d Ints=%d",
			actsShadowNP[behavior.ActionWork], intsShadowNP)
	}
	comps := engShadowNonPhys.Motivation.RecentCompetitions(10)
	if len(comps) == 0 {
		t.Fatalf("expected shadow_non_physiology to record competition logs")
	}
}

func TestMotivationRegistry_NoUrgentInterruptionWhenPhysiologyOff(t *testing.T) {
	eng := loadTest12World(t, true, false)
	_ = eng.Motivation.SetWorldModule(motivation.ModPhysiology, motivation.ModeOff, 1.0)
	ag := eng.Agents["npc_01"]
	ag.Needs.Hunger = 0.0
	ag.Needs.Energy = 0.0
	ag.CurrentAction = &behavior.Action{
		Type:          behavior.ActionPsychVoyeurObserve,
		Interruptible: true,
	}
	if eng.needsUrgentInterruption(ag) {
		t.Fatalf("expected needsUrgentInterruption=false when ModPhysiology is off")
	}
}

func TestMotivationRegistry_LockNeedsWhenModulesDisabled(t *testing.T) {
	eng := loadTest12World(t, true, false)
	_ = eng.Motivation.SetWorldModule(motivation.ModPhysiology, motivation.ModeOff, 1.0)
	_ = eng.Motivation.SetWorldModule(motivation.ModRest, motivation.ModeOff, 1.0)
	_ = eng.Motivation.SetWorldModule(motivation.ModEntertainment, motivation.ModeOff, 1.0)

	ag := eng.Agents["npc_01"]
	ag.Needs.Hunger = 0.05
	ag.Needs.Energy = 0.05
	ag.Needs.Comfort = 0.10
	ag.Needs.Solitude = 0.05
	ag.Needs.Entertainment = 0.10

	eng.clampDisabledModuleNeedsLocked(ag)
	if ag.Needs.Hunger != 1.0 || ag.Needs.Energy != 1.0 || ag.Needs.Comfort != 1.0 || ag.Needs.Solitude != 1.0 || ag.Needs.Entertainment != 1.0 {
		t.Fatalf("expected disabled module needs locked at 1.0, got hunger=%.2f energy=%.2f comfort=%.2f solitude=%.2f ent=%.2f",
			ag.Needs.Hunger, ag.Needs.Energy, ag.Needs.Comfort, ag.Needs.Solitude, ag.Needs.Entertainment)
	}
}
