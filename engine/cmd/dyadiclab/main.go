package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"between-mountains/engine/internal/dyadiclab"
)

func main() {
	scenarioFlag := flag.String("scenario", "d06_free_evolution", "Dyadic scenario name or YAML path")
	daysFlag := flag.Int("days", 0, "Override simulation days (0 = use scenario default)")
	stepsPerDayFlag := flag.Int("steps-per-day", 0, "Override decision opportunities per day (0 = use scenario default)")
	seedFlag := flag.Int64("seed", 0, "Override base random seed (0 = use scenario default)")
	samplesFlag := flag.Int("samples", 1, "Number of independent deterministic samples")
	reportDirFlag := flag.String("report-dir", "../reports/dyadic", "Base output directory for reports")
	traceFlag := flag.Bool("trace", false, "Print per-step decision trace summary to stdout")
	listFlag := flag.Bool("list-scenarios", false, "List available dyadic scenarios and exit")
	configDirFlag := flag.String("config-dir", "", "Path to configs/experiments/dyadic (auto-detected if empty)")
	ablationFlag := flag.String("ablation", "none", "Ablation mode: none|romantic|sexual|avoidance|learning|need_feedback")
	flag.Parse()

	configDir := *configDirFlag
	if configDir == "" {
		configDir = detectDyadicConfigDir()
	}

	if *listFlag {
		names, err := dyadiclab.ListScenarios(configDir)
		if err != nil {
			slog.Error("failed to list scenarios", "err", err)
			os.Exit(1)
		}
		for _, n := range names {
			fmt.Println(n)
		}
		return
	}

	scenarioPath := dyadiclab.ResolveScenarioPath(configDir, *scenarioFlag)
	cfg, err := dyadiclab.LoadScenarioConfig(scenarioPath)
	if err != nil {
		slog.Error("failed to load scenario", "path", scenarioPath, "err", err)
		os.Exit(1)
	}
	switch *ablationFlag {
	case "romantic":
		cfg.Ablation.DisableRomanticMotivation = true
	case "sexual":
		cfg.Ablation.DisableSexualMotivation = true
	case "avoidance":
		cfg.Ablation.DisableAvoidance = true
	case "learning":
		cfg.Ablation.DisableLearning = true
	case "need_feedback":
		cfg.Ablation.DisableNeedFeedback = true
	}

	if *samplesFlag == 1 && *traceFlag {
		if *daysFlag > 0 {
			cfg.Days = *daysFlag
		}
		if *stepsPerDayFlag > 0 {
			cfg.StepsPerDay = *stepsPerDayFlag
		}
		if *seedFlag != 0 {
			cfg.Seed = *seedFlag
		}
		eng, err := dyadiclab.NewEngine(cfg)
		if err != nil {
			slog.Error("failed to init engine", "err", err)
			os.Exit(1)
		}
		if err := eng.Run(); err != nil {
			slog.Error("simulation failed", "err", err)
			os.Exit(1)
		}
		if *reportDirFlag != "" {
			outDir, err := dyadiclab.WriteReports(eng, *reportDirFlag)
			if err != nil {
				slog.Error("failed to write reports", "err", err)
				os.Exit(1)
			}
			slog.Info("reports written", "dir", outDir)
		}
		for _, d := range eng.DecisionLogs {
			fmt.Printf("step=%d day=%d slot=%d agent=%s action=%s exec=%s resp=%s\n",
				d.SimulationStep, d.Day, d.Slot, d.AgentID, d.SelectedAction, d.ExecutionResult, d.Response)
		}
		summary := dyadiclab.BuildSummaryReport(eng)
		out, _ := json.MarshalIndent(summary, "", "  ")
		fmt.Println(string(out))
		return
	}

	summaries, err := dyadiclab.RunScenarioSamples(
		cfg,
		*samplesFlag,
		*daysFlag,
		*stepsPerDayFlag,
		*seedFlag,
		*reportDirFlag,
	)
	if err != nil {
		slog.Error("dyadic experiment failed", "err", err)
		os.Exit(1)
	}

	out, _ := json.MarshalIndent(summaries, "", "  ")
	fmt.Println(string(out))
}

func detectDyadicConfigDir() string {
	candidates := []string{
		filepath.Join("configs", "experiments", "dyadic"),
		filepath.Join("..", "configs", "experiments", "dyadic"),
		filepath.Join("..", "..", "configs", "experiments", "dyadic"),
	}
	for _, c := range candidates {
		if st, err := os.Stat(c); err == nil && st.IsDir() {
			return c
		}
	}
	return filepath.Join("configs", "experiments", "dyadic")
}
