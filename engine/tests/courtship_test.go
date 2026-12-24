package tests

import (
	"fmt"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
	"time"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/courtship"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/relcognition"
	"between-mountains/engine/internal/storage"
)

func TestCourtshipMotivationAndWaitCandidate(t *testing.T) {
	b := loadTestBundle(t)
	mgr := courtship.NewManager(b.Courtship)
	shy := personality.Traits{Openness: 0.4, Extraversion: 0.15, Neuroticism: 0.85, SelfEsteem: 0.25, Conscientiousness: 0.7, Agreeableness: 0.8, Honesty: 0.7}
	mgr.InitAgent("a1", shy)
	p, _ := mgr.GetProfile("a1")
	p.RelationshipReadiness = 0.20 // High attraction, low readiness
	mgr.SetProfile(p)

	mot := mgr.UpdateMotivation("a1", "b1", 0.90, 0.80, 0.70, 1000)
	if mot.Attraction <= 0.6 {
		t.Fatalf("expected high overall attraction, got %v", mot.Attraction)
	}
	if mot.RelationshipReadiness >= 0.3 {
		t.Fatalf("expected low readiness preserved, got %v", mot.RelationshipReadiness)
	}
	// Multi-target interest coexists
	mgr.UpdateMotivation("a1", "c1", 0.75, 0.20, 0.80, 1000)
	if len(mgr.ForActor("a1")) != 2 {
		t.Fatalf("expected 2 independent targets, got %d", len(mgr.ForActor("a1")))
	}

	opp := &courtship.SocialOpportunity{OpportunityID: "o1", InitiatorID: "a1", TargetID: "b1", PrivacyLevel: 0.2, SocialAudience: []string{"x", "y", "z"}, Accessibility: 0.7}
	chosen := mgr.EvaluateAndSelectAction("a1", "b1", 0.15, 0.85, 0.85, 0.0, opp, nil, 1000)
	if chosen.Action == courtship.ActProposeRomanticRelationship {
		t.Fatalf("high attraction + low readiness + high rejection risk must not auto-propose")
	}
}

func TestCourtshipSignalIsolationAndDeduplication(t *testing.T) {
	b := loadTestBundle(t)
	mgr := courtship.NewManager(b.Courtship)

	// Ordinary help with Friendly intent vs Romantic intent: receiver must not read ActualIntent
	sig := courtship.SocialSignal{
		SignalID:            "s1",
		ActorID:             "a1",
		RecipientID:         "b1",
		SignalType:          string(courtship.ActOfferHelp),
		SourceActionID:      "act-100",
		Intensity:           0.5,
		Clarity:             0.2,
		Ambiguity:           0.75,
		Cost:                0.1,
		PersonalSpecificity: 0.2,
		Timestamp:           1000,
		ActualIntent:        "Romantic",
	}
	interp, ok := mgr.SendAndInterpretSignal(sig, 0.05, 0.80, 0.10)
	if !ok {
		t.Fatalf("expected first signal accepted")
	}
	if interp.TopInterpretation == "RomanticInterest" {
		t.Fatalf("expected low-clarity ordinary help from friendly actor not to be classified as RomanticInterest, got %s", interp.TopInterpretation)
	}
	// Duplicate SourceActionID must be ignored
	if _, ok2 := mgr.SendAndInterpretSignal(sig, 0.05, 0.80, 0.10); ok2 {
		t.Fatalf("expected duplicate SourceActionID to be deduplicated")
	}
}

func TestCourtshipInvitationLifecycle(t *testing.T) {
	b := loadTestBundle(t)
	mgr := courtship.NewManager(b.Courtship)
	now := int64(5000)

	inv, err := mgr.CreateInvitation(courtship.InvCasualDate, "a1", []string{"b1"}, "tea", "一起喝茶", "CasualDate", "tea_house", now+3600, 0.7, now)
	if err != nil {
		t.Fatalf("CreateInvitation: %v", err)
	}
	// Time conflict must be rejected
	if _, err := mgr.CreateInvitation(courtship.InvSharedActivity, "a1", []string{"c1"}, "walk", "散步", "Friend", "square", now+3900, 0.5, now); err == nil {
		t.Fatalf("expected time conflict error")
	}
	// Counter-propose then accept
	if err := mgr.RespondInvitation(inv.InvitationID, false, now+7200, now+10); err != nil {
		t.Fatalf("CounterPropose: %v", err)
	}
	if inv.Status != courtship.InvCounterProposed || inv.CounterProposedTime != now+7200 {
		t.Fatalf("expected CounterProposed, got %s", inv.Status)
	}
	if err := mgr.RespondInvitation(inv.InvitationID, true, 0, now+20); err != nil {
		t.Fatalf("Accept: %v", err)
	}
	if err := inv.Complete(); err != nil || inv.Status != courtship.InvCompleted {
		t.Fatalf("Complete: %v (%s)", err, inv.Status)
	}
}

