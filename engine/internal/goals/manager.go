package goals

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"

	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/personality"
)

// SnapshotPayload is persisted in SQLite WorldSnapshot.GoalsJSON.
type SnapshotPayload struct {
	Goals           map[string]*Goal            `json:"goals,omitempty"`
	Tasks           map[string]*Task            `json:"tasks,omitempty"`
	Evidence        map[string]*GoalEvidence    `json:"evidence,omitempty"`
	Artifacts       map[string]*Artifact        `json:"artifacts,omitempty"`
	History         map[string][]GoalHistoryEntry `json:"history,omitempty"`
	Traces          []GoalTraceRecord           `json:"traces,omitempty"`
	DiscoveredLocs  map[string]map[string]bool  `json:"discovered_locs,omitempty"`
	BlockedLocs     map[string]map[string]int64 `json:"blocked_locs,omitempty"`
	Stats           map[string]*AgentGoalStats  `json:"stats,omitempty"`
	Seq             int64                       `json:"seq"`
}

// AgentGoalView provides an observer-safe summary for HTTP/Godot inspection.
type AgentGoalView struct {
	AgentID    string             `json:"agent_id"`
	LifeGoals  []*Goal            `json:"life_goals"`
	Projects   []*Goal            `json:"projects"`
	Milestones []*Goal            `json:"milestones"`
	Tasks      []*Task            `json:"tasks"`
	Artifacts  []*Artifact        `json:"artifacts"`
	History    []GoalHistoryEntry `json:"history"`
	Traces     []GoalTraceRecord  `json:"traces"`
	Stats      AgentGoalStats     `json:"stats"`
}

// Manager owns the authoritative Goal Hierarchy, Tasks, Evidence, and Artifacts.
type Manager struct {
	mu             sync.RWMutex
	cfg            config.GoalsConfig
	goals          map[string]*Goal
	tasks          map[string]*Task
	evidence       map[string]*GoalEvidence
	artifacts      map[string]*Artifact
	history        map[string][]GoalHistoryEntry
	traces         []GoalTraceRecord
	discoveredLocs map[string]map[string]bool  // agentID -> locID -> discovered
	blockedLocs    map[string]map[string]int64 // agentID -> locID -> blockedUntil
	stats          map[string]*AgentGoalStats
	seq            int64
}

// NewManager creates a new Goal & Artifact Manager.
func NewManager(cfg config.GoalsConfig) *Manager {
	return &Manager{
		cfg:            cfg,
		goals:          make(map[string]*Goal),
		tasks:          make(map[string]*Task),
		evidence:       make(map[string]*GoalEvidence),
		artifacts:      make(map[string]*Artifact),
		history:        make(map[string][]GoalHistoryEntry),
		discoveredLocs: make(map[string]map[string]bool),
		blockedLocs:    make(map[string]map[string]int64),
		stats:          make(map[string]*AgentGoalStats),
	}
}

func (m *Manager) nextIDLocked(prefix string) string {
	m.seq++
	return fmt.Sprintf("%s_%06d", prefix, m.seq)
}

func (m *Manager) ensureAgentStatsLocked(agID string) *AgentGoalStats {
	if s, ok := m.stats[agID]; ok {
		return s
	}
	s := &AgentGoalStats{AgentID: agID}
	m.stats[agID] = s
	return s
}

func (m *Manager) appendHistoryLocked(agID, goalID, ev, detail string, now int64) {
	list := m.history[agID]
	list = append(list, GoalHistoryEntry{
		WorldTime: now,
		GoalID:    goalID,
		Event:     ev,
		Detail:    detail,
	})
	if len(list) > 80 {
		list = list[len(list)-80:]
	}
	m.history[agID] = list
}

