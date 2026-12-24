package tests

import (
	"fmt"
	"math"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/intimacy"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/storage"
)

func TestIntimacyDimensionIndependenceAndConsentGuard(t *testing.T) {
	b := loadTestBundle(t)
	mgr := intimacy.NewManager(b.Intimacy)

	adult := personality.Traits{Openness: 0.7, Extraversion: 0.6, SelfEsteem: 0.6, Empathy: 0.8, Conscientiousness: 0.7, Agreeableness: 0.7, Independence: 0.8}
	mgr.InitAgent("adult_a", 25, adult)
	mgr.InitAgent("minor_b", 16, adult)

	// High desire + high attachment + high romance must NEVER grant intimate action consent
	stA := mgr.UpdateTargetPsychology("adult_a", "other", 0.95, 0.95, 0.90, 0.85, 0.80, 0.7, 0.5, 0.1, 0.05, 0.1, 0.2, 0.7, 1000)
	if ok, _ := intimacy.CanExecuteIntimateAction(stA, false); ok {
		t.Fatalf("expected CanExecuteIntimateAction=false without explicit consent")
	}
	// High intimacy and high autonomy can coexist
	if stA.Conflict.AutonomyNeed < 0.4 {
		t.Fatalf("expected high autonomy need preserved alongside intimacy, got %v", stA.Conflict.AutonomyNeed)
	}

	// Non-adult agent must have TargetSexualDesire == 0
	stMinor := mgr.UpdateTargetPsychology("minor_b", "other", 0.95, 0.95, 0.70, 0.60, 0.50, 0.5, 0.5, 0.1, 0.1, 0.1, 0.2, 0.6, 1000)
	if stMinor.TargetSexualDesire != 0 || stMinor.DualControl.EffectiveDesire != 0 {
		t.Fatalf("expected sexual desire strictly disabled for non-adult, got %v", stMinor.TargetSexualDesire)
	}
}

func TestIntimacyCouplingBoundedStability365Days(t *testing.T) {
	b := loadTestBundle(t)
	mgr := intimacy.NewManager(b.Intimacy)
	tr := personality.Traits{Openness: 0.8, Extraversion: 0.7, Empathy: 0.9, Conscientiousness: 0.7, Agreeableness: 0.8, SelfEsteem: 0.7}
	pA := mgr.InitAgent("agent_A", 26, tr)
	pA.CouplingWeights["LoveToDesire"] = 0.90
	pA.CouplingWeights["IntimacyToAttachment"] = 0.95
	pA.CouplingWeights["TrustToIntimacy"] = 0.90
	pA.CouplingWeights["IntimacyToTrust"] = 0.90
	mgr.SetProfile(pA)

	pB := mgr.InitAgent("agent_B", 26, tr)
	pB.CouplingWeights["LoveToDesire"] = 0.15
	pB.CouplingWeights["IntimacyToAttachment"] = 0.10
	mgr.SetProfile(pB)

	stA := mgr.UpdateTargetPsychology("agent_A", "x", 0.6, 0.6, 0.85, 0.80, 0.6, 0.5, 0.4, 0.1, 0.1, 0.1, 0.2, 0.7, 1000)
	stB := mgr.UpdateTargetPsychology("agent_B", "x", 0.6, 0.6, 0.85, 0.80, 0.6, 0.5, 0.4, 0.1, 0.1, 0.1, 0.2, 0.7, 1000)

	// Simulate 365 days of continuous coupling
	for d := 0; d < 365; d++ {
		mgr.StepAll(24.0, int64(1000+d*86400))
	}

	if math.IsNaN(stA.EmotionalIntimacy) || math.IsInf(stA.EmotionalIntimacy, 0) {
		t.Fatalf("NaN/Inf detected after 365d coupling")
	}
	if stA.EmotionalIntimacy >= 0.99 || stA.Trust >= 0.99 {
		t.Fatalf("closed coupling loop saturated to 1.0: intimacy=%v trust=%v", stA.EmotionalIntimacy, stA.Trust)
	}
	if stA.TargetSexualDesire == stB.TargetSexualDesire {
		t.Fatalf("expected different coupling profiles (LoveToDesire 0.90 vs 0.15) to diverge")
	}
}

