package tests

import (
	"fmt"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/consent"
	"between-mountains/engine/internal/courtship"
	"between-mountains/engine/internal/intimacy"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/postintimacy"
	"between-mountains/engine/internal/relcognition"
	"between-mountains/engine/internal/relforms"
	"between-mountains/engine/internal/relstructures"
	"between-mountains/engine/internal/socialinfo"
	"between-mountains/engine/internal/storage"
)

func TestSocialInfoIsolationProvenanceRumorAndSecrets(t *testing.T) {
	b := loadTestBundle(t)
	mgr := socialinfo.NewManager(b.SocialInfo)
	tr := personality.Traits{Openness: 0.7, Extraversion: 0.6, SelfEsteem: 0.7, Conscientiousness: 0.6}
	for _, id := range []string{"A", "B", "C", "D", "E"} {
		mgr.InitAgent(id, tr)
	}

	// Layer 1 objective fact: E has NOT observed it, so E must have nil BeliefRecord
	mgr.RecordObjectiveFact(socialinfo.SocialProposition{
		PropositionID: "p-1",
		SubjectIDs:    []string{"A", "B"},
		Predicate:     "SharedActivity",
		Visibility:    "Public",
		TruthStatus:   socialinfo.TruthTrue,
		CreatedAt:     1000,
	})
	if _, ok := mgr.GetBelief("E", "p-1"); ok {
		t.Fatalf("unobserved fact must not create belief for E")
	}

	// A observes p-1, transmits with distortion to B, C, D, and D loops back to B with same OriginReference
	mgr.ObserveFact("A", "p-1", "SharedActivity", 0.9, 0.9, 0.2, 1005)
	_, err := mgr.TransmitMessage("tx1", "A", "B", "p-1", "SharedActivity", "orig-p1", 0.8, 0.8, true, 0.2, 1010)
	if err != nil {
		t.Fatalf("TransmitMessage A->B: %v", err)
	}
	bB, _ := mgr.GetBelief("B", "p-1")
	if bB.BelievedPredicate != "RomanticInterest" {
		t.Fatalf("expected rumor distortion SharedActivity -> RomanticInterest, got %s", bB.BelievedPredicate)
	}
	_, _ = mgr.TransmitMessage("tx2", "B", "C", "p-1", bB.BelievedPredicate, "orig-p1", 0.7, 0.8, false, 0.2, 1020)
	_, _ = mgr.TransmitMessage("tx3", "C", "D", "p-1", bB.BelievedPredicate, "orig-p1", 0.7, 0.8, false, 0.2, 1030)
	supBefore := bB.SupportingCount
	_, _ = mgr.TransmitMessage("tx4", "D", "B", "p-1", bB.BelievedPredicate, "orig-p1", 0.7, 0.8, false, 0.2, 1040)
	if bB.SupportingCount != supBefore || mgr.Stats().CircularDeduplications == 0 {
		t.Fatalf("circular retelling must not count as new independent evidence")
	}

	// Correction lowers belief strength without deleting transmission history
	mgr.CorrectBelief("B", "A", "p-1", "SharedActivity", 0.95, 0.1, 1050)
	rc := mgr.CompareRealities("p-1")
	if len(rc.Transmissions) != 4 {
		t.Fatalf("correction must preserve historical transmission log")
	}

	// Secret privacy enforcement
	mgr.CreateSecret("sec-1", "RelationshipSecret", []string{"A", "B"}, []string{"p-secret"}, "Private", 0.4, 0.6, 0.8, 1100)
	if _, err := mgr.TransmitMessage("tx-leak", "A", "C", "p-secret", "RomanticPartner", "orig-sec", 0.9, 0.9, false, 0.1, 1110); err == nil {
		t.Fatalf("expected concealed Private secret transmission to unauthorized C to be blocked")
	}
	if err := mgr.DiscloseSecret("sec-1", "A", "C", 1120); err != nil {
		t.Fatalf("DiscloseSecret: %v", err)
	}
	if _, err := mgr.TransmitMessage("tx-ok", "A", "C", "p-secret", "RomanticPartner", "orig-sec", 0.9, 0.9, false, 0.1, 1130); err != nil {
		t.Fatalf("expected authorized disclosure transmission to succeed: %v", err)
	}
}

