package app

import "testing"

func TestPsychsexualAblation_PresetsAndFunnel30And90Days(t *testing.T) {
	presets := []string{
		"psychsexual_only",
		"psychsexual_adaptive",
		"psychsexual_social_assisted",
	}

	for _, p := range presets {
		eng, err := BuildEngineForScenario("../../../", 12, 20261224, p)
		if err != nil {
			t.Fatalf("BuildEngineForScenario(%s) failed: %v", p, err)
		}
		eng.RunHeadlessDays(30)
		rep := BuildPsychsexualFunnelReport(eng, p, 30)
		t.Log(rep.SummaryLine())
		if eng.PsychSexual.Stats.StateRangeViolations != 0 {
			t.Fatalf("%s StateRangeViolations=%d", p, eng.PsychSexual.Stats.StateRangeViolations)
		}
		if rep.CompetitionCount == 0 {
			t.Fatalf("%s expected CompetitionCount > 0", p)
		}
	}

	if !testing.Short() {
		eng90, err := BuildEngineForScenario("../../../", 12, 20261224, "psychsexual_adaptive")
		if err != nil {
			t.Fatalf("BuildEngineForScenario(90d) failed: %v", err)
		}
		eng90.RunHeadlessDays(90)
		rep90 := BuildPsychsexualFunnelReport(eng90, "psychsexual_adaptive", 90)
		t.Log(rep90.SummaryLine())
		if eng90.PsychSexual.Stats.StateRangeViolations != 0 {
			t.Fatalf("90d StateRangeViolations=%d", eng90.PsychSexual.Stats.StateRangeViolations)
		}
	}
}
