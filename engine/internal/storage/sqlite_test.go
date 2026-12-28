package storage

import (
	"database/sql"
	"encoding/json"
	"path/filepath"
	"testing"
)

func TestSQLiteStore_TieredSnapshotRetentionAndManualProtection(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "retention.db")
	store, err := OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer store.Close()

	makeSnap := func(sec int64) WorldSnapshot {
		return WorldSnapshot{
			WorldID:      "world_001",
			WorldName:    "山间",
			WorldSeconds: sec,
			TimeScale:    1,
			Weather:      "clear",
			Seed:         20261224,
			EventSeq:     sec,
			MapVersion:   1,
			AgentsJSON:   json.RawMessage(`[]`),
		}
	}

	// Save 2 manual snapshots (must never be pruned)
	for i := int64(1); i <= 2; i++ {
		if err := store.SaveSnapshotWithType(makeSnap(i*100), SnapshotManual); err != nil {
			t.Fatalf("save manual %d: %v", i, err)
		}
	}
	// Save 6 runtime checkpoints and 8 automatic snapshots
	for i := int64(1); i <= 6; i++ {
		if err := store.SaveSnapshotWithType(makeSnap(1000+i), SnapshotRuntimeCheckpoint); err != nil {
			t.Fatalf("save checkpoint %d: %v", i, err)
		}
	}
	for i := int64(1); i <= 8; i++ {
		if err := store.SaveSnapshotWithType(makeSnap(2000+i), SnapshotAutomatic); err != nil {
			t.Fatalf("save automatic %d: %v", i, err)
		}
	}

	policy := SnapshotRetentionPolicy{
		KeepRuntimeCheckpoints: 2,
		KeepAutomatic:          3,
		KeepMilestones:         5,
		KeepManual:             0,
		MaxDBBytes:             1,
	}
	deleted, err := store.PruneSnapshots("world_001", policy)
	if err != nil {
		t.Fatalf("PruneSnapshots: %v", err)
	}
	if deleted != (6-2)+(8-3) {
		t.Fatalf("expected %d deleted, got %d", (6-2)+(8-3), deleted)
	}

	counts, err := store.SnapshotCounts("world_001")
	if err != nil {
		t.Fatalf("SnapshotCounts: %v", err)
	}
	if counts[SnapshotManual] != 2 {
		t.Fatalf("manual snapshots must be preserved: got %d", counts[SnapshotManual])
	}
	if counts[SnapshotRuntimeCheckpoint] != 2 {
		t.Fatalf("expected 2 runtime checkpoints, got %d", counts[SnapshotRuntimeCheckpoint])
	}
	if counts[SnapshotAutomatic] != 3 {
		t.Fatalf("expected 3 automatic snapshots, got %d", counts[SnapshotAutomatic])
	}

	latest, err := store.LoadLatestSnapshot("world_001")
	if err != nil || latest == nil || latest.WorldSeconds != 2008 {
		t.Fatalf("latest snapshot corrupted or missing: %+v, err=%v", latest, err)
	}
}

func TestSQLiteStore_LegacySchemaMigrationPreservesData(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "legacy.db")
	rawDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open raw sqlite: %v", err)
	}
	// Create legacy snapshots table without snapshot_type column
	_, err = rawDB.Exec(`
		CREATE TABLE snapshots (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			world_id TEXT NOT NULL,
			world_seconds INTEGER NOT NULL,
			event_seq INTEGER NOT NULL,
			snapshot_json TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
		INSERT INTO snapshots(world_id, world_seconds, event_seq, snapshot_json)
		VALUES('world_001', 1234, 55, '{"world_id":"world_001","world_name":"山间","world_seconds":1234,"time_scale":1,"weather":"clear","seed":20261224,"rng_calls":10,"event_seq":55,"map_version":1,"agents":[]}');
	`)
	if err != nil {
		t.Fatalf("seed legacy table: %v", err)
	}
	_ = rawDB.Close()

	store, err := OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite on legacy db: %v", err)
	}
	defer store.Close()

	snap, err := store.LoadLatestSnapshot("world_001")
	if err != nil || snap == nil {
		t.Fatalf("LoadLatestSnapshot failed after migration: %v", err)
	}
	if snap.WorldSeconds != 1234 || snap.EventSeq != 55 {
		t.Fatalf("legacy data corrupted: %+v", snap)
	}
}
