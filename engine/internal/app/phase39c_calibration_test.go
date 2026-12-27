package app

import (
	"testing"

	"between-mountains/engine/internal/motivation"
)

func runCalibrationCase(t *testing.T, label string, seed int64, preset string, driveWeight, socialWeight float64, followUp bool, days int) {
	t.Helper()
	eng, err := BuildEngineForScenario("../../../", 12, seed, preset)
	if err != nil {
		t.Fatalf("%s BuildEngineForScenario failed: %v", label, err)
	}
	eng.PsychSexual.ActiveDriveWeight = driveWeight
	if socialWeight >= 0 {
		if socialWeight == 0 {
			_ = eng.Motivation.SetWorldModule(motivation.ModSocial, motivation.ModeOff, 0)
		} else {
			_ = eng.Motivation.SetWorldModule(motivation.ModSocial, motivation.ModeActive, socialWeight)
		}
	}
	eng.FollowUpPlanningEnabled = followUp

	eng.RunHeadlessDays(days)
	rep := BuildPsychsexualFunnelReport(eng, label, days)
	t.Log(rep.SummaryLine())

	snap := eng.Motivation.Snapshot()
	if statsMap, ok := snap["stats"].(map[motivation.ModuleID]motivation.ModuleStats); ok {
		for _, id := range []motivation.ModuleID{motivation.ModPhysiology, motivation.ModWork, motivation.ModRest, motivation.ModSocial, motivation.ModPsychsexual} {
			ms := statsMap[id]
			if ms.ScoreCount > 0 {
				t.Logf("  [%s] mod=%-12s evals=%d wins=%d score[min=%.3f max=%.3f mean=%.3f]",
					label, id, ms.ActiveEvaluations, ms.Wins, ms.ScoreMin, ms.ScoreMax, ms.ScoreSum/float64(ms.ScoreCount))
			}
		}
	}
	if eng.PsychSexual.Stats.StateRangeViolations != 0 {
		t.Fatalf("%s StateRangeViolations=%d", label, eng.PsychSexual.Stats.StateRangeViolations)
	}
}

func TestPhase39C_SingleVariableCalibration(t *testing.T) {
	// 1. Drive Weight sweep (same seed 20261224, psychsexual_adaptive, 14d)
	for _, dw := range []float64{0.30, 0.45, 0.65} {
		runCalibrationCase(t, "DriveWeight", 20261224, "psychsexual_adaptive", dw, -1, true, 14)
	}

	// 2. Social Weight sweep (same seed 20261224, 14d)
	for _, sw := range []float64{0.0, 0.35, 0.65} {
		runCalibrationCase(t, "SocialWeight", 20261224, "psychsexual_adaptive", 0.45, sw, true, 14)
	}

	// 3. Follow-up Planning sweep across 2 seeds (14d)
	for _, seed := range []int64{20261224, 20270101} {
		runCalibrationCase(t, "FollowUp_OFF", seed, "psychsexual_adaptive", 0.45, -1, false, 14)
		runCalibrationCase(t, "FollowUp_ON", seed, "psychsexual_adaptive", 0.45, -1, true, 14)
	}
}