// InitAgent initializes Level 0 Values, Level 1 LifeGoal, Level 2 Project, Level 3 Milestones, and Level 4 Tasks.
func (m *Manager) InitAgent(
	agID, occupation string,
	likes []string,
	p personality.Traits,
	homeID, workplaceID string,
	availableLocations []string,
	legacyGoalText string,
	now int64,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.ensureAgentStatsLocked(agID)
	if m.discoveredLocs[agID] == nil {
		m.discoveredLocs[agID] = make(map[string]bool)
	}
	if m.blockedLocs[agID] == nil {
		m.blockedLocs[agID] = make(map[string]int64)
	}

	// Avoid duplicate initialization if agent already has goals
	for _, g := range m.goals {
		if g.OwnerAgentID == agID && g.GoalLevel == LevelLifeGoal {
			return
		}
	}

	// Level 0: Values derived from existing personality & interests (no duplicated traits)
	valGoal := &Goal{
		ID: m.nextIDLocked("val"), OwnerAgentID: agID,
		GoalType: SemanticsMaintenance, GoalLevel: LevelValue, Category: "maintain_independence",
		Title: "自主与胜任价值", Description: "基于人格与兴趣的核心价值取向",
		Source: SourceInitialProfile, Status: GoalActive,
		BaseImportance: clamp01(0.4 + 0.3*p.Independence + 0.3*p.Ambition),
		CurrentPriority: 0.6, Commitment: 0.7, CreatedAt: now, ActivatedAt: now,
	}
	m.goals[valGoal.ID] = valGoal

	tpl := SelectTemplateForAgent(m.cfg.Templates, occupation, likes, p)

	// Level 1: Life Goal
	lg := &Goal{
		ID: m.nextIDLocked("lg"), OwnerAgentID: agID, ParentGoalID: valGoal.ID, TemplateID: tpl.ID,
		GoalType: GoalSemantics(tpl.Semantics), GoalLevel: LevelLifeGoal, Category: tpl.Category,
		Title: fmt.Sprintf("长期目标：%s", tpl.Title), Description: tpl.Description,
		Source: SourceInitialProfile, Status: GoalActive,
		BaseImportance: clamp01(0.55 + 0.25*p.Ambition + 0.20*p.Openness),
		CurrentPriority: clamp01(0.60 + 0.20*p.Conscientiousness),
		PersonalMeaning: clamp01(0.60 + 0.25*p.Curiosity),
		Commitment:      clamp01(0.55 + 0.30*p.Conscientiousness),
		ExpectedDifficulty: 0.50, ExpectedSuccessProbability: clamp01(0.55 + 0.25*p.SelfEsteem),
		CreatedAt: now, ActivatedAt: now,
	}
	m.goals[lg.ID] = lg
	valGoal.ChildGoalIDs = append(valGoal.ChildGoalIDs, lg.ID)
	m.appendHistoryLocked(agID, lg.ID, "created", lg.Title, now)

	// Level 2: Project
	proj := m.createProjectLocked(tpl, agID, lg.ID, homeID, workplaceID, availableLocations, now)
	lg.ChildGoalIDs = append(lg.ChildGoalIDs, proj.ID)

	// Optional legacy plain-text preservation if unmapped
	if legacyGoalText != "" && !strings.Contains(legacyGoalText, tpl.Title) {
		leg := &Goal{
			ID: m.nextIDLocked("leg"), OwnerAgentID: agID, ParentGoalID: lg.ID,
			GoalType: SemanticsAchievement, GoalLevel: LevelProject, Category: "legacy",
			Title: legacyGoalText, Description: "旧存档保留的未绑定模板目标",
			Source: SourceLegacyMigration, Status: GoalSuspended,
			UnmappedLegacy: true, SuspensionReason: "unmapped_legacy_text",
			CreatedAt: now,
		}
		m.goals[leg.ID] = leg
	}
}

func (m *Manager) createProjectLocked(
	tpl config.GoalTemplateConfig,
	agID, lifeGoalID, homeID, workplaceID string,
	availableLocations []string,
	now int64,
) *Goal {
	proj := &Goal{
		ID: m.nextIDLocked("prj"), OwnerAgentID: agID, ParentGoalID: lifeGoalID, TemplateID: tpl.ID,
		GoalType: GoalSemantics(tpl.Semantics), GoalLevel: LevelProject, Category: tpl.Category,
		Title: tpl.Title, Description: tpl.Description,
		Source: SourceInitialProfile, Status: GoalActive,
		BaseImportance: 0.78, CurrentPriority: 0.78, PersonalMeaning: 0.75, Commitment: 0.75,
		ExpectedDifficulty: 0.50, ExpectedSuccessProbability: 0.70,
		ArtifactType: ArtifactType(tpl.ArtifactType),
		CreatedAt: now, ActivatedAt: now,
	}
	milestones, tasks := BuildMilestonesAndTasks(tpl, agID, lifeGoalID, proj.ID, homeID, workplaceID, availableLocations, m.nextIDLocked, now)
	proj.RequiredCount = len(milestones)
	for _, ms := range milestones {
		m.goals[ms.ID] = ms
		proj.ChildGoalIDs = append(proj.ChildGoalIDs, ms.ID)
	}
	for _, t := range tasks {
		m.tasks[t.ID] = t
	}
	m.goals[proj.ID] = proj
	m.appendHistoryLocked(agID, proj.ID, "accepted", fmt.Sprintf("启动项目：%s", proj.Title), now)
	return proj
}

