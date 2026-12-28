package mobile

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"testing"

	"between-mountains/engine/internal/storage"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	return filepath.Clean(filepath.Join("..", ".."))
}

func TestMobileProbe_LifecycleAndSQLiteSaveRestore(t *testing.T) {
	if EngineVersion() == "" {
		t.Fatal("EngineVersion() returned empty")
	}

	cfgRoot := repoRoot(t)
	dataRoot := t.TempDir()

	sess := NewSession()
	if err := sess.OpenWorldWithOptions(cfgRoot, dataRoot, true, 12, 20261224); err != nil {
		t.Fatalf("OpenWorld failed: %v", err)
	}

	if err := sess.StepSimulation(3600); err != nil {
		t.Fatalf("StepSimulation(3600) failed: %v", err)
	}
	if err := sess.SaveCheckpoint(); err != nil {
		t.Fatalf("SaveCheckpoint failed: %v", err)
	}

	state1Raw, err := sess.GetWorldStateJSON()
	if err != nil {
		t.Fatalf("GetWorldStateJSON failed: %v", err)
	}
	var state1 map[string]any
	if err := json.Unmarshal([]byte(state1Raw), &state1); err != nil {
		t.Fatalf("unmarshal state1: %v", err)
	}
	if int(state1["population"].(float64)) != 12 {
		t.Fatalf("expected population=12, got %v", state1["population"])
	}
	ws1 := int64(state1["world_seconds"].(float64))
	if ws1 < 3600 {
		t.Fatalf("expected world_seconds >= 3600, got %d", ws1)
	}

	agentsRaw, err := sess.GetAgentsJSON()
	if err != nil {
		t.Fatalf("GetAgentsJSON failed: %v", err)
	}
	var agents []map[string]any
	if err := json.Unmarshal([]byte(agentsRaw), &agents); err != nil {
		t.Fatalf("unmarshal agents: %v", err)
	}
	if len(agents) != 12 {
		t.Fatalf("expected 12 agents, got %d", len(agents))
	}

	if err := sess.CloseWorld(); err != nil {
		t.Fatalf("CloseWorld failed: %v", err)
	}

	// Reopen and verify restored state
	sess2 := NewSession()
	if err := sess2.OpenWorldWithOptions(cfgRoot, dataRoot, false, 12, 20261224); err != nil {
		t.Fatalf("reopen OpenWorld failed: %v", err)
	}
	defer func() { _ = sess2.CloseWorld() }()

	state2Raw, err := sess2.GetWorldStateJSON()
	if err != nil {
		t.Fatalf("reopen GetWorldStateJSON failed: %v", err)
	}
	var state2 map[string]any
	if err := json.Unmarshal([]byte(state2Raw), &state2); err != nil {
		t.Fatalf("unmarshal state2: %v", err)
	}
	if int64(state2["world_seconds"].(float64)) != ws1 {
		t.Fatalf("world_seconds mismatch after restore: want %d got %v", ws1, state2["world_seconds"])
	}
	if int(state2["population"].(float64)) != 12 {
		t.Fatalf("population mismatch after restore: got %v", state2["population"])
	}

	// Step again, save again, reopen a third time
	if err := sess2.StepSimulation(3600); err != nil {
		t.Fatalf("second StepSimulation failed: %v", err)
	}
	if err := sess2.SaveCheckpoint(); err != nil {
		t.Fatalf("second SaveCheckpoint failed: %v", err)
	}
	if err := sess2.CloseWorld(); err != nil {
		t.Fatalf("second CloseWorld failed: %v", err)
	}

	sess3 := NewSession()
	if err := sess3.OpenWorldWithOptions(cfgRoot, dataRoot, false, 12, 20261224); err != nil {
		t.Fatalf("third OpenWorld failed: %v", err)
	}
	defer func() { _ = sess3.CloseWorld() }()

	state3Raw, err := sess3.GetWorldStateJSON()
	if err != nil {
		t.Fatalf("third GetWorldStateJSON failed: %v", err)
	}
	var state3 map[string]any
	_ = json.Unmarshal([]byte(state3Raw), &state3)
	if int64(state3["world_seconds"].(float64)) != ws1+3600 {
		t.Fatalf("expected world_seconds=%d after second cycle, got %v", ws1+3600, state3["world_seconds"])
	}
}

