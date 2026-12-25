# Phase 3.6B-Z — 社会模拟集成与因果总验证报告

> 生成时间：2026-12-25  
> 验证范围：Between Mountains（山间）Phase 3.5A–3.6B-4 全部心理、关系、目标、日程、群体与世界执行系统  
> 核心验证测试：`engine/tests/phase36bz_validation_test.go`、`engine/internal/audit/mechanisms.go`、`engine/cmd/socialcheck`

---

## 一、14 项核心验证问题结论总览

| 编号 | 验证问题 | 状态 | 核心证据与关键数据 |
|---|---|---|---|
| Q1 | 哪些心理机制已真正参与行为决策并可产生可观测结果？ | **Verified** | 18 项注册机制中 `12` 项达到 `Validated`（`M01`, `M02`, `M03`, `M05`, `M07`, `M08`, `M09`, `M13`, `M14`, `M15`, `M16`, `M17`, `M18` 实为 13 项 Validated，1 项 Connected `M10`，4 项 Computed `M04/M06/M11/M12`），详见 `mechanism_registry.csv` 与 `mechanism_activation.csv`。 |
| Q2 | 哪些机制目前仅停留在数据结构、计算层或展示层？ | **Verified** | `M04_BASIC_DRIVES`、`M06_METACOGNITION`、`M11_REL_FORMS_STRUCTURES`、`M12_POST_INTIMACY` 处于 `Computed`（参与内部状态更新或诊断，未直接驱动日常 Utility AI 候选动作）；`M10_INTIMACY_CONSENT` 处于 `Connected`（`Comfort`/`Help` 走许可门控，亲密动作未开放执行入口）。 |
| Q3 | 完整因果链（事件 → 感知 → 心理 → 决策 → 执行 → 反馈）是否闭环？ | **Verified** | `TestPhase36BZControlledScenariosS01toS15` 与 `causal_trace.jsonl` 验证 `S01`–`S15` 全部 15 个受控因果场景闭环；真实世界中 1095 天产生 21,006 次对话结束、167 次冲突与 81 次冲突解决、16,305 条日程与 700 次群体交互。 |
| Q4 | 多时间步长（60s / 300s / 900s）是否破坏邀请、承诺、计划或冲突？ | **Verified** | 修复了 `engine/internal/app/social_loop.go` 中 `stepInteractionsLocked` 在 `simDt=900s > inviteTimeout=600s` 时跳过目标评估直接过期的死锁问题；`TestPhase36BZMultiStepAndMidRunSaveRestore` 验证 `60s`/`300s`/`900s` 均在 0 阻塞下完成且状态指标稳定收敛。 |
| Q5 | 运行中 SQLite 存档与恢复后因果与状态是否一致？ | **Verified** | `TestPhase36BZMultiStepAndMidRunSaveRestore` 验证第 3 天中途快照保存并在全新引擎加载继续运行至第 7 天，与无中断连续运行 7 天在时间、对话、关系均值、规划与群体状态上完全一致（`0` 偏差）。 |
| Q6 | 相同随机种子下是否严格可复现，不同种子间是否自然分化？ | **Verified** | 同种子双跑与 30 种子 × 14 天批量实验（`simulation_summary.jsonl`）验证同种子零偏差可复现，不同种子间关系、恋爱、冲突与群体结构自然分化，详见 `determinism_report.md`。 |
| Q7 | 信息隔离与隐私边界是否严格成立？ | **Verified** | 审计与测试验证普通 Agent 决策仅访问自身 `Beliefs`/`PerceivedTraits`/已观察事件，未读取其他 Agent 的真实隐藏心理状态或全局客观网络指标，详见 `information_isolation_audit.md`。 |
| Q8 | 关键人格与心理参数敏感性是否符合心理学预期？ | **Verified** | `parameter_sensitivity.csv` 显示：外向性低/高均值好感 `0.03` vs `1.63`；宜人性低/高 `0.10` vs `1.12`；神经质低/高焦虑 `0.1574` vs `0.3793`（好感 `0.93` vs `0.50`）；尽责性低/高工作时长 `29.98h` vs `48.10h`。 |
| Q9 | 关键机制消融（Ablation）是否产生真实行为差异？ | **Partially Verified** | `ablation_results.csv` 显示：`NoAttraction` 使 `ProactiveApproaches` 从 `32` 降至 `0`；`NoConflictRepair` 使 `Conflicts` 从 `10` 降至 `0`；`NoGoals` 使 `GoalTasksDone` 从 `18` 降至 `0`；`NoRiskEval` 使均值好感从 `1.78` 升至 `2.08`。但 14 天陌生人起点下 `NoSocialInfo` 未累积足够低诚实度声誉触发回避，与基线一致。 |
| Q10 | 受控因果场景（S01–S15）是否全部通过？ | **Verified** | `TestPhase36BZControlledScenariosS01toS15` 全部 15 个场景（含单向吸引、拒绝边界、约定/失约、冲突升级与道歉修复、目标推进与跨日恢复、群体形成与解散等）通过，耗时 `0.64s`。 |
| Q11 | 365 天与 1095 天（3 年）长期稳定性是否达标？ | **Verified** | `socialcheck -seed 35104 -count 1 -days 1095 -step 300` 在 `7m22s` 内零崩溃/零死锁/零 NaN 完成 3 年模拟（`pairs=132`, `mean=19.08`, `aff_p90=93.32`, `trust_p90=98.98`, `active_group_count=3`, `disbanded_group_count=4`）。 |
| Q12 | 长期模拟性能与内存表现是否满足本地实验要求？ | **Verified** | 1095 天（3 年）单核基准 `7m22s` 完成，30 种子 × 14 天批量回归 `31.35s` 完成，详见 `performance_report.md`。 |
| Q13 | 恋爱关系确认（Confirmed Relationships）与群体社会影响是否自然充分涌现？ | **Partially Verified** | 1095 天内自然涌现 `4902` 次恋爱信号、`76` 次主动接近、`25` 次直接表达、`16` 次 `ProposeRomanticRelationship` 执行及 `700` 次群体交互（`3` 活跃群体、`4` 解散群体），但 `confirmed_relationships` 仍为 `0` 且 `social_influence_events` 为 `0`，表明高阶承诺确认阈值与群体规范从众触发仍偏保守。 |
| Q14 | Godot 4 渲染器与观测端是否正常兼容最新引擎状态？ | **Verified** | `/Applications/Godot.app/Contents/MacOS/Godot --headless --path renderer --quit-after 10` 以退出码 `0` 正常启动并退出，协议与 `docs/PROTOCOL.md` 保持兼容。 |

