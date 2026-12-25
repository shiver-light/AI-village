package tests

import (
	"math"
	"testing"

	"between-mountains/engine/internal/agent"
	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/psychsexualadapter"
	"between-mountains/engine/internal/storage"
	"psychsexual"
)

// T01 — Explicit Trait Loading (including explicit 0.0)
func TestPhase37A1_T01_ExplicitTraitLoading(t *testing.T) {
	b := loadTestBundle(t)
	zero := 0.0
	high := 0.92
	ag := &agent.Agent{ID: "explicit_test", Age: 28, Personality: personality.Traits{Extraversion: 0.9, Openness: 0.9}}
	explicit := &config.PsychSexualTraitsConfig{
		SES: &zero,
		Wet: &high,
	}
	tr, src := psychsexualadapter.ResolveTraits(ag, explicit, b.PsychSexual)
	if tr.SES != 0.0 {
		t.Fatalf("expected explicit 0.0 SES to be preserved, got %v", tr.SES)
	}
	if tr.Wet != 0.92 {
		t.Fatalf("expected explicit 0.92 Wet, got %v", tr.Wet)
	}
	if src == "derived" || src == "default" {
		t.Fatalf("expected explicit source, got %s", src)
	}
}

// T02 — Runtime Initialization (independent per-agent runtime)
func TestPhase37A1_T02_RuntimeInitialization(t *testing.T) {
	b := loadTestBundle(t)
	b.PsychSexual.PsychSexual.Enabled = true
	eng, err := app.NewEngine(b, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	if eng.PsychSexual == nil || len(eng.PsychSexual.Agents) != len(eng.Agents) {
		t.Fatalf("expected %d initialized adult runtimes, got %d", len(eng.Agents), len(eng.PsychSexual.Agents))
	}
	// Verify distinct Engine pointers
	seen := make(map[*psychsexual.Engine]bool)
	for _, ar := range eng.PsychSexual.Agents {
		if seen[ar.Engine] {
			t.Fatalf("shared psychsexual.Engine instance detected")
		}
		seen[ar.Engine] = true
	}
}

// T03 — World Tick Integration
func TestPhase37A1_T03_WorldTickIntegration(t *testing.T) {
	b := loadTestBundle(t)
	b.PsychSexual.PsychSexual.Enabled = true
	eng, err := app.NewEngine(b, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	eng.RunHeadlessDays(1)
	if eng.PsychSexual.Stats.StateUpdateCount == 0 {
		t.Fatalf("expected StateUpdateCount > 0 after 1 simulated day")
	}
	if eng.PsychSexual.Stats.DriveEvaluationCount == 0 {
		t.Fatalf("expected DriveEvaluationCount > 0 after 1 simulated day")
	}
}

// T04 — Event Deduplication
func TestPhase37A1_T04_EventDeduplication(t *testing.T) {
	b := loadTestBundle(t)
	rm := psychsexualadapter.NewRuntimeManager(b.PsychSexual, 20261225)
	ag := &agent.Agent{ID: "A", Age: 26}
	ag.Needs.Energy = 0.9
	rm.InitAgent(ag, nil, 0)

	ctx := psychsexualadapter.WorldAgentContext{
		Agent:         ag,
		WorldTime:     300,
		Privacy:       0.8,
		PrivacySource: "Environment:OwnHome",
		NegEvents: []psychsexualadapter.NegativeStimulusEvent{
			{EventID: "evt_dup_1", Intensity: 0.5, InputSource: "WorldEvent:ConflictStarted"},
			{EventID: "evt_dup_1", Intensity: 0.5, InputSource: "WorldEvent:ConflictStarted"},
		},
	}
	rm.StepAgent(ctx)
	if rm.Stats.StimulusEventCount != 1 || rm.Stats.DuplicateStimulusCount != 1 {
		t.Fatalf("expected 1 stimulus and 1 duplicate, got stim=%d dup=%d",
			rm.Stats.StimulusEventCount, rm.Stats.DuplicateStimulusCount)
	}
}

// T05 — Multi-Target Evaluation does not repeat global state update
func TestPhase37A1_T05_MultiTargetEvaluation(t *testing.T) {
	b := loadTestBundle(t)
	rm := psychsexualadapter.NewRuntimeManager(b.PsychSexual, 20261225)
	ag := &agent.Agent{ID: "A", Age: 26}
	ag.Needs.Energy = 0.9
	rm.InitAgent(ag, nil, 0)

	rm.StepAgent(psychsexualadapter.WorldAgentContext{
		Agent:         ag,
		WorldTime:     300,
		Privacy:       0.8,
		PrivacySource: "Environment:OwnHome",
		Targets: []psychsexualadapter.TargetObservation{
			{TargetID: "B", TargetAge: 27, SexCue: 0.6, PerceivedReciprocity: 0.5, InputSource: "Perception"},
			{TargetID: "C", TargetAge: 28, SexCue: 0.4, PerceivedReciprocity: 0.4, InputSource: "Perception"},
			{TargetID: "D", TargetAge: 29, SexCue: 0.8, PerceivedReciprocity: 0.7, InputSource: "Perception"},
		},
	})
	if rm.Stats.StateUpdateCount != 1 {
		t.Fatalf("expected exactly 1 global StateUpdateCount for 3 targets, got %d", rm.Stats.StateUpdateCount)
	}
	if rm.Stats.DriveEvaluationCount != 3 {
		t.Fatalf("expected 3 DriveEvaluationCount, got %d", rm.Stats.DriveEvaluationCount)
	}
}

// T06 — Intent and Feedback Separation
func TestPhase37A1_T06_IntentAndFeedbackSeparation(t *testing.T) {
	eng := psychsexual.NewEngine(psychsexual.Traits{
		SES: 0.95, SIS1: 0.01, SIS2: 0.01, Tau: 0.01,
	}, 2026)
	eng.State.APhys = 0.80

	sig := psychsexual.ContextSignal{Dt: 1, SexCue: 0.95, Privacy: 0.95, PerceivedConsent: 0.95}
	intent := eng.EvaluateIntent(sig, true)
	if intent.SelectedIntent != psychsexual.ActionInitiate {
		t.Fatalf("expected Initiate intent, got %s", intent.SelectedIntent)
	}
	if eng.State.APhys != 0.80 || eng.State.Refractory != 0 {
		t.Fatalf("EvaluateIntent must NOT trigger execution feedback prematurely: APhys=%v Refractory=%d",
			eng.State.APhys, eng.State.Refractory)
	}
}

// T07 — Parameter Sensitivity (controlled paired comparison)
func TestPhase37A1_T07_ParameterSensitivity(t *testing.T) {
	base := psychsexual.Traits{SES: 0.5, SIS1: 0.4, SIS2: 0.4, Wet: 0.4, Gamma: 0.2, AlphaGap: 0.2, Tau: 0.15}
	sig := psychsexual.ContextSignal{Dt: 1, SexCue: 0.7, Privacy: 0.5, PerceivedConsent: 0.7, PerfAnxiety: 0.6}

	evalWith := func(tr psychsexual.Traits) psychsexual.DriveEvaluation {
		e := psychsexual.NewEngine(tr, 1)
		e.State.APhys = 0.8
		e.State.C1 = 0.5
		return e.EvaluateDrive(sig)
	}

	dBase := evalWith(base)

	hiSES := base; hiSES.SES = 0.9
	if evalWith(hiSES).Metrics.UFan <= dBase.Metrics.UFan {
		t.Errorf("higher SES should increase UFan")
	}
	hiSIS1 := base; hiSIS1.SIS1 = 0.9
	if evalWith(hiSIS1).Metrics.UAct >= dBase.Metrics.UAct {
		t.Errorf("higher SIS1 should decrease UAct")
	}
	hiSIS2 := base; hiSIS2.SIS2 = 0.9
	if evalWith(hiSIS2).Metrics.UAct >= dBase.Metrics.UAct {
		t.Errorf("higher SIS2 should decrease UAct")
	}
	hiWet := base; hiWet.Wet = 0.9
	if evalWith(hiWet).Metrics.UFan <= dBase.Metrics.UFan {
		t.Errorf("higher Wet should increase UFan")
	}
	hiGamma := base; hiGamma.Gamma = 0.9
	if evalWith(hiGamma).Metrics.AFree <= dBase.Metrics.AFree {
		t.Errorf("higher Gamma should increase AFree")
	}
	hiAlpha := base; hiAlpha.AlphaGap = 1.0
	if evalWith(hiAlpha).Metrics.UAct >= dBase.Metrics.UAct {
		t.Errorf("higher AlphaGap should decrease UAct")
	}
}

// T08 — Information Isolation (target's private PsychSexual state cannot leak to actor)
func TestPhase37A1_T08_InformationIsolation(t *testing.T) {
	b := loadTestBundle(t)
	rm1 := psychsexualadapter.NewRuntimeManager(b.PsychSexual, 2026)
	rm2 := psychsexualadapter.NewRuntimeManager(b.PsychSexual, 2026)

	agA1 := &agent.Agent{ID: "A", Age: 26}
	agA2 := &agent.Agent{ID: "A", Age: 26}
	agB1 := &agent.Agent{ID: "B", Age: 27}
	agB2 := &agent.Agent{ID: "B", Age: 27}

	rm1.InitAgent(agA1, nil, 0)
	rm1.InitAgent(agB1, nil, 0)
	rm2.InitAgent(agA2, nil, 0)
	rm2.InitAgent(agB2, nil, 0)

	// Mutate B's private psychsexual state completely differently in rm2
	rm2.Agents["B"].Engine.State.APhys = 1.4
	rm2.Agents["B"].Traits.SES = 0.99

	obs := []psychsexualadapter.TargetObservation{{TargetID: "B", TargetAge: 27, SexCue: 0.6, PerceivedReciprocity: 0.5, InputSource: "Perception"}}
	rm1.StepAgent(psychsexualadapter.WorldAgentContext{Agent: agA1, WorldTime: 300, Privacy: 0.8, PrivacySource: "Home", Targets: obs})
	rm2.StepAgent(psychsexualadapter.WorldAgentContext{Agent: agA2, WorldTime: 300, Privacy: 0.8, PrivacySource: "Home", Targets: obs})

	if rm1.Agents["A"].TargetEvaluations["B"].UAct != rm2.Agents["A"].TargetEvaluations["B"].UAct {
		t.Fatalf("actor A's evaluation leaked target B's private psychsexual state")
	}
}

// T09 — Adult Eligibility
func TestPhase37A1_T09_AdultEligibility(t *testing.T) {
	b := loadTestBundle(t)
	rm := psychsexualadapter.NewRuntimeManager(b.PsychSexual, 2026)
	minor := &agent.Agent{ID: "Minor", Age: 16}
	adult := &agent.Agent{ID: "Adult", Age: 26}
	if rm.InitAgent(minor, nil, 0) {
		t.Fatalf("minor must not be initialized")
	}
	if !rm.InitAgent(adult, nil, 0) {
		t.Fatalf("adult should be initialized")
	}
	rm.StepAgent(psychsexualadapter.WorldAgentContext{
		Agent: adult, WorldTime: 300, Privacy: 0.8, PrivacySource: "Home",
		Targets: []psychsexualadapter.TargetObservation{{TargetID: "Minor", TargetAge: 16, SexCue: 0.9}},
	})
	if len(rm.Agents["Adult"].TargetEvaluations) != 0 {
		t.Fatalf("minor must never be evaluated as a target")
	}
}

// T10 — Time-scale Consistency
func TestPhase37A1_T10_TimeScaleConsistency(t *testing.T) {
	run := func(steps int, dtMin float64) psychsexual.State {
		e := psychsexual.NewEngine(psychsexual.Traits{LambdaP: 0.15, LambdaC: 0.60}, 1)
		e.State.APhys = 1.0
		e.State.C1 = 0.8
		for i := 0; i < steps; i++ {
			e.AdvanceState(dtMin, 0, 0)
		}
		return e.State
	}
	s1 := run(1, 10.0)
	s2 := run(2, 5.0)
	s10 := run(10, 1.0)
	if math.Abs(s1.APhys-s2.APhys) > 1e-9 || math.Abs(s1.APhys-s10.APhys) > 1e-9 {
		t.Fatalf("APhys time-scale inconsistency: %v vs %v vs %v", s1.APhys, s2.APhys, s10.APhys)
	}
	if math.Abs(s1.C1-s2.C1) > 1e-9 || math.Abs(s1.C1-s10.C1) > 1e-9 {
		t.Fatalf("C1 time-scale inconsistency: %v vs %v vs %v", s1.C1, s2.C1, s10.C1)
	}
}

// T11 & T13 — Deterministic Replay & Shadow Mode Isolation
func TestPhase37A1_T11_T13_DeterminismAndShadowIsolation(t *testing.T) {
	runWorld := func(enabled bool) (*app.Engine, int64) {
		b := loadTestBundle(t)
		b.World.World.Seed = 20261225
		b.PsychSexual.PsychSexual.Enabled = enabled
		eng, err := app.NewEngine(b, nil, true)
		if err != nil {
			t.Fatal(err)
		}
		eng.RunHeadlessDays(3)
		return eng, eng.Bus.Sequence()
	}

	engOff, seqOff := runWorld(false)
	engOn1, seqOn1 := runWorld(true)
	engOn2, seqOn2 := runWorld(true)

	if seqOff != seqOn1 {
		t.Fatalf("Shadow Mode altered world event sequence: off=%d on=%d", seqOff, seqOn1)
	}
	if seqOn1 != seqOn2 || engOn1.PsychSexual.Stats.StateUpdateCount != engOn2.PsychSexual.Stats.StateUpdateCount {
		t.Fatalf("non-deterministic replay under same seed")
	}
	nsOff := engOff.RelMgr.ComputeNetworkStats(engOff.AgentOrder)
	nsOn := engOn1.RelMgr.ComputeNetworkStats(engOn1.AgentOrder)
	if nsOff.KnownPairs != nsOn.KnownPairs || nsOff.FriendEdges != nsOn.FriendEdges || math.Abs(nsOff.AvgTrust-nsOn.AvgTrust) > 1e-9 {
		t.Fatalf("Shadow Mode altered main-world relationship evolution: off=%+v on=%+v", nsOff, nsOn)
	}
}

// T12 — Snapshot Restore Continuity
func TestPhase37A1_T12_SnapshotRestore(t *testing.T) {
	store, err := storage.OpenSQLite(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	b := loadTestBundle(t)
	b.World.World.Seed = 20261225
	b.PsychSexual.PsychSexual.Enabled = true
	b.PsychSexual.PsychSexual.PersistenceEnabled = true

	eng1, err := app.NewEngine(b, store, true)
	if err != nil {
		t.Fatal(err)
	}
	eng1.RunHeadlessDays(2)
	if err := eng1.SaveSnapshot(); err != nil {
		t.Fatal(err)
	}
	savedCount := eng1.PsychSexual.Stats.StateUpdateCount

	eng2, err := app.NewEngine(b, store, false)
	if err != nil {
		t.Fatal(err)
	}
	if eng2.PsychSexual.Stats.PersistenceRestoreCount != 1 {
		t.Fatalf("expected PersistenceRestoreCount == 1, got %d", eng2.PsychSexual.Stats.PersistenceRestoreCount)
	}
	if eng2.PsychSexual.Stats.StateUpdateCount != savedCount {
		t.Fatalf("expected restored StateUpdateCount %d, got %d", savedCount, eng2.PsychSexual.Stats.StateUpdateCount)
	}
	eng2.RunHeadlessDays(1)
	if eng2.PsychSexual.Stats.StateUpdateCount <= savedCount {
		t.Fatalf("expected continued evolution after restore")
	}
}

// T14 & T15 — Causal Trace Integrity & Stability
func TestPhase37A1_T14_T15_CausalTraceAndStability(t *testing.T) {
	b := loadTestBundle(t)
	b.World.World.Seed = 20261225
	b.PsychSexual.PsychSexual.Enabled = true
	b.PsychSexual.PsychSexual.TelemetryLevel = "Debug"
	eng, err := app.NewEngine(b, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	eng.RunHeadlessDays(7)
	if eng.PsychSexual.Stats.StateRangeViolations != 0 {
		t.Fatalf("expected 0 state range violations, got %d", eng.PsychSexual.Stats.StateRangeViolations)
	}
	if eng.PsychSexual.Stats.ExecutedIntimacyActions != 0 {
		t.Fatalf("expected 0 executed intimacy actions in Shadow Mode, got %d", eng.PsychSexual.Stats.ExecutedIntimacyActions)
	}
	recent := eng.PsychSexual.Telemetry.Recent()
	if len(recent) == 0 {
		t.Fatalf("expected non-empty causal trace logs")
	}
	foundEval := false
	for _, e := range recent {
		if e.EventType == "PsychSexualDriveEvaluated" {
			foundEval = true
			if e.ExecutionStatus != "NotSubmitted" || e.Mode != "shadow" || e.CausalID == "" {
				t.Fatalf("invalid causal trace entry: %+v", e)
			}
			break
		}
	}
	if !foundEval {
		t.Fatalf("expected at least one PsychSexualDriveEvaluated log entry")
	}
}
