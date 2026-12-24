package drives

import "between-mountains/engine/internal/config"

type AgentDriveBundle struct {
	Drives      *DriveProfile                `json:"drives"`
	Sexual      *SexualPsychologyProfile     `json:"sexual"`
	Identity    *IdentityProfile             `json:"identity"`
	Preferences *AttractionPreferenceProfile `json:"preferences"`
	Conflicts   []DriveConflict              `json:"conflicts"`
}

// Step runs the ordered 1-tick update:
// 1) Snapshot-based DriveInteractions -> 2) Continuous Drive dynamics ->
// 3) Dual Control Sexual Psychology -> 4) Drive Conflicts.
func (b *AgentDriveBundle) Step(
	simSeconds float64,
	now int64,
	ctx PsychContext,
	cctx ConflictContext,
	cfg config.DrivesConfig,
) {
	if b == nil || b.Drives == nil || simSeconds <= 0 {
		return
	}
	offsets, contribs := ComputeDriveInteractions(b.Drives, ctx, cfg)
	b.Drives.StepDrives(simSeconds, now, ctx, cfg, offsets, contribs)
	if b.Sexual != nil {
		b.Sexual.UpdateDualControl(b.Drives.IsAdult, cfg.Drives.EnableSexualPsychology, b.Drives, ctx, now)
	}
	if cfg.Drives.EnableDriveConflicts {
		b.Conflicts = DetectDriveConflicts(b.Drives, b.Sexual, ctx, cctx, b.Conflicts, cfg, now)
	} else {
		b.Conflicts = nil
	}
}

// Reserved Extension Interfaces for Phase 3.5B-2 through 3.5F
type AttractionEvaluator interface {
	EvaluateAttraction(observerID, targetID string) map[string]float64
}

type DesireAwarenessEvaluator interface {
	EvaluateDesireAwareness(agentID string) float64
}

type PreferenceLearner interface {
	UpdatePreferenceFromExperience(agentID, attribute string, outcome float64)
}
