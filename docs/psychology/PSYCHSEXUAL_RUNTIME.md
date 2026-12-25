# Psychosexual Runtime Foundation (`Phase 3.7A-1`)

## 1. Overview & Shadow Mode
`psychsexualadapter.RuntimeManager` integrates the standalone `psychsexual` dual-control & excitation-transfer engine into the Between Mountains main world in **Shadow Mode**:
- **Real world inputs**: reads `WorldTime`, `Indoors`/crowd `Privacy`, deduplicated negative `WorldEvent`s, actor-owned `AttrGraph` sexual attraction, and `RelCog` perceived reciprocity.
- **Real state evolution**: advances `APhys`, `C1`, `ECtrl`, `RefractorySec`, and `CooldownSec` using simulated time (`dt = worldTime - LastUpdateAt`).
- **Zero behavioral side effects**: `ExecutionStatus` is always `NotSubmitted`; Utility AI action selection and main-world RNG (`e.RNG`) are untouched.

## 2. Responsibility Matrix (Old vs New Psychology Modules)
| Domain | Existing Main-World Module | Psychosexual Runtime (`M19_PSYCHSEXUAL_DRIVE`) |
|---|---|---|
| **Baseline Libido / Drive** | `drives.DriveProfile` (`Libido`) | `Traits.SES`, `Traits.Wet` (excitation transfer sensitivity) |
| **Target Sexual Attraction** | `attraction.SparseGraph` (`Dimensions["sexual"]`) | Consumed read-only as `TargetObservation.SexCue` |
| **Situational Arousal** | `intimacy.Manager` (`DualControlExtended`) | `State.APhys`, `State.C1`, `StepMetrics.AFree` |
| **Psychological Inhibition** | `intimacy.Manager` / `consent.Manager` | `Traits.SIS1` (perf anxiety), `Traits.SIS2` (risk), `Traits.AlphaGap` |
| **Subjective Willingness / Consent** | `consent.Manager` (7-layer gate, authoritative) | `TargetObservation.PerceivedReciprocity` (never treated as consent) |
| **Observer / Shadow Telemetry** | `audit.CausalRecorder` | `TelemetrySink` (`causal_trace.jsonl`, `state_transitions.jsonl`, `summary.json`) |

## 3. Trait Loading Priority (`ResolveTraits`)
1. **Explicit character config** (`CharacterConfig.PsychSexual.*float64`, preserving explicit `0.0`).
2. **Personality heuristic derivation** (`DeriveTraitsFromAgent`, when `trait_derivation_enabled: true`).
3. **Module default config** (`configs/psychsexual.yaml` `default_traits`).

## 4. Lifecycle & Time-Advance Semantics
- `AdvanceState(dtMinutes, negEvent, disinhibition)`: called **once per agent per interval** (`update_interval_sim_seconds`, default `300s`), never repeated across multiple targets.
- `EvaluateDrive(sig)` & `EvaluateIntent(sig, sample)`: read-only queries against the updated state snapshot; never trigger premature refractory/cooldown feedback.
- `ApplyExecutionFeedback(...)`: reserved for future Phase 3.7A-2 execution integration.
- All decay (`exp(-Lambda*dt)`) and cooldowns (`RefractorySec`, `CooldownSec`) use simulated seconds, independent of render FPS or speed multiplier.

## 5. Information Isolation & Adult Eligibility
- Residents with `Age < min_adult_age` (18) are never initialized and never evaluated as targets.
- `TargetObservation` only reads actor-owned `AttrGraph` / `RelCog` beliefs and observable environment; target residents' private `PsychSexual` state is never accessed.

## 6. Causal Logging & Persistence
- Events: `PsychSexualInitialized`, `PsychSexualStimulus`, `PsychSexualStateChanged`, `PsychSexualDriveEvaluated`, `PsychSexualDriveActivated`, `PsychSexualIntentEvaluated`, `PsychSexualBlocked`.
- Levels: `Summary`, `Trace` (default), `Debug`.
- Persistence: serialized via `WorldSnapshot.PsychSexualJSON` in SQLite; backward-compatible with older snapshots.

## 7. Known Limitations (Phase 3.7A-1)
- Shadow Mode only: intents are not yet submitted to Utility AI action competition (`M19_PSYCHSEXUAL_DRIVE` status = `Connected`, not `Executed`).
- `OffloadCue` defaults to `0.0` in main world until explicit consensual role-context signaling is wired in a later phase.

## Phase 3.7A-2 Active Motivation Integration (`active` mode)

When `integration_mode: active` (and `enabled: true`) in `configs/psychsexual.yaml`, the Psychosexual Runtime participates in Utility AI motivation competition without double-counting `Libido` or `SexualAttraction`:

1. **Modes**:
   - `off`: Psychosexual runtime disabled; zero impact on world state or RNG.
   - `shadow`: Evaluates state, drives, and intents and logs causal traces without altering Utility AI decisions.
   - `active`: Computes `ActiveProposal` from non-expired `TargetEvaluations` (or `SelfEvaluation`) weighted by `active_drive_weight` (`0.35` default) and competes against work, rest, social, romantic, and personal goals.
2. **Action Mapping**:
   - `Ignore`: no drive boost.
   - `Fantasy`: internal solo reflection/rest (`RestBonus`), committed internally without target interaction.
   - `Withdraw`: withdrawal/rest (`RestBonus`), avoiding forced social engagement.
   - `Probe`: social exploration (`TypeSmallTalk` toward evaluated target).
   - `Initiate`: explicit romantic/sexual approach (`TypeExpressInterest` toward evaluated target).
3. **Bilateral Decision & Boundaries**:
   - Targets evaluate incoming `Probe` / `Initiate` independently via `EvaluateTargetResponse` using their own `HardLimits`, `UAct`, `Cooldown`, and `Refractory` alongside `InteractionManager` / `ConsentManager` / `RelCog` boundaries, without reading initiator private state.
4. **Idempotent Outcome Feedback & Counterfactuals**:
   - `RecordExecutionOutcome` deduplicates via `AppliedOutcomes[causalID]` and distinguishes `competition_lost`, `environment_blocked`, `rejected`, `withdrawn`, `completed`, and `committed_internal`.
   - `ApplyExecutionFeedback` is invoked only on genuine `completed`, `rejected`, or `committed_internal` outcomes (never on `competition_lost` or `environment_blocked`).
   - When `counterfactual_enabled: true`, `RecordCompetitionAndCounterfactual` logs whether removing the psychosexual drive would have changed the chosen action (`action_changed`) or target (`target_changed`) and the `score_delta`.
