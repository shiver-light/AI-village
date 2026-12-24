# 社会演化实验指南 (SOCIAL_EXPERIMENTS)

## 1. 运行命令
```bash
# 1 天 / 7 天 / 30 天 / 365 天无渲染无 LLM 实验
make simulate DAYS=1 SEED=20261224
make simulate DAYS=7 SEED=20261224
make simulate DAYS=30 SEED=20261224
make simulate DAYS=365 SEED=20261224
```

## 2. 输出文件 (`reports/run-{seed}-{days}/`)
- `summary.json` / `summary.md`：世界整体网络密度、好友数、单向好感、冲突数、聚类与完整性校验。
- `agents.csv`：每人认识人数、发起/受邀/拒绝/助人/受助次数、社交时长、平均孤独度。
- `relationships.csv`：所有已建立关系的 10 维数值与标签。
- `relationship_history.csv`：全部关系变化增量与原因。
- `interactions.csv`、`social_events.csv`、`daily_statistics.csv`。
