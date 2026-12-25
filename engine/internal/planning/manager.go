package planning

import (
	"fmt"
	"math"
	"sort"
	"sync"

	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/personality"
)

type SnapshotPayload struct {
	Profiles    map[string]PlanningProfile   `json:"profiles,omitempty"`
	Entries     map[string][]*ScheduleEntry  `json:"entries,omitempty"`
	Adjustments map[string][]PlanAdjustment  `json:"adjustments,omitempty"`
	Stats       PlanningStats                `json:"stats"`
	LastPlanDay map[string]int               `json:"last_plan_day,omitempty"`
	Seq         int64                        `json:"seq"`
}

type Manager struct {
	mu          sync.RWMutex
	profiles    map[string]PlanningProfile
	entries     map[string][]*ScheduleEntry // agentID -> bounded entries
	adjustments map[string][]PlanAdjustment
	lastPlanDay map[string]int
	stats       PlanningStats
	seq         int64
}

func NewManager() *Manager {
	return &Manager{
		profiles:    make(map[string]PlanningProfile),
		entries:     make(map[string][]*ScheduleEntry),
		adjustments: make(map[string][]PlanAdjustment),
		lastPlanDay: make(map[string]int),
		stats: PlanningStats{
			FailureCounts: make(map[FailureClassification]int64),
		},
	}
}

func (m *Manager) nextIDLocked(prefix string) string {
	m.seq++
	return fmt.Sprintf("%s_%06d", prefix, m.seq)
}

func (m *Manager) InitAgent(agID string, p personality.Traits) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.profiles[agID]; ok {
		return
	}
	horizon := 1
	if p.Conscientiousness >= 0.65 {
		horizon = 3
	} else if p.Conscientiousness >= 0.45 {
		horizon = 2
	}
	m.profiles[agID] = PlanningProfile{
		AgentID:            agID,
		Conscientiousness:  p.Conscientiousness,
		Impulsivity:        math.Max(0, 1.0-p.Conscientiousness),
		PersonalSpaceRatio: math.Min(0.65, 0.20+0.40*p.Independence),
		AdvanceHorizonDays: horizon,
		PlanningConfidence: 0.60,
		LearnedDurations:   make(map[behavior.ActionType]int64),
	}
}

func (m *Manager) appendAdjustmentLocked(agID, entryID, action, reason string, now int64) {
	m.stats.PlanAdjustments++
	list := append(m.adjustments[agID], PlanAdjustment{
		Timestamp: now,
		AgentID:   agID,
		EntryID:   entryID,
		Action:    action,
		Reason:    reason,
	})
	if len(list) > 50 {
		list = list[len(list)-50:]
	}
	m.adjustments[agID] = list
}

