# 心理模拟引擎架构 (PSYCHOLOGY - Phase 3.5A)

## 1. 模块组成 (`engine/internal/psychology/`)
- `self_concept.go` & `self_discrepancy.go`：16 个自我维度（能力/道德/人格/社会）、6 种自我表征（Objective/Actual/Ideal/Ought/Reflected/Presented）、11 个核心自我参数、5 类自我差异与维度激活门控。
- `appraisal.go`：主观解释假设 (`InterpretEvent`)、20 维认知评价 (`AppraiseEvent`) 与新证据再评价 (`AppraiseEvent(..., evalVersion+1)`)。
- `attribution.go`：4 维归因 (`Internal`, `Stable`, `Controllable`, `Global`) 与 9 种原因候选（含 `Unknown`）。
- `complex_emotion.go` & `emotion_dynamics.go`：20 种复杂情绪 `EmotionEpisode`（含来源与对象）、最多 2 层二阶情绪 (`MetaEmotion`)、连续时间半衰期衰减 `E(t) = B + (E0 - B) * 2^(-t/H)`、有界累积与 VAD 心境 (`MoodState`)。
- `action_tendency.go`：18 种行动倾向与 5 类心理冲突 (`Approach-Avoidance`, `Approach-Approach`, `Avoidance-Avoidance`, `Self-Value`, `Presentation`)，设置犹豫期限防止无限卡死。
- `self_learning.go`：基于主观反馈、归因与确定度的渐进自我学习（单次/单日上限）及镜中自我更新。
- `engine.go`：统一流水线、记忆线索冷却触发 (`TriggerCueReactivation`)、心理因果追溯 (`PsychologicalTrace`) 与 Utility AI 偏置。

## 2. 状态所有权与非全知边界
- 居民只能输入 `PerceivedEvent`（可感知事实），禁止读取他人隐藏人格、隐藏真实关系或全知世界状态。
- `personality.Traits.SelfEsteem` 作为初始基线注入 `psychology.SelfConcept.Core.SelfEsteem`；关系层 `Relationship.Guilt/Jealousy` 与瞬时 `EmotionEpisode` 通过 `EventID + AgentID + TargetID + EvalVersion` 幂等隔离，不重复结算。
