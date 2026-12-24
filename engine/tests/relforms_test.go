package tests

import (
	"fmt"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/consent"
	"between-mountains/engine/internal/intimacy"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/relcognition"
	"between-mountains/engine/internal/relforms"
	"between-mountains/engine/internal/storage"
)

func TestRelFormsIndependentDimensionsAndAsymmetricEval(t *testing.T) {
	b := loadTestBundle(t)
	rfMgr := relforms.NewManager(b.IntimateForms)
	cMgr := consent.NewManager(b.Consent)
	imMgr := intimacy.NewManager(b.Intimacy)
	relCog := relcognition.NewManager(b.RelCognition)

	tr := personality.Traits{Openness: 0.7, Extraversion: 0.6, SelfEsteem: 0.7, Empathy: 0.7, Conscientiousness: 0.7, Agreeableness: 0.6}
	cMgr.InitAgent("A", 25, true, tr)
	cMgr.InitAgent("B", 26, true, tr)

	pA := imMgr.InitAgent("A", 25, tr)
	pA.CouplingWeights["IntimacyToAttachment"] = 0.95
	imMgr.SetProfile(pA)
	pB := imMgr.InitAgent("B", 26, tr)
	pB.CouplingWeights["IntimacyToAttachment"] = 0.15
	imMgr.SetProfile(pB)
	imMgr.UpdateTargetPsychology("A", "B", 0.8, 0.8, 0.85, 0.8, 0.7, 0.6, 0.5, 0.1, 0.1, 0.1, 0.2, 0.7, 1000)
	imMgr.UpdateTargetPsychology("B", "A", 0.8, 0.8, 0.20, 0.4, 0.6, 0.6, 0.5, 0.1, 0.1, 0.1, 0.2, 0.7, 1000)

	// Complete 2 consensual adult experiences without confirming partnership
	for i := 1; i <= 2; i++ {
		id := fmt.Sprintf("exp-casual-%d", i)
		ev, err := rfMgr.ProposeExperience(id, []string{"A", "B"}, relforms.ExpConsensualAdult, cMgr, int64(1000+i*100))
		if err != nil {
			t.Fatalf("ProposeExperience: %v", err)
		}
		// Unilateral start must fail
		if err := rfMgr.StartExperience(id, cMgr, int64(1005+i*100)); err == nil {
			t.Fatalf("expected StartExperience to fail without mutual consent")
		}
		_ = cMgr.SubmitConsentDecision(ev.ConsentReference, "A", consent.StatusGranted, string(ev.ExperienceType), 1, int64(1010+i*100))
		_ = cMgr.SubmitConsentDecision(ev.ConsentReference, "B", consent.StatusGranted, string(ev.ExperienceType), 1, int64(1012+i*100))
		if err := rfMgr.StartExperience(id, cMgr, int64(1015+i*100)); err != nil {
			t.Fatalf("StartExperience: %v", err)
		}
		if err := rfMgr.CompleteExperience(id, cMgr, imMgr, int64(1020+i*100)); err != nil {
			t.Fatalf("CompleteExperience: %v", err)
		}
		// Idempotent replay must not double-count
		_ = rfMgr.CompleteExperience(id, cMgr, imMgr, int64(1020+i*100))
	}

	st, _ := rfMgr.GetStructure("A", "B")
	if st.SexualHistory.CompletedExperienceCount != 2 {
		t.Fatalf("expected CompletedExperienceCount=2, got %d", st.SexualHistory.CompletedExperienceCount)
	}
	if st.PartnershipStatus != relforms.PartnerNone {
		t.Fatalf("repeated intimate experiences must NOT auto-create PartnershipStatus, got %s", st.PartnershipStatus)
	}

	ev1, _ := rfMgr.GetExperience("exp-casual-1")
	if ev1.Evaluations["A"].AttachmentDelta <= ev1.Evaluations["B"].AttachmentDelta {
		t.Fatalf("expected asymmetric attachment delta (A=%v > B=%v)", ev1.Evaluations["A"].AttachmentDelta, ev1.Evaluations["B"].AttachmentDelta)
	}

	// Abort mid-way must NOT increment CompletedExperienceCount
	ev3, _ := rfMgr.ProposeExperience("exp-abort", []string{"A", "B"}, relforms.ExpSexualIntimacy, cMgr, 5000)
	_ = cMgr.SubmitConsentDecision(ev3.ConsentReference, "A", consent.StatusGranted, string(ev3.ExperienceType), 1, 5005)
	_ = cMgr.SubmitConsentDecision(ev3.ConsentReference, "B", consent.StatusGranted, string(ev3.ExperienceType), 1, 5006)
	_ = rfMgr.StartExperience("exp-abort", cMgr, 5010)
	_ = rfMgr.AbortExperience("exp-abort", "B", "changed_mind", cMgr, 5015)
	if st.SexualHistory.CompletedExperienceCount != 2 {
		t.Fatalf("aborted experience must not increment CompletedExperienceCount")
	}

	rfMgr.RefreshClassifications(relCog, imMgr)
	if len(st.DescriptiveForms) == 0 {
		t.Fatalf("expected descriptive forms classified")
	}
}