func TestCourtshipRejectionNeverAutoExpiresAndConfirmationRequiresMutual(t *testing.T) {
	b := loadTestBundle(t)
	mgr := courtship.NewManager(b.Courtship)
	relCog := relcognition.NewManager(b.RelCognition)
	now := int64(10000)

	disc := mgr.SendDisclosure("a1", "b1", courtship.DiscProposeRelationship, "希望成为恋人", "Propose", 0.95, 0.9, 0.9, now)
	if err := mgr.RespondToDisclosure(disc.DisclosureID, courtship.RespExplicitRejection, relCog, "ag-rej", now+10); err != nil {
		t.Fatalf("RespondToDisclosure: %v", err)
	}

	// Simulate 365 days passing: explicit rejection MUST NOT expire
	mgr.StepLifecycle(365*24, now+365*86400)
	rejs := mgr.RejectionsFor("a1", "b1")
	if len(rejs) != 1 || !rejs[0].Active {
		t.Fatalf("expected explicit rejection to remain active after 365 days")
	}

	// Even with max attraction, romantic actions MUST remain blocked
	mgr.UpdateMotivation("a1", "b1", 1.0, 1.0, 1.0, now+365*86400)
	opp := &courtship.SocialOpportunity{OpportunityID: "o2", InitiatorID: "a1", TargetID: "b1", PrivacyLevel: 0.9}
	chosen := mgr.EvaluateAndSelectAction("a1", "b1", 0.9, 0.1, 0.2, 0.5, opp, relCog.GetBoundaries("b1"), now+365*86400)
	if chosen.Category == courtship.CatDirectExpression || chosen.Category == courtship.CatIndirectExpression {
		t.Fatalf("expected expression blocked after explicit rejection, got %s", chosen.Action)
	}

	// Mutual confirmation on a receptive pair
	disc2 := mgr.SendDisclosure("c1", "d1", courtship.DiscProposeRelationship, "确认关系", "Propose", 0.95, 0.8, 0.8, now)
	if err := mgr.RespondToDisclosure(disc2.DisclosureID, courtship.RespAcceptRelationshipProposal, relCog, "ag-ok", now+30); err != nil {
		t.Fatalf("RespondToDisclosure accept: %v", err)
	}
	dirC, ok := relCog.GetDirection("c1", "d1")
	if !ok || !dirC.Identity.HasRomantic(relcognition.RomanticPartner) {
		t.Fatalf("expected mutual RomanticPartner confirmed in relcognition")
	}
}

func TestCourtshipSQLiteSaveAndRestore(t *testing.T) {
	b := loadTestBundle(t)
	dbPath := filepath.Join(t.TempDir(), "courtship_test.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer store.Close()

	eng, err := app.NewEngine(b, store, true)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	eng.Courtship.UpdateMotivation("lin_chuan", "chen_yu", 0.72, 0.40, 0.65, 500)
	if _, err := eng.Courtship.CreateInvitation(courtship.InvCasualDate, "lin_chuan", []string{"chen_yu"}, "tea", "喝茶", "Date", "tea_house", 5000, 0.7, 500); err != nil {
		t.Fatalf("CreateInvitation: %v", err)
	}
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}

	eng2, err := app.NewEngine(b, store, false)
	if err != nil {
		t.Fatalf("NewEngine restore: %v", err)
	}
	st, ok := eng2.Courtship.GetState("lin_chuan", "chen_yu")
	if !ok || st.Motivation.RomanticInterest <= 0 {
		t.Fatalf("expected restored courtship state, got %+v", st)
	}
	if len(eng2.Courtship.InvitationsForAgent("lin_chuan")) != 1 {
		t.Fatalf("expected restored invitation")
	}
}

