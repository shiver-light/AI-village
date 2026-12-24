package tests

import (
	"fmt"
	"math"
	"path/filepath"
	"testing"
	"time"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/drives"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/storage"
)

func TestDrivesNumericBoundsAndTimeStepConsistency(t *testing.T) {
	b := loadTestBundle(t)
	tr := personality.Traits{Openness: 0.6, Conscientiousness: 0.6, Extraversion: 0.5, SelfEsteem: 0.55}
	b1 := drives.GenerateDriveBundle("a1", 25, tr, 20261224, b.Drives, 0.6, 0.3)
	b2 := drives.GenerateDriveBundle("a1", 25, tr, 20261224, b.Drives, 0.6, 0.3)

	// Same seed -> identical initialization
	if b1.Drives.Drives["IntimacyNeed"].Baseline != b2.Drives.Drives["IntimacyNeed"].Baseline {
		t.Fatalf("non-deterministic drive initialization")
	}

	ctx := drives.PsychContext{SelfEsteem: 0.55, SelfAcceptance: 0.6, PerceivedControl: 0.6, Safety: 0.8, EmotionalSafety: 0.7}
	cctx := drives.ConflictContext{SocialCrowding: 0.2, EnvironmentSafety: 0.8}

	// Step b1 in 3600s chunks vs b2 in 60s chunks for 24 hours
	for i := 0; i < 24; i++ {
		b1.Step(3600, int64((i+1)*3600), ctx, cctx, b.Drives)
	}
	for i := 0; i < 24*60; i++ {
		b2.Step(60, int64((i+1)*60), ctx, cctx, b.Drives)
	}

	for _, name := range drives.AllDriveNames {
		v1 := b1.Drives.Drives[name].Current
		v2 := b2.Drives.Drives[name].Current
		if math.IsNaN(v1) || math.IsInf(v1, 0) || v1 < 0 || v1 > 1 {
			t.Fatalf("invalid drive value %s: %v", name, v1)
		}
		if math.Abs(v1-v2) > 0.03 {
			t.Fatalf("time-step sensitivity too large for %s: 3600s=%v vs 60s=%v", name, v1, v2)
		}
	}
}

func TestDrivesSatisfactionAndFrustrationIndependence(t *testing.T) {
	b := loadTestBundle(t)
	expE := drives.NewExperimentalAgent("E", b.Drives)
	d, _ := expE.Drives.Get("ValidationNeed")
	d.Current = 0.90
	d.Satisfaction = 0.15
	d.Importance = 0.90
	beforeFrust := d.Frustration

	ctx := drives.PsychContext{SelfEsteem: 0.25, SelfAcceptance: 0.35, PerceivedControl: 0.4, Safety: 0.7}
	for i := 0; i < 12; i++ {
		expE.Step(3600, int64((i+1)*3600), ctx, drives.ConflictContext{}, b.Drives)
	}
	if d.Frustration <= beforeFrust {
		t.Fatalf("expected unmet high-importance drive to accumulate frustration: %v -> %v", beforeFrust, d.Frustration)
	}

	// Partial vs full satisfaction
	beforeCur := d.Current
	expE.Drives.Satisfy("ValidationNeed", 0.35, 50000)
	partialCur := d.Current
	expE.Drives.Satisfy("ValidationNeed", 1.0, 50010)
	if partialCur >= beforeCur || d.Current >= partialCur {
		t.Fatalf("expected partial/full satisfaction ordering: before=%v partial=%v full=%v", beforeCur, partialCur, d.Current)
	}
}

