# 多人交互状态机 (INTERACTION_STATE_MACHINE)

## 1. 状态流转
```
Proposed -> PendingResponse -> Accepted -> WaitingForParticipants -> Positioning -> Active -> Finishing -> Completed
```
任意可中断阶段可进入 `Rejected` / `Cancelled` / `Interrupted` / `Expired` / `Failed`。

## 2. 核心不变量
- 禁止自言自语（`InitiatorID != TargetID`）。
- 同一居民同一时刻最多处于一场交互中（`agentBusy` 互斥锁）。
- 参与者相互拒绝、超时、紧急生理需求中断或距离过远（`> 4.5` 格）时自动结算并释放所有参与者与位置资源。
- 支持最多 `max_participants: 4` 人的 `GroupTalk`，自动计算弧形/面对面站位与朝向。
- 结算通过 `Settled` 标志与 `EventID` 保证幂等，不重复累计关系变化。
