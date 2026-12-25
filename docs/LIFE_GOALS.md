# Life Goals System (Phase 3.6A)

## Overview
Phase 3.6A introduces an executable, evidence-backed Life Goal system (`engine/internal/goals/`) integrated directly into the existing Go Utility AI (`behavior.EvaluateCandidates` + `app.Engine.decideNextActionLocked`).

- **No parallel decision engine**: Goal tasks compete fairly with survival (`Eat`, `Sleep`), `Work`, and social actions via `GoalContribution`.
- **No fabricated progress**: Progress only advances from verifiable `GoalEvidence` produced by real action execution and effective duration.
- **No LLM dependency**: Runs 100% deterministically with rule-based templates (`configs/goals.yaml`, `configs/tasks.yaml`).
