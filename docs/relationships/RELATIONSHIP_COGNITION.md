# Phase 3.5C-1 — Relationship Perception, Definition & Mutual Expectations

## 1. Architecture & Single Source of Truth
- **Package**: `engine/internal/relcognition/`
- **Sparse Graph**: `Manager` stores only active `RelationshipPair`s keyed by canonical unordered `PairKey(a, b)` (`min(a,b)|max(a,b)`).
- **Non-duplication**:
  - Phase 3 `relationship.Relationship` remains authoritative for `Affection`, `Trust`, `Respect`, `Familiarity`, and `Interest`.
  - Phase 3.5B-2 `attraction.AttractionState` remains authoritative for the 7 attraction dimensions (`Aesthetic`, `Sexual`, `Romantic`, `Emotional`, `Intellectual`, `Sensual`, `Social`); `relcognition` reads them via `AttractionSnapshot`.
  - `relcognition` owns directional relationship cognition, multi-layer `RelationshipIdentity`, `RelationshipBelief`, `MetaRelationshipPerception`, `RelationshipExpectation`, `RelationshipAgreement`, `PersonalRelationshipBoundary`, `RelationshipDiscrepancy`, `ThirdPartyRelationshipBelief`, and `SocialDisclosure`.

## 2. Four-Layer Relationship Representation
1. **A's Perception (`DirectionAtoB.Belief`)**: A's subjective hypotheses (`Unknown`, `Undetermined`, `Acquaintance`, `Friend`, `CloseFriend`, `AmbiguousRomance`, `RomanticPartner`, `Strained`).
2. **B's Perception (`DirectionBtoA.Belief`)**: B's independent subjective hypotheses (never auto-synced with A).
3. **Mutual Agreement (`Pair.Agreements`)**: Explicit shared commitments requiring mutual confirmation and matching `ProposerVersion`/`ResponderVersion`. Either party may unilaterally revoke via `RevokeAgreement`, preserving `Historical` identity (`HistFormerPartner`, `HistFormerFriend`).
4. **Third-Party Belief (`ThirdPartyRelationshipBelief`)**: Sparse observer beliefs updated only by direct observation (`RecordThirdPartyObservation`), never reading hidden states.

## 3. Cognitive Biases, Boundaries & Scale
- **2nd-Order Meta-Perception**: Strictly capped at 2nd order ("What I think B thinks of me/us") and computed solely from the observer's own `EvidenceLog`, `Dimensions`, and `RelationshipSchemaProfile` biases (`Projection`, `WishfulThinking`, `RejectionSensitivity`, `FalseConsensus`).
- **Boundaries**: `CanPerformAction` enforces `PersonalRelationshipBoundary` (`NoRomanticAdvances`, `NoPhysicalAffection`, `PersonalSpace`, etc.). High attraction or affection never overrides an explicit boundary or refusal.
- **Scale**: `O(E_active)` sparse storage and `StepDecay`, tested for 100, 500, and 1000 agents across 30-day and 365-day horizons.

## 4. HTTP Endpoints
- `GET /agents/{id}/relationship-cognition` — returns active `pairs` and `boundaries` for `{id}`.
- `GET /relationship-pairs/{a}/{b}` — returns the full `RelationshipPair` and 4-layer `RelationshipRepresentation`.
