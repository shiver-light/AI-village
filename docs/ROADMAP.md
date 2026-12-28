# 开发路线图 (ROADMAP)

## 已完成 (Phase 0 - Phase 2)
- [x] **Phase 0**：工程初始化、规范文档 (`AGENTS.md`, `README.md`, `docs/*`)、配置文件 (`configs/*`) 与一键脚本 (`scripts/*`, `Makefile`)。
- [x] **Phase 1**：Go 世界模拟引擎
  - 独立 `WorldClock`（0x–360x、跨天跨季、无渲染快速模拟 `--headless --days N`）。
  - 64×64 山间村落地图与启动连通性校验。
  - 12 名独立居民、12 维人格、8 维需求、8 维情绪。
  - Utility AI 24 种基础行为、紧急需求中断与防抖动。
  - 八方向 A* 寻路（禁斜向穿墙、路径缓存、动态避让、建筑出入口）。
  - EventBus 因果事件链与 SQLite (WAL) 持久化/快照恢复。
  - HTTP 调试控制接口与 WebSocket 实时同步服务（仅监听 `127.0.0.1`）。
- [x] **Phase 2**：Godot 4 2.5D 等距可视化渲染
  - 2.5D 等距地形、溪流、木桥、12 栋住宅与公共建筑（含屋顶、门窗、夜间灯光）。
  - 12 名差异化人物程序化绘制与 8 种基础动作动画（含步态、呼吸、朝向与室内状态）。
  - 昼夜光照、清晨薄雾、树影微动、基础降雨。
  - 服务端时间插值移动同步与指数退避断线重连。
  - 观察者 UI（顶部世界信息、底部事件流、人物观察面板、建筑观察面板、F1 调试面板与全部快捷键）。

