package experience

import (
	"fmt"
	"math"
	"sort"
	"sync"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/drives"
)

type AgentDevState struct {
	AgentID       string                           `json:"agent_id"`
	Preferences   *PreferenceRepresentation        `json:"preferences"`
	Experiences   []*ExperienceRecord              `json:"experiences"`
	DelayedQueue  []*DelayedEvalTask               `json:"delayed_queue,omitempty"`
	Habits        map[string]*HabitRecord          `json:"habits,omitempty"`
	Hedonic       HedonicState                     `json:"hedonic"`
	Nostalgia     []NostalgiaRecord                `json:"nostalgia,omitempty"`
	Discoveries   []SelfKnowledgeRevisionCandidate `json:"discoveries,omitempty"`
	Milestones    []LifeMilestone                  `json:"milestones,omitempty"`
	Narrative     []string                         `json:"narrative,omitempty"`
	ExpectedMap   map[string]float64               `json:"expected_map,omitempty"` // behavior/target -> learned expected pleasure
	LastUpdatedAt int64                            `json:"last_updated_at"`
}

type Manager struct {
	mu     sync.RWMutex
	cfg    config.ExperienceConfig
	states map[string]*AgentDevState
	seq    int64
}

func NewManager(cfg config.ExperienceConfig) *Manager {
	return &Manager{
		cfg:    cfg,
		states: make(map[string]*AgentDevState, 16),
	}
}

func (m *Manager) InitAgent(agentID string, basePrefs *drives.AttractionPreferenceProfile) *AgentDevState {
	m.mu.Lock()
	defer m.mu.Unlock()
	if st, ok := m.states[agentID]; ok {
		return st
	}
	st := &AgentDevState{
		AgentID:     agentID,
		Preferences: NewPreferenceRepresentation(basePrefs),
		Habits:      make(map[string]*HabitRecord),
		Hedonic:     HedonicState{StimulusAdaptation: make(map[string]float64), RewardBaseline: 0.50},
		ExpectedMap: make(map[string]float64),
	}
	m.states[agentID] = st
	return st
}

func (m *Manager) GetState(agentID string) (*AgentDevState, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	st, ok := m.states[agentID]
	return st, ok
}

func (m *Manager) AllStates() []*AgentDevState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ids := make([]string, 0, len(m.states))
	for id := range m.states {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]*AgentDevState, 0, len(ids))
	for _, id := range ids {
		out = append(out, m.states[id])
	}
	return out
}

func (m *Manager) RestoreStates(list []*AgentDevState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.states = make(map[string]*AgentDevState, len(list))
	for _, st := range list {
		if st.Habits == nil {
			st.Habits = make(map[string]*HabitRecord)
		}
		if st.Hedonic.StimulusAdaptation == nil {
			st.Hedonic.StimulusAdaptation = make(map[string]float64)
		}
		if st.ExpectedMap == nil {
			st.ExpectedMap = make(map[string]float64)
		}
		m.states[st.AgentID] = st
	}
}