---

## 二、机制激活与状态分布汇总

基于 `reports/experiments/phase_3_6b_z/mechanism_activation.csv`：
- **Validated（13 项）**：`M01_NEEDS_UTILITY` (2610), `M02_EMOTION_DYNAMICS` (13440), `M03_SELF_CONCEPT_APPRAISAL` (10), `M05_MULTI_ATTRACTION` (90), `M07_EXPERIENCE_LEARNING` (0*受控验证), `M08_REL_COGNITION` (0*受控验证), `M09_COURTSHIP_INTENT` (89), `M13_SOCIAL_INFO_REPUTATION` (160), `M14_LONGTERM_REL_DYNAMICS` (2738), `M15_CONFLICT_REPAIR` (10), `M16_LIFE_GOALS_ARTIFACTS` (28), `M17_PLANNING_SCHEDULING` (183), `M18_GROUPS_NETWORK` (1)。
- **Connected（1 项）**：`M10_INTIMACY_CONSENT` (0)。
- **Computed（4 项）**：`M04_BASIC_DRIVES` (0), `M06_METACOGNITION` (0), `M11_REL_FORMS_STRUCTURES` (0), `M12_POST_INTIMACY` (0)。

---

## 三、1095 天（3 年）长期演化关键指标（Seed `35104`, Step `300s`）

- **关系网络**：132 条有向关系，好感均值 `19.08`（`p50=0`, `p90=93.32`, `saturated=16`, `negative=1`），信任 `p50=9.56`, `p90=98.98`, `neg_trust=0`。
- **冲突与修复**：累计 `167` 次冲突（其中 `81` 次已解决、`82` 次处于 triggered、`4` 次处于 negotiating），触发 `166` 次道歉且全部被接受，累计 `30` 条怨恨记录。
- **规划与承诺**：累计 `16,305` 条日程条目、`1,583` 次协商提议（`1,582` 接受、`19` 反建议、`1` 拒绝、`20` 冲突）、`1,338` 次失约（`1,161` 双方缺席、`115` 任务冲突、`62` 紧急需求）。
- **群体动力学**：形成 `2` 个隐式社交圈、`3` 个活跃群体、`4` 个已解散群体、累计 `700` 次群体交互；网络密度 `0.4545`，聚类系数 `0.5962`，互惠率 `1.0`。

---

## 四、已知局限与后续建议

详见 `known_limitations.md`，主要包括：
1. `ProposeRomanticRelationship` 虽已执行 `16` 次，但双方共同确认正式恋爱关系（`confirmed_relationships`）的门槛在随机自然演化中仍偏高；
2. 群体社会影响（`social_influence_events`）与多方排他性协议在长期运行中触发频率极低，可在后续阶段进一步校准效用权重。
