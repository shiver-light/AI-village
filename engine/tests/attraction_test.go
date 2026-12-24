package tests

import (
	"fmt"
	"math"
	"path/filepath"
	"testing"
	"time"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/attraction"
	"between-mountains/engine/internal/drives"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/storage"
)

func TestAttractionAsymmetryAnd7DIndependence(t *testing.T) {
	b := loadTestBundle(t)
	g := attraction.NewSparseGraph(b.Attraction)
	tr := personality.Traits{Openness: 0.7, Extraversion: 0.6, Agreeableness: 0.7, SelfEsteem: 0.6}
	obsBundle := drives.GenerateDriveBundle("a", 26, tr, 20261224, b.Drives, 0.7, 0.2)
	obsBundle.Identity.GenderIdentity = drives.GenderMale
	obsBundle.Identity.SexualAttraction = drives.AttractionSpectrum{Female: 0.90, Male: 0.10, Known: true}
	obsBundle.Identity.RomanticAttraction = drives.AttractionSpectrum{Female: 0.90, Male: 0.10, Known: true}

	// Exp 03: A's preference matches B, B has no attraction record to A
	stAB := g.GetOrCreateAttraction("a", "b", drives.GenderFemale, true, true, 1000)
	attraction.ProcessEncounter(stAB, attraction.ObserverContext{
		ObserverID: "a", IsAdult: true, Traits: tr, DriveBundle: obsBundle,
		Psych: drives.PsychContext{SelfEsteem: 0.6}, ValueSimilarity: 0.85,
	}, attraction.InteractionSignal{
		EventID: "enc1", IsPositive: true, IsMeaningful: true, ObservedReciprocity: 0.7,
		EmotionalIntensity: 0.6, EmotionalValence: 0.6, DurationSeconds: 1800,
		ObservedTraits: map[string]float64{"Kindness": 0.85, "Understanding": 0.85, "AppearanceStyle": 0.80},
		TraitReliability: 0.7, WorldTime: 1000,
	}, b.Attraction)

	if stAB.Dim("Romantic") <= 0.04 || stAB.Dim("Social") <= 0.1 {
		t.Fatalf("expected A->B attraction to grow, got rom=%v soc=%v", stAB.Dim("Romantic"), stAB.Dim("Social"))
	}
	if _, ok := g.GetAttraction("b", "a"); ok {
		t.Fatalf("A->B attraction must NOT auto-create B->A")
	}

	// Exp 06: High Romantic, Low Sexual (asexual spectrum)
	obsBundle.Identity.SexualAttraction = drives.AttractionSpectrum{Female: 0.05, Male: 0.05, Known: true}
	stAC := g.GetOrCreateAttraction("a", "c", drives.GenderFemale, true, true, 1000)
	attraction.ProcessEncounter(stAC, attraction.ObserverContext{
		ObserverID: "a", IsAdult: true, Traits: tr, DriveBundle: obsBundle,
		Psych: drives.PsychContext{SelfEsteem: 0.6}, ValueSimilarity: 0.90,
	}, attraction.InteractionSignal{
		EventID: "enc2", IsPositive: true, IsMeaningful: true, DurationSeconds: 3600,
		ObservedTraits: map[string]float64{"Kindness": 0.90, "Understanding": 0.90},
		TraitReliability: 0.8, WorldTime: 1000,
	}, b.Attraction)
	if stAC.Dim("Romantic") <= stAC.Dim("Sexual")*2.0 {
		t.Fatalf("expected high romantic (%v) >> low sexual (%v)", stAC.Dim("Romantic"), stAC.Dim("Sexual"))
	}
}

