# 多维人际吸引与动态欲望系统 (ATTRACTION_SYSTEM - Phase 3.5B-2)

## 1. 稀疏有向吸引图 (`engine/internal/attraction/attraction.go`)
- 仅在观察、互动或重要记忆唤起时创建 `Attraction(Observer -> Target)`，复杂度 `O(E_active × K)`，杜绝 `O(N²)` 全量遍历。
- `A->B` 与 `B->A` 完全独立，支持单向吸引、双向吸引、双向误解及同时对多个对象产生不同类型吸引。

## 2. 七维吸引与独立厌恶/回避
`Aesthetic`（审美）、`Sexual`（性吸引，严格限定成年人）、`Romantic`（浪漫）、`Emotional`（情感）、`Intellectual`（智性）、`Sensual`（身体亲近）、`Social`（社会）。
同时独立维护 `Aversion`（厌恶）、`Avoidance`（回避）、`Salience`（显著性，高显著不等于高喜欢）、`ApproachMotivation`、`AvoidanceMotivation` 与 `ApproachAvoidConflict`。

## 3. 主观认知隔离 (`perceived_profile.go`)
- 严禁读取目标隐藏人格、未公开性取向或真实吸引状态。
- `ObserveTrait` 按 `eventID + attr` 幂等去重；`HaloEffect` 与 `Idealization` 仅在缺乏高可信度直接证据的维度生效，后续真实证据到来后逐步修正。

## 4. 16 项动态机制 (`dynamics.go`, `configs/attraction.yaml`)
全部支持独立开关与权重配置：`Familiarity`, `MereExposure`, `Novelty`, `Habituation`, `Similarity`, `Complementarity`, `ReciprocalLiking`, `EmotionalAssociation`, `MisattributionOfArousal`, `Idealization`, `HaloEffect`, `SelfExpansion`, `UncertaintyAttention`, `PsychologicalReactance`, `MimeticDesire`（默认关闭的理论实验项）, `ExpectancyViolation`。
采用指数趋近：`Attraction(t+dt) = Target + (Attraction(t) - Target) * exp(-rate * dt)`。