// RecordExperience processes a completed event/interaction:
// Prediction Error -> Hedonic Adaptation -> Habit Update -> Experience Preference Learning -> Delayed Eval Scheduling -> Milestones.
func (m *Manager) RecordExperience(
	agentID, agentName string,
	age int,
	eventID, expType, contextStr string,
	targetIDs []string,
	perceivedFeats map[string]float64,
	wanting, liking, satisfaction, meaning, wellbeing, emotionalCost float64,
	moodBias, novelty, selfAwareness, cogFlex, defensive, selfAccept float64,
	now int64,
) *ExperienceRecord {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.cfg.Experience.EnableExperienceLearning {
		return nil
	}
	st, ok := m.states[agentID]
	if !ok {
		return nil
	}

	// Deduplicate by SourceEventID
	for _, ex := range st.Experiences {
		if ex.SourceEventID == eventID && eventID != "" {
			return ex
		}
	}

	// Hedonic adaptation reduces extra liking on repeated identical stimuli without reducing satisfaction/wellbeing
	stimKey := expType
	if len(targetIDs) > 0 {
		stimKey += "|" + targetIDs[0]
	}
	adaptedLiking := liking
	if m.cfg.Experience.EnableHedonicAdaptation {
		adapt := st.Hedonic.StimulusAdaptation[stimKey]
		adaptedLiking = drives.Clamp01(st.Hedonic.RewardBaseline + (liking-st.Hedonic.RewardBaseline)*(1.0-0.55*adapt))
		rate := m.cfg.Experience.Learning.HedonicAdaptationRate
		if rate <= 0 {
			rate = 0.12
		}
		st.Hedonic.StimulusAdaptation[stimKey] = drives.Clamp01(adapt + (1.0-adapt)*rate)
	}

	expPleas := 0.55
	if v, ok := st.ExpectedMap[stimKey]; ok {
		expPleas = v
	}
	pred := OutcomePrediction{
		ExpectedPleasure:     expPleas,
		ExpectedSatisfaction: 0.55,
		ExpectedLongTerm:     0.55,
		Confidence:           0.55,
	}
	imm := RewardEvaluation{
		Wanting:          drives.Clamp01(wanting),
		AnticipatedPleas: expPleas,
		Liking:           drives.Clamp01(adaptedLiking),
		Satisfaction:     drives.Clamp01(satisfaction),
		Meaning:          drives.Clamp01(meaning),
		WellBeing:        drives.Clamp01(wellbeing),
		EmotionalCost:    drives.Clamp01(emotionalCost),
	}
	rpe := ComputePredictionError(pred, imm)

	// Update expected reward with bounded LR
	if m.cfg.Experience.EnableRewardPrediction {
		lr := m.cfg.Experience.Learning.DefaultLearningRate
		if lr <= 0 {
			lr = 0.04
		}
		st.ExpectedMap[stimKey] = drives.Clamp01(expPleas + lr*rpe.PleasureError)
	}

	m.seq++
	expID := fmt.Sprintf("exp_%08d", m.seq)
	expSum := ExperiencingSummary{
		AverageExperience: adaptedLiking,
		PeakExperience:    math.Min(1.0, adaptedLiking+0.12),
		EndExperience:     adaptedLiking,
	}
	remEval := ComputeRememberedEvaluation(expSum, moodBias, m.cfg.Experience.EnablePeakEndRule)
	imp := drives.Clamp01(0.4*math.Abs(rpe.PleasureError) + 0.35*meaning + 0.25*emotionalCost)

	rec := &ExperienceRecord{
		ExperienceID:      expID,
		SourceEventID:     eventID,
		AgentID:           agentID,
		TargetIDs:         targetIDs,
		ExperienceType:    expType,
		ContextSnapshot:   contextStr,
		PerceivedFeatures: perceivedFeats,
		Prediction:        pred,
		ImmediateEval:     imm,
		PredError:         rpe,
		CreditAssign:      AssignCredit(len(targetIDs) > 0, novelty, 0.3, 0.3),
		Experiencing:      expSum,
		RememberedEval:    remEval,
		Importance:        imp,
		Confidence:        0.65,
		CreatedAt:         now,
		LastEvaluatedAt:   now,
	}

	// Update ExperiencedPreference (bounded & credit-weighted)
	UpdateExperiencedPreferences(st.Preferences, rec, m.cfg)

	// Habit Learning
	if m.cfg.Experience.EnableHabitLearning {
		hKey := contextStr + "|" + expType
		hab, exists := st.Habits[hKey]
		if !exists {
			hab = &HabitRecord{Key: hKey, Cue: contextStr, Context: contextStr, Behavior: expType, Flexibility: 0.6}
			st.Habits[hKey] = hab
		}
		hRate := m.cfg.Experience.Learning.HabitFormationRate
		if hRate <= 0 {
			hRate = 0.08
		}
		hab.RepetitionCount++
		hab.ExpectedReward = expPleas
		hab.ActualReward = adaptedLiking
		if adaptedLiking >= 0.45 {
			hab.HabitStrength = drives.Clamp01(hab.HabitStrength + hRate*(1.0-hab.HabitStrength))
		} else {
			hab.HabitStrength = drives.Clamp01(hab.HabitStrength * 0.94)
		}
		hab.LastPerformedAt = now
	}

	// Schedule delayed evaluations (1d, 7d, 30d)
	for _, d := range m.cfg.Experience.DelayedEvaluationDays {
		st.DelayedQueue = append(st.DelayedQueue, &DelayedEvalTask{
			ExperienceID: expID,
			DueTime:      now + int64(d)*86400,
			HorizonDays:  d,
		})
	}

	// Bounded experience history
	maxHist := m.cfg.Experience.MaxExperienceHistory
	if maxHist <= 0 {
		maxHist = 120
	}
	st.Experiences = append(st.Experiences, rec)
	if len(st.Experiences) > maxHist {
		st.Experiences = st.Experiences[len(st.Experiences)-maxHist:]
	}

	// Periodic Self-Discovery & Milestones
	cands := EvaluateSelfDiscovery(st.Preferences, selfAwareness, cogFlex, defensive, selfAccept, m.cfg, now)
	if len(cands) > 0 {
		st.Discoveries = append(st.Discoveries, cands...)
		if len(st.Discoveries) > 30 {
			st.Discoveries = st.Discoveries[len(st.Discoveries)-30:]
		}
	}
	if m.cfg.Experience.EnableAutobiographicalMemory && imp >= 0.42 {
		ms := LifeMilestone{
			MilestoneID:     fmt.Sprintf("ms_%08d", m.seq),
			SourceExpIDs:    []string{expID},
			Category:        expType,
			OccurredAt:      now,
			AgeAtEvent:      age,
			Importance:      imp,
			OriginalMeaning: fmt.Sprintf("经历「%s」（满足 %.0f%%）", expType, satisfaction*100),
			CurrentMeaning:  fmt.Sprintf("经历「%s」（满足 %.0f%%，意义 %.0f%%）", expType, satisfaction*100, meaning*100),
			AssociatedIDs:   targetIDs,
		}
		st.Milestones = append(st.Milestones, ms)
		if len(st.Milestones) > 40 {
			st.Milestones = st.Milestones[len(st.Milestones)-40:]
		}
		if m.cfg.Experience.EnablePersonalNarrative {
			st.Narrative = append(st.Narrative, FormatNarrativeLine(agentName, ms))
			if len(st.Narrative) > 20 {
				st.Narrative = st.Narrative[len(st.Narrative)-20:]
			}
		}
	}

	st.LastUpdatedAt = now
	return rec
}

