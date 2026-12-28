# M2.2 — Template Studio

## 1. Template Library & Editor (`ios/Microcosm/Features/Templates/`)

- **Template Library (`TemplatesView.swift`)**:
  - Splits templates into **Built-in (Read-only)** (`village`, `island`, `coliving`, `psych_lab`) and **Custom**.
  - Supports viewing details (`TemplateDetailView`), instantiating worlds, cloning built-in/custom templates, creating blank templates, renaming, deleting custom templates (without deleting worlds created from them), and importing/exporting YAML or JSON.
- **7-Section Template Editor (`TemplateEditorView.swift`)**:
  1. **General**: Name, description, default simulation days.
  2. **Population**: Count (`2..24`), age range (`18..85`), personality mode, initial relationship mode.
  3. **Environment**: Enclosure (`open`/`closed`), add/edit/delete/drag-reorder (`onMove`) `LocationSpec` entries (name, capacity, privacy slider).
  4. **Scenario Rules**: Daily schedule mode, end condition (`none`/`fixed_days` + `max_days`), free grouping.
  5. **Motivation**: Preset, `psychsexual_mode` (`off`/`shadow`/`active`), `active_drive_weight` slider.
  6. **Psychology & Evolution**: `evolution_enabled` toggle + expandable **Advanced Parameters** with English names, Chinese explanations, defaults, and **Reset to Defaults**.
  7. **Runtime**: TimeScale, StepSeconds.
  - Unsaved changes confirmation alert on Cancel/Dismiss.

## 2. Go-Side Validation & 1-Day Trial Run (`engine/internal/template/` + `engine/mobile/microcosm.go`)

- **`ValidateTemplateDetailed` (`schema.go`)**: Single source of truth in Go returning `ValidationReport` with `Errors` (blocking) and `Warnings` (advisory), checking adult age (`>= 18`), accessible capacity (`>= population.count`), schema version compatibility, location connections, and psychsexual/step constraints.
- **`TrialRunTemplate` (`manager.go`)**: Instantiates an isolated temporary world in `os.MkdirTemp`, steps 1 full simulated day (`86400s`), reports `initialized`, `agents_active`, `event_count`, `locations_visited`, `invariant_violations`, and `elapsed_ms`, then cleans up all temp files.

## 3. Verification Results

- `cd engine && go test -v -race ./internal/template/... -run TestTemplate_DetailedValidationAndTrialRun`: **PASS** (`10.68s`, `TrialRun island_6`: `elapsed=10652.1ms`, `events=574`, `active=6`, `inv=0`).
- `cd engine && go test -v -race ./mobile -run TestMicrocosmManager_WorldLifecycleAndTemplates`: **PASS** (`4.16s`).
- `MicrocosmTests` (`testMicrocosmManagerEndToEnd` including blank template creation, validation, 1-day trial run, YAML export/import, and delete) on **iOS Simulator** & **iPhone 13 Pro Max (`iOS 26.3`)**: **PASS**.
