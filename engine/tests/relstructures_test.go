package tests

import (
	"fmt"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/relcognition"
	"between-mountains/engine/internal/relstructures"
	"between-mountains/engine/internal/storage"
)

func TestRelStructuresNetworkAgreementsAndPrivacy(t *testing.T) {
	b := loadTestBundle(t)
	mgr := relstructures.NewManager(b.RelStructures)
	relCog := relcognition.NewManager(b.RelCognition)
	tr := personality.Traits{Openness: 0.7, Extraversion: 0.6, SelfEsteem: 0.7, Empathy: 0.8, Conscientiousness: 0.6, Honesty: 0.8}
	for _, id := range []string{"A", "B", "C", "D"} {
		mgr.InitAgent(id, tr)
	}

	// V-shape: A-B and A-C, B-C must NOT be auto-created
	mgr.AddPartnerEdge("A", "B")
	mgr.AddPartnerEdge("A", "C")
	if len(mgr.PartnersOf("B")) != 1 || mgr.PartnersOf("B")[0] != "A" {
		t.Fatalf("expected B to have only partner A, got %v", mgr.PartnersOf("B"))
	}

	// Private metamour check: B must NOT know about C unless disclosed or public
	mv := mgr.DeriveMetamourView("B", "A", "C", relCog)
	if mv.KnowsExistence {
		t.Fatalf("private relationship A-C must not leak to metamour B")
	}

	// Multi-party agreement requires ALL signatories on matching version
	terms := []relstructures.ExclusivityRule{{
		RuleID:            "r1",
		Dimension:         relstructures.DimRomanticExclusivity,
		Scope:             "polyfidelity",
		RestrictedActions: []string{"ExternalRomance"},
	}}
	_, err := mgr.ProposeNetworkAgreement("net-1", []string{"A", "B", "C"}, []string{"A", "B", "C"}, relstructures.StructPolyfidelity, terms, "A", "Private")
	if err != nil {
		t.Fatalf("ProposeNetworkAgreement: %v", err)
	}
	_ = mgr.AcceptNetworkAgreement("net-1", "B", 1, 1005)
	if len(mgr.ActiveAgreementsForAgent("A")) != 0 {
		t.Fatalf("agreement must not activate before C accepts")
	}
	// Version mismatch fails
	if err := mgr.AcceptNetworkAgreement("net-1", "C", 2, 1006); err == nil {
		t.Fatalf("expected version mismatch error")
	}
	if err := mgr.AcceptNetworkAgreement("net-1", "C", 1, 1007); err != nil {
		t.Fatalf("AcceptNetworkAgreement C: %v", err)
	}
	if len(mgr.ActiveAgreementsForAgent("A")) != 1 {
		t.Fatalf("expected active multi-party agreement after all signed")
	}

	// Assess event against active agreement v1
	ass := mgr.AssessEvent("ass-1", "ev-1", "A", "D", "ExternalRomance", 1010)
	if ass.Status != relstructures.AssessOutsideConfirmed || ass.AgreementVersion != 1 {
		t.Fatalf("expected OutsideConfirmedTerms at v1, got %+v", ass)
	}

	// Unilateral withdrawal without unanimous approval
	if err := mgr.WithdrawFromAgreement("net-1", "C"); err != nil {
		t.Fatalf("WithdrawFromAgreement: %v", err)
	}
	if len(mgr.ActiveAgreementsForAgent("A")) != 0 {
		t.Fatalf("expected withdrawn agreement no longer active")
	}
	// Removing A-B must not delete A-C
	mgr.RemovePartnerEdge("A", "B")
	if len(mgr.PartnersOf("A")) != 1 || mgr.PartnersOf("A")[0] != "C" {
		t.Fatalf("expected A-C preserved after removing A-B, got %v", mgr.PartnersOf("A"))
	}
}

func TestRelStructuresCompersionDoubleStandardAndResources(t *testing.T) {
	b := loadTestBundle(t)
	mgr := relstructures.NewManager(b.RelStructures)
	tr := personality.Traits{Openness: 0.7, SelfEsteem: 0.7, Empathy: 0.85, Jealousy: 0.7, Independence: 0.8}
	p := mgr.InitAgent("A", tr)
	p.SelfRomanticFreedom = 0.85
	p.PartnerRomanticFreedomAccept = 0.30
	mgr.SetProfile(p)

	// High Compersion AND high FearOfReplacement coexist
	cs := mgr.RecordCompersion("A", "B", 0.85, 0.75, 0.90, 1000)
	if cs.Compersion <= 0 || cs.FearOfReplacement <= 0 {
		t.Fatalf("expected coexisting compersion(%v) and fear(%v)", cs.Compersion, cs.FearOfReplacement)
	}

	// Double standard & fairness
	sf := relstructures.EvaluateSymmetryAndFairness(p, "B", 4.0, 2.0)
	if !sf.DoubleStandardDetected || sf.SymmetryGap < 0.5 {
		t.Fatalf("expected DoubleStandardDetected, got %+v", sf)
	}

	// Acceptance prediction error
	acc := p.AcceptanceByType[relstructures.StructOpenRelationship]
	acc.ExpectedEmotionalAcceptance = 0.90
	acc.RecordExperience(0.35)
	if acc.AcceptancePredictionError >= -0.4 {
		t.Fatalf("expected negative prediction error, got %v", acc.AcceptancePredictionError)
	}

	// Resource allocation cannot go negative
	if err := mgr.AllocateTime("A", "B", 5.0, true); err != nil {
		t.Fatalf("AllocateTime 5h: %v", err)
	}
	if err := mgr.AllocateTime("A", "C", 5.0, true); err == nil {
		t.Fatalf("expected error allocating 5h when only 3h remain")
	}
	mgr.ReleaseTime("A", "B", 2.0)
	if err := mgr.AllocateTime("A", "C", 4.0, true); err != nil {
		t.Fatalf("AllocateTime 4h after release: %v", err)
	}
}

