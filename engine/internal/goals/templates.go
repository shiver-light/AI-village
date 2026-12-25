package goals

import (
	"strings"

	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/personality"
)

// SelectTemplateForAgent picks the best matching GoalTemplateConfig from occupation, interests, and personality.
// Never branches on agent ID or name.
func SelectTemplateForAgent(
	templates []config.GoalTemplateConfig,
	occupation string,
	likes []string,
	p personality.Traits,
) config.GoalTemplateConfig {
	bestIdx := 0
	bestScore := -1.0
	for i, tpl := range templates {
		score := 0.0
		for _, prof := range tpl.SupportedProfessions {
			if strings.Contains(occupation, prof) || strings.Contains(prof, occupation) {
				score += 3.0
			}
		}
		for _, intr := range tpl.SupportedInterests {
			for _, lk := range likes {
				if strings.Contains(lk, intr) || strings.Contains(intr, lk) {
					score += 1.5
				}
			}
		}
		switch tpl.ID {
		case "tpl_env_doc":
			score += p.Openness*0.5 + p.Curiosity*0.4
		case "tpl_writing":
			score += p.Openness*0.5 + p.Conscientiousness*0.4
		case "tpl_design":
			score += p.Openness*0.4 + p.Ambition*0.4
		case "tpl_explore":
			score += p.Curiosity*0.6 + p.Independence*0.4
		case "tpl_learning":
			score += p.Conscientiousness*0.5 + p.Curiosity*0.4
		}
		if score > bestScore {
			bestScore = score
			bestIdx = i
		}
	}
	if len(templates) == 0 {
		return config.GoalTemplateConfig{
			ID:                        "tpl_env_doc",
			Category:                  "document_environment",
			Semantics:                 "achievement",
			Title:                     "环境记录项目",
			ArtifactType:              "observation_note",
			RequiredDistinctLocations: 3,
		}
	}
	return templates[bestIdx]
}

