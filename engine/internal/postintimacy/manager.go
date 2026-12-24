package postintimacy

import (
	"container/heap"
	"fmt"
	"math"
	"sort"
	"sync"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/intimacy"
)

type ScheduledEvalTask struct {
	TaskID       string `json:"task_id"`
	ExperienceID string `json:"experience_id"`
	AgentID      string `json:"agent_id"`
	Stage        string `json:"stage"`
	DueAt        int64  `json:"due_at"`
}

type taskHeap []ScheduledEvalTask

func (h taskHeap) Len() int           { return len(h) }
func (h taskHeap) Less(i, j int) bool { return h[i].DueAt < h[j].DueAt }
func (h taskHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *taskHeap) Push(x any)        { *h = append(*h, x.(ScheduledEvalTask)) }
func (h *taskHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	*h = old[:n-1]
	return item
}

type PostIntimacyStats struct {
	RegisteredExperiences int64 `json:"registered_experiences"`
	ScheduledTasks        int   `json:"scheduled_tasks"`
	EvaluationsExecuted   int64 `json:"evaluations_executed"`
	ReappraisalsCount     int64 `json:"reappraisals_count"`
	ConsolidatedMemories  int   `json:"consolidated_memories"`
	DysphoriaOccurrences  int64 `json:"dysphoria_occurrences"`
	RegretOccurrences     int64 `json:"regret_occurrences"`
}

type PersistedState struct {
	States []*PostIntimacyState `json:"states,omitempty"`
	Tasks  []ScheduledEvalTask  `json:"tasks,omitempty"`
	Stats  PostIntimacyStats    `json:"stats"`
}

type Manager struct {
	mu       sync.RWMutex
	cfg      config.PostIntimacyConfig
	states   map[string]*PostIntimacyState // expID|agentID -> state
	queue    taskHeap
	seenTask map[string]struct{}
	stats    PostIntimacyStats
}

func NewManager(cfg config.PostIntimacyConfig) *Manager {
	if len(cfg.DelayedEvaluationHours) == 0 {
		cfg.DelayedEvaluationHours = []float64{0.25, 1, 6, 24, 72, 168, 720, 2160}
	}
	if cfg.Aftereffects.MaxHistoryPerState <= 0 {
		cfg.Aftereffects.MaxHistoryPerState = 16
	}
	m := &Manager{
		cfg:      cfg,
		states:   make(map[string]*PostIntimacyState),
		seenTask: make(map[string]struct{}),
	}
	heap.Init(&m.queue)
	return m
}

func stageLabelForHours(h float64) string {
	switch {
	case h < 1:
		return "15m"
	case h < 6:
		return "1h"
	case h < 24:
		return "6h"
	case h < 72:
		return "1d"
	case h < 168:
		return "3d"
	case h < 720:
		return "7d"
	case h < 2160:
		return "30d"
	default:
		return "90d"
	}
}

// RegisterCompletedExperience creates a PostIntimacyState for one participant and schedules
// multi-timescale delayed evaluations. Idempotent by (expID, agentID).
func (m *Manager) RegisterCompletedExperience(
	expID, agentID, targetID string,
	prof intimacy.IntimacyPsychologyProfile,
	imSt *intimacy.TargetIntimacyState,
	immediatePleasure float64,
	now int64,
) *PostIntimacyState {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := StateKey(expID, agentID)
	if existing, ok := m.states[k]; ok {
		return existing
	}

	st := BuildInitialStateAndCurves(expID, agentID, targetID, prof, imSt, immediatePleasure, now, m.cfg)
	m.states[k] = st
	m.stats.RegisteredExperiences++
	if st.ImmediateEvaluation.Sadness > 0.25 {
		m.stats.DysphoriaOccurrences++
	}
	if st.ImmediateEvaluation.Regret > 0.25 {
		m.stats.RegretOccurrences++
	}

	if m.cfg.Modules.DelayedEmotionalEvaluation || !m.cfg.Enabled {
		for _, hrs := range m.cfg.DelayedEvaluationHours {
			stage := stageLabelForHours(hrs)
			tid := fmt.Sprintf("%s|%s|%s", expID, agentID, stage)
			if _, dup := m.seenTask[tid]; dup {
				continue
			}
			m.seenTask[tid] = struct{}{}
			heap.Push(&m.queue, ScheduledEvalTask{
				TaskID:       tid,
				ExperienceID: expID,
				AgentID:      agentID,
				Stage:        stage,
				DueAt:        now + int64(math.Round(hrs*3600.0)),
			})
		}
		m.stats.ScheduledTasks = m.queue.Len()
	}
	return st
}

