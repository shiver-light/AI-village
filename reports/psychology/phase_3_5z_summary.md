# Phase 3.5Z — Psychology Integration, Causal Audit, Stability & Emergence Validation Summary

## 1. Scope & Engineering Consolidation
Phase 3.5Z audited all 29 domain modules and 2,131 exported properties in `engine/internal/` using Go AST analysis (`engine/cmd/audit/main.go`), cross-checked data ownership, causal chains, Utility AI decision breakdowns, information isolation, numerical stability, determinism, and 365-day natural emergence on the `ten_strangers_baseline` scenario (seed `35104`).

## 2. Key Findings & Fixes
- **Omniscient Stranger Read Fixed**: `RuleBasedSocialDecisionProvider.Decide` (`engine/internal/social/decision.go`) previously read `c.Likes` of visible strangers (`FirstMetAt == 0`) before any interaction. Fixed to gate `countShared(ObserverLikes, c.Likes)` behind `FirstMetAt > 0 || Familiarity >= 5.0`.
- **Causal Trace & Invariant Checker Added**: Added `CausalRecorder` (queryable by agent, event, action, time range; zero RNG side effects) and `SimulationInvariantChecker` (`Observe`/`Warn`/`FailFastForTests`) in `engine/internal/audit/causal_invariant.go`.
- **Utility AI Breakdown & Mind Inspector**: Added `behavior.BuildDecisionBreakdown`, `GET /agents/{id}/mind-inspector`, `GET /mind/group-overview`, and Godot `InnerWorldPanel` tab `"心理观察"` (index 22).
- **`ten_strangers_baseline` CLI Support**: Added `--scenario ten_strangers_baseline` in `engine/cmd/simulator/main.go` using `configs/ten_strangers_baseline.yaml` and seed `35104`.

## 3. Verification Highlights
- `TestTwoWorldIndistinguishability`: PASS (hidden preferences and hidden `B->A` affection/attraction do not alter `A`'s observable decisions).
- `TestPhase35ZDeterminismSuite` (Tests A, B, E): PASS (fixed-seed repeatability, SQLite save/reload mid-run, and causal-recorder on/off equivalence).
- `TestTenStrangersBaseline365DaysAndReports`: PASS in `79.427s` (`4.60 sim-days/s`, `45` pairs met from `0` initial relationships, `0` invariant violations).
