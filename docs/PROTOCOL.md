# 通信协议文档 (PROTOCOL)

## 1. 端点
- WebSocket：`ws://127.0.0.1:8090/ws`
- HTTP 调试与控制：`http://127.0.0.1:8090`
  - `GET /health`
  - `GET /world`
  - `GET /agents`
  - `GET /agents/{id}`
  - `GET /events`
  - `GET /metrics`
  - `POST /control/pause`
  - `POST /control/resume`
  - `POST /control/speed` (`{"time_scale": 60}`)
  - `POST /control/step` (`{"ticks": 1}`)
  - `POST /control/snapshot`

## 2. WebSocket 统一信封
```json
{
  "version": 1,
  "type": "ACTION_START",
  "sequence": 1024,
  "worldId": "world_001",
  "worldTime": 21600,
  "payload": {}
}
```

## 3. 消息类型
- `WORLD_SNAPSHOT`：全量世界状态（地图版本、时间、倍率、暂停状态、天气、所有居民状态、最近事件）。
- `WORLD_TIME_SYNC`：周期性世界时间、昼夜阶段、天气同步。
- `WORLD_PAUSED` / `WORLD_RESUMED` / `WORLD_SPEED_CHANGED`：时间控制状态变更。
- `ACTION_START` / `ACTION_COMPLETE` / `ACTION_CANCEL`：包含 `agent_id`, `action_id`, `action_type`, `target`, `start_time`, `end_time`, `path`, `segment_durations`, `speed`, `reason`, `status`。
- `AGENT_STATE`：居民需求、情绪、位置、室内状态定期同步。
- `WEATHER_CHANGED`：天气变化。
- `EVENT_CREATED`：结构化世界事件推送。
- `STATE_CORRECTION`：位置/状态纠偏。
- `INTERACTION_PROPOSED` / `INTERACTION_ACCEPTED` / `INTERACTION_REJECTED` / `INTERACTION_STARTED` / `INTERACTION_UPDATED` / `CONVERSATION_TURN` / `INTERACTION_COMPLETED` / `INTERACTION_CANCELLED`
- `RELATIONSHIP_UPDATED` / `COMMITMENT_UPDATED`
- `PING` / `PONG`：心跳检测。

### Phase 3 HTTP 社会调试接口
- `GET /relationships`、`GET /relationships/{source}/{target}`、`GET /relationships/{source}/{target}/history`
- `GET /agents/{id}/relationships`、`GET /agents/{id}/social-memories`、`GET /agents/{id}/perception`、`GET /agents/{id}/social-decisions`
- `GET /interactions`、`GET /interactions/{id}`、`GET /commitments`
- `GET /social/statistics`、`GET /social/graph`、`GET /social/events`

### Phase 3.5C-1 HTTP 关系认知接口
- `GET /agents/{id}/relationship-cognition`：返回 `{id}` 参与的双向关系认知对（含感知、元知觉、预期、认知差异、共同约定）及个人边界列表。
- `GET /relationship-pairs/{a}/{b}`：返回 `(a, b)` 的完整 `RelationshipPair` 与四层 `RelationshipRepresentation`。

### Phase 3.5C-2 HTTP 追求与信号接口
- `GET /agents/{id}/courtship`：返回 `{id}` 的 `CourtshipProfile`、目标追求状态、候选效用拆解、邀约与信号记录。
- `GET /courtship/statistics`：返回浪漫兴趣、接近、表达、邀约、误判、确认关系及违规拦截等统计指标。

### Phase 3.5C-3A HTTP 亲密心理接口
- `GET /agents/{id}/intimacy`：返回 `{id}` 的亲密心理配置与各目标定向亲密状态（双重控制、情感耦合轨迹、四层动机、依恋动态、接近-回避冲突及预期）。
- `GET /intimacy/pairs/{a}/{b}`：返回 `(a, b)` 双方向的亲密心理与预期对比。

### Phase 3.5C-3B HTTP 自主与同意接口
- `GET /agents/{id}/autonomy`：返回 `{id}` 的自主性画像、情境意愿、个人边界及参与的同意上下文列表。
- `GET /consent/statistics`：返回意愿评估、自我沉默、边界表达、同意授予/撤回/失效及安全不变量统计。

### Phase 3.5C-3C HTTP 亲密关系形式接口
- `GET /relforms/pairs/{a}/{b}`：返回 `(a, b)` 的 `RelationshipStructure`（伴侣身份、性经历历史、排他期待、多层标签及四条独立时间线）。
- `GET /relforms/statistics`：返回各类关系形式计数、已完成经历、中止/取消与安全不变量统计。

### Phase 3.5C-3D HTTP 多伴侣网络与结构接口
- `GET /agents/{id}/network`：返回 `{id}` 的关系结构偏好、结构分类、伴侣列表、多方协议及今日时间分配。
- `GET /relstructures/statistics`：返回各类关系结构计数、多方协议与资源冲突等统计。

