package tests

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/audit"
	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/goals"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/storage"
)

func TestGoalHierarchyEvidenceAndDeduplication(t *testing.T) {
	b := loadTenStrangersBaselineBundle(t)
	mgr := goals.NewManager(b.Goals)
	locs := []string{"square", "library", "market", "tea_house", "forest_north"}
	mgr.InitAgent("P01", "摄影师", []string{"摄影", "徒步"}, personality.Traits{Openness: 0.8, Curiosity: 0.85, Conscientiousness: 0.8}, "house_01", "square", locs, "旧目标文本", 1000)

	v := mgr.ForAgent("P01")
	if len(v.LifeGoals) != 1 || len(v.Projects) < 1 || len(v.Tasks) < 3 {
		t.Fatalf("expected initialized hierarchy, got lg=%d prj=%d tsk=%d", len(v.LifeGoals), len(v.Projects), len(v.Tasks))
	}
	// Creating goal must not fabricate progress
	if v.Projects[0].Progress != 0 || len(v.Artifacts) != 0 {
		t.Fatalf("expected 0 initial progress and 0 artifacts, got prog=%v art=%d", v.Projects[0].Progress, len(v.Artifacts))
	}

	// Interrupted task records only effective duration, does not complete
	firstTask := v.Tasks[0]
	rInt := mgr.OnActionProgressOrComplete("P01", firstTask.ID, "act_1", "ev_1", firstTask.TargetLocationID, 200, true, 2000)
	if rInt.TaskCompleted || firstTask.CompletedDuration != 200 {
		t.Fatalf("interrupted task should keep 200s without completing: %+v", rInt)
	}

	// Complete task with real duration
	rDone := mgr.OnActionProgressOrComplete("P01", firstTask.ID, "act_2", "ev_2", firstTask.TargetLocationID, 1500, false, 4000)
	if !rDone.TaskCompleted || rDone.EvidenceID == "" || rDone.ArtifactID == "" {
		t.Fatalf("expected task completion with evidence and artifact, got %+v", rDone)
	}

	// Duplicate actionInstanceID must not count twice
	rDup := mgr.OnActionProgressOrComplete("P01", firstTask.ID, "act_2", "ev_2", firstTask.TargetLocationID, 1500, false, 4500)
	if rDup.TaskCompleted {
		t.Fatalf("completed task must not complete twice")
	}

	// Suspend and Resume preserves progress
	prjID := v.Projects[0].ID
	progBefore := v.Projects[0].Progress
	if !mgr.SuspendGoal(prjID, "temp_pause", 5000) {
		t.Fatal("suspend failed")
	}
	if !mgr.ResumeGoal(prjID, 6000) {
		t.Fatal("resume failed")
	}
	if mgr.ForAgent("P01").Projects[0].Progress != progBefore {
		t.Fatalf("suspend/resume altered progress")
	}
}

func TestGoalExplorationNoveltyNoInflation(t *testing.T) {
	b := loadTenStrangersBaselineBundle(t)
	mgr := goals.NewManager(b.Goals)
	locs := []string{"square", "square", "square", "square"} // same location repeated
	mgr.InitAgent("P06", "户外教练", []string{"攀岩", "徒步"}, personality.Traits{Curiosity: 0.9, Independence: 0.9}, "house_06", "forest_north", locs, "", 1000)

	v := mgr.ForAgent("P06")
	t0 := v.Tasks[0]
	t1 := v.Tasks[1]
	r0 := mgr.OnActionProgressOrComplete("P06", t0.ID, "a0", "e0", "square", 1800, false, 3000)
	r1 := mgr.OnActionProgressOrComplete("P06", t1.ID, "a1", "e1", "square", 1800, false, 5000)
	if r0.EvidenceID == "" {
		t.Fatal("first discovery of square should produce evidence")
	}
	if r1.EvidenceID != "" {
		t.Fatalf("revisiting already-discovered square must not produce new discovery evidence, got %s", r1.EvidenceID)
	}
}