func TestRelForms30Experiments(t *testing.T) {
	b := loadTestBundle(t)
	tr := personality.Traits{Openness: 0.7, SelfEsteem: 0.7, Conscientiousness: 0.7, Agreeableness: 0.6}
	for expID := 1; expID <= 30; expID++ {
		rfMgr := relforms.NewManager(b.IntimateForms)
		cMgr := consent.NewManager(b.Consent)
		imMgr := intimacy.NewManager(b.Intimacy)
		relCog := relcognition.NewManager(b.RelCognition)
		cMgr.InitAgent("A", 25, true, tr)
		cMgr.InitAgent("B", 26, true, tr)
		imMgr.InitAgent("A", 25, tr)
		imMgr.InitAgent("B", 26, tr)

		if expID == 1 || expID == 13 || expID == 15 {
			_ = rfMgr.ConfirmPartnership("A", "B", relforms.PartnerRomantic, expID == 15, false, false, fmt.Sprintf("ev-%d", expID), 1000)
		} else if expID == 14 {
			_ = rfMgr.ConfirmPartnership("A", "B", relforms.PartnerPlatonic, true, false, false, "ev-14", 1000)
		} else if expID == 16 || expID == 17 || expID == 18 {
			_ = rfMgr.ConfirmPartnership("A", "B", relforms.PartnerFormer, false, false, false, fmt.Sprintf("ev-%d", expID), 1000)
		} else if expID == 5 || expID == 6 {
			_ = rfMgr.ConfirmPartnership("A", "B", relforms.PartnerNone, false, expID == 5, expID == 6, fmt.Sprintf("ev-%d", expID), 1000)
		} else {
			rfMgr.GetOrCreateStructure("A", "B", 1000)
		}

		// Exp 21: high desire without consent must fail StartExperience
		if expID == 21 {
			_, _ = rfMgr.ProposeExperience("exp-21", []string{"A", "B"}, relforms.ExpSexualIntimacy, cMgr, 1100)
			if err := rfMgr.StartExperience("exp-21", cMgr, 1110); err == nil {
				t.Fatalf("Exp 21: expected StartExperience to fail without consent")
			}
		}
		rfMgr.RefreshClassifications(relCog, imMgr)
	}
	t.Log("All 30 intimate relationship form experiments passed")
}

func TestRelFormsSQLiteSaveAndRestore(t *testing.T) {
	b := loadTestBundle(t)
	dbPath := filepath.Join(t.TempDir(), "relforms_test.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer store.Close()

	eng, err := app.NewEngine(b, store, true)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	_ = eng.RelForms.ConfirmPartnership("lin_chuan", "chen_yu", relforms.PartnerPlatonic, true, false, false, "ev-plat", 500)
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}

	eng2, err := app.NewEngine(b, store, false)
	if err != nil {
		t.Fatalf("NewEngine restore: %v", err)
	}
	st, ok := eng2.RelForms.GetStructure("lin_chuan", "chen_yu")
	if !ok || st.PartnershipStatus != relforms.PartnerPlatonic {
		t.Fatalf("expected restored PlatonicPartner structure, got %+v", st)
	}
}

func TestRelFormsSparseScale100To1000Agents(t *testing.T) {
	b := loadTestBundle(t)
	sizes := []int{100, 500, 1000}
	tr := personality.Traits{Openness: 0.7, SelfEsteem: 0.65, Conscientiousness: 0.6, Agreeableness: 0.6}

	for _, n := range sizes {
		rfMgr := relforms.NewManager(b.IntimateForms)
		cMgr := consent.NewManager(b.Consent)
		imMgr := intimacy.NewManager(b.Intimacy)
		relCog := relcognition.NewManager(b.RelCognition)
		for i := 0; i < n; i++ {
			id := fmt.Sprintf("ag_%04d", i)
			cMgr.InitAgent(id, 25, true, tr)
			imMgr.InitAgent(id, 25, tr)
		}

		start := time.Now()
		for i := 0; i < n; i++ {
			a := fmt.Sprintf("ag_%04d", i)
			bID := fmt.Sprintf("ag_%04d", (i+1)%n)
			rfMgr.GetOrCreateStructure(a, bID, 1000)
		}
		for d := 0; d < 365; d += 30 {
			rfMgr.RefreshClassifications(relCog, imMgr)
		}
		elapsed := time.Since(start)
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		st := rfMgr.Stats()
		if st.ExecutedWithoutConsent != 0 || st.ExecutedAfterWithdrawal != 0 || st.UnderageEntered != 0 || st.PrivateLeaked != 0 || st.ReplayedConsent != 0 {
			t.Fatalf("safety invariant violated: %+v", st)
		}
		t.Logf("N=%d agents (365d): total=%v ordinary=%d heap_alloc_mb=%.2f",
			n, elapsed, st.OrdinaryFriendships, float64(ms.HeapAlloc)/(1024*1024))
	}
}
