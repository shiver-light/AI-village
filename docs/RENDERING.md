# 2.5D 等距渲染设计 (RENDERING)

## 1. 等距坐标系统
- 地块尺寸：`TileWidth = 64`, `TileHeight = 32`
- 投影公式：
  - `screenX = (worldX - worldY) * 32.0`
  - `screenY = (worldX + worldY) * 16.0`
- 逆变换公式：
  - `worldX = (screenX / 32.0 + screenY / 16.0) * 0.5`
  - `worldY = (screenY / 16.0 - screenX / 32.0) * 0.5`

## 2. 场景分层
`World` -> `Background` (远山/薄雾) -> `Terrain` (地面/道路/溪流/木桥) -> `Entities` (Y-Sort: 建筑/树木/长椅/12名居民) -> `Environment` (雨/雾/昼夜光照) -> `Camera2D` -> `UI` (`WorldHUD`, `EventFeed`, `AgentInspector`, `BuildingInspector`, `DebugPanel`)。

## 3. 移动插值与昼夜/天气
- 服务端下发路径点、每段累计时间与行为起止世界时间；Godot 根据平滑插值后的世界时间计算角色位置。
- 根据世界时间平滑过渡晨光、正午、黄昏、夜色，夜间建筑窗户亮起暖色灯光。
