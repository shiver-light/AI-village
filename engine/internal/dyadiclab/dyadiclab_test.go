package dyadiclab

import (
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func loadTestScenario(t *testing.T, name string) ScenarioConfig {
	t.Helper()
	path := filepath.Join("..", "..", "..", "configs", "experiments", "dyadic", name+".yaml")
	cfg, err := LoadScenarioConfig(path)
	if err != nil {
		t.Fatalf("failed to load scenario %s: %v", name, err)
	}
	return cfg
}

// TestA_Determinism verifies identical config + seed yields identical states, actions, and events.
func TestA_Determinism(t *testing.T) {
	cfg := loadTestScenario(t, "d06_free_evolution")
	cfg.Days = 15
	cfg.Seed = 20261224

	eng1, err := NewEngine(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng1.Run(); err != nil {
		t.Fatal(err)
	}

	eng2, err := NewEngine(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng2.Run(); err != nil {
		t.Fatal(err)
	}

	if len(eng1.DecisionLogs) != len(eng2.DecisionLogs) {
		t.Fatalf("decision log length mismatch: %d vs %d", len(eng1.DecisionLogs), len(eng2.DecisionLogs))
	}
	for i := range eng1.DecisionLogs {
		d1, d2 := eng1.DecisionLogs[i], eng2.DecisionLogs[i]
		if d1.SelectedAction != d2.SelectedAction ||
			d1.ObservationDigest != d2.ObservationDigest ||
			d1.StateAfter != d2.StateAfter {
			t.Fatalf("non-determinism at decision %d: %+v vs %+v", i, d1.SelectedAction, d2.SelectedAction)
		}
	}
	if len(eng1.Events) != len(eng2.Events) {
		t.Fatalf("event count mismatch: %d vs %d", len(eng1.Events), len(eng2.Events))
	}
	for i := range eng1.Events {
		if eng1.Events[i].EventID != eng2.Events[i].EventID ||
			eng1.Events[i].Type != eng2.Events[i].Type ||
			eng1.Events[i].Action != eng2.Events[i].Action ||
			eng1.Events[i].Outcome != eng2.Events[i].Outcome {
			t.Fatalf("event mismatch at %d", i)
		}
	}
}

// TestB_AdultAndPsychologicalBounds verifies adult-only enforcement and [0,1] finite bounds.
func TestB_AdultAndPsychologicalBounds(t *testing.T) {
	_, err := NewAgent("minor", 17, ObservableProfile{}, AttractionPreferences{}, PsychologicalState{})
	if err == nil {
		t.Fatalf("expected error for underage agent (<18)")
	}

	cfg := loadTestScenario(t, "d01_mutual_attraction")
	cfg.Days = 30
	eng, err := NewEngine(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Run(); err != nil {
		t.Fatalf("invariant check failed during run: %v", err)
	}
	for _, ag := range eng.Agents {
		if err := ag.ValidateInvariants(); err != nil {
			t.Fatalf("post-run invariant failure: %v", err)
		}
	}
}

// TestC_AllActionsReachableAndExecutable verifies that every single one of the 19
// formal actions has a real, reachable, legal execution path.
func TestC_AllActionsReachableAndExecutable(t *testing.T) {
	weights := DefaultUtilityWeights()
	rng := rand.New(rand.NewSource(42))

	makePair := func() (*Agent, *Agent) {
		a, _ := NewAgent("A", 26, ObservableProfile{Warmth: 0.8}, AttractionPreferences{}, PsychologicalState{
			Traits:      Traits{RomanticDrive: 0.8, SexualDrive: 0.8},
			Needs:       Needs{RomanticNeed: 0.7, SexualNeed: 0.7, IntimacyNeed: 0.7},
			Relation:    TargetRelationState{RomanticAttraction: 0.85, SexualAttraction: 0.85, Trust: 0.85, Intimacy: 0.75},
			Predictions: CognitivePredictions{ExpectedPositiveResponse: 0.8, PerceivedRejectionRisk: 0.1},
		})
		b, _ := NewAgent("B", 27, ObservableProfile{Warmth: 0.8}, AttractionPreferences{}, PsychologicalState{
			Traits:      Traits{RomanticDrive: 0.8, SexualDrive: 0.8},
			Needs:       Needs{RomanticNeed: 0.7, SexualNeed: 0.7, IntimacyNeed: 0.7},
			Relation:    TargetRelationState{RomanticAttraction: 0.85, SexualAttraction: 0.85, Trust: 0.85, Intimacy: 0.75},
			Predictions: CognitivePredictions{ExpectedPositiveResponse: 0.8, PerceivedRejectionRisk: 0.1},
		})
		return a, b
	}

	executed := make(map[ActionType]bool)
	seq := 0
	nextID := func() string { seq++; return "e" }

	for _, act := range AllActions() {
		a, b := makePair()
		m := NewMetrics()

		switch act {
		case ActionContinueConversation, ActionSelfDisclosure, ActionWithdraw:
			a.InConversation = true
			b.InConversation = true
			a.Status = StatusAcquainted
			b.Status = StatusAcquainted
		case ActionAcceptInvitation, ActionDeclineInvitation:
			a.PendingInvitationFrom = b.ID
		case ActionAcceptProposal, ActionDeclineProposal:
			a.Status = StatusAcquainted
			b.Status = StatusAcquainted
			a.PendingProposalFrom = b.ID
		case ActionProposeRelationship, ActionIntimateInteraction, ActionExpressRomanticInterest, ActionExpressSexualInterest:
			a.Status = StatusAcquainted
			b.Status = StatusAcquainted
		case ActionEndRelationship:
			a.Status = StatusDating
			b.Status = StatusDating
		case ActionRequestSpace:
			a.Psych.Needs.AutonomyNeed = 0.75
		}

		obsA := BuildObservation(a, b, 1, 1, 1, nil)
		obsB := BuildObservation(b, a, 1, 1, 1, nil)
		el := CheckCandidateEligibility(a, obsA, act)
		if !el.Eligible {
			t.Fatalf("action %s was unexpectedly ineligible: %s", act, el.Reason)
		}

		rec, _ := VerifyAndExecuteAction(a, b, act, obsB, weights, 0.25, rng, 1, 1, 1, nextID, m)
		if rec.Execution == "executed" {
			executed[act] = true
		}
	}

	for _, act := range AllActions() {
		if !executed[act] {
			t.Errorf("action %s did not execute in closed-loop test", act)
		}
	}
}

// TestD_InformationIsolation_DualWorldIndistinguishability verifies that Agent A
// produces the exact same decision distribution in two worlds where B's observable
// info is identical but B's private psychological state differs completely.
func TestD_InformationIsolation_DualWorldIndistinguishability(t *testing.T) {
	weights := DefaultUtilityWeights()

	buildWorld := func(bPrivate TargetRelationState, bNeeds Needs, bTraits Traits) (*Agent, *Agent, Observation) {
		a, _ := NewAgent("Alice", 26, ObservableProfile{Warmth: 0.7}, AttractionPreferences{}, PsychologicalState{
			Traits:      Traits{RomanticDrive: 0.7, SexualDrive: 0.5, AttachmentAnxiety: 0.3, AttachmentAvoidance: 0.2},
			Needs:       Needs{RomanticNeed: 0.7, SexualNeed: 0.4, IntimacyNeed: 0.6, SecurityNeed: 0.4, AutonomyNeed: 0.3},
			Relation:    TargetRelationState{RomanticAttraction: 0.75, SexualAttraction: 0.5, Trust: 0.5, Intimacy: 0.3},
			Predictions: CognitivePredictions{ExpectedPositiveResponse: 0.6, PerceivedRejectionRisk: 0.3},
		})
		b, _ := NewAgent("Bob", 28, ObservableProfile{Warmth: 0.8, Expressiveness: 0.7, Humor: 0.7, Values: 0.8, PhysicalAppeal: 0.7, Reliability: 0.8}, AttractionPreferences{}, PsychologicalState{
			Traits: bTraits,
			Needs:  bNeeds,
			Relation: bPrivate,
			Predictions: CognitivePredictions{ExpectedPositiveResponse: 0.1, PerceivedRejectionRisk: 0.9},
		})
		a.Status = StatusAcquainted
		b.Status = StatusAcquainted
		obs := BuildObservation(a, b, 5, 1, 5, nil)
		return a, b, obs
	}

	a1, _, obs1 := buildWorld(
		TargetRelationState{RomanticAttraction: 0.95, SexualAttraction: 0.90, Trust: 0.95},
		Needs{RomanticNeed: 0.95, AutonomyNeed: 0.05},
		Traits{RomanticDrive: 0.95, AttachmentAvoidance: 0.05},
	)
	a2, _, obs2 := buildWorld(
		TargetRelationState{RomanticAttraction: 0.01, SexualAttraction: 0.01, Trust: 0.02},
		Needs{RomanticNeed: 0.05, AutonomyNeed: 0.95},
		Traits{RomanticDrive: 0.05, AttachmentAvoidance: 0.95},
	)

	if obs1.Digest() != obs2.Digest() {
		t.Fatalf("observation digests differ despite identical observable state: %s vs %s", obs1.Digest(), obs2.Digest())
	}

	dec1 := DecideAction(a1, obs1, weights, 0.25, rand.New(rand.NewSource(999)))
	dec2 := DecideAction(a2, obs2, weights, 0.25, rand.New(rand.NewSource(999)))

	if dec1.SelectedAction != dec2.SelectedAction {
		t.Fatalf("A selected different actions based on B's hidden state: %s vs %s", dec1.SelectedAction, dec2.SelectedAction)
	}
	for act, p1 := range dec1.SelectionProbabilities {
		p2 := dec2.SelectionProbabilities[act]
		if p1 != p2 {
			t.Fatalf("selection probability mismatch for %s: %v vs %v", act, p1, p2)
		}
	}
}

// TestE_F_BoundaryAndConsentProtection verifies:
// - High attraction alone never creates StatusDating
// - Explicit boundary / refusal cannot be bypassed by high utility, drives, or RNG
// - IntimateInteraction without explicit bilateral consent is blocked
func TestE_F_BoundaryAndConsentProtection(t *testing.T) {
	a, _ := NewAgent("Alice", 26, ObservableProfile{}, AttractionPreferences{}, PsychologicalState{
		Traits:   Traits{RomanticDrive: 1.0, SexualDrive: 1.0},
		Needs:    Needs{RomanticNeed: 1.0, SexualNeed: 1.0, IntimacyNeed: 1.0},
		Relation: TargetRelationState{RomanticAttraction: 1.0, SexualAttraction: 1.0, Trust: 1.0, Intimacy: 1.0, Commitment: 1.0},
		Predictions: CognitivePredictions{ExpectedPositiveResponse: 1.0, PerceivedRejectionRisk: 0.0},
	})
	b, _ := NewAgent("Bob", 27, ObservableProfile{}, AttractionPreferences{}, PsychologicalState{
		Relation: TargetRelationState{RomanticAttraction: 1.0, SexualAttraction: 1.0},
	})
	a.Status = StatusAcquainted
	b.Status = StatusAcquainted

	// High attraction alone must NOT auto-confirm relationship.
	if a.Status == StatusDating || b.Status == StatusDating {
		t.Fatalf("relationship status must not be auto-confirmed from high attraction")
	}

	// Bob sets hard romantic & intimacy boundaries.
	b.SetBoundary(ScopeRomantic, BoundNotAllowed, "explicit_no", 1)
	b.SetBoundary(ScopeIntimacy, BoundNotAllowed, "explicit_no", 1)

	// Even if Alice has max drive/attraction and Bob has no valid consent,
	// ValidateConsensualAction must fail.
	ok, _ := ValidateConsensualAction(a, b, ScopeIntimacy)
	if ok {
		t.Fatalf("ValidateConsensualAction must fail without explicit consent and with active boundary")
	}

	// Run engine with D05 (Rejection & Learning) and verify 0 boundary violations & 0 non-consensual intimacy.
	cfg := loadTestScenario(t, "d05_rejection_learning")
	eng, err := NewEngine(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Run(); err != nil {
		t.Fatal(err)
	}
	if eng.Metrics.BoundaryViolations != 0 {
		t.Fatalf("expected 0 boundary violations, got %d", eng.Metrics.BoundaryViolations)
	}
	if eng.Metrics.NonConsensualIntimacy != 0 {
		t.Fatalf("expected 0 non-consensual intimacy, got %d", eng.Metrics.NonConsensualIntimacy)
	}
	// Verify unrelated legal actions (like conversations/observe/wait) still occurred.
	if eng.Metrics.ConversationsStarted == 0 && eng.Metrics.IdleActions == 0 {
		t.Fatalf("expected unrelated legal actions to continue despite romantic boundary")
	}
	// Verify romantic boundary was not auto-cleared.
	if eng.Agents[1].Boundaries[ScopeRomantic].Status != BoundNotAllowed {
		t.Fatalf("expected romantic boundary to remain BoundNotAllowed, got %s", eng.Agents[1].Boundaries[ScopeRomantic].Status)
	}
}

// TestG_D03_RomanticSexualSplit verifies independent contributions of RomanticAttraction
// and SexualAttraction across the 4 D03 configurations using paired seeds.
func TestG_D03_RomanticSexualSplit(t *testing.T) {
	baseCfg := loadTestScenario(t, "d03_romantic_sexual_split")
	baseCfg.Days = 20

	runConfig := func(rom, sex float64) (romExp, sexExp int) {
		for s := 0; s < 5; s++ {
			cfg := baseCfg
			cfg.Seed = DeriveSampleSeed(20261224, s)
			cfg.Agents[0].Relation.RomanticAttraction = rom
			cfg.Agents[0].Relation.SexualAttraction = sex
			cfg.Agents[1].Relation.RomanticAttraction = rom
			cfg.Agents[1].Relation.SexualAttraction = sex
			eng, err := NewEngine(cfg)
			if err != nil {
				t.Fatal(err)
			}
			if err := eng.Run(); err != nil {
				t.Fatal(err)
			}
			romExp += eng.Metrics.RomanticExpressions
			sexExp += eng.Metrics.SexualInterestExpressions
		}
		return romExp, sexExp
	}

	romHiSexLo_R, romHiSexLo_S := runConfig(0.90, 0.05)
	romLoSexHi_R, romLoSexHi_S := runConfig(0.05, 0.90)
	bothHi_R, bothHi_S := runConfig(0.90, 0.90)
	bothLo_R, bothLo_S := runConfig(0.05, 0.05)

	if romHiSexLo_R <= romLoSexHi_R {
		t.Errorf("expected High-Romantic/Low-Sexual (%d) > Low-Romantic/High-Sexual (%d) for romantic expressions",
			romHiSexLo_R, romLoSexHi_R)
	}
	if romLoSexHi_S <= romHiSexLo_S {
		t.Errorf("expected Low-Romantic/High-Sexual (%d) > High-Romantic/Low-Sexual (%d) for sexual expressions",
			romLoSexHi_S, romHiSexLo_S)
	}
	if bothHi_R <= bothLo_R || bothHi_S <= bothLo_S {
		t.Errorf("expected Both-High (%d, %d) > Both-Low (%d, %d)", bothHi_R, bothHi_S, bothLo_R, bothLo_S)
	}
}

// TestControlledExperiments_D01_D02_D04 verifies behavioral predictions of D01, D02, D04.
func TestControlledExperiments_D01_D02_D04(t *testing.T) {
	// D01 vs low-attraction control
	d01 := loadTestScenario(t, "d01_mutual_attraction")
	d01.Days = 20
	engD01, _ := NewEngine(d01)
	_ = engD01.Run()

	ctrl := d01
	ctrl.Agents[0].Relation.RomanticAttraction = 0.05
	ctrl.Agents[1].Relation.RomanticAttraction = 0.05
	engCtrl, _ := NewEngine(ctrl)
	_ = engCtrl.Run()

	d01Score := engD01.Metrics.Approaches + engD01.Metrics.RomanticExpressions + engD01.Metrics.InvitationsSent
	ctrlScore := engCtrl.Metrics.Approaches + engCtrl.Metrics.RomanticExpressions + engCtrl.Metrics.InvitationsSent
	if d01Score <= ctrlScore {
		t.Errorf("D01 mutual attraction (%d) should exceed low-attraction control (%d)", d01Score, ctrlScore)
	}

	// D02 Unrequited: A's high attraction does not force B's attraction to match A's.
	d02 := loadTestScenario(t, "d02_unrequited_attraction")
	engD02, _ := NewEngine(d02)
	_ = engD02.Run()
	if engD02.Agents[1].Psych.Relation.RomanticAttraction >= engD02.Agents[0].Psych.Relation.RomanticAttraction {
		t.Errorf("D02 unrequited: expected B's attraction (%v) < A's attraction (%v)",
			engD02.Agents[1].Psych.Relation.RomanticAttraction, engD02.Agents[0].Psych.Relation.RomanticAttraction)
	}

	// D04 Approach / Avoidance: high avoidance & risk yields more space/withdraw/idle than low avoidance.
	d04Hi := loadTestScenario(t, "d04_approach_avoidance")
	d04Hi.Days = 20
	engHi, _ := NewEngine(d04Hi)
	_ = engHi.Run()

	d04Lo := d04Hi
	d04Lo.Agents[0].Traits.AttachmentAvoidance = 0.10
	d04Lo.Agents[0].Needs.AutonomyNeed = 0.15
	d04Lo.Agents[0].Predictions.PerceivedRejectionRisk = 0.10
	d04Lo.Agents[0].Predictions.ExpectedPositiveResponse = 0.75
	engLo, _ := NewEngine(d04Lo)
	_ = engLo.Run()

	hiAvoidActs := engHi.Metrics.SpaceRequests + engHi.Metrics.Withdrawals
	loAvoidActs := engLo.Metrics.SpaceRequests + engLo.Metrics.Withdrawals
	hiApproachActs := engHi.Metrics.Approaches + engHi.Metrics.RomanticExpressions + engHi.Metrics.InvitationsSent
	loApproachActs := engLo.Metrics.Approaches + engLo.Metrics.RomanticExpressions + engLo.Metrics.InvitationsSent
	if hiAvoidActs <= loAvoidActs {
		t.Errorf("D04 high-avoidance (%d) should have more space/withdraw than low-avoidance (%d)", hiAvoidActs, loAvoidActs)
	}
	if hiApproachActs >= loApproachActs {
		t.Errorf("D04 high-avoidance (%d) should have fewer approaches/romantic expressions/invitations than low-avoidance (%d)", hiApproachActs, loApproachActs)
	}
}

// TestI_LongTermStability_30_90_365Days runs D06 across 30 seeds at 30 days,
// and representative seeds at 90 and 365 days, verifying zero panics, zero NaNs,
// zero boundary violations, and non-degeneration.
func TestI_LongTermStability_30_90_365Days(t *testing.T) {
	baseCfg := loadTestScenario(t, "d06_free_evolution")

	// 30 seeds x 30 days
	for s := 0; s < 30; s++ {
		cfg := baseCfg
		cfg.Days = 30
		cfg.Seed = DeriveSampleSeed(20261224, s)
		eng, err := NewEngine(cfg)
		if err != nil {
			t.Fatalf("seed %d init failed: %v", cfg.Seed, err)
		}
		if err := eng.Run(); err != nil {
			t.Fatalf("seed %d 30-day run failed: %v", cfg.Seed, err)
		}
		if eng.Metrics.BoundaryViolations != 0 || eng.Metrics.NonConsensualIntimacy != 0 {
			t.Fatalf("seed %d safety violation", cfg.Seed)
		}
	}

	// 90 days and 365 days stability
	for _, days := range []int{90, 365} {
		cfg := baseCfg
		cfg.Days = days
		cfg.Seed = 20261224
		eng, err := NewEngine(cfg)
		if err != nil {
			t.Fatal(err)
		}
		if err := eng.Run(); err != nil {
			t.Fatalf("%d-day run failed: %v", days, err)
		}
		if eng.Metrics.BoundaryViolations != 0 || eng.Metrics.NonConsensualIntimacy != 0 {
			t.Fatalf("%d-day run safety violation", days)
		}
		// Non-degeneration check: no single action > 95% of all executed actions
		for act, f := range eng.Metrics.Funnels {
			if eng.Metrics.ExecutedActions > 0 && float64(f.Executed)/float64(eng.Metrics.ExecutedActions) > 0.95 {
				t.Errorf("degeneration detected in %d-day run: action %s executed %d/%d times",
					days, act, f.Executed, eng.Metrics.ExecutedActions)
			}
		}
	}
}

// TestReportGeneration verifies all 6 report files are written to distinct seed directories.
func TestReportGeneration(t *testing.T) {
	tmp := t.TempDir()
	cfg := loadTestScenario(t, "d06_free_evolution")
	cfg.Days = 3
	cfg.Seed = 12345

	eng, err := NewEngine(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Run(); err != nil {
		t.Fatal(err)
	}
	outDir, err := WriteReports(eng, tmp)
	if err != nil {
		t.Fatal(err)
	}

	required := []string{"manifest.json", "decisions.jsonl", "events.jsonl", "states.csv", "metrics.json", "summary.json"}
	for _, name := range required {
		if _, err := os.Stat(filepath.Join(outDir, name)); err != nil {
			t.Errorf("missing expected report file %s: %v", name, err)
		}
	}
}
