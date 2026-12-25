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
	"between-mountains/engine/internal/storage"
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

func runExp(name string, b *config.Bundle, days int, outDir string) {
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
	fmt.Printf("=== %s (days=%d, seed=%d, elapsed=%s) ===\n", name, days, b.World.World.Seed, elapsed.Round(time.Millisecond))
	fmt.Printf("  World: events=%d interactions=%d pairs=%d friends=%d avgTrust=%.3f\n",
		sum.TotalEvents, sum.TotalInteractions, sum.NetworkStats.KnownPairs, sum.NetworkStats.FriendEdges, sum.NetworkStats.AvgTrust)
	raw, _ := json.Marshal(psStats)
	fmt.Printf("  PsychSexual: %s\n", string(raw))
}

func ptr(v float64) *float64 { return &v }

func main() {
	rootDir := ".."
	baseOut := filepath.Join(rootDir, "reports", "phase_3_7a_1")
	_ = os.MkdirAll(baseOut, 0o755)

	// E01: Original residents, module OFF, 30 days
	b01 := loadBundle(rootDir, "")
	b01.World.World.Seed = 20261225
	b01.PsychSexual.PsychSexual.Enabled = false
	runExp("E01_module_off", b01, 30, filepath.Join(baseOut, "E01_module_off"))

	// E02: Original residents, Shadow Mode ON, 30 days (3 seeds)
	for _, s := range []int64{20261225, 20261226, 20261227} {
		b02 := loadBundle(rootDir, "")
		b02.World.World.Seed = s
		b02.PsychSexual.PsychSexual.Enabled = true
		runExp(fmt.Sprintf("E02_shadow_on_%d", s), b02, 30, filepath.Join(baseOut, fmt.Sprintf("E02_shadow_on_%d", s)))
	}

	// E03: Psychosexual residents config, 30 days (3 seeds)
	for _, s := range []int64{20261225, 20261226, 20261227} {
		b03 := loadBundle(rootDir, "configs/characters_psychsexual.yaml")
		b03.World.World.Seed = s
		b03.PsychSexual.PsychSexual.Enabled = true
		runExp(fmt.Sprintf("E03_psychsexual_chars_%d", s), b03, 30, filepath.Join(baseOut, fmt.Sprintf("E03_psychsexual_chars_%d", s)))
	}

	// E04: Same residents, raised SES (+0.25 capped 0.98), 30 days
	b04 := loadBundle(rootDir, "configs/characters_psychsexual.yaml")
	b04.World.World.Seed = 20261225
	for i := range b04.Characters {
		if b04.Characters[i].PsychSexual != nil && b04.Characters[i].PsychSexual.SES != nil {
			v := *b04.Characters[i].PsychSexual.SES + 0.25
			if v > 0.98 {
				v = 0.98
			}
			b04.Characters[i].PsychSexual.SES = ptr(v)
		}
	}
	runExp("E04_high_ses", b04, 30, filepath.Join(baseOut, "E04_high_ses"))

	// E05: Same residents, raised SIS1 (+0.30 capped 0.98), 30 days
	b05 := loadBundle(rootDir, "configs/characters_psychsexual.yaml")
	b05.World.World.Seed = 20261225
	for i := range b05.Characters {
		if b05.Characters[i].PsychSexual != nil && b05.Characters[i].PsychSexual.SIS1 != nil {
			v := *b05.Characters[i].PsychSexual.SIS1 + 0.30
			if v > 0.98 {
				v = 0.98
			}
			b05.Characters[i].PsychSexual.SIS1 = ptr(v)
		}
	}
	runExp("E05_high_sis1", b05, 30, filepath.Join(baseOut, "E05_high_sis1"))

	// E06: Same residents, raised SIS2 (+0.30 capped 0.98), 30 days
	b06 := loadBundle(rootDir, "configs/characters_psychsexual.yaml")
	b06.World.World.Seed = 20261225
	for i := range b06.Characters {
		if b06.Characters[i].PsychSexual != nil && b06.Characters[i].PsychSexual.SIS2 != nil {
			v := *b06.Characters[i].PsychSexual.SIS2 + 0.30
			if v > 0.98 {
				v = 0.98
			}
			b06.Characters[i].PsychSexual.SIS2 = ptr(v)
		}
	}
	runExp("E06_high_sis2", b06, 30, filepath.Join(baseOut, "E06_high_sis2"))

	// E07: Different simulation step sizes (10s vs 30s) over 7 days
	for _, stepSec := range []float64{10.0, 30.0} {
		b07 := loadBundle(rootDir, "configs/characters_psychsexual.yaml")
		b07.World.World.Seed = 20261225
		eng, _ := app.NewEngine(b07, nil, true)
		totalSteps := int(float64(7*86400) / stepSec)
		t0 := time.Now()
		for i := 0; i < totalSteps; i++ {
			eng.StepSim(stepSec)
		}
		outDir := filepath.Join(baseOut, fmt.Sprintf("E07_step_%ds", int(stepSec)))
		_, _ = eng.PsychSexual.WriteReports(outDir)
		raw, _ := json.Marshal(eng.PsychSexual.Stats)
		fmt.Printf("=== E07_step_%ds (days=7, elapsed=%s) ===\n  PsychSexual: %s\n",
			int(stepSec), time.Since(t0).Round(time.Millisecond), string(raw))
	}

	// E08: Mid-run Save & Restore over 30 days (save at Day 15, restore, run to Day 30)
	b08 := loadBundle(rootDir, "configs/characters_psychsexual.yaml")
	b08.World.World.Seed = 20261225
	dbPath := filepath.Join(baseOut, "e08_snapshot.db")
	_ = os.Remove(dbPath)
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		panic(err)
	}
	t0 := time.Now()
	eng8a, _ := app.NewEngine(b08, store, true)
	eng8a.RunHeadlessDays(15)
	if err := eng8a.SaveSnapshot(); err != nil {
		panic(err)
	}
	eng8b, err := app.NewEngine(b08, store, false)
	if err != nil {
		panic(err)
	}
	eng8b.RunHeadlessDays(15)
	_, _ = eng8b.PsychSexual.WriteReports(filepath.Join(baseOut, "E08_save_restore"))
	raw8, _ := json.Marshal(eng8b.PsychSexual.Stats)
	_ = store.Close()
	fmt.Printf("=== E08_save_restore (days=15+15, elapsed=%s) ===\n  PsychSexual: %s\n",
		time.Since(t0).Round(time.Millisecond), string(raw8))

	// E09: 365-day long-running stability
	b09 := loadBundle(rootDir, "configs/characters_psychsexual.yaml")
	b09.World.World.Seed = 20261225
	runExp("E09_365d_stability", b09, 365, filepath.Join(baseOut, "E09_365d_stability"))
}
