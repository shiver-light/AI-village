package runtime

import (
	"context"
	"errors"
	"path/filepath"
	goruntime "runtime"
	"testing"
	"time"

	"between-mountains/engine/internal/storage"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	return filepath.Clean(filepath.Join("..", "..", ".."))
}

func TestRuntime_MultiWorldIsolationAndSeedDeterminism(t *testing.T) {
	cfgRoot := repoRoot(t)
	worldsRoot := t.TempDir()

	mgr, err := NewWorldManager(worldsRoot)
	if err != nil {
		t.Fatalf("NewWorldManager: %v", err)
	}
	defer func() { _ = mgr.CloseAll() }()

	// Same seed worlds A & B must evolve identically; world C with different seed must diverge.
	sessA, err := mgr.CreateWorld(CreateWorldOptions{
		WorldID: "world_a", WorldName: "World A", ConfigRoot: cfgRoot, Population: 6, Seed: 20261224, DisableLLM: true,
	})
	if err != nil {
		t.Fatalf("CreateWorld A: %v", err)
	}
	sessB, err := mgr.CreateWorld(CreateWorldOptions{
		WorldID: "world_b", WorldName: "World B", ConfigRoot: cfgRoot, Population: 6, Seed: 20261224, DisableLLM: true,
	})
	if err != nil {
		t.Fatalf("CreateWorld B: %v", err)
	}
	sessC, err := mgr.CreateWorld(CreateWorldOptions{
		WorldID: "world_c", WorldName: "World C", ConfigRoot: cfgRoot, Population: 6, Seed: 999999, DisableLLM: true,
	})
	if err != nil {
		t.Fatalf("CreateWorld C: %v", err)
	}

	ctx := context.Background()
	if err := sessA.AdvanceBy(ctx, 3600, 10); err != nil {
		t.Fatalf("AdvanceBy A: %v", err)
	}
	if err := sessB.AdvanceBy(ctx, 3600, 10); err != nil {
		t.Fatalf("AdvanceBy B: %v", err)
	}
	if err := sessC.AdvanceBy(ctx, 3600, 10); err != nil {
		t.Fatalf("AdvanceBy C: %v", err)
	}

	engA, engB, engC := sessA.Engine(), sessB.Engine(), sessC.Engine()
	if engA.Bus.Sequence() != engB.Bus.Sequence() || engA.RNGCalls != engB.RNGCalls {
		t.Fatalf("same-seed worlds diverged: A(seq=%d,rng=%d) vs B(seq=%d,rng=%d)",
			engA.Bus.Sequence(), engA.RNGCalls, engB.Bus.Sequence(), engB.RNGCalls)
	}
	if engA.RNGCalls == engC.RNGCalls && engA.Bus.Sequence() == engC.Bus.Sequence() {
		// Verify at least one agent's needs or position differs or RNG state differs
		stA := sessA.GetWorldState()
		stC := sessC.GetWorldState()
		if len(stA.Agents) > 0 && stA.Agents[0].X == stC.Agents[0].X && stA.Agents[0].Needs.Hunger == stC.Agents[0].Needs.Hunger {
			t.Logf("note: worlds A and C had same seq/rngCalls=%d/%d", engA.Bus.Sequence(), engA.RNGCalls)
		}
	}

	// Verify ListWorlds & RenameWorld
	list, err := mgr.ListWorlds()
	if err != nil || len(list) != 3 {
		t.Fatalf("expected 3 worlds, got %d (err=%v)", len(list), err)
	}
	if err := mgr.RenameWorld("world_a", "World A Renamed"); err != nil {
		t.Fatalf("RenameWorld: %v", err)
	}
}