- [x] **Phase 3**：社会关系引擎（132 条有向非对称关系、感知边界、社会记忆、约定与失约、第三方观察、Interaction Manager 多人同步交互、结构化对话模拟、Godot 社交气泡与力导向关系图谱、多随机种子实验系统）。
- [x] **Phase 3.5A**：心理模拟引擎（6 种自我表征、16 维自我评价、5 类自我差异、20 维主观评价与再评价、4 维归因、20 种复杂情绪与二阶情绪、连续时间半衰期与心境、行动倾向与心理冲突、心理因果追溯、Godot 内心 6 页签、10 组配对实验与消融实验）。
- [x] **Phase 3.5B-1**：基础欲望（16 维驱力 + 满足/挫败分离）、性心理双重控制模型（成年人限定）、性别认同与吸引倾向、5 类个体择偶偏好与匹配、驱力交互与情境冲突、12 个实验个体与 100/1000 Agent 规模验证。
- [x] **Phase 3.5B-2**：多维吸引与动态人际欲望（稀疏有向吸引图、7 维吸引、主观认知隔离、16 项动态机制、12 项目标特定欲望、显著性与接近-回避冲突、Godot 人际吸引页签、100/500/1000 Agent 规模验证）。
- [x] **Phase 3.5B-3**：四层心理认知（Latent/Perceived/Interpreted/Expressed）、元认知觉察、欲望误归因与动机性推理、认知失调与自我欺骗、思维抑制与反刍、矛盾情感、隐性/显性动机及 Godot 四层认知页签。
- [x] **Phase 3.5B-4**：五层偏好演化、经历记录与多维奖赏评价（Wanting/Liking/WellBeing）、预测误差、享乐适应与习惯、峰终规则重构与反事实后悔、自我发现与人生节点叙事、Godot 经历成长页签。
- [x] **Phase 3.5C-1**：双向非对称关系认知（无序 `RelationshipPair` + 有向 `DirectionalRelationship`）、五维关系身份、四层关系表征、2 阶元知觉与认知偏差、严格版本匹配共同约定与单方撤销、个人边界保护、第三方稀疏观察与社会披露、Godot 关系认知页签及 100/500/1000 Agent 规模验证。
- [x] **Phase 3.5C-2**：自主追求与浪漫信号博弈（浪漫动机分离、`SocialSignal` 隐藏意图隔离与贝叶斯解释、Level 0/1/2 有限理性信号博弈、前景理论风险与预期后悔、邀约全生命周期与时间冲突检测、不可自动过期的拒绝/边界约束、双方共同确认建立浪漫关系、Godot 追求决策页签、30 组实验及 100/500/1000 Agent 规模验证）。
- [x] **Phase 3.5C-3A**：亲密心理与情感耦合（24 维有界快照情感耦合矩阵、自发与回应性欲望、双重控制扩展、20 维四层亲密动机与误归因、迟滞接近-回避自主冲突、关系特定依恋、13 维亲密意义与预期差异、严格成年人限定与同意许可隔离、Godot 亲密心理页签、12 种实验配置、30 组实验及 100/500/1000 Agent 规模验证）。
- [x] **Phase 3.5C-3B**：自主性、情境意愿、双方同意与个人边界（七层决策状态严格隔离、自主动机与受控动机分离、讨好与自我沉默检测、权力差异与胁迫识别、12 状态版本化同意状态机与 12 项必要条件统一验证门禁、同 Tick Priority 0 即时撤回与边界失效、Godot 自主与同意页签、随机状态转换属性测试、32 组实验及 100/500/1000 Agent 规模验证）。
- [x] **Phase 3.5C-3C**：多元亲密关系形式与独立演化（伴侣身份/性经历历史/排他期待/隐私范围独立建模、14 种描述性关系形式分类、四条互不覆盖的时间线、非露骨抽象亲密经历生命周期与完整同意门禁、非对称独立评价、Godot 关系形式页签、30 组实验及 100/500/1000 Agent 规模验证）。
- [x] **Phase 3.5C-3D**：多元关系结构、排他协议与多伴侣网络（自身/伴侣自由分离、多层关系接受度与预测误差、10 维排他规则、多方版本化协议与单方退出、V/三角/链式网络索引、共悦与双重标准、有限时间分配与公平感、事件时协议事实评估、Godot 多元网络页签、36 组实验及 100/500/1000 Agent 规模验证）。
- [x] **Phase 3.5C-3E**：亲密后心理、多时间尺度情绪后效与关系重估（短期冲动/延迟响应解析曲线与增量贡献防重复累计、最小堆延迟评价调度器、即时快乐与长期依恋分离、后效低落与情感疏离、8 维想念分离与反事实后悔、后续回应与不可达区分、不覆盖原始快照的版本化重估、Godot 亲密后效页签、36 组实验及 100/500/1000 Agent 规模验证）。
- [x] **Phase 3.5C-3F**：隐私、秘密、社会身份、个体信念与信息传播（五层社会事实架构与非全知隔离、循环来源去重、流言失真与更正、个人/共同秘密心理与披露拦截、6 类情境身份面具、观察者/群体声誉与多元无知/沉默螺旋、Godot 信息与秘密页签、40 组实验、Phase 3.5C-3 全链路集成测试及 100/500/1000 Agent 规模验证）。
- [x] **Phase 3.5C-4A**：长期关系维持、激情动态与陪伴式爱情（目标平衡激情模型、陪伴式爱情、习惯化/舒适感与新鲜感落差无聊、共同成长与米开朗基罗现象、12 类维护偏好与积极事件分享、共同习惯与维护疲劳、外部压力溢出与共同应对、日/周/月多时间尺度指数平滑满意度、爱情三角与滞回阶段识别、Godot 长期关系页签、40 组实验与消融对照、100 Agent 10 年 / 500 Agent 3 年 / 1000 Agent 1 年多年模拟验证）。
- [x] **Phase 3.5C-4B**：关系冲突、情绪升级、道歉、原谅与修复（25 类自然冲突触发、17 项深层需求、12 类主观归因与认知偏差、有界负面情感主导、`EmotionalFlooding` 目标平衡冷却、Gottman 四模式与需求-退缩滞回、8 类沟通退缩与不可自动清除的距离边界、`GrievanceMemory` 反刍与复发分离、道歉内在动机与感知真诚隔离、原谅/信任恢复/表面和解/彻底解决分离、修复承诺履约跟踪、Godot 冲突修复页签、40 组实验、10 陌生人 365 天零关系演化实验及 100/500/1000 Agent 规模基准）。
- [x] **Phase 3.5Z**：心理系统工程收口、因果审计、稳定性与自然涌现验证（Go AST 29 模块 / 2,131 属性全量审计清单、修复陌生人 `Likes` 越权读取、双世界不可区分测试、`CausalRecorder` 因果链追踪、`SimulationInvariantChecker` 运行时不变量检查、Utility AI 效用分解与 Godot `"心理观察"` 页签、`ten_strangers_baseline` 365 天零预设关系自然演化、参数敏感性与 8 组消融实验、确定性与存档恢复验证）。

