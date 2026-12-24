# 心理学理论依据与科学边界 (PSYCHOLOGY_THEORY)

> **科学边界声明**：本文档引用的心理学理论用于指导 **Between Mountains (山间)** 人工社会模拟器的结构设计与机制参考。代码中的所有具体数值、公式、阈值、半衰期、权重与概率均属于**工程模拟假设**，不得被解释为经过心理学实验验证的普适人类心理规律。

## 1. 自我差异理论 (Self-Discrepancy Theory)
- **理论来源**：Higgins, E. T. (1987). *Self-discrepancy: A theory relating self and affect.*
- **对应心理构念**：Actual Self（现实自我）、Ideal Self（理想自我）、Ought Self（应该自我），以及后人扩展的 Reflected Self（镜中自我）与 Presented Self（展示自我）。
- **工程实现**：16 个自我评价维度 (`engine/internal/psychology/self_concept.go`)；加权差异计算 (`self_discrepancy.go`)；仅在事件激活相关维度时产生短期情绪反应，避免人物因存在理想标准而永久沮丧。
- **已知局限性**：真实人类自我概念具有高度语境依赖与叙事性，当前 16 维数值向量是对复杂自我表征的简化近似。

## 2. 情绪成分过程模型 (Component Process Model)
- **理论来源**：Klaus Scherer 的 Component Process Model (CPM)。
- **对应心理构念**：事件相关性、目标兼容性、应对潜力、规范与自我意义评价。
- **工程实现**：20 维 `AppraisalResult` (`appraisal.go`)，将感知到的事件（而非全知世界事件）映射为主观评价。
- **已知局限性**：20 维评价在无 LLM 模式下由结构化规则与人格/心境参数生成，缺少自然语言语义细节。

## 3. 认知评价理论 (Cognitive Appraisal Theory)
- **理论来源**：Richard Lazarus 等人的认知评价与应对理论。
- **对应心理构念**：初级评价（威胁/挑战/损失）与次级评价（可控性/应对能力）、以及获得新信息后的再评价 (Reappraisal)。
- **工程实现**：`AppraiseEvent` 与 `ReappraiseEvent` (`appraisal.go`)，支持新证据到来时修正主观解释并按差值调整情绪，不重复结算原始事件。

## 4. 归因理论 (Attribution Theory)
- **理论来源**：Bernard Weiner 的归因理论（Internal/External、Stable/Unstable、Controllable/Uncontrollable），并加入工程扩展维度 `Global`（整体/具体）。
- **对应心理构念**：对成功、失败、拒绝与冲突的原因推断（Ability, Effort, Strategy, Luck, Environment, OtherPerson, SocialSituation, TemporaryCondition, Unknown）。
- **工程实现**：`AttributeEvent` (`attribution.go`)，受反馈证据、历史成功率、自我效能与控制感影响，允许不确定原因。

## 5. 自我意识情绪 (Self-Conscious Emotions)
- **理论来源**：Tracy、Robins、Tangney 等人关于羞耻 (Shame)、愧疚 (Guilt)、尴尬 (Embarrassment)、自豪 (Pride) 与自满 (Hubristic Pride) 的研究区分。
- **对应心理构念**：羞耻针对整体自我（Internal + Global + SelfThreat），愧疚针对具体行为（Responsibility + MoralConflict + Empathy），尴尬与意外公开注视相关，自豪区分努力/具体能力归因与整体优越感（自满）。
- **工程实现**：20 种复杂情绪 `EmotionEpisode` (`complex_emotion.go`) + 最多 2 层的二阶情绪 (`MetaEmotion`) + 连续时间半衰期衰减 (`emotion_dynamics.go`)。
