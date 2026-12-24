# Phase 3.5C-3B — Autonomy, Willingness, Mutual Consent & Personal Boundaries

## 1. 七层心理与行为许可隔离
- **Package**: `engine/internal/consent/`
- **Config**: `configs/consent.yaml` (`ConsentConfig`)
- **七层严格分离（`IntimacyDecisionContext`）**：
  1. `Attraction`（吸引）
  2. `Desire`（欲望）
  3. `Motivation`（`AutonomousMotivation` 与 `ControlledMotivation` 分离，高自主动机不可抵消胁迫）
  4. `Readiness`（多维心理准备度）
  5. `Willingness`（绑定 `(Agent, Counterparty, InteractionType, Context, Scope)` 的情境意愿）
  6. `Expression`（结构化表达，讨好与自我沉默不会生成同意）
  7. `Consent`（独立版本化状态机 `ConsentContext`）

## 2. 统一行为许可与 12 项必要条件
- 统一入口：`EvaluateInteractionEligibility`、`ValidateCurrentConsent`、`CanStartInteraction`、`CanContinueInteraction`、`RevokeConsent`、`InvalidateConsent`、`CompleteInteraction`。
- 必须同时满足：全员成年且年龄已知、全员具备决策能力、全员自愿且无胁迫、全员针对一致 `Scope` 与 `ContextVersion` 明确确认、无有效拒绝、无撤回、无边界冲突、未过期。
- **即时撤回与同 Tick 优先级**：`ResolveSameTickEvents` 确保 Priority 0（撤回/拒绝/能力丧失/边界冲突）恒先于 Priority 3（执行）生效。

## 3. 调试接口与后续预留
- `GET /agents/{id}/autonomy`、`GET /consent/statistics`。
- Godot `InnerWorldPanel` 新增「自主与同意」页签。
- 为 Phase 3.5C-3C~3F 预留统一行为许可门禁。
