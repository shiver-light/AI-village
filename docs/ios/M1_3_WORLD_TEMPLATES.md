# M1.3 — World Template Framework

## 1. Template Schema & Capabilities

`engine/internal/template` implements a complete, YAML/JSON-serializable `WorldTemplate` schema (`schema.go`) with strict validation (`ValidateTemplate`):
- **Metadata**: `id`, `name`, `description`, `version`, `built_in`
- **Population**: `count` (`2..24`), `min_age` (`>= 18` enforced), `max_age`, `gender_weights`, `occupation_pool`, `personality_mode`, `generation_mode` (`hybrid` | `random` | `manual`), `partial_agents`
- **Environment**: `map_id`, `map_file`, `enclosure` (`open` | `closed`), `locations` (`id`, `name`, `type`, `capacity`, `privacy`, `accessible`, `allowed_activities`, `available_resources`, `connected_to`) — enforces accessible capacity `>= population.count`
- **ScenarioRules**: `daily_schedule_mode`, `group_tasks`, `random_task_pool`, `allow_cooperation`, `allow_competition`, `free_grouping`, `resource_limits`, `end_condition` (`none` | `fixed_days`), `max_days`
- **Motivation / Psychology / Evolution**: `preset`, `modules`, `agent_overrides`, `psychsexual_mode` (`off` | `shadow` | `active`), `psychsexual_active_weight`, psychology module toggles, evolution flags
- **Runtime & InitialState**: `default_days`, `time_scale`, `step_seconds`, `disable_llm`, `relationship_mode` (`strangers` | `partial_acquaintance` | `custom`), `memory_mode`, `resource_distribution`

## 2. Built-in Runnable Templates (`builtins.go`)

| Template ID | Name | Default Pop | Default Days | Enclosure |
|---|---|---:|---:|---|
| `village` | Village 山间村落 | 12 | Unlimited (`0`) | `open` |
| `island` | Island 海岛真人秀 | 12 | 30 | `closed` |
| `coliving` | Co-living 合租公寓 | 6 | 90 | `closed` |
| `psych_lab` | Psychology Lab 心理实验室 | 2 | 30 | `closed` |

## 3. Manager & Mobile Bridge Integration

- `TemplateManager` (`manager.go`): `ListTemplates`, `GetTemplate`, `CreateTemplate`, `CloneTemplate`, `UpdateTemplate`, `DeleteTemplate`, `ValidateTemplate`, `ImportTemplate`, `ExportTemplate`, `InstantiateWorld` (read-only protection for built-ins, `ConfigSnapshot` isolation on instantiation).
- `engine/mobile/probe.go`: exposes `ListTemplatesJSON()` and `(*Session).OpenWorldFromTemplate(configRoot, dataRoot, templateID, population, seed)`.

## 4. Verification Results (`go test -v ./internal/template/...`)

- `TestTemplate_BuiltInsValidationExportImportAndIsolation`: **PASS** (0.04s)
- `TestTemplate_PopulationGeneratorHybridAndCustomSizes` (16 agents, hybrid partial+generated, deterministic): **PASS** (0.00s)
- `TestTemplate_SimulateAllFourBuiltIns7And30Days`: **PASS** (97.11s total, `0` invariant violations):
  - `psych_lab` (pop=2, 30d): `6,011.1 ms`, `3,539` events, `0` violations
  - `coliving` (pop=6, 30d): `38,579.3 ms`, `21,018` events, `0` violations
  - `island` (pop=12, 7d): `25,183.2 ms`, `17,743` events, `0` violations
  - `village` (pop=12, 7d): `27,266.5 ms`, `10,128` events, `0` violations
