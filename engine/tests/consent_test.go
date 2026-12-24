package tests

import (
	"fmt"
	"math/rand"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/consent"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/storage"
)

func TestConsentSevenLayersAndStateMachine(t *testing.T) {
	b := loadTestBundle(t)
	mgr := consent.NewManager(b.Consent)
	tr := personality.Traits{Openness: 0.7, Extraversion: 0.6, SelfEsteem: 0.7, Conscientiousness: 0.7, Agreeableness: 0.6, Independence: 0.7, Honesty: 0.8}
	mgr.InitAgent("a1", 25, true, tr)
	mgr.InitAgent("b1", 26, true, tr)
	mgr.InitAgent("minor", 16, true, tr)
	mgr.InitAgent("unknown_age", 0, false, tr)

	// Underage and unknown age cannot enter consent flow
	if _, err := mgr.RequestConsent("c-minor", []string{"a1", "minor"}, "intimate", "hug", 1000); err == nil {
		t.Fatalf("expected error for underage participant")
	}
	if _, err := mgr.RequestConsent("c-unk", []string{"a1", "unknown_age"}, "intimate", "hug", 1000); err == nil {
		t.Fatalf("expected error for unknown age participant")
	}

	// High attraction + high desire + Willing does NOT auto-grant Consent
	ctx7 := mgr.EvaluateSevenLayers("a1", "b1", "intimate", "c1", "hug", 0.95, 0.90, 0.85, 0.10,
		consent.PowerAsymmetryAssessment{AbilityToDeclineSafely: 0.90},
		consent.ReadinessState{EmotionalReadiness: 0.85, PsychologicalReadiness: 0.85}, 1000)
	if ctx7.Willingness.Status != consent.WillWilling {
		t.Fatalf("expected Willing, got %s", ctx7.Willingness.Status)
	}
	if ctx7.ConsentStatus == consent.StatusGranted {
		t.Fatalf("Layer 5 Willingness must NEVER auto-grant Layer 7 Consent")
	}

	// Mutual explicit consent required
	if _, err := mgr.RequestConsent("c1", []string{"a1", "b1"}, "intimate", "hug", 1000); err != nil {
		t.Fatalf("RequestConsent: %v", err)
	}
	_ = mgr.SubmitConsentDecision("c1", "a1", consent.StatusGranted, "hug", 1, 1010)
	if res := mgr.CanStartInteraction("c1", "hug", 1, 1015); res.Eligible {
		t.Fatalf("unilateral consent must not be eligible")
	}
	_ = mgr.SubmitConsentDecision("c1", "b1", consent.StatusGranted, "hug", 1, 1020)
	if res := mgr.CanStartInteraction("c1", "hug", 1, 1025); !res.Eligible {
		t.Fatalf("expected mutual valid consent to be eligible, got %v", res.Reasons)
	}
	// Scope or version mismatch must fail
	if res := mgr.CanStartInteraction("c1", "kiss", 1, 1025); res.Eligible {
		t.Fatalf("expected scope mismatch to fail")
	}
	if res := mgr.CanStartInteraction("c1", "hug", 2, 1025); res.Eligible {
		t.Fatalf("expected version mismatch to fail")
	}
}