### Phase 3.5C-3E HTTP 亲密后效接口
- `GET /agents/{id}/post-intimacy`：返回 `{id}` 的亲密经历后多时间尺度评价、后效曲线、想念画像、后悔拆解及重估意图。
- `GET /post-intimacy/statistics`：返回已注册经历、调度任务、已执行评价、记忆巩固及后效统计。

### Phase 3.5C-3F HTTP 社会信息与秘密接口
- `GET /agents/{id}/knowledge`：返回 `{id}` 的情境身份、个人信念库、持有秘密及他人对其声誉评价。
- `GET /social-info/statistics`：返回客观事实、信念记录、传播次数、循环去重、失真、更正、秘密及未授权访问（恒为 0）统计。

### Phase 3.5C-4A HTTP 长期关系接口
- `GET /agents/{id}/long-term`：返回 `{id}` 的维护偏好、各对象长期关系状态（激情、陪伴式爱情、爱情三角、阶段、习惯、疲劳、多时间尺度满意度及采样轨迹）。
- `GET /long-term/statistics`：返回活跃长期关系数、维护次数、习惯数、均值统计及激情重燃次数。

### Phase 3.5C-4B HTTP 冲突与修复接口
- `GET /agents/{id}/relationship-conflicts`：返回 `{id}` 的冲突处理画像、冲突事件列表、未解怨恨记忆、沟通退缩与距离边界状态、道歉记录及修复承诺。
- `GET /conflicts/statistics`：返回冲突事件总数、活跃/已解决/表面和解计数、怨恨数、活跃退缩与边界距离请求数、道歉与修复承诺履行统计及阶段/触发分布。

### Phase 3.5Z 心理观察与因果审计接口
- `GET /agents/{id}/mind-inspector`：返回 `{id}` 的受限观察视角 Mind Inspector 汇总（人格、需求、情绪、心理状态、最近一次 Utility AI 效用分解、已认识关系、知识/信念、经历、记忆与 `CausalTrace`）。
- `GET /mind/group-overview`：返回群体社交网络密度、已认识对数、孤立个体、当前行为分布与运行时不变量违规计数。

### Phase 3.6A 个人目标与成果接口
- `GET /agents/{id}/goals`：返回 `{id}` 的 6 层目标树（长期目标、项目、里程碑、任务）、`Artifact` 成果列表、目标历史、因果追踪与个人统计。
- `GET /goals/statistics`：返回世界级目标、任务、成果、唯一证据、重复证据拦截与无效进度统计。

### Phase 3.6B-1 自主恋爱决策与行为追踪扩展
- `GET /agents/{id}/courtship`：新增 `action_stats`（`Evaluated`/`Selected`/`Started`/`Completed`/`Failed`/`Cancelled`/`Blocked`）与 `decision_traces`（含 `no_action_reason`）。

### Phase 3.6B-3 个人日程与承诺规划接口
- `GET /agents/{id}/schedule`：返回 `{id}` 的 `PlanningProfile`、`ScheduleEntry` 列表与 `PlanAdjustment` 调整历史。
- `GET /planning/statistics`：返回日程总数、协商接受/反建议/拒绝次数、提前取消、改期、日程冲突及失约原因分类统计。

### Phase 3.6B-4 社会网络与群体动力学接口
- `GET /agents/{id}/groups`：返回 `{id}` 的所属 `SocialGroup`、群体角色、中心性指标与孤立状态。
- `GET /network/groups`：返回全局客观网络指标（`DegreeCentrality`、`BetweennessCentrality`、`ClusteringCoefficient`、`Reciprocity`、`EmergentCircles`）与群体统计。

## 4. 断线重连
Godot 断线后按指数退避重连，收到 `WORLD_SNAPSHOT` 后校验 `map_version` 与 `sequence`，过滤过期/重复序列号并恢复全部人物与移动插值。

## Phase 3.6A 社交事件

现有交互对象新增可选字段 `courtship_invitation_id`，缺失表示普通社交或旧存档。约会使用现有 ExpressInterest 互动，仍需接受、到场和完成。
观察者通过 EVENT_CREATED 接收 RelationshipMilestone，payload 中的 interaction_id 和 invitation_id 用于关联同次互动。
courtship_stage 取值包括 date_invited、date_accepted、date_declined、date_cancelled、date_completed、disclosure、reciprocated、deferred、declined、confirmed。只有 confirmed 表示双方协议已确认。普通拒邀不等同于永久拒绝恋爱。
一方实际等待、另一方失约且新建冲突时，ConflictStarted 的 payload 包含 episode_id 和 trigger=missed_promise，cause_event_ids 指向 PromiseBroken。失约次数和冲突次数不可相加当作独立事件数。
