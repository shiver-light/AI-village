package main

import (
	"encoding/csv"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"psychsexual"
)

func TestSymmetricDyadicInteraction(t *testing.T) {
	presets := psychsexual.BuiltinPresets()
	pBal := findPreset(presets, "Balanced")
	telA := psychsexual.NewTelemetry("Balanced-A")
	telB := psychsexual.NewTelemetry("Balanced-B")

	const runs = 10
	const steps = 100
	catalog := psychsexual.DefaultActionCatalog()
	for r := 0; r < runs; r++ {
		runSeed := int64(2026) + int64(r)*1009
		engA := psychsexual.NewEngine(pBal.Traits, runSeed+7)
		engB := psychsexual.NewEngine(pBal.Traits, runSeed+17)
		runSymmetricDyadicPair(
			"Balanced <-> Balanced", r+1, steps, engA, engB,
			rand.New(rand.NewSource(runSeed)),
			rand.New(rand.NewSource(runSeed+29)),
			rand.New(rand.NewSource(runSeed+41)),
			telA, telB, catalog, nil,
		)
	}

	if telA.ProbeSteps == 0 || telB.ProbeSteps == 0 {
		t.Fatalf("expected both A (%d) and B (%d) to have active Probe steps", telA.ProbeSteps, telB.ProbeSteps)
	}
	ratio := float64(telA.ProbeSteps) / float64(telB.ProbeSteps)
	if ratio < 0.4 || ratio > 2.5 {
		t.Fatalf("expected symmetric Probe magnitude between A (%d) and B (%d), ratio=%.2f",
			telA.ProbeSteps, telB.ProbeSteps, ratio)
	}
}

func TestCSVExport(t *testing.T) {
	tmpDir := t.TempDir()
	csvPath := filepath.Join(tmpDir, "trace.csv")

	const runs = 3
	const steps = 20
	if err := runDyadicSimulation("dyadic", false, 2026, steps, runs, csvPath); err != nil {
		t.Fatalf("runDyadicSimulation failed: %v", err)
	}

	f, err := os.Open(csvPath)
	if err != nil {
		t.Fatalf("open csv failed: %v", err)
	}
	defer f.Close()

	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		t.Fatalf("read csv failed: %v", err)
	}

	wantHeader := "pair,run,step,privacy,trust,intimacy,a_action,a_afree,a_ufan,a_uact,a_block,b_action,b_afree,b_ufan,b_uact,b_block,a_concrete_id,a_pref_type,b_concrete_id,b_pref_type"
	if len(rows) == 0 || strings.Join(rows[0], ",") != wantHeader {
		t.Fatalf("unexpected csv header: %v", rows[0])
	}

	wantRows := 4*runs*steps + 1
	if len(rows) != wantRows {
		t.Fatalf("row count got %d, want %d", len(rows), wantRows)
	}
}
