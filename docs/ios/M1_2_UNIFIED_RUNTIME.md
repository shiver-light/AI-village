# M1.2 — Unified Simulation Runtime

## 1. Architecture Overview

`engine/internal/runtime` establishes a single transport-agnostic runtime layer shared by macOS CLI, Headless Simulation, Godot HTTP/WebSocket, iOS Mobile Bridge (`engine/mobile`), and future `RemoteRuntime` implementations:

- **`SimulationRuntime` & `RemoteRuntime` (`state.go`)**: Unified interface covering `Start`, `Pause`, `Resume`, `Stop`, `StepOnce`, `AdvanceBy`, `RunUntilWorldTime`, `Cancel`, `GetProgress`, `SaveCheckpoint`, `RestoreLatest`, `GetWorldState`, `GetRelationships`, `GetEvents`, `GetMetrics`, and `Close`.
- **Lifecycle State Machine (`state.go`, `session.go`)**: `Created`, `Ready`, `Running`, `Paused`, `Saving`, `Restoring`, `Completed`, `Failed`, `Closed`. Enforces exclusive `execMu` stepping (rejecting concurrent advances with `ErrSimulationAlreadyRunning`), blocks stepping while paused (`ErrWorldPaused`), rejects invalid transitions (`ErrInvalidStateTransition`), and supports cooperative `context.Context` cancellation.
- **`WorldSession` (`session.go`)**: Encapsulates an isolated `*app.Engine`, `*storage.SQLiteStore`, `*config.Bundle`, `*ConfigSnapshot`, `Progress`, and `Close()`.
- **`WorldManager` & `ConfigSnapshot` (`manager.go`, `state.go`)**:
  - `CreateWorld`, `OpenWorld`, `ListWorlds`, `RenameWorld`, `CloseWorld`, `DeleteWorld`, `CloneWorld`, `CloseAll`.
  - Stores `<worldsRoot>/<worldID>/config_snapshot.json`, `meta.json`, and `world.db` per world so default `configs/` updates never mutate existing worlds.
  - `CloneWorld` checkpoints + WAL-truncates the source DB, copies `world.db` and `config_snapshot.json`, and re-tags `world_id`/`world_name` for isolated branched runs.
- **iOS Mobile Bridge (`engine/mobile/probe.go`)**: Refactored as a thin `gomobile`-compatible adapter delegating to `runtime.WorldSession` while preserving all existing Objective-C/Swift symbols.

## 2. Verification Summary

- `go vet ./...` & `go test -v -race ./internal/runtime/... ./internal/storage/...`: **PASS** (`internal/runtime` `3.423s` with 3/3 tests covering multi-world isolation, same-seed determinism, `CloneWorld` branching, pause/resume/cancel/concurrency guards, and goroutine leak check; `internal/storage` `1.722s`).
- `go test -v ./mobile/...`: **PASS** (`36.050s`, 3/3 tests).
- `./scripts/build-ios-framework.sh`: **PASS** (`SimulationCore.xcframework` 75 MB rebuilt over `internal/runtime`).
- `cd engine && go run ./cmd/simulator --headless --days 1`: **PASS** (`2.415s`, `total_events=6419`, `0` path/bounds/range violations).
- **Godot runtime**: Existing HTTP/WebSocket transport (`internal/transport`) remains untouched and compatible; live Godot GUI launch not run in headless CLI environment.

## 3. Readiness for M1.3 — World Template Framework

**Verdict: Ready to proceed to M1.3.** `WorldManager`, `ConfigSnapshot`, `WorldSession` isolation, and `gomobile` adapter parity are all verified under `-race`.
