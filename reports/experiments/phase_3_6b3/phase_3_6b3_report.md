# Phase 3.6B-3 — Commitment, Scheduling & Autonomous Planning Report

## 1. Original Scheduling & Commitment Audit Findings
1. `CreateCommitment` previously marked commitments `CommitAccepted` unilaterally without checking either agent's schedule.
2. `trySocialDecisionLocked` used a hardcoded `1500s` departure window regardless of actual tile distance or walk speed, and only ran when `CurrentAction == nil`.
3. Missed commitments did not classify objective urgent interruptions (`Sleep`/`Eat`/`SeekShelter`), pathfinding failures, or mutual no-shows (`both_absent`).

## 2. Architecture & Fixes
- **`engine/internal/planning/`**: Added `ScheduleEntry` (with `SourceType`, `CommitmentLevel`, `EstimatedTravelTime`, `Flexibility`, `Priority`), `GenerateDailySchedule` (allocates `Work` + `LifeGoal` blocks while preserving free time), `NegotiateCommitment` (strictly isolated per-agent availability checks + `CounterProposal` on conflict), `ComputeDepartureUtility` (distance/speed-based travel budget + Utility AI competition), `CancelOrReschedule`, `RecordFailure` (16 `FailureClassification`s), and `RecordExecutionLearning`.
- **Persistence & UI**: Added `PlanningJSON` & `schedule_entries` in `sqlite.go`, `GET /agents/{id}/schedule` & `GET /planning/statistics` in `server.go`, and `"个人日程"` tab (index 24) in Godot `InnerWorldPanel`.

## 3. 3-Seed 365-Day Experimental Summary (`cmd/socialcheck`, step=300s)
- **Seed 35106 (Day 365)**: `total_schedule_entries=5415`, `negotiations_proposed=517`, `negotiations_accepted=517`, `PromiseBroken=444` (`both_absent=401`, `task_conflict=23`, `urgent_need=20`), `ConflictStarted=41`, `proactive_approaches=47`, `direct_expressions=25`, `signals_sent=1371`, `aff_p90=73.85`, `trust_p90=84.16`, `negative=4`, `saturated=10`.
- **18 Planning Tests (`TestPhase36B3All18PlanningTests`)**: All passed (normal `0.783s`, `-race` `2.734s`).
