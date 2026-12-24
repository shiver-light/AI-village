# 云端 LLM 接入与预算控制 (LLM - Phase 4)

> **状态**：Phase 0–2 已建立 `LLMProvider` 接口、`MockProvider` 与预算控制结构，默认 `enabled: false, provider: mock`，不进行任何真实付费 API 调用。

## 1. 接口定义 (`engine/internal/llm`)
```go
type LLMProvider interface {
    Generate(ctx context.Context, req GenerateRequest) (*GenerateResponse, error)
}
```
支持 OpenAI Compatible API（Qwen Flash/Plus、DeepSeek Flash/Pro 等），模型名称、地址与单价在 `configs/llm.yaml` 中配置。API Key 仅通过环境变量（`DASHSCOPE_API_KEY`, `DEEPSEEK_API_KEY`, `OPENAI_API_KEY`）注入。

## 2. 边界与安全约束
- LLM 仅输出结构化行为意图（`action`, `target`, `emotion`, `reason`, `dialogue`）。
- 禁止 LLM 直接修改数据库、坐标或他人心理状态；Go 负责校验前置条件并执行。
- 异步队列 + 超时 + 重试 + 过期决策丢弃，不阻塞世界主循环。

## 3. 双重预算控制
- **现实时间预算**：`max_cost_per_real_day`, `max_cost_per_real_month`（不因时间加速而绕过）。
- **虚拟时间预算**：`max_tokens_per_world_day`, `max_calls_per_agent_per_world_day`。
- 请求前原子预留最大可能费用，完成后按实际 `usage` 结算，统计持久化至 SQLite；超限自动降级为 `rule_based`。
