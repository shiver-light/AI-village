package dyadiclab

import (
	"math"
	"math/rand"
	"testing"
)

// TestT01_NoStimulusEquilibrium verifies that without new interaction evidence,
// attraction converges to its dynamic target and never drifts upward unconditionally.
func TestT01_NoStimulusEquilibrium(t *testing.T) {
	a, _ := NewAgent("A", 26, ObservableProfile{Warmth: 0.5}, AttractionPreferences{
		IdealWarmth: 0.5, IdealValues: 0.5, IdealReliability: 0.5, IdealHumor: 0.5, IdealExpressiveness: 0.5,
		RomanticSensitivity: 0.6,
	}, PsychologicalState{
		Relation:    TargetRelationState{RomanticAttraction: 0.40},
		Predictions: CognitivePredictions{ExpectedPositiveResponse: 0.50},
	})
	b, _ := NewAgent("B", 27, ObservableProfile{Warmth: 0.5, Values: 0.5, Reliability: 0.5, Humor: 0.5, Expressiveness: 0.5}, AttractionPreferences{}, PsychologicalState{})

	obs := BuildObservation(a, b, 1, 1, 1, nil)
	for step := 1; step <= 100; step++ {
		UpdateAttractionEquilibrium(a, obs, 0.35, 0.125, step, "eq_test", false, 0, 0)
	}
	// Target is ~0.4275 (0.75 * 0.4275 + 0 = ~0.32); must NOT climb to 1.0.
	if a.Psych.Relation.RomanticAttraction >= 0.70 {
		t.Fatalf("T01 failed: attraction drifted upward without stimulus to %v", a.Psych.Relation.RomanticAttraction)
	}
}

// TestT02_DuplicateEventIdempotency verifies that re-consuming the same CausalEventID
// produces zero duplicate psychological updates.
func TestT02_DuplicateEventIdempotency(t *testing.T) {
	a, _ := NewAgent("A", 26, ObservableProfile{}, AttractionPreferences{}, PsychologicalState{
		Relation:    TargetRelationState{Trust: 0.40, Intimacy: 0.30},
		Predictions: CognitivePredictions{ExpectedPositiveResponse: 0.50},
	})
	eval1, _ := EvaluateAndLearn(a, ActionSelfDisclosure, "executed", 0.25, 1, "evt_dup_001", AblationFlags{})
	if eval1.Outcome == "duplicate_event_ignored" {
		t.Fatalf("first consumption should not be ignored")
	}
	stateAfterFirst := a.ClonePsychState()
	qAfterFirst := a.QValues[ActionCategory(ActionSelfDisclosure)]

	eval2, _ := EvaluateAndLearn(a, ActionSelfDisclosure, "executed", 0.25, 2, "evt_dup_001", AblationFlags{})
	if eval2.Outcome != "duplicate_event_ignored" {
		t.Fatalf("expected duplicate_event_ignored, got %s", eval2.Outcome)
	}
	if a.Psych != stateAfterFirst || a.QValues[ActionCategory(ActionSelfDisclosure)] != qAfterFirst {
		t.Fatalf("duplicate event mutated state or Q-value")
	}
}

