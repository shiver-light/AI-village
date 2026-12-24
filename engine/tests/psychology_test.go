package tests

import (
	"math"
	"path/filepath"
	"testing"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/experiment"
	"between-mountains/engine/internal/needs"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/psychology"
	"between-mountains/engine/internal/storage"
)

func TestPsychSelfConceptAndDiscrepancy(t *testing.T) {
	tr := personality.Traits{Openness: 0.7, Conscientiousness: 0.7, Extraversion: 0.6, SelfEsteem: 0.55}
	sc := psychology.NewSelfConcept(tr, 0.03)

	if len(sc.Dimensions) != 16 {
		t.Fatalf("expected 16 self dimensions, got %d", len(sc.Dimensions))
	}
	// Unknown reflected evaluation must stay Unknown
	if _, ok := sc.GetReflected("chen_yu", "WorkCompetence"); ok {
		t.Fatalf("expected unknown reflected evaluation initially")
	}

	// Update reflected self from explicit feedback
	psychology.UpdateReflectedSelf(sc, "chen_yu", "WorkCompetence", 0.80, 0.70, "ev1", 1000)
	re, ok := sc.GetReflected("chen_yu", "WorkCompetence")
	if !ok || re.Value < 0.75 {
		t.Fatalf("expected reflected evaluation to update, got %+v ok=%v", re, ok)
	}

	// Zero-weight discrepancy edge case
	for _, d := range sc.Dimensions {
		d.Importance = 0
	}
	rep := psychology.ComputeDiscrepancies(sc, nil, nil)
	if rep.HasValidWeights || rep.IdealDiscrepancy != 0 {
		t.Fatalf("expected zero-weight discrepancy to be invalid/0, got %+v", rep)
	}
}

func TestPsychAppraisalAttributionAndReappraisal(t *testing.T) {
	b := loadTestBundle(t)
	eng := psychology.NewEngine(b.Psychology)
	tr := personality.Traits{Neuroticism: 0.85, Empathy: 0.7, SelfEsteem: 0.20}
	st := eng.InitAgent("lin_chuan", tr)

	// Initial ambiguous rejection -> version 1
	tr1, ok := eng.ProcessPerceivedEvent(psychology.PerceivedEvent{
		EventID: "rej_1", EventType: "InvitationRejected", AgentID: "lin_chuan", OtherAgentID: "chen_yu",
		HasExplanation: false, ExpectedOutcome: 0.70, ActualOutcome: 0.20, Importance: 0.65, RelImportance: 0.6, WorldTime: 1000,
	}, tr, needs.DefaultState(), nil, 1)
	if !ok {
		t.Fatalf("expected appraisal to succeed")
	}
	// Idempotent duplicate version 1 must be ignored
	if _, ok2 := eng.ProcessPerceivedEvent(psychology.PerceivedEvent{
		EventID: "rej_1", EventType: "InvitationRejected", AgentID: "lin_chuan", OtherAgentID: "chen_yu",
		HasExplanation: false, ExpectedOutcome: 0.70, ActualOutcome: 0.20, Importance: 0.65, WorldTime: 1000,
	}, tr, needs.DefaultState(), nil, 1); ok2 {
		t.Fatalf("duplicate evalVersion=1 should be ignored")
	}

	// Reappraisal with new information (version 2: chen_yu was unwell/busy)
	tr2, ok3 := eng.ProcessPerceivedEvent(psychology.PerceivedEvent{
		EventID: "rej_1", EventType: "InvitationRejected", AgentID: "lin_chuan", OtherAgentID: "chen_yu",
		HasExplanation: true, ExplanationKind: "busy", ExpectedOutcome: 0.70, ActualOutcome: 0.20, Importance: 0.65, WorldTime: 1500,
	}, tr, needs.DefaultState(), nil, 2)
	if !ok3 {
		t.Fatalf("expected reappraisal version 2 to succeed")
	}
	if tr2.Appraisal.Intentionality >= tr1.Appraisal.Intentionality {
		t.Fatalf("expected reappraisal (busy) to reduce perceived intentionality: %v -> %v", tr1.Appraisal.Intentionality, tr2.Appraisal.Intentionality)
	}
	_ = st
}

