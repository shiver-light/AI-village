package longterm

import (
	"fmt"
	"math"
	"sort"
	"sync"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/relcognition"
)

type LongTermStats struct {
	ActiveRelations       int     `json:"active_relations"`
	TotalMaintenanceActs  int64   `json:"total_maintenance_acts"`
	SharedRoutinesCount   int     `json:"shared_routines_count"`
	MilestonesCount       int     `json:"milestones_count"`
	MeanPassion           float64 `json:"mean_passion"`
	MeanCompanionateLove  float64 `json:"mean_companionate_love"`
	MeanSatisfaction      float64 `json:"mean_satisfaction"`
	HighPassionLowSat     int     `json:"high_passion_low_satisfaction"`
	LowPassionHighSat     int     `json:"low_passion_high_satisfaction"`
	PassionRenewals       int64   `json:"passion_renewals"`
}

type PersistedState struct {
	Prefs      map[string]MaintenancePreference `json:"prefs,omitempty"`
	States     []*LongTermRelationState         `json:"states,omitempty"`
	Routines   map[string]*SharedRoutine        `json:"routines,omitempty"`
	Milestones []SharedMilestone                `json:"milestones,omitempty"`
	Stats      LongTermStats                    `json:"stats"`
}

type Manager struct {
	mu         sync.RWMutex
	cfg        config.LongTermConfig
	prefs      map[string]MaintenancePreference
	states     map[string]*LongTermRelationState // "actor->target" -> state
	routines   map[string]*SharedRoutine         // "pairKey|activity" -> routine
	milestones []SharedMilestone
	stats      LongTermStats
	seq        int64
}

func NewManager(cfg config.LongTermConfig) *Manager {
	if cfg.Performance.MaxTrajectoryPoints <= 0 {
		cfg.Performance.MaxTrajectoryPoints = 60
	}
	if cfg.Performance.MaxMilestones <= 0 {
		cfg.Performance.MaxMilestones = 32
	}
	return &Manager{
		cfg:      cfg,
		prefs:    make(map[string]MaintenancePreference),
		states:   make(map[string]*LongTermRelationState),
		routines: make(map[string]*SharedRoutine),
	}
}

func (m *Manager) InitAgent(agentID string, traits personality.Traits) MaintenancePreference {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.prefs[agentID]; ok {
		return p
	}
	p := DeriveMaintenancePreference(agentID, traits)
	m.prefs[agentID] = p
	return p
}

func (m *Manager) SetPreference(p MaintenancePreference) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.prefs[p.AgentID] = p
}

func (m *Manager) GetPreference(agentID string) (MaintenancePreference, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.prefs[agentID]
	return p, ok
}

func (m *Manager) getOrCreateStateLocked(actorID, targetID string, now int64) *LongTermRelationState {
	k := DirKey(actorID, targetID)
	if st, ok := m.states[k]; ok {
		return st
	}
	st := &LongTermRelationState{
		ActorID:              actorID,
		TargetID:             targetID,
		Intimacy:             0.30,
		Trust:                0.50,
		Novelty:              0.55,
		DailySatisfaction:    0.50,
		WeeklySatisfaction:   0.50,
		LongTermSatisfaction: 0.50,
		IndependentSelfCont:  0.80,
		Phase:                PhaseEmerging,
		LastUpdatedAt:        now,
	}
	m.states[k] = st
	return st
}

func (m *Manager) GetState(actorID, targetID string) (*LongTermRelationState, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	st, ok := m.states[DirKey(actorID, targetID)]
	return st, ok
}

func (m *Manager) ForActor(actorID string) []*LongTermRelationState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*LongTermRelationState
	for _, st := range m.states {
		if st.ActorID == actorID {
			out = append(out, st)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].TargetID < out[j].TargetID })
	return out
}

