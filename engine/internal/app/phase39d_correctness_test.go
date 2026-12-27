package app

import (
	"strings"
	"testing"

	"between-mountains/engine/internal/drives"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/psychsexualadapter"
	"psychsexual"
)

func TestPhase39D_InputMappingTargetBindingAndNoWrongFeedback(t *testing.T) {
	eng := loadTest12World(t, true, false)
	now := eng.Clock.WorldSeconds + 36000

	aID, bID, cID := "npc_08", "npc_02", "npc_03"
	// Set Sexual attraction on AttrGraph (TitleCase "Sexual") and Trust=60 on RelMgr
	att := eng.AttrGraph.GetOrCreateAttraction(aID, bID, drives.GenderFemale, true, true, now)
	if d := att.Dimensions["Sexual"]; d != nil {
		d.Current = 0.88
	}
	for i := 0; i < 6; i++ {
		eng.RelMgr.ApplyDelta("d_tr_"+string(rune('a'+i)), aID, bID, "trust", 15, false, "test", now+int64(i*3600))
	}

	// Ensure aID perceives bID and cID
	eng.Perceptions[aID] = eng.Perceptions[aID]
	p := eng.Perceptions[aID]
	p.VisibleAgents = []string{bID, cID}
	eng.Perceptions[aID] = p

	eng.stepPsychSexualShadowLocked(now+300, false)

	teB, okB := eng.PsychSexual.GetTargetEval(aID, bID)
	teC, okC := eng.PsychSexual.GetTargetEval(aID, cID)
	if !okB || !okC {
		t.Fatalf("expected TargetEval for both %s and %s", bID, cID)
	}
	if !strings.Contains(teB.InputSource, "Attraction") || !strings.Contains(teB.InputSource, "RelMgr") {
		t.Fatalf("expected InputSource to read Attraction & RelMgr, got %q", teB.InputSource)
	}
	if teB.TrustSnapshot <= 0.35 || teB.TrustSnapshot > 1.0 {
		t.Fatalf("expected normalized TrustSnapshot in (0.35, 1.0], got %v", teB.TrustSnapshot)
	}
	if teB.SexCue <= teC.SexCue {
		t.Fatalf("expected target-bound SexCue for %s (%.2f) > %s (%.2f)", bID, teB.SexCue, cID, teC.SexCue)
	}

	// Blocked/withdrawn outcome must NOT apply execution feedback
	fbBefore := eng.PsychSexual.Stats.FeedbackAppliedCount
	eng.PsychSexual.RecordExecutionOutcome("blk_test_1", aID, bID, "c1", "Initiate", "environment_blocked", "test_block", now+310)
	eng.PsychSexual.RecordExecutionOutcome("wth_test_1", aID, bID, "c2", "Initiate", "withdrawn", "test_cancel", now+311)
	if eng.PsychSexual.Stats.FeedbackAppliedCount != fbBefore {
		t.Fatalf("blocked/withdrawn must NOT apply psychological feedback")
	}
}

func TestPhase39D_FollowUpNegotiationAndDynamicWithdrawal(t *testing.T) {
	eng := loadTest12World(t, true, false)
	now := eng.Clock.WorldSeconds + 36000
	aID, bID := "npc_01", "npc_02"
	in := &interaction.Interaction{ID: "fu_1", Type: interaction.TypePsychProbe}

	// 1. Target low energy -> refuses follow-up commitment (not auto-created)
	eng.Agents[bID].Needs.Energy = 0.10
	eng.schedulePsychsexualFollowUpLocked(in, aID, bID, 0.50, 0.50, now)
	if len(eng.IntMgr.PendingCommitmentsFor(aID)) != 0 {
		t.Fatalf("expected no commitment when target has low energy")
	}

	// 2. Target agrees -> commitment created -> ShameBroken -> dynamically withdrawn
	eng.Agents[bID].Needs.Energy = 0.90
	eng.schedulePsychsexualFollowUpLocked(in, aID, bID, 0.50, 0.50, now+60)
	pending := eng.IntMgr.PendingCommitmentsFor(aID)
	if len(pending) != 1 {
		t.Fatalf("expected 1 negotiated commitment, got %d", len(pending))
	}

	st, _ := eng.PsychSexual.GetAgentStateCopy(bID)
	st.ShameMode = psychsexual.ShameBroken
	eng.PsychSexual.SyncFromExternalState(bID, st)
	eng.ReviewPendingCommitmentsLocked(now + 120)
	if len(eng.IntMgr.PendingCommitmentsFor(aID)) != 0 {
		t.Fatalf("expected pending commitment dynamically withdrawn on ShameBroken")
	}
	_ = psychsexualadapter.TargetEval{}
}

func TestPhase39D_DyadicStandardScenarioMultiSeed(t *testing.T) {
	for _, seed := range []int64{20261224, 20270101} {
		eng, err := BuildEngineForScenario("../../../", 2, seed, "psychsexual_adaptive")
		if err != nil {
			t.Fatalf("seed=%d BuildEngineForScenario failed: %v", seed, err)
		}
		eng.RunHeadlessDays(7)
		rep := BuildPsychsexualFunnelReport(eng, "dyadic_std", 7)
		t.Logf("seed=%d | %s", seed, rep.SummaryLine())
		if eng.PsychSexual.Stats.StateRangeViolations != 0 {
			t.Fatalf("seed=%d StateRangeViolations=%d", seed, eng.PsychSexual.Stats.StateRangeViolations)
		}
	}
}
