# Phase 3.5C-3C — Intimate Relationship Forms & Independent Evolution

## 1. 独立关系维度与分类
- **Package**: `engine/internal/relforms/`
- **Config**: `configs/intimate_forms.yaml` (`IntimateFormsConfig`)
- **独立维度 (`RelationshipStructure`)**：将 `PartnershipStatus`（伴侣身份）、`SexualRelationshipHistory`（性经历历史与延续协议）、`ExclusivityProfile`（排他期待与确认）与 `PrivacyScope`（公开/私人范围）彻底分离。伴侣身份不强制包含性关系，重复亲密经历亦不会自动生成伴侣身份或排他承诺。
- **14 种描述性关系形式 (`RelationshipForm`)**：`OrdinaryFriendship`、`CloseFriendship`、`UnrequitedLove`、`MutualUnexpressedInterest`、`Situationship`、`RomanticPartnership`、`NonsexualPartnership`、`PlatonicPartnership`、`CasualIntimateRelationship`、`FriendsWithBenefits`、`OneTimeIntimateExperience`、`PostBreakupIntimacy`、`PrivatePartnership`、`AsymmetricIntimateRelationship`。分析标签（`SimulatorAnalyticalTags`）仅用于调试与统计，不进入角色认知。

## 2. 抽象亲密经历事件与四条独立时间线
- **事件生命周期 (`IntimateExperienceEvent`)**：支持 7 类非露骨抽象亲密事件；全流程强制复用 `consent.Manager`（`ProposeExperience` -> `StartExperience` -> `CompleteExperience`/`AbortExperience`），未成年及未知年龄不可进入，中途撤回立即中止且不计入 `CompletedExperienceCount`，完成事件按 `ExperienceID` 幂等。
- **非对称评价 (`ParticipantEvaluation`)**：双方依据各自 `IntimacyPsychologyProfile`、情感耦合参数与 `TargetIntimacyState` 独立计算体验评价。
- **四条独立时间线 (`RelationshipTimelines`)**：`Emotional`、`Intimacy`、`Identity`、`Agreement` 四条时间线互不覆盖。

## 3. 调试接口与后续预留
- `GET /relforms/pairs/{a}/{b}`、`GET /relforms/statistics`。
- Godot `InnerWorldPanel` 新增「关系形式」页签。
- 为 Phase 3.5C-3D（关系结构与排他性协商）、3.5C-3E（亲密后心理评价）与 3.5C-3F（隐私与社会身份）预留接口。