func TestAttractionCognitiveIsolationAndIdealization(t *testing.T) {
	b := loadTestBundle(t)
	g := attraction.NewSparseGraph(b.Attraction)
	tr := personality.Traits{Openness: 0.85, Extraversion: 0.5, SelfEsteem: 0.55}
	obsBundle := drives.GenerateDriveBundle("a", 25, tr, 20261224, b.Drives, 0.6, 0.3)

	// Exp 12: Initial positive encounter -> Idealization fills unknown traits; later negative evidence corrects perception
	st := g.GetOrCreateAttraction("a", "b", drives.GenderFemale, true, true, 1000)
	attraction.ProcessEncounter(st, attraction.ObserverContext{
		ObserverID: "a", IsAdult: true, Traits: tr, DriveBundle: obsBundle,
	}, attraction.InteractionSignal{
		EventID: "e1", IsPositive: true, DurationSeconds: 600,
		ObservedTraits: map[string]float64{"Kindness": 0.85}, TraitReliability: 0.4, WorldTime: 1000,
	}, b.Attraction)
	initialIdeal := st.Idealization
	if initialIdeal <= 0 {
		t.Fatalf("expected positive idealization under high uncertainty, got %v", initialIdeal)
	}

	// Deduplication: same EventID "e1" must NOT update Kindness a second time
	if st.Perceived.ObserveTrait("e1", "Kindness", 0.10, 0.9, "rumor", 1001) {
		t.Fatalf("same eventID should be deduplicated")
	}

	// New direct evidence reveals lower Kindness & conflict -> perception updates and idealization drops
	attraction.ProcessEncounter(st, attraction.ObserverContext{
		ObserverID: "a", IsAdult: true, Traits: tr, DriveBundle: obsBundle,
	}, attraction.InteractionSignal{
		EventID: "e2", IsNegative: true, DurationSeconds: 1200,
		ObservedTraits: map[string]float64{"Kindness": 0.25, "Honesty": 0.30, "Understanding": 0.25, "EmotionalSafety": 0.20},
		TraitReliability: 0.85, WorldTime: 2000,
	}, b.Attraction)
	if st.Perceived.PerceivedTraits["Kindness"].EstimatedValue >= 0.80 {
		t.Fatalf("expected Kindness estimate to drop after new negative evidence, got %v", st.Perceived.PerceivedTraits["Kindness"].EstimatedValue)
	}
}

func TestAttractionMinorGuardDecayAndApproachAvoidConflict(t *testing.T) {
	b := loadTestBundle(t)
	g := attraction.NewSparseGraph(b.Attraction)
	tr := personality.Traits{Openness: 0.7, SelfEsteem: 0.4, Neuroticism: 0.75}
	obsBundle := drives.GenerateDriveBundle("a", 25, tr, 20261224, b.Drives, 0.4, 0.8)

	// Minor target -> Sexual attraction must remain 0
	stMinor := g.GetOrCreateAttraction("a", "minor", drives.GenderFemale, true, false, 1000)
	attraction.ProcessEncounter(stMinor, attraction.ObserverContext{
		ObserverID: "a", IsAdult: true, Traits: tr, DriveBundle: obsBundle,
	}, attraction.InteractionSignal{
		EventID: "m1", IsPositive: true, DurationSeconds: 1800,
		ObservedTraits: map[string]float64{"AppearanceStyle": 0.95}, TraitReliability: 0.8, WorldTime: 1000,
	}, b.Attraction)
	if stMinor.Dim("Sexual") != 0 {
		t.Fatalf("minor target must have Sexual attraction = 0, got %v", stMinor.Dim("Sexual"))
	}

	// Exp 18: High attraction + high rejection sensitivity -> ApproachAvoidConflict > 0
	stAdult := g.GetOrCreateAttraction("a", "b", drives.GenderFemale, true, true, 1000)
	attraction.ProcessEncounter(stAdult, attraction.ObserverContext{
		ObserverID: "a", IsAdult: true, Traits: tr, DriveBundle: obsBundle,
		Psych: drives.PsychContext{RejectionSensitivity: 0.85, Shame: 0.4},
	}, attraction.InteractionSignal{
		EventID: "ad1", IsPositive: true, IsRejection: true, DurationSeconds: 1200,
		ObservedTraits: map[string]float64{"AppearanceStyle": 0.90, "Kindness": 0.80}, TraitReliability: 0.7, WorldTime: 1000,
	}, b.Attraction)
	if stAdult.ApproachAvoidConflict <= 0.05 {
		t.Fatalf("expected ApproachAvoidConflict > 0.05, got %v", stAdult.ApproachAvoidConflict)
	}

	// Decay over 30 days reduces attraction
	beforeSoc := stAdult.Dim("Social")
	g.StepDecayAll(30*86400, 30*86400+1000)
	if stAdult.Dim("Social") >= beforeSoc {
		t.Fatalf("expected Social attraction to decay over 30 days: %v -> %v", beforeSoc, stAdult.Dim("Social"))
	}
}

