# Utility AI Decision Audit

- **Entry Points**:
  - Personal/Daily Utility AI: `behavior.EvaluateCandidates` + `TendencyBiasForBehavior` + `HabitBonusForBehavior` + `behavior.ChooseBest` (`engine/internal/app/engine.go`).
  - Social Utility AI: `social.RuleBasedSocialDecisionProvider.Decide` + `Conflict.UtilityBonusForConflictAction` (`engine/internal/app/social_loop.go`).
- **Breakdown**: `behavior.BuildDecisionBreakdown` decomposes `NeedContribution`, `PersonalityContribution`, `EmotionContribution`, `PsychologyContribution`, `HabitContribution`, `ContextContribution`, and `FinalUtility`.
- **Dominance Check**: Over 365 days in `ten_strangers_baseline`, agents balanced work (`1,750–2,543h`), sleep (`3,030–3,813h`), eating (`694–729` meals), and visiting `12–18` distinct map locations; no single action or `Idle` permanently dominated.
