# M0 Runtime Design — Between Mountains iOS Bridge

## 1. Design Principles

- **Single Authoritative Engine**: Go (`engine/internal/app.Engine`) remains the sole authoritative owner of world clock, agent state, pathfinding, Utility AI, social relationships, psychology, psychsexual runtime, and SQLite persistence.
- **Session Isolation**: `engine/mobile.Session` encapsulates `*app.Engine`, `*storage.SQLiteStore`, and `dataRoot` per instance, avoiding global mutable singletons so multiple sessions or tests remain isolated.
- **Zero Server / Zero Godot / Zero LLM**: `mobile.Session.OpenWorld` initializes `app.NewEngine` directly without starting `transport.Server` (HTTP/WebSocket), Godot, POSIX signal handlers, or `os.Getwd()` dependencies, and explicitly forces `cfg.LLM.LLM.Enabled = false` (`provider = "mock"`).
- **Read-Only Bundle vs Writable Sandbox**:
  - `configRoot`: read-only `Bundle.main.resourcePath` (contains `configs/`).
  - `dataRoot`: writable iOS `Application Support/SimulationProbeData/` directory holding `between_mountains.db` (+ `-wal` / `-shm`).

## 2. Gomobile Bridge Surface (`engine/mobile/probe.go`)

All exported types and methods obey `gobind` constraints (using only `string`, `bool`, `int64`, `float64`, `error`, and `*Session`):

- `EngineVersion() string`
- `NewSession() *Session`
- `(*Session).OpenWorld(configRoot, dataRoot string) error`
- `(*Session).StepSimulation(seconds int64) error` (advances in fixed `10.0s` simulation ticks)
- `(*Session).GetWorldStateJSON() (string, error)`
- `(*Session).GetAgentsJSON() (string, error)`
- `(*Session).SaveCheckpoint() error`
- `(*Session).CloseWorld() error`
- `(*Session).ResetData(dataRoot string) error`
- `(*Session).GetMemoryStatsJSON() (string, error)`

Package-level convenience wrappers (`MobileOpenWorld`, `MobileStepSimulation`, etc.) delegate to a default `Session` for simple probes.

## 3. SwiftUI Execution & Threading Model

- **Off-Main-Thread Execution**: `SimulationViewModel` executes all Go bridge calls on a dedicated serial `DispatchQueue` (`com.betweenmountains.simulationprobe.engine`, QoS `.userInitiated`) wrapped in Swift `Task.detached` / `withCheckedThrowingContinuation`.
- **Chunked Progress & Cooperative Cancellation**: Multi-hour/multi-day runs (`1h`, `1d`, `7d`) are split into `<= 3600s` batches so SwiftUI updates `progress` smoothly and honors `cancelSimulation()` between batches without corrupting world state.

## 4. Lifecycle, Checkpointing & Offline Catch-Up

- **Background Entry (`scenePhase == .background`)**: Requests a finite `UIApplication.shared.beginBackgroundTask` window and calls `saveCheckpoint()`, updating `bm_last_real_unix` and `bm_last_world_sec` in `UserDefaults`.
- **Offline Catch-Up (`scenePhase == .active`)**:
  - Skips catch-up if `bm_sim_paused` is true.
  - Guards against system clock rollback (`deltaReal <= 0`).
  - Bounds catch-up to `maxCatchupSimSeconds = 7 * 86400` (7 simulated days) and advances the real Go engine in `<= 3600s` chunks.
- **Background Tasks (`BGTaskScheduler`)**: Registers `com.betweenmountains.simulationprobe.refresh` and `com.betweenmountains.simulationprobe.processing` in `Info.plist` as M0 technical prototypes; does not promise unbounded background execution on iOS.

## 5. M1 Recommendations

1. **Snapshot Retention Policy**: `SQLiteStore.SaveSnapshot` currently appends a new row per checkpoint (~1.4 MB/row, causing 24 hourly snapshots = ~34.5 MB). M1 should prune old snapshots (e.g., retain latest N checkpoints) and run periodic `PRAGMA wal_checkpoint(TRUNCATE)`.
2. **Full Deterministic Restore**: Persist `LastMetaAt`, `Perceptions`, `LastPerceptionAt`, and daily counters (`Today*`) in `WorldSnapshot` if bit-exact mid-run restore parity is required.
3. **Storage & Config Ergonomics**: Add `OpenWorldWithTemplate(templateID, configRoot, dataRoot)` and support custom population / character libraries cleanly in M1.
