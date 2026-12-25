# Causal Audit (`CausalTrace`)

- **Implementation**: `engine/internal/audit/causal_invariant.go` (`CausalRecorder`, `CausalTrace`).
- **Wired Path**: `Engine.decideNextActionLocked` records candidate actions, utility contributions, selected action, and current need/emotion snapshots without touching simulation RNG.
- **Verified Causal Chains**:
  1. `Loneliness / Social Need -> SocialDecider -> Interaction -> Familiarity/Affection/Trust update` (verified across 365-day `ten_strangers_baseline` where 0 initial relationships evolved into 45 met pairs with differentiated affection `0.00–99.94`).
  2. `Neuroticism -> Emotions.Anxiety` (verified in `parameter_sensitivity.csv`: `0.1505` at Neuroticism=0.10 vs `0.3756` at Neuroticism=0.90).
  3. `Conscientiousness -> Work utility & WorkSeconds` (verified in `parameter_sensitivity.csv`: `116,460s` at 0.10 vs `170,760s` at 0.90).
  4. `Personality differences -> Social & Work divergence` (verified in `ablation_summary.csv`: `A00` AvgAffection `30.15` vs `A02` uniform personality `9.89`).
