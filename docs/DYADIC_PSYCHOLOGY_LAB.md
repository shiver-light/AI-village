# Dyadic Psychology Lab V0.2 (`dyadiclab`)

## 1. Overview & Isolation

**Dyadic Psychology Lab V0.2** extends V0.1 with continuous-time dynamic equilibrium, explicit causal state transition rules, idempotent event consumption, behavioral lifecycle/communicative-purpose gating, and multi-seed / ablation verification under `engine/internal/dyadiclab/` and `engine/cmd/dyadiclab/`.

It validates whether a minimal love and intimacy psychological model can generate real, executable, autonomous social-romantic behavior through the full loop:

`Psychological State -> Subjective Observation -> Motivation Competition -> Candidate Actions -> Seeded Selection -> Independent Partner Response -> Execution & Causal Events -> Prediction-Error Learning -> Next-Step State`

### Strict Isolation Guarantees
- **Zero main-world dependencies**: Does NOT import or depend on main-world lifecycle (`app`), map (`world`), pathfinding, occupation, resident scheduling, SQLite (`storage`), Godot (`renderer`), LLMs (`llm`), or external network services.
- **No main-world mutation**: Does NOT alter existing 12 residents' psychology, actions, relationships, saves, or `--psych-experiment`.
- **Two adults only**: Enforces `Age >= 18` for both participants.

## 2. Minimal Psychological Data Model (17 Core Variables)

All 17 psychological variables are continuous floats constrained to `[0, 1]` and stored independently for `A -> B` and `B -> A` (never shared):

| Category | Variables |
|---|---|
| **A. Stable Traits (4)** | `RomanticDrive`, `SexualDrive`, `AttachmentAnxiety`, `AttachmentAvoidance` |
| **B. Dynamic Needs (5)** | `RomanticNeed`, `SexualNeed`, `IntimacyNeed`, `SecurityNeed`, `AutonomyNeed` |
| **C. Target-Specific Relationship States (6)** | `RomanticAttraction`, `SexualAttraction`, `Intimacy`, `Trust`, `Attachment`, `Commitment` |
| **D. Subjective Cognitive Predictions (2)** | `ExpectedPositiveResponse`, `PerceivedRejectionRisk` |

Formal relationship identity (`RelationshipStatus`: `Stranger`, `Acquainted`, `Dating`, `Partner`, `Separated`) is strictly separated from unilateral `Commitment`.

## 3. Executable Action Set (19 Actions)

- **Passive / Observation**: `Observe`, `Wait`, `DoNothing`
- **Social / Connection**: `Approach`, `StartConversation`, `ContinueConversation`, `SelfDisclosure`
- **Invitation**: `Invite`, `AcceptInvitation`, `DeclineInvitation`
- **Romantic / Sexual Expression**: `ExpressRomanticInterest`, `ExpressSexualInterest`
- **Relationship**: `ProposeRelationship`, `AcceptProposal`, `DeclineProposal`, `EndRelationship`
- **Autonomy / Distance**: `RequestSpace`, `Withdraw`
- **Consensual Intimacy**: `IntimateInteraction` (abstract, non-explicit, strictly gated by bilateral adult consent)

## 4. Motivation Competition & Subjective Isolation

- **Unified Utility**:
  `Utility(action) = ExpectedNeedSatisfaction + ExpectedRelationshipBenefit + LearnedReward - ExpectedRejectionCost - AutonomyCost - AttachmentAvoidanceCost - ActionEffort + BaselineBias`
- **Softmax Selection**: Numerically stable Softmax over eligible actions only, sampled via seeded `math/rand`.
- **Information Isolation**: `BuildObservation` constructs an `Observation` struct containing only observable profile attributes, public status, expressed boundaries, and prior observable events—never the counterpart's private psychological state or memory.
- **Hard Boundaries & Consent**: Explicit refusal sets non-auto-expiring boundaries; attraction, status, past acceptance, silence, or expected positive response never substitute for explicit consent.

## 5. Controlled Scenarios (`configs/experiments/dyadic/`)

- `d01_mutual_attraction.yaml`: High mutual romantic attraction, low avoidance.
- `d02_unrequited_attraction.yaml`: Asymmetric attraction (`A -> B` high, `B -> A` low).
- `d03_romantic_sexual_split.yaml`: Independent romantic vs sexual attraction channels.
- `d04_approach_avoidance.yaml`: High attachment avoidance & perceived rejection risk.
- `d05_rejection_learning.yaml`: Explicit boundary & rejection learning while preserving unrelated legal actions.
- `d06_free_evolution.yaml`: Two adult strangers with attraction emerging from preference matching and experience.

## 6. CLI & Makefile Usage

```bash
# List scenarios
cd engine && go run ./cmd/dyadiclab --list-scenarios

# Run a single scenario
cd engine && go run ./cmd/dyadiclab --scenario d06_free_evolution --days 30 --seed 20261224 --report-dir ../reports/dyadic

# Run via Makefile
make dyadic-test
make dyadic-lab DYADIC_SCENARIO=d06_free_evolution DYADIC_DAYS=30 DYADIC_SAMPLES=1
make dyadic-experiment
```

Reports are written to `reports/dyadic/<scenario>/<seed>/` (`manifest.json`, `decisions.jsonl`, `events.jsonl`, `states.csv`, `metrics.json`, `summary.json`).