// BuildMilestonesAndTasks decomposes a Project Goal into Milestones (Level 3) and Tasks (Level 4)
// using valid map locations (never referencing nonexistent buildings).
func BuildMilestonesAndTasks(
	tpl config.GoalTemplateConfig,
	agID, lifeGoalID, projectID, homeID, workplaceID string,
	availableLocations []string,
	nextID func(prefix string) string,
	now int64,
) ([]*Goal, []*Task) {
	var milestones []*Goal
	var tasks []*Task

	pickLoc := func(idx int, preferHomeOrWork bool) string {
		if preferHomeOrWork {
			if workplaceID != "" {
				return workplaceID
			}
			if homeID != "" {
				return homeID
			}
		}
		if len(availableLocations) > 0 {
			return availableLocations[idx%len(availableLocations)]
		}
		if workplaceID != "" {
			return workplaceID
		}
		return homeID
	}

	var prevTaskIDs []string
	switch tpl.ID {
	case "tpl_env_doc":
		m1 := &Goal{
			ID: nextID("ms"), OwnerAgentID: agID, ParentGoalID: projectID, TemplateID: tpl.ID,
			GoalType: SemanticsAchievement, GoalLevel: LevelMilestone, Category: tpl.Category,
			Title: "多点实地观察与收集", Source: SourceInitialProfile, Status: GoalActive,
			BaseImportance: 0.75, CurrentPriority: 0.75, Commitment: 0.75,
			RequiredCount: 3, CreatedAt: now, ActivatedAt: now,
		}
		var m1Tasks []string
		for i := 0; i < 3; i++ {
			tid := nextID("tsk")
			act := behavior.ActionObserve
			ev := EvObservationCompleted
			title := "实地观察与记录"
			if i == 1 {
				act = behavior.ActionCollectMaterial
				ev = EvMaterialCollected
				title = "收集环境素材"
			}
			t := &Task{
				ID: tid, OwnerAgentID: agID, LifeGoalID: lifeGoalID, ProjectID: projectID, MilestoneID: m1.ID,
				TaskType: "field_observe", Title: title, Status: TaskAvailable,
				ActionType: act, TargetLocationID: pickLoc(i, false),
				RequiredDuration: 1500, RequiredEvidence: ev, CreatedAt: now,
			}
			tasks = append(tasks, t)
			m1.ChildGoalIDs = append(m1.ChildGoalIDs, tid)
			m1Tasks = append(m1Tasks, tid)
		}
		m2 := &Goal{
			ID: nextID("ms"), OwnerAgentID: agID, ParentGoalID: projectID, TemplateID: tpl.ID,
			GoalType: SemanticsAchievement, GoalLevel: LevelMilestone, Category: tpl.Category,
			Title: "整理与完成记录集", Source: SourceInitialProfile, Status: GoalPendingOrAccepted(),
			BaseImportance: 0.80, CurrentPriority: 0.75, Commitment: 0.75,
			RequiredCount: 2, CreatedAt: now,
		}
		tOrg := &Task{
			ID: nextID("tsk"), OwnerAgentID: agID, LifeGoalID: lifeGoalID, ProjectID: projectID, MilestoneID: m2.ID,
			TaskType: "organize_material", Title: "整理观察记录", Status: TaskPending,
			ActionType: behavior.ActionOrganizeMaterial, TargetLocationID: pickLoc(0, true),
			RequiredDuration: 1500, RequiredEvidence: EvArtifactCreated, Dependencies: m1Tasks, CreatedAt: now,
		}
		tRev := &Task{
			ID: nextID("tsk"), OwnerAgentID: agID, LifeGoalID: lifeGoalID, ProjectID: projectID, MilestoneID: m2.ID,
			TaskType: "review_project", Title: "检查并完成作品集", Status: TaskPending,
			ActionType: behavior.ActionReviewProject, TargetLocationID: pickLoc(0, true),
			RequiredDuration: 1200, RequiredEvidence: EvProjectReviewed, Dependencies: []string{tOrg.ID}, CreatedAt: now,
		}
		m2.ChildGoalIDs = []string{tOrg.ID, tRev.ID}
		milestones = append(milestones, m1, m2)
		tasks = append(tasks, tOrg, tRev)

	case "tpl_writing":
		m1 := &Goal{
			ID: nextID("ms"), OwnerAgentID: agID, ParentGoalID: projectID, TemplateID: tpl.ID,
			GoalType: SemanticsAchievement, GoalLevel: LevelMilestone, Category: tpl.Category,
			Title: "素材阅读与积累", Source: SourceInitialProfile, Status: GoalActive,
			BaseImportance: 0.75, CurrentPriority: 0.75, Commitment: 0.75, RequiredCount: 2, CreatedAt: now, ActivatedAt: now,
		}
		tRead := &Task{
			ID: nextID("tsk"), OwnerAgentID: agID, LifeGoalID: lifeGoalID, ProjectID: projectID, MilestoneID: m1.ID,
			TaskType: "read_material", Title: "阅读参考资料", Status: TaskAvailable,
			ActionType: behavior.ActionRead, TargetLocationID: "library",
			RequiredDuration: 1800, RequiredEvidence: EvReadingSessionCompleted, CreatedAt: now,
		}
		tObs := &Task{
			ID: nextID("tsk"), OwnerAgentID: agID, LifeGoalID: lifeGoalID, ProjectID: projectID, MilestoneID: m1.ID,
			TaskType: "record_observation", Title: "记录生活观察素材", Status: TaskAvailable,
			ActionType: behavior.ActionRecordObservation, TargetLocationID: pickLoc(1, false),
			RequiredDuration: 1500, RequiredEvidence: EvObservationCompleted, CreatedAt: now,
		}
		m1.ChildGoalIDs = []string{tRead.ID, tObs.ID}
		prevTaskIDs = []string{tRead.ID, tObs.ID}

		m2 := &Goal{
			ID: nextID("ms"), OwnerAgentID: agID, ParentGoalID: projectID, TemplateID: tpl.ID,
			GoalType: SemanticsAchievement, GoalLevel: LevelMilestone, Category: tpl.Category,
			Title: "初稿撰写与持续写作", Source: SourceInitialProfile, Status: GoalAccepted,
			BaseImportance: 0.80, CurrentPriority: 0.78, Commitment: 0.80, RequiredCount: 2, CreatedAt: now,
		}
		tDraft := &Task{
			ID: nextID("tsk"), OwnerAgentID: agID, LifeGoalID: lifeGoalID, ProjectID: projectID, MilestoneID: m2.ID,
			TaskType: "create_draft", Title: "创建写作初稿", Status: TaskPending,
			ActionType: behavior.ActionCreateDraft, TargetLocationID: homeID,
			RequiredDuration: 1800, RequiredEvidence: EvDraftCreated, Dependencies: prevTaskIDs, CreatedAt: now,
		}
		tCont := &Task{
			ID: nextID("tsk"), OwnerAgentID: agID, LifeGoalID: lifeGoalID, ProjectID: projectID, MilestoneID: m2.ID,
			TaskType: "continue_project", Title: "持续写作推进", Status: TaskPending,
			ActionType: behavior.ActionContinueProject, TargetLocationID: homeID,
			RequiredDuration: 2100, RequiredEvidence: EvProductiveTimeRecorded, Dependencies: []string{tDraft.ID}, CreatedAt: now,
		}
		m2.ChildGoalIDs = []string{tDraft.ID, tCont.ID}

		m3 := &Goal{
			ID: nextID("ms"), OwnerAgentID: agID, ParentGoalID: projectID, TemplateID: tpl.ID,
			GoalType: SemanticsAchievement, GoalLevel: LevelMilestone, Category: tpl.Category,
			Title: "审阅与修订定稿", Source: SourceInitialProfile, Status: GoalAccepted,
			BaseImportance: 0.85, CurrentPriority: 0.80, Commitment: 0.80, RequiredCount: 2, CreatedAt: now,
		}
		tRev := &Task{
			ID: nextID("tsk"), OwnerAgentID: agID, LifeGoalID: lifeGoalID, ProjectID: projectID, MilestoneID: m3.ID,
			TaskType: "review_project", Title: "审阅文稿", Status: TaskPending,
			ActionType: behavior.ActionReviewProject, TargetLocationID: homeID,
			RequiredDuration: 1200, RequiredEvidence: EvProjectReviewed, Dependencies: []string{tCont.ID}, CreatedAt: now,
		}
		tEdit := &Task{
			ID: nextID("tsk"), OwnerAgentID: agID, LifeGoalID: lifeGoalID, ProjectID: projectID, MilestoneID: m3.ID,
			TaskType: "revise_artifact", Title: "修订文稿定稿", Status: TaskPending,
			ActionType: behavior.ActionReviseArtifact, TargetLocationID: homeID,
			RequiredDuration: 1500, RequiredEvidence: EvDraftRevised, Dependencies: []string{tRev.ID}, CreatedAt: now,
		}
		m3.ChildGoalIDs = []string{tRev.ID, tEdit.ID}
		milestones = append(milestones, m1, m2, m3)
		tasks = append(tasks, tRead, tObs, tDraft, tCont, tRev, tEdit)

	case "tpl_design":
		m1 := &Goal{
			ID: nextID("ms"), OwnerAgentID: agID, ParentGoalID: projectID, TemplateID: tpl.ID,
			GoalType: SemanticsAchievement, GoalLevel: LevelMilestone, Category: tpl.Category,
			Title: "环境调研与需求记录", Source: SourceInitialProfile, Status: GoalActive,
			BaseImportance: 0.75, CurrentPriority: 0.75, Commitment: 0.75, RequiredCount: 2, CreatedAt: now, ActivatedAt: now,
		}
		tSurvey := &Task{
			ID: nextID("tsk"), OwnerAgentID: agID, LifeGoalID: lifeGoalID, ProjectID: projectID, MilestoneID: m1.ID,
			TaskType: "observe_site", Title: "现场环境观察", Status: TaskAvailable,
			ActionType: behavior.ActionObserve, TargetLocationID: pickLoc(0, false),
			RequiredDuration: 1500, RequiredEvidence: EvObservationCompleted, CreatedAt: now,
		}
		tRec := &Task{
			ID: nextID("tsk"), OwnerAgentID: agID, LifeGoalID: lifeGoalID, ProjectID: projectID, MilestoneID: m1.ID,
			TaskType: "record_observation", Title: "记录设计需求", Status: TaskAvailable,
			ActionType: behavior.ActionRecordObservation, TargetLocationID: pickLoc(1, false),
			RequiredDuration: 1500, RequiredEvidence: EvObservationCompleted, CreatedAt: now,
		}
		m1.ChildGoalIDs = []string{tSurvey.ID, tRec.ID}

		m2 := &Goal{
			ID: nextID("ms"), OwnerAgentID: agID, ParentGoalID: projectID, TemplateID: tpl.ID,
			GoalType: SemanticsAchievement, GoalLevel: LevelMilestone, Category: tpl.Category,
			Title: "方案起草与完善", Source: SourceInitialProfile, Status: GoalAccepted,
			BaseImportance: 0.80, CurrentPriority: 0.78, Commitment: 0.80, RequiredCount: 2, CreatedAt: now,
		}
		tDraft := &Task{
			ID: nextID("tsk"), OwnerAgentID: agID, LifeGoalID: lifeGoalID, ProjectID: projectID, MilestoneID: m2.ID,
			TaskType: "create_draft", Title: "起草设计方案", Status: TaskPending,
			ActionType: behavior.ActionCreateDraft, TargetLocationID: pickLoc(0, true),
			RequiredDuration: 1800, RequiredEvidence: EvDraftCreated, Dependencies: []string{tSurvey.ID, tRec.ID}, CreatedAt: now,
		}
		tRevise := &Task{
			ID: nextID("tsk"), OwnerAgentID: agID, LifeGoalID: lifeGoalID, ProjectID: projectID, MilestoneID: m2.ID,
			TaskType: "revise_artifact", Title: "修改完善设计文档", Status: TaskPending,
			ActionType: behavior.ActionReviseArtifact, TargetLocationID: pickLoc(0, true),
			RequiredDuration: 1800, RequiredEvidence: EvDraftRevised, Dependencies: []string{tDraft.ID}, CreatedAt: now,
		}
		m2.ChildGoalIDs = []string{tDraft.ID, tRevise.ID}
		milestones = append(milestones, m1, m2)
		tasks = append(tasks, tSurvey, tRec, tDraft, tRevise)

	case "tpl_explore":
		m1 := &Goal{
			ID: nextID("ms"), OwnerAgentID: agID, ParentGoalID: projectID, TemplateID: tpl.ID,
			GoalType: SemanticsExploration, GoalLevel: LevelMilestone, Category: tpl.Category,
			Title: "探索未访区域", Source: SourceInitialProfile, Status: GoalActive,
			BaseImportance: 0.78, CurrentPriority: 0.78, Commitment: 0.75, RequiredCount: 4, CreatedAt: now, ActivatedAt: now,
		}
		var expIDs []string
		for i := 0; i < 4; i++ {
			tid := nextID("tsk")
			t := &Task{
				ID: tid, OwnerAgentID: agID, LifeGoalID: lifeGoalID, ProjectID: projectID, MilestoneID: m1.ID,
				TaskType: "explore_area", Title: "探索新区域", Status: TaskAvailable,
				ActionType: behavior.ActionExplore, TargetLocationID: pickLoc(i, false),
				RequiredDuration: 1800, RequiredEvidence: EvNewLocationDiscovered, CreatedAt: now,
			}
			tasks = append(tasks, t)
			m1.ChildGoalIDs = append(m1.ChildGoalIDs, tid)
			expIDs = append(expIDs, tid)
		}
		m2 := &Goal{
			ID: nextID("ms"), OwnerAgentID: agID, ParentGoalID: projectID, TemplateID: tpl.ID,
			GoalType: SemanticsExploration, GoalLevel: LevelMilestone, Category: tpl.Category,
			Title: "整理探索记录", Source: SourceInitialProfile, Status: GoalAccepted,
			BaseImportance: 0.80, CurrentPriority: 0.75, Commitment: 0.75, RequiredCount: 1, CreatedAt: now,
		}
		tSum := &Task{
			ID: nextID("tsk"), OwnerAgentID: agID, LifeGoalID: lifeGoalID, ProjectID: projectID, MilestoneID: m2.ID,
			TaskType: "organize_material", Title: "整理探索笔记", Status: TaskPending,
			ActionType: behavior.ActionOrganizeMaterial, TargetLocationID: homeID,
			RequiredDuration: 1200, RequiredEvidence: EvArtifactCreated, Dependencies: expIDs, CreatedAt: now,
		}
		m2.ChildGoalIDs = []string{tSum.ID}
		milestones = append(milestones, m1, m2)
		tasks = append(tasks, tSum)

	default: // tpl_learning
		m1 := &Goal{
			ID: nextID("ms"), OwnerAgentID: agID, ParentGoalID: projectID, TemplateID: tpl.ID,
			GoalType: SemanticsDevelopment, GoalLevel: LevelMilestone, Category: tpl.Category,
			Title: "资料阅读与笔记", Source: SourceInitialProfile, Status: GoalActive,
			BaseImportance: 0.75, CurrentPriority: 0.75, Commitment: 0.75, RequiredCount: 2, CreatedAt: now, ActivatedAt: now,
		}
		tRead := &Task{
			ID: nextID("tsk"), OwnerAgentID: agID, LifeGoalID: lifeGoalID, ProjectID: projectID, MilestoneID: m1.ID,
			TaskType: "read_material", Title: "阅读学习资料", Status: TaskAvailable,
			ActionType: behavior.ActionRead, TargetLocationID: "library",
			RequiredDuration: 1800, RequiredEvidence: EvReadingSessionCompleted, CreatedAt: now,
		}
		tNote := &Task{
			ID: nextID("tsk"), OwnerAgentID: agID, LifeGoalID: lifeGoalID, ProjectID: projectID, MilestoneID: m1.ID,
			TaskType: "record_observation", Title: "整理学习笔记", Status: TaskPending,
			ActionType: behavior.ActionRecordObservation, TargetLocationID: homeID,
			RequiredDuration: 1500, RequiredEvidence: EvObservationCompleted, Dependencies: []string{tRead.ID}, CreatedAt: now,
		}
		m1.ChildGoalIDs = []string{tRead.ID, tNote.ID}

		m2 := &Goal{
			ID: nextID("ms"), OwnerAgentID: agID, ParentGoalID: projectID, TemplateID: tpl.ID,
			GoalType: SemanticsDevelopment, GoalLevel: LevelMilestone, Category: tpl.Category,
			Title: "实践练习与复盘", Source: SourceInitialProfile, Status: GoalAccepted,
			BaseImportance: 0.80, CurrentPriority: 0.78, Commitment: 0.80, RequiredCount: 2, CreatedAt: now,
		}
		tPrac := &Task{
			ID: nextID("tsk"), OwnerAgentID: agID, LifeGoalID: lifeGoalID, ProjectID: projectID, MilestoneID: m2.ID,
			TaskType: "practice_activity", Title: "开展主题实践", Status: TaskPending,
			ActionType: behavior.ActionPracticeActivity, TargetLocationID: pickLoc(0, true),
			RequiredDuration: 1800, RequiredEvidence: EvProductiveTimeRecorded, Dependencies: []string{tNote.ID}, CreatedAt: now,
		}
		tRev := &Task{
			ID: nextID("tsk"), OwnerAgentID: agID, LifeGoalID: lifeGoalID, ProjectID: projectID, MilestoneID: m2.ID,
			TaskType: "review_project", Title: "复盘学习成果", Status: TaskPending,
			ActionType: behavior.ActionReviewProject, TargetLocationID: homeID,
			RequiredDuration: 1200, RequiredEvidence: EvProjectReviewed, Dependencies: []string{tPrac.ID}, CreatedAt: now,
		}
		m2.ChildGoalIDs = []string{tPrac.ID, tRev.ID}
		milestones = append(milestones, m1, m2)
		tasks = append(tasks, tRead, tNote, tPrac, tRev)
	}

	return milestones, tasks
}

func GoalPendingOrAccepted() GoalStatus {
	return GoalAccepted
}