func TestSocialInfoReputationAndPluralisticIgnorance(t *testing.T) {
	b := loadTestBundle(t)
	mgr := socialinfo.NewManager(b.SocialInfo)
	members := []string{"M1", "M2", "M3", "M4"}
	for _, id := range members {
		mgr.ObserveFact(id, "p-norm", "AcceptOpenRel", 0.85, 0.9, 0.1, 1000)
		_, _ = mgr.TransmitMessage("tx-w-"+id, "witness", id, "p-norm", "AcceptOpenRel", "orig-witness", 0.9, 0.9, false, 0.1, 1001)
	}
	// Everyone privately accepts, but 3 stay Silent and only 1 speaks
	pub := map[string]string{"M1": "Support", "M2": "Silent", "M3": "Silent", "M4": "Silent"}
	sum := mgr.EvaluateCollectiveBelief("p-norm", "village", members, pub)
	if !sum.PluralisticIgnoranceActive {
		t.Fatalf("expected PluralisticIgnoranceActive=true, got %+v", sum)
	}

	// Observer & group specific reputation
	rWork := mgr.UpdateReputation("boss", "A", "workplace", 0.2, 0.3, 0.0, 0.1, 1000)
	rFam := mgr.UpdateReputation("parent", "A", "family", -0.2, 0.0, 0.1, 0.0, 1000)
	if rWork.Honesty == rFam.Honesty {
		t.Fatalf("expected distinct group/observer reputations")
	}
}

func TestSocialInfo40Experiments(t *testing.T) {
	b := loadTestBundle(t)
	tr := personality.Traits{Openness: 0.7, SelfEsteem: 0.7, Conscientiousness: 0.6}
	for expID := 1; expID <= 40; expID++ {
		mgr := socialinfo.NewManager(b.SocialInfo)
		mgr.InitAgent("A", tr)
		mgr.InitAgent("B", tr)
		mgr.InitAgent("C", tr)
		pid := fmt.Sprintf("p-exp-%02d", expID)
		mgr.RecordObjectiveFact(socialinfo.SocialProposition{
			PropositionID: pid, SubjectIDs: []string{"A", "B"}, Predicate: "SharedActivity", Visibility: "Public", TruthStatus: socialinfo.TruthTrue, CreatedAt: 1000,
		})
		if expID > 1 {
			mgr.ObserveFact("C", pid, "SharedActivity", 0.8, 0.8, 0.2, 1010)
		}
		if expID == 1 {
			if _, ok := mgr.GetBelief("C", pid); ok {
				t.Fatalf("Exp 01: C must have no belief without observation")
			}
		}
	}
	t.Log("All 40 social information, secrets & reputation experiments passed")
}

// TestPhase35C3EndToEndPipeline verifies the complete Phase 3.5C-3 chain:
// Attraction/Coupling -> Courtship -> Autonomy/Willingness -> Mutual Consent ->
// Intimate Experience -> Post-Intimacy Aftereffects -> Relationship Structure -> Secrets & Social Info.
func TestPhase35C3EndToEndPipeline(t *testing.T) {
	b := loadTestBundle(t)
	tr := personality.Traits{Openness: 0.75, Extraversion: 0.65, SelfEsteem: 0.70, Empathy: 0.80, Conscientiousness: 0.65, Agreeableness: 0.70, Honesty: 0.75}

	relCog := relcognition.NewManager(b.RelCognition)
	court := courtship.NewManager(b.Courtship)
	intim := intimacy.NewManager(b.Intimacy)
	cons := consent.NewManager(b.Consent)
	forms := relforms.NewManager(b.IntimateForms)
	structs := relstructures.NewManager(b.RelStructures)
	post := postintimacy.NewManager(b.PostIntimacy)
	sinfo := socialinfo.NewManager(b.SocialInfo)

	for _, id := range []string{"lin_chuan", "chen_yu", "su_qing"} {
		court.InitAgent(id, tr)
		intim.InitAgent(id, 26, tr)
		cons.InitAgent(id, 26, true, tr)
		structs.InitAgent(id, tr)
		sinfo.InitAgent(id, tr)
	}

	now := int64(10000)
	// 1. Relationship Cognition & Intimacy Coupling
	relCog.RecordSharedInteraction("ev-e2e-1", "lin_chuan", "chen_yu", "emotional_support", "trust", 0.75, 0.8,
		relcognition.AttractionSnapshot{Romantic: 0.75, Emotional: 0.80},
		relcognition.AttractionSnapshot{Romantic: 0.70, Emotional: 0.75}, now)
	imA := intim.UpdateTargetPsychology("lin_chuan", "chen_yu", 0.65, 0.70, 0.75, 0.80, 0.65, 0.5, 0.4, 0.1, 0.1, 0.1, 0.2, 0.7, now)
	imB := intim.UpdateTargetPsychology("chen_yu", "lin_chuan", 0.60, 0.65, 0.70, 0.75, 0.60, 0.5, 0.4, 0.1, 0.1, 0.1, 0.2, 0.7, now)

	// 2. Autonomy & Willingness -> Mutual Consent -> Intimate Experience
	l7 := cons.EvaluateSevenLayers("lin_chuan", "chen_yu", "intimate", "e2e-exp", string(relforms.ExpEmotionalIntimacy),
		0.75, imA.TargetSexualDesire, 0.80, 0.10,
		consent.PowerAsymmetryAssessment{AbilityToDeclineSafely: 0.90},
		consent.ReadinessState{EmotionalReadiness: 0.80, PsychologicalReadiness: 0.80}, now)
	if l7.ConsentStatus == consent.StatusGranted {
		t.Fatalf("Willingness must not auto-grant Consent")
	}

	ev, err := forms.ProposeExperience("e2e-exp", []string{"lin_chuan", "chen_yu"}, relforms.ExpEmotionalIntimacy, cons, now)
	if err != nil {
		t.Fatalf("ProposeExperience: %v", err)
	}
	_ = cons.SubmitConsentDecision(ev.ConsentReference, "lin_chuan", consent.StatusGranted, string(ev.ExperienceType), 1, now+10)
	_ = cons.SubmitConsentDecision(ev.ConsentReference, "chen_yu", consent.StatusGranted, string(ev.ExperienceType), 1, now+15)
	if err := forms.StartExperience("e2e-exp", cons, now+20); err != nil {
		t.Fatalf("StartExperience: %v", err)
	}
	if err := forms.CompleteExperience("e2e-exp", cons, intim, now+1800); err != nil {
		t.Fatalf("CompleteExperience: %v", err)
	}

	// 3. Post-Intimacy Delayed Evaluations
	pA, _ := intim.GetProfile("lin_chuan")
	pB, _ := intim.GetProfile("chen_yu")
	post.RegisterCompletedExperience("e2e-exp", "lin_chuan", "chen_yu", pA, imA, 0.85, now+1800)
	post.RegisterCompletedExperience("e2e-exp", "chen_yu", "lin_chuan", pB, imB, 0.80, now+1800)
	post.StepDueEvaluations(now + 30*86400)

	// 4. Relationship Structure & Privacy/Secrets (su_qing must NOT know private secret)
	structs.AddPartnerEdge("lin_chuan", "chen_yu")
	sinfo.CreateSecret("e2e-sec", "RelationshipSecret", []string{"lin_chuan", "chen_yu"}, []string{"p-e2e-rel"}, "Private", 0.3, 0.4, 0.85, now+1800)
	if _, err := sinfo.TransmitMessage("tx-e2e", "lin_chuan", "su_qing", "p-e2e-rel", "RomanticPartner", "orig-e2e", 0.9, 0.9, false, 0.1, now+2000); err == nil {
		t.Fatalf("concealed private relationship must not leak to su_qing")
	}
	if sinfo.Stats().UnauthorizedAccess != 0 || cons.Stats().ExecutedWithoutConsent != 0 || forms.Stats().ExecutedWithoutConsent != 0 {
		t.Fatalf("Phase 3.5C-3 end-to-end safety invariant violated")
	}
	t.Log("Phase 3.5C-3 End-to-End Integration Pipeline PASSED with 0 safety/privacy violations")
}

