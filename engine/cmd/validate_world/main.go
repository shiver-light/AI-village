package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"between-mountains/engine/internal/app"
)

func main() {
	root := flag.String("root", "..", "repository root")
	outDir := flag.String("out", "../reports/phase_3_9", "output report directory")
	days12 := flag.Int("days12", 30, "days for 12-agent world run (e.g. 30, 90, 365)")
	daysSmall := flag.Int("days_small", 30, "days for 2-agent and 4-agent runs")
	seed := flag.Int64("seed", 20261224, "random seed")
	flag.Parse()

	var results []app.ValidationSummary

	runOne := func(name string, limit, days int, preset string) {
		eng, err := app.BuildEngineForScenario(*root, limit, *seed, preset)
		if err != nil {
			fmt.Fprintf(os.Stderr, "build %s failed: %v\n", name, err)
			os.Exit(1)
		}
		res := app.AuditSimulation(eng, name, days, preset)
		results = append(results, res)
		fmt.Printf("[DONE] %s (%dd, %s): events=%d actions=%d ints=%d psychInts=%d visits=%d anomalies=%d\n",
			name, days, preset, res.TotalEvents, res.TotalActions, res.TotalInteractions, res.PsychInteractions, res.HomeVisits, len(res.Anomalies))
	}

	// 1. Multi-scale runs
	runOne("dyadic_2_agents", 2, *daysSmall, "all_active")
	runOne("small_group_4_agents", 4, *daysSmall, "all_active")
	runOne("world_12_agents", 12, *days12, "all_active")

	// 2. Same-seed ablation experiments (14-day window)
	for _, preset := range []string{"psychsexual_off", "psychsexual_shadow", "all_active", "no_work", "no_social", "no_romance", "shadow_non_physiology"} {
		runOne("ablation_12_agents", 12, 14, preset)
	}

	absOut := *outDir
	if !filepath.IsAbs(absOut) {
		absOut = filepath.Join(*root, "reports", "phase_3_9")
	}
	if err := app.WriteValidationArtifacts(absOut, results); err != nil {
		fmt.Fprintf(os.Stderr, "write report failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Phase 3.9 validation report written to %s\n", absOut)
}
