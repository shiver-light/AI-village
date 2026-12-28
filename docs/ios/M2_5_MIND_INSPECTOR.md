# M2.5 — Mind Inspector & Social Network

## 1. Go Inspector & Network APIs (`engine/mobile/inspector.go`)

- **`GetAgentInspectorJSON(agentID)`**: Enriches `Engine.MindInspectorForAgent(agentID)` with:
  - `motivation_modules`: live `Mode` & `Weight` from `Motivation.Resolve` (`physiology`, `work`, `rest`, `social`, `romance`, `psychsexual`, `goals`, `entertainment`).
  - `psychsexual`: `Traits` (`SES`, `SIS1`, `SIS2`, `Wet`, `Gamma`, `AlphaGap`), `RuntimeState` (`APhys`, `C1`, `ECtrl`, `ShameMode`), `TargetEvaluations` (`UFan`, `UAct`, `BlockReason`, `Intent`), and `Stats`.
  - `directed_relationships`: asymmetric `A -> Target` metrics (`Familiarity`, `Trust`, `Affection`, `Intimacy`, `RomanticAttraction`, `SexualAttraction`, `Attachment`, `Conflict`, `Satisfaction`).
  - `goals`, `conflict_summary`, `commitments`, `causal_traces`.
- **`GetSocialNetworkJSON(layer, minThreshold)`**: Exports directed nodes & edges across `familiarity`, `trust`, `friendship`, `romantic`, `sexual`, and `conflict` layers.
- **`GetDyadicComparisonJSON(agentA, agentB)`**: Side-by-side asymmetric `A->B` vs `B->A` comparison (`rel_ab`/`rel_ba`, `attr_ab`/`attr_ba`, `cognition_ab`/`cognition_ba`, `psychsexual_ab`/`psychsexual_ba`, `trust_asymmetry`, `affection_asymmetry`).
- **`GetPsychologicalTimelineJSON(agentID)`**: Exports current needs, emotions, directed relations, causal traces, and memories for timeline correlation.

## 2. SwiftUI Inspector & Network Views (`ios/Microcosm/Features/Observation/`)

- **`AgentInspectorView.swift`**: 6 tabs (`概览`, `心理`, `动机`, `性心理`, `关系`, `记忆与因果`) + **Standard / Research Observer** toggle.
- **`SocialNetworkView.swift`**: Interactive directed network canvas with layer picker, threshold slider, tap-to-inspect agent, and tap-pair **DyadicRelationshipView** (`A->B` vs `B->A` side-by-side comparison).

## 3. Verification Results

- `cd engine && go vet ./... && go test -v -race ./mobile -run TestMicrocosmManager_WorldLifecycleAndTemplates`: **PASS** (`2.353s`).
- `MicrocosmTests.testMicrocosmManagerEndToEnd` (including `getSocialNetworkJSON`, `getAgentInspectorJSON`, `getPsychologicalTimelineJSON`, `getDyadicComparisonJSON`) on **iOS Simulator (`iPhone 15 Pro, iOS 17.4`)**: **PASS**.
- `MicrocosmTests.testMicrocosmManagerEndToEnd` on **iPhone 13 Pro Max (`iOS 26.3`)**: **PASS**.
