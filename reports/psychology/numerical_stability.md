# Numerical Stability & Time Scales

- **Time Scales**:
  - Tick-level (`dt`): `Needs.UpdatePassive`, `Emotions.Update`, `Psych.StepDynamics`, `AttrGraph.StepDecayAll`, `ExpMgr.StepDelayedAndDecay`.
  - Periodic (`60s`–`1h`): `MetaMgr.StepAgent`, `RelCog.StepDecay`, `Courtship.StepLifecycle`, `Intimacy.StepAll`, `Consent.StepLifecycle`, `PostIntimacy.StepDueEvaluations`.
  - Daily (`dayChanged`): `LongTerm.StepDaily`, `Conflict.StepDecay`, `RelStructs.ResetDailyResources`.
- **Runtime Invariant Verification**:
  - `SimulationInvariantChecker` in `FailFastForTests` mode monitored `Needs.Hunger`, `Needs.Energy`, `Needs.Social`, `Emotions.Anxiety`, and `Emotions.Loneliness` across 35,040 steps (365 days) of `ten_strangers_baseline`: **0 NaN, 0 Inf, 0 out-of-range violations**.