// GenerateDailySchedule builds a lightweight daily schedule (leaving free time unscheduled).
func (m *Manager) GenerateDailySchedule(
	agID, homeID, workplaceID string,
	sched config.CharacterSchedule,
	day int,
	dayStartSec int64,
	goalEntry *ScheduleEntry,
	now int64,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.lastPlanDay[agID] == day {
		return
	}
	m.lastPlanDay[agID] = day

	// Prune old completed/cancelled entries (> 2 days old) to keep memory bounded
	kept := m.entries[agID][:0]
	for _, e := range m.entries[agID] {
		if (e.Status == SchedCompleted || e.Status == SchedCancelled || e.Status == SchedSkipped) && now-e.UpdatedAt > 2*86400 {
			continue
		}
		kept = append(kept, e)
	}
	m.entries[agID] = kept

	prof := m.profiles[agID]
	// 1. Work block (flexible if low conscientiousness)
	if workplaceID != "" && sched.WorkEnd > sched.WorkStart {
		ws := dayStartSec + int64(sched.WorkStart)*3600
		dur := int64(sched.WorkEnd-sched.WorkStart) * 1800 // ~half of work window reserved, leaving free time
		e := &ScheduleEntry{
			EntryID:          m.nextIDLocked("sch"),
			AgentID:          agID,
			SourceType:       SrcWork,
			ActionType:       behavior.ActionWork,
			Title:            "日常工作安排",
			EarliestStart:    ws,
			PreferredStart:   ws,
			LatestStart:      ws + 3600,
			ExpectedDuration: dur,
			LocationID:       workplaceID,
			Flexibility:      math.Max(0.15, 1.0-prof.Conscientiousness),
			CommitmentLevel:  CommitSoft,
			Priority:         0.65,
			Status:           SchedTentative,
			CreatedAt:        now,
			UpdatedAt:        now,
		}
		m.entries[agID] = append(m.entries[agID], e)
		m.stats.TotalScheduleEntries++
	}

	// 2. LifeGoal block (1 focused block per day if available, preserving free time)
	if goalEntry != nil {
		gStart := dayStartSec + int64(sched.WorkEnd)*3600 + 1800
		if sched.WorkEnd <= 0 {
			gStart = dayStartSec + 14*3600
		}
		ge := *goalEntry
		ge.EntryID = m.nextIDLocked("sch")
		ge.AgentID = agID
		ge.SourceType = SrcLifeGoal
		ge.EarliestStart = gStart - 1800
		ge.PreferredStart = gStart
		ge.LatestStart = gStart + 7200
		if ge.ExpectedDuration <= 0 {
			ge.ExpectedDuration = 1800
		}
		ge.Flexibility = 0.60
		ge.CommitmentLevel = CommitFlexible
		ge.Priority = 0.68
		ge.Status = SchedTentative
		ge.CreatedAt = now
		ge.UpdatedAt = now
		m.entries[agID] = append(m.entries[agID], &ge)
		m.stats.TotalScheduleEntries++
	}
}

// CheckAvailability checks ONLY agentID's own schedule (strict information isolation).
func (m *Manager) CheckAvailability(agID string, start, duration, travelSec int64) (bool, string) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.checkAvailabilityLocked(agID, start, duration, travelSec)
}

func (m *Manager) checkAvailabilityLocked(agID string, start, duration, travelSec int64) (bool, string) {
	needStart := start - travelSec
	needEnd := start + duration
	for _, e := range m.entries[agID] {
		if e.Status != SchedConfirmed && e.Status != SchedActive {
			continue
		}
		eStart := e.PreferredStart - e.EstimatedTravelTime
		eEnd := e.PreferredStart + e.ExpectedDuration
		if needStart < eEnd && needEnd > eStart {
			return false, e.EntryID
		}
	}
	return true, ""
}

// NegotiationResult holds the outcome of NegotiateCommitment.
type NegotiationResult struct {
	Outcome      NegotiationOutcome
	AgreedTime   int64
	ConflictID   string
	RejectReason string
}