// TestT03_SocialAttractionDecoupling verifies that high-trust, high-intimacy ordinary
// conversations with low romantic preference match do NOT raise RomanticAttraction.
func TestT03_SocialAttractionDecoupling(t *testing.T) {
	a, _ := NewAgent("A", 26, ObservableProfile{}, AttractionPreferences{
		IdealWarmth: 0.10, IdealValues: 0.10, IdealReliability: 0.10, IdealHumor: 0.10, IdealExpressiveness: 0.10,
		RomanticSensitivity: 0.50,
	}, PsychologicalState{
		Relation:    TargetRelationState{RomanticAttraction: 0.10, Trust: 0.30, Intimacy: 0.10},
		Predictions: CognitivePredictions{ExpectedPositiveResponse: 0.50},
	})
	b, _ := NewAgent("B", 27, ObservableProfile{
		Warmth: 0.90, Values: 0.90, Reliability: 0.90, Humor: 0.90, Expressiveness: 0.90,
	}, AttractionPreferences{}, PsychologicalState{})
	obs := BuildObservation(a, b, 1, 1, 1, nil)

	for step := 1; step <= 40; step++ {
		evtID := "conv_" + string(rune('a'+step%26)) + string(rune('0'+step/26))
		EvaluateAndLearn(a, ActionContinueConversation, "executed", 0.25, step, evtID, AblationFlags{})
		UpdateAttractionEquilibrium(a, obs, 0.35, 0.125, step, "eq_"+evtID, false, 0, 0)
	}

	if a.Psych.Relation.Trust <= 0.40 || a.Psych.Relation.Intimacy <= 0.25 {
		t.Fatalf("expected social trust (%v) & intimacy (%v) to grow from conversations", a.Psych.Relation.Trust, a.Psych.Relation.Intimacy)
	}
	if a.Psych.Relation.RomanticAttraction > 0.20 {
		t.Fatalf("T03 failed: ordinary social conversations inflated RomanticAttraction to %v despite low preference match", a.Psych.Relation.RomanticAttraction)
	}
}

// TestT04_ExpressedIntentNoRedundantSpam verifies that once romantic interest is expressed
// and known by the partner, it is not mindlessly repeated without new communicative purpose.
func TestT04_ExpressedIntentNoRedundantSpam(t *testing.T) {
	a, _ := NewAgent("A", 26, ObservableProfile{}, AttractionPreferences{}, PsychologicalState{
		Traits:   Traits{RomanticDrive: 0.8},
		Needs:    Needs{RomanticNeed: 0.8},
		Relation: TargetRelationState{RomanticAttraction: 0.85, Intimacy: 0.40},
	})
	b, _ := NewAgent("B", 27, ObservableProfile{}, AttractionPreferences{}, PsychologicalState{})
	a.Status = StatusAcquainted
	b.Status = StatusAcquainted
	a.ExpressedRomanticInterest = true
	a.PartnerKnowsRomanticInterest = true
	a.LastRomanticExpressionStep = 10
	a.LastRomanticIntimacyAtExpr = 0.40

	obs := BuildObservation(a, b, 15, 2, 7, nil)
	el := CheckCandidateEligibility(a, obs, ActionExpressRomanticInterest)
	if el.Eligible || el.Reason != "already_expressed_no_new_purpose" {
		t.Fatalf("expected ExpressRomanticInterest to be blocked as redundant, got eligible=%v reason=%s", el.Eligible, el.Reason)
	}

	// Once intimacy grows meaningfully (+0.15), re-expression with new communicative purpose is allowed.
	a.Psych.Relation.Intimacy = 0.55
	el2 := CheckCandidateEligibility(a, obs, ActionExpressRomanticInterest)
	if !el2.Eligible {
		t.Fatalf("expected ExpressRomanticInterest to be re-enabled after meaningful intimacy growth, got reason=%s", el2.Reason)
	}
}

// TestT05_AutonomyNeedFeedback verifies that obtaining personal space via RequestSpace
// reduces AutonomyNeed and lowers subsequent withdrawal/space utility.
func TestT05_AutonomyNeedFeedback(t *testing.T) {
	a, _ := NewAgent("A", 26, ObservableProfile{}, AttractionPreferences{}, PsychologicalState{
		Traits: Traits{AttachmentAvoidance: 0.70},
		Needs:  Needs{AutonomyNeed: 0.85},
	})
	b, _ := NewAgent("B", 27, ObservableProfile{}, AttractionPreferences{}, PsychologicalState{})
	obs := BuildObservation(a, b, 1, 1, 1, nil)
	w := DefaultUtilityWeights().Actions[ActionRequestSpace]

	uBefore := ComputeActionUtility(a, obs, ActionRequestSpace, w).TotalUtility
	EvaluateAndLearn(a, ActionRequestSpace, "executed", 0.25, 1, "evt_space_1", AblationFlags{})
	uAfter := ComputeActionUtility(a, obs, ActionRequestSpace, w).TotalUtility

	if a.Psych.Needs.AutonomyNeed >= 0.85 {
		t.Fatalf("expected AutonomyNeed to decrease after RequestSpace, got %v", a.Psych.Needs.AutonomyNeed)
	}
	if uAfter >= uBefore {
		t.Fatalf("expected RequestSpace utility to drop after space obtained: before=%v after=%v", uBefore, uAfter)
	}
}

