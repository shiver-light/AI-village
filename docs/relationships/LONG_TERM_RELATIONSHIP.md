# Phase 3.5C-4A — Relationship Maintenance, Long-Term Attachment, Passion Dynamics & Companionate Love

## 1. 核心模型与复用
- **Package**: `engine/internal/longterm/`
- **Config**: `configs/long_term_relationship.yaml` (`LongTermConfig`)
- **多速率更新 (`StepDaily`)**：采用日级/周级/月级多速率更新活跃关系，避免每 Tick 全量遍历。

## 2. 激情动态、陪伴式爱情、无聊与满意度
- **激情动态 (`UpdatePassionEquilibrium`)**：采用目标平衡指数模型 `Passion(t+dt) = Target + (Passion - Target) * exp(-Rate * dt)`，由吸引、新鲜感、欣赏、共同成长、习惯化、关系无聊与外部压力共同决定；激情可维持、受压力下降并在共同成长或重新发现后恢复。
- **陪伴式爱情与无聊 (`UpdateCompanionateAndBoredom`)**：陪伴式爱情独立于激情与相处时长；关系无聊由 `max(0, DesiredNovelty - Novelty)` 驱动，低新鲜感需求者从规律习惯中获得舒适感而非无聊。
- **多时间尺度满意度 (`UpdateMultiTimescaleSatisfaction`)**：以 `24h`（日）、`168h`（周）、`720h`（月）三个独立时间常数进行指数平滑，单次普通争执不会清空长期满意度。
- **爱情三角与阶段分析**：`ClassifyLoveTriangle` 与 `ClassifyPhaseWithHysteresis`（含 3 天最小滞回窗口）仅作只读分析标签。

## 3. 调试接口与后续预留
- `GET /agents/{id}/long-term`、`GET /long-term/statistics`。
- Godot `InnerWorldPanel` 新增「长期关系」页签。
- 为 Phase 3.5C-4B（冲突与修复）、4C（依赖与沉没成本）、4D（分离与哀伤）及 4E（前任与复合）预留接口。