func TestIntimacyMotivationsDisclosureAndDualControl(t *testing.T) {
	b := loadTestBundle(t)
	mgr := intimacy.NewManager(b.Intimacy)
	anxious := personality.Traits{Openness: 0.6, Extraversion: 0.5, Neuroticism: 0.85, SelfEsteem: 0.25, Empathy: 0.7, Conscientiousness: 0.5}
	p := mgr.InitAgent("anx", 24, anxious)
	p.SexualShame = 0.75
	p.SexualSelfAcceptance = 0.25
	mgr.SetProfile(p)

	// High excitation + high shame/stress -> coexisting HiddenPleasure & Shame + InternalTension
	st := mgr.UpdateTargetPsychology("anx", "t1", 0.85, 0.85, 0.70, 0.50, 0.50, 0.7, 0.3, 0.1, 0.55, 0.2, 0.80, 0.20, 1000)
	if st.HiddenPleasure <= 0 || st.Shame <= 0 || st.DualControl.InternalTension <= 0 {
		t.Fatalf("expected coexisting pleasure(%v), shame(%v), tension(%v)", st.HiddenPleasure, st.Shame, st.DualControl.InternalTension)
	}
	if st.Motivations.Interpreted["LoveExpression"] <= st.Motivations.Perceived["LoveExpression"] {
		t.Fatalf("expected misattribution boost on LoveExpression under high loneliness & low self-awareness")
	}

	// Invalidating disclosure lowers trust and safety
	beforeTrust := st.Trust
	mgr.ProcessDisclosure("anx", "t1", 0.8, -0.7, 2000)
	if st.Trust >= beforeTrust {
		t.Fatalf("expected invalidating disclosure to reduce trust")
	}
}

func TestIntimacy12ProfilesAnd30Experiments(t *testing.T) {
	b := loadTestBundle(t)
	base := personality.Traits{Openness: 0.6, Extraversion: 0.5, Agreeableness: 0.6, Conscientiousness: 0.6, SelfEsteem: 0.6, Empathy: 0.6}

	// 12 distinct experimental profiles Agent A..L
	profileTweaks := map[string]func(*intimacy.IntimacyPsychologyProfile){
		"A": func(p *intimacy.IntimacyPsychologyProfile) { p.CouplingWeights["LoveToDesire"] = 0.90; p.CouplingWeights["IntimacyToAttachment"] = 0.95 },
		"B": func(p *intimacy.IntimacyPsychologyProfile) { p.SpontaneousDesireSens = 0.90; p.CouplingWeights["DesireToRomance"] = 0.10 },
		"C": func(p *intimacy.IntimacyPsychologyProfile) { p.CommitmentPref = 0.90; p.EmotionalIntimacySens = 0.90 },
		"D": func(p *intimacy.IntimacyPsychologyProfile) { p.FearOfAbandonment = 0.90; p.ValidationSens = 0.85 },
		"E": func(p *intimacy.IntimacyPsychologyProfile) { p.PersonalSpaceNeed = 0.90; p.CouplingWeights["IntimacyToAvoidance"] = 0.65 },
		"F": func(p *intimacy.IntimacyPsychologyProfile) { p.SpontaneousDesireSens = 0.15; p.ResponsiveDesireSens = 0.90; p.SafetyReq = 0.85 },
		"G": func(p *intimacy.IntimacyPsychologyProfile) { p.NoveltySens = 0.90; p.Orientation.ExclusivityPreference = 0.15 },
		"H": func(p *intimacy.IntimacyPsychologyProfile) { p.FamiliarityReq = 0.85; p.NoveltySens = 0.20 },
		"I": func(p *intimacy.IntimacyPsychologyProfile) { p.ValidationSens = 0.90; p.CouplingWeights["ValidationToAffection"] = 0.75 },
		"J": func(p *intimacy.IntimacyPsychologyProfile) { p.SexualShame = 0.85; p.IntimacyAnxiety = 0.80 },
		"K": func(p *intimacy.IntimacyPsychologyProfile) { p.PersonalSpaceNeed = 0.80; p.EmotionalIntimacySens = 0.85; p.Orientation.ExclusivityPreference = 0.20 },
		"L": func(p *intimacy.IntimacyPsychologyProfile) { p.SeparationSens = 0.90; p.FearOfAbandonment = 0.85 },
	}

	for expID := 1; expID <= 30; expID++ {
		mgr := intimacy.NewManager(b.Intimacy)
		for k, fn := range profileTweaks {
			p := mgr.InitAgent("Agent_"+k, 25, base)
			fn(&p)
			mgr.SetProfile(p)
		}
		actor := fmt.Sprintf("Agent_%c", 'A'+(expID-1)%12)
		st := mgr.UpdateTargetPsychology(actor, "Target", 0.65, 0.60, 0.70, 0.65, 0.55, 0.5, 0.5, 0.2, 0.25, 0.2, 0.45, 0.5, 1000)
		mgr.StepAll(24.0, 87400)
		if ok, _ := intimacy.CanExecuteIntimateAction(st, false); ok {
			t.Fatalf("Exp %02d violated consent isolation", expID)
		}
	}
	t.Log("12 experimental profiles and 30 intimacy psychology experiments passed")
}