// RecordMaintenanceInteraction updates perceived responsiveness, maintenance preference match,
// capitalization, habituation/novelty, shared growth, fatigue, and stress spillover.
func (m *Manager) RecordMaintenanceInteraction(
	actorID, targetID string,
	style MaintenanceStyle,
	respQuality float64, // [-1, 1]
	hoursSpent float64,
	isNovel, isSharedGoal bool,
	capResp CapitalizationResponse,
	externalStress float64,
	now int64,
) *LongTermRelationState {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.getOrCreateStateLocked(actorID, targetID, now)
	pref := m.prefs[actorID]

	// Receiving preference weight modulates perceived responsiveness
	prefMatch := 0.65
	if w, ok := pref.ReceivingWeights[style]; ok {
		prefMatch = 0.4 + 0.6*w
	}
	effectiveResp := respQuality * prefMatch

	if m.cfg.Modules.RelationshipMaintenance {
		st.MaintenanceCount++
		st.QualityTimeHours += math.Max(0, hoursSpent)
		m.stats.TotalMaintenanceActs++
	}
	if m.cfg.Modules.StressTransfer {
		st.ExternalStressSpillover = Clamp01(0.5*st.ExternalStressSpillover + 0.5*Clamp01(externalStress))
	}
	if m.cfg.Modules.RelationshipEffort {
		fat := m.cfg.Maintenance.EffortFatiguePerInteraction
		if fat <= 0 {
			fat = 0.03
		}
		if effectiveResp < 0 {
			fat *= 1.8
		}
		st.RelationshipFatigue = Clamp01(st.RelationshipFatigue + fat)
	}

	if isNovel {
		rec := m.cfg.Passion.NoveltyRecoveryPerNewActivity
		if rec <= 0 {
			rec = 0.18
		}
		st.Novelty = Clamp01(st.Novelty + rec)
		st.Habituation = Clamp01(st.Habituation * 0.80)
	} else if m.cfg.Modules.RelationshipHabituation {
		hab := m.cfg.Passion.HabituationRatePerInteraction
		if hab <= 0 {
			hab = 0.04
		}
		st.Habituation = Clamp01(st.Habituation + hab*(0.5+0.5*pref.HabituationRate))
		st.Novelty = Clamp01(st.Novelty * 0.96)
	}

	if isSharedGoal && m.cfg.Modules.SharedGrowth {
		st.SharedGrowth = Clamp01(st.SharedGrowth + 0.08)
		st.SelfExpansion = Clamp01(st.SelfExpansion + 0.08)
		if m.cfg.Modules.IdealSelfSupport {
			st.IdealSelfSupport = Clamp01(st.IdealSelfSupport + 0.07)
		}
	}

	if m.cfg.Modules.PositiveEventSharing && capResp != "" {
		switch capResp {
		case CapActiveConstructive:
			effectiveResp += 0.20
			st.Intimacy = Clamp01(st.Intimacy + 0.05)
		case CapActiveDestructive:
			effectiveResp -= 0.30
			st.Trust = Clamp01(st.Trust - 0.05)
		case CapPassiveDestructive:
			effectiveResp -= 0.15
		}
	}

	if effectiveResp >= 0 {
		st.Intimacy = Clamp01(st.Intimacy + 0.04*effectiveResp)
		st.Trust = Clamp01(st.Trust + 0.03*effectiveResp)
		st.MomentarySatisfaction = Clamp01(0.5 + 0.5*effectiveResp)
		st.PerceivedWeIdentity = Clamp01(st.PerceivedWeIdentity + 0.02*effectiveResp)
	} else {
		st.MomentarySatisfaction = Clamp01(0.5 + 0.5*effectiveResp)
		st.Trust = Clamp01(st.Trust + 0.02*effectiveResp)
	}
	st.LearnedExpectation = Clamp01(st.LearnedExpectation + 0.04*(st.MomentarySatisfaction-st.LearnedExpectation))
	st.LastUpdatedAt = now
	return st
}