func TestSexualPsychologyDualControlAndMinorGuard(t *testing.T) {
	b := loadTestBundle(t)

	// Experimental Agent L: High excitation + high inhibition + high shame -> high internal tension
	expL := drives.NewExperimentalAgent("L", b.Drives)
	ctx := drives.PsychContext{SelfAcceptance: 0.3, RejectionSensitivity: 0.7, Anxiety: 0.6, Shame: 0.7, Safety: 0.4, EmotionalSafety: 0.4}
	expL.Step(600, 600, ctx, drives.ConflictContext{}, b.Drives)
	if expL.Sexual.RawExcitation < 0.3 || expL.Sexual.RawInhibition < 0.3 || expL.Sexual.InternalTension < 0.25 {
		t.Fatalf("expected high excitation, inhibition, and internal tension for Agent L: %+v", expL.Sexual)
	}

	// Minor (age 16) or unknown age (age 0) -> sexual psychology disabled and Libido=0
	minor := drives.GenerateDriveBundle("minor", 16, personality.Traits{SelfEsteem: 0.5}, 20261224, b.Drives, 0.5, 0.3)
	minor.Step(600, 600, ctx, drives.ConflictContext{}, b.Drives)
	if minor.Sexual.Enabled || minor.Drives.Drives["Libido"].Current != 0 {
		t.Fatalf("expected sexual psychology disabled for minor: enabled=%v libido=%v", minor.Sexual.Enabled, minor.Drives.Drives["Libido"].Current)
	}
}

func TestIdentityIndependenceAndSocialPressure(t *testing.T) {
	b := loadTestBundle(t)
	// Agent C: low sexual attraction, high romance
	expC := drives.NewExperimentalAgent("C", b.Drives)
	if expC.Identity.SexualAttraction.MaxIntensity() > 0.2 || expC.Drives.Drives["RomanceNeed"].Current < 0.8 {
		t.Fatalf("expected Agent C low sexual attraction + high romance")
	}

	// Agent J: bi/pan sexual attraction, divergent romantic attraction, NOT normalized to 1
	expJ := drives.NewExperimentalAgent("J", b.Drives)
	sumSex := expJ.Identity.SexualAttraction.Male + expJ.Identity.SexualAttraction.Female + expJ.Identity.SexualAttraction.NonBinary
	if math.Abs(sumSex-1.0) < 0.1 {
		t.Fatalf("attraction spectrum should not be forced to sum to 1: sum=%v", sumSex)
	}

	// Social pressure reduces disclosure willingness / public identity, NEVER internal orientation
	beforeSex := expJ.Identity.SexualAttraction
	expJ.Identity.UpdateSocialExpression(0.10, 0.20)
	if expJ.Identity.SexualAttraction != beforeSex {
		t.Fatalf("social pressure must never alter internal sexual orientation")
	}
	if expJ.Identity.PublicIdentity != "未公开" {
		t.Fatalf("expected low social acceptance to suppress public disclosure, got %s", expJ.Identity.PublicIdentity)
	}
}

func TestPreferencesGaussianAndMissingAttrs(t *testing.T) {
	b := loadTestBundle(t)
	expA := drives.NewExperimentalAgent("A", b.Drives)

	// Tolerance=0 edge case
	if drives.MatchContinuousValue(0.5, 0.5, 0) != 1.0 || drives.MatchContinuousValue(0.8, 0.5, 0) != 0.0 {
		t.Fatalf("tolerance=0 handling failed")
	}

	// Missing attributes -> Confidence=0, not treated as 0
	emptyRes := drives.EvaluatePreference(expA.Preferences, drives.PerceivedTargetTraits{Numeric: map[string]float64{}}, "RomanticAttraction")
	if emptyRes.KnownCount != 0 || emptyRes.Confidence != 0 {
		t.Fatalf("missing attributes should return KnownCount=0, got %+v", emptyRes)
	}

	// Close to ideal vs far from ideal
	idealKind := expA.Preferences.Preferences["Kindness"].Ideal
	closeRes := drives.EvaluatePreference(expA.Preferences, drives.PerceivedTargetTraits{Numeric: map[string]float64{"Kindness": idealKind}}, "RomanticAttraction")
	farRes := drives.EvaluatePreference(expA.Preferences, drives.PerceivedTargetTraits{Numeric: map[string]float64{"Kindness": 0.05}}, "RomanticAttraction")
	if closeRes.Score <= farRes.Score {
		t.Fatalf("expected match near ideal (%v) > far (%v)", closeRes.Score, farRes.Score)
	}
}