// NegotiateCommitment performs independent schedule checks for initiator and target without leaking private schedules.
func (m *Manager) NegotiateCommitment(
	initiatorID, targetID, locID, title string,
	proposedTime, duration, travelInit, travelTarget int64,
	targetAcceptsSocial bool,
	now int64,
) NegotiationResult {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stats.NegotiationsProposed++

	if !targetAcceptsSocial {
		m.stats.NegotiationsDeclined++
		return NegotiationResult{Outcome: NegDeclined, RejectReason: "target_declined_social"}
	}

	// Initiator checks own schedule
	if ok, cid := m.checkAvailabilityLocked(initiatorID, proposedTime, duration, travelInit); !ok {
		m.stats.ScheduleConflicts++
		m.stats.NegotiationsDeclined++
		return NegotiationResult{Outcome: NegDeclined, ConflictID: cid, RejectReason: "initiator_schedule_conflict"}
	}

	// Target independently checks own schedule; if busy, tries counter-proposal (+1h or +2h)
	agreed := proposedTime
	outcome := NegAccepted
	if ok, cid := m.checkAvailabilityLocked(targetID, proposedTime, duration, travelTarget); !ok {
		m.stats.ScheduleConflicts++
		foundAlt := false
		for _, offset := range []int64{3600, 7200, -3600} {
			alt := proposedTime + offset
			if alt <= now+600 {
				continue
			}
			altHour := (alt % 86400) / 3600
			if altHour < 7 || altHour > 20 {
				continue
			}
			okT, _ := m.checkAvailabilityLocked(targetID, alt, duration, travelTarget)
			okI, _ := m.checkAvailabilityLocked(initiatorID, alt, duration, travelInit)
			if okT && okI {
				agreed = alt
				foundAlt = true
				outcome = NegCounterProposal
				m.stats.NegotiationsCountered++
				break
			}
		}
		if !foundAlt {
			m.stats.NegotiationsDeclined++
			return NegotiationResult{Outcome: NegDeclined, ConflictID: cid, RejectReason: "target_schedule_conflict"}
		}
	}

	m.stats.NegotiationsAccepted++
	// Create confirmed ScheduleEntry for both participants
	for _, pid := range []string{initiatorID, targetID} {
		tr := travelInit
		if pid == targetID {
			tr = travelTarget
		}
		e := &ScheduleEntry{
			EntryID:              m.nextIDLocked("sch"),
			AgentID:              pid,
			SourceType:           SrcCommitment,
			ActionType:           behavior.ActionApproach,
			Title:                title,
			EarliestStart:        agreed - 300,
			PreferredStart:       agreed,
			LatestStart:          agreed + 600,
			ExpectedDuration:     duration,
			EstimatedTravelTime:  tr,
			LocationID:           locID,
			Flexibility:          0.10,
			CommitmentLevel:      CommitHard,
			Priority:             0.82,
			RequiredParticipants: []string{initiatorID, targetID},
			Status:               SchedConfirmed,
			CreatedAt:            now,
			UpdatedAt:            now,
		}
		m.entries[pid] = append(m.entries[pid], e)
		m.stats.TotalScheduleEntries++
	}
	return NegotiationResult{Outcome: outcome, AgreedTime: agreed}
}

// CancelOrReschedule handles advance cancellation or mutual rescheduling.
func (m *Manager) CancelOrReschedule(actorID, otherID, locID string, oldTime, newTime int64, reason string, now int64) (rescheduled bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if newTime > now {
		okO, _ := m.checkAvailabilityLocked(otherID, newTime, 1800, 300)
		okA, _ := m.checkAvailabilityLocked(actorID, newTime, 1800, 300)
		if okO && okA {
			for _, pid := range []string{actorID, otherID} {
				for _, e := range m.entries[pid] {
					if e.SourceType == SrcCommitment && e.PreferredStart == oldTime && e.Status == SchedConfirmed {
						e.PreferredStart = newTime
						e.EarliestStart = newTime - 300
						e.LatestStart = newTime + 600
						e.UpdatedAt = now
						m.appendAdjustmentLocked(pid, e.EntryID, "Replan", reason, now)
					}
				}
			}
			m.stats.RescheduledCount++
			m.stats.FailureCounts[FailRescheduled]++
			return true
		}
	}
	// Early cancellation
	for _, pid := range []string{actorID, otherID} {
		for _, e := range m.entries[pid] {
			if e.SourceType == SrcCommitment && e.PreferredStart == oldTime && e.Status == SchedConfirmed {
				e.Status = SchedCancelled
				e.UpdatedAt = now
				m.appendAdjustmentLocked(pid, e.EntryID, "Cancel", reason, now)
			}
		}
	}
	m.stats.EarlyCancellations++
	m.stats.FailureCounts[FailEarlyCancel]++
	return false
}

// RecordFailure classifies a missed commitment reason without conflating technical failures with malice.
func (m *Manager) RecordFailure(cls FailureClassification) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stats.FailureCounts[cls]++
}

