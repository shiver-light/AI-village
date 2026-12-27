package privatespace

import (
	"fmt"
	"sort"
)

type PrivateActivityType string

const (
	ActPrivateTalk      PrivateActivityType = "private_talk"
	ActConfide          PrivateActivityType = "confide"
	ActSharedMeal       PrivateActivityType = "shared_meal"
	ActLeisureTogether  PrivateActivityType = "leisure_together"
	ActRomanticMoment   PrivateActivityType = "romantic_moment"
	ActAbstractIntimacy PrivateActivityType = "abstract_intimacy"
)

// ActivityRecord records one stage of joint activity during a private visit.
type ActivityRecord struct {
	Stage           int                 `json:"stage"`
	Activity        PrivateActivityType `json:"activity"`
	InteractionID   string              `json:"interaction_id,omitempty"`
	Motive          string              `json:"motive"`
	Score           float64             `json:"score"`
	StartedAt       int64               `json:"started_at"`
	EndedAt         int64               `json:"ended_at,omitempty"`
	DurationSec     int64               `json:"duration_sec,omitempty"`
	HostDecision    string              `json:"host_decision"`
	VisitorDecision string              `json:"visitor_decision"`
	Outcome         string              `json:"outcome"`
	Reason          string              `json:"reason,omitempty"`
}

// VisitSession tracks a multi-stage visit inside a private residence.
type VisitSession struct {
	SessionID   string           `json:"session_id"`
	SpaceID     string           `json:"space_id"`
	HostID      string           `json:"host_id"`
	VisitorID   string           `json:"visitor_id"`
	StartedAt   int64            `json:"started_at"`
	EndedAt     int64            `json:"ended_at,omitempty"`
	StageCount  int              `json:"stage_count"`
	State       string           `json:"state"` // "active" | "interrupted" | "ended"
	EndReason   string           `json:"end_reason,omitempty"`
	Activities  []ActivityRecord `json:"activities,omitempty"`
}

// PersistedState serializes PrivateSpace Manager state for snapshot save/restore.
type PersistedState struct {
	Spaces       map[string]*SpaceInfo    `json:"spaces"`
	Sessions     map[string]*VisitSession `json:"sessions"`
	SessionSeq   int64                    `json:"session_seq"`
	Logs         []VisitLogEntry          `json:"logs"`
}

func (m *Manager) StartSession(spaceID, hostID, visitorID string, now int64) *VisitSession {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sessionSeq++
	sid := fmt.Sprintf("vs_%06d", m.sessionSeq)
	sess := &VisitSession{
		SessionID: sid,
		SpaceID:   spaceID,
		HostID:    hostID,
		VisitorID: visitorID,
		StartedAt: now,
		State:     "active",
	}
	if m.sessions == nil {
		m.sessions = make(map[string]*VisitSession)
	}
	m.sessions[sid] = sess
	return sess
}

func (m *Manager) ActiveSessionForVisitor(visitorID string) *VisitSession {
	if m == nil {
		return nil
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, s := range m.sessions {
		if s != nil && s.State == "active" && s.VisitorID == visitorID {
			return s
		}
	}
	return nil
}

func (m *Manager) ActiveSessionByInteraction(interactionID string) *VisitSession {
	if m == nil || interactionID == "" {
		return nil
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, s := range m.sessions {
		if s == nil || s.State != "active" {
			continue
		}
		for i := len(s.Activities) - 1; i >= 0; i-- {
			if s.Activities[i].InteractionID == interactionID {
				return s
			}
		}
	}
	return nil
}

func (m *Manager) AddActivityRecord(sessionID string, rec ActivityRecord) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.sessions[sessionID]; ok && s != nil {
		s.StageCount++
		rec.Stage = s.StageCount
		s.Activities = append(s.Activities, rec)
	}
}

func (m *Manager) CompleteLastActivity(sessionID, interactionID, outcome, reason string, now int64) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	s, ok := m.sessions[sessionID]
	if !ok || s == nil || len(s.Activities) == 0 {
		return
	}
	for i := len(s.Activities) - 1; i >= 0; i-- {
		if interactionID == "" || s.Activities[i].InteractionID == interactionID {
			s.Activities[i].EndedAt = now
			s.Activities[i].DurationSec = now - s.Activities[i].StartedAt
			s.Activities[i].Outcome = outcome
			if reason != "" {
				s.Activities[i].Reason = reason
			}
			break
		}
	}
}

func (m *Manager) EndSession(sessionID, state, reason string, now int64) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if s, ok := m.sessions[sessionID]; ok && s != nil {
		s.State = state
		s.EndReason = reason
		s.EndedAt = now
	}
}

func (m *Manager) SnapshotState() PersistedState {
	if m == nil {
		return PersistedState{}
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return PersistedState{
		Spaces:     m.spaces,
		Sessions:   m.sessions,
		SessionSeq: m.sessionSeq,
		Logs:       m.logs,
	}
}

func (m *Manager) RestoreState(ps PersistedState) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if ps.Spaces != nil {
		m.spaces = ps.Spaces
		m.byOwner = make(map[string]string)
		for sid, sp := range m.spaces {
			if sp != nil && sp.OwnerID != "" {
				m.byOwner[sp.OwnerID] = sid
			}
		}
	}
	if ps.Sessions != nil {
		m.sessions = ps.Sessions
	}
	m.sessionSeq = ps.SessionSeq
	if ps.Logs != nil {
		m.logs = ps.Logs
	}
}

func (m *Manager) RecentSessions(limit int) []*VisitSession {
	if m == nil {
		return nil
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	list := make([]*VisitSession, 0, len(m.sessions))
	for _, s := range m.sessions {
		if s != nil {
			list = append(list, s)
		}
	}
	sort.Slice(list, func(i, j int) bool {
		return list[i].StartedAt > list[j].StartedAt
	})
	if limit > 0 && len(list) > limit {
		list = list[:limit]
	}
	return list
}
