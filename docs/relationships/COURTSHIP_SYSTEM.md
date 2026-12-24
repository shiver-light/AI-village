# Phase 3.5C-2 — Autonomous Courtship, Romantic Signaling, Social Risk & Relationship Formation

## 1. 模块与数据流
- **Package**: `engine/internal/courtship/`
- **Config**: `configs/courtship.yaml` (`CourtshipConfig`)
- **状态分离**:
  - `CourtshipMotivation` 将 `Attraction`、`SexualAttraction`、`RomanticInterest`、`RelationshipDesire`、`CourtshipIntent`、`ExpressionIntent`、`RelationshipReadiness` 与 `CommitmentReadiness` 分离，杜绝单阈值自动表白。
  - `CourtshipState` 采用并行子状态（`InterestState`, `ExpressionState`, `OpportunityState`, `ResponseState`, `PursuitState`, `ProposalState`）。

## 2. 社交信号与有限理性博弈
- **信息隔离**: `SocialSignal` 将可观测字段（`Clarity`, `Ambiguity`, `Cost`, `PersonalSpecificity`, `Exclusivity`, `Visibility`）与模拟器私有字段（`ActualIntent`, `UnderlyingMotivation`）隔离。接收方 `InterpretSignal` 仅读取可观测字段，按 `SourceActionID` 去重并保留 `Unknown` 选项。
- **透明度错觉**: 发送方主观 `PerceivedSignalClarity` 独立保存，不会同步给接收方。
- **有限理性与风险评估**: `EvaluateCandidateActions` 支持 Level 0/1/2 推理深度、前景理论价值函数（`V(x)=x^alpha`, `-lambda*|x|^beta`）、信息价值（`ExpectedInformationGain`）与预期后悔（`ExpectedFutureRegret`）。

## 3. 邀约、拒绝边界与共同确认
- **边界先于效用**: `IsActionBlockedByRejectionOrBoundary` 在效用计算之前执行。明确浪漫拒绝、保持距离或无接触边界**不会**随时间冷却自动过期，高吸引亦无法绕过。
- **邀约生命周期**: `Invitation` 支持 `Proposed` -> `Delivered` -> `Accepted` / `CounterProposed` / `Declined` / `Cancelled` / `Expired` / `Completed` 及时间冲突检测。
- **关系确认**: 浪漫伴侣身份必须经由 `relcognition.Manager` 双方一致版本确认生效，静默与 `NeedTime` 均不视作接受。

## 4. 调试接口与后续预留
- `GET /agents/{id}/courtship`：返回角色追求画像、目标状态、候选效用拆解、邀约与信号记录。
- `GET /courtship/statistics`：返回全局追求与信号统计指标。
- 为 Phase 3.5C-3（多元亲密形式与同意机制）、3.5C-4（关系维持与冲突修复）与 3.5D（嫉妒与背叛）预留接口。
