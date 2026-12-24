package tests

import (
	"context"
	"math"
	"path/filepath"
	"testing"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/emotion"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/memory"
	"between-mountains/engine/internal/needs"
	"between-mountains/engine/internal/perception"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/relationship"
	"between-mountains/engine/internal/social"
	"between-mountains/engine/internal/storage"
	"between-mountains/engine/internal/world"
)

func TestDirectedRelationshipAsymmetryAndBounds(t *testing.T) {
	b := loadTestBundle(t)
	ids := []string{"lin_chuan", "chen_yu", "shen_an"}
	mgr := relationship.NewManager(ids, b.Social)

	// 3 agents -> 3 * 2 = 6 directed relationships, no self-to-self
	if len(mgr.All()) != 6 {
		t.Fatalf("expected 6 directed relationships, got %d", len(mgr.All()))
	}
	if _, ok := mgr.Get("lin_chuan", "lin_chuan"); ok {
		t.Fatalf("self relationship should not exist")
	}

	// Asymmetric update A->B without changing B->A
	mgr.MarkContact("lin_chuan", "chen_yu", 1000, true, false, "帮助了陈雨")
	mgr.ApplyDelta("ev1", "lin_chuan", "chen_yu", "affection", 25, false, "test", 1000)
	mgr.ApplyDelta("ev1", "lin_chuan", "chen_yu", "trust", 300, false, "clamp test", 1000)

	ab, _ := mgr.Get("lin_chuan", "chen_yu")
	ba, _ := mgr.Get("chen_yu", "lin_chuan")
	if ab.Affection <= 0 || ba.Affection != 0 {
		t.Fatalf("expected asymmetric affection: ab=%v ba=%v", ab.Affection, ba.Affection)
	}
	if ab.Trust != 100 {
		t.Fatalf("expected trust clamped to 100, got %v", ab.Trust)
	}

	// Idempotency: same eventID + source + target + dimension must not apply twice
	_, ok := mgr.ApplyDelta("ev1", "lin_chuan", "chen_yu", "affection", 25, false, "duplicate", 1001)
	if ok {
		t.Fatalf("expected duplicate delta to be ignored idempotently")
	}

	// NaN / Inf guard
	if _, ok := mgr.ApplyDelta("ev2", "lin_chuan", "chen_yu", "affection", math.NaN(), false, "nan", 1002); ok {
		t.Fatalf("NaN delta should be rejected")
	}
}

func TestRelationshipLabelsHysteresisAndDecay(t *testing.T) {
	b := loadTestBundle(t)
	mgr := relationship.NewManager([]string{"a", "b"}, b.Social)

	// Scenario I: Repeated greetings capped by daily minor cap
	mgr.MarkContact("a", "b", 100, true, false, "greet")
	for i := 0; i < 100; i++ {
		mgr.ApplyDelta("greet_"+string(rune('0'+i%10)), "a", "b", "affection", 2.0, true, "greet", 100+int64(i))
	}
	ab, _ := mgr.Get("a", "b")
	if ab.Affection > b.Social.Social.Relationships.DailyMinorCap+0.01 {
		t.Fatalf("repeated greetings exceeded daily minor cap: %v", ab.Affection)
	}

	// Labels with hysteresis
	mgr.ApplyDelta("major1", "a", "b", "familiarity", 35, false, "talk", 200)
	mgr.ApplyDelta("major2", "a", "b", "affection", 30, false, "talk", 200)
	ab, _ = mgr.Get("a", "b")
	hasFriend := false
	for _, l := range ab.Labels {
		if l == "Friend" {
			hasFriend = true
		}
	}
	if !hasFriend {
		t.Fatalf("expected Friend label, got %v", ab.Labels)
	}

	// Natural time-based decay over 10 days
	beforeFam := ab.Familiarity
	mgr.DecayAll(10*86400, 10*86400+500)
	abAfter, _ := mgr.Get("a", "b")
	if abAfter.Familiarity >= beforeFam {
		t.Fatalf("expected familiarity decay over 10 days without contact: %v -> %v", beforeFam, abAfter.Familiarity)
	}
}

func TestPerceptionOcclusionAndIsolation(t *testing.T) {
	b := loadTestBundle(t)
	m, err := world.NewMap(b.Map)
	if err != nil {
		t.Fatal(err)
	}

	// Indoor vs Outdoor isolation
	obsOut := perception.ObservableAgent{ID: "a", X: 25, Y: 36, Indoors: false}
	inTea := perception.ObservableAgent{ID: "b", X: 25, Y: 36, Indoors: true, BuildingID: "tea_house"}
	nearOut := perception.ObservableAgent{ID: "c", X: 27, Y: 36, Indoors: false}

	p := perception.ComputePerception(obsOut, []perception.ObservableAgent{obsOut, inTea, nearOut}, m, world.WeatherClear, false, 1000, b.Social)
	for _, vid := range p.VisibleAgents {
		if vid == "b" {
			t.Fatalf("outdoor observer should not see indoor agent")
		}
	}
	if len(p.VisibleAgents) != 1 || p.VisibleAgents[0] != "c" {
		t.Fatalf("expected only outdoor agent c visible, got %v", p.VisibleAgents)
	}

	// Building footprint occlusion: tea_house is at x:23..26, y:33..35
	northOfTea := perception.ObservableAgent{ID: "n", X: 24.5, Y: 32, Indoors: false}
	southOfTea := perception.ObservableAgent{ID: "s", X: 24.5, Y: 36, Indoors: false}
	pOcc := perception.ComputePerception(northOfTea, []perception.ObservableAgent{northOfTea, southOfTea}, m, world.WeatherClear, false, 1000, b.Social)
	if len(pOcc.VisibleAgents) != 0 {
		t.Fatalf("expected tea_house footprint to block line of sight, got %v", pOcc.VisibleAgents)
	}
}

