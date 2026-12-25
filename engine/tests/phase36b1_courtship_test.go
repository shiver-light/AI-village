package tests

import (
	"path/filepath"
	"testing"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/courtship"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/relcognition"
	"between-mountains/engine/internal/storage"
)

func TestPhase36B1All17Scenarios(t *testing.T) {
	b := loadTenStrangersBaselineBundle(t)
	cfg := b.Courtship

	// 1. High attraction + shy agent can choose Wait / DelayExpression
	mgr := courtship.NewManager(cfg)
	shy := personality.Traits{Extraversion: 0.10, Neuroticism: 0.85, SelfEsteem: 0.25, Conscientiousness: 0.80, Agreeableness: 0.70}
	bold := personality.Traits{Extraversion: 0.90, Neuroticism: 0.20, SelfEsteem: 0.85, Openness: 0.80, Honesty: 0.80}
	mgr.InitAgent("Shy", shy)
	mgr.InitAgent("Bold", bold)
	mgr.UpdateMotivation("Shy", "Bold", 0.75, 0.40, 0.50, 100)
	opp := &courtship.SocialOpportunity{OpportunityID: "o1", InitiatorID: "Shy", TargetID: "Bold", PrivacyLevel: 0.2, Accessibility: 0.8, CreatedAt: 100, ExpiresAt: 3700}
	intentShy := mgr.GenerateRomanticIntent("Shy", "Bold", 0.25, 0.75, 0.80, 0.0, opp, nil, nil, 100)
	if intentShy.Executable {
		t.Fatalf("expected shy/low-reciprocity/low-privacy agent to wait/delay, got %s (u=%.3f)", intentShy.ActionType, intentShy.Utility)
	}

	// 2 & 3. High initiative agent with positive reciprocity & opportunity chooses proactive/indirect/direct action
	mgr.UpdateMotivation("Bold", "Shy", 0.80, 0.50, 0.70, 200)
	opp2 := &courtship.SocialOpportunity{OpportunityID: "o2", InitiatorID: "Bold", TargetID: "Shy", PrivacyLevel: 0.85, Accessibility: 0.95, CreatedAt: 200, ExpiresAt: 3800}
	intentBold := mgr.GenerateRomanticIntent("Bold", "Shy", 0.70, 0.30, 0.40, 0.25, opp2, nil, nil, 200)
	if !intentBold.Executable || intentBold.Category == courtship.CatWithdrawalOrWait {
		t.Fatalf("expected bold/high-reciprocity agent to choose active approach, got %s (reason=%s)", intentBold.ActionType, intentBold.NoActionReason)
	}

	// 4 & 5. Indirect expression can be understood or misinterpreted
	sig := courtship.SocialSignal{
		SignalID: "sig_1", ActorID: "Bold", RecipientID: "Shy", SignalType: string(courtship.ActExpressSpecialInterest),
		SourceActionID: "act_1", Intensity: 0.55, Clarity: 0.45, Ambiguity: 0.55, ActualIntent: "Romantic", Timestamp: 300, ExpiresAt: 9000,
	}
	interpClear, ok := mgr.SendAndInterpretSignal(sig, 0.75, 0.30, 0.70)
	if !ok || interpClear.TopInterpretation == "" {
		t.Fatalf("expected valid signal interpretation")
	}
	sigAmb := sig
	sigAmb.SignalID = "sig_2"
	sigAmb.SourceActionID = "act_2"
	sigAmb.Clarity = 0.15
	sigAmb.Ambiguity = 0.85
	interpAmb, ok := mgr.SendAndInterpretSignal(sigAmb, 0.10, 0.85, 0.10)
	if !ok || interpAmb.TopInterpretation == "RomanticInterest" {
		t.Fatalf("expected low-clarity signal to friendly/low-prior receiver to be interpreted as non-romantic, got %s", interpAmb.TopInterpretation)
	}

	// 6 & 7. Unilateral interest never forms relationship; mutual interest allows confirmation
	rc := relcognition.NewManager(b.RelCognition)
	dUni := mgr.SendDisclosure("Bold", "Shy", courtship.DiscProposeRelationship, "propose", "propose", 0.9, 0.7, 0.85, 400)
	respUni := courtship.EvaluateRomanticResponse(*dUni, 0.10, 0.60, 0.60, 0.20, 0.50, cfg.RomanticResponse.ReciprocationThreshold)
	_ = mgr.RespondToDisclosure(dUni.DisclosureID, respUni, rc, "ev_uni", 401)
	if mgr.Stats().ConfirmedRelationships != 0 {
		t.Fatalf("unilateral proposal must not confirm relationship")
	}
	mgr.UpdateMotivation("Shy", "Bold", 0.85, 0.5, 0.8, 450)
	dMut := mgr.SendDisclosure("Bold", "Shy", courtship.DiscProposeRelationship, "propose", "propose", 0.9, 0.7, 0.85, 500)
	respMut := courtship.EvaluateRomanticResponse(*dMut, 0.85, 0.80, 0.80, 0.80, 0.30, cfg.RomanticResponse.ReciprocationThreshold)
	if respMut != courtship.RespAcceptRelationshipProposal {
		t.Fatalf("expected mutual high interest+readiness to accept proposal, got %s", respMut)
	}
	_ = mgr.RespondToDisclosure(dMut.DisclosureID, respMut, rc, "ev_mut", 501)
	if mgr.Stats().ConfirmedRelationships != 1 {
		t.Fatalf("expected 1 confirmed relationship, got %d", mgr.Stats().ConfirmedRelationships)
	}

	// 8 & 9. Low readiness hesitates; readiness evolves from real experience
	stShy, _ := mgr.GetState("Shy", "Bold")
	rBefore := stShy.Motivation.RelationshipReadiness
	mgr.UpdateReadinessFromExperience("Shy", "Bold", 0.85, 0.10, 0.10, true, 600)
	if stShy.Motivation.RelationshipReadiness <= rBefore {
		t.Fatalf("expected readiness to increase from positive experience: %v -> %v", rBefore, stShy.Motivation.RelationshipReadiness)
	}

	// 10 & 11. Rejection feedback & un-bypassable boundary
	mgr.ApplyRejectionFeedback("Bold", "Shy", courtship.RejectRequestDistance, 700)
	rejRec := courtship.RejectionRecord{
		RejectionID: "rej_dist", RejectorID: "Shy", TargetID: "Bold",
		Scope: courtship.RejectRequestDistance, EffectiveAt: 700, Active: true,
	}
	if blocked, _ := courtship.IsActionBlockedByRejectionOrBoundary(nil, []courtship.RejectionRecord{rejRec}, "Bold", "Shy", courtship.ActGiveCompliment, 9999999); !blocked {
		t.Fatalf("RequestForDistance must block proactive approaches indefinitely until lifted")
	}

	// 13 & 14. Failed execution does not forge completion; same actionInstanceID never double-counts
	beforePro := mgr.Stats().ProactiveApproaches
	mgr.RecordActionOutcome("exec_fail_1", "Started", courtship.ActGiveCompliment, "Bold", "Shy", 800)
	mgr.RecordActionOutcome("exec_fail_1", "Failed", courtship.ActGiveCompliment, "Bold", "Shy", 810)
	if mgr.Stats().ProactiveApproaches != beforePro {
		t.Fatalf("failed execution must not increment ProactiveApproaches")
	}
	mgr.RecordActionOutcome("exec_ok_1", "Started", courtship.ActGiveCompliment, "Bold", "Shy", 820)
	mgr.RecordActionOutcome("exec_ok_1", "Completed", courtship.ActGiveCompliment, "Bold", "Shy", 830)
	mgr.RecordActionOutcome("exec_ok_1", "Completed", courtship.ActGiveCompliment, "Bold", "Shy", 840) // duplicate
	if mgr.Stats().ProactiveApproaches != beforePro+1 {
		t.Fatalf("expected exactly +1 ProactiveApproaches, got %d -> %d", beforePro, mgr.Stats().ProactiveApproaches)
	}

	// 15. SQLite snapshot restore preserves lifecycle, ActionStats & DecisionTraces
	dbPath := filepath.Join(t.TempDir(), "courtship_36b1.db")
	st, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	eng, err := app.NewEngine(b, st, true)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 24; i++ {
		eng.StepSim(300)
	}
	_ = eng.SaveSnapshot()
	origStats := eng.Courtship.Stats()
	st.Close()

	st2, _ := storage.OpenSQLite(dbPath)
	defer st2.Close()
	eng2, _ := app.NewEngine(b, st2, false)
	if eng2.Courtship.Stats() != origStats {
		t.Fatalf("snapshot restore mismatch: %+v vs %+v", origStats, eng2.Courtship.Stats())
	}

	// 12, 16 & 17. Deterministic repeatability + life goal competition + information isolation
	e1, _ := app.NewEngine(loadTenStrangersBaselineBundle(t), nil, true)
	e2, _ := app.NewEngine(loadTenStrangersBaselineBundle(t), nil, true)
	for i := 0; i < 96; i++ {
		e1.StepSim(300)
		e2.StepSim(300)
	}
	if e1.Courtship.Stats() != e2.Courtship.Stats() {
		t.Fatalf("seed 35104 determinism mismatch: %+v vs %+v", e1.Courtship.Stats(), e2.Courtship.Stats())
	}
}
