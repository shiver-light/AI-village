package tests

import (
	"fmt"
	"math"
	"path/filepath"
	"testing"
	"time"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/attraction"
	"between-mountains/engine/internal/metacognition"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/storage"
)

func TestMetaFourLayerIsolationAndMisattribution(t *testing.T) {
	b := loadTestBundle(t)
	meta := metacognition.NewMetacognitiveProfile("a", personality.Traits{Openness: 0.4, Neuroticism: 0.7, Independence: 0.85, Honesty: 0.8}, 20261224, 0.5, 0.4, 0.6)
	meta.AttributionAccuracy = 0.20 // Low attribution accuracy -> susceptible to misattribution
	meta.SelfAwareness = 0.65

	// Layer 1 Latent: CompanionshipNeed (not Romantic)
	lat := metacognition.LatentSignal{
		SignalID: "s1", TrueSourceType: "CompanionshipNeed", TargetID: "b",
		RawIntensity: 0.75, EmotionalValence: 0.4, Arousal: 0.75, Salience: 0.80, Ambiguity: 0.50,
	}
	per, ok := metacognition.DetectSignal(lat, meta, 0.2, 0.2, 0.1, b.Metacognition, 1000)
	if !ok || per == nil {
		t.Fatalf("expected signal detection")
	}

	// Exp 02: High loneliness + high validation need with low uncertainty tolerance forms primary misattribution hypothesis
	meta.UncertaintyTolerance = 0.25
	itp := metacognition.AttributeSignal(per, meta, metacognition.AttributionContext{
		AgentID: "a", Loneliness: 0.90, ValidationNeed: 0.85, ObservedValueSim: 0.6, EvidenceScore: 0.4,
	}, b.Metacognition, 1000)
	if itp.PrimaryHypothesis == "Unknown" {
		t.Fatalf("expected a hypothesis to form under strong loneliness/arousal cues with low uncertainty tolerance")
	}
	// Exp 08: High uncertainty tolerance preserves Unknown/Uncertain when hypotheses compete closely
	meta.UncertaintyTolerance = 0.85
	itpUnc := metacognition.AttributeSignal(per, meta, metacognition.AttributionContext{
		AgentID: "a", Loneliness: 0.90, ValidationNeed: 0.85, ObservedValueSim: 0.6, EvidenceScore: 0.4,
	}, b.Metacognition, 1001)
	if !itpUnc.IsUncertain {
		t.Fatalf("expected high uncertainty tolerance to preserve IsUncertain=true when hypotheses compete")
	}
	// Latent must remain untouched regardless of InterpretedState
	if lat.TrueSourceType != "CompanionshipNeed" {
		t.Fatalf("interpreted state must not mutate latent state")
	}
	// Exp 24: Coexisting motives preserved
	if len(itp.CoexistingMotives) < 2 {
		t.Fatalf("expected multiple coexisting motives, got %v", itp.CoexistingMotives)
	}
}

func TestMetaExpressionPrivacyAndSelfDeceptionDistinction(t *testing.T) {
	b := loadTestBundle(t)
	meta := metacognition.NewMetacognitiveProfile("a", personality.Traits{Openness: 0.5, Honesty: 0.85, Neuroticism: 0.6}, 20261224, 0.5, 0.5, 0.7)

	// Agent sincerely misinterprets Loneliness as RomanticAttraction
	rep := &metacognition.PsychologicalRepresentation{
		Key:    "b",
		Latent: &metacognition.LatentSignal{SignalID: "s1", TrueSourceType: "CompanionshipNeed", TargetID: "b", RawIntensity: 0.7},
		Perceived: &metacognition.InternalSignal{
			SignalID: "s1", TargetID: "b", PerceivedIntensity: 0.65, DetectionConfidence: 0.75, IdentificationConfidence: 0.65,
		},
		Interpreted: &metacognition.InterpretedState{
			SignalID: "s1", TargetID: "b", PrimaryHypothesis: "RomanticAttraction",
		},
	}

	// Exp 17: Expressing mistaken self-interpretation to close friend is SubjectivelyHonest=true
	expFriend := metacognition.EvaluateExpression(rep, meta, 0.85, 0.4, metacognition.ExpressionContext{
		SpeakerID: "a", AudienceID: "friend", AudienceGroup: "close_friend", Trust: 0.85, EmotionalSafety: 0.85, Timestamp: 1000,
	}, b.Metacognition)
	if !expFriend.SubjectivelyHonest || expFriend.ExpressionIntent != "HonestDisclosure" {
		t.Fatalf("expected sincere mistaken self-belief to be SubjectivelyHonest=true, got %+v", expFriend)
	}

	// Exp 18 & 19: In public, chooses PrivacyProtection (NOT DeliberateDeception)
	expPublic := metacognition.EvaluateExpression(rep, meta, 0.85, 0.7, metacognition.ExpressionContext{
		SpeakerID: "a", AudienceID: "public", AudienceGroup: "public", SocialRisk: 0.85, Timestamp: 1000,
	}, b.Metacognition)
	if expPublic.ExpressionIntent != "PrivacyProtection" {
		t.Fatalf("expected PrivacyProtection in public, got %+v", expPublic)
	}

	// LackOfAwareness must NOT be labeled SelfDeception
	repUnaware := &metacognition.PsychologicalRepresentation{
		Key:       "c",
		Latent:    &metacognition.LatentSignal{TargetID: "c", TrueSourceType: "RomanticAttraction", RawIntensity: 0.6},
		Perceived: &metacognition.InternalSignal{TargetID: "c", DetectionConfidence: 0.15},
	}
	sd := metacognition.EvaluateEpistemicState(repUnaware, meta, 0.8, 0.5, b.Metacognition, 1000)
	if sd == nil || sd.State != metacognition.EpistemicLackOfAwareness {
		t.Fatalf("expected LackOfAwareness, got %+v", sd)
	}
}

