# Phase 3.5B 完整心理系统总览 (PHASE_3_5B_OVERVIEW)

## 1. 四阶段完整链路
1. **Phase 3.5B-1 (`engine/internal/drives`)**：16 维基础驱力、满足/挫败分离、性心理双重控制模型、性别与吸引认同、5 类偏好与匹配。
2. **Phase 3.5B-2 (`engine/internal/attraction`)**：稀疏有向吸引图、7 维吸引、主观认知隔离（直接感知/推断/理想化）、16 项动态机制、12 项目标特定欲望、显著性与接近-回避冲突。
3. **Phase 3.5B-3 (`engine/internal/metacognition`)**：四层心理认知（Latent/Perceived/Interpreted/Expressed）、元认知觉察、欲望误归因与动机性推理、认知失调、自我欺骗分类、思维抑制与反弹、矛盾情感、隐性/显性动机。
4. **Phase 3.5B-4 (`engine/internal/experience`)**：五层偏好（Declared/Perceived/Revealed/Experienced/Idealized + Baseline）、经历记录与多维奖赏评价（Wanting/Liking/Satisfaction/Meaning/WellBeing）、预测误差、享乐适应、习惯形成、峰终规则记忆重构、反事实后悔、怀旧、自我发现与人生节点叙事。

## 2. 隐私与一致性保障
- 任何 Agent 均无法读取其他 Agent 的隐藏人格、未公开性取向、LatentState 或自我欺骗诊断。
- 相同事件通过 `EventID` 幂等去重，延迟评价与再评价仅新增解释版本，不覆盖历史客观事件。
- 全系统不依赖任何外部 LLM API，可在无网络纯本地环境下以 100–1,000 Agent 规模高速运行。
