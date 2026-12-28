# M0 — iOS Compatibility & Runtime Feasibility Report

## 1. Environment & Toolchain

- **Host OS**: macOS 27.3 (`26C62`), `arm64`
- **Go**: `go1.27.5 darwin/arm64`
- **Xcode**: `27.3` (`27C47`), invoked via `DEVELOPER_DIR=/Applications/Xcode.app/Contents/Developer`
- **SDKs**: `iphoneos27.3`, `iphonesimulator27.3`, `macosx27.3`
- **gomobile / gobind**: `golang.org/x/mobile` (`v0.0.0-20261210021432-8278c22f72ca`) + `go get -tool golang.org/x/mobile/cmd/gobind` in `engine/go.mod`
- **Simulators**: `iPhone 15 Pro (iOS 17.4)` (Booted), plus iOS 27.3 simulators
- **Physical Device Detected**: `raymond的iPhone (26.3)` (`00008110-000A19203482401E`)

## 2. Platform & Test Matrix

| Target / Check | Status | Notes |
|---|---|---|
| `macOS arm64` (`go vet ./...`, `go test`) | **PASS** | `psychsexualadapter` `-race` + `psychsexual` + `engine/mobile` all pass |
| `iOS arm64` (`GOOS=ios GOARCH=arm64 go build`) | **PASS** | `internal/app`, `internal/storage` (`modernc.org/sqlite`), `internal/config` compile cleanly |
| `iOS Simulator arm64` (`GOOS=ios GOARCH=arm64`) | **PASS** | `internal/app`, `internal/storage`, `internal/config` compile cleanly |
| `SimulationCore.xcframework` (`gomobile bind -target=ios,iossimulator -iosversion=16.0`) | **PASS** | 75 MB (`ios-arm64` + `ios-arm64_x86_64-simulator`) |
| `SimulationProbeTests` on `iOS Simulator` (`iPhone 15 Pro, iOS 17.4`) | **PASS** | 1/1 test passed in `0.557s`; `SimulationProbe.app` installed & launched (PID `61872`) |
| `SimulationProbe` build for `generic/platform=iOS` (`iphoneos27.3`, `CODE_SIGNING_ALLOWED=NO`) | **PASS** | Compiles & links against `ios-arm64` slice |
| `iPhone` physical device execution & profiling (`iPhone 13 Pro Max, iOS 26.3`) | **PASS** | Signed with Personal Team `P5XP9MKCP2`; 12-agent 1-day sim `1421.5 ms` (`60,778.9x` RTF), `HeapAlloc=9.68 MB`, `Sys=26.29 MB`, `DB=1.48 MB`, SQLite save/restore `PASS` (`1.515s` total) |

## 3. Go Dependency & Platform Audit

- **`modernc.org/sqlite` (`v1.64.0`) + `modernc.org/libc` (`v1.80.1`) + `golang.org/x/sys` (`v0.51.0`)**: Pure-Go / ccgo SQLite compiles and runs on both `ios/arm64` and `iossimulator/arm64` without CGO SQLite fallback needed.
- **`replace psychsexual => ../psychsexual`**: Works cleanly with `gomobile bind` inside `engine/`.
- **Blocked/Desktop-Only Paths Bypassed by `engine/mobile`**:
  - `engine/internal/transport/server.go` (`net/http`, `gorilla/websocket`) — not imported by `engine/mobile`.
  - `engine/cmd/simulator/main.go` (`signal.NotifyContext`, `os.Getwd()`, `os.Getenv`) — not used by `engine/mobile`.
  - `SimulationCore.xcframework` excludes `transport`, HTTP server, Godot, and LLM network calls.

## 4. SQLite Persistence Completeness Audit

- **Basic Save/Restore (`TestMobileProbe_LifecycleAndSQLiteSaveRestore`)**: **PASS** (`0.82s`). Verified repeated open -> step -> `SaveCheckpoint` -> close -> reopen -> step -> save -> reopen.
- **Persisted in `WorldSnapshot`**: `WorldSeconds`, `TimeScale`, `Paused`, `Weather`, `Seed`, `RNGCalls` (replayed on restore), `EventSeq`, `MapVersion`, `Agents`, `Relationships`, `Interactions`, `Commitments`, `Memories`, `Psychology`, `Attraction`, `Metacognition`, `Experience`, `RelCognition`, `Courtship`, `Intimacy`, `Consent`, `IntimateForms`, `RelStructures`, `PostIntimacy`, `SocialInfo`, `LongTerm`, `Conflict`, `Goals`, `Planning`, `Groups`, `PsychSexual`, `PrivateSpace`, `Living`.
- **Not Persisted in `WorldSnapshot` (Known Gaps)**:
  - `Perceptions` & `LastPerceptionAt` (rebuilt on next perception tick)
  - `LastMetaAt` (metacognition interval timer resets to `0` on restore)
  - Daily counters (`TodayInteractions`, `TodayFirstMeetings`, `TodayPositiveEvents`, `TodayNegativeEvents`, `TodayRejections`, `TodayCommitments`, `TodayMissedCommitments`)
  - `PathFails`, `ActionSeq`, `LastBreakdowns`, `LastSnapAt`, `LastSnapSim`
  - `Motivation` registry (stateless adapters; no dynamic state lost)
