# 社会关系引擎规划 (SOCIAL_SYSTEM - Phase 3)

> **状态**：Phase 0–2 仅预留接口与数据结构设计，完整演化逻辑将在 Phase 3 实现。

## 1. 有向社会关系矩阵
12 名居民最多存在 `12 × 11 = 132` 条有向关系 `Relation(A -> B)`，非对称。
每条关系包含 10 个维度 `[0.0, 1.0]`（或指定有符号区间）：
1. `Affection` 好感
2. `Trust` 信任
3. `Respect` 尊重
4. `Attraction` 爱慕
5. `Dependence` 依赖
6. `Jealousy` 嫉妒
7. `Fear` 恐惧
8. `Guilt` 愧疚
9. `Familiarity` 熟悉
10. `Interest` 利益关联

## 2. 关系演化与标签
关系通过真实交互事件自然演化，标签（陌生、相识、朋友、密友、单恋、双向爱慕、恋人、竞争、嫉妒、疏远、敌对、和解）仅作为当前状态的归纳展示，禁止预设剧情。

## 3. Interaction Manager
多人交互（对话、同行、交易、争执等）由服务端 `InteractionManager` 统一管理生命周期（`InteractionID`, 参与者, 交互地点, 位置与朝向, 起止时间, 状态），防止单方离开后继续对话。
