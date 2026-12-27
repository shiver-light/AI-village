package app

import (
	"testing"

	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/motivation"
)

func runPsychsexualOnlyValidation(t *testing.T, days int) {
	t.Helper()
	eng, err := BuildEngineForScenario("../../../", 12, 20261224, "all_active")
	if err != nil {
		t.Fatalf("BuildEngineForScenario failed: %v", err)
	}
	// Psychosexual-only social/intimacy mode: Social & Romance OFF, Psychsexual & basic life ACTIVE
	_ = eng.Motivation.SetWorldModule(motivation.ModSocial, motivation.ModeOff, 1.0)
	_ = eng.Motivation.SetWorldModule(motivation.ModRomance, motivation.ModeOff, 1.0)
	_ = eng.Motivation.SetWorldModule(motivation.ModPsychsexual, motivation.ModeActive, 1.0)

	rep := eng.RunHeadlessDays(days)
	if rep.OutOfBounds > 0 || rep.OnWaterOrWall > 0 {
		t.Fatalf("%dd spatial invariant failed: oob=%d wall=%d", days, rep.OutOfBounds, rep.OnWaterOrWall)
	}
	if eng.PsychSexual.Stats.StateRangeViolations != 0 {
		t.Fatalf("%dd StateRangeViolations=%d", days, eng.PsychSexual.Stats.StateRangeViolations)
	}

	visitActions := 0
	psychActions := 0
	for _, id := range eng.AgentOrder {
		ag := eng.Agents[id]
		for _, h := range ag.History {
			if h.Action == behavior.ActionVisitHome {
				visitActions++
			}
			if behavior.IsPsychsexualAction(h.Action) {
				psychActions++
			}
		}
	}

	psychInts := 0
	normalInts := 0
	for _, in := range eng.IntMgr.RecentHistory(500) {
		if in.Type == interaction.TypePsychProbe || in.Type == interaction.TypePsychIntimacy {
			psychInts++
			for _, pid := range in.Participants {
				if eng.Agents[pid].Age < eng.PsychSexual.MinAdultAge {
					t.Fatalf("minor %s in psychsexual interaction", pid)
				}
			}
		} else {
			normalInts++
		}
	}

	relChanged := 0
	for _, r := range eng.RelMgr.All() {
		if r.Familiarity > 0 || r.Trust != 0 || r.Affection != 0 {
			relChanged++
		}
	}

	st := eng.PsychSexual.Stats
	t.Logf("[%dd Psychsexual-Only] Actions(Visit=%d Psych=%d) Ints(Psych=%d Normal=%d) RelChanged=%d Comp=%d Wins=%d Feedback=%d",
		days, visitActions, psychActions, psychInts, normalInts, relChanged, st.CompetitionCount, st.CompetitionWins, st.FeedbackAppliedCount)
	t.Logf("[%dd BlockReasons] %v", days, st.BlockReasonDistribution)

	if normalInts != 0 {
		t.Fatalf("expected 0 normal social interactions when ModSocial=off, got %d", normalInts)
	}
	if st.CompetitionCount == 0 {
		t.Fatalf("expected Psychsexual competition > 0 in %dd run", days)
	}
	if psychInts == 0 && psychActions == 0 && visitActions == 0 {
		t.Fatalf("expected autonomous Psychsexual activity in %dd Psychsexual-only run", days)
	}
}

func TestPsychsexualOnly_30And90DayAutonomousEvolution(t *testing.T) {
	runPsychsexualOnlyValidation(t, 30)
	if testing.Short() {
		t.Skip("skipping 90-day run under -short")
	}
	runPsychsexualOnlyValidation(t, 90)
}