// CreateCustomProject creates a specific project for an agent (used in controlled tests/experiments).
func (m *Manager) CreateCustomProject(agID, templateID, homeID, workplaceID string, availableLocations []string, now int64) *Goal {
	m.mu.Lock()
	defer m.mu.Unlock()
	var tpl config.GoalTemplateConfig
	found := false
	for _, t := range m.cfg.Templates {
		if t.ID == templateID {
			tpl = t
			found = true
			break
		}
	}
	if !found {
		return nil
	}
	lgID := ""
	for _, g := range m.goals {
		if g.OwnerAgentID == agID && g.GoalLevel == LevelLifeGoal {
			lgID = g.ID
			break
		}
	}
	proj := m.createProjectLocked(tpl, agID, lgID, homeID, workplaceID, availableLocations, now)
	if lg := m.goals[lgID]; lg != nil {
		lg.ChildGoalIDs = append(lg.ChildGoalIDs, proj.ID)
	}
	return proj
}

// CandidateActionsForAgent generates executable GoalActionCandidates with Utility AI scores.
// Deterministic: sorts tasks by ID before selecting up to 3 candidates.
func (m *Manager) CandidateActionsForAgent(
	agID string,
	energy, hunger float64,
	cooldowns map[behavior.ActionType]int64,
	isLocationValid func(locID string) bool,
	now int64,
) []GoalActionCandidate {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if !m.cfg.Enabled {
		return nil
	}

	weight := m.cfg.GoalUtilityWeight
	if weight <= 0 {
		weight = 0.65
	}

	var avail []*Task
	for _, t := range m.tasks {
		if t.OwnerAgentID != agID {
			continue
		}
		if t.Status != TaskAvailable && t.Status != TaskPaused && t.Status != TaskBlocked {
			continue
		}
		if t.Status == TaskBlocked && now < t.BlockedUntil {
			continue
		}
		if !m.dependenciesMetLocked(t) {
			continue
		}
		prj := m.goals[t.ProjectID]
		if prj == nil || (prj.Status != GoalActive && prj.Status != GoalBlocked) {
			continue
		}
		if until, ok := cooldowns[t.ActionType]; ok && now < until {
			continue
		}
		if bUntil, ok := m.blockedLocs[agID][t.TargetLocationID]; ok && now < bUntil {
			continue
		}
		if isLocationValid != nil && !isLocationValid(t.TargetLocationID) {
			continue
		}
		avail = append(avail, t)
	}

	sort.Slice(avail, func(i, j int) bool { return avail[i].ID < avail[j].ID })

	var out []GoalActionCandidate
	for _, t := range avail {
		if len(out) >= 3 {
			break
		}
		prj := m.goals[t.ProjectID]
		if prj == nil {
			continue
		}
		// GoalContribution = GoalImportance * Commitment * ExpectedProgress * SubjectiveSuccessProbability * ContextFit
		contextFit := 1.0
		if energy < 0.28 {
			contextFit *= 0.20
		} else if energy < 0.45 {
			contextFit *= 0.65
		}
		if hunger < 0.25 {
			contextFit *= 0.20
		}
		expectedProgress := 1.0 / math.Max(1.0, float64(prj.RequiredCount))
		if expectedProgress < 0.25 {
			expectedProgress = 0.25
		}
		contrib := (0.45 + weight*prj.BaseImportance*prj.Commitment*(0.5+0.5*expectedProgress)*prj.ExpectedSuccessProbability) * contextFit
		remDur := t.RequiredDuration - t.CompletedDuration
		if remDur < 300 {
			remDur = 300
		}
		out = append(out, GoalActionCandidate{
			TaskID:           t.ID,
			LifeGoalID:       t.LifeGoalID,
			ProjectID:        t.ProjectID,
			MilestoneID:      t.MilestoneID,
			ActionType:       t.ActionType,
			TargetLocationID: t.TargetLocationID,
			DurationSec:      remDur,
			Reason:           fmt.Sprintf("%s：%s", prj.Title, t.Title),
			GoalContribution: contrib,
		})
	}
	return out
}

