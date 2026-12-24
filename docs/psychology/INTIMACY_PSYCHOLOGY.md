# Phase 3.5C-3A — Intimacy, Sexual Psychology & Emotional Coupling

## 1. 模块边界与复用原则
- **Package**: `engine/internal/intimacy/`
- **Config**: `configs/intimacy_psychology.yaml` (`IntimacyConfig`)
- **唯一数据源**：复用 `personality.Traits`、`drives`（`Libido`）、`attraction.SparseGraph`（7 维吸引、`Novelty`/`Familiarity`/`Habituation`）与 `metacognition`（自我觉察度），不重复维护同义状态。
- **成年人限定与许可隔离**：未成年人及未知年龄 Agent 严格禁用性欲及性心理耦合（`TargetSexualDesire = 0`）。`CanExecuteIntimateAction` 在 Phase 3.5C-3A 恒返回 `false`，高欲望/高依恋/伴侣身份均不可替代 Phase 3.5C-3B 的明确同意。

## 2. 情感耦合矩阵与防正反馈失控
- **24 条方向性耦合规则**：涵盖 `LoveToDesire`、`DesireToRomance`、`IntimacyToAttachment`、`TrustToIntimacy`、`AutonomyThreatToAvoidance` 等。
- **快照与有界连续时间更新**：
  - `StepCoupling` 基于上一时间步不可变快照计算，更新顺序无关。
  - 采用全局阻尼（`global_damping`）、单规则贡献上限（`max_contribution_per_rule`）、双曲正切饱和（`tanh(sat_k * ...)`）与基线指数恢复（`Target_i + (State_i - Target_i) * exp(-Rate_i * dt)`），确保闭环反馈不会无限膨胀或饱和至 `1.0`。

## 3. 自发/回应性欲望、亲密动机与冲突
- **双重控制与欲望激活**：独立保存 `BaselineExcitation` / `ContextualExcitation` / `TargetExcitation` 与 `BaselineInhibition` / `ContextualInhibition` / `EmotionalInhibition` / `SocialInhibition`，同时保留 `EffectiveDesire` 与 `InternalTension`。
- **四层亲密动机**：20 种非互斥动机共存，支持 `Latent` / `Perceived` / `Interpreted` / `Expressed` 四层表示及可配置误归因。
- **接近-回避冲突**：结合 `HysteresisMargin` 与 `MinStateDurationHours`，防止无外部变化时的高频震荡。
- **关系特定依恋与意义**：同一 Agent 对不同对象可呈现不同的 `AttachmentAnxiety` / `AttachmentAvoidance` / `AttachmentSecurity` 与 13 维主观 `Meanings`。

## 4. 调试接口与后续预留
- `GET /agents/{id}/intimacy`、`GET /intimacy/pairs/{a}/{b}`。
- Godot `InnerWorldPanel` 新增「亲密心理」页签。
- 为 Phase 3.5C-3B（自愿与明确同意）及 3.5C-3C~3F 预留接口。
