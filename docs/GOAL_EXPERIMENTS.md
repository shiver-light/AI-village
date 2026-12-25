# Goal Experiments (Phase 3.6A)

Automated verification in `engine/tests/goals_test.go` (`TestGoalExperimentsAtoE`):
- **Experiment A**: 10 agents (`ten_strangers_baseline`), 30 days, LLM off, Courtship off -> verifies real task completions, artifacts, multi-day traces, and survival maintenance.
- **Experiment B**: Paired ablation (`Goals.Enabled=true` vs `false`, 30 days).
- **Experiment C**: Same personality, different goal templates (`tpl_writing` vs `tpl_explore`) -> distinct action types & locations.
- **Experiment D**: Blocked location (`library`) -> preserves progress, avoids retries during cooldown, resumes after cooldown.
- **Experiment E**: 365-day stability with `Goals` active and `SimulationInvariantChecker` (`FailFastForTests`), verifying 0 duplicate evidence, 0 invalid progress, and 0 invariant violations.