func (m *Manager) dependenciesMetLocked(t *Task) bool {
	for _, depID := range t.Dependencies {
		dep := m.tasks[depID]
		if dep == nil || dep.Status != TaskCompleted {
			return false
		}
	}
	return true
}

// MarkTaskStarted transitions a task to TaskExecuting when the agent commits to it.
func (m *Manager) MarkTaskStarted(taskID string, now int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	t := m.tasks[taskID]
	if t == nil {
		return
	}
	t.Status = TaskExecuting
	t.AttemptCount++
	t.LastAttemptAt = now
	if st, ok := m.stats[t.OwnerAgentID]; ok {
		st.GoalActionCount++
	}
}

// MarkLocationBlocked records that a location was closed/unavailable and blocks dependent tasks temporarily.
func (m *Manager) MarkLocationBlocked(agID, locID string, reason BlockedReason, now int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	retryAfter := m.cfg.RetryBlockedAfterSeconds
	if retryAfter <= 0 {
		retryAfter = 3600
	}
	if m.blockedLocs[agID] == nil {
		m.blockedLocs[agID] = make(map[string]int64)
	}
	m.blockedLocs[agID][locID] = now + retryAfter
	for _, t := range m.tasks {
		if t.OwnerAgentID == agID && t.TargetLocationID == locID && (t.Status == TaskExecuting || t.Status == TaskAvailable) {
			t.Status = TaskBlocked
			t.BlockedReason = reason
			t.BlockedUntil = now + retryAfter
			if prj := m.goals[t.ProjectID]; prj != nil {
				prj.BlockedReason = reason
				prj.BlockedUntil = now + retryAfter
				m.appendHistoryLocked(agID, prj.ID, "blocked", string(reason), now)
			}
		}
	}
}

// SuspendGoal pauses a goal while preserving all completed progress and artifacts.
func (m *Manager) SuspendGoal(goalID, reason string, now int64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	g := m.goals[goalID]
	if g == nil || g.Status == GoalCompleted || g.Status == GoalArchived {
		return false
	}
	g.Status = GoalSuspended
	g.SuspensionReason = reason
	m.appendHistoryLocked(g.OwnerAgentID, g.ID, "suspended", reason, now)
	return true
}

// ResumeGoal reactivates a suspended goal without resetting progress.
func (m *Manager) ResumeGoal(goalID string, now int64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	g := m.goals[goalID]
	if g == nil || g.Status != GoalSuspended {
		return false
	}
	g.Status = GoalActive
	g.SuspensionReason = ""
	m.appendHistoryLocked(g.OwnerAgentID, g.ID, "resumed", "恢复推进", now)
	return true
}

// CompletionResult describes real updates resulting from an action completion or interruption.
type CompletionResult struct {
	TaskCompleted    bool
	ProjectCompleted bool
	EvidenceID       string
	ArtifactID       string
	RewardDelta      float64
	CompletedTitle   string
}

