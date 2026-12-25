package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/config"
)

func loadBundle(rootDir string, charsFile string) *config.Bundle {
	b, err := config.LoadAll(rootDir)
	if err != nil {
		panic(err)
	}
	if charsFile != "" {
		raw, err := os.ReadFile(filepath.Join(rootDir, charsFile))
		if err != nil {
			panic(err)
		}
		var cf config.CharactersFile
		if err := yaml.Unmarshal(raw, &cf); err != nil {
			panic(err)
		}
		b.Characters = cf.Characters
		b.World.World.Population = len(cf.Characters)
	}
	return b
}

func runCase(name string, mode string, seed int64, days int, outDir string) {
	b := loadBundle("..", "configs/characters_psychsexual.yaml")
	b.World.World.Seed = seed
	b.PsychSexual.PsychSexual.IntegrationMode = mode
	b.PsychSexual.PsychSexual.Enabled = mode != "off"

	t0 := time.Now()
	eng, err := app.NewEngine(b, nil, true)
	if err != nil {
		panic(err)
	}
	sum, err := eng.RunSocialExperiment(days, outDir)
	if err != nil {
		panic(err)
	}
	elapsed := time.Since(t0)
	var psStats any
	if eng.PsychSexual != nil {
		psStats = eng.PsychSexual.Stats
	}
	raw, _ := json.Marshal(psStats)
	fmt.Printf("=== %s (mode=%s, days=%d, seed=%d, elapsed=%s) ===\n", name, mode, days, seed, elapsed.Round(time.Millisecond))
	fmt.Printf("  World: events=%d interactions=%d pairs=%d friends=%d avgTrust=%.3f\n",
		sum.TotalEvents, sum.TotalInteractions, sum.NetworkStats.KnownPairs, sum.NetworkStats.FriendEdges, sum.NetworkStats.AvgTrust)
	fmt.Printf("  PsychSexual: %s\n", string(raw))
}

func main() {
	baseOut := filepath.Join("..", "reports", "phase_3_7a_2")
	_ = os.MkdirAll(baseOut, 0o755)

	// 1. Off / Shadow / Active ablation (30 days, seed 20261225)
	runCase("A01_off_30d", "off", 20261225, 30, filepath.Join(baseOut, "A01_off_30d"))
	runCase("A02_shadow_30d", "shadow", 20261225, 30, filepath.Join(baseOut, "A02_shadow_30d"))
	runCase("A03_active_30d_20261225", "active", 20261225, 30, filepath.Join(baseOut, "A03_active_30d_20261225"))

	// 2. Multi-seed 30 days Active Mode
	runCase("A04_active_30d_20261226", "active", 20261226, 30, filepath.Join(baseOut, "A04_active_30d_20261226"))
	runCase("A05_active_30d_20261227", "active", 20261227, 30, filepath.Join(baseOut, "A05_active_30d_20261227"))

	// 3. 365-day Active Mode stability
	runCase("A06_active_365d", "active", 20261225, 365, filepath.Join(baseOut, "A06_active_365d"))
}