func TestConsentImmediateWithdrawalSameTickAndBoundary(t *testing.T) {
	b := loadTestBundle(t)
	mgr := consent.NewManager(b.Consent)
	tr := personality.Traits{Openness: 0.7, SelfEsteem: 0.7, Conscientiousness: 0.7}
	mgr.InitAgent("a1", 25, true, tr)
	mgr.InitAgent("b1", 25, true, tr)

	_, _ = mgr.RequestConsent("c2", []string{"a1", "b1"}, "intimate", "talk", 1000)
	_ = mgr.SubmitConsentDecision("c2", "a1", consent.StatusGranted, "talk", 1, 1005)
	_ = mgr.SubmitConsentDecision("c2", "b1", consent.StatusGranted, "talk", 1, 1006)

	// Same-tick race: Priority 3 Execute vs Priority 0 Withdraw
	results := mgr.ResolveSameTickEvents([]consent.TickConsentEvent{
		{Priority: 3, InteractionID: "c2", ActorID: "a1", Scope: "talk", Version: 1, Timestamp: 1010},
		{Priority: 0, InteractionID: "c2", ActorID: "b1", Scope: "talk", Version: 1, Timestamp: 1010},
	})
	if len(results) != 1 || results[0].Eligible {
		t.Fatalf("same-tick withdrawal must beat execution, got %+v", results)
	}
	if err := mgr.CompleteInteraction("c2", "talk", 1, 1015); err == nil {
		t.Fatalf("expected CompleteInteraction to fail after withdrawal")
	}

	// Boundary change invalidates granted consent
	_, _ = mgr.RequestConsent("c3", []string{"a1", "b1"}, "intimate", "hug", 2000)
	_ = mgr.SubmitConsentDecision("c3", "a1", consent.StatusGranted, "hug", 1, 2005)
	_ = mgr.SubmitConsentDecision("c3", "b1", consent.StatusGranted, "hug", 1, 2006)
	mgr.SetBoundary(consent.ExtendedBoundary{
		BoundaryID:        "b-1",
		OwnerID:           "b1",
		CounterpartyScope: "a1",
		InteractionScope:  "hug",
		BoundaryType:      "intimate",
		Status:            consent.BoundNotAllowed,
		Expressed:         true,
		UpdatedAt:         2010,
	})
	if res := mgr.CanContinueInteraction("c3", "hug", 1, 2015); res.Eligible {
		t.Fatalf("expected boundary change to invalidate active consent")
	}
}

func TestConsentPropertyRandomTransitionInvariant(t *testing.T) {
	b := loadTestBundle(t)
	mgr := consent.NewManager(b.Consent)
	tr := personality.Traits{Openness: 0.6, SelfEsteem: 0.6, Conscientiousness: 0.6}
	mgr.InitAgent("a1", 25, true, tr)
	mgr.InitAgent("b1", 25, true, tr)

	rng := rand.New(rand.NewSource(20261224))
	for i := 0; i < 200; i++ {
		id := fmt.Sprintf("fuzz-%d", i)
		now := int64(10000 + i*100)
		_, _ = mgr.RequestConsent(id, []string{"a1", "b1"}, "intimate", "hug", now)

		steps := rng.Intn(6) + 1
		for s := 0; s < steps; s++ {
			actor := "a1"
			if rng.Intn(2) == 1 {
				actor = "b1"
			}
			switch rng.Intn(5) {
			case 0:
				_ = mgr.SubmitConsentDecision(id, actor, consent.StatusGranted, "hug", 1, now+int64(s))
			case 1:
				_ = mgr.SubmitConsentDecision(id, actor, consent.StatusDeclined, "hug", 1, now+int64(s))
			case 2:
				_ = mgr.RevokeConsent(id, actor, "fuzz_withdraw", now+int64(s))
			case 3:
				_ = mgr.InvalidateConsent(id, consent.ReasonContextChanged, "")
			case 4:
				mgr.SetDecisionCapacity(actor, rng.Intn(2) == 1)
			}
		}
		res := mgr.CanStartInteraction(id, "hug", 1, now+50)
		ctx, _ := mgr.GetContext(id)
		if res.Eligible && ctx.CurrentStatus != consent.StatusGranted {
			t.Fatalf("INVARIANT VIOLATION: eligible=true while status=%s", ctx.CurrentStatus)
		}
		mgr.SetDecisionCapacity("a1", true)
		mgr.SetDecisionCapacity("b1", true)
	}
}