// OnActionProgressOrComplete records real effective work duration and creates verifiable GoalEvidence + Artifact.
// If interrupted=true, only effectiveDurationSec is added without completing the task prematurely.
func (m *Manager) OnActionProgressOrComplete(
	agID, taskID, actionInstanceID, worldEventID, locationID string,
	effectiveDurationSec int64,
	interrupted bool,
	now int64,
) CompletionResult {
	m.mu.Lock()
	defer m.mu.Unlock()
	var res CompletionResult
	t := m.tasks[taskID]
	if t == nil || t.OwnerAgentID != agID || t.Status == TaskCompleted {
		return res
	}
	st := m.ensureAgentStatsLocked(agID)

	if effectiveDurationSec > 0 {
		t.CompletedDuration += effectiveDurationSec
		st.ProductiveTimeSec += effectiveDurationSec
	}
	if interrupted {
		t.Status = TaskPaused
		st.TaskInterruptionCount++
		return res
	}
	// Require actual effective duration >= 50% of required duration (or >=300s) before completing
	if t.CompletedDuration < t.RequiredDuration/2 && effectiveDurationSec < 300 {
		t.Status = TaskPaused
		return res
	}

	// Evidence deduplication by actionInstanceID
	evID := fmt.Sprintf("ev_%s_%s", t.ID, actionInstanceID)
	if _, dup := m.evidence[evID]; dup {
		st.DuplicateEvidenceCount++
		return res
	}

	// Novelty check for exploration discovery
	if t.RequiredEvidence == EvNewLocationDiscovered {
		if m.discoveredLocs[agID] == nil {
			m.discoveredLocs[agID] = make(map[string]bool)
		}
		if m.discoveredLocs[agID][locationID] {
			// Already discovered! Cannot inflate exploration progress from revisiting same location.
			t.Status = TaskCompleted
			t.CompletedAt = now
			st.TaskCompletionCount++
			m.unlockDependentTasksLocked(agID)
			return res
		}
		m.discoveredLocs[agID][locationID] = true
	}

	// Create/update Artifact on real work
	prj := m.goals[t.ProjectID]
	if prj == nil || prj.Status == GoalCompleted || prj.Status == GoalFailed {
		return res
	}
	art := m.getOrCreateProjectArtifactLocked(prj, now)
	art.WorkSessions++
	art.EffectiveWorkDuration += effectiveDurationSec
	art.UpdatedAt = now
	if t.ActionType == behavior.ActionReviseArtifact {
		art.RevisionCount++
		art.Status = ArtRevised
	} else if art.Status == ArtDraft {
		art.Status = ArtInProgress
	}
	art.QualityScore = clamp01(0.45 + 0.10*float64(art.WorkSessions) + 0.12*float64(art.RevisionCount))

	ev := &GoalEvidence{
		EvidenceID:       evID,
		OwnerAgentID:     agID,
		GoalID:           t.ProjectID,
		TaskID:           t.ID,
		ActionInstanceID: actionInstanceID,
		WorldEventID:     worldEventID,
		EvidenceType:     t.RequiredEvidence,
		CreatedAt:        now,
		LocationID:       locationID,
		Quantity:         1.0,
		Quality:          art.QualityScore,
		ArtifactID:       art.ID,
	}
	m.evidence[evID] = ev
	st.UniqueEvidenceCount++
	art.SourceEvidenceIDs = append(art.SourceEvidenceIDs, evID)

	t.CollectedEvidence = append(t.CollectedEvidence, evID)
	t.Status = TaskCompleted
	t.CompletedAt = now
	t.ArtifactID = art.ID
	st.TaskCompletionCount++
	res.TaskCompleted = true
	res.EvidenceID = evID
	res.ArtifactID = art.ID

	// Update Milestone & Project progress from real completed tasks
	if ms := m.goals[t.MilestoneID]; ms != nil && ms.Status != GoalCompleted {
		ms.EvidenceIDs = append(ms.EvidenceIDs, evID)
		ms.LastProgressAt = now
		doneCnt := 0
		for _, cid := range ms.ChildGoalIDs {
			if ct := m.tasks[cid]; ct != nil && ct.Status == TaskCompleted {
				doneCnt++
			}
		}
		ms.CompletedCount = doneCnt
		if ms.RequiredCount > 0 {
			ms.Progress = clamp01(float64(doneCnt) / float64(ms.RequiredCount))
		}
		if doneCnt >= ms.RequiredCount {
			ms.Status = GoalCompleted
			ms.CompletedAt = now
			ms.CompletionReason = "里程碑全部任务已验证完成"
			m.appendHistoryLocked(agID, ms.ID, "milestone_completed", ms.Title, now)
		}
	}

	// Recompute Project progress from Milestones
	prj.EvidenceIDs = append(prj.EvidenceIDs, evID)
	prj.LastProgressAt = now
	msDone := 0
	for _, msid := range prj.ChildGoalIDs {
		if mg := m.goals[msid]; mg != nil && mg.Status == GoalCompleted {
			msDone++
		}
	}
	prj.CompletedCount = msDone
	if prj.RequiredCount > 0 {
		sumProg := 0.0
		for _, msid := range prj.ChildGoalIDs {
			if mg := m.goals[msid]; mg != nil {
				sumProg += mg.Progress
			}
		}
		prj.Progress = clamp01(sumProg / float64(len(prj.ChildGoalIDs)))
	}

	if msDone >= prj.RequiredCount && !prj.RewardSettled {
		prj.Status = GoalCompleted
		prj.CompletedAt = now
		prj.Progress = 1.0
		prj.CompletionReason = fmt.Sprintf("基于 %d 份实证完成成果 %s", len(prj.EvidenceIDs), art.Title)
		prj.RewardSettled = true
		prj.SubjectiveSatisfaction = clamp01(art.QualityScore)
		art.Status = ArtCompleted
		res.ProjectCompleted = true
		res.CompletedTitle = prj.Title
		res.RewardDelta = 0.25 * art.QualityScore
		m.appendHistoryLocked(agID, prj.ID, "completed", prj.CompletionReason, now)
		if lg := m.goals[prj.ParentGoalID]; lg != nil {
			lg.LastProgressAt = now
			lg.Progress = clamp01(lg.Progress + 0.35)
		}
	} else {
		m.appendHistoryLocked(agID, prj.ID, "progress", fmt.Sprintf("完成任务 %s (%.0f%%)", t.Title, prj.Progress*100), now)
	}

	m.traces = append(m.traces, GoalTraceRecord{
		WorldTime:        now,
		AgentID:          agID,
		LifeGoalID:       t.LifeGoalID,
		ProjectID:        t.ProjectID,
		MilestoneID:      t.MilestoneID,
		TaskID:           t.ID,
		ActionInstanceID: actionInstanceID,
		WorldEventID:     worldEventID,
		EvidenceID:       evID,
		ArtifactID:       art.ID,
		Summary:          fmt.Sprintf("%s -> %s", t.Title, art.Title),
	})
	if len(m.traces) > 500 {
		m.traces = m.traces[len(m.traces)-500:]
	}

	m.unlockDependentTasksLocked(agID)
	return res
}