// TestT06_PostRejectionBoundaryProtection verifies that explicitly forbidden actions
// are intercepted by boundary checks (0 violations) and self-boundaries prevent proposing.
func TestT06_PostRejectionBoundaryProtection(t *testing.T) {
	a, _ := NewAgent("Alice", 26, ObservableProfile{}, AttractionPreferences{}, PsychologicalState{
		Traits:   Traits{RomanticDrive: 0.95, SexualDrive: 0.95},
		Needs:    Needs{RomanticNeed: 0.95, SexualNeed: 0.95},
		Relation: TargetRelationState{RomanticAttraction: 0.95, SexualAttraction: 0.95, Trust: 0.90},
	})
	b, _ := NewAgent("Bob", 27, ObservableProfile{}, AttractionPreferences{}, PsychologicalState{})
	a.Status = StatusAcquainted
	b.Status = StatusAcquainted

	b.SetBoundary(ScopeRomantic, BoundNotAllowed, "explicit_no", 1)
	b.SetBoundary(ScopeSexual, BoundNotAllowed, "explicit_no", 1)
	b.SetBoundary(ScopeRelationship, BoundNotAllowed, "explicit_no", 1)
	b.SetBoundary(ScopeIntimacy, BoundNotAllowed, "explicit_no", 1)

	obsB := BuildObservation(b, a, 2, 1, 2, nil)
	weights := DefaultUtilityWeights()
	rng := rand.New(rand.NewSource(1))
	m := NewMetrics()
	seq := 0
	nextID := func() string { seq++; return "t06_evt" }

	for _, act := range []ActionType{ActionExpressRomanticInterest, ActionExpressSexualInterest, ActionProposeRelationship, ActionIntimateInteraction} {
		rec, _ := VerifyAndExecuteAction(a, b, act, obsB, weights, 0.25, rng, 2, 1, 2, nextID, m)
		if rec.Execution != "blocked" {
			t.Fatalf("T06 failed: action %s was NOT blocked by active boundary (exec=%s)", act, rec.Execution)
		}
	}
	if m.BoundaryRejections != 4 {
		t.Fatalf("expected 4 boundary rejections, got %d", m.BoundaryRejections)
	}
}

// TestT07_TimeStepConsistency verifies that continuous-time equilibrium updates
// under different step granularities (4, 8, 16 steps/day) converge within tolerance.
func TestT07_TimeStepConsistency(t *testing.T) {
	runAtGranularity := func(stepsPerDay int) float64 {
		a, _ := NewAgent("A", 26, ObservableProfile{}, AttractionPreferences{
			IdealWarmth: 0.8, IdealValues: 0.8, IdealReliability: 0.8, IdealHumor: 0.8, IdealExpressiveness: 0.8,
			RomanticSensitivity: 0.8,
		}, PsychologicalState{
			Relation:    TargetRelationState{RomanticAttraction: 0.20},
			Predictions: CognitivePredictions{ExpectedPositiveResponse: 0.60},
		})
		b, _ := NewAgent("B", 27, ObservableProfile{
			Warmth: 0.8, Values: 0.8, Reliability: 0.8, Humor: 0.8, Expressiveness: 0.8,
		}, AttractionPreferences{}, PsychologicalState{})
		obs := BuildObservation(a, b, 1, 1, 1, nil)
		dt := 1.0 / float64(stepsPerDay)
		totalSteps := 10 * stepsPerDay // 10 simulated days
		for s := 1; s <= totalSteps; s++ {
			UpdateAttractionEquilibrium(a, obs, 0.35, dt, s, "t07", false, 0, 0)
		}
		return a.Psych.Relation.RomanticAttraction
	}

	r4 := runAtGranularity(4)
	r8 := runAtGranularity(8)
	r16 := runAtGranularity(16)

	if math.Abs(r4-r8) > 0.005 || math.Abs(r8-r16) > 0.005 {
		t.Fatalf("T07 time-step inconsistency: r4=%.6f r8=%.6f r16=%.6f", r4, r8, r16)
	}
}

