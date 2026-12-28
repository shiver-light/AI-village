# M2.3 — Agent Studio

## 1. Go-Side Agent Library, Presets & Schema (`engine/internal/agentlib/`)

- **Parameter Schema Metadata (`schema.go`)**:
  - `GetParameterSchema()` exports unified metadata (`field_id`, `english_name`, `chinese_name`, `module`, `category`, `min`, `max`, `default_value`, `editable`, `psych_meaning`, `engine_role`) directly from Go.
  - Explicit variable classification:
    - **Editable `Trait`**: 12 `Personality` dimensions + `PsychSexual` (`SES`, `SIS1`, `SIS2`, `Wet`, `Gamma`, `AlphaGap`, `Plasticity`, preserving `*float64` explicit `0.0` vs unset).
    - **Read-only `Context` / `Derived`**: `SexCue` (`Context`), `AFree` / `UFan` / `UAct` / `SexualAttraction` (`Derived`).
  - `ValidateAgentProfile`: enforces `Age >= 18`, `[0,1]` personality/trait bounds, `[0, 1.5]` `AlphaGap`, and finite values.
- **7 Built-in Presets (`presets.go`)**: `balanced`, `introverted`, `extraverted`, `empathetic`, `independent`, `ambitious`, `emotionally_sensitive`.
- **Agent Library & Deterministic Batch Generator (`library.go`)**:
  - `AgentLibrary`: seeded from `configs/characters.yaml`, persisted independently of running worlds (`<dataRoot>/agents/`), supports search, create, clone, delete, YAML/JSON import & export.
  - `GenerateBatch`: deterministic seeded population generation (`1..24` adults) with configurable age range, preset baseline, and diversity spread.

## 2. Mobile Bridge & SwiftUI Agent Studio

- `engine/mobile/agent_studio.go`: exposes `ListAgentLibraryJSON`, `SaveAgentProfileJSON`, `CloneAgentProfile`, `DeleteAgentProfile`, `GenerateAgentBatchJSON`, `ListAgentPresetsJSON`, `GetAgentSchemaJSON`, `ValidateAgentProfileJSON`, `ImportAgentsData`, `ExportAgentData`.
- `ios/Microcosm/Features/Agents/`: `AgentsView.swift` (search, swipe clone/export/delete, batch generator sheet, Go parameter dictionary sheet, YAML/JSON import), `AgentEditorView.swift` (Identity, Personality + Presets, Psychsexual Traits + reset to defaults, Goals & Evolution).

## 3. Verification Results

- `cd engine && go test -v -race ./internal/agentlib/...`: **PASS** (`1.653s`, covering schema classification, explicit `0.0` YAML roundtrip, underage `<18` rejection, 12-agent `characters.yaml` import, CRUD, and deterministic 6/12-agent batch generation).
- `cd engine && go test -v -race ./mobile -run TestMicrocosmManager_WorldLifecycleAndTemplates`: **PASS** (`2.163s`).
- `MicrocosmTests.testMicrocosmManagerEndToEnd` on **iOS Simulator (`iPhone 15 Pro, iOS 17.4`)**: **PASS**.
- `MicrocosmTests.testMicrocosmManagerEndToEnd` on **iPhone 13 Pro Max (`iOS 26.3`)**: **PASS**.
