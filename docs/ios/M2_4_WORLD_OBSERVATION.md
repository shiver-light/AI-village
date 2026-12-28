# M2.4 — World Observation & Visualization

## 1. Visualization Architecture

`WorldObservationView` + `WorldMapScene` (SwiftUI + SpriteKit) strictly decouple rendering from the authoritative Go simulation:
- **Go Bridge (`engine/mobile/observation.go`, `engine/internal/storage/sqlite.go`)**:
  - `GetMapLayoutJSON()`: returns `64x64` map dimensions, building coordinates/footprints/capacities/privacy, day phase, weather, and template theme.
  - `GetAgentsObservationJSON()`: returns authoritative agent positions `(x, y)`, `indoors`, `building_id`, `action_type`, mapped `behavior_visual` (`walking`, `sleeping`, `eating`, `working`, `resting`, `conversation`, `group`, `private`), `dominant_emotion`, and `Appearance`.
  - `GetLocationDetailsJSON()`: aggregates occupants, capacity, privacy, and recent location events.
  - `GetEventsPaginatedJSON(offset, limit, actor, location, category)`: queries SQLite `events` table with pagination and category filtering (`daily`, `social`, `relationship`, `romantic`, `growth`, `conflict`, `group`, `world`).
  - `GetDailyChronicleJSON(day)`: rule-based daily chronicle summarizing real events for a given world day without LLM hallucination.
- **SpriteKit Scene (`WorldMapScene.swift`)**:
  - 4 template palettes (`village`, `island`, `coliving`, `psych_lab`), day/night lighting overlay (`dawn`/`day`/`dusk`/`night`), weather tint (`rain`/`clear`), original male/female character silhouettes with `Appearance` colors, smooth position interpolation (`SKAction.move`), behavior badges, tap-to-inspect agent/building, pinch zoom, pan, and **Follow Agent** camera tracking.
  - `SpriteView.isPaused` automatically pauses rendering when backgrounded, in Pure Data Mode, or during batch computation.

## 2. Verification Results

- `cd engine && go vet ./... && go test -v -race ./mobile -run TestMicrocosmManager_WorldLifecycleAndTemplates`: **PASS** (`2.366s`).
- `MicrocosmTests.testMicrocosmManagerEndToEnd` on **iOS Simulator (`iPhone 15 Pro, iOS 17.4`)**: **PASS**.
- `MicrocosmTests.testMicrocosmManagerEndToEnd` on **iPhone 13 Pro Max (`iOS 26.3`)**: **PASS**.