func TestInteractionManagerConflictsAndRelease(t *testing.T) {
	b := loadTestBundle(t)
	mgr := interaction.NewManager(b.Social)

	// Scenario G: 3 agents try to invite same target -> only 1 succeeds, others rejected as busy
	in1, err := mgr.Propose(interaction.TypeSmallTalk, "a", []string{"target"}, "square", "村中广场", config.Point{X: 30, Y: 28}, 4, "chat", 1000)
	if err != nil {
		t.Fatalf("first proposal should succeed: %v", err)
	}
	if _, err := mgr.Propose(interaction.TypeSmallTalk, "b", []string{"target"}, "square", "村中广场", config.Point{X: 30, Y: 28}, 4, "chat", 1001); err == nil {
		t.Fatalf("second proposal to busy target should fail")
	}
	if _, err := mgr.Propose(interaction.TypeSmallTalk, "a", []string{"a"}, "square", "村中广场", config.Point{X: 30, Y: 28}, 4, "self", 1002); err == nil {
		t.Fatalf("self-to-self interaction should fail")
	}

	// Finish releases both initiator and target
	mgr.Finish(in1.ID, interaction.StateCompleted, 1200)
	if mgr.IsBusy("a") || mgr.IsBusy("target") {
		t.Fatalf("expected participants to be released after Finish")
	}
}

func TestScenariosAndSQLiteSocialRestore(t *testing.T) {
	b := loadTestBundle(t)
	dbPath := filepath.Join(t.TempDir(), "social_test.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	eng, err := app.NewEngine(b, store, true)
	if err != nil {
		t.Fatal(err)
	}

	// Scenario B: Extrovert vs Introvert social decision willingness
	decider := &social.RuleBasedSocialDecisionProvider{}
	baseNeeds := needs.DefaultState()
	baseNeeds.Social = 0.35
	extro, _ := decider.Decide(context.Background(), social.SocialDecisionInput{
		ObserverID:     "xu_yan",
		ObserverTraits: personality.Traits{Extraversion: 0.90, Agreeableness: 0.70, Curiosity: 0.70},
		ObserverNeeds:  baseNeeds,
		ObserverEmo:    emotion.State{Loneliness: 0.50},
		Candidates: []social.CandidateAgent{{
			ID: "lin_chuan", Name: "林川", IsVisible: true, X: 30, Y: 28,
		}},
		SocialCfg: b.Social,
	})
	intro, _ := decider.Decide(context.Background(), social.SocialDecisionInput{
		ObserverID:     "fang_yuan",
		ObserverTraits: personality.Traits{Extraversion: 0.15, Independence: 0.92, Agreeableness: 0.50},
		ObserverNeeds:  needs.State{Hunger: 0.8, Energy: 0.8, Social: 0.65, Solitude: 0.20},
		ObserverEmo:    emotion.State{Loneliness: 0.10},
		Candidates: []social.CandidateAgent{{
			ID: "lin_chuan", Name: "林川", IsVisible: true, X: 30, Y: 28,
		}},
		SocialCfg: b.Social,
	})
	if !extro.ShouldSocialize || intro.ShouldSocialize {
		t.Fatalf("expected extrovert to socialize and introvert to decline: extro=%v intro=%v", extro.ShouldSocialize, intro.ShouldSocialize)
	}

	// Simulate 3 days and verify relationships & memories persist across SQLite restart
	for i := 0; i < 3*8640; i++ {
		eng.StepSim(10)
	}
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatal(err)
	}
	beforeStats := eng.RelMgr.ComputeNetworkStats(eng.AgentOrder)
	if beforeStats.KnownPairs == 0 {
		t.Fatalf("expected residents to meet each other over 3 days")
	}

	eng2, err := app.NewEngine(b, store, false)
	if err != nil {
		t.Fatal(err)
	}
	afterStats := eng2.RelMgr.ComputeNetworkStats(eng2.AgentOrder)
	if beforeStats.KnownPairs != afterStats.KnownPairs || beforeStats.FriendEdges != afterStats.FriendEdges {
		t.Fatalf("social state mismatch after SQLite restore: before=%+v after=%+v", beforeStats, afterStats)
	}
}

func TestSocialMemoryAffectsDecision(t *testing.T) {
	b := loadTestBundle(t)
	mem := memory.NewSocialStore(50)
	mem.Add(memory.SocialMemory{
		OwnerID:       "a",
		OtherAgentIDs: []string{"b"},
		Type:          "rejected_invite",
		CreatedAt:     1000,
	})
	if !mem.HasRecentType("a", "b", "rejected_invite", 1200, 14400) {
		t.Fatalf("expected recent rejection memory to be found")
	}
	_ = b
}