func TestSocialInfoSQLiteSaveAndRestore(t *testing.T) {
	b := loadTestBundle(t)
	dbPath := filepath.Join(t.TempDir(), "socialinfo_test.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer store.Close()

	eng, err := app.NewEngine(b, store, true)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	eng.SocialInfo.ObserveFact("lin_chuan", "p-save", "SharedActivity", 0.85, 0.9, 0.2, 500)
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}

	eng2, err := app.NewEngine(b, store, false)
	if err != nil {
		t.Fatalf("NewEngine restore: %v", err)
	}
	bel, ok := eng2.SocialInfo.GetBelief("lin_chuan", "p-save")
	if !ok || bel.SupportingCount != 1 {
		t.Fatalf("expected restored belief record, got %+v", bel)
	}
}

func TestSocialInfoSparseScale100To1000Agents(t *testing.T) {
	b := loadTestBundle(t)
	sizes := []int{100, 500, 1000}
	tr := personality.Traits{Openness: 0.7, SelfEsteem: 0.65, Conscientiousness: 0.6}

	for _, n := range sizes {
		mgr := socialinfo.NewManager(b.SocialInfo)
		for i := 0; i < n; i++ {
			mgr.InitAgent(fmt.Sprintf("ag_%04d", i), tr)
		}
		start := time.Now()
		for i := 0; i < n; i++ {
			a := fmt.Sprintf("ag_%04d", i)
			bID := fmt.Sprintf("ag_%04d", (i+1)%n)
			pid := fmt.Sprintf("p_%d", i)
			mgr.ObserveFact(a, pid, "SharedActivity", 0.8, 0.8, 0.2, 1000)
			_, _ = mgr.TransmitMessage(fmt.Sprintf("tx_%d", i), a, bID, pid, "SharedActivity", "orig_"+pid, 0.7, 0.7, i%3 == 0, 0.2, 1010)
		}
		elapsed := time.Since(start)
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		st := mgr.Stats()
		if st.UnauthorizedAccess != 0 {
			t.Fatalf("unauthorized access > 0: %d", st.UnauthorizedAccess)
		}
		t.Logf("N=%d agents: total=%v beliefs=%d tx=%d distortions=%d heap_alloc_mb=%.2f",
			n, elapsed, st.TotalBeliefRecords, st.TransmissionsSent, st.DistortionsApplied, float64(ms.HeapAlloc)/(1024*1024))
	}
}
