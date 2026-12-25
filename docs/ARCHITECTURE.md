# 系统架构 (ARCHITECTURE)

## 1. 三模块解耦设计
```
+------------------------+     WebSocket (ws://127.0.0.1:8080/ws)     +------------------------+
|   Go World Engine      | <========================================> |   Godot 4 Renderer     |
|  (Single Source of     |     HTTP Debug/Control (/health, /world)   |  (2.5D Isometric View  |
|   Truth & Simulation)  | <----------------------------------------- |   & Observer UI)       |
+-----------+------------+                                            +------------------------+
            |
            v  (Async, Non-blocking, Optional - Phase 4)
+------------------------+
|  Cloud LLM Provider    |
| (OpenAI Compatible API)|
+------------------------+
```

## 2. 核心原则
- **Go 唯一权威**：时间推进、坐标移动、A* 寻路、需求/情绪计算、行为校验与执行、SQLite 持久化全部在 Go 完成。
- **Godot 纯表现层**：根据服务端下发的路径点与世界时间进行客户端插值渲染，不修改权威状态；退出后 Go 继续运行，重连后恢复完整状态。
- **LLM 非阻塞且可选**：LLM 仅提出结构化行为意图，Go 校验前置条件并决定是否执行；无 API Key 时 Utility AI 独立驱动全村生活。
- **本地安全**：所有端口仅监听 `127.0.0.1`，数据全部存储在本地 `data/`。

## 3. Phase 3.7A-1 Psychosexual Runtime（Shadow Mode）
- `psychsexual` 独立模块通过 `engine/internal/psychsexualadapter` 接入主世界 `app.Engine`。
- 在 Shadow Mode 下读取主世界合法可感知输入并独立推进模拟时间状态，通过 `WorldSnapshot.PsychSexualJSON` 持久化，不修改 Utility AI 行动选择与主世界 RNG。详见 [PSYCHSEXUAL_RUNTIME.md](psychology/PSYCHSEXUAL_RUNTIME.md)。