- **Storage Growth Finding**: `periodic_snapshot` (1 snapshot/sim-hour for 7 days = 168 rows) grew SQLite DB to **326.77 MB** vs **15.45 MB** for `full_events` (1 final snapshot). Snapshot retention/pruning is required in M1.

## 5. Headless Simulation Performance Matrix (`cmd/mobilecheck`)

All runs use `step=10.0s` (standard headless step), `seed=20261224`, all psychological & social modules enabled, `LLM=off`, `0` invariant violations. Full JSON in [benchmark_matrix.json](../../reports/ios_m0/benchmark_matrix.json).

| Mode | Pop | Days | Elapsed | Steps/s | Realtime Factor | HeapAlloc | Peak RSS | GC | Events | DB Size |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| `no_persistence` | 2 | 1 | 178.8 ms | 48,323 | 483,230x | 4.19 MB | 17.97 MB | 35 | 1,052 | - |
| `no_persistence` | 2 | 7 | 1,764.0 ms | 34,286 | 342,859x | 9.82 MB | 31.42 MB | 115 | 7,372 | - |
| `no_persistence` | 2 | 30 | 7,907.5 ms | 32,779 | 327,788x | 44.56 MB | 69.23 MB | 210 | 31,563 | - |
| `no_persistence` | 6 | 1 | 943.4 ms | 9,158 | 91,583x | 7.84 MB | 69.36 MB | 194 | 3,217 | - |
| `no_persistence` | 6 | 7 | 6,862.6 ms | 8,813 | 88,130x | 40.55 MB | 71.42 MB | 495 | 22,490 | - |
| `no_persistence` | 6 | 30 | 59,071.6 ms | 4,388 | 43,879x | 120.30 MB | 158.70 MB | 848 | 96,312 | - |
| `no_persistence` | 12 | 1 | 7,839.3 ms | 1,102 | 11,021x | 13.52 MB | 158.83 MB | 335 | 6,419 | - |
| `no_persistence` | 12 | 7 | 112,156.2 ms | 539 | 5,393x | 61.63 MB | 158.86 MB | 860 | 44,854 | - |
| `no_persistence` | 12 | 30 | 188,015.3 ms | 1,379 | 13,786x | 154.40 MB | 282.38 MB | 1,501 | 192,215 | - |
| `periodic_snapshot` | 12 | 7 | 43,947.7 ms | - | 13,762x | - | - | - | 44,854 | 326.77 MB |
| `full_events` | 12 | 7 | 29,318.2 ms | - | 20,629x | - | - | - | 44,854 | 15.45 MB |

*(Note: `24/50` population not tested because `configs/characters.yaml` currently defines 12 characters.)*

## 6. Determinism & Restore Consistency (`TestMobileProbe_DeterminismAndRestoreConsistency`)

- **A (7d continuous)** vs **C (7d batched 1h offline catch-up)**:
  - `world_sec = 626400`, `rng = 16719`, `seq = 44854` — **identical simulation trajectory**.
  - Raw JSON hashes differed only in `psychology`, `metacognition`, `experience`, `attraction`, and `psychsexual` serialized byte order (unsorted map iteration in snapshot serialization).
- **A (7d continuous)** vs **B (3d -> Save -> Close -> Reopen -> 4d)**:
  - `world_sec = 626400`, `rng = 16719` (identical RNG calls), `seq = 44852` vs `44854` (-2 events).
  - Diffs in `agents`, `event_seq`, and module snapshots stem from non-persisted `LastMetaAt`, `Perceptions`, and daily counters resetting on restore.
- **Conclusion**: Save/restore works (`PASS`) and key state restoration works (`PASS`), while **bit-exact mid-run deterministic restore** requires persisting `LastMetaAt` / `Perceptions` / daily counters and sorting slice outputs in `SnapshotState()` (tracked for M1).

## 7. App Lifecycle & Background Findings

- **T01/T02/T03**: Verified via `SimulationViewModel` (`beginBackgroundTask` checkpoint on `scenePhase == .background`) and `SimulationProbeTests` (`saveCheckpoint` -> `closeWorld` -> `openWorld` restore).
- **T04 (Offline Catch-Up)**: Implemented bounded catch-up (`maxCatchupSimSeconds = 7 * 86400`), pause check, and clock-rollback guard (`deltaReal <= 0`).
- **T05 (System Background Tasks)**: `BGAppRefreshTask` and `BGProcessingTask` identifiers registered in `Info.plist` & `SimulationProbeApp.swift`. Note: on physical device launch, `BGTaskScheduler` logged `Registration rejected ... not advertised in the application's Info.plist` (check Xcode target `INFOPLIST_FILE` / `BGTaskSchedulerPermittedIdentifiers` propagation in M1). Permanent background execution is not possible/promised on standard iOS apps.

## 8. Readiness for M1

**Verdict: Ready to proceed to M1** (all core technical feasibility gates—including macOS, iOS arm64 compile, XCFramework, SQLite save/restore, iOS Simulator, and physical iPhone 13 Pro Max execution & profiling—passed).