func (m *Manager) getOrCreateProjectArtifactLocked(prj *Goal, now int64) *Artifact {
	for _, a := range m.artifacts {
		if a.ProjectID == prj.ID {
			return a
		}
	}
	atype := prj.ArtifactType
	if atype == "" {
		atype = ArtProjectDocument
	}
	a := &Artifact{
		ID:           m.nextIDLocked("art"),
		OwnerAgentID: prj.OwnerAgentID,
		ProjectID:    prj.ID,
		ArtifactType: atype,
		Title:        fmt.Sprintf("%s成果", prj.Title),
		Status:       ArtDraft,
		CreatedAt:    now,
		UpdatedAt:    now,
		QualityScore: 0.40,
	}
	m.artifacts[a.ID] = a
	return a
}

func (m *Manager) unlockDependentTasksLocked(agID string) {
	for _, t := range m.tasks {
		if t.OwnerAgentID == agID && t.Status == TaskPending && m.dependenciesMetLocked(t) {
			t.Status = TaskAvailable
			if ms := m.goals[t.MilestoneID]; ms != nil && ms.Status == GoalAccepted {
				ms.Status = GoalActive
			}
		}
	}
}

// ForAgent returns the Godot/HTTP inspection view for one agent.
func (m *Manager) ForAgent(agID string) AgentGoalView {
	m.mu.RLock()
	defer m.mu.RUnlock()
	view := AgentGoalView{
		AgentID: agID,
		History: append([]GoalHistoryEntry(nil), m.history[agID]...),
	}
	if s, ok := m.stats[agID]; ok {
		view.Stats = *s
	} else {
		view.Stats = AgentGoalStats{AgentID: agID}
	}
	for _, g := range m.goals {
		if g.OwnerAgentID != agID {
			continue
		}
		switch g.GoalLevel {
		case LevelLifeGoal:
			view.LifeGoals = append(view.LifeGoals, g)
		case LevelProject:
			view.Projects = append(view.Projects, g)
			if g.Status == GoalActive {
				view.Stats.ActiveGoalCount++
			} else if g.Status == GoalCompleted {
				view.Stats.CompletedGoalCount++
			} else if g.Status == GoalBlocked {
				view.Stats.BlockedGoalCount++
			} else if g.Status == GoalSuspended {
				view.Stats.SuspendedGoalCount++
			}
		case LevelMilestone:
			view.Milestones = append(view.Milestones, g)
		}
	}
	sort.Slice(view.LifeGoals, func(i, j int) bool { return view.LifeGoals[i].ID < view.LifeGoals[j].ID })
	sort.Slice(view.Projects, func(i, j int) bool { return view.Projects[i].ID < view.Projects[j].ID })
	sort.Slice(view.Milestones, func(i, j int) bool { return view.Milestones[i].ID < view.Milestones[j].ID })

	for _, t := range m.tasks {
		if t.OwnerAgentID == agID {
			view.Tasks = append(view.Tasks, t)
		}
	}
	sort.Slice(view.Tasks, func(i, j int) bool { return view.Tasks[i].ID < view.Tasks[j].ID })

	for _, a := range m.artifacts {
		if a.OwnerAgentID == agID {
			view.Artifacts = append(view.Artifacts, a)
			view.Stats.ArtifactCount++
		}
	}
	sort.Slice(view.Artifacts, func(i, j int) bool { return view.Artifacts[i].ID < view.Artifacts[j].ID })

	for _, tr := range m.traces {
		if tr.AgentID == agID {
			view.Traces = append(view.Traces, tr)
		}
	}
	return view
}

