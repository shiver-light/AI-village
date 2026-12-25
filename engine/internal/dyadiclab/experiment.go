package dyadiclab

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// DeriveSampleSeed deterministically derives the seed for sample index i (0-based).
func DeriveSampleSeed(baseSeed int64, sampleIdx int) int64 {
	return baseSeed + int64(sampleIdx)*1009
}

// ListScenarios returns available scenario names in configs/experiments/dyadic/.
func ListScenarios(configDir string) ([]string, error) {
	entries, err := os.ReadDir(configDir)
	if err != nil {
		return nil, fmt.Errorf("read dyadic scenario dir %s: %w", configDir, err)
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".yaml") {
			names = append(names, strings.TrimSuffix(e.Name(), ".yaml"))
		}
	}
	sort.Strings(names)
	return names, nil
}

// RunScenarioSamples executes a scenario for `samples` independent deterministic seeds,
// optionally writing reports for each sample.
func RunScenarioSamples(
	cfg ScenarioConfig,
	samples int,
	daysOverride int,
	stepsPerDayOverride int,
	baseSeedOverride int64,
	reportDir string,
) ([]SummaryReport, error) {
	if samples <= 0 {
		samples = 1
	}
	if daysOverride > 0 {
		cfg.Days = daysOverride
	}
	if stepsPerDayOverride > 0 {
		cfg.StepsPerDay = stepsPerDayOverride
	}
	baseSeed := cfg.Seed
	if baseSeedOverride != 0 {
		baseSeed = baseSeedOverride
	}

	summaries := make([]SummaryReport, 0, samples)
	for i := 0; i < samples; i++ {
		runCfg := cfg
		runCfg.Seed = DeriveSampleSeed(baseSeed, i)
		eng, err := NewEngine(runCfg)
		if err != nil {
			return nil, fmt.Errorf("sample %d init failed: %w", i, err)
		}
		if err := eng.Run(); err != nil {
			return nil, fmt.Errorf("sample %d run failed: %w", i, err)
		}
		if reportDir != "" {
			if _, err := WriteReports(eng, reportDir); err != nil {
				return nil, fmt.Errorf("sample %d write reports failed: %w", i, err)
			}
		}
		summaries = append(summaries, BuildSummaryReport(eng))
	}
	return summaries, nil
}

// ResolveScenarioPath resolves a scenario name or path to a YAML file.
func ResolveScenarioPath(configDir, scenario string) string {
	if strings.HasSuffix(scenario, ".yaml") {
		if _, err := os.Stat(scenario); err == nil {
			return scenario
		}
	}
	return filepath.Join(configDir, scenario+".yaml")
}