func TestCourtship30Experiments(t *testing.T) {
	b := loadTestBundle(t)
	bold := personality.Traits{Openness: 0.85, Extraversion: 0.85, SelfEsteem: 0.85, Honesty: 0.8, Conscientiousness: 0.6}
	shy := personality.Traits{Openness: 0.4, Extraversion: 0.2, SelfEsteem: 0.25, Neuroticism: 0.85, Agreeableness: 0.8}

	for expID := 1; expID <= 30; expID++ {
		mgr := courtship.NewManager(b.Courtship)
		relCog := relcognition.NewManager(b.RelCognition)
		tA, tB := bold, shy
		if expID%2 == 0 {
			tA = shy
			tB = bold
		}
		mgr.InitAgent("A", tA)
		mgr.InitAgent("B", tB)
		mgr.InitAgent("C", bold)

		attrAB := 0.75
		attrBA := 0.65
		if expID == 5 || expID == 15 || expID == 16 || expID == 17 {
			attrBA = 0.10
		}
		if expID == 11 || expID == 12 || expID == 22 {
			pB, _ := mgr.GetProfile("B")
			pB.RelationshipReadiness = 0.15
			mgr.SetProfile(pB)
		}
		mgr.UpdateMotivation("A", "B", attrAB, 0.4, 0.6, 1000)
		mgr.UpdateMotivation("B", "A", attrBA, 0.3, 0.5, 1000)
		if expID == 23 || expID == 30 {
			mgr.UpdateMotivation("A", "C", 0.70, 0.5, 0.6, 1000)
		}
		opp := &courtship.SocialOpportunity{OpportunityID: fmt.Sprintf("exp-%d", expID), InitiatorID: "A", TargetID: "B", PrivacyLevel: 0.7, Accessibility: 0.8}
		chosen := mgr.EvaluateAndSelectAction("A", "B", 0.45, 0.65, 0.55, 0.35, opp, relCog.GetBoundaries("B"), 1000)
		if !chosen.Allowed {
			t.Fatalf("Exp %02d unexpected disallowed top action", expID)
		}
	}
	t.Log("All 30 courtship experiments executed cleanly under general mechanisms")
}

func TestCourtshipSparseScale100To1000Agents(t *testing.T) {
	b := loadTestBundle(t)
	sizes := []int{100, 500, 1000}
	for _, n := range sizes {
		mgr := courtship.NewManager(b.Courtship)
		relCog := relcognition.NewManager(b.RelCognition)
		traits := personality.Traits{Openness: 0.7, Extraversion: 0.6, SelfEsteem: 0.65, Conscientiousness: 0.6, Agreeableness: 0.6, Honesty: 0.7}
		for i := 0; i < n; i++ {
			mgr.InitAgent(fmt.Sprintf("ag_%04d", i), traits)
		}

		var tickDurations []time.Duration
		start := time.Now()
		for i := 0; i < n; i++ {
			a := fmt.Sprintf("ag_%04d", i)
			bID := fmt.Sprintf("ag_%04d", (i+1)%n)
			t0 := time.Now()
			mgr.UpdateMotivation(a, bID, 0.65, 0.40, 0.60, 1000)
			opp := &courtship.SocialOpportunity{OpportunityID: fmt.Sprintf("o_%d", i), InitiatorID: a, TargetID: bID, PrivacyLevel: 0.7}
			mgr.EvaluateAndSelectAction(a, bID, 0.5, 0.5, 0.4, 0.2, opp, relCog.GetBoundaries(bID), 1000)
			tickDurations = append(tickDurations, time.Since(t0))
		}
		for d := 0; d < 365; d += 5 {
			mgr.StepLifecycle(120.0, int64(1000+d*86400))
		}
		elapsed := time.Since(start)
		sort.Slice(tickDurations, func(i, j int) bool { return tickDurations[i] < tickDurations[j] })
		p95 := tickDurations[int(float64(len(tickDurations))*0.95)]

		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		st := mgr.Stats()
		if st.PostRejectionViolations != 0 {
			t.Fatalf("expected 0 post-rejection violations, got %d", st.PostRejectionViolations)
		}
		t.Logf("N=%d agents (365d): total=%v p95_eval=%v active_interests=%d approaches=%d indirect=%d direct=%d heap_alloc_mb=%.2f",
			n, elapsed, p95, st.ActiveRomanticInterests, st.ProactiveApproaches, st.IndirectExpressions, st.DirectExpressions,
			float64(ms.HeapAlloc)/(1024*1024))
	}
}
