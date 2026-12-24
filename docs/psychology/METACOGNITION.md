# 四层心理认知、误归因与自我欺骗系统 (METACOGNITION - Phase 3.5B-3)

## 1. 四层心理认知架构 (`engine/internal/metacognition/representation.go`)
同一心理状态严格隔离为四层：
1. **Latent (`LatentSignal`)**：模拟器内部真实来源 (`TrueSourceType`)，绝不直接暴露给 Layer 2/3。
2. **Perceived (`InternalSignal`)**：通过 `DetectSignal` 的 Sigmoid 觉察概率与认知负荷/防御压力门控生成，仅包含可感知线索 (`NoticeCues`)。
3. **Interpreted (`InterpretedState`)**：通过 `AttributeSignal` 生成多个竞争与并存的 `AttributionHypothesis`（支持 `Unknown` 与动机性推理/确认偏误）。
4. **Expressed (`ExpressionOutput`)**：绑定听众 (`self`, `close_friend`, `target`, `public`, `stranger`) 与情境风险，区分 `HonestDisclosure`、`PartialDisclosure`、`PrivacyProtection`、`Concealment` 与 `DeliberateDeception`。

## 2. 失调、自我欺骗、抑制与反刍 (`dissonance_deception.go`)
- **认知失调**：`Inconsistency × PersonalImportance × Awareness × NeedForConsistency`，支持 10 种缓解策略。
- **认知偏差分类**：严格区分 `LackOfAwareness`、`Uncertainty`、`Misinterpretation`、`MotivatedAvoidance` 与 `SelfDeception`。
- **思维抑制与反刍**：抑制消耗认知负荷并在高负荷/线索下产生条件性反弹（不直接增加爱情）；反刍按 `EventID` 去重，防止同一回忆无限累计事实证据。

## 3. 隐性与显性动机 (`expression_motivation.go`)
`EvaluateImplicitMotivation` 与 `EvaluateExplicitMotivation` 通过 `CombineMotivation` 合并，受严格上限约束，不重复计算，且永不绕过明确拒绝与行为边界。