// RecordExecutionLearning updates learned action durations from real execution history.
func (m *Manager) RecordExecutionLearning(agID string, actType behavior.ActionType, actualDurationSec int64, completed bool, now int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	prof, ok := m.profiles[agID]
	if !ok || actualDurationSec <= 0 {
		return
	}
	if prof.LearnedDurations == nil {
		prof.LearnedDurations = make(map[behavior.ActionType]int64)
	}
	prev := prof.LearnedDurations[actType]
	if prev == 0 {
		prof.LearnedDurations[actType] = actualDurationSec
	} else {
		prof.LearnedDurations[actType] = int64(0.75*float64(prev) + 0.25*float64(actualDurationSec))
	}
	if completed {
		prof.PlanningConfidence = math.Min(0.95, prof.PlanningConfidence+0.01)
	} else {
		prof.PlanningConfidence = math.Max(0.25, prof.PlanningConfidence-0.01)
	}
	m.profiles[agID] = prof
	_ = now
}

// ComputeDepartureUtility computes Utility AI score for departing to an upcoming confirmed commitment.
func (m *Manager) ComputeDepartureUtility(agID string, scheduledTime int64, importance float64, distTiles, walkSpeed, energy, hunger float64, now int64) (shouldDepart bool, utility float64, travelSec int64) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if walkSpeed <= 0 {
		walkSpeed = 1.8
	}
	travelSec = int64(math.Ceil(distTiles/walkSpeed)) + 120 // travel + 2min prep buffer
	departWindow := scheduledTime - travelSec - 300
	if now < departWindow || now > scheduledTime+900 {
		return false, 0, travelSec
	}
	// Urgent physiological needs can still override
	if hunger < 0.18 || energy < 0.15 {
		return false, 0.15, travelSec
	}
	prof := m.profiles[agID]
	timeLeft := math.Max(60.0, float64(scheduledTime-now))
	urgency := math.Min(1.0, float64(travelSec+300)/timeLeft)
	u := 0.50 + 0.40*importance + 0.35*urgency + 0.20*prof.Conscientiousness
	return true, u, travelSec
}

func (m *Manager) ForAgent(agID string) AgentScheduleView {
	m.mu.RLock()
	defer m.mu.RUnlock()
	list := append([]*ScheduleEntry(nil), m.entries[agID]...)
	sort.Slice(list, func(i, j int) bool { return list[i].PreferredStart < list[j].PreferredStart })
	return AgentScheduleView{
		AgentID:     agID,
		Profile:     m.profiles[agID],
		Entries:     list,
		Adjustments: append([]PlanAdjustment(nil), m.adjustments[agID]...),
	}
}

func (m *Manager) Stats() PlanningStats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := m.stats
	out.FailureCounts = make(map[FailureClassification]int64, len(m.stats.FailureCounts))
	for k, v := range m.stats.FailureCounts {
		out.FailureCounts[k] = v
	}
	return out
}

func (m *Manager) SnapshotState() SnapshotPayload {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return SnapshotPayload{
		Profiles:    m.profiles,
		Entries:     m.entries,
		Adjustments: m.adjustments,
		Stats:       m.stats,
		LastPlanDay: m.lastPlanDay,
		Seq:         m.seq,
	}
}

func (m *Manager) RestoreState(p SnapshotPayload) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p.Profiles != nil {
		m.profiles = p.Profiles
	}
	if p.Entries != nil {
		m.entries = p.Entries
	}
	if p.Adjustments != nil {
		m.adjustments = p.Adjustments
	}
	if p.LastPlanDay != nil {
		m.lastPlanDay = p.LastPlanDay
	}
	m.stats = p.Stats
	if m.stats.FailureCounts == nil {
		m.stats.FailureCounts = make(map[FailureClassification]int64)
	}
	m.seq = p.Seq
}
