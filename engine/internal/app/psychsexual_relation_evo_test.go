package app

import (
	"testing"

	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/motivation"
	"between-mountains/engine/internal/psychsexualadapter"
	"between-mountains/engine/internal/relcognition"
)

func TestPsychsexualRelationEvo_DeepeningEstrangementAsymmetryAndMultiSeed(t *testing.T) {
	eng := loadTest12World(t, true, false)
	_ = eng.Motivation.SetWorldModule(motivation.ModSocial, motivation.ModeOff, 1.0)
	_ = eng.Motivation.SetWorldModule(motivation.ModRomance, motivation.ModeOff, 1.0)
	_ = eng.Motivation.SetWorldModule(motivation.ModPsychsexual, motivation.ModeActive, 1.0)

	now := eng.Clock.WorldSeconds + 36000
	aID, bID := "npc_08", "npc_01" // HighArousalTransfer <-> SMCognitiveOffload (asymmetric traits!)

	// Step psychsexual states
	eng.PsychSexual.StepAgent(psychsexualadapter.WorldAgentContext{
		Agent: eng.Agents[aID], WorldTime: now, Privacy: 0.85,
		Targets: []psychsexualadapter.TargetObservation{{TargetID: bID, TargetAge: 34, SexCue: 0.90, PerceivedReciprocity: 0.80, Trust: 0.80, SourceEventID: "ev1"}},
	})
	eng.PsychSexual.StepAgent(psychsexualadapter.WorldAgentContext{
		Agent: eng.Agents[bID], WorldTime: now, Privacy: 0.85,
		Targets: []psychsexualadapter.TargetObservation{{TargetID: aID, TargetAge: 28, SexCue: 0.70, PerceivedReciprocity: 0.70, Trust: 0.70, SourceEventID: "ev2"}},
	})

	// 1. Completed TypePsychIntimacy -> asymmetric attraction & non-romantic intimacy, NO forced RomanticPartner
	inOK := &interaction.Interaction{
		ID:                "ps_int_1",
		Type:              interaction.TypePsychIntimacy,
		InitiatorID:       aID,
		Participants:      []string{aID, bID},
		PsychSexualIntent: "Initiate",
		LocationID:        "tea_house",
		StartTime:         now,
		EndTime:           now + 600,
	}
	eng.applyPsychsexualRelationEvolutionLocked(inOK, interaction.StateCompleted, now+600, "completed")
	if dir, ok := eng.RelCog.GetDirection(aID, bID); ok && dir != nil {
		if dir.Identity.HasRomantic(relcognition.RomanticPartner) {
			t.Fatalf("Psychsexual interaction must NOT force RomanticPartner")
		}
		hasNonRom := false
		for _, x := range dir.Identity.Intimacy {
			if x == relcognition.IntimacyNonRomantic {
				hasNonRom = true
			}
		}
		if !hasNonRom {
			t.Fatalf("expected IntimacyNonRomantic after completed TypePsychIntimacy")
		}
	}
	ltA, okA := eng.LongTerm.GetState(aID, bID)
	ltB, okB := eng.LongTerm.GetState(bID, aID)
	if !okA || !okB {
		t.Fatalf("expected LongTerm states updated for both participants")
	}
	t.Logf("Asymmetric LongTerm state: A->B(Intimacy=%.3f Comfort=%.3f) B->A(Intimacy=%.3f Comfort=%.3f)",
		ltA.Intimacy, ltA.Comfort, ltB.Intimacy, ltB.Comfort)

	// 2. Rejected TypePsychIntimacy -> raises ExpectationGap / Disappointment and lowers subsequent utility
	candsBefore := eng.PsychSexual.MapBehaviorCandidates(aID, now+650, false, nil, func(tid string) psychsexualadapter.TargetWorldView {
		return psychsexualadapter.TargetWorldView{LocID: "tea_house", DistTiles: 2, Age: 34, BoundaryOK: true}
	})
	var scoreBefore float64
	for _, c := range candsBefore {
		if c.TargetAgentID == bID && c.Score > scoreBefore {
			scoreBefore = c.Score
		}
	}

	inRej := &interaction.Interaction{
		ID:                "ps_int_2",
		Type:              interaction.TypePsychIntimacy,
		InitiatorID:       aID,
		Participants:      []string{aID, bID},
		PsychSexualIntent: "Initiate",
		LocationID:        "tea_house",
		StartTime:         now + 700,
		EndTime:           now + 800,
	}
	eng.applyPsychsexualRelationEvolutionLocked(inRej, interaction.StateRejected, now+800, "rejected")
	candsAfter := eng.PsychSexual.MapBehaviorCandidates(aID, now+850, false, nil, func(tid string) psychsexualadapter.TargetWorldView {
		dis := 0.0
		if r, ok := eng.RelMgr.Get(aID, bID); ok {
			dis = r.Disappointment
		}
		return psychsexualadapter.TargetWorldView{LocID: "tea_house", DistTiles: 2, Age: 34, BoundaryOK: true, Disappointment: dis}
	})
	var scoreAfter float64
	for _, c := range candsAfter {
		if c.TargetAgentID == bID && c.Score > scoreAfter {
			scoreAfter = c.Score
		}
	}
	if scoreAfter >= scoreBefore {
		t.Fatalf("expected disappointment from rejection to reduce subsequent utility: before=%.3f after=%.3f", scoreBefore, scoreAfter)
	}

	// 3. Multi-seed 14-day Psychosexual-only comparison
	for _, seed := range []int64{20261224, 20270101} {
		eSeed, err := BuildEngineForScenario("../../../", 12, seed, "all_active")
		if err != nil {
			t.Fatalf("BuildEngineForScenario seed=%d failed: %v", seed, err)
		}
		_ = eSeed.Motivation.SetWorldModule(motivation.ModSocial, motivation.ModeOff, 1.0)
		_ = eSeed.Motivation.SetWorldModule(motivation.ModRomance, motivation.ModeOff, 1.0)
		_ = eSeed.Motivation.SetWorldModule(motivation.ModPsychsexual, motivation.ModeActive, 1.0)
		eSeed.RunHeadlessDays(14)

		psychInts := 0
		for _, in := range eSeed.IntMgr.RecentHistory(500) {
			if in.Type == interaction.TypePsychProbe || in.Type == interaction.TypePsychIntimacy {
				psychInts++
			}
		}
		t.Logf("[Seed %d | 14d Psychsexual-only] PsychInts=%d Comp=%d Wins=%d Feedback=%d",
			seed, psychInts, eSeed.PsychSexual.Stats.CompetitionCount, eSeed.PsychSexual.Stats.CompetitionWins, eSeed.PsychSexual.Stats.FeedbackAppliedCount)
		if eSeed.PsychSexual.Stats.StateRangeViolations != 0 {
			t.Fatalf("seed=%d StateRangeViolations=%d", seed, eSeed.PsychSexual.Stats.StateRangeViolations)
		}
	}
}