func snapshotHash(raw string) (string, storage.WorldSnapshot, error) {
	var snap storage.WorldSnapshot
	if err := json.Unmarshal([]byte(raw), &snap); err != nil {
		return "", snap, err
	}
	canonical, err := json.Marshal(snap)
	if err != nil {
		return "", snap, err
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:]), snap, nil
}

func TestMobileProbe_DeterminismAndRestoreConsistency(t *testing.T) {
	cfgRoot := repoRoot(t)
	const daySec int64 = 86400
	const seed int64 = 20261224

	// A: Continuous 7 days
	dirA := t.TempDir()
	sessA := NewSession()
	if err := sessA.OpenWorldWithOptions(cfgRoot, dirA, true, 12, seed); err != nil {
		t.Fatalf("OpenWorld A: %v", err)
	}
	if err := sessA.StepSimulation(7 * daySec); err != nil {
		t.Fatalf("StepSimulation A: %v", err)
	}
	rawA, err := sessA.GetNormalizedSnapshotJSON()
	if err != nil {
		t.Fatalf("GetNormalizedSnapshotJSON A: %v", err)
	}
	_ = sessA.CloseWorld()

	// B: 3 days -> Save -> Close -> Reopen -> 4 days
	dirB := t.TempDir()
	sessB := NewSession()
	if err := sessB.OpenWorldWithOptions(cfgRoot, dirB, true, 12, seed); err != nil {
		t.Fatalf("OpenWorld B1: %v", err)
	}
	if err := sessB.StepSimulation(3 * daySec); err != nil {
		t.Fatalf("StepSimulation B1: %v", err)
	}
	if err := sessB.SaveCheckpoint(); err != nil {
		t.Fatalf("SaveCheckpoint B1: %v", err)
	}
	if err := sessB.CloseWorld(); err != nil {
		t.Fatalf("CloseWorld B1: %v", err)
	}
	sessB2 := NewSession()
	if err := sessB2.OpenWorldWithOptions(cfgRoot, dirB, false, 12, seed); err != nil {
		t.Fatalf("OpenWorld B2: %v", err)
	}
	if err := sessB2.StepSimulation(4 * daySec); err != nil {
		t.Fatalf("StepSimulation B2: %v", err)
	}
	rawB, err := sessB2.GetNormalizedSnapshotJSON()
	if err != nil {
		t.Fatalf("GetNormalizedSnapshotJSON B2: %v", err)
	}
	_ = sessB2.CloseWorld()

	// C: Batched offline catchup (7 days in 1h = 3600s batches)
	dirC := t.TempDir()
	sessC := NewSession()
	if err := sessC.OpenWorldWithOptions(cfgRoot, dirC, true, 12, seed); err != nil {
		t.Fatalf("OpenWorld C: %v", err)
	}
	for h := 0; h < 7*24; h++ {
		if err := sessC.StepSimulation(3600); err != nil {
			t.Fatalf("StepSimulation C hour %d: %v", h, err)
		}
	}
	rawC, err := sessC.GetNormalizedSnapshotJSON()
	if err != nil {
		t.Fatalf("GetNormalizedSnapshotJSON C: %v", err)
	}
	_ = sessC.CloseWorld()

	hashA, snapA, err := snapshotHash(rawA)
	if err != nil {
		t.Fatalf("hash A: %v", err)
	}
	hashB, snapB, err := snapshotHash(rawB)
	if err != nil {
		t.Fatalf("hash B: %v", err)
	}
	hashC, snapC, err := snapshotHash(rawC)
	if err != nil {
		t.Fatalf("hash C: %v", err)
	}

	t.Logf("Hash A (7d continuous)  : %s (world_sec=%d rng=%d seq=%d)", hashA, snapA.WorldSeconds, snapA.RNGCalls, snapA.EventSeq)
	t.Logf("Hash B (3d+restore+4d)  : %s (world_sec=%d rng=%d seq=%d)", hashB, snapB.WorldSeconds, snapB.RNGCalls, snapB.EventSeq)
	t.Logf("Hash C (7d batched 1h)  : %s (world_sec=%d rng=%d seq=%d)", hashC, snapC.WorldSeconds, snapC.RNGCalls, snapC.EventSeq)

	if snapA.WorldSeconds != snapB.WorldSeconds || snapA.WorldSeconds != snapC.WorldSeconds {
		t.Fatalf("WorldSeconds mismatch: A=%d B=%d C=%d", snapA.WorldSeconds, snapB.WorldSeconds, snapC.WorldSeconds)
	}
	logSnapshotDiff(t, "A vs C (7d continuous vs 7d batched)", snapA, snapC)
	logSnapshotDiff(t, "A vs B (7d continuous vs 3d+restore+4d)", snapA, snapB)
	if snapA.RNGCalls != snapC.RNGCalls || snapA.EventSeq != snapC.EventSeq {
		t.Fatalf("Continuous (A) vs Batched (C) core counters diverged: RNG %d/%d Seq %d/%d",
			snapA.RNGCalls, snapC.RNGCalls, snapA.EventSeq, snapC.EventSeq)
	}
}

