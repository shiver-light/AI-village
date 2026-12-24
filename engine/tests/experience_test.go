package tests

import (
	"fmt"
	"math"
	"path/filepath"
	"testing"
	"time"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/drives"
	"between-mountains/engine/internal/experience"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/storage"
)

func TestExperienceFivePreferencesAndChoiceConstraints(t *testing.T) {
	b := loadTestBundle(t)
	tr := personality.Traits{Openness: 0.7, Conscientiousness: 0.6, SelfEsteem: 0.6}
	db := drives.GenerateDriveBundle("a", 25, tr, 20261224, b.Drives, 0.7, 0.3)
	pr := experience.NewPreferenceRepresentation(db.Preferences)

	// Single-option or constrained choice must NOT update RevealedPreference
	experience.UpdateRevealedFromChoice(pr, experience.ChoiceRecord{
		ChoiceID: "c1", AgentID: "a", CandidateCount: 1, WasConstrained: false,
		PerceivedFeatures: map[string]float64{"Kindness": 0.95}, Timestamp: 1000,
	})
	if pr.Revealed["Kindness"].EvidenceCount != 0 {
		t.Fatalf("single-option choice should not be treated as revealed preference")
	}

	// Multi-option unconstrained choice DOES update RevealedPreference without overwriting Perceived
	beforePerceived := pr.Perceived["Kindness"].PreferredValue
	experience.UpdateRevealedFromChoice(pr, experience.ChoiceRecord{
		ChoiceID: "c2", AgentID: "a", CandidateCount: 4, AvailableTargets: 4, WasConstrained: false,
		PerceivedFeatures: map[string]float64{"Kindness": 0.95}, Timestamp: 1001,
	})
	if pr.Revealed["Kindness"].EvidenceCount != 1 || pr.Perceived["Kindness"].PreferredValue != beforePerceived {
		t.Fatalf("revealed preference failed or mutated perceived preference")
	}
}

func TestExperienceHedonicAdaptationRPEAndSelfDiscovery(t *testing.T) {
	b := loadTestBundle(t)
	tr := personality.Traits{Openness: 0.8, SelfEsteem: 0.6}
	db := drives.GenerateDriveBundle("a", 26, tr, 20261224, b.Drives, 0.7, 0.3)
	mgr := experience.NewManager(b.Experience)
	st := mgr.InitAgent("a", db.Preferences)

	// Initial Perceived preference for Kindness set low (0.25), while actual satisfying experiences have Kindness=0.90
	st.Preferences.Perceived["Kindness"].PreferredValue = 0.25
	st.Preferences.Experienced["Kindness"].PreferredValue = 0.50

	var firstLiking, lastLiking float64
	for i := 0; i < 8; i++ {
		rec := mgr.RecordExperience("a", "林川", 26, fmt.Sprintf("ev_%d", i), "SmallTalk", "morning", []string{"b"},
			map[string]float64{"Kindness": 0.90},
			0.80, 0.85, 0.85, 0.70, 0.80, 0.10, 0.1, 0.3, 0.85, 0.80, 0.15, 0.80, int64(1000+i*3600))
		if i == 0 {
			firstLiking = rec.ImmediateEval.Liking
		}
		lastLiking = rec.ImmediateEval.Liking
	}
	// Hedonic adaptation: repeated identical stimulus lowers extra liking while satisfaction remains high
	if lastLiking >= firstLiking {
		t.Fatalf("expected hedonic adaptation to lower repeated liking: first=%v last=%v", firstLiking, lastLiking)
	}

	// Self-discovery should detect discrepancy between Perceived(0.25) and Experienced(>0.50) and revise upward
	if len(st.Discoveries) == 0 {
		t.Fatalf("expected self-discovery candidate to trigger after repeated evidence")
	}
	if st.Preferences.Perceived["Kindness"].PreferredValue <= 0.25 {
		t.Fatalf("expected high-awareness agent to revise Perceived preference upward, got %v", st.Preferences.Perceived["Kindness"].PreferredValue)
	}

	// Idempotent duplicate event must NOT re-learn
	beforeLen := len(st.Experiences)
	mgr.RecordExperience("a", "林川", 26, "ev_0", "SmallTalk", "morning", []string{"b"},
		map[string]float64{"Kindness": 0.90}, 0.8, 0.85, 0.85, 0.7, 0.8, 0.1, 0.1, 0.3, 0.85, 0.8, 0.15, 0.8, 9999)
	if len(st.Experiences) != beforeLen {
		t.Fatalf("duplicate eventID should not create a second experience")
	}
}

func TestExperienceReappraisalCounterfactualAndSQLiteRestore(t *testing.T) {
	b := loadTestBundle(t)
	dbPath := filepath.Join(t.TempDir(), "exp_test.db")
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

	// Reappraise an existing experience without overwriting original ImmediateEval
	st1, _ := eng.ExpMgr.GetState("lin_chuan")
	if len(st1.Experiences) > 0 {
		ex := st1.Experiences[0]
		origLiking := ex.ImmediateEval.Liking
		ok := eng.ExpMgr.ReappraiseExperience("lin_chuan", ex.ExperienceID, "如今回想其实很有收获", "时间沉淀", 0.85, 0.8, 999999)
		if !ok || ex.ImmediateEval.Liking != origLiking || len(ex.Reappraisals) != 1 {
			t.Fatalf("reappraisal should append version without overwriting original evaluation")
		}
	}

	// Counterfactual regret
	reg := experience.ComputeCounterfactualRegret(0.85, 0.30, 0.80, 0.70, 0.75)
	if reg <= 0.15 {
		t.Fatalf("expected positive counterfactual regret, got %v", reg)
	}

	eng2, err := app.NewEngine(b, store, false)
	if err != nil {
		t.Fatal(err)
	}
	st2, _ := eng2.ExpMgr.GetState("lin_chuan")
	if len(st2.Experiences) != len(st1.Experiences) {
		t.Fatalf("experience count mismatch after SQLite restore: %d vs %d", len(st1.Experiences), len(st2.Experiences))
	}
}

func TestLargeScaleExperience100And1000Agents365Days(t *testing.T) {
	b := loadTestBundle(t)
	tr := personality.Traits{Openness: 0.6, Conscientiousness: 0.6, SelfEsteem: 0.6}
	db := drives.GenerateDriveBundle("tpl", 26, tr, 20261224, b.Drives, 0.6, 0.3)

	for _, nAgents := range []int{100, 500, 1000} {
		mgr := experience.NewManager(b.Experience)
		for i := 0; i < nAgents; i++ {
			id := fmt.Sprintf("ag_%d", i)
			mgr.InitAgent(id, db.Preferences)
			mgr.RecordExperience(id, id, 26, fmt.Sprintf("ev_%d", i), "SmallTalk", "morning", []string{"other"},
				map[string]float64{"Kindness": 0.75}, 0.6, 0.7, 0.7, 0.5, 0.65, 0.1, 0.0, 0.3, 0.6, 0.6, 0.3, 0.6, 1000)
		}
		start := time.Now()
		for d := 0; d < 365; d++ {
			mgr.StepDelayedAndDecay(86400, int64((d+2)*86400))
		}
		elapsed := time.Since(start)
		if math.IsNaN(elapsed.Seconds()) {
			t.Fatal("unreachable")
		}
		t.Logf("Experience %d agents x 365 days decay/delayed-eval: elapsed=%v", nAgents, elapsed)
	}
}