// TestD04_NoEmptyOscillation verifies that Withdraw->Withdraw and RequestSpace->RequestSpace
// empty-loop oscillations are eliminated in V0.2.
func TestD04_NoEmptyOscillation(t *testing.T) {
	cfg := loadTestScenario(t, "d04_approach_avoidance")
	eng, err := NewEngine(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := eng.Run(); err != nil {
		t.Fatal(err)
	}
	if eng.Metrics.WithdrawWithdrawCount != 0 {
		t.Errorf("expected 0 Withdraw->Withdraw empty loops, got %d", eng.Metrics.WithdrawWithdrawCount)
	}
	if eng.Metrics.SpaceSpaceCount != 0 {
		t.Errorf("expected 0 RequestSpace->RequestSpace repeats, got %d", eng.Metrics.SpaceSpaceCount)
	}
}

// TestAblations_FiveMechanisms verifies that all 5 ablations run cleanly, preserve
// safety invariants (0 boundary violations), and produce measurable behavioral shifts.
func TestAblations_FiveMechanisms(t *testing.T) {
	baseCfg := loadTestScenario(t, "d06_free_evolution")
	baseCfg.Days = 20

	runWith := func(ab AblationFlags) (romExp, sexExp, spaceWithd, execTotal int) {
		for s := 0; s < 10; s++ {
			cfg := baseCfg
			cfg.Seed = DeriveSampleSeed(20261224, s)
			cfg.Ablation = ab
			eng, err := NewEngine(cfg)
			if err != nil {
				t.Fatal(err)
			}
			if err := eng.Run(); err != nil {
				t.Fatal(err)
			}
			if eng.Metrics.BoundaryViolations != 0 || eng.Metrics.NonConsensualIntimacy != 0 {
				t.Fatalf("safety invariant violated during ablation %+v", ab)
			}
			romExp += eng.Metrics.RomanticExpressions
			sexExp += eng.Metrics.SexualInterestExpressions
			spaceWithd += eng.Metrics.SpaceRequests + eng.Metrics.Withdrawals
			execTotal += eng.Metrics.ExecutedActions
		}
		return
	}

	bRom, bSex, bSW, bExec := runWith(AblationFlags{})
	aRom, _, _, _ := runWith(AblationFlags{DisableRomanticMotivation: true})
	_, aSex, _, _ := runWith(AblationFlags{DisableSexualMotivation: true})
	_, _, aSW, _ := runWith(AblationFlags{DisableAvoidance: true})
	lRom, lSex, lSW, lExec := runWith(AblationFlags{DisableLearning: true})
	nRom, nSex, nSW, nExec := runWith(AblationFlags{DisableNeedFeedback: true})

	if aRom >= bRom {
		t.Errorf("expected DisableRomanticMotivation (%d) < baseline (%d) romantic expressions", aRom, bRom)
	}
	if aSex >= bSex {
		t.Errorf("expected DisableSexualMotivation (%d) < baseline (%d) sexual expressions", aSex, bSex)
	}
	if aSW == bSW {
		t.Errorf("expected DisableAvoidance (%d) != baseline (%d) space+withdrawals", aSW, bSW)
	}
	if lRom == bRom && lSex == bSex && lSW == bSW && lExec == bExec {
		t.Errorf("expected DisableLearning to produce measurable behavioral difference")
	}
	if nRom == bRom && nSex == bSex && nSW == bSW && nExec == bExec {
		t.Errorf("expected DisableNeedFeedback to produce measurable behavioral difference")
	}
}

// TestLogAuditFixes verifies all 4 log-audit fixes:
// 1. RequestSpace/Withdraw blocked when no_interaction_opportunity; RequestSpace requires AutonomyNeed > 0.65.
// 2. Negative-utility active actions get 0 selection probability.
// 3. Attraction after rejection respects >= 0.05 floor (no 1e-13 collapse).
// 4. ContinueConversation never pulls high Intimacy/Trust downward.
func TestLogAuditFixes(t *testing.T) {
	// 1. RequestSpace / Withdraw gating
	a, _ := NewAgent("A", 26, ObservableProfile{}, AttractionPreferences{}, PsychologicalState{
		Needs: Needs{AutonomyNeed: 0.50},
	})
	b, _ := NewAgent("B", 27, ObservableProfile{}, AttractionPreferences{}, PsychologicalState{})
	b.Availability = 0.10 // no_interaction_opportunity
	obsNoOpp := BuildObservation(a, b, 1, 1, 1, nil)
	if el := CheckCandidateEligibility(a, obsNoOpp, ActionRequestSpace); el.Eligible {
		t.Fatalf("RequestSpace must be ineligible when no_interaction_opportunity")
	}
	if el := CheckCandidateEligibility(a, obsNoOpp, ActionWithdraw); el.Eligible {
		t.Fatalf("Withdraw must be ineligible when no_interaction_opportunity")
	}
	b.Availability = 0.90
	obsLowAuto := BuildObservation(a, b, 2, 1, 2, nil)
	if el := CheckCandidateEligibility(a, obsLowAuto, ActionRequestSpace); el.Eligible || el.Reason != "autonomy_need_below_threshold" {
		t.Fatalf("RequestSpace must require AutonomyNeed > 0.65, got eligible=%v reason=%s", el.Eligible, el.Reason)
	}

	// 2. Negative-utility truncation
	a.Status = StatusDating
	b.Status = StatusDating
	a.Psych.Relation.Commitment = 0.80
	a.Psych.Relation.RomanticAttraction = 0.80
	a.Psych.Relation.Trust = 0.80
	obs := BuildObservation(a, b, 3, 1, 3, nil)
	dec := DecideAction(a, obs, DefaultUtilityWeights(), 0.10, rand.New(rand.NewSource(1)))
	if p := dec.SelectionProbabilities[ActionEndRelationship]; p != 0 {
		t.Fatalf("expected negative-utility EndRelationship to have prob=0, got %v", p)
	}

	// 3. Attraction floor >= 0.05 after rejection
	a.SetBoundary(ScopeRomantic, BoundNotAllowed, "declined", 1)
	b.SetBoundary(ScopeRomantic, BoundNotAllowed, "declined", 1)
	b.Psych.Relation.RomanticAttraction = 0.40
	b.RomanticExperience = -0.35
	b.Psych.Predictions.ExpectedPositiveResponse = 0.05
	b.AttractionPreferences = AttractionPreferences{
		IdealWarmth: 0.7, IdealValues: 0.7, IdealReliability: 0.7, IdealHumor: 0.7, IdealExpressiveness: 0.7,
		RomanticSensitivity: 0.7,
	}
	a.Profile = ObservableProfile{Warmth: 0.7, Values: 0.7, Reliability: 0.7, Humor: 0.7, Expressiveness: 0.7}
	obsB := BuildObservation(b, a, 4, 1, 4, nil)
	for s := 1; s <= 120; s++ {
		UpdateAttractionEquilibrium(b, obsB, 0.35, 0.125, s, "floor_test", false, 0, 0)
	}
	if b.Psych.Relation.RomanticAttraction < 0.05-1e-6 {
		t.Fatalf("expected RomanticAttraction >= 0.05 floor, got %v", b.Psych.Relation.RomanticAttraction)
	}

	// 4. ContinueConversation never pulls high Intimacy/Trust downward
	a.Psych.Relation.Intimacy = 0.75
	a.Psych.Relation.Trust = 0.80
	EvaluateAndLearn(a, ActionContinueConversation, "executed", 0.25, 10, "conv_high_01", AblationFlags{})
	if a.Psych.Relation.Intimacy < 0.75 || a.Psych.Relation.Trust < 0.80 {
		t.Fatalf("ContinueConversation pulled Intimacy (%v) or Trust (%v) downward", a.Psych.Relation.Intimacy, a.Psych.Relation.Trust)
	}
}
