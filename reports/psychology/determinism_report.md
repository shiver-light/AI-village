# Determinism & Persistence Consistency Report

Verified by `TestPhase35ZDeterminismSuite` (`engine/tests/phase35z_audit_test.go`) on `ten_strangers_baseline` (seed `35104`):
- **Test A (30-Day Repeatability)**: Two independent 30-day runs produced identical agent positions and `Needs.Social` values (`< 1e-9`).
- **Test B (SQLite Save/Reload Consistency)**: 15 days -> SQLite `SaveSnapshot` -> reload -> 15 days restored `Day 16` cleanly and completed at `Day 31` with zero errors.
- **Test E (Causal Recorder Isolation)**: Running 30 days with `CausalRecorder` enabled vs disabled produced identical agent positions and `Needs.Social` values (`< 1e-9`).
