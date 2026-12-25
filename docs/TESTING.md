# 测试规范 (TESTING)

## 1. Go 引擎自动化测试
```bash
cd engine
go test ./...
go test -race ./...
go vet ./...
```
覆盖：世界时钟、暂停/恢复、倍率切换、跨天、固定种子复现、需求衰减与恢复、人格影响评分、Utility AI 评分/中断/完成、A* 寻路/不可达/建筑碰撞/河流桥梁/全图连通性、12人24小时连续模拟、SQLite 保存恢复与移动断点恢复、WebSocket 初次连接与重连、快照序列化、事件序列号与无 API Key 独立运行。

## 2. Godot 工程检查
- 执行 `godot --headless --path renderer --import --quit` 或脚本解析检查，确保无 GDScript 语法与资源错误。
- 在具备图形环境的 macOS 上实际启动验证地图、12 名居民、中文 UI、摄像机与重连。

## 3. 24 小时无界面模拟统计
```bash
cd engine && go run ./cmd/simulator --headless --days 1 --stats
```
检查每人行为次数、睡眠时长、进食次数、工作时长、访问地点、失败次数、越界/穿墙检查与内存占用。

## 4. Phase 3.7A-1 Psychosexual Runtime 验证
```bash
cd engine && go test -v -race ./tests -run TestPhase37A1
cd engine && go run ./cmd/p37exp
```
覆盖显式特质加载（含显式 `0.0`）、事件去重、多目标评估隔离、时间尺度一致性、确定性回放、SQLite 快照恢复、Shadow Mode 零干扰及 365 天稳定性。

## 5. Phase 3.7A-2 Active Motivation Integration 验证
```bash
cd engine && go test -v -race ./tests -run TestPhase37A2
cd engine && go run ./cmd/p37a2exp
```
覆盖 Off / Shadow / Active 消融对比、动机竞争与反事实变化统计、双向独立响应与 HardLimits 边界拦截、幂等结果反馈及 365 天 Active Mode 稳定性。
