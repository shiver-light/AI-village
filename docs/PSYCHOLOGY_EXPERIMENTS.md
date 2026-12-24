# 心理学实验与消融指南 (PSYCHOLOGY_EXPERIMENTS)

## 1. 运行命令
```bash
# 运行全部 10 组对照实验 + 8 项消融实验 (每组 N=100 配对样本)
make psychology-experiment

# 运行单项实验
make psychology-experiment SCENARIO=public_failure
make psychology-experiment SCENARIO=shame_repairability
make psychology-experiment SCENARIO=meta_emotion

# 仅运行消融实验
make psychology-ablation

# 运行长期世界 A/B 对比 (关闭 vs 开启心理引擎)
make simulate DAYS=30 SEED=20261224 PSYCHOLOGY=false
make simulate DAYS=30 SEED=20261224 PSYCHOLOGY=true
```

## 2. 10 组实验覆盖
`public_failure`, `ideal_self_gap`, `responsibility_attribution`, `global_specific_attribution`, `feedback_source`, `shame_repairability`, `repeated_failure`, `emotional_reactivation`, `individual_difference`, `meta_emotion`。
输出目录：`reports/psychology/run-{timestamp}/`（含 `overview.md`, `summary.json`, 各实验 `.csv` 与 `ablation.csv`）。
