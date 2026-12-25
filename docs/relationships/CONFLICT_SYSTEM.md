# Phase 3.5C-4B — Relationship Conflict, Emotional Escalation, Apology, Forgiveness and Repair

## 1. Overview & Scientific Boundaries
This module (`engine/internal/conflict/`) models natural interpersonal conflict formation, subjective causal attribution, emotional flooding, communication withdrawal, grievance rumination, apology, forgiveness, commitment-based trust recovery, and relationship resilience.

- **Non-scripted emergence**: Conflicts arise strictly from simulated events (e.g., missed promises, tone misinterpretation during argumentative interactions, unmet expectations, stress spillover) without hardcoded storylines or forced breakups.
- **Subjective isolation**: Each party holds an independent `DirectionalConflictAppraisal`. An apology's `InternalMotivation` is strictly isolated from the receiver's `PerceivedSincerity`, which is computed solely from observable cues, receiver trust, and bounded `NegativeSentimentOverride` (capped at `<= 0.45` on ambiguous evidence).
- **Engineering assumptions**: Numerical weights, decay rates, and thresholds in `configs/conflict.yaml` are configurable simulation assumptions, not validated clinical laws.

## 2. Core Data Structures
- **25 `ConflictTriggerType`s**, **17 `UnderlyingNeed`s**, **12 `AttributionCandidate`s**.
- **Gottman 4 patterns**: `PatternCriticism`, `PatternContempt`, `PatternDefensiveness`, `PatternWithdrawal`.
- **8 `WithdrawalReason`s**: including `WithdrawalBoundaryRequestedDistance`, which sets `BoundaryRequestedDistance = true` and is never auto-cleared by time cooling.
- **11 `ConflictStage`s**: from `StageLatentTension` through `StageSurfaceReconciliation` (keeps `Resolved = false`) and `StageResolved`.
- **`GrievanceMemory`**: separates `RuminationCount` (internal reactivation) from `RecurrenceCount` (actual new occurrence of the same trigger).
- **`RepairCommitment`**: behavioral follow-through tracking; fulfilling commitments drives `TrustRecovery` independently of `Forgiveness`.

## 3. Configuration & Isolated Experiment
- `configs/conflict.yaml`: module toggles and dynamics rates (`conflict_merge_window_hours`, `flooding_decay_per_hour`, `anger_decay_per_hour`, `resentment_decay_per_day`, etc.).
- `configs/ten_strangers_conflict.yaml`: isolated 10-stranger scenario (`P01`–`P10`, seed `35104`, zero pre-existing relationships across all 45 pairs).

## 4. Persistence & APIs
- SQLite `WorldSnapshot.ConflictJSON` + normalized tables (`conflict_episodes`, `grievance_memories`, `apology_records`, `repair_commitments`).
- HTTP endpoints: `GET /agents/{id}/relationship-conflicts` and `GET /conflicts/statistics`.
- Godot `InnerWorldPanel`: `"冲突修复"` tab (index 21).