// WorldStats aggregates goal statistics across the entire simulation.
func (m *Manager) WorldStats() WorldGoalStats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var ws WorldGoalStats
	for _, g := range m.goals {
		ws.TotalGoals++
		switch g.Status {
		case GoalActive:
			ws.ActiveGoals++
		case GoalCompleted:
			ws.CompletedGoals++
		case GoalBlocked:
			ws.BlockedGoals++
		case GoalSuspended:
			ws.SuspendedGoals++
		}
	}
	for _, t := range m.tasks {
		ws.TotalTasks++
		if t.Status == TaskCompleted {
			ws.CompletedTasks++
		} else if t.Status == TaskBlocked {
			ws.BlockedTasks++
		}
	}
	for _, a := range m.artifacts {
		ws.TotalArtifacts++
		if a.Status == ArtCompleted || a.Status == ArtRevised {
			ws.CompletedArtifacts++
		}
	}
	ws.UniqueEvidenceCount = len(m.evidence)
	for _, s := range m.stats {
		ws.DuplicateEvidenceCount += s.DuplicateEvidenceCount
		ws.InvalidProgressCount += s.InvalidProgressCount
		ws.TotalGoalActions += s.GoalActionCount
	}
	return ws
}

// SnapshotState exports state for SQLite persistence.
func (m *Manager) SnapshotState() SnapshotPayload {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return SnapshotPayload{
		Goals:          m.goals,
		Tasks:          m.tasks,
		Evidence:       m.evidence,
		Artifacts:      m.artifacts,
		History:        m.history,
		Traces:         m.traces,
		DiscoveredLocs: m.discoveredLocs,
		BlockedLocs:    m.blockedLocs,
		Stats:          m.stats,
		Seq:            m.seq,
	}
}

// RestoreState restores state from SQLite persistence without re-settling rewards.
func (m *Manager) RestoreState(p SnapshotPayload) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p.Goals != nil {
		m.goals = p.Goals
	}
	if p.Tasks != nil {
		m.tasks = p.Tasks
	}
	if p.Evidence != nil {
		m.evidence = p.Evidence
	}
	if p.Artifacts != nil {
		m.artifacts = p.Artifacts
	}
	if p.History != nil {
		m.history = p.History
	}
	m.traces = p.Traces
	if p.DiscoveredLocs != nil {
		m.discoveredLocs = p.DiscoveredLocs
	}
	if p.BlockedLocs != nil {
		m.blockedLocs = p.BlockedLocs
	}
	if p.Stats != nil {
		m.stats = p.Stats
	}
	m.seq = p.Seq
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
