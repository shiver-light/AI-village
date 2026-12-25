# Phase 3.6B-2 — Long-Term Relationship Dynamics Experiment Report

## 1. Code Audit Findings
1. **Saturation & Diminishing Returns**: `relationship.ApplyDelta` previously floored saturation at `0.20` and only capped `TypeGreeting` (`isMinor`), allowing `SmallTalk` (`+2.5`) and `WalkTogether` (`+4.2`) to push 26/396 ties to `>= 90` in 180 days.
2. **`PromiseBroken` Root Cause**: 14% of positive 2-person interactions scheduled a `tea_house` meeting 4 hours later regardless of sleep hours (`20:00 + 4h = 00:00`), and `stepCommitmentsLocked` emitted `PromiseBroken` even when neither party arrived (`both_absent`).
3. **Apology & Trust Coupling**: `TypeApologize` previously granted unconditional `+4.0` Affection and `+3.5` Trust before receiver evaluation.
4. **Disconnected Conflict/Resentment**: `Resentment`, `Disappointment`, `EmotionalSafety`, and `Avoidance` were not wired into `SocialDecider` utility or `Relationship` lifecycle degradation.

## 2. Implemented Fixes
- **`relationship.go`**: Added `Disappointment`, `Resentment`, `EmotionalSafety`, `RelationshipSatisfaction`, `Avoidance`, `PerceivedReciprocity`, `BenevolenceTrust`, `CompetenceTrust`, `ReliabilityTrust`, `Degraded`, `Terminated`, `TerminationReason`; strengthened saturation (`>=75` routine chat capped at `0.02`); blocked routine chat from restoring breached trust (`ReliabilityTrust < 0.35 || Resentment > 0.45`); added `StepDailyLifecycle` & `DegradeOrTerminate`.
- **`memory.go`**: Added `PerceivedIntent`, `AttributionConfidence`, `EmotionalIntensity`, `Unresolved`, `RecallCount`, `EventCategory`; unresolved severe negative memories decay at `0.15x` rate with a `0.25` floor.
- **`social/decision.go` & `social_loop.go`**: Wired `Resentment`/`Disappointment`/`Avoidance`/`EmotionalSafety`/`Terminated` into `RuleBasedSocialDecisionProvider`; routed `TypeApologize` through `Conflict.OfferApology`/`RespondToApology` without immediate trust restoration; gated tea commitments to waking hours (`7..20`) and classified `missed_both_absent` vs `missed_unilateral_no_show`.

## 3. 3-Seed 365-Day Experimental Results (`cmd/socialcheck`, step=300s)
Generated in `reports/experiments/phase_3_6b2/`:
- **Seed 35106 (Day 365)**: `mean=15.06`, `aff_p50=0.00`, `aff_p90=75.87`, `trust_p50=8.63`, `trust_p90=80.20`, `saturated(>=90)=11`, `negative=1`, `PromiseBroken=428` (`missed_both_absent=357`, `missed_unilateral_no_show=71`), `ConflictStarted=66`, `total_apologies=58`, `resolved_episodes=28`.
- **18 Acceptance Tests (`TestPhase36B2All18AcceptanceScenarios`)**: All 18 passed (normal `0.516s`, `-race` `4.326s`).