func TestAttractionSQLiteSaveRestore(t *testing.T) {
	b := loadTestBundle(t)
	dbPath := filepath.Join(t.TempDir(), "attr_test.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	eng, _ := app.NewEngine(b, store, true)
	for i := 0; i < 3*8640; i++ {
		eng.StepSim(10)
	}
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatal(err)
	}
	beforeEdges := eng.AttrGraph.EdgeCount()
	if beforeEdges == 0 {
		t.Fatalf("expected sparse attraction edges to form over 3 days")
	}

	eng2, err := app.NewEngine(b, store, false)
	if err != nil {
		t.Fatal(err)
	}
	if eng2.AttrGraph.EdgeCount() != beforeEdges {
		t.Fatalf("attraction edge count mismatch after SQLite restore: %d vs %d", beforeEdges, eng2.AttrGraph.EdgeCount())
	}
}

func TestLargeScaleAttractionSparseGraph100And1000Agents(t *testing.T) {
	b := loadTestBundle(t)
	tr := personality.Traits{Openness: 0.65, Conscientiousness: 0.6, Extraversion: 0.6, Agreeableness: 0.65, SelfEsteem: 0.55}
	obsBundle := drives.GenerateDriveBundle("obs", 27, tr, 20261224, b.Drives, 0.6, 0.3)

	for _, nAgents := range []int{100, 500, 1000} {
		g := attraction.NewSparseGraph(b.Attraction)
		// Each agent has ~6 active sparse ties (O(E_active), NOT N^2)
		start := time.Now()
		for i := 0; i < nAgents; i++ {
			obsID := fmt.Sprintf("ag_%d", i)
			for k := 1; k <= 6; k++ {
				tgtID := fmt.Sprintf("ag_%d", (i+k)%nAgents)
				st := g.GetOrCreateAttraction(obsID, tgtID, drives.GenderFemale, true, true, 1000)
				attraction.ProcessEncounter(st, attraction.ObserverContext{
					ObserverID: obsID, IsAdult: true, Traits: tr, DriveBundle: obsBundle, ValueSimilarity: 0.6,
				}, attraction.InteractionSignal{
					EventID: fmt.Sprintf("ev_%d_%d", i, k), IsPositive: true, DurationSeconds: 600,
					ObservedTraits: map[string]float64{"Kindness": 0.7, "AppearanceStyle": 0.65}, TraitReliability: 0.6, WorldTime: 1000,
				}, b.Attraction)
			}
		}
		// Step 30 days of decay across sparse edges
		for d := 0; d < 30; d++ {
			g.StepDecayAll(86400, int64((d+2)*86400))
		}
		elapsed := time.Since(start)
		if g.EdgeCount() != nAgents*6 {
			t.Fatalf("unexpected sparse edge count: %d", g.EdgeCount())
		}
		for _, st := range g.AllStates() {
			for _, dn := range attraction.SevenDimensions {
				v := st.Dim(dn)
				if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 1 {
					t.Fatalf("invalid attraction value %s: %v", dn, v)
				}
			}
		}
		t.Logf("Sparse Attraction %d agents (%d edges) x 30 days: elapsed=%v", nAgents, g.EdgeCount(), elapsed)
	}
}
