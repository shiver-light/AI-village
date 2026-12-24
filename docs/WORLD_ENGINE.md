# 世界引擎设计 (WORLD_ENGINE)

## 1. 世界时钟 (`engine/internal/clock`)
- 独立于系统真实时间的 `WorldClock`，固定逻辑步长（默认 `tick_rate: 10` Hz）。
- 支持 `0x, 1x, 5x, 10x, 30x, 60x, 120x, 360x` 倍率动态切换，切换时不发生时间跳跃。
- 支持跨天、跨月（30天/月）、跨年（4季×3月=12月/360天）、昼夜阶段判断（Dawn/Morning/Noon/Afternoon/Dusk/Night）。
- 支持 `--headless --days N` 固定步长快速模拟，不依赖真实等待时间。

## 2. 地图与寻路 (`engine/internal/world`, `engine/internal/pathfinding`)
- 64×64 村落网格，统一使用二维世界坐标 `(x, y)`。
- 区分地形类型：草地、泥土/石板路（移动权重更优）、水域（不可通行）、木桥（可通行）、建筑占地（不可通行）与出入口、交互点。
- 启动时执行 BFS/A* 连通性校验，确保所有 12 栋住宅入口可到达所有公共建筑与交互点。
- 八方向 A* 寻路禁止斜向穿墙，支持路径缓存、动态占位避让与目标失效重规划。

## 3. 事件总线与持久化 (`engine/internal/event`, `engine/internal/storage`)
- 所有重要状态变更生成递增序列号的结构化事件，保留 `CauseEventIDs` 因果链。
- 采用纯 Go SQLite (`modernc.org/sqlite`) + WAL 模式，包含 `worlds`, `agents`, `agent_states`, `actions`, `events`, `snapshots`, `metadata` 表，并预留 Phase 3–5 表结构。
