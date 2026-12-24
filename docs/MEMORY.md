# 记忆与认知系统规划 (MEMORY - Phase 5)

> **状态**：Phase 0–2 仅预留接口与 SQLite 表结构规划，完整实现将在 Phase 5 完成。

## 1. 记忆分类
- 短期记忆 (Short-Term)
- 长期记忆 (Long-Term)
- 情绪记忆 (Emotional)
- 共同记忆 (Shared)
- 秘密记忆 (Secret)
- 错误记忆 (False/Distorted)
- 信念 (Belief)
- 遗忘与衰减机制

## 2. 三层信息隔离
严格区分：
1. **Objective Fact**：世界引擎记录的客观事件。
2. **Subjective Belief**：居民基于自身感知与可信度形成的主观认知。
3. **Social Consensus**：群体传播后的社会共识。

居民只能依据自己知晓的记忆做出判断，支持误解、遗忘、谎言、谣言传播与选择性记忆。向 LLM 请求决策时仅检索与当前情境相关的少量记忆。
