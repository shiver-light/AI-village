# Phase 3.5C-3F — Privacy, Secrets, Social Identity, Individual Beliefs & Information Diffusion

## 1. 五层社会事实架构
- **Package**: `engine/internal/socialinfo/`
- **Config**: `configs/social_info.yaml` (`SocialInfoConfig`)
- **五层隔离**：
  1. `Objective Reality`（`SocialProposition`，含模拟器专用 `TruthStatus`，普通角色不可直接读取）。
  2. `Observed Reality`（仅实际处于可见范围的角色通过 `ObserveFact` 生成观察证据，分离 `ActualSourceType` 与 `RememberedSourceType`）。
  3. `Believed Reality`（`BeliefRecord`，`Unknown` 与 `False` 严格分离，熟悉感 `Familiarity` 与事实证据强度分离）。
  4. `Expressed Reality`（`InformationTransmission`，仅传递发送者实际表达内容，受保密边界限制）。
  5. `Collective Belief`（`CollectiveBeliefSummary`，独立统计私人支持率、公开支持率、沉默率与多元无知）。

## 2. 来源追踪、流言失真、秘密与声誉
- **循环来源去重**：`SeenOrigins` 识别循环转述（`A->B->C->D->B`），按 `RepeatedOriginDiscount` 折减对数几率增量，防止无限增强置信度。
- **非故意流言失真与更正**：支持 `SharedActivity` -> `RomanticInterest` -> `RelationshipStatus` 的解释替代与确定性偏移；`CorrectBelief` 在保留历史传播记录的前提下引入反向证据。
- **秘密与社交面具**：`SecretRecord` 的 `KnownBy` 仅限模拟器索引，未披露的 `Private` 秘密在 `TransmitMessage` 中被拦截；`SocialIdentityProfile` 维护 6 类情境表达；`ObserverReputation` 按观察者与群体分别维护。

## 3. 调试接口
- `GET /agents/{id}/knowledge`、`GET /social-info/statistics`。
- Godot `InnerWorldPanel` 新增「信息与秘密」页签。
