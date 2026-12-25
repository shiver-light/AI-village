# Between Mountains · 山间

一个运行于 macOS 本地的微型 AI 社会模拟系统。12 名拥有独立人格、情绪、生理/心理需求、日常作息与记忆潜力的居民，生活在一个 64×64 的山间村落中，在没有预设剧情的情况下自主生活与演化。

## 核心特性 (Phase 0 - Phase 2)
- **Go 权威世界引擎**：10 Hz 固定逻辑步长，独立世界时钟（支持 0x–360x 倍率、暂停/恢复、无渲染快速模拟）。
- **自然山间村落**：64×64 地形，包含 12 栋居民住宅、茶馆、集市、广场、书屋、农田、树林、溪流与木桥，支持 A* 寻路与动态避让。
- **12 名独立居民**：12 维人格、8 维需求（满足度 0–1）、8 维情绪与 Utility AI 自主行为决策（24+ 基础行为）。
- **SQLite 持久化**：纯 Go SQLite 驱动 + WAL 模式，支持快照、断点恢复、确定性随机种子复现。
- **Godot 4 2.5D 等距渲染**：手绘水彩低饱和自然风格、昼夜光照、薄雾与降雨动画、人物步态/动作动画、中文观察 UI 与调试面板。
- **零 API 依赖**：未配置任何云端 LLM API Key 时完整运行；已预留 Phase 3–7（社会关系、云端 LLM、记忆系统、正式美术、社会实验）接口。

## 环境要求
- macOS (Apple Silicon / Intel)
- Go 1.22+ (`go version`)
- Godot 4.x Stable (`godot` 或 `/Applications/Godot.app/Contents/MacOS/Godot`)
- SQLite 3 (`sqlite3`)
- Git

安装依赖（Homebrew）：
```bash
brew install go godot sqlite
```

## 快速启动
### 一键启动（Go 引擎 + Godot 渲染器）
```bash
./scripts/start.sh
# 或
make run
```
### 停止当前工程进程
```bash
./scripts/stop.sh
```
### 独立运行 Go 世界引擎
```bash
./scripts/start-engine.sh
# 或无渲染快速模拟（例如模拟 1 天 / 30 天 / 365 天）
cd engine && go run ./cmd/simulator --headless --days 1
```
### 独立运行 Godot 渲染器
```bash
./scripts/start-renderer.sh
# 或
make renderer
```

## 配置说明
配置文件位于 `configs/`：
- `configs/world.yaml`：世界名称、随机种子、时间倍率、地图尺寸、存储与服务端口（默认 `127.0.0.1:8080`）。
- `configs/characters.yaml`：12 名居民的年龄、职业、住宅、工作地点、12 维人格、作息偏好与外观标识。
- `configs/behaviors.yaml`：需求衰减/恢复速率与行为基础参数。
- `configs/llm.yaml`：云端 LLM 接口与预算控制配置（默认 `enabled: false`, `provider: mock`）。
- `configs/map.json`：64×64 山间村落地形、道路、溪流、木桥、建筑与交互点（Go 与 Godot 共用）。

## 调试与测试
```bash
# 环境检查
./scripts/check-env.sh

# 运行全套测试（含 race 检测与 go vet）
./scripts/test.sh
# 或
make test

# 独立双 Agent 心理实验模块 (Dyadic Psychology Lab V0.1)
make dyadic-test
make dyadic-lab DYADIC_SCENARIO=d06_free_evolution DYADIC_DAYS=30
```
详情见 [docs/DYADIC_PSYCHOLOGY_LAB.md](docs/DYADIC_PSYCHOLOGY_LAB.md)。
HTTP 调试接口（默认 `http://127.0.0.1:8080`）：
- `GET /health`、`GET /world`、`GET /agents`、`GET /agents/{id}`、`GET /events`、`GET /metrics`
- `POST /control/pause`、`POST /control/resume`、`POST /control/speed`、`POST /control/step`、`POST /control/snapshot`

## 快捷键
| 快捷键 | 功能 |
|---|---|
| `Space` | 暂停 / 继续 |
| `1` - `6` | 切换时间倍率（1x / 5x / 10x / 30x / 60x / 120x） |
| `F1` | 显示 / 隐藏调试面板 |
| `F2` | 显示 / 隐藏全部人物名称 |
| `F3` | 显示 / 隐藏寻路路径 |
| `F4` | 打开 / 关闭事件历史 |
| `F5` | 手动保存世界快照 |
| `H` | 隐藏 / 恢复 UI |
| `Esc` | 关闭当前面板或取消跟随 |
| `Home` | 返回世界全景 |
| 鼠标左键 | 选择人物或建筑 |
| 鼠标拖动 / 触控板 | 平移地图 |
| 滚轮 / 触控板双指 | 缩放地图 |
| 双击人物 | 跟随人物 |

## 世界存档管理
- 数据库默认保存于 `data/between_mountains.db`。
- **保留旧世界存档**：直接备份 `data/between_mountains.db` 即可，引擎重启后会自动恢复。
- **重新创建世界**：使用 `--new-world` 参数启动引擎，或显式备份后删除 `data/between_mountains.db`。系统绝不会在启动时自动清空历史数据。

## 常见问题
1. **未找到 Godot**：确认已安装 Godot 4.x 至 `/Applications/Godot.app` 或已加入 `PATH`，可运行 `./scripts/check-env.sh` 排查。
2. **端口 8080 被占用**：修改 `configs/world.yaml` 中的 `server.port` 与 `renderer` 连接地址，或停止冲突进程。
3. **无 API Key**：默认即为纯规则模式（Utility AI），无需任何 API Key 即可完整运行。
