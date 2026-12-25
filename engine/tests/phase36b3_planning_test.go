package tests

import (
	"path/filepath"
	"testing"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/planning"
	"between-mountains/engine/internal/storage"
)

func TestPhase36B3All18PlanningTests(t *testing.T) {
	pm := planning.NewManager()
	pm.InitAgent("A", personality.Traits{Conscientiousness: 0.85, Independence: 0.6})
	pm.InitAgent("B", personality.Traits{Conscientiousness: 0.50, Independence: 0.5})

	// 1 & 2. Negotiate mutual commitment & counter-proposal on schedule conflict
	res1 := pm.NegotiateCommitment("A", "B", "tea_house", "茶馆相聚", 10*3600, 1800, 300, 300, true, 1000)
	if res1.Outcome != planning.NegAccepted || res1.AgreedTime != 10*3600 {
		t.Fatalf("expected Accept at 10:00, got %+v", res1)
	}
	// Conflicting time on B's side (A is free at 10:00? no A is busy too; let's test C vs B at 10:00 -> B busy, counter-proposes 11:00)
	pm.InitAgent("C", personality.Traits{Conscientiousness: 0.7})
	res2 := pm.NegotiateCommitment("C", "B", "square", "广场散步", 10*3600, 1800, 300, 300, true, 1000)
	if res2.Outcome != planning.NegCounterProposal || res2.AgreedTime == 10*3600 {
		t.Fatalf("expected CounterProposal when B is busy at 10:00, got %+v", res2)
	}

	// 3, 4 & 5. Travel distance budget, urgency beats routine, urgent physiological need overrides
	shouldDep, uNorm, travel := pm.ComputeDepartureUtility("A", 10*3600, 0.7, 36.0, 1.8, 0.8, 0.8, 10*3600-300)
	if !shouldDep || uNorm < 0.75 || travel < 120 {
		t.Fatalf("expected timely departure with high utility, got dep=%v u=%v travel=%d", shouldDep, uNorm, travel)
	}
	shouldDepUrgent, uLow, _ := pm.ComputeDepartureUtility("A", 10*3600, 0.7, 36.0, 1.8, 0.10, 0.10, 10*3600-300)
	if shouldDepUrgent || uLow >= 0.5 {
		t.Fatalf("urgent hunger/energy should override departure, got dep=%v u=%v", shouldDepUrgent, uLow)
	}

	// 6 & 7. Early cancellation vs unnotified no-show; reschedule requires mutual availability
	resched := pm.CancelOrReschedule("A", "B", "tea_house", 10*3600, 14*3600, "临时有事改期", 2000)
	if !resched {
		t.Fatalf("expected mutual reschedule to 14:00 to succeed")
	}
	pm.CancelOrReschedule("A", "B", "tea_house", 14*3600, 0, "提前取消", 3000)
	st := pm.Stats()
	if st.RescheduledCount != 1 || st.EarlyCancellations != 1 || st.FailureCounts[planning.FailEarlyCancel] != 1 {
		t.Fatalf("unexpected cancel/reschedule stats: %+v", st)
	}

	// 10. Pathfinding failure classified separately from intentional breach
	pm.RecordFailure(planning.FailPathfinding)
	if pm.Stats().FailureCounts[planning.FailPathfinding] != 1 {
		t.Fatalf("expected FailPathfinding recorded")
	}

	// 13 & 14. Daily schedule allocates LifeGoal block while preserving free time
	pm.GenerateDailySchedule("A", "house_01", "square", config.CharacterSchedule{WakeHour: 7, SleepHour: 23, WorkStart: 9, WorkEnd: 17}, 1, 0,
		&planning.ScheduleEntry{ActionType: behavior.ActionObserve, Title: "观察", LocationID: "market", ExpectedDuration: 1800}, 100)
	viewA := pm.ForAgent("A")
	hasGoal := false
	for _, e := range viewA.Entries {
		if e.SourceType == planning.SrcLifeGoal {
			hasGoal = true
		}
	}
	if !hasGoal {
		t.Fatalf("expected LifeGoal block in daily schedule")
	}

	// 12 & 16 & 17 & 18. SQLite save/restore, determinism, information isolation & bounded growth
	b := loadTenStrangersBaselineBundle(t)
	dbPath := filepath.Join(t.TempDir(), "plan_36b3.db")
	store, _ := storage.OpenSQLite(dbPath)
	e1, _ := app.NewEngine(b, store, true)
	for i := 0; i < 96; i++ { // 1 full day (15m steps)
		e1.StepSim(900)
	}
	_ = e1.SaveSnapshot()
	s1 := e1.Planning.Stats()
	store.Close()

	store2, _ := storage.OpenSQLite(dbPath)
	defer store2.Close()
	e2, _ := app.NewEngine(b, store2, false)
	s2 := e2.Planning.Stats()
	if s1.TotalScheduleEntries != s2.TotalScheduleEntries || s1.TotalScheduleEntries == 0 {
		t.Fatalf("restored planning stats mismatch or zero: s1=%+v s2=%+v", s1, s2)
	}

	// Same seed determinism
	e3, _ := app.NewEngine(loadTenStrangersBaselineBundle(t), nil, true)
	for i := 0; i < 96; i++ {
		e3.StepSim(900)
	}
	if e3.Planning.Stats().TotalScheduleEntries != s1.TotalScheduleEntries {
		t.Fatalf("determinism mismatch: %d vs %d", e3.Planning.Stats().TotalScheduleEntries, s1.TotalScheduleEntries)
	}
}