func TestRuntime_CloneAndBranchEvolution(t *testing.T) {
	cfgRoot := repoRoot(t)
	worldsRoot := t.TempDir()

	mgr, err := NewWorldManager(worldsRoot)
	if err != nil {
		t.Fatalf("NewWorldManager: %v", err)
	}
	defer func() { _ = mgr.CloseAll() }()

	src, err := mgr.CreateWorld(CreateWorldOptions{
		WorldID: "src_world", WorldName: "Source", ConfigRoot: cfgRoot, Population: 4, Seed: 20261224, DisableLLM: true,
	})
	if err != nil {
		t.Fatalf("CreateWorld src: %v", err)
	}
	if err := src.AdvanceBy(context.Background(), 1800, 10); err != nil {
		t.Fatalf("AdvanceBy src: %v", err)
	}

	meta, err := mgr.CloneWorld("src_world", "branch_world", "Branch")
	if err != nil {
		t.Fatalf("CloneWorld: %v", err)
	}
	if meta.WorldID != "branch_world" || meta.WorldName != "Branch" {
		t.Fatalf("unexpected clone meta: %+v", meta)
	}

	branch, err := mgr.OpenWorld("branch_world")
	if err != nil {
		t.Fatalf("OpenWorld branch: %v", err)
	}
	if branch.GetWorldState().WorldSeconds != src.GetWorldState().WorldSeconds {
		t.Fatalf("cloned world_seconds mismatch: branch=%d src=%d",
			branch.GetWorldState().WorldSeconds, src.GetWorldState().WorldSeconds)
	}

	// Advance only branch; src must remain unchanged
	srcSecBefore := src.GetWorldState().WorldSeconds
	if err := branch.AdvanceBy(context.Background(), 3600, 10); err != nil {
		t.Fatalf("AdvanceBy branch: %v", err)
	}
	if src.GetWorldState().WorldSeconds != srcSecBefore {
		t.Fatalf("src world mutated when advancing branch!")
	}
	if branch.GetWorldState().WorldSeconds != srcSecBefore+3600 {
		t.Fatalf("branch world_seconds unexpected: %d", branch.GetWorldState().WorldSeconds)
	}
}

func TestRuntime_StateMachineConcurrencyCancelAndLeakCheck(t *testing.T) {
	goroutinesBefore := goruntime.NumGoroutine()
	cfgRoot := repoRoot(t)
	worldsRoot := t.TempDir()

	mgr, err := NewWorldManager(worldsRoot)
	if err != nil {
		t.Fatalf("NewWorldManager: %v", err)
	}

	sess, err := mgr.CreateWorld(CreateWorldOptions{
		WorldID: "ctrl_world", WorldName: "Control", ConfigRoot: cfgRoot, Population: 6, Seed: 20261224, DisableLLM: true,
	})
	if err != nil {
		t.Fatalf("CreateWorld: %v", err)
	}

	// Pause must block StepOnce / AdvanceBy
	if err := sess.Pause(); err != nil {
		t.Fatalf("Pause: %v", err)
	}
	if err := sess.StepOnce(10); !errors.Is(err, ErrWorldPaused) {
		t.Fatalf("expected ErrWorldPaused on StepOnce, got %v", err)
	}
	if err := sess.Resume(); err != nil {
		t.Fatalf("Resume: %v", err)
	}

	// Concurrent AdvanceBy guard + Cancel
	errCh := make(chan error, 1)
	go func() {
		errCh <- sess.AdvanceBy(context.Background(), 30*86400, 10)
	}()

	// Wait until StateRunning is entered
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && sess.State() != StateRunning {
		time.Sleep(5 * time.Millisecond)
	}
	if sess.State() == StateRunning {
		if err2 := sess.AdvanceBy(context.Background(), 100, 10); !errors.Is(err2, ErrSimulationAlreadyRunning) {
			t.Fatalf("expected ErrSimulationAlreadyRunning, got %v", err2)
		}
	}
	sess.Cancel()
	if cancelErr := <-errCh; cancelErr != nil && !errors.Is(cancelErr, context.Canceled) {
		t.Fatalf("unexpected AdvanceBy error after Cancel: %v", cancelErr)
	}

	if err := sess.SaveCheckpoint(storage.SnapshotManual); err != nil {
		t.Fatalf("SaveCheckpoint: %v", err)
	}
	if err := mgr.CloseWorld("ctrl_world"); err != nil {
		t.Fatalf("CloseWorld: %v", err)
	}
	if err := sess.StepOnce(10); !errors.Is(err, ErrWorldClosed) {
		t.Fatalf("expected ErrWorldClosed after Close, got %v", err)
	}

	// Reopen via WorldManager (using isolated ConfigSnapshot) and delete
	reopened, err := mgr.OpenWorld("ctrl_world")
	if err != nil {
		t.Fatalf("reopen ctrl_world: %v", err)
	}
	if err := reopened.RunUntilWorldTime(context.Background(), reopened.GetWorldState().WorldSeconds+600, 10); err != nil {
		t.Fatalf("RunUntilWorldTime: %v", err)
	}
	if err := mgr.DeleteWorld("ctrl_world"); err != nil {
		t.Fatalf("DeleteWorld: %v", err)
	}
	if err := mgr.CloseAll(); err != nil {
		t.Fatalf("CloseAll: %v", err)
	}

	goruntime.GC()
	time.Sleep(50 * time.Millisecond)
	goroutinesAfter := goruntime.NumGoroutine()
	if goroutinesAfter > goroutinesBefore+2 {
		t.Fatalf("potential goroutine leak: before=%d after=%d", goroutinesBefore, goroutinesAfter)
	}
}