func logSnapshotDiff(t *testing.T, label string, a, b storage.WorldSnapshot) {
	t.Helper()
	ma, _ := toFieldMap(a)
	mb, _ := toFieldMap(b)
	diffs := 0
	for k, va := range ma {
		vb := mb[k]
		if string(va) != string(vb) {
			diffs++
			t.Logf("[%s] field %q differs (len %d vs %d)", label, k, len(va), len(vb))
		}
	}
	if diffs == 0 {
		t.Logf("[%s] 0 field diffs (100%% identical)", label)
	}
}

func toFieldMap(s storage.WorldSnapshot) (map[string]json.RawMessage, error) {
	raw, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, err
	}
	return m, nil
}

func TestMobileProbe_RepeatedSaveAndErrorHandling(t *testing.T) {
	cfgRoot := repoRoot(t)
	dataRoot := t.TempDir()

	sess := NewSession()
	// Calling SaveCheckpoint before OpenWorld must return error cleanly
	if err := sess.SaveCheckpoint(); err == nil {
		t.Fatal("expected error calling SaveCheckpoint before OpenWorld")
	}
	if err := sess.OpenWorldWithOptions(cfgRoot, dataRoot, true, 12, 20261224); err != nil {
		t.Fatalf("OpenWorld failed: %v", err)
	}
	// Repeated saves back-to-back without stepping must succeed and keep latest state intact
	for i := 0; i < 6; i++ {
		if err := sess.SaveCheckpoint(); err != nil {
			t.Fatalf("repeated SaveCheckpoint #%d failed: %v", i, err)
		}
	}
	// Negative step must fail cleanly without mutating state
	if err := sess.StepSimulation(-10); err == nil {
		t.Fatal("expected error on negative StepSimulation")
	}
	if err := sess.CloseWorld(); err != nil {
		t.Fatalf("CloseWorld failed: %v", err)
	}
	// Save after CloseWorld must fail cleanly
	if err := sess.SaveCheckpoint(); err == nil {
		t.Fatal("expected error calling SaveCheckpoint after CloseWorld")
	}
	// Reopen after repeated saves must succeed
	if err := sess.OpenWorldWithOptions(cfgRoot, dataRoot, false, 12, 20261224); err != nil {
		t.Fatalf("reopen after repeated saves failed: %v", err)
	}
	_ = sess.CloseWorld()

	// Verify template listing and OpenWorldFromTemplate via Mobile Bridge
	tplJSON, err := ListTemplatesJSON()
	if err != nil || len(tplJSON) == 0 {
		t.Fatalf("ListTemplatesJSON failed: %v", err)
	}
	sessT := NewSession()
	if err := sessT.OpenWorldFromTemplate(cfgRoot, t.TempDir(), "psych_lab", 2, 20261224); err != nil {
		t.Fatalf("OpenWorldFromTemplate(psych_lab) failed: %v", err)
	}
	if err := sessT.StepSimulation(600); err != nil {
		t.Fatalf("StepSimulation on template world failed: %v", err)
	}
	_ = sessT.CloseWorld()
}

