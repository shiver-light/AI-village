package tests

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/relcognition"
	"between-mountains/engine/internal/storage"
)

func loadRelCogConfig(t *testing.T) config.RelCognitionConfig {
	t.Helper()
	b, err := config.LoadAll(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	return b.RelCognition
}

func TestRelCognitionPairAsymmetryAndDeduplication(t *testing.T) {
	cfg := loadRelCogConfig(t)
	mgr := relcognition.NewManager(cfg)

	now := int64(10000)
	p1 := mgr.GetOrCreatePair("lin_chuan", "chen_yu", now)
	p2 := mgr.GetOrCreatePair("chen_yu", "lin_chuan", now)
	if p1 != p2 || p1.PairID != relcognition.PairKey("lin_chuan", "chen_yu") {
		t.Fatalf("expected canonical unordered pair pointer, got %v vs %v", p1, p2)
	}

	// Record interaction where Lin Chuan has high romantic attraction but Chen Yu has 0
	linAttr := relcognition.AttractionSnapshot{Romantic: 0.85, Social: 0.70}
	chenAttr := relcognition.AttractionSnapshot{Romantic: 0.05, Social: 0.40}
	mgr.RecordSharedInteraction("ev-1", "lin_chuan", "chen_yu", "explicit_expression", "romance", 0.8, 0.75, linAttr, chenAttr, now+60)
	// Duplicate eventID must be deduplicated
	mgr.RecordSharedInteraction("ev-1", "lin_chuan", "chen_yu", "explicit_expression", "romance", 0.8, 0.75, linAttr, chenAttr, now+60)

	if len(p1.SharedEvents) != 1 {
		t.Fatalf("expected 1 deduplicated shared event, got %d", len(p1.SharedEvents))
	}
	dirLin, _ := mgr.GetDirection("lin_chuan", "chen_yu")
	dirChen, _ := mgr.GetDirection("chen_yu", "lin_chuan")
	if len(dirLin.EvidenceLog) != 1 || len(dirChen.EvidenceLog) != 1 {
		t.Fatalf("expected 1 evidence log entry per direction, got %d / %d", len(dirLin.EvidenceLog), len(dirChen.EvidenceLog))
	}
	if dirLin.Identity.HasRomantic(relcognition.RomanticInterested) == dirChen.Identity.HasRomantic(relcognition.RomanticInterested) {
		t.Fatalf("expected asymmetric romantic interest, lin=%v chen=%v",
			dirLin.Identity.HasRomantic(relcognition.RomanticInterested),
			dirChen.Identity.HasRomantic(relcognition.RomanticInterested))
	}
}

func TestRelCognitionAgreementStateMachineAndHistory(t *testing.T) {
	cfg := loadRelCogConfig(t)
	mgr := relcognition.NewManager(cfg)
	now := int64(20000)

	ag, err := mgr.ProposeAgreement("ag-1", "RomanticPartner", "lin_chuan", "chen_yu", []string{"exclusivity"}, true, "private", now)
	if err != nil {
		t.Fatalf("ProposeAgreement: %v", err)
	}
	if ag.Status != relcognition.AgreementAcceptedByOne {
		t.Fatalf("expected AcceptedByOne, got %s", ag.Status)
	}

	// Wrong version must fail
	if err := mgr.AcceptAgreement("lin_chuan", "chen_yu", "ag-1", 99, now+10); err == nil {
		t.Fatalf("expected version mismatch error")
	}
	// Proposer cannot self-accept
	if err := mgr.AcceptAgreement("lin_chuan", "lin_chuan", "ag-1", 1, now+10); err == nil {
		t.Fatalf("expected unauthorized responder error")
	}

	// Valid mutual confirmation
	if err := mgr.AcceptAgreement("lin_chuan", "chen_yu", "ag-1", 1, now+20); err != nil {
		t.Fatalf("AcceptAgreement: %v", err)
	}
	dirLin, _ := mgr.GetDirection("lin_chuan", "chen_yu")
	if !dirLin.Identity.HasRomantic(relcognition.RomanticPartner) {
		t.Fatalf("expected RomanticPartner after mutual confirmation")
	}

	// Unilateral revocation without partner approval must succeed and preserve Historical identity
	if err := mgr.RevokeAgreement("lin_chuan", "chen_yu", "ag-1", "chen_yu", now+100); err != nil {
		t.Fatalf("RevokeAgreement: %v", err)
	}
	if !dirLin.Identity.HasHistorical(relcognition.HistFormerPartner) {
		t.Fatalf("expected HistFormerPartner preserved after revocation")
	}
}

func TestRelCognitionBoundaryNeverOverriddenByAttraction(t *testing.T) {
	cfg := loadRelCogConfig(t)
	mgr := relcognition.NewManager(cfg)

	mgr.AddBoundary(relcognition.PersonalRelationshipBoundary{
		OwnerID:      "chen_yu",
		TargetID:     "lin_chuan",
		BoundaryType: "NoRomanticAdvances",
		Severity:     0.90,
		Visibility:   relcognition.BoundaryExpressed,
		UpdatedAt:    1000,
	})

	ok, reason := mgr.CheckActionAllowed("lin_chuan", "chen_yu", "Flirt")
	if ok {
		t.Fatalf("expected Flirt to be blocked by NoRomanticAdvances boundary")
	}
	if reason == "" {
		t.Fatalf("expected non-empty block reason")
	}
	okChat, _ := mgr.CheckActionAllowed("lin_chuan", "chen_yu", "SmallTalk")
	if !okChat {
		t.Fatalf("expected SmallTalk to remain allowed")
	}
}

func TestRelCognitionFourLayersAndPluralisticIgnorance(t *testing.T) {
	cfg := loadRelCogConfig(t)
	mgr := relcognition.NewManager(cfg)
	now := int64(50000)

	// Both agents care deeply internally, but both have high rejection sensitivity -> underestimate other
	highRej := relcognition.DefaultSchemaProfile("lin_chuan", cfg)
	highRej.RejectionSensitivity = 0.95
	highRej.WishfulThinkingTendency = 0.0
	highRej.ProjectionTendency = 0.0
	mgr.SetSchema(highRej)
	highRejB := highRej
	highRejB.AgentID = "chen_yu"
	mgr.SetSchema(highRejB)

	pair := mgr.GetOrCreatePair("lin_chuan", "chen_yu", now)
	pair.DirectionAtoB.Dimensions.EmotionalCloseness = 0.70
	pair.DirectionBtoA.Dimensions.EmotionalCloseness = 0.70
	pair.DirectionAtoB.Dimensions.EmotionalSafety = 0.10
	pair.DirectionBtoA.Dimensions.EmotionalSafety = 0.10

	mgr.RecordSharedInteraction("ev-pi", "lin_chuan", "chen_yu", "direct_conversation", "friend", 0.15, 0.4,
		relcognition.AttractionSnapshot{Romantic: 0.75}, relcognition.AttractionSnapshot{Romantic: 0.75}, now+60)

	mgr.RecordThirdPartyObservation("su_qing", "lin_chuan", "chen_yu", "Friend", 0.35, now+120)
	rep := mgr.GetRepresentation("lin_chuan", "chen_yu")
	if rep == nil || len(rep.ThirdPartyBeliefs) != 1 || rep.ThirdPartyBeliefs[0].ThirdPartyID != "su_qing" {
		t.Fatalf("expected sparse third-party belief from su_qing, got %+v", rep)
	}
	if !pair.Discrepancy.PluralisticIgnorance {
		t.Fatalf("expected PluralisticIgnorance=true when both care >=0.45 but underestimate target affection (%v, %v)",
			pair.DirectionAtoB.MetaPerception.BelievedTargetAffection,
			pair.DirectionBtoA.MetaPerception.BelievedTargetAffection)
	}
}

func TestRelCognitionSQLiteSaveAndRestore(t *testing.T) {
	b, err := config.LoadAll(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	dbPath := filepath.Join(t.TempDir(), "relcog_test.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer store.Close()

	eng, err := app.NewEngine(b, store, true)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	eng.RelCog.AddBoundary(relcognition.PersonalRelationshipBoundary{
		OwnerID:      "chen_yu",
		TargetID:     "*",
		BoundaryType: "PersonalSpace",
		Severity:     0.8,
		Visibility:   relcognition.BoundaryExpressed,
		UpdatedAt:    100,
	})
	eng.RelCog.RecordSharedInteraction("ev-save", "lin_chuan", "chen_yu", "emotional_support", "trust", 0.7, 0.8,
		relcognition.AttractionSnapshot{Social: 0.7}, relcognition.AttractionSnapshot{Social: 0.6}, 200)
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}

	// Restore into a fresh engine from the same SQLite DB
	eng2, err := app.NewEngine(b, store, false)
	if err != nil {
		t.Fatalf("NewEngine restore: %v", err)
	}
	bounds := eng2.RelCog.GetBoundaries("chen_yu")
	if len(bounds) != 1 || bounds[0].BoundaryType != "PersonalSpace" {
		t.Fatalf("expected restored boundary, got %+v", bounds)
	}
	if _, ok := eng2.RelCog.GetPair("lin_chuan", "chen_yu"); !ok {
		t.Fatalf("expected restored pair lin_chuan|chen_yu")
	}
}

func TestRelCognitionSparseScale100To1000Agents(t *testing.T) {
	cfg := loadRelCogConfig(t)
	sizes := []int{100, 500, 1000}
	for _, n := range sizes {
		mgr := relcognition.NewManager(cfg)
		start := time.Now()
		// Each agent interacts with ~4 neighbors (sparse social network, O(N) edges, NOT O(N^2))
		for i := 0; i < n; i++ {
			a := fmt.Sprintf("agent_%04d", i)
			for k := 1; k <= 2; k++ {
				b := fmt.Sprintf("agent_%04d", (i+k)%n)
				evID := fmt.Sprintf("ev_%d_%d", i, k)
				mgr.RecordSharedInteraction(evID, a, b, "direct_conversation", "friend", 0.5, 0.5,
					relcognition.AttractionSnapshot{Social: 0.6}, relcognition.AttractionSnapshot{Social: 0.5}, 1000)
			}
		}
		// Simulate 30 days (hourly decay) and 365 days (daily decay)
		for d := 0; d < 30; d++ {
			mgr.StepDecay(24.0, int64(1000+d*86400))
		}
		for d := 30; d < 365; d += 5 {
			mgr.StepDecay(120.0, int64(1000+d*86400))
		}
		elapsed := time.Since(start)
		maxPossible := n * (n - 1) / 2
		active := mgr.ActivePairCount()
		if active >= maxPossible/2 {
			t.Fatalf("expected sparse graph for N=%d, got active=%d / max=%d", n, active, maxPossible)
		}
		t.Logf("N=%d agents: active_pairs=%d (max=%d), 365d sparse simulation took %v", n, active, maxPossible, elapsed)
	}
}
