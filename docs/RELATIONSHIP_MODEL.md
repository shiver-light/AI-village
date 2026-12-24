# 社会关系数据模型 (RELATIONSHIP_MODEL)

## 1. 132 条有向关系
12 名居民构成最多 `12 × 11 = 132` 条有向关系 `SourceID -> TargetID`，禁止自指，A→B 与 B→A 完全独立。

## 2. 10 维数值定义
- 有符号 `[-100, 100]`：`Affection`（好感）、`Trust`（信任）、`Respect`（尊重）
- 无符号 `[0, 100]`：`Attraction`（爱慕）、`Dependence`（依赖）、`Jealousy`（嫉妒）、`Fear`（恐惧）、`Guilt`（愧疚）、`Familiarity`（熟悉）、`Interest`（利益关联）

## 3. 演化与防失控数学规则
- **动态计算**：`BaseDelta × PersonalityFactor × ContextFactor × SaturationFactor`，并对同一 `eventID + src + dst + dim` 幂等去重。
- **高亲密饱和**：正增长乘以 `max(0.20, 1.0 - max(0, oldVal)/100 * 0.55)`。
- **每日轻微事件上限**：`daily_minor_cap: 12.0`（防止通过重复问候刷满亲密度）。
- **时间衰减**：与世界时间挂钩（独立于 FPS 与倍率），`DecayFamiliarityPerDay`、`DecayAffectionPerDay`、`DecayJealousyPerDay` 等均可在 `configs/social.yaml` 调整。

## 4. 关系标签与迟滞
支持 `Unknown`, `Stranger`, `Acquaintance`, `Friend`, `CloseFriend`, `Admiration`, `Crush`, `MutualAttraction`, `Rival`, `Dislike`, `Hostility`, `Dependency`, `Estranged`（需曾达到熟悉度且长期未联系）, `Reconciled`（需曾有冲突且近期正向恢复），采用 `hysteresis: 5` 防止阈值抖动。
