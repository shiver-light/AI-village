package scheduler

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"between-mountains/engine/internal/runtime"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	return filepath.Clean(filepath.Join("..", "..", ".."))
}

func TestScheduler_OfflineCatchUpPauseRollbackAndBudgets(t *testing.T) {
	cfgRoot := repoRoot(t)
	wm, err := runtime.NewWorldManager(t.TempDir())
	if err != nil {
		t.Fatalf("NewWorldManager: %v", err)
	}
	defer func() { _ = wm.CloseAll() }()

	sess, err := wm.CreateWorld(runtime.CreateWorldOptions{
		WorldID: "sched_world", WorldName: "Sched", ConfigRoot: cfgRoot, Population: 6, Seed: 20261224, DisableLLM: true,
	})
	if err != nil {
		t.Fatalf("CreateWorld: %v", err)
	}

	budget := DefaultResourceBudget()
	budget.MaxCatchUpSimSeconds = 7 * 86400
	sc := NewScheduler(sess, budget)

	// 1. Initialize anchor at t0=1000
	if pending := sc.CalculatePendingTime(1000); pending != 0 {
		t.Fatalf("expected 0 pending at initial anchor, got %d", pending)
	}

	// 2. Clock rollback (900 < 1000) must return 0 and never advance negatively
	if pending := sc.CalculatePendingTime(900); pending != 0 {
		t.Fatalf("expected 0 pending on clock rollback, got %d", pending)
	}

	// 3. Simulate 1h offline at 60x -> 3600*60 = 216000 sim sec (2.5 days)
	pending := sc.CalculatePendingTime(900 + 3600)
	if pending != 216000 {
		t.Fatalf("expected 216000 pending sim sec, got %d", pending)
	}

	// 4. Budget throttle checks (low power, critical thermal, critical memory)
	for _, c := range []DeviceConstraints{
		{BatteryLevel: 0.8, LowPowerMode: true, ThermalState: "nominal", MemoryPressure: "normal"},
		{BatteryLevel: 0.8, LowPowerMode: false, ThermalState: "critical", MemoryPressure: "normal"},
		{BatteryLevel: 0.8, LowPowerMode: false, ThermalState: "nominal", MemoryPressure: "critical"},
		{BatteryLevel: 0.05, LowPowerMode: false, ThermalState: "nominal", MemoryPressure: "normal"},
	} {
		if _, err := sc.RunCatchUp(context.Background(), 900+3600, c); !errors.Is(err, ErrBudgetThrottled) {
			t.Fatalf("expected ErrBudgetThrottled for %+v, got %v", c, err)
		}
	}

	// 5. Run bounded catch-up under normal constraints
	healthy := DeviceConstraints{BatteryLevel: 0.9, LowPowerMode: false, ThermalState: "nominal", MemoryPressure: "normal"}
	job, err := sc.RunCatchUp(context.Background(), 900+3600, healthy)
	if err != nil {
		t.Fatalf("RunCatchUp failed: %v", err)
	}
	if job.Status != JobCompleted || job.CompletedSimSec != 216000 {
		t.Fatalf("unexpected catch-up job result: %+v", job)
	}

	// 6. Paused world must not accumulate catch-up
	if err := sess.Pause(); err != nil {
		t.Fatalf("Pause: %v", err)
	}
	if p := sc.CalculatePendingTime(900 + 7200); p != 0 {
		t.Fatalf("expected 0 pending while paused, got %d", p)
	}
	if err := sess.Resume(); err != nil {
		t.Fatalf("Resume: %v", err)
	}

	// 7. Exceeding MaxCatchUpSimSeconds (e.g. 72h offline at 60x = 4320h = 180d > 7d cap) preserves remainder
	p72 := sc.CalculatePendingTime(900 + 7200 + 72*3600)
	if p72 <= budget.MaxCatchUpSimSeconds {
		t.Fatalf("expected > 7d pending for 72h offline, got %d", p72)
	}
}

func TestScheduler_ManualJobLifecycleAndDeterminism(t *testing.T) {
	cfgRoot := repoRoot(t)
	wm, err := runtime.NewWorldManager(t.TempDir())
	if err != nil {
		t.Fatalf("NewWorldManager: %v", err)
	}
	defer func() { _ = wm.CloseAll() }()

	sessA, _ := wm.CreateWorld(runtime.CreateWorldOptions{
		WorldID: "det_a", WorldName: "A", ConfigRoot: cfgRoot, Population: 4, Seed: 20261224, DisableLLM: true,
	})
	sessB, _ := wm.CreateWorld(runtime.CreateWorldOptions{
		WorldID: "det_b", WorldName: "B", ConfigRoot: cfgRoot, Population: 4, Seed: 20261224, DisableLLM: true,
	})

	// A: continuous 7200s
	if err := sessA.AdvanceBy(context.Background(), 7200, 10); err != nil {
		t.Fatalf("AdvanceBy A: %v", err)
	}

	// B: Scheduler Manual job 7200s in 3600s checkpointed batches
	sc := NewScheduler(sessB, DefaultResourceBudget())
	job, err := sc.SubmitJob(ModeManual, 7200, 10)
	if err != nil {
		t.Fatalf("SubmitJob: %v", err)
	}
	// Submitting a second concurrent job must fail
	if _, err := sc.SubmitJob(ModeRealtime, 3600, 10); !errors.Is(err, ErrJobAlreadyRunning) {
		t.Fatalf("expected ErrJobAlreadyRunning, got %v", err)
	}
	healthy := DeviceConstraints{BatteryLevel: 1.0, ThermalState: "nominal", MemoryPressure: "normal"}
	res, err := sc.RunJob(context.Background(), job.JobID, healthy)
	if err != nil || res.Status != JobCompleted {
		t.Fatalf("RunJob failed: %+v err=%v", res, err)
	}

	if sessA.Engine().Bus.Sequence() != sessB.Engine().Bus.Sequence() ||
		sessA.Engine().RNGCalls != sessB.Engine().RNGCalls {
		t.Fatalf("continuous vs scheduler batched diverged: A(seq=%d,rng=%d) vs B(seq=%d,rng=%d)",
			sessA.Engine().Bus.Sequence(), sessA.Engine().RNGCalls,
			sessB.Engine().Bus.Sequence(), sessB.Engine().RNGCalls)
	}
}