func TestDriveConflictsContextDependenceAndSaveRestore(t *testing.T) {
	b := loadTestBundle(t)
	// Agent D: high autonomy + high intimacy
	expD := drives.NewExperimentalAgent("D", b.Drives)
	ctx := drives.PsychContext{SelfEsteem: 0.6, SelfAcceptance: 0.6, PerceivedControl: 0.6, Safety: 0.8}

	// Compatible context (low crowding) -> no Intimacy vs Autonomy conflict
	expD.Step(600, 600, ctx, drives.ConflictContext{SocialCrowding: 0.05, EnvironmentSafety: 0.9}, b.Drives)
	for _, c := range expD.Conflicts {
		if c.DriveA == "IntimacyNeed" && c.DriveB == "AutonomyNeed" {
			t.Fatalf("compatible context should not force Intimacy vs Autonomy conflict")
		}
	}

	// Incompatible context (high crowding) -> conflict detected
	expD.Step(600, 1200, ctx, drives.ConflictContext{SocialCrowding: 0.90, EnvironmentSafety: 0.9}, b.Drives)
	found := false
	for _, c := range expD.Conflicts {
		if c.DriveA == "IntimacyNeed" && c.DriveB == "AutonomyNeed" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected Intimacy vs Autonomy conflict in incompatible context")
	}

	// SQLite save & restore compatibility
	dbPath := filepath.Join(t.TempDir(), "drives_test.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	eng, _ := app.NewEngine(b, store, true)
	for i := 0; i < 100; i++ {
		eng.StepSim(10)
	}
	_ = eng.SaveSnapshot()
	eng2, err := app.NewEngine(b, store, false)
	if err != nil {
		t.Fatal(err)
	}
	st1, _ := eng.Psych.GetState("lin_chuan")
	st2, _ := eng2.Psych.GetState("lin_chuan")
	if st2.Drives == nil || math.Abs(st1.Drives.Drives.Drives["Libido"].Current-st2.Drives.Drives.Drives["Libido"].Current) > 0.001 {
		t.Fatalf("drive state mismatch after SQLite restore")
	}
}

func TestLargeScaleDrivesSimulation100And1000Agents(t *testing.T) {
	b := loadTestBundle(t)
	tr := personality.Traits{Openness: 0.6, Conscientiousness: 0.6, Extraversion: 0.5, Agreeableness: 0.6, SelfEsteem: 0.55}
	ctx := drives.PsychContext{SelfEsteem: 0.55, SelfAcceptance: 0.6, PerceivedControl: 0.6, Safety: 0.8, EmotionalSafety: 0.7, Loneliness: 0.25}
	cctx := drives.ConflictContext{SocialCrowding: 0.3, EnvironmentSafety: 0.8, SocialEvaluationRisk: 0.3}

	for _, nAgents := range []int{100, 1000} {
		bundles := make([]*drives.AgentDriveBundle, nAgents)
		for i := 0; i < nAgents; i++ {
			bundles[i] = drives.GenerateDriveBundle(fmt.Sprintf("ag_%d", i), 25+i%20, tr, 20261224, b.Drives, 0.6, 0.3)
		}
		days := 30
		if nAgents == 1000 {
			days = 30
		}
		start := time.Now()
		// Step hourly for 30 days (720 steps) to measure O(N*D) throughput & long-term stability
		for step := 0; step < days*24; step++ {
			now := int64((step + 1) * 3600)
			for i := 0; i < nAgents; i++ {
				bundles[i].Step(3600, now, ctx, cctx, b.Drives)
			}
		}
		elapsed := time.Since(start)
		sumLibido, sumIntimacy := 0.0, 0.0
		boundaryHits := 0
		for i := 0; i < nAgents; i++ {
			for _, name := range drives.AllDriveNames {
				v := bundles[i].Drives.Drives[name].Current
				if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 1 {
					t.Fatalf("invalid value in %d-agent sim: %v", nAgents, v)
				}
				if v == 0 || v == 1 {
					boundaryHits++
				}
			}
			sumLibido += bundles[i].Drives.Drives["Libido"].Current
			sumIntimacy += bundles[i].Drives.Drives["IntimacyNeed"].Current
		}
		t.Logf("Sim %d agents x %d days: elapsed=%v, avg_libido=%.3f, avg_intimacy=%.3f, boundary_hits=%d/%d",
			nAgents, days, elapsed, sumLibido/float64(nAgents), sumIntimacy/float64(nAgents), boundaryHits, nAgents*len(drives.AllDriveNames))
	}
}