// RecordSubsequentInteraction separates post-experience contact/response from the original experience.
// Unavailable targets do NOT trigger malice/betrayal attribution.
func (m *Manager) RecordSubsequentInteraction(
	expID, agentID string,
	responded bool,
	responseQuality float64, // [-1, 1]
	targetWasUnavailable bool,
	now int64,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st, ok := m.states[StateKey(expID, agentID)]
	if !ok {
		return
	}
	st.Expectation.SubsequentResponded = responded
	st.Expectation.TargetWasUnavailable = targetWasUnavailable

	if responded {
		st.Expectation.ObservedContact = Clamp01(0.5 + 0.5*responseQuality)
		st.Expectation.PredictionError = st.Expectation.ObservedContact - st.Expectation.ExpectedContact
		if responseQuality >= 0 {
			st.Expectation.Status = ExpStatusMet
			st.CurrentEvaluation.EmotionalSafety = Clamp01(st.CurrentEvaluation.EmotionalSafety + 0.12*responseQuality)
			st.CurrentEvaluation.DesireForReassurance = Clamp01(st.CurrentEvaluation.DesireForReassurance - 0.15*responseQuality)
			st.CurrentEvaluation.RelationshipUncertainty = Clamp01(st.CurrentEvaluation.RelationshipUncertainty - 0.12*responseQuality)
		} else {
			st.Expectation.Status = ExpStatusUnmet
			st.CurrentEvaluation.Sadness = Clamp01(st.CurrentEvaluation.Sadness + 0.15*(-responseQuality))
			st.CurrentEvaluation.DesireForDistance = Clamp01(st.CurrentEvaluation.DesireForDistance + 0.12*(-responseQuality))
		}
	} else if targetWasUnavailable {
		st.Expectation.ObservedContact = 0
		st.Expectation.Status = ExpStatusInfoUnavailable
	} else {
		st.Expectation.ObservedContact = 0
		st.Expectation.PredictionError = -st.Expectation.ExpectedContact
		st.Expectation.Status = ExpStatusUnmet
		st.CurrentEvaluation.DesireForReassurance = Clamp01(st.CurrentEvaluation.DesireForReassurance + 0.12)
		st.CurrentEvaluation.RelationshipUncertainty = Clamp01(st.CurrentEvaluation.RelationshipUncertainty + 0.10)
	}
	st.LastEvaluatedAt = now
}

// StepDueEvaluations pops ONLY tasks with DueAt <= now from the min-heap and updates states incrementally.
func (m *Manager) StepDueEvaluations(now int64) int {
	m.mu.Lock()
	defer m.mu.Unlock()
	processed := 0
	for m.queue.Len() > 0 && m.queue[0].DueAt <= now {
		task := heap.Pop(&m.queue).(ScheduledEvalTask)
		st, ok := m.states[StateKey(task.ExperienceID, task.AgentID)]
		if !ok {
			continue
		}
		m.applyStageEvaluationLocked(st, task.Stage, task.DueAt)
		processed++
		m.stats.EvaluationsExecuted++
	}
	m.stats.ScheduledTasks = m.queue.Len()
	return processed
}

