# M1.4 — Mobile Simulation Scheduler

## 1. Architecture & Execution Modes

`engine/internal/scheduler` implements a single-active-job-per-world scheduler atop `runtime.WorldSession`:
- **Execution Modes**: `Manual`, `Realtime`, `CatchUp`, `BackgroundTask`, and reserved `Remote` (returns explicit unimplemented error in M1.4).
- **SimulationJob**: Tracks `JobID`, `WorldID`, `Mode`, `Status` (`Pending`, `Running`, `Paused`, `Completed`, `Cancelled`, `Failed`), `StartWorldTime`, `CurrentWorldTime`, `TargetWorldTime`, `TargetSimSeconds`, `CompletedSimSec`, `StepSeconds`, `ProgressFraction`, `ElapsedMs`, `LastCheckpointSec`, `ThrottleReason`.
- **Offline Catch-up (`CatchUpState`)**: Persisted in SQLite `metadata` (`scheduler_catchup_state`) with `LastProcessedRealTime`, `LastCommittedWorldTime`, `TimeScale`, `PendingSimulationTime`, and `RuntimeState`.
  - Guards against clock rollback (`nowRealUnix <= LastProcessedRealTime` -> `0`, never negative).
  - Skips accumulation when `Paused`.
  - Bounds per-session catch-up via `MaxCatchUpSimSeconds` (`7 * 86400` default) while preserving any remaining `PendingSimulationTime` across runs.
- **Resource Budget (`ResourceBudget` & `DeviceConstraints`)**:
  - Checks `BatteryLevel < LowBatteryThreshold`, `LowPowerMode`, `ThermalState == "critical"`, `MemoryPressure == "critical"`, and `DBSizeBytes > MaxDBBytes` without altering simulation step size or disabling psychological models.

## 2. Mobile Bridge & iOS Integration

- `engine/mobile/scheduler.go`: Exposes `SubmitJob`, `RunJob`, `GetJobProgress`, `PauseJob`, `ResumeJob`, `CancelJob`, `CalculatePendingTime`, `RunCatchUp`, `GetRuntimeStatus`, `SetSchedulerBudgetJSON`.
- `ios/SimulationProbe/SimulationViewModel.swift`: Reads live `UIDevice.current.batteryLevel`, `ProcessInfo.processInfo.isLowPowerModeEnabled`, and `ProcessInfo.processInfo.thermalState`, and invokes `sess.runCatchUp(...)` off the main thread.

## 3. Verification Results

- `cd engine && go test -v -race ./internal/scheduler/...`: **PASS** (`22.942s`):
  - `TestScheduler_OfflineCatchUpPauseRollbackAndBudgets`: verified initial anchor, clock rollback (`0` advance), 1h/72h offline catch-up, all 4 budget throttle conditions (`low_power_mode`, `thermal_critical`, `memory_critical`, `low_battery`), and pause-state skip.
  - `TestScheduler_ManualJobLifecycleAndDeterminism`: verified concurrent job rejection (`ErrJobAlreadyRunning`) and bit-exact `Bus.Sequence()` / `RNGCalls` parity between continuous and scheduler-batched execution.
- `iOS Simulator` (`iPhone 15 Pro, iOS 17.4`): **PASS** (`1.710s`).
- `Physical iPhone` (`iPhone 13 Pro Max, iOS 26.3`): **PASS** (`1.558s` total; 12-agent 1-day sim `1364.9 ms`, `63,299.4x` RTF, `HeapAlloc=8.60 MB`, `Sys=29.57 MB`, `DB=1.48 MB`, plus `submitJob`/`runJob`/`getRuntimeStatus` + SQLite save/restore).
- **Known Issue**: On physical iPhone launch, `BGTaskScheduler` still logs `Registration rejected ... not advertised in the application's Info.plist` (check Xcode target `Info.plist` merging in M2).

## 4. Readiness for M2 — iOS App Development

**Verdict: Ready to proceed to M2.** All M1.1–M1.4 foundations (deterministic persistence, tiered snapshots, unified runtime, world templates, mobile scheduler, XCFramework, and physical iPhone verification) are in place.
