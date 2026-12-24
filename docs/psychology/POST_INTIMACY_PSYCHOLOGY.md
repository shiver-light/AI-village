# Phase 3.5C-3E — Post-Intimacy Psychology, Emotional Aftereffects & Reevaluation

## 1. 多时间尺度评价与解析时间曲线
- **Package**: `engine/internal/postintimacy/`
- **Config**: `configs/post_intimacy.yaml` (`PostIntimacyConfig`)
- **解析时间曲线 (`EmotionalAftereffect`)**：
  - `ShortTermImpulse`：`Effect(t) = Amplitude * exp(-DecayRate * elapsedHours)`
  - `DelayedResponse`：`Effect(t) = Amplitude * (1 - exp(-RiseRate * elapsedHours)) * exp(-DecayRate * elapsedHours)`
  - **增量贡献追踪**：通过 `PreviousAppliedContribution` 与 `CurrentContribution` 的差值应用变化，保证任意时间步长或重复评价不会重复累计历史奖赏与依恋。
- **优先队列调度器 (`StepDueEvaluations`)**：使用最小堆管理延迟评价时点（`15m`, `1h`, `6h`, `1d`, `3d`, `7d`, `30d`, `90d`），仅弹出到期任务，避免每 Tick 全量遍历历史经历。

## 2. 独立状态、想念分离、预期违背与重估
- **即时快乐与长期依恋分离**：独立计算 `Pleasure`、`TemporaryAttachmentActivation` 与 `PersistentAttachmentChange`，允许高即时快乐与事后低落（`Sadness`/`Emptiness`）或疏离（`DesireForDistance`）并存。
- **想念分离 (`LongingProfile`)**：将 `LongingForPerson`、`LongingForExperience`、`LongingForValidation`、`LongingForPastSelf` 等 8 维独立建模。
- **后续互动分离 (`RecordSubsequentInteraction`)**：对方因客观不可达而未联系时记为 `InformationUnavailable`，不自动判定为恶意或背叛。
- **版本化重估 (`ReappraiseExperience`)**：更新 `CurrentInterpretation` 时保留 `ImmediateEvaluation` 与历史同意记录不可篡改。

## 3. 调试接口与后续预留
- `GET /agents/{id}/post-intimacy`、`GET /post-intimacy/statistics`。
- Godot `InnerWorldPanel` 新增「亲密后效」页签。
- 为 Phase 3.5C-3F（关系隐私与社会身份）及 3.5C-4（关系维持与解散）预留接口。
