# Artifacts System

`Artifact` (`engine/internal/goals/types.go`) represents structured personal outcomes created and revised through real work:
- Supported `ArtifactType`s: `observation_note`, `photograph_record`, `written_draft`, `illustration_draft`, `design_draft`, `research_note`, `collected_material`, `project_document`, `garden_plan`, `edited_collection`.
- Lifecycle (`ArtifactStatus`): `draft` -> `in_progress` -> `revised` / `completed` -> `archived`.
- Every `Artifact` tracks `SourceEvidenceIDs`, `WorkSessions`, `EffectiveWorkDuration`, `RevisionCount`, and `QualityScore`.