func TestGoalSQLitePersistenceAndNoDoubleReward(t *testing.T) {
	b := loadTenStrangersBaselineBundle(t)
	dbPath := filepath.Join(t.TempDir(), "goals.db")
	st, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	eng, err := app.NewEngine(b, st, true)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 96; i++ { // 1 day
		eng.StepSim(900)
	}
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatal(err)
	}
	beforeStats := eng.Goals.WorldStats()
	st.Close()

	st2, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer st2.Close()
	eng2, err := app.NewEngine(b, st2, false)
	if err != nil {
		t.Fatal(err)
	}
	afterStats := eng2.Goals.WorldStats()
	if beforeStats.UniqueEvidenceCount != afterStats.UniqueEvidenceCount || beforeStats.CompletedTasks != afterStats.CompletedTasks {
		t.Fatalf("restored goal stats mismatch: before=%+v after=%+v", beforeStats, afterStats)
	}
}

func TestGoalExperimentsAtoE(t *testing.T) {
	// Experiment A: 10 agents, 30 days, LLM off, Courtship disabled -> real tasks, artifacts, survival maintained
	bA := loadTenStrangersBaselineBundle(t)
	bA.Courtship.Enabled = false
	engA, err := app.NewEngine(bA, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	for d := 0; d < 30; d++ {
		for s := 0; s < 24*4; s++ {
			engA.StepSim(900)
		}
	}
	wsA := engA.Goals.WorldStats()
	t.Logf("Experiment A (30d, courtship off): goals=%d completed_goals=%d tasks=%d/%d artifacts=%d completed_art=%d evidence=%d",
		wsA.TotalGoals, wsA.CompletedGoals, wsA.CompletedTasks, wsA.TotalTasks, wsA.TotalArtifacts, wsA.CompletedArtifacts, wsA.UniqueEvidenceCount)
	if wsA.CompletedTasks == 0 || wsA.TotalArtifacts == 0 || wsA.UniqueEvidenceCount == 0 {
		t.Fatalf("expected real task completions and artifacts in Experiment A, got %+v", wsA)
	}
	for _, id := range engA.AgentOrder {
		ag := engA.Agents[id]
		if ag.Stats.EatCount == 0 || ag.Stats.SleepSeconds == 0 {
			t.Fatalf("agent %s neglected survival needs: eat=%d sleep=%d", id, ag.Stats.EatCount, ag.Stats.SleepSeconds)
		}
	}

	// Log 3 multi-day trace examples
	logged := 0
	for _, id := range engA.AgentOrder {
		gv := engA.Goals.ForAgent(id)
		if len(gv.Traces) > 0 && logged < 3 {
			t.Logf("Trace sample [%s]: %d traces, first=%+v, last=%+v", id, len(gv.Traces), gv.Traces[0], gv.Traces[len(gv.Traces)-1])
			logged++
		}
	}

	// Experiment B: Paired ablation (Goals enabled vs Goals disabled, 30 days)
	bB := loadTenStrangersBaselineBundle(t)
	bB.Courtship.Enabled = false
	bB.Goals.Enabled = false
	engB, _ := app.NewEngine(bB, nil, true)
	for d := 0; d < 30; d++ {
		for s := 0; s < 24*4; s++ {
			engB.StepSim(900)
		}
	}
	wsB := engB.Goals.WorldStats()
	if wsB.CompletedTasks != 0 || wsB.TotalArtifacts != 0 {
		t.Fatalf("expected 0 goal tasks/artifacts when Goals disabled, got %+v", wsB)
	}
	t.Logf("Experiment B Ablation: Goals=ON tasks=%d art=%d | Goals=OFF tasks=%d art=%d",
		wsA.CompletedTasks, wsA.TotalArtifacts, wsB.CompletedTasks, wsB.TotalArtifacts)

	// Experiment C: Same personality, different goal templates -> different action types & locations
	mgrC := goals.NewManager(bA.Goals)
	sameP := personality.Traits{Openness: 0.7, Conscientiousness: 0.7, Extraversion: 0.5, Agreeableness: 0.6, Neuroticism: 0.4, Curiosity: 0.7}
	locs := []string{"square", "library", "market", "tea_house", "forest_north"}
	mgrC.InitAgent("C1", "作家", []string{"文学"}, sameP, "house_01", "library", locs, "", 1000)
	mgrC.InitAgent("C2", "探险者", []string{"徒步"}, sameP, "house_02", "forest_north", locs, "", 1000)
	c1 := mgrC.CandidateActionsForAgent("C1", 0.9, 0.9, nil, nil, 1000)
	c2 := mgrC.CandidateActionsForAgent("C2", 0.9, 0.9, nil, nil, 1000)
	if len(c1) == 0 || len(c2) == 0 || c1[0].ActionType == c2[0].ActionType && c1[0].TargetLocationID == c2[0].TargetLocationID {
		t.Fatalf("expected different goal templates to produce distinct candidate actions/locations: c1=%+v c2=%+v", c1[0], c2[0])
	}

	// Experiment D: Blocked location handling -> preserves progress, avoids retry loop, unblocks after cooldown
	mgrD := goals.NewManager(bA.Goals)
	mgrD.InitAgent("D1", "作家", []string{"文学"}, sameP, "house_01", "library", locs, "", 1000)
	mgrD.MarkLocationBlocked("D1", "library", goals.BlockLocationClosed, 2000)
	blockedCands := mgrD.CandidateActionsForAgent("D1", 0.9, 0.9, nil, nil, 2500)
	for _, c := range blockedCands {
		if c.TargetLocationID == "library" {
			t.Fatalf("blocked location library should not be selected during cooldown")
		}
	}
	unblockedCands := mgrD.CandidateActionsForAgent("D1", 0.9, 0.9, nil, nil, 6000)
	foundLib := false
	for _, c := range unblockedCands {
		if c.TargetLocationID == "library" {
			foundLib = true
			break
		}
	}
	if !foundLib {
		t.Fatalf("expected library task to be available again after cooldown")
	}

	// Experiment E: 365-day long-term stability with Goals enabled, LLM off
	bE := loadTenStrangersBaselineBundle(t)
	bE.Courtship.Enabled = false
	engE, _ := app.NewEngine(bE, nil, true)
	engE.Invariants = audit.NewInvariantChecker(audit.InvariantFailFastForTests, 35104)
	start := time.Now()
	for d := 0; d < 365; d++ {
		for s := 0; s < 24*4; s++ {
			engE.StepSim(900)
		}
	}
	elapsed := time.Since(start)
	wsE := engE.Goals.WorldStats()
	if wsE.DuplicateEvidenceCount != 0 || wsE.InvalidProgressCount != 0 || engE.Invariants.Count() != 0 {
		t.Fatalf("365d stability violation: dupEv=%d invProg=%d inv=%d",
			wsE.DuplicateEvidenceCount, wsE.InvalidProgressCount, engE.Invariants.Count())
	}
	t.Logf("Experiment E (365d, elapsed=%s): goals=%d completed=%d tasks=%d/%d artifacts=%d completed_art=%d evidence=%d",
		elapsed, wsE.TotalGoals, wsE.CompletedGoals, wsE.CompletedTasks, wsE.TotalTasks, wsE.TotalArtifacts, wsE.CompletedArtifacts, wsE.UniqueEvidenceCount)
	for _, id := range engE.AgentOrder {
		gv := engE.Goals.ForAgent(id)
		ag := engE.Agents[id]
		t.Logf("  Agent %s (%s): tasks_done=%d prod_sec=%d artifacts=%d evidence=%d eat=%d work_h=%.1f",
			id, ag.Name, gv.Stats.TaskCompletionCount, gv.Stats.ProductiveTimeSec, gv.Stats.ArtifactCount, gv.Stats.UniqueEvidenceCount, ag.Stats.EatCount, float64(ag.Stats.WorkSeconds)/3600.0)
	}
}

func UnusedCheck(_ *config.Bundle, _ behavior.ActionType) string {
	return fmt.Sprintf("ok")
}