## 暂停深化专题（保留已有实现，暂不继续细分）
- 更复杂的情感依赖、分手与复合、嫉妒与竞争、背叛与信任崩塌、精神分析防御机制、权力/禁忌与欲望（保留现有代码与配置，作为未来可选扩展）。

## 未来规划 (Phase 3.6 - Phase 7)
- [x] **Phase 3.6A**：Life Goals and Goal Hierarchy（6 层目标层级、`configs/goals.yaml` 与 `configs/tasks.yaml` 5 类可运行项目模板、`GoalEvidence` 去重与探索新颖性校验、轻量 `Artifact` 成果系统、受阻目标冷却与恢复、Utility AI 竞争集成、SQLite 持久化与旧存档兼容、Godot `"个人目标"` 页签及 30/365 天实验验证）。
- [x] **Phase 3.6B-1**：Autonomous Courtship & Behavioral Integration（统一 `RomanticActionIntent` 执行路径并移除基础社交绕过、20 类恋爱候选行动与生命周期分级统计 `Evaluated/Selected/Started/Completed/Failed/Cancelled/Blocked`、等待机会成本与非线性能量/收益重校准、动态 `RelationshipReadiness`/`CommitmentReadiness` 与拒绝反馈学习、Godot 追求决策面板扩展及 `cmd/socialcheck` 3 种子 180 天对照验证）。
- [x] **Phase 3.6B-2**：Long-term Relationship Dynamics（日常闲聊边际递减与高好感饱和抑制、失信后普通聊天不恢复信任、多维独立评价 `Disappointment`/`Resentment`/`EmotionalSafety`/`Avoidance`/`ReliabilityTrust`/`BenevolenceTrust`/`CompetenceTrust`、未解决负面记忆长程保留、道歉与信任修复分离、`PromiseBroken` 双方缺席 vs 单方等待责任归因、长期疏远降级与保留历史终止机制、3 种子 30/90/180/365 天实验与 18 项验收测试）。
- [x] **Phase 3.6B-3**：Commitment, Scheduling & Autonomous Planning（`planning.Manager` 轻量日常/短期日程、保留自由时间与人生目标时段、双方独立日程协商与改期反建议、路程时间预算赴约效用竞争、提前取消/改期与主客观/技术失约分类、执行耗时学习、SQLite 持久化、Godot `"个人日程"` 页签及 18 项验收测试）。
- [x] **Phase 3.6B-4**：Social Networks & Group Dynamics（`groups.Manager` 全局客观网络指标 `Degree`/`WeightedDegree`/`Betweenness`/`Clustering`/`Reciprocity`/`EmergentCircles` 与主观/群体分离、真实共同活动形成 `SocialGroup`、多人差异化参与角色与群体规范、信息性/规范性社会影响分离、声誉与社会信息传播接入决策、SQLite 持久化、Godot `"群体与网络"` 页签及 17 项验收测试）。
- [x] **Phase 3.6B-Z**：Phase 3.6B 收口与长期社会演化总验证（全量机制注册表 `M01`–`M18`、多步长 `60s/300s/900s` 邀请死锁修复与跨步长不变性、运行中 SQLite 存档/恢复一致性、参数敏感性与机制消融实验、`S01`–`S15` 受控因果场景与 30 种子批量验证、`reports/experiments/phase_3_6b_z/` 统一验证报告）。
- [ ] **Phase 3.7A**：完整职业与生活技能系统（下一步规划）。
- [x] **Phase 3.7A-1**：Psychosexual Runtime Foundation（Shadow Mode 接入主世界、`configs/psychsexual.yaml` 与 `*float64` 显式特质优先级、模拟时间语义与生命周期拆分、事件去重与对象级隔离评估、SQLite 快照恢复、`M19_PSYCHSEXUAL_DRIVE` 机制注册、`T01–T15` 自动化测试与 `E01–E09` 真实世界实验；详见 [PSYCHSEXUAL_RUNTIME.md](psychology/PSYCHSEXUAL_RUNTIME.md)）。
- [x] **Phase 3.7A-1B**：Psychosexual Evolution Compatibility & Runtime Alignment（`SnapshotSchemaVersion=2` 旧快照迁移与 `EnableEvolution`/`EvolutionFlags` 恢复、新增 `MinSIS1`/`MinSIS2`/`MinAlphaGap`/`MinGroupSIS2`/`Plasticity` 全链路配置与验证、`BaselineTraits`/`AdaptiveState`/`RuntimeState`/`DirectionalAdaptiveState` 所有权分离、事务化演化与 `HardLimits`/跨居民修改拦截、`Bus.Since` 单调事件游标、每目标 `WasActivated`/`ShameMode` 隔离与过期清理、`M19A–M19D` 机制注册及 `A01–A17` 验收测试）。
- [x] **Phase 3.7A-2**：Active Motivation Integration（支持 `off`/`shadow`/`active` 三态切换、将 Psychosexual Drive 接入 Utility AI 动机竞争、抽象世界行为映射与目标居民独立响应、`HardLimits` 与边界保护、幂等结果反馈、`PsychSexualCompetition`/`PsychSexualOutcome` 因果链与反事实分析、`M19_PSYCHSEXUAL_DRIVE` `MechExecuted` 状态升级、Off/Shadow/Active 消融与 30/365 天实验验证）。
- [x] **M0（iOS 可行性验证）**：`engine/mobile` 最小桥接、`modernc.org/sqlite` iOS 编译与存档恢复验证、`SimulationCore.xcframework` 构建、`SimulationProbe` SwiftUI App 与 `SimulationProbeTests` 在 iOS Simulator (`iPhone 15 Pro`) 及真机 (`iPhone 13 Pro Max, iOS 26.3`) 实测通过（12 人 1 天真机耗时 `1421.5 ms`、`60,778.9x` 实时倍率）、`cmd/mobilecheck` 性能矩阵与确定性差异审计（详见 [M0_COMPATIBILITY_REPORT.md](ios/M0_COMPATIBILITY_REPORT.md) 与 [M0_RUNTIME_DESIGN.md](ios/M0_RUNTIME_DESIGN.md)）。
- [x] **M1.1（Runtime Correctness & Persistence）**：`psychology`/`metacognition`/`experience`/`attraction` 快照有序化与 `psychsexualadapter.AppliedOutcomes` 持久化、补齐 `LastPerceptionAt`/`LastMetaAt`/`Perceptions`/`ActionSeq`/`PathFails`/`DailyStats` 快照恢复、SQLite 分级保留策略（`RuntimeCheckpoint`/`AutomaticSnapshot`/`MilestoneSnapshot`/`ManualSnapshot`）与无损迁移（7 天 DB 由 `326.77 MB` 降至 `26.35 MB`，30 天 `70.51 MB` 零不变量违规；详见 [M1_1_PERSISTENCE_REPORT.md](ios/M1_1_PERSISTENCE_REPORT.md)）。
- [x] **M1.2（Unified Simulation Runtime）**：新增 `engine/internal/runtime`（`SimulationRuntime`/`RemoteRuntime` 接口、`WorldSession` 生命周期状态机与并发互斥、`WorldManager` 多世界管理与 `CloneWorld` 分支、`ConfigSnapshot` 配置隔离），并将 `engine/mobile` 重构为统一运行时的轻量 `gomobile` 适配层（`-race` 多世界隔离、泄漏检测、`SimulationCore.xcframework` 与 CLI 回归全部通过；详见 [M1_2_UNIFIED_RUNTIME.md](ios/M1_2_UNIFIED_RUNTIME.md)）。
- [x] **M1.3（World Template Framework）**：新增 `engine/internal/template`（`WorldTemplate` Schema 与校验、YAML/JSON 导入导出、`village`/`island`/`coliving`/`psych_lab` 四种内置可运行模板、混合确定性 `PopulationGenerator`、`TemplateManager` 只读保护与 `InstantiateWorld`，以及 `engine/mobile` 模板接入；四种模板 7 天/30 天实测全部通过零不变量违规；详见 [M1_3_WORLD_TEMPLATES.md](ios/M1_3_WORLD_TEMPLATES.md)）。
- [x] **M1.4（Mobile Simulation Scheduler）**：新增 `engine/internal/scheduler`（`Manual`/`Realtime`/`CatchUp`/`BackgroundTask`/`Remote` 模式、`SimulationJob` 生命周期与互斥、防时间回拨与暂停安全的离线补算、电量/低电量/温控/内存/存储资源预算），接入 `engine/mobile/scheduler.go` 与 `SimulationProbe`，并通过 `-race`、iOS Simulator 与真机 `iPhone 13 Pro Max` 实测（详见 [M1_4_MOBILE_SCHEDULER.md](ios/M1_4_MOBILE_SCHEDULER.md)）。
- [x] **M2.1（Microcosm iOS App Foundation & World Management）**：新增 `engine/mobile/microcosm.go`（`MicrocosmManager` 多世界/模板/人口生成/事件/暂停恢复桥接）与正式 SwiftUI 工程 `ios/Microcosm.xcodeproj`（Worlds、CreateWorld Quick/Advanced、Simulation、Templates、Agents、Settings 四页签、浅色/深色适配、中英文国际化、生命周期检查点），并通过 `-race`、iOS Simulator 与真机 `iPhone 13 Pro Max` 实测（详见 [M2_1_MICROCOSM_APP.md](ios/M2_1_MICROCOSM_APP.md)）。
- [x] **M2.2（Template Studio）**：在 Go 侧实现分级校验 `ValidateTemplateDetailed`（Error/Warning）与 1 天隔离试运行 `TrialRunTemplate`，并在 `Microcosm` 中完成 Built-in/Custom 模板中心、7 分组模板编辑器（含逻辑场所拖拽排序、高级心理参数说明与默认值恢复、YAML/JSON 导入导出、未保存提醒），通过 `-race`、iOS Simulator 与真机 `iPhone 13 Pro Max` 实测（详见 [M2_2_TEMPLATE_STUDIO.md](ios/M2_2_TEMPLATE_STUDIO.md)）。
- [x] **M2.3（Agent Studio）**：新增 `engine/internal/agentlib`（Go 统一参数字典 `Trait`/`State`/`Context`/`Derived` 分类、7 套人格预设、`AgentLibrary` 独立存档与 YAML/JSON 导入导出、确定性批量人口生成），接入 `engine/mobile/agent_studio.go` 与 `Microcosm` 人物库/编辑器/参数字典/批量生成 UI，并通过 `-race`、iOS Simulator 与真机 `iPhone 13 Pro Max` 实测（详见 [M2_3_AGENT_STUDIO.md](ios/M2_3_AGENT_STUDIO.md)）。
- [x] **M2.4（World Observation & Visualization）**：在 `engine/mobile/observation.go` 与 `sqlite.go` 实现地图布局、人物行为可视化映射、场所详情、分页因果事件与规则化每日纪事；在 `Microcosm` 中完成 `SpriteKit` 2D 场景（4 模板主题、昼夜光照与天气、男女角色插画形象、插值移动、缩放拖动与跟随）、场所列表、事件时间线及纯数据节能模式，通过 `-race`、iOS Simulator 与真机 `iPhone 13 Pro Max` 实测（详见 [M2_4_WORLD_OBSERVATION.md](ios/M2_4_WORLD_OBSERVATION.md)）。
- [x] **M2.5（Mind Inspector & Social Network）**：新增 `engine/mobile/inspector.go`（`GetAgentInspectorJSON`、`GetSocialNetworkJSON`、`GetDyadicComparisonJSON`、`GetPsychologicalTimelineJSON`），并在 `Microcosm` 中完成 6 页签人物心理观察面板（含 Standard/Research 观察者模式切换、Psychsexual 运行态与决策分解、因果链）、交互式社会关系图谱（多图层与阈值过滤）及双人不对称关系对照页，通过 `-race`、iOS Simulator 与真机 `iPhone 13 Pro Max` 实测（详见 [M2_5_MIND_INSPECTOR.md](ios/M2_5_MIND_INSPECTOR.md)）。
- [x] **M2.5A（Agent Persistence & World Population Integration）**：修复 `config.CharacterConfig`/`CharacterPersonality`/`CharacterSchedule`/`CharacterAppearance` 缺失 JSON tag 与 `AgentProfile` `json:",inline"` 导致的跨端序列化丢字段问题；实现 `AgentProfile` (`ProfileVersion`) 与世界运行实例 (`SourceProfileID`/`ProfileVersion`/`JoinedAtWorldSec`) 隔离；打通 `CreateWorldSheet` `Random`/`Manual`/`Hybrid` 三模式与完整 `AgentProfile` 传入；在 `app.Engine`/`runtime.WorldSession`/`mobile` 步边界实现 `AddAgent`/`RemoveAgent`（住宅容量校验、全模块初始化、陌生人默认关系、活跃交互/约定安全取消、保留历史事件）及 `WorldPopulationView` UI，通过 `-race`、iOS Simulator 与真机实测（详见 [M2_5A_AGENT_PERSISTENCE.md](ios/M2_5A_AGENT_PERSISTENCE.md)）。
- [ ] **Phase 3.7**：Cognition, Intelligence and Bounded Rationality（认知能力、智力差异与有限理性）。
- [ ] **Phase 3.8**：Skills, Learning, Work and Personal Development（技能、学习、工作与个人成长）。
- [ ] **Phase 3.9**：Long-Term Memory, Life Experience and Personality Development（记忆整合、人生经历与人格发展）。
- [ ] **Phase 4**：云端 LLM 接入（OpenAI Compatible Provider、异步决策队列、双重预算与费用控制、自动降级）。
- [ ] **Phase 5**：记忆与认知系统（短期/长期/情绪/秘密/错误记忆、客观事实 vs 主观认知 vs 社会共识、谣言与误解）。
- [ ] **Phase 6**：正式美术渲染（手绘水彩背景与序列帧、屋顶渐隐、室内场景、四季与萤火虫/炊烟）。
- [ ] **Phase 7**：社会实验与因果分析（365 天回放、平行世界分支对比、社会网络图谱、蝴蝶效应追溯）。

