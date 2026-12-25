# Goal Hierarchy

The system implements a 6-level hierarchy (`GoalLevel`):
- **Level 0 (`LevelValue`)**: Core value orientation derived from existing `personality.Traits` and interests.
- **Level 1 (`LevelLifeGoal`)**: Long-term personal life goal (`GoalSemantics`: `achievement`, `maintenance`, `development`, `exploration`).
- **Level 2 (`LevelProject`)**: Concrete multi-day project with an associated `ArtifactType`.
- **Level 3 (`LevelMilestone`)**: Phased milestones whose progress is derived strictly from child tasks.
- **Level 4 (`LevelTask`)**: Executable tasks with dependencies, `TargetLocationID`, `RequiredDuration`, and `RequiredEvidence`.
- **Level 5 (`LevelAction`)**: Concrete `behavior.Action`s (`Observe`, `CollectMaterial`, `RecordObservation`, `Explore`, `Read`, `CreateDraft`, `ContinueProject`, `ReviseArtifact`, `OrganizeMaterial`, `ReviewProject`, `PracticeActivity`).
