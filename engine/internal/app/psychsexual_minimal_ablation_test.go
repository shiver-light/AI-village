package app

import "testing"

func TestPsychsexualMinimal_SingleVariableAblationMultiSeed(t *testing.T) {
	// 1. Compare psychsexual_minimal (evolution OFF vs ON) across 2 seeds (30d)
	for _, seed := range []int64{20261224, 20270101} {
		for _, evoOn := range []bool{false, true} {
			eng, err := BuildEngineForScenario("../../../", 12, seed, "psychsexual_minimal")
			if err != nil {
				t.Fatalf("BuildEngineForScenario failed: %v", err)
			}
			eng.PsychSexual.EvolutionEnabled = evoOn
			eng.PsychSexual.EvolutionFlags.IndividualAdaptationEnabled = evoOn
			eng.PsychSexual.EvolutionFlags.DirectionalAdaptationEnabled = evoOn
			eng.RunHeadlessDays(30)
			rep := BuildPsychsexualFunnelReport(eng, "psychsexual_minimal", 30)
			t.Logf("seed=%d evo=%v | %s", seed, evoOn, rep.SummaryLine())
			if eng.PsychSexual.Stats.StateRangeViolations != 0 {
				t.Fatalf("seed=%d evo=%v StateRangeViolations=%d", seed, evoOn, eng.PsychSexual.Stats.StateRangeViolations)
			}
		}
	}
}
