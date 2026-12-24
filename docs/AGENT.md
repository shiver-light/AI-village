# 居民与行为系统设计 (AGENT)

## 1. 居民档案 (`configs/characters.yaml`)
12 名原创成年居民：林川、陈雨、沈安、苏晴、周然、许言、李默、白露、江野、夏禾、方远、叶青。
每人拥有独立年龄、职业、住宅、工作地点、日常作息偏好、喜好/厌恶、服装颜色与外观标识。

## 2. 12 维人格 (`engine/internal/personality`)
所有维度范围 `[0.0, 1.0]`：
`Openness`, `Conscientiousness`, `Extraversion`, `Agreeableness`, `Neuroticism`, `Empathy`, `Jealousy`, `Honesty`, `Ambition`, `SelfEsteem`, `Curiosity`, `Independence`。
人格直接参与 Utility AI 行为评分与情绪基线/衰减计算。

## 3. 8 维需求 (`engine/internal/needs`)
统一采用满足程度 `[0.0, 1.0]`（0 = 完全未满足，1 = 完全满足）：
`Hunger`, `Energy`, `Social`, `Safety`, `Comfort`, `Entertainment`, `Achievement`, `Solitude`。
随时间与行为自动衰减或恢复，所有速率可在 `configs/behaviors.yaml` 中调整。

## 4. 8 维情绪 (`engine/internal/emotion`)
`Joy`, `Sadness`, `Anger`, `Fear`, `Anxiety`, `Loneliness`, `Curiosity`, `Calm`。
支持受需求/环境/行为影响后的动态变化与向个人基线的自然衰减。

## 5. Utility AI 行为决策 (`engine/internal/behavior`)
实现 24 种基础行为：`Idle`, `WakeUp`, `Sleep`, `Eat`, `Drink`, `Walk`, `Work`, `Rest`, `Sit`, `Wander`, `VisitTeaHouse`, `VisitMarket`, `VisitLibrary`, `VisitSquare`, `ReturnHome`, `GoToWork`, `Farm`, `Fish`, `Read`, `Observe`, `RelaxByRiver`, `Explore`, `Wait`, `SeekShelter`。
评分综合考虑：需求迫切度、时间段/作息、人格、情绪、距离代价、天气、冷却时间、当前行为惯性（防抖动）与可复现扰动，支持紧急需求中断。