func TestIntimacySQLiteSaveAndRestore(t *testing.T) {
	b := loadTestBundle(t)
	dbPath := filepath.Join(t.TempDir(), "intimacy_test.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer store.Close()

	eng, err := app.NewEngine(b, store, true)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	eng.Intimacy.UpdateTargetPsychology("lin_chuan", "chen_yu", 0.7, 0.6, 0.75, 0.7, 0.6, 0.5, 0.4, 0.1, 0.2, 0.1, 0.3, 0.6, 500)
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}

	eng2, err := app.NewEngine(b, store, false)
	if err != nil {
		t.Fatalf("NewEngine restore: %v", err)
	}
	st, ok := eng2.Intimacy.GetState("lin_chuan", "chen_yu")
	if !ok || st.RomanticInterest <= 0 {
		t.Fatalf("expected restored intimacy state, got %+v", st)
	}
}

func TestIntimacySparseScale100To1000Agents(t *testing.T) {
	b := loadTestBundle(t)
	sizes := []int{100, 500, 1000}
	tr := personality.Traits{Openness: 0.7, Extraversion: 0.6, SelfEsteem: 0.65, Empathy: 0.7, Conscientiousness: 0.6, Agreeableness: 0.6}

	for _, n := range sizes {
		mgr := intimacy.NewManager(b.Intimacy)
		for i := 0; i < n; i++ {
			mgr.InitAgent(fmt.Sprintf("ag_%04d", i), 25, tr)
		}
		var evalTimes []time.Duration
		start := time.Now()
		for i := 0; i < n; i++ {
			a := fmt.Sprintf("ag_%04d", i)
			bID := fmt.Sprintf("ag_%04d", (i+1)%n)
			t0 := time.Now()
			mgr.UpdateTargetPsychology(a, bID, 0.6, 0.55, 0.65, 0.60, 0.50, 0.5, 0.4, 0.1, 0.2, 0.2, 0.3, 0.6, 1000)
			evalTimes = append(evalTimes, time.Since(t0))
		}
		for d := 0; d < 365; d += 5 {
			mgr.StepAll(120.0, int64(1000+d*86400))
		}
		elapsed := time.Since(start)
		sort.Slice(evalTimes, func(i, j int) bool { return evalTimes[i] < evalTimes[j] })
		p95 := evalTimes[int(float64(len(evalTimes))*0.95)]
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		t.Logf("N=%d agents (365d): active_states=%d total=%v p95_eval=%v heap_alloc_mb=%.2f",
			n, mgr.ActiveStateCount(), elapsed, p95, float64(ms.HeapAlloc)/(1024*1024))
	}
}