// ReappraiseExperience adds a new subjective interpretation version WITHOUT overwriting the original record.
func (m *Manager) ReappraiseExperience(agentID, expID, newInterp, reason string, newEval, conf float64, now int64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	st, ok := m.states[agentID]
	if !ok || !m.cfg.Experience.EnableMemoryReappraisal {
		return false
	}
	for _, rec := range st.Experiences {
		if rec.ExperienceID == expID {
			ver := len(rec.Reappraisals) + 1
			rec.Reappraisals = append(rec.Reappraisals, MemoryReappraisal{
				Version:        ver,
				Evaluation:     drives.Clamp01(newEval),
				Interpretation: newInterp,
				RevisionReason: reason,
				RevisedAt:      now,
				Confidence:     drives.Clamp01(conf),
			})
			rec.RememberedEval = drives.Clamp01(0.5*rec.RememberedEval + 0.5*newEval)
			rec.LastEvaluatedAt = now
			return true
		}
	}
	return false
}

// StepDelayedAndDecay executes due delayed evaluations (without double-counting immediate reward) and decays habits/hedonic adaptation.
func (m *Manager) StepDelayedAndDecay(simSeconds float64, now int64) {
	days := simSeconds / 86400.0
	if days <= 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	hDecay := m.cfg.Experience.Learning.HabitDecayPerDay
	if hDecay <= 0 {
		hDecay = 0.03
	}
	for _, st := range m.states {
		for _, hab := range st.Habits {
			if now-hab.LastPerformedAt > 86400 {
				hab.HabitStrength = math.Max(0, hab.HabitStrength-hDecay*days)
			}
		}
		for k, v := range st.Hedonic.StimulusAdaptation {
			st.Hedonic.StimulusAdaptation[k] = math.Max(0, v-0.05*days)
		}
		// Process due delayed evaluations
		kept := st.DelayedQueue[:0]
		for _, task := range st.DelayedQueue {
			if now >= task.DueTime && !task.Completed {
				task.Completed = true
				for _, rec := range st.Experiences {
					if rec.ExperienceID == task.ExperienceID {
						rec.LastEvaluatedAt = now
						break
					}
				}
			} else if !task.Completed {
				kept = append(kept, task)
			}
		}
		st.DelayedQueue = kept
	}
}

func (m *Manager) HabitBonusForBehavior(agentID, contextStr, actionType string) float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	st, ok := m.states[agentID]
	if !ok || !m.cfg.Experience.EnableHabitLearning {
		return 0
	}
	if hab, ok := st.Habits[contextStr+"|"+actionType]; ok {
		return math.Min(0.14, hab.HabitStrength*0.14)
	}
	return 0
}
