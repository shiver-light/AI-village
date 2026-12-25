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
