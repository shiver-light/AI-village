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

## 4. 断线重连
Godot 断线后按指数退避重连，收到 `WORLD_SNAPSHOT` 后校验 `map_version` 与 `sequence`，过滤过期/重复序列号并恢复全部人物与移动插值。
