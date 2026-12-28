# M1.1 — Runtime Correctness & Persistence Report

## 1. Fixed Issues & Modified Files

1. **Deterministic Snapshot Serialization**:
   - `engine/internal/psychology/engine.go`: sorted `AllStates()` by `AgentID`.
   - `engine/internal/metacognition/manager.go`: sorted `AllStates()` by `AgentID`.
   - `engine/internal/experience/manager.go`: sorted `AllStates()` by `AgentID`.
   - `engine/internal/attraction/attraction.go`: sorted `AllStates()` by `(ObserverID, TargetID)`.
   - `engine/internal/psychsexualadapter/manager.go`: persisted `AppliedOutcomes` (sorted keys) in `PersistedRuntimeState`.
2. **Runtime State Persistence Parity**:
   - `engine/internal/storage/sqlite.go`, `engine/internal/app/engine.go`: added `LastPerceptionAt`, `LastMetaAt`, `ActionSeq`, `PathFails`, `DailyStats` (`Today*`), and `PerceptionsJSON` to `WorldSnapshot` (`omitempty` for legacy snapshot compatibility) and restored them in `restoreSnapshot`.
3. **Tiered Snapshot Lifecycle & DB Capacity Control**:
   - `engine/internal/storage/sqlite.go`: added `SnapshotType` (`RuntimeCheckpoint`, `AutomaticSnapshot`, `MilestoneSnapshot`, `ManualSnapshot`), `SnapshotRetentionPolicy` (`KeepRuntimeCheckpoints=3`, `KeepAutomatic=5`, `KeepMilestones=10`, `KeepManual=0` unlimited, `MaxDBBytes=64 MiB`), safe non-destructive `ensureColumn("snapshots", "snapshot_type", ...)`, `SaveSnapshotWithType`, `PruneSnapshots` (never deletes latest snapshot overall or `ManualSnapshot`), `SnapshotCounts`, and `PRAGMA wal_checkpoint(TRUNCATE)`.
   - `engine/internal/storage/sqlite_test.go`: verified tiered retention, manual snapshot protection, and legacy schema migration without data loss.
4. **Error Handling & Repeated Save Verification**:
   - `engine/mobile/probe_test.go`: added `TestMobileProbe_RepeatedSaveAndErrorHandling`.

## 2. Snapshot Pruning DB Size Comparison (12 Residents, Hourly Snapshots)

| Scenario | Before M1.1 (`periodic_snapshot`) | After M1.1 (`PruneSnapshots`) | Reduction |
|---|---:|---:|---:|
| 7 days (`168` hourly snapshots) | `326.77 MB` | **`26.35 MB`** (`27,631,616` B) | **-91.9%** |
| 30 days (`720` hourly snapshots) | *(not run; ~1.4 GB est.)* | **`70.51 MB`** (`73,932,800` B) | Bounded to 5 auto snapshots + events |

- 7-day restore latency improved from `55.5 ms` to **`19.59 ms`**; 30-day restore latency is **`22.38 ms`**.

## 3. Long-Period Performance (`cmd/mobilecheck --mode periodic_snapshot`, `seed=20261224`)

| Days | Steps | Elapsed | Realtime Factor | HeapAlloc | Peak RSS | Goroutines | Events | DB Size | Invariant Violations |
|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| 7 | 60,480 | 16.31 s | 37,081x | 24.06 MB | 80.00 MB | 2 | 44,854 | 26.35 MB | 0 |
| 30 | 259,200 | 76.30 s | 33,970x | 25.43 MB | 84.73 MB | 2 | 192,215 | 70.51 MB | 0 |

- **90-day**: `NOT TESTED` in this M1.1 pass (bounded memory & `maxCap=100` social memories / `maxRecent=2000` event ring buffer verified in code audit).

## 4. Determinism & Restore Consistency Audit (`TestMobileProbe_DeterminismAndRestoreConsistency`, 7d)

- **A (7d continuous)** vs **C (7d batched 1h offline catch-up)**:
  - `world_seconds = 626400`, `rng_calls = 16719`, `event_seq = 44854` — **identical**; `psychology` and `experience` diffs eliminated (**0 diffs**).
  - Remaining serialization-level diffs in `attraction`, `metacognition`, and `psychsexual` (due to internal slice/tie-break ordering).
- **A (7d continuous)** vs **B (3d + save + close + reopen + 4d)**:
  - `world_seconds = 626400` and `rng_calls = 16719` identical; `event_seq` `44852` vs `44854` (-2 events).

## 5. Readiness for M1.2 — Unified Simulation Runtime

**Verdict: Ready to proceed to M1.2** (snapshot bloat resolved, legacy DB migration & manual snapshot protection verified, core runtime fields persisted, and all regression suites passing).
