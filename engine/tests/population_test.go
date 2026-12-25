package tests

import (
	"path/filepath"
	"testing"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/population"
	"between-mountains/engine/internal/storage"
)

func TestPopulationSizes6_10_12AndValidation(t *testing.T) {
	b := loadTestBundle(t)
	root := filepath.Join("..", "..")

	for _, size := range []int{6, 10, 12} {
		chars, err := population.GeneratePopulation(root, population.PopulationSpec{
			PopulationSize:             size,
			RandomSeed:                 20261224,
			RelationshipInitialization: "strangers",
			MemoryInitialization:       "empty",
			ResourceDistribution:       "balanced",
			PersonalityDistribution:    "diverse",
		})
		if err != nil {
			t.Fatalf("GeneratePopulation(%d): %v", size, err)
		}
		if len(chars) != size {
			t.Fatalf("expected %d chars, got %d", size, len(chars))
		}
		if err := population.ValidatePopulation(chars, b.Map); err != nil {
			t.Fatalf("ValidatePopulation(%d): %v", size, err)
		}
		if size == 10 {
			stats := population.ComputeTraitDistribution(chars)
			for _, st := range stats {
				t.Logf("Trait %-18s min=%.2f max=%.2f mean=%.3f stddev=%.3f", st.Trait, st.Min, st.Max, st.Mean, st.StdDev)
			}
		}
	}
}

func TestPopulationSeedReproducibility(t *testing.T) {
	root := filepath.Join("..", "..")
	c1, err := population.GeneratePopulation(root, population.PopulationSpec{PopulationSize: 10, RandomSeed: 42})
	if err != nil {
		t.Fatalf("seed 42: %v", err)
	}
	c2, err := population.GeneratePopulation(root, population.PopulationSpec{PopulationSize: 10, RandomSeed: 42})
	if err != nil {
		t.Fatalf("seed 42 repeat: %v", err)
	}
	c3, err := population.GeneratePopulation(root, population.PopulationSpec{PopulationSize: 10, RandomSeed: 99})
	if err != nil {
		t.Fatalf("seed 99: %v", err)
	}
	for i := range c1 {
		if c1[i].Personality != c2[i].Personality {
			t.Fatalf("same seed produced different personality at %d", i)
		}
	}
	diffCount := 0
	for i := range c1 {
		if c1[i].Personality != c3[i].Personality {
			diffCount++
		}
	}
	if diffCount == 0 {
		t.Fatalf("different seeds produced identical personalities")
	}
}

func TestPopulationInitialStrangersAndShortRunSimulation(t *testing.T) {
	b := loadTestBundle(t)
	root := filepath.Join("..", "..")
	chars, err := population.GeneratePopulation(root, population.PopulationSpec{
		PopulationSize:             10,
		RandomSeed:                 20261224,
		RelationshipInitialization: "strangers",
		MemoryInitialization:       "empty",
		ResourceDistribution:       "balanced",
		PersonalityDistribution:    "diverse",
	})
	if err != nil {
		t.Fatalf("GeneratePopulation: %v", err)
	}
	b.Characters = chars
	b.World.World.Population = len(chars)

	dbPath := filepath.Join(t.TempDir(), "pop10_sim.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer store.Close()

	eng, err := app.NewEngine(b, store, true)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}

	// Verify zero pre-existing relationships, attractions, or interaction memories
	if len(eng.Agents) != 10 {
		t.Fatalf("expected 10 agents, got %d", len(eng.Agents))
	}
	// Verify all 10*9 = 90 directed relationships start in uniform neutral Stranger state
	rels := eng.RelMgr.All()
	if len(rels) != 90 {
		t.Fatalf("expected 90 uniform stranger edges (10*9), got %d", len(rels))
	}
	for _, r := range rels {
		if r.InteractionCount != 0 || r.Familiarity != 0 || r.Affection != 0 || r.Trust != 0 || r.Attraction != 0 || r.Jealousy != 0 {
			t.Fatalf("non-neutral initial relationship %s->%s: %+v", r.SourceID, r.TargetID, r)
		}
	}
	if eng.RelCog.ActivePairCount() != 0 {
		t.Fatalf("expected 0 initial relcognition pairs, got %d", eng.RelCog.ActivePairCount())
	}
	if eng.AttrGraph.EdgeCount() != 0 {
		t.Fatalf("expected 0 initial attraction edges, got %d", eng.AttrGraph.EdgeCount())
	}
	if len(eng.MemStore.All()) != 0 {
		t.Fatalf("expected 0 initial interaction memories, got %d", len(eng.MemStore.All()))
	}

	// Run 2 simulated days headlessly
	rep := eng.RunHeadlessDays(2)
	if rep.OutOfBounds != 0 || rep.OnWaterOrWall != 0 || rep.ValueOutOfRange != 0 {
		t.Fatalf("simulation integrity failure: %+v", rep)
	}
	if len(eng.RelMgr.All()) == 0 {
		t.Fatalf("expected relationships to emerge naturally during 2-day simulation")
	}
	if len(eng.MemStore.All()) == 0 {
		t.Fatalf("expected social memories to be generated from real events")
	}
	t.Logf("2-day 10-agent simulation: events=%d rels=%d memories=%d attr_edges=%d relcog_pairs=%d",
		rep.TotalEvents, len(eng.RelMgr.All()), len(eng.MemStore.All()), eng.AttrGraph.EdgeCount(), eng.RelCog.ActivePairCount())

	// Save & Restore consistency check
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}
	eng2, err := app.NewEngine(b, store, false)
	if err != nil {
		t.Fatalf("NewEngine restore: %v", err)
	}
	if len(eng2.Agents) != 10 || len(eng2.RelMgr.All()) != len(eng.RelMgr.All()) {
		t.Fatalf("save/restore mismatch: agents=%d/%d rels=%d/%d", len(eng2.Agents), len(eng.Agents), len(eng2.RelMgr.All()), len(eng.RelMgr.All()))
	}
}
