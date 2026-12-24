# Phase 3.5C-3D — Relationship Structures, Exclusivity Agreements & Multi-Partner Networks

## 1. 个体偏好、多层接受与多维排他
- **Package**: `engine/internal/relstructures/`
- **Config**: `configs/relationship_structures.yaml` (`RelStructuresConfig`)
- **无单伴侣限制**：沿用 Phase 3.5C-1 的稀疏双边图与本阶段的 `AgentEdgeIndex` + `AgreementParticipantIndex`（`O(E_active)`，避免 `O(N^3)` 三元组扫描），旧单伴侣存档可直接平滑迁移。
- **自由度与双重标准**：`RelationshipStructureProfile` 将自身浪漫/性/情感/时间自由需求与对伴侣自由的接受度分离，`EvaluateSymmetryAndFairness` 检测双重标准与公平感。
- **多层接受度**：`RelationshipAcceptanceProfile` 分离理性接受、道德接受、社会接受、预期情感适应与实际情感适应（`AcceptancePredictionError`）。
- **10 维排他规则**：`RomanticExclusivity`、`SexualExclusivity`、`EmotionalBoundaries`、`TimeCommitment`、`Cohabitation`、`PublicRecognition`、`FinancialAgreement`、`FutureCommitment`、`DisclosureAgreement`、`SharedResponsibility`。

## 2. 多方协议、结构分类、共悦与有限资源
- **多方协议 (`NetworkAgreement`)**：仅当所有 `RequiredSignatories` 确认同一 `Version` 时激活；支持单方随时退出（`WithdrawParticipant`）与版本修订（保留旧版本协议事实供 `AgreementAssessment` 追溯，为 Phase 3.5D 提供事实基础）。
- **结构分类 (`ClassifyAgentStructure`)**：支持单偶、开放关系、多重恋爱、封闭多人关系、关系无政府主义、未定义与冲突状态；未协商的多重关系不会自动归类为协商式非单偶。
- **共悦 (`CompersionState`)**：基于观察到的伴侣幸福感、共情与安全感计算，与嫉妒和被替代恐惧独立共存。
- **有限时间分配 (`ResourceAllocation`)**：禁止负剩余时间与重复占用；私人关系在 `DeriveMetamourView` 中严格隔离，未公开时不向他人泄露。

## 3. 调试接口与后续预留
- `GET /agents/{id}/network`、`GET /relstructures/statistics`。
- Godot `InnerWorldPanel` 新增「多元网络」页签。
- 为 Phase 3.5C-3E（亲密后心理）、3.5C-3F（隐私与社会身份）及 3.5D（嫉妒与背叛）预留接口。
