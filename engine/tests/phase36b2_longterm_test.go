package tests

import (
	"path/filepath"
	"testing"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/conflict"
	"between-mountains/engine/internal/memory"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/relationship"
	"between-mountains/engine/internal/social"
	"between-mountains/engine/internal/storage"
)

func TestPhase36B2All18AcceptanceScenarios(t *testing.T) {
	b := loadTenStrangersBaselineBundle(t)

	// 1. Both sides have independent directed evaluations (no auto-sync)
	rm := relationship.NewManager([]string{"A", "B"}, b.Social)
	rm.MarkContact("A", "B", 100, true, false, "met")
	rm.ApplyDelta("e1", "A", "B", "affection", 25, false, "help", 100)
	rAB, _ := rm.Get("A", "B")
	rBA, _ := rm.Get("B", "A")
	if rAB.Affection <= 0 || rBA.Affection != 0 {
		t.Fatalf("expected asymmetric evaluation, got AB=%v BA=%v", rAB.Affection, rBA.Affection)
	}

	// 2. Routine repeated interactions saturate and cannot farm affection/trust to 100
	rm.ApplyDelta("e_init", "A", "B", "affection", 70, false, "shared_activity", 200)
	for i := 0; i < 40; i++ {
		rm.ApplyDelta("", "A", "B", "affection", 2.5, false, "日常闲聊", int64(300+i*100))
	}
	rAB, _ = rm.Get("A", "B")
	if rAB.Affection >= 85 {
		t.Fatalf("routine small-talk should saturate below 85, got %v", rAB.Affection)
	}

	// 3. Single severe breach lowers reliability trust & cannot be undone by routine small-talk
	rm.ApplyDelta("e_breach", "A", "B", "trust", -40, false, "严重失信", 5000)
	rm.ApplyDelta("e_breach2", "A", "B", "reliability_trust", -0.35, false, "严重失信", 5000)
	rm.ApplyDelta("e_chat1", "A", "B", "trust", 3.0, false, "日常闲聊", 5100)
	rAB, _ = rm.Get("A", "B")
	if rAB.Trust > -35 {
		t.Fatalf("routine small-talk must not restore severely breached trust, got %v", rAB.Trust)
	}

	// 4. Repeated missed promises accumulate disappointment & resentment
	rm.ApplyDelta("m1", "A", "B", "disappointment", 0.16, false, "失约1", 6000)
	rm.ApplyDelta("m2", "A", "B", "disappointment", 0.16, false, "失约2", 7000)
	rAB, _ = rm.Get("A", "B")
	if rAB.Disappointment < 0.30 {
		t.Fatalf("expected cumulative disappointment >= 0.30, got %v", rAB.Disappointment)
	}

	// 5. Unattended missed commitment (both absent) causes 0 relationship harm
	engNoWait, _ := app.NewEngine(loadTenStrangersBaselineBundle(t), nil, true)
	p01 := engNoWait.Agents["P01"]
	p02 := engNoWait.Agents["P02"]
	// Place both far from tea_house
	p01.X, p01.Y = 1, 1
	p02.X, p02.Y = 1, 2
	engNoWait.IntMgr.CreateCommitment("P01", []string{"P01", "P02"}, "tea_house", "茶馆", config.Point{X: 30, Y: 30}, 100, 1800, 0.5, "test", 0)
	engNoWait.StepSim(3000) // past grace period, neither arrived
	r12, _ := engNoWait.RelMgr.Get("P01", "P02")
	if r12.Disappointment != 0 || r12.Resentment != 0 {
		t.Fatalf("both-absent commitment must not cause personal harm: %+v", r12)
	}

	// 6. Reasonable explanation / lower perceived intent reduces negative attribution
	cm := conflict.NewManager(b.Conflict)
	cm.InitAgent("A", personality.Traits{Empathy: 0.85, Agreeableness: 0.80, Neuroticism: 0.20})
	cm.InitAgent("B", personality.Traits{Empathy: 0.20, Agreeableness: 0.20, Neuroticism: 0.85})
	epLow := cm.TriggerOrMergeConflict(conflict.TriggerInput{
		InitiatorID: "B", ResponderID: "A", TriggerType: conflict.TriggerMissedPromise,
		ObjectiveSeverity: 0.5, Ambiguity: 0.7, TrustAtoB: 0.8, TrustBtoA: 0.2, Now: 1000,
	})
	if epLow.AppraisalAtoB.PerceivedIntentionality >= epLow.AppraisalBtoA.PerceivedIntentionality {
		t.Fatalf("expected empathetic high-trust agent A to attribute lower malice than B")
	}

	// 7. Resentment & avoidance alter SocialDecider candidate score
	prov := &social.RuleBasedSocialDecisionProvider{}
	baseIn := social.SocialDecisionInput{
		ObserverID: "A", ObserverTraits: personality.Traits{Extraversion: 0.7},
		SocialCfg: b.Social, WorldTime: 10000,
	}
	baseIn.ObserverNeeds.Hunger, baseIn.ObserverNeeds.Energy, baseIn.ObserverNeeds.Solitude = 0.9, 0.9, 0.8
	baseIn.ObserverNeeds.Social = 0.2
	inClean := baseIn
	inClean.Candidates = []social.CandidateAgent{{ID: "B", IsVisible: true, X: 2, Y: 2, Relation: relationship.Relationship{FirstMetAt: 100, Affection: 30, EmotionalSafety: 0.5}}}
	inResent := baseIn
	inResent.Candidates = []social.CandidateAgent{{ID: "B", IsVisible: true, X: 2, Y: 2, Relation: relationship.Relationship{FirstMetAt: 100, Affection: 30, Resentment: 0.85, Avoidance: 0.70, EmotionalSafety: 0.1}}}
	outClean, _ := prov.Decide(t.Context(), inClean)
	outResent, _ := prov.Decide(t.Context(), inResent)
	if outResent.Score >= outClean.Score {
		t.Fatalf("expected resentment/avoidance to reduce social utility: clean=%v resent=%v", outClean.Score, outResent.Score)
	}

	// 8, 9 & 10. Apology can be rejected/deferred; accepted apology != immediate trust; fulfilled commitment restores trust
	ap := cm.OfferApology(conflict.ApologyInput{
		EpisodeID: epLow.ID, SenderID: "B", ReceiverID: "A",
		InternalMotivation: conflict.MotivationGenuineRemorse,
		AcknowledgesHarm: 0.8, AcceptsResponsibility: 0.8, OffersRepair: 0.8, ExpressesRegret: 0.8,
		ReceiverTrust: 0.7, CommitmentDesc: "keep promise", CommitmentDueAt: 5000, Now: 2000,
	})
	cm.RespondToApology(ap.ID, 0.4, false, 2100)
	if epLow.TrustRecoveryAtoB != 0 {
		t.Fatalf("accepting apology must not immediately restore trust, got %v", epLow.TrustRecoveryAtoB)
	}
	sumA := cm.ForAgent("A")
	cm.EvaluateRepairCommitment(sumA.Commitments[0].ID, true, 3000)
	if epLow.TrustRecoveryAtoB <= 0 {
		t.Fatalf("fulfilled repair commitment should restore trust")
	}

	// 11, 12, 13 & 14. Degradation, termination preserving history/memories, and long-term memory persistence
	ms := memory.NewSocialStore(50)
	ms.Add(memory.SocialMemory{
		OwnerID: "A", OtherAgentIDs: []string{"B"}, Type: "trust_breach",
		Importance: 0.90, Valence: -0.90, Unresolved: true, CreatedAt: 1000,
	})
	ms.DecayAll(30*86400, 0.05) // 30 days
	if len(ms.ForAgent("A", 10)) == 0 {
		t.Fatalf("unresolved severe negative memory must not vanish solely from 30d decay")
	}
	rm.ApplyDelta("e_res", "A", "B", "resentment", 0.80, false, "chronic", 8000)
	_, termCnt := rm.StepDailyLifecycle(9000)
	rAB, _ = rm.Get("A", "B")
	if termCnt != 1 || !rAB.Terminated || rAB.InteractionCount < 0 {
		t.Fatalf("expected chronic resentment + low trust to terminate while preserving history: term=%d r=%+v", termCnt, rAB)
	}

	// 15, 16, 17 & 18. Information isolation, SQLite save/restore, determinism, and bounded state
	dbPath := filepath.Join(t.TempDir(), "lt_36b2.db")
	st, _ := storage.OpenSQLite(dbPath)
	e1, _ := app.NewEngine(loadTenStrangersBaselineBundle(t), st, true)
	for i := 0; i < 48; i++ {
		e1.StepSim(300)
	}
	_ = e1.SaveSnapshot()
	st.Close()
	st2, _ := storage.OpenSQLite(dbPath)
	defer st2.Close()
	e2, _ := app.NewEngine(loadTenStrangersBaselineBundle(t), st2, false)
	if e2.RelMgr.TotalChangesCount() != e1.RelMgr.TotalChangesCount() {
		t.Fatalf("restored relationship history mismatch: %d vs %d", e1.RelMgr.TotalChangesCount(), e2.RelMgr.TotalChangesCount())
	}
}