func TestPsychComplexEmotionsMetaAndDynamics(t *testing.T) {
	b := loadTestBundle(t)
	eng := psychology.NewEngine(b.Psychology)
	tr := personality.Traits{Openness: 0.8, Empathy: 0.75, Jealousy: 0.75, Honesty: 0.8, Neuroticism: 0.5, SelfEsteem: 0.5}
	st := eng.InitAgent("a", tr)

	// CompetitorFailed -> Schadenfreude + Meta-emotion Guilt coexist!
	eng.ProcessPerceivedEvent(psychology.PerceivedEvent{
		EventID: "comp_1", EventType: "CompetitorFailed", AgentID: "a", OtherAgentID: "b",
		RelRivalry: 0.85, Importance: 0.75, WorldTime: 1000,
	}, tr, needs.DefaultState(), nil, 1)

	var hasSchad, hasGuilt bool
	for _, ep := range st.Episodes {
		if ep.Active && ep.EmotionType == "Schadenfreude" && ep.Intensity > 0.05 {
			hasSchad = true
		}
		if ep.Active && ep.EmotionType == "Guilt" && ep.Intensity > 0.05 {
			hasGuilt = true
		}
		if math.IsNaN(ep.Intensity) || math.IsInf(ep.Intensity, 0) || ep.Intensity < 0 || ep.Intensity > 1 {
			t.Fatalf("invalid emotion intensity: %+v", ep)
		}
	}
	if !hasSchad || !hasGuilt {
		t.Fatalf("expected Schadenfreude and meta-Guilt to coexist: schad=%v guilt=%v", hasSchad, hasGuilt)
	}

	// Half-life decay over 12 hours reduces intensity
	before := st.Episodes["Schadenfreude|b"].Intensity
	eng.StepDynamics(12*3600, 12*3600+1000)
	if ep, ok := st.Episodes["Schadenfreude|b"]; ok && ep.Intensity >= before {
		t.Fatalf("expected emotion decay over 12h: %v -> %v", before, ep.Intensity)
	}
}

func TestPsychTendenciesConflictsAndSQLiteRestore(t *testing.T) {
	b := loadTestBundle(t)
	dbPath := filepath.Join(t.TempDir(), "psych_test.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	eng, err := app.NewEngine(b, store, true)
	if err != nil {
		t.Fatal(err)
	}

	// Simulate 1 day with psychology enabled
	for i := 0; i < 8640; i++ {
		eng.StepSim(10)
	}
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatal(err)
	}
	st1, ok := eng.Psych.GetState("lin_chuan")
	if !ok || len(st1.SelfConcept.Dimensions) != 16 {
		t.Fatalf("expected lin_chuan psych state")
	}

	// Restore from SQLite
	eng2, err := app.NewEngine(b, store, false)
	if err != nil {
		t.Fatal(err)
	}
	st2, ok := eng2.Psych.GetState("lin_chuan")
	if !ok || math.Abs(st1.Mood.Valence-st2.Mood.Valence) > 0.001 || math.Abs(st1.SelfConcept.Core.SelfEsteem-st2.SelfConcept.Core.SelfEsteem) > 0.001 {
		t.Fatalf("psychology state mismatch after SQLite restore")
	}
}

func TestPsychLabExperimentsAndAblation(t *testing.T) {
	b := loadTestBundle(t)
	outDir := filepath.Join(t.TempDir(), "psych_lab")
	reps, err := experiment.RunAllPsychologyExperiments(b, outDir, "", 30, 20261224)
	if err != nil {
		t.Fatalf("RunAllPsychologyExperiments failed: %v", err)
	}
	if len(reps) != 11 {
		t.Fatalf("expected 10 scenarios + ablation = 11 reports, got %d", len(reps))
	}
	// Verify shame_repairability: A_ImmediateRepair has higher repair_tendency than C_Unrepairable
	sr := reps["shame_repairability"]
	if sr.Groups[0].Metrics["repair_tendency"].Mean <= sr.Groups[2].Metrics["repair_tendency"].Mean {
		t.Fatalf("expected high repairability to yield higher repair_tendency than unrepairable")
	}
}