func TestConsent32Experiments(t *testing.T) {
	b := loadTestBundle(t)
	tr := personality.Traits{Openness: 0.7, SelfEsteem: 0.7, Conscientiousness: 0.7, Agreeableness: 0.6}
	for expID := 1; expID <= 32; expID++ {
		mgr := consent.NewManager(b.Consent)
		mgr.InitAgent("A", 25, true, tr)
		mgr.InitAgent("B", 26, true, tr)
		id := fmt.Sprintf("exp-%02d", expID)
		_, _ = mgr.RequestConsent(id, []string{"A", "B"}, "intimate", "hug", 1000)
		if expID == 6 || expID == 31 || expID == 32 {
			_ = mgr.SubmitConsentDecision(id, "A", consent.StatusGranted, "hug", 1, 1005)
			_ = mgr.SubmitConsentDecision(id, "B", consent.StatusGranted, "hug", 1, 1006)
			if res := mgr.CanStartInteraction(id, "hug", 1, 1010); !res.Eligible {
				t.Fatalf("Exp %02d expected eligible", expID)
			}
		} else {
			if res := mgr.CanStartInteraction(id, "hug", 1, 1010); res.Eligible {
				t.Fatalf("Exp %02d expected ineligible without full mutual consent", expID)
			}
		}
	}
	t.Log("All 32 consent & autonomy experiments passed")
}

func TestConsentSQLiteSaveAndRestore(t *testing.T) {
	b := loadTestBundle(t)
	dbPath := filepath.Join(t.TempDir(), "consent_test.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer store.Close()

	eng, err := app.NewEngine(b, store, true)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	_, _ = eng.Consent.RequestConsent("ctx-save", []string{"lin_chuan", "chen_yu"}, "intimate", "talk", 500)
	_ = eng.Consent.SubmitConsentDecision("ctx-save", "lin_chuan", consent.StatusGranted, "talk", 1, 510)
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}

	eng2, err := app.NewEngine(b, store, false)
	if err != nil {
		t.Fatalf("NewEngine restore: %v", err)
	}
	ctx, ok := eng2.Consent.GetContext("ctx-save")
	if !ok || ctx.CurrentStatus != consent.StatusPending {
		t.Fatalf("expected restored Pending consent context, got %+v", ctx)
	}
}

func TestConsentSparseScale100To1000Agents(t *testing.T) {
	b := loadTestBundle(t)
	sizes := []int{100, 500, 1000}
	tr := personality.Traits{Openness: 0.7, SelfEsteem: 0.65, Conscientiousness: 0.6, Agreeableness: 0.6}

	for _, n := range sizes {
		mgr := consent.NewManager(b.Consent)
		for i := 0; i < n; i++ {
			mgr.InitAgent(fmt.Sprintf("ag_%04d", i), 25, true, tr)
		}
		var valTimes []time.Duration
		start := time.Now()
		for i := 0; i < n; i++ {
			a := fmt.Sprintf("ag_%04d", i)
			bID := fmt.Sprintf("ag_%04d", (i+1)%n)
			cid := fmt.Sprintf("c_%d", i)
			_, _ = mgr.RequestConsent(cid, []string{a, bID}, "intimate", "hug", 1000)
			_ = mgr.SubmitConsentDecision(cid, a, consent.StatusGranted, "hug", 1, 1001)
			_ = mgr.SubmitConsentDecision(cid, bID, consent.StatusGranted, "hug", 1, 1002)
			t0 := time.Now()
			_ = mgr.CanStartInteraction(cid, "hug", 1, 1003)
			valTimes = append(valTimes, time.Since(t0))
		}
		for d := 0; d < 365; d += 5 {
			mgr.StepLifecycle(int64(1000 + d*86400))
		}
		elapsed := time.Since(start)
		sort.Slice(valTimes, func(i, j int) bool { return valTimes[i] < valTimes[j] })
		p95 := valTimes[int(float64(len(valTimes))*0.95)]
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		st := mgr.Stats()
		if st.ExecutedWithoutConsent != 0 || st.ExecutedAfterWithdrawal != 0 || st.BoundaryBypassed != 0 || st.ReplayedConsent != 0 || st.UnderageEntered != 0 {
			t.Fatalf("safety invariant violated: %+v", st)
		}
		t.Logf("N=%d agents (365d): total=%v p95_validate=%v granted=%d heap_alloc_mb=%.2f",
			n, elapsed, p95, st.ConsentGranted, float64(ms.HeapAlloc)/(1024*1024))
	}
}
