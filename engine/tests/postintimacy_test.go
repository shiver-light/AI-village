package tests

import (
	"fmt"
	"math"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/intimacy"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/postintimacy"
	"between-mountains/engine/internal/storage"
)

func TestPostIntimacyAsymmetryTimeCurvesAndReappraisal(t *testing.T) {
	b := loadTestBundle(t)
	piMgr := postintimacy.NewManager(b.PostIntimacy)
	imMgr := intimacy.NewManager(b.Intimacy)

	trA := personality.Traits{Openness: 0.7, Empathy: 0.9, SelfEsteem: 0.6, Conscientiousness: 0.6}
	trB := personality.Traits{Openness: 0.5, Independence: 0.9, SelfEsteem: 0.7, Conscientiousness: 0.7}
	pA := imMgr.InitAgent("A", 25, trA)
	pA.CouplingWeights["IntimacyToAttachment"] = 0.95
	pB := imMgr.InitAgent("B", 26, trB)
	pB.PersonalSpaceNeed = 0.90
	pB.IntimacyAvoidance = 0.70

	imA := imMgr.UpdateTargetPsychology("A", "B", 0.8, 0.8, 0.85, 0.80, 0.70, 0.6, 0.4, 0.1, 0.1, 0.1, 0.3, 0.7, 1000)
	imB := imMgr.UpdateTargetPsychology("B", "A", 0.8, 0.8, 0.25, 0.40, 0.50, 0.6, 0.4, 0.1, 0.2, 0.2, 0.1, 0.7, 1000)

	stA := piMgr.RegisterCompletedExperience("exp-1", "A", "B", pA, imA, 0.90, 1000)
	stB := piMgr.RegisterCompletedExperience("exp-1", "B", "A", pB, imB, 0.85, 1000)
	// Idempotent re-registration
	piMgr.RegisterCompletedExperience("exp-1", "A", "B", pA, imA, 0.90, 1000)
	if piMgr.Stats().RegisteredExperiences != 2 {
		t.Fatalf("expected 2 registered states, got %d", piMgr.Stats().RegisteredExperiences)
	}

	if stA.ImmediateEvaluation.TemporaryAttachmentAct <= stB.ImmediateEvaluation.TemporaryAttachmentAct {
		t.Fatalf("expected A attachment activation > B")
	}
	if stB.ImmediateEvaluation.DesireForDistance <= stA.ImmediateEvaluation.DesireForDistance {
		t.Fatalf("expected B distance desire > A")
	}

	// Unavailable target subsequent check must NOT be classified as malice
	piMgr.RecordSubsequentInteraction("exp-1", "A", false, 0, true, 1000+3600)
	if stA.Expectation.Status != postintimacy.ExpStatusInfoUnavailable {
		t.Fatalf("expected InformationUnavailable, got %s", stA.Expectation.Status)
	}

	// Step through all 90 days of delayed evaluations
	for d := 0; d <= 90; d++ {
		piMgr.StepDueEvaluations(1000 + int64(d)*86400)
	}
	if stA.ConsolidationStatus != "Consolidated" {
		t.Fatalf("expected Consolidated after 90d, got %s", stA.ConsolidationStatus)
	}
	if math.IsNaN(stA.CurrentEvaluation.EmotionalWarmth) || stA.CurrentEvaluation.EmotionalWarmth > 1.0 {
		t.Fatalf("invalid warmth value: %v", stA.CurrentEvaluation.EmotionalWarmth)
	}

	// Reappraisal must preserve ImmediateEvaluation untouched
	origPleasure := stA.ImmediateEvaluation.Pleasure
	if err := piMgr.ReappraiseExperience("exp-1", "A", "一段让我更了解自己的经历", 0.25, 0.65, 1000+95*86400); err != nil {
		t.Fatalf("ReappraiseExperience: %v", err)
	}
	if stA.ImmediateEvaluation.Pleasure != origPleasure {
		t.Fatalf("reappraisal must never overwrite ImmediateEvaluation")
	}
	if stA.CurrentInterpretation != "一段让我更了解自己的经历" {
		t.Fatalf("expected updated CurrentInterpretation")
	}
}