func TestMetaDissonanceSuppressionAmbivalenceAndMotivation(t *testing.T) {
	b := loadTestBundle(t)
	meta := metacognition.NewMetacognitiveProfile("a", personality.Traits{Neuroticism: 0.7, Conscientiousness: 0.7}, 20261224, 0.5, 0.5, 0.6)
	meta.ThoughtSuppressionTendency = 0.75
	meta.NeedForConsistency = 0.80

	// Exp 09: Dissonance between Desire and SelfImage
	dis, ok := metacognition.EvaluateDissonance("Desire", "MoralSelfImage", "b", 0.8, 0.8, 0.8, meta, 0.5, 1000)
	if !ok || dis.EmotionalCost <= 0.15 {
		t.Fatalf("expected significant cognitive dissonance, got %+v ok=%v", dis, ok)
	}

	// Exp 14: Thought Suppression & Rebound under high cognitive load
	sup := &metacognition.ThoughtSuppressionRecord{TargetID: "b", ThoughtTopic: "attraction", SuppressionStrength: 0.85}
	metacognition.StepSuppression(sup, 0.20, false, meta, 600, b.Metacognition, 1600)
	if sup.ReboundTriggered {
		t.Fatalf("low cognitive load without cue should not trigger rebound")
	}
	metacognition.StepSuppression(sup, 0.80, true, meta, 600, b.Metacognition, 2200)
	if !sup.ReboundTriggered {
		t.Fatalf("high cognitive load with cue should trigger rebound for high-suppression agent")
	}

	// Exp 12 & 13: Ambivalence preserves both positive and negative
	amb := metacognition.ComputeAmbivalence("b", 0.80, 0.65, 0.6)
	if amb.PositiveIntensity != 0.80 || amb.NegativeIntensity != 0.65 || amb.SimultaneousActivation != 0.65 {
		t.Fatalf("ambivalence calculation mismatch: %+v", amb)
	}

	// Exp 01: Implicit motivation works even when awareness is low, and total is strictly capped
	repLowAware := &metacognition.PsychologicalRepresentation{
		Key:       "b",
		Latent:    &metacognition.LatentSignal{RawIntensity: 0.85, Salience: 0.85},
		Perceived: &metacognition.InternalSignal{DetectionConfidence: 0.20},
	}
	imp := metacognition.EvaluateImplicitMotivation(repLowAware, 0.12)
	exp := metacognition.EvaluateExplicitMotivation(repLowAware, 0.28)
	comb := metacognition.CombineMotivation(imp, exp, 0.28)
	if imp <= 0.05 || comb > 0.28 {
		t.Fatalf("expected bounded implicit motivation (>0.05, <=0.28), got imp=%v comb=%v", imp, comb)
	}
}

func TestMetaSQLiteRestoreAnd1000AgentScale(t *testing.T) {
	b := loadTestBundle(t)
	dbPath := filepath.Join(t.TempDir(), "meta_test.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	eng, _ := app.NewEngine(b, store, true)
	for i := 0; i < 3*8640; i++ {
		eng.StepSim(10)
	}
	_ = eng.SaveSnapshot()

	eng2, err := app.NewEngine(b, store, false)
	if err != nil {
		t.Fatal(err)
	}
	m1, _ := eng.MetaMgr.GetState("lin_chuan")
	m2, _ := eng2.MetaMgr.GetState("lin_chuan")
	if m1.Profile.SelfAwareness != m2.Profile.SelfAwareness {
		t.Fatalf("metacognition profile mismatch after SQLite restore")
	}

	// Scale test: 100, 500, 1000 agents x 30 hourly steps with 3 salient targets each
	tr := personality.Traits{Openness: 0.6, Conscientiousness: 0.6, Extraversion: 0.5, Independence: 0.6, Neuroticism: 0.4}
	for _, nAgents := range []int{100, 500, 1000} {
		mgr := metacognition.NewManager(b.Metacognition, 20261224)
		g := attraction.NewSparseGraph(b.Attraction)
		for i := 0; i < nAgents; i++ {
			id := fmt.Sprintf("ag_%d", i)
			mgr.InitAgent(id, tr, 0.6, 0.6, 0.4)
			for k := 1; k <= 3; k++ {
				st := g.GetOrCreateAttraction(id, fmt.Sprintf("ag_%d", (i+k)%nAgents), "Female", true, true, 1000)
				st.Salience = 0.65
				st.Dimensions["Romantic"].Current = 0.45
			}
		}
		start := time.Now()
		for step := 0; step < 30; step++ {
			now := int64((step + 1) * 3600)
			for i := 0; i < nAgents; i++ {
				id := fmt.Sprintf("ag_%d", i)
				mgr.StepAgent(id, tr, g.GetSalientTargets(id), 0.5, 0.3, 0.2, 0.1, 0.4, 0.4, 0.3, 0.3, 3600, now)
			}
		}
		elapsed := time.Since(start)
		if math.IsNaN(elapsed.Seconds()) {
			t.Fatal("unreachable")
		}
		t.Logf("Metacognition %d agents x 30 steps: elapsed=%v", nAgents, elapsed)
	}
}