func (m *Manager) applyStageEvaluationLocked(st *PostIntimacyState, stage string, evalTime int64) {
	// Step analytical curves using delta contributions (idempotent across step sizes)
	deltas := make(map[string]float64, len(st.Aftereffects))
	for i := range st.Aftereffects {
		d := st.Aftereffects[i].StepDelta(evalTime)
		deltas[st.Aftereffects[i].EffectType] = d
	}

	cur := st.CurrentEvaluation
	st.CurrentVersion++
	cur.Stage = stage
	cur.Version = st.CurrentVersion
	cur.EvaluatedAt = evalTime

	cur.EmotionalWarmth = Clamp01(cur.EmotionalWarmth + deltas["Warmth"])
	cur.TemporaryAttachmentAct = Clamp01(cur.TemporaryAttachmentAct + deltas["Attachment"])
	cur.DesireForDistance = Clamp01(cur.DesireForDistance + deltas["Distance"])
	cur.Sadness = Clamp01(cur.Sadness + deltas["Dysphoria"]*0.6)
	cur.Emptiness = Clamp01(cur.Emptiness + deltas["Dysphoria"]*0.5)
	cur.Nostalgia = Clamp01(cur.Nostalgia + deltas["Nostalgia"])

	// Long-term consolidation on 30d / 90d stages
	if stage == "30d" || stage == "90d" {
		if st.ConsolidationStatus != "Consolidated" {
			st.ConsolidationStatus = "Consolidated"
			m.stats.ConsolidatedMemories++
		}
	} else if st.ConsolidationStatus == "ShortTerm" {
		st.ConsolidationStatus = "Consolidating"
	}

	st.CurrentEvaluation = cur
	st.EvaluationStage = stage
	st.LastEvaluatedAt = evalTime
	st.EvaluationHistory = append(st.EvaluationHistory, cur)
	if len(st.EvaluationHistory) > m.cfg.Aftereffects.MaxHistoryPerState {
		st.EvaluationHistory = st.EvaluationHistory[len(st.EvaluationHistory)-m.cfg.Aftereffects.MaxHistoryPerState:]
	}
}

// ReappraiseExperience updates CurrentInterpretation & retrospective meaning
// WITHOUT ever overwriting ImmediateEvaluation or historical facts.
func (m *Manager) ReappraiseExperience(expID, agentID, newInterpretation string, newRegret, newNostalgia float64, now int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	st, ok := m.states[StateKey(expID, agentID)]
	if !ok {
		return fmt.Errorf("post-intimacy state %s|%s not found", expID, agentID)
	}
	st.CurrentVersion++
	st.CurrentInterpretation = newInterpretation
	st.CurrentEvaluation.Regret = Clamp01(newRegret)
	st.CurrentEvaluation.Nostalgia = Clamp01(newNostalgia)
	st.CurrentEvaluation.RelationshipMeaning = newInterpretation
	st.CurrentEvaluation.Version = st.CurrentVersion
	st.CurrentEvaluation.EvaluatedAt = now
	st.LastEvaluatedAt = now
	m.stats.ReappraisalsCount++
	return nil
}

func (m *Manager) GetState(expID, agentID string) (*PostIntimacyState, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	st, ok := m.states[StateKey(expID, agentID)]
	return st, ok
}

func (m *Manager) ForAgent(agentID string) []*PostIntimacyState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*PostIntimacyState
	for _, st := range m.states {
		if st.AgentID == agentID {
			out = append(out, st)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].OccurredAt < out[j].OccurredAt })
	return out
}

func (m *Manager) Stats() PostIntimacyStats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.stats
}

func (m *Manager) SnapshotState() PersistedState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ps := PersistedState{
		Tasks: append([]ScheduledEvalTask(nil), m.queue...),
		Stats: m.stats,
	}
	for _, st := range m.states {
		ps.States = append(ps.States, st)
	}
	sort.Slice(ps.States, func(i, j int) bool {
		return StateKey(ps.States[i].ExperienceID, ps.States[i].AgentID) < StateKey(ps.States[j].ExperienceID, ps.States[j].AgentID)
	})
	return ps
}

func (m *Manager) RestoreState(ps PersistedState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.states = make(map[string]*PostIntimacyState, len(ps.States))
	m.seenTask = make(map[string]struct{}, len(ps.Tasks))
	m.queue = make(taskHeap, 0, len(ps.Tasks))
	m.stats = ps.Stats
	for _, st := range ps.States {
		m.states[StateKey(st.ExperienceID, st.AgentID)] = st
	}
	for _, tk := range ps.Tasks {
		m.seenTask[tk.TaskID] = struct{}{}
		m.queue = append(m.queue, tk)
	}
	heap.Init(&m.queue)
	m.stats.ScheduledTasks = m.queue.Len()
}
