package tests

import (
	"testing"

	"between-mountains/engine/internal/agent"
	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/psychsexualadapter"
	"psychsexual"
)

func TestPhase37A2_OffShadowActiveAblation(t *testing.T) {
	runMode := func(mode string) (*app.Engine, int64) {
		b := loadTestBundle(t)
		b.World.World.Seed = 20261225
		b.PsychSexual.PsychSexual.IntegrationMode = mode
		b.PsychSexual.PsychSexual.Enabled = mode != "off"
		eng, err := app.NewEngine(b, nil, true)
		if err != nil {
			t.Fatal(err)
		}
		eng.RunHeadlessDays(3)
		return eng, eng.Bus.Sequence()
	}

	_, seqOff := runMode("off")
	_, seqShadow := runMode("shadow")
	engActive, _ := runMode("active")

	if seqOff != seqShadow {
		t.Fatalf("Off (%d) and Shadow (%d) must produce identical world sequences", seqOff, seqShadow)
	}
	if engActive.PsychSexual.Stats.CompetitionCount == 0 {
		t.Fatalf("expected Active mode to participate in Utility AI competition (CompetitionCount > 0)")
	}
	if engActive.PsychSexual.Stats.StateRangeViolations != 0 {
		t.Fatalf("expected 0 state range violations, got %d", engActive.PsychSexual.Stats.StateRangeViolations)
	}
}

func TestPhase37A2_OutcomeFeedbackAndDeduplication(t *testing.T) {
	b := loadTestBundle(t)
	b.PsychSexual.PsychSexual.IntegrationMode = "active"
	b.PsychSexual.PsychSexual.Enabled = true
	rm := psychsexualadapter.NewRuntimeManager(b.PsychSexual, 20261225)
	ag := &agent.Agent{ID: "A", Age: 26}
	rm.InitAgent(ag, nil, 0)

	ar := rm.Agents["A"]
	ar.Engine.State.APhys = 0.85

	// 1. competition_lost / environment_blocked / withdrawn must NOT trigger refractory or cooldown
	rm.RecordExecutionOutcome("lost_1", "A", "B", "c1", "Initiate", "competition_lost", "other_won", 100)
	rm.RecordExecutionOutcome("blk_1", "A", "B", "c1", "Initiate", "environment_blocked", "boundary", 200)
	rm.RecordExecutionOutcome("wd_1", "A", "B", "c1", "Initiate", "withdrawn", "cancelled", 300)
	if ar.Engine.State.APhys != 0.85 || ar.Engine.State.RefractorySec != 0 || ar.Engine.State.CooldownSec != 0 {
		t.Fatalf("non-executed outcomes prematurely mutated state: %+v", ar.Engine.State)
	}

	// 2. rejected triggers CooldownSec=180 once; duplicate outcomeID is ignored
	rm.RecordExecutionOutcome("rej_1", "A", "B", "c2", "Initiate", "rejected", "declined", 400)
	if ar.Engine.State.CooldownSec != 180 {
		t.Fatalf("expected CooldownSec=180 after rejection, got %v", ar.Engine.State.CooldownSec)
	}
	c1AfterRej := ar.Engine.State.C1
	rm.RecordExecutionOutcome("rej_1", "A", "B", "c2", "Initiate", "rejected", "declined", 400)
	if ar.Engine.State.C1 != c1AfterRej {
		t.Fatalf("duplicate outcomeID re-applied rejection feedback")
	}

	// 3. completed Initiate clears APhys=0 and sets RefractorySec=300
	rm.RecordExecutionOutcome("done_1", "A", "B", "c3", "Initiate", "completed", "done", 500)
	if ar.Engine.State.APhys != 0 || ar.Engine.State.RefractorySec != 300 {
		t.Fatalf("expected APhys=0 and RefractorySec=300 after completed Initiate, got %+v", ar.Engine.State)
	}
}

func TestPhase37A2_BilateralHardLimitResponse(t *testing.T) {
	b := loadTestBundle(t)
	b.PsychSexual.PsychSexual.IntegrationMode = "active"
	b.PsychSexual.PsychSexual.Enabled = true
	rm := psychsexualadapter.NewRuntimeManager(b.PsychSexual, 20261225)
	initAg := &agent.Agent{ID: "Init", Age: 26}
	tgtAg := &agent.Agent{ID: "Tgt", Age: 27}
	rm.InitAgent(initAg, nil, 0)
	rm.InitAgent(tgtAg, &config.CharacterConfig{
		ID: "Tgt",
		PsychSexual: &config.PsychSexualTraitsConfig{
			HardLimits: map[string]bool{string(psychsexual.PrefVanilla): true},
		},
	}, 0)

	allowed, reason := rm.EvaluateTargetResponse("Tgt", "Init", "Initiate", 100)
	if allowed || reason != "target_hard_limit" {
		t.Fatalf("expected target HardLimit to reject Initiate, got allowed=%v reason=%s", allowed, reason)
	}
}