func TestPostIntimacy36Experiments(t *testing.T) {
	b := loadTestBundle(t)
	tr := personality.Traits{Openness: 0.7, SelfEsteem: 0.6, Empathy: 0.7, Conscientiousness: 0.6}
	for expID := 1; expID <= 36; expID++ {
		piMgr := postintimacy.NewManager(b.PostIntimacy)
		imMgr := intimacy.NewManager(b.Intimacy)
		pA := imMgr.InitAgent("A", 25, tr)
		imA := imMgr.UpdateTargetPsychology("A", "B", 0.7, 0.6, 0.7, 0.65, 0.5, 0.5, 0.4, 0.1, 0.2, 0.2, 0.3, 0.6, 1000)
		st := piMgr.RegisterCompletedExperience(fmt.Sprintf("exp-%02d", expID), "A", "B", pA, imA, 0.80, 1000)
		if expID == 10 {
			piMgr.RecordSubsequentInteraction(st.ExperienceID, "A", false, 0, true, 5000)
			if st.Expectation.Status != postintimacy.ExpStatusInfoUnavailable {
				t.Fatalf("Exp 10 expected InformationUnavailable")
			}
		}
		piMgr.StepDueEvaluations(1000 + 30*86400)
	}
	t.Log("All 36 post-intimacy psychology experiments passed")
}

func TestPostIntimacySQLiteSaveAndRestore(t *testing.T) {
	b := loadTestBundle(t)
	dbPath := filepath.Join(t.TempDir(), "postintimacy_test.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer store.Close()

	eng, err := app.NewEngine(b, store, true)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	pA, _ := eng.Intimacy.GetProfile("lin_chuan")
	imA := eng.Intimacy.UpdateTargetPsychology("lin_chuan", "chen_yu", 0.7, 0.6, 0.75, 0.7, 0.6, 0.5, 0.4, 0.1, 0.2, 0.1, 0.3, 0.6, 500)
	eng.PostIntimacy.RegisterCompletedExperience("exp-save", "lin_chuan", "chen_yu", pA, imA, 0.85, 500)
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}

	eng2, err := app.NewEngine(b, store, false)
	if err != nil {
		t.Fatalf("NewEngine restore: %v", err)
	}
	st, ok := eng2.PostIntimacy.GetState("exp-save", "lin_chuan")
	if !ok || st.ImmediateEvaluation.Pleasure != 0.85 {
		t.Fatalf("expected restored post-intimacy state, got %+v", st)
	}
}

func TestPostIntimacySparseScale100To1000Agents(t *testing.T) {
	b := loadTestBundle(t)
	sizes := []int{100, 500, 1000}
	tr := personality.Traits{Openness: 0.7, SelfEsteem: 0.65, Empathy: 0.7, Conscientiousness: 0.6}

	for _, n := range sizes {
		piMgr := postintimacy.NewManager(b.PostIntimacy)
		imMgr := intimacy.NewManager(b.Intimacy)
		p := imMgr.InitAgent("proto", 25, tr)
		imSt := imMgr.UpdateTargetPsychology("proto", "t", 0.7, 0.6, 0.7, 0.65, 0.5, 0.5, 0.4, 0.1, 0.2, 0.2, 0.3, 0.6, 1000)

		start := time.Now()
		for i := 0; i < n; i++ {
			a := fmt.Sprintf("ag_%04d", i)
			bID := fmt.Sprintf("ag_%04d", (i+1)%n)
			piMgr.RegisterCompletedExperience(fmt.Sprintf("e_%d", i), a, bID, p, imSt, 0.8, 1000)
		}
		for d := 0; d <= 365; d += 5 {
			piMgr.StepDueEvaluations(1000 + int64(d)*86400)
		}
		elapsed := time.Since(start)
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		st := piMgr.Stats()
		t.Logf("N=%d agents (365d): total=%v evals=%d consolidated=%d heap_alloc_mb=%.2f",
			n, elapsed, st.EvaluationsExecuted, st.ConsolidatedMemories, float64(ms.HeapAlloc)/(1024*1024))
	}
}