// RecordDyadicCoping records joint stress coping outcome without assuming negative events always help.
func (m *Manager) RecordDyadicCoping(actorID, targetID string, supportEffective bool, fatigueCost float64, now int64) {
	if !m.cfg.Modules.DyadicCoping && m.cfg.Enabled {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.getOrCreateStateLocked(actorID, targetID, now)
	st.RelationshipFatigue = Clamp01(st.RelationshipFatigue + Clamp01(fatigueCost))
	if supportEffective {
		st.Trust = Clamp01(st.Trust + 0.06)
		st.SharedGrowth = Clamp01(st.SharedGrowth + 0.05)
		st.MomentarySatisfaction = Clamp01(st.MomentarySatisfaction + 0.15)
	} else {
		st.MomentarySatisfaction = Clamp01(st.MomentarySatisfaction - 0.15)
	}
	st.LastUpdatedAt = now
}

// RecordPartnerRediscovery models new evidence about a partner renewing curiosity & passion.
func (m *Manager) RecordPartnerRediscovery(actorID, targetID string, discoveryGain float64, now int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.getOrCreateStateLocked(actorID, targetID, now)
	prevP := st.Passion
	st.Novelty = Clamp01(st.Novelty + Clamp01(discoveryGain))
	st.SharedGrowth = Clamp01(st.SharedGrowth + 0.5*Clamp01(discoveryGain))
	st.Habituation = Clamp01(st.Habituation * 0.75)
	st.Passion = Clamp01(st.Passion + 0.5*Clamp01(discoveryGain))
	if st.Passion > prevP+0.10 {
		m.stats.PassionRenewals++
	}
	st.LastUpdatedAt = now
}

func (m *Manager) RecordRoutineActivity(a, b, activityType string, now int64) *SharedRoutine {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := relcognition.PairKey(a, b) + "|" + activityType
	rt, ok := m.routines[key]
	if !ok {
		ax, bx := relcognition.NormalizePair(a, b)
		rt = &SharedRoutine{
			RoutineID:      key,
			ParticipantIDs: []string{ax, bx},
			ActivityType:   activityType,
		}
		m.routines[key] = rt
	}
	rt.RepetitionCount++
	rt.Strength = Clamp01(rt.Strength + 0.08*(1.0-rt.Strength))
	rt.LastCompletedAt = now
	if rt.RepetitionCount >= 3 {
		rt.SharedRecognition = true
	}
	for _, pair := range [][2]string{{a, b}, {b, a}} {
		st := m.getOrCreateStateLocked(pair[0], pair[1], now)
		st.RelationshipRoutine = Clamp01(math.Max(st.RelationshipRoutine, rt.Strength))
	}
	m.stats.SharedRoutinesCount = len(m.routines)
	return rt
}

func (m *Manager) RecordMilestone(a, b, category, summary string, impA, impB float64, now int64) {
	if !m.cfg.Modules.SharedMilestones && m.cfg.Enabled {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	ax, bx := relcognition.NormalizePair(a, b)
	m.milestones = append(m.milestones, SharedMilestone{
		MilestoneID:    fmt.Sprintf("ms_%d_%d", now, m.seq),
		ParticipantIDs: []string{ax, bx},
		Category:       category,
		OccurredAt:     now,
		Summary:        summary,
		ImportanceA:    Clamp01(impA),
		ImportanceB:    Clamp01(impB),
		MemoryStrength: 0.90,
	})
	if len(m.milestones) > m.cfg.Performance.MaxMilestones {
		m.milestones = m.milestones[len(m.milestones)-m.cfg.Performance.MaxMilestones:]
	}
	m.stats.MilestonesCount = len(m.milestones)
}

// StepDaily performs multi-rate daily updates across active relationships in O(E_active).
func (m *Manager) StepDaily(day int, dtDays float64, now int64) {
	if dtDays <= 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	dtHours := dtDays * 24.0
	fatRec := m.cfg.Maintenance.FatigueRecoveryPerDay * dtDays
	var sumP, sumC, sumS float64
	var hiPLoS, loPHiS int

	for _, st := range m.states {
		pref := m.prefs[st.ActorID]
		st.RelationshipFatigue = Clamp01(st.RelationshipFatigue - fatRec)
		st.ExternalStressSpillover = Clamp01(st.ExternalStressSpillover - 0.10*dtDays)

		prevP := st.Passion
		UpdatePassionEquilibrium(st, pref, st.RomanticLove, st.Passion, st.Trust, dtDays, m.cfg)
		if st.Passion > prevP+0.10 {
			m.stats.PassionRenewals++
		}
		UpdateCompanionateAndBoredom(st, pref, st.Trust, st.MomentarySatisfaction, st.SharedGrowth, dtDays, m.cfg)
		UpdateMultiTimescaleSatisfaction(st, dtHours, m.cfg)

		st.Triangle = ClassifyLoveTriangle(st.Passion, st.Intimacy, st.Commitment)
		if m.cfg.Modules.RelationshipPhaseAnalysis {
			ClassifyPhaseWithHysteresis(st, day, m.cfg.PhaseAnalysis.MinPhaseDays)
		}

		// Sample bounded trajectory
		if len(st.Trajectory) == 0 || day-st.Trajectory[len(st.Trajectory)-1].Day >= 7 {
			st.Trajectory = append(st.Trajectory, TrajectoryPoint{
				Day:                  day,
				Passion:              st.Passion,
				CompanionateLove:     st.CompanionateLove,
				LongTermSatisfaction: st.LongTermSatisfaction,
				RelationshipFatigue:  st.RelationshipFatigue,
				SharedGrowth:         st.SharedGrowth,
			})
			if len(st.Trajectory) > m.cfg.Performance.MaxTrajectoryPoints {
				st.Trajectory = st.Trajectory[len(st.Trajectory)-m.cfg.Performance.MaxTrajectoryPoints:]
			}
		}

		sumP += st.Passion
		sumC += st.CompanionateLove
		sumS += st.LongTermSatisfaction
		if st.Passion >= 0.60 && st.LongTermSatisfaction < 0.40 {
			hiPLoS++
		}
		if st.Passion < 0.35 && st.LongTermSatisfaction >= 0.60 {
			loPHiS++
		}
		st.LastUpdatedAt = now
	}

	cnt := len(m.states)
	m.stats.ActiveRelations = cnt
	if cnt > 0 {
		m.stats.MeanPassion = sumP / float64(cnt)
		m.stats.MeanCompanionateLove = sumC / float64(cnt)
		m.stats.MeanSatisfaction = sumS / float64(cnt)
	}
	m.stats.HighPassionLowSat = hiPLoS
	m.stats.LowPassionHighSat = loPHiS
}

func (m *Manager) Stats() LongTermStats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.stats
}

func (m *Manager) SnapshotState() PersistedState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ps := PersistedState{
		Prefs:      make(map[string]MaintenancePreference, len(m.prefs)),
		Routines:   make(map[string]*SharedRoutine, len(m.routines)),
		Milestones: append([]SharedMilestone(nil), m.milestones...),
		Stats:      m.stats,
	}
	for k, v := range m.prefs {
		ps.Prefs[k] = v
	}
	for _, st := range m.states {
		ps.States = append(ps.States, st)
	}
	sort.Slice(ps.States, func(i, j int) bool {
		return DirKey(ps.States[i].ActorID, ps.States[i].TargetID) < DirKey(ps.States[j].ActorID, ps.States[j].TargetID)
	})
	for k, v := range m.routines {
		ps.Routines[k] = v
	}
	return ps
}

func (m *Manager) RestoreState(ps PersistedState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.prefs = make(map[string]MaintenancePreference, len(ps.Prefs))
	m.states = make(map[string]*LongTermRelationState, len(ps.States))
	m.routines = make(map[string]*SharedRoutine, len(ps.Routines))
	m.milestones = append([]SharedMilestone(nil), ps.Milestones...)
	m.stats = ps.Stats
	for k, v := range ps.Prefs {
		m.prefs[k] = v
	}
	for _, st := range ps.States {
		m.states[DirKey(st.ActorID, st.TargetID)] = st
	}
	for k, v := range ps.Routines {
		m.routines[k] = v
	}
}