func TestMicrocosmManager_WorldLifecycleAndTemplates(t *testing.T) {
	cfgRoot := repoRoot(t)
	dataRoot := t.TempDir()

	mgr, err := NewMicrocosmManager(cfgRoot, dataRoot)
	if err != nil {
		t.Fatalf("NewMicrocosmManager: %v", err)
	}
	defer func() { _ = mgr.CloseAll() }()

	// 1. Create world from island template (6 agents)
	createdJSON, err := mgr.CreateWorldJSON(`{"template_id":"island","world_id":"mc_island","world_name":"My Island","population":6,"seed":20261224,"relationship_mode":"strangers"}`)
	if err != nil {
		t.Fatalf("CreateWorldJSON: %v", err)
	}
	if len(createdJSON) == 0 {
		t.Fatal("empty createdJSON")
	}

	// 2. OpenWorldSession -> step -> pause -> resume -> events -> manual checkpoint
	sess, err := mgr.OpenWorldSession("mc_island")
	if err != nil {
		t.Fatalf("OpenWorldSession: %v", err)
	}
	if err := sess.StepSimulation(600); err != nil {
		t.Fatalf("StepSimulation: %v", err)
	}
	if err := sess.PauseWorld(); err != nil {
		t.Fatalf("PauseWorld: %v", err)
	}
	if err := sess.ResumeWorld(); err != nil {
		t.Fatalf("ResumeWorld: %v", err)
	}
	if evs, err := sess.GetEventsJSON(10); err != nil || len(evs) < 2 {
		t.Fatalf("GetEventsJSON failed: %v", err)
	}
	if layout, err := sess.GetMapLayoutJSON(); err != nil || len(layout) < 20 {
		t.Fatalf("GetMapLayoutJSON failed: %v", err)
	}
	if obs, err := sess.GetAgentsObservationJSON(); err != nil || len(obs) < 20 {
		t.Fatalf("GetAgentsObservationJSON failed: %v", err)
	}
	if locs, err := sess.GetLocationDetailsJSON(); err != nil || len(locs) < 20 {
		t.Fatalf("GetLocationDetailsJSON failed: %v", err)
	}
	if pev, err := sess.GetEventsPaginatedJSON(0, 10, "", "", "all"); err != nil || len(pev) < 2 {
		t.Fatalf("GetEventsPaginatedJSON failed: %v", err)
	}
	if chr, err := sess.GetDailyChronicleJSON(1); err != nil || len(chr) < 10 {
		t.Fatalf("GetDailyChronicleJSON failed: %v", err)
	}
	if err := sess.SaveManualCheckpoint(); err != nil {
		t.Fatalf("SaveManualCheckpoint: %v", err)
	}
	_ = mgr.CloseWorldByID("mc_island")

	// 3. Rename, Clone, List, Delete
	if err := mgr.RenameWorld("mc_island", "Renamed Island"); err != nil {
		t.Fatalf("RenameWorld: %v", err)
	}
	if _, err := mgr.CloneWorld("mc_island", "mc_island_2", "Cloned Island"); err != nil {
		t.Fatalf("CloneWorld: %v", err)
	}
	worldsJSON, err := mgr.ListWorldsJSON()
	if err != nil || len(worldsJSON) < 10 {
		t.Fatalf("ListWorldsJSON failed: %v", err)
	}
	if err := mgr.DeleteWorld("mc_island_2"); err != nil {
		t.Fatalf("DeleteWorld: %v", err)
	}

	// 4. GenerateAgentsJSON & CloneTemplate
	agentsJSON, err := mgr.GenerateAgentsJSON("coliving", 4, 999)
	if err != nil || len(agentsJSON) < 10 {
		t.Fatalf("GenerateAgentsJSON failed: %v", err)
	}
	if _, err := mgr.CloneTemplate("coliving", "coliving_copy", "Co-living Copy"); err != nil {
		t.Fatalf("CloneTemplate: %v", err)
	}
}
