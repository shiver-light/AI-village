# 基础欲望、性心理、身份认同与偏好系统 (DRIVE_SYSTEM - Phase 3.5B-1)

## 1. 16 维基础驱力 (`engine/internal/drives/drives.go`)
`Libido`, `RomanceNeed`, `IntimacyNeed`, `TouchNeed`, `AttachmentNeed`, `LoveReceptionNeed`, `DesirabilityNeed`, `ValidationNeed`, `CompanionshipNeed`, `NoveltySeeking`, `SensationSeeking`, `ExclusivityNeed`, `AutonomyNeed`, `ControlNeed`, `SecurityNeed`, `ExplorationNeed`。
- **指数动态公式**：`D(t + dt) = Target + (D(t) - Target) * exp(-k * dt_hours)`，其中 `Target = Clamp01(Baseline + (1 - Satisfaction)*0.35 + InteractionOffset)`，与帧率及时间倍率无关。
- **满足与挫败分离**：`Satisfaction` 随时间缓慢衰减，高未满足且高重要度时独立累积 `Frustration`。

## 2. 性心理双重控制模型 (`sexual_psychology.go`)
- 仅对成年人 (`age >= 18`) 启用；未成年或未知年龄自动关闭 (`Enabled=false, Libido=0`)。
- 独立保留 `RawExcitation`、`RawInhibition`、`EffectiveDesire` 与 `InternalTension = min(RawExcitation, RawInhibition)`。
- 复用 Phase 3.5A 的 `CoreSelfParams.RejectionSensitivity` 与 `SelfAcceptance`。

## 3. 性别认同与吸引倾向 (`identity.go`)
- 区分 `GenderIdentity`、`GenderExpression`、`SexualAttraction`、`RomanticAttraction`、`SelfPerceivedIdentity`、`PublicIdentity`。
- 各性别吸引维度独立取值 `[0,1]`，不强制总和为 1；社会压力仅影响公开表达与自我接纳，绝不改变内部性取向。

## 4. 个体偏好与匹配 (`preferences.go`)
- 5 大偏好类别（Appearance, Personality, Social, Interaction, Psychological）+ 7 维吸引权重 (`DimensionWeights`)。
- 连续属性采用高斯匹配 `exp(-(x - ideal)^2 / (2 * tolerance^2))`，仅使用观察者可感知属性，缺失属性不作为 0 参与计算。

## 5. 驱力交互与冲突 (`interactions.go`)
- 基于上一时间步快照统一计算交互偏移，单步偏移受 `max_step_interaction_delta` 限制防止正反馈爆炸。
- 8 对潜在冲突仅在 `ContextualIncompatibility > 0` 时产生。
