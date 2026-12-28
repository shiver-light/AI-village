# M2.5A — Agent Persistence & World Population Integration Report

## 1. Root-Cause Diagnosis

1. **Missing `json` struct tags on `config.CharacterConfig` and nested structs**:
   - `CharacterSchedule`, `CharacterPersonality`, `CharacterAppearance`, and `CharacterConfig` in `engine/internal/config/config.go` previously only carried `yaml:"..."` tags and no `json:"..."` tags.
   - Because `agentlib.AgentProfile` embeds `config.CharacterConfig` (and previously carried invalid `json:",inline"`), `encoding/json` marshaled fields such as `SelfEsteem`, `WakeHour`, `ClothingColor`, and `PsychSexual` in PascalCase while Swift's `CharacterTemplateItem` expected snake_case (`self_esteem`, `wake_hour`, `clothing_color`, `psychsexual`), causing field loss across Swift <-> Go roundtrips and restarts.
2. **`SaveAgentProfileJSON` version return & editor error handling**:
   - `AgentLibrary.Save` updated `ProfileVersion` on a value copy; `SaveAgentProfileJSON` now re-fetches the persisted profile before returning JSON.
   - `AgentEditorView` now surfaces `service.lastError` in-form, disables dismissal while `hasUnsavedChanges` is true, provides an explicit Cancel button with discard confirmation, and only dismisses when `saveAgentProfile` succeeds.
3. **World creation population binding & dynamic population gap**:
   - `CreateWorldRequest` previously lacked `generation_mode` and `selected_profile_ids` resolution from `AgentLibrary`, and `GenerateTemplatePopulation` did not skip already-selected IDs when filling from `baseBundle.Characters`.
   - `app.Engine` lacked safe step-boundary `AddAgent` and `RemoveAgent` APIs for running worlds.

## 2. Implemented Changes

- **Schema & Serialization**:
  - Added full snake_case `json:"..."` tags to `CharacterSchedule`, `CharacterPersonality`, `CharacterAppearance`, and `CharacterConfig` in `engine/internal/config/config.go`.
  - Added `ProfileVersion` to `agentlib.AgentProfile` (`engine/internal/agentlib/schema.go`) and version increment/persistence in `AgentLibrary.Save` (`engine/internal/agentlib/library.go`).
  - Added `SourceProfileID`, `ProfileVersion`, and `JoinedAtWorldSec` (`omitempty`) to `agent.Agent` (`engine/internal/agent/agent.go`) and Swift `AgentSummary` (`ios/Microcosm/Core/Models.swift`).
- **Template & World Creation**:
  - Updated `GenerateTemplatePopulation` (`engine/internal/template/population.go`) to honor `random` / `manual` / `hybrid` (`mixed`), preserve specified `PartialAgents` traits untouched, and avoid ID collisions with `baseBundle.Characters`.
  - Updated `CreateWorldJSON` (`engine/mobile/microcosm.go`) to resolve `selected_profile_ids` directly from `AgentLibrary` and record provenance + `MotivationOverrides` on created world agents.
- **Dynamic Population at Step Boundaries**:
  - Extracted shared `initAgentLocked` in `engine/internal/app/engine.go` and implemented `Engine.AddAgent` (adult-only `>= 18`, unique ID, residential capacity check, full subsystem initialization, stranger `"Unknown"` defaults) and `Engine.RemoveAgent` (cancels active interactions & commitments via `interaction.Manager.CancelAgentInteractions`, clears partner `InteractionID`, removes directed relationships via `relationship.Manager.RemoveAgent`, emits `AGENT_REMOVED`, preserves historical events).
  - Exposed step-boundary `WorldSession.AddAgent` / `RemoveAgent` (`engine/internal/runtime/session.go`) and `MicrocosmManager` bridges `AddAgentToWorldJSON`, `GenerateAndAddAgentToWorldJSON`, `RemoveAgentFromWorld` (`engine/mobile/agent_studio.go`).
- **SwiftUI (`ios/Microcosm`)**:
  - `AgentEditorView`: explicit error banner, saving state, cancel + unsaved-changes guard.
  - `CreateWorldSheet`: `Random` / `Manual` / `Hybrid` picker, multi-select `AgentMultiPickerView`, slot counter, validation, and error feedback.
  - `WorldPopulationView` + `SimulationDetailView`: manage running world residents (import from library, create new resident, random generate, swipe-to-remove with confirmation, provenance badges).

## 3. Verification

- Go `-race` tests (`cd engine && go test -race -v -run TestM25A ./mobile`):
  - `TestM25A_AgentLibraryPersistenceAcrossRestart`: PASS
  - `TestM25A_MixedWorldCreation2CustomPlus10RandomAndIsolation`: PASS (2 custom + 10 random = 12, cross-world & library edit/delete isolation verified)
  - `TestM25A_DynamicAddRemoveCapacityAnd30DaySim`: PASS (add/remove, 30-day headless simulation, save/close/reopen persistence, `house_01` capacity 3/3 enforcement)
- Go package suites (`agentlib`, `template`, `runtime`, `app`, `mobile`): PASS (`go vet ./...` PASS).
- iOS Simulator (`iPhone 15 Pro`, `MicrocosmTests`): `testM25AAgentPersistenceAndDynamicPopulation` + `testMicrocosmManagerEndToEnd` PASS (2/2, 0 failures).
- Physical iPhone (`iPhone 13 Pro Max`, `iphoneos27.3` arm64): `Microcosm` + `MicrocosmTests` build and signing (`DEVELOPMENT_TEAM=P5XP9MKCP2`) succeeded; test-runner installation was interrupted by `CoreDevice` (`IXRemoteErrorDomain, code 6: Connection interrupted`).
