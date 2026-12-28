# M2.1 — Microcosm iOS App Foundation & World Management

## 1. Product & Branding

- **App Display Name**: `Microcosm`
- **Tagline**: *Create worlds. Observe lives.*
- **Core Engine / Runtime**: `Microcosm Engine` / `Microcosm Runtime` (backed by `engine/internal/runtime`, `engine/internal/template`, `engine/internal/scheduler`, and `SimulationCore.xcframework`).
- **Between Mountains / 山间**: Preserved as the built-in `village` world template without altering Go module paths, protocols, or existing save schemas.

## 2. Project Structure (`ios/Microcosm/`)

- `App/`: `MicrocosmApp.swift` (`BGTaskScheduler` + `scenePhase` checkpoint & catch-up hooks), `RootTabView.swift` (4 tabs: Worlds, Templates, Agents, Settings).
- `Core/`: `Models.swift` (Decodable DTOs matching Go `WorldSummaryItem`, `WorldStateDetail`, `AgentSummary`, `WorldEventItem`, `WorldTemplateItem`, `CharacterTemplateItem`, `SchedulerJobResult`).
- `DesignSystem/`: `Theme.swift` (adaptive Light/Dark low-saturation natural palette).
- `Services/`: `EngineService.swift` (serial `DispatchQueue` actor-safe wrapper over `MobileMicrocosmManager` & `MobileSession`).
- `Features/`:
  - `Worlds/`: `WorldsView.swift` (list, tap-to-open, swipe rename/clone/archive/delete with confirmation), `CreateWorldSheet.swift` (Quick & Advanced Setup).
  - `Simulation/`: `SimulationDetailView.swift` (world time, status, +1h/+1d/+7d, pause/resume, time scale, manual checkpoint, task cancel, offline catch-up, agent action summary, recent events).
  - `Templates/`: `TemplatesView.swift` (built-in & custom templates, instantiate & clone).
  - `Agents/`: `AgentsView.swift` (reusable adult agent library, random generation, multi-select for new worlds).
  - `Settings/`: `SettingsView.swift` (background/catch-up strategy, engine metadata).
- `Resources/`: `Info.plist`, `en.lproj/Localizable.strings`, `zh-Hans.lproj/Localizable.strings`.

## 3. Verification Results

- **Go Bridge (`engine/mobile`)**: `TestMicrocosmManager_WorldLifecycleAndTemplates` **PASS** (`0.69s` under `-race`).
- **iOS Simulator (`iPhone 15 Pro, iOS 17.4`)**: `MicrocosmTests.testMicrocosmManagerEndToEnd` **PASS** (`0.202s`); `Microcosm.app` launched (PID `74300`) and screenshot captured at `reports/ios_m2_1/microcosm_simulator_worlds.png`.
- **Physical iPhone (`iPhone 13 Pro Max, iOS 26.3`)**: `MicrocosmTests.testMicrocosmManagerEndToEnd` **PASS** (signed with Personal Team `P5XP9MKCP2`).