## Phase 3.6A 社会行为修复（第一轮）

- [x] 普通交谈按当事人各自的社交疲劳、独处需求和对话语气结算。保留中途的批评，失约可以产生可观察的不满。
- [x] 从已产生的恋爱兴趣进入真实邀请，执行到场、中断、回应、再次约会和双方协议确认。明确拒绝继续受边界约束。
- [x] F4 山间纪事可筛选约会、恋爱及冲突。筛选缓存保留最多 100 条，重新连接时从世界快照的近期事件重建。
- [x] 在 engine 目录运行 `go run ./cmd/socialcheck -seed 35104 -count 3 -days 30`。默认使用 characters.yaml 的 12 人新世界，无数据库写入。每行 JSON 给出累计事件和当日有向关系分布。300 秒为加速诊断步长，不能代表逐帧模拟。
- [ ] 以更多种子和不同时间步复核关系饱和、单向追求和恋爱持续时间。长测命令为 `go run ./cmd/socialcheck -seed 35104 -count 30 -days 365`，输出第 30、90、365 天检查点。
- [ ] 扩充资源竞争、价值观分歧、分手和修复的现实触发来源。继续验证群聊中第三方与直接当事人的不同体验。

## 独立实验分支 (Experimental Branches)
- [x] **Dyadic Psychology Lab V0.2 (`engine/internal/dyadiclab`, `engine/cmd/dyadiclab`)**：在 V0.1 基础上完成动态平衡吸引更新（连续时间目标平衡 `new = old + (target - old)*(1 - exp(-rate*dt))`）、因果状态转移矩阵、事件幂等消费、行动语义与生命周期收口（消除空转 `Withdraw->Withdraw`/`RequestSpace->RequestSpace` 与无新意图的重复浪漫表达）、自身边界校验、`T01–T07` 验收测试、5 组消融实验及 30 种子 30/90/365 天对照验证；详见 [DYADIC_PSYCHOLOGY_LAB.md](DYADIC_PSYCHOLOGY_LAB.md)。