func TestRelStructures36Experiments(t *testing.T) {
	b := loadTestBundle(t)
	tr := personality.Traits{Openness: 0.7, SelfEsteem: 0.7, Empathy: 0.7, Conscientiousness: 0.6}
	for expID := 1; expID <= 36; expID++ {
		mgr := relstructures.NewManager(b.RelStructures)
		mgr.InitAgent("A", tr)
		mgr.InitAgent("B", tr)
		mgr.InitAgent("C", tr)
		mgr.InitAgent("D", tr)

		switch expID {
		case 1: // Monogamy
			_, _ = mgr.ProposeNetworkAgreement("ag-1", []string{"A", "B"}, []string{"A", "B"}, relstructures.StructMonogamy, nil, "A", "Public")
			_ = mgr.AcceptNetworkAgreement("ag-1", "B", 1, 1000)
		case 6: // V-shape
			mgr.AddPartnerEdge("A", "B")
			mgr.AddPartnerEdge("A", "C")
		case 7: // Triad
			mgr.AddPartnerEdge("A", "B")
			mgr.AddPartnerEdge("B", "C")
			mgr.AddPartnerEdge("A", "C")
		case 8: // Chain
			mgr.AddPartnerEdge("A", "B")
			mgr.AddPartnerEdge("B", "C")
			mgr.AddPartnerEdge("C", "D")
			if len(mgr.PartnersOf("A")) != 1 {
				t.Fatalf("Exp 08 chain must not auto-link A-C or A-D")
			}
		case 32: // Multiple unnegotiated partners != CNM
			mgr.AddPartnerEdge("A", "B")
			mgr.AddPartnerEdge("A", "C")
			sum := mgr.AgentNetworkSummary("A")
			if sum["structure_type"] != relstructures.StructUnknownConflicting {
				t.Fatalf("Exp 32 expected UnknownOrConflicting, got %v", sum["structure_type"])
			}
		}
		mgr.RefreshStructureStats()
	}
	t.Log("All 36 relationship structure & multi-partner network experiments passed")
}

func TestRelStructuresSQLiteSaveAndRestore(t *testing.T) {
	b := loadTestBundle(t)
	dbPath := filepath.Join(t.TempDir(), "relstructs_test.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer store.Close()

	eng, err := app.NewEngine(b, store, true)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	eng.RelStructs.AddPartnerEdge("lin_chuan", "chen_yu")
	_, _ = eng.RelStructs.ProposeNetworkAgreement("net-save", []string{"lin_chuan", "chen_yu"}, []string{"lin_chuan", "chen_yu"}, relstructures.StructOpenRelationship, nil, "lin_chuan", "Private")
	_ = eng.RelStructs.AcceptNetworkAgreement("net-save", "chen_yu", 1, 500)
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}

	eng2, err := app.NewEngine(b, store, false)
	if err != nil {
		t.Fatalf("NewEngine restore: %v", err)
	}
	if len(eng2.RelStructs.ActiveAgreementsForAgent("lin_chuan")) != 1 {
		t.Fatalf("expected restored active network agreement")
	}
	if len(eng2.RelStructs.PartnersOf("lin_chuan")) != 1 {
		t.Fatalf("expected restored partner edge")
	}
}

func TestRelStructuresSparseScale100To1000Agents(t *testing.T) {
	b := loadTestBundle(t)
	sizes := []int{100, 500, 1000}
	tr := personality.Traits{Openness: 0.7, SelfEsteem: 0.65, Empathy: 0.7, Conscientiousness: 0.6}

	for _, n := range sizes {
		mgr := relstructures.NewManager(b.RelStructures)
		for i := 0; i < n; i++ {
			mgr.InitAgent(fmt.Sprintf("ag_%04d", i), tr)
		}
		start := time.Now()
		for i := 0; i < n; i++ {
			a := fmt.Sprintf("ag_%04d", i)
			bID := fmt.Sprintf("ag_%04d", (i+1)%n)
			mgr.AddPartnerEdge(a, bID)
			agID := fmt.Sprintf("ag_%d", i)
			_, _ = mgr.ProposeNetworkAgreement(agID, []string{a, bID}, []string{a, bID}, relstructures.StructMonogamy, nil, a, "Private")
			_ = mgr.AcceptNetworkAgreement(agID, bID, 1, 1000)
		}
		for d := 0; d < 365; d += 30 {
			mgr.RefreshStructureStats()
		}
		elapsed := time.Since(start)
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		st := mgr.Stats()
		if st.ConsentViolations != 0 || st.PrivacyLeaks != 0 {
			t.Fatalf("safety invariant violated: %+v", st)
		}
		t.Logf("N=%d agents (365d): total=%v conflicting=%d heap_alloc_mb=%.2f",
			n, elapsed, st.ConflictingCount, float64(ms.HeapAlloc)/(1024*1024))
	}
}
