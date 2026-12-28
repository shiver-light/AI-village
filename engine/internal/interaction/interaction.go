package interaction

import (
	"fmt"
	"math"
	"sort"
	"sync"

	"between-mountains/engine/internal/config"
)

type InteractionType string

const (
	TypeGreeting         InteractionType = "Greeting"
	TypeSmallTalk        InteractionType = "SmallTalk"
	TypeWalkTogether     InteractionType = "WalkTogether"
	TypeDrinkTeaTogether InteractionType = "DrinkTeaTogether"
	TypeEatTogether      InteractionType = "EatTogether"
	TypeHelp             InteractionType = "Help"
	TypeComfort          InteractionType = "Comfort"
	TypeArgue            InteractionType = "Argue"
	TypeApologize        InteractionType = "Apologize"
	TypeGroupTalk        InteractionType = "GroupTalk"
	TypeExpressInterest  InteractionType = "ExpressInterest"
	TypeCooperate        InteractionType = "Cooperate"
	TypePsychProbe       InteractionType = "PsychProbe"
	TypePsychIntimacy    InteractionType = "PsychIntimacy"
)

type State string

const (
	StateProposed               State = "Proposed"
	StatePendingResponse        State = "PendingResponse"
	StateAccepted               State = "Accepted"
	StateRejected               State = "Rejected"
	StateApproaching            State = "Approaching"
	StateWaitingForParticipants State = "WaitingForParticipants"
	StatePositioning            State = "Positioning"
	StateActive                 State = "Active"
	StateFinishing              State = "Finishing"
	StateCompleted              State = "Completed"
	StateCancelled              State = "Cancelled"
	StateInterrupted            State = "Interrupted"
	StateExpired                State = "Expired"
	StateFailed                 State = "Failed"
)

type Position struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type Direction struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type Interaction struct {
	InvitationID        string `json:"courtship_invitation_id,omitempty"`
	RomanticAction      string `json:"romantic_action,omitempty"`
	RomanticDecisionID  string `json:"romantic_decision_id,omitempty"`
	PsychSexualIntent   string `json:"psychsexual_intent,omitempty"`
	PsychSexualCausalID string `json:"psychsexual_causal_id,omitempty"`
	ID                  string `json:"id"`
	Type          InteractionType      `json:"type"`
	InitiatorID   string               `json:"initiator_id"`
	Participants  []string             `json:"participants"`
	LocationID    string               `json:"location_id"`
	LocationName  string               `json:"location_name"`
	Positions     map[string]Position  `json:"positions"`
	Facing        map[string]Direction `json:"facing"`
	State         State                `json:"state"`
	CreatedAt     int64                `json:"created_at"`
	StartTime     int64                `json:"start_time"`
	EndTime       int64                `json:"end_time"`
	Deadline      int64                `json:"deadline"`
	NextTurnAt    int64                `json:"next_turn_at"`
	CurrentTurn   int                  `json:"current_turn"`
	MaxTurns      int                  `json:"max_turns"`
	SpeakerID     string               `json:"speaker_id"`
	Topic         Topic                `json:"topic"`
	Tone          Tone                 `json:"tone"`
	Reason        string               `json:"reason"`
	CauseEventIDs []string             `json:"cause_event_ids,omitempty"`
	Turns         []ConversationTurn   `json:"turns,omitempty"`
	Settled       bool                 `json:"settled"`
}

type CommitmentStatus string

const (
	CommitProposed    CommitmentStatus = "Proposed"
	CommitAccepted    CommitmentStatus = "Accepted"
	CommitFulfilled   CommitmentStatus = "Fulfilled"
	CommitCancelled   CommitmentStatus = "Cancelled"
	CommitMissed      CommitmentStatus = "Missed"
	CommitRescheduled CommitmentStatus = "Rescheduled"
)

type Commitment struct {
	CommitmentID  string           `json:"commitment_id"`
	InitiatorID   string           `json:"initiator_id"`
	Participants  []string         `json:"participants"`
	LocationID    string           `json:"location_id"`
	LocationName  string           `json:"location_name"`
	TargetPoint   config.Point     `json:"target_point"`
	ScheduledTime int64            `json:"scheduled_time"`
	Duration      int64            `json:"duration"`
	Importance    float64          `json:"importance"`
	Status        CommitmentStatus `json:"status"`
	Reason        string           `json:"reason"`
	CreatedAt     int64            `json:"created_at"`
}

type Manager struct {
	mu          sync.RWMutex
	active      map[string]*Interaction
	agentBusy   map[string]string // agentID -> interactionID
	history     []*Interaction
	commitments map[string]*Commitment
	seq         int64
	commitSeq   int64
	cfg         config.SocialConfig
	Dialogue    DialogueProvider
}

func NewManager(cfg config.SocialConfig) *Manager {
	return &Manager{
		active:      make(map[string]*Interaction),
		agentBusy:   make(map[string]string),
		commitments: make(map[string]*Commitment),
		cfg:         cfg,
		Dialogue:    &RuleBasedDialogueProvider{},
	}
}

// CancelAgentInteractions cancels active interactions and pending commitments involving agentID
// and returns the IDs of any partner agents whose busy/interaction state was cleared.
func (m *Manager) CancelAgentInteractions(agentID string, now int64) []string {
	if agentID == "" {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	var partners []string
	for iid, in := range m.active {
		involved := in.InitiatorID == agentID
		if !involved {
			for _, pid := range in.Participants {
				if pid == agentID {
					involved = true
					break
				}
			}
		}
		if involved {
			in.State = StateCancelled
			in.EndTime = now
			delete(m.agentBusy, in.InitiatorID)
			if in.InitiatorID != agentID {
				partners = append(partners, in.InitiatorID)
			}
			for _, pid := range in.Participants {
				delete(m.agentBusy, pid)
				if pid != agentID {
					partners = append(partners, pid)
				}
			}
			m.history = append(m.history, in)
			delete(m.active, iid)
		}
	}
	delete(m.agentBusy, agentID)
	for _, c := range m.commitments {
		if c.Status != CommitProposed && c.Status != CommitAccepted {
			continue
		}
		involved := c.InitiatorID == agentID
		if !involved {
			for _, pid := range c.Participants {
				if pid == agentID {
					involved = true
					break
				}
			}
		}
		if involved {
			c.Status = CommitCancelled
		}
	}
	return partners
}

func (m *Manager) IsBusy(agentID string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()
	_, ok := m.agentBusy[agentID]
	return ok
}

func (m *Manager) ActiveForAgent(agentID string) (*Interaction, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	iid, ok := m.agentBusy[agentID]
	if !ok {
		return nil, false
	}
	in, ok := m.active[iid]
	if !ok {
		return nil, false
	}
	return in, true
}

func (m *Manager) ActiveList() []*Interaction {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*Interaction, 0, len(m.active))
	for _, in := range m.active {
		out = append(out, in)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].CreatedAt != out[j].CreatedAt {
			return out[i].CreatedAt < out[j].CreatedAt
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func (m *Manager) RecentHistory(limit int) []*Interaction {
	m.mu.RLock()
	defer m.mu.RUnlock()
	n := len(m.history)
	if limit <= 0 || limit > n {
		limit = n
	}
	out := make([]*Interaction, limit)
	copy(out, m.history[n-limit:])
	return out
}

func (m *Manager) Restore(active []*Interaction, commits []*Commitment) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.active = make(map[string]*Interaction)
	m.agentBusy = make(map[string]string)
	m.history = nil
	seenHistory := make(map[string]bool)
	for _, in := range active {
		if in == nil {
			continue
		}
		if in.State == StateCompleted || in.State == StateCancelled ||
			in.State == StateInterrupted || in.State == StateExpired ||
			in.State == StateRejected || in.State == StateFailed {
			if !seenHistory[in.ID] {
				seenHistory[in.ID] = true
				m.history = append(m.history, in)
			}
			continue
		}
		m.active[in.ID] = in
		for _, pid := range in.Participants {
			m.agentBusy[pid] = in.ID
		}
	}
	if len(m.history) > 500 {
		m.history = m.history[len(m.history)-500:]
	}
	m.commitments = make(map[string]*Commitment)
	for _, c := range commits {
		m.commitments[c.CommitmentID] = c
	}
}

// Propose creates a new interaction if neither initiator nor target is busy and not self-to-self.
func (m *Manager) Propose(
	typ InteractionType,
	initiatorID string,
	targetIDs []string,
	locationID, locationName string,
	center config.Point,
	maxTurns int,
	reason string,
	now int64,
) (*Interaction, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if initiatorID == "" || len(targetIDs) == 0 {
		return nil, fmt.Errorf("invalid participants")
	}
	if _, busy := m.agentBusy[initiatorID]; busy {
		return nil, fmt.Errorf("initiator %s already in interaction", initiatorID)
	}

	maxP := m.cfg.Social.Interaction.MaxParticipants
	if maxP <= 1 {
		maxP = 4
	}
	parts := []string{initiatorID}
	seen := map[string]bool{initiatorID: true}
	for _, tid := range targetIDs {
		if tid == "" || seen[tid] {
			continue
		}
		if _, busy := m.agentBusy[tid]; busy {
			return nil, fmt.Errorf("target %s already in interaction", tid)
		}
		seen[tid] = true
		parts = append(parts, tid)
		if len(parts) >= maxP {
			break
		}
	}
	if len(parts) < 2 {
		return nil, fmt.Errorf("cannot interact with self")
	}

	m.seq++
	id := fmt.Sprintf("int_%08d", m.seq)
	inviteTimeout := int64(m.cfg.Social.Interaction.InvitationTimeoutMinutes) * 60
	if inviteTimeout <= 0 {
		inviteTimeout = 600
	}
	if maxTurns <= 0 {
		maxTurns = 4
	}

	positions, facing := computeArcPositions(parts, center)
	in := &Interaction{
		ID:           id,
		Type:         typ,
		InitiatorID:  initiatorID,
		Participants: parts,
		LocationID:   locationID,
		LocationName: locationName,
		Positions:    positions,
		Facing:       facing,
		State:        StatePendingResponse,
		CreatedAt:    now,
		Deadline:     now + inviteTimeout,
		MaxTurns:     maxTurns,
		SpeakerID:    initiatorID,
		Reason:       reason,
	}
	m.active[id] = in
	for _, pid := range parts {
		m.agentBusy[pid] = id
	}
	return in, nil
}

// JoinGroup adds a third/fourth participant to an existing active SmallTalk/GroupTalk if capacity permits.
func (m *Manager) JoinGroup(interactionID, agentID string) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	in, ok := m.active[interactionID]
	if !ok {
		return false
	}
	if _, busy := m.agentBusy[agentID]; busy {
		return false
	}
	maxP := m.cfg.Social.Interaction.MaxParticipants
	if maxP <= 1 {
		maxP = 4
	}
	if len(in.Participants) >= maxP {
		return false
	}
	if in.State != StateActive && in.State != StateWaitingForParticipants {
		return false
	}
	in.Participants = append(in.Participants, agentID)
	if in.Type == TypeSmallTalk {
		in.Type = TypeGroupTalk
	}
	m.agentBusy[agentID] = interactionID
	// Recompute positions around initiator's position
	if p0, ok := in.Positions[in.InitiatorID]; ok {
		pos, fac := computeArcPositions(in.Participants, config.Point{X: int(math.Round(p0.X)), Y: int(math.Round(p0.Y))})
		in.Positions = pos
		in.Facing = fac
	}
	return true
}

func (m *Manager) Accept(interactionID string, now int64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	in, ok := m.active[interactionID]
	if !ok || in.State != StatePendingResponse {
		return false
	}
	waitTimeout := int64(m.cfg.Social.Interaction.WaitingTimeoutMinutes) * 60
	if waitTimeout <= 0 {
		waitTimeout = 1200
	}
	in.State = StateWaitingForParticipants
	in.Deadline = now + waitTimeout
	return true
}

func (m *Manager) StartActive(interactionID string, now int64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	in, ok := m.active[interactionID]
	if !ok {
		return false
	}
	if in.State != StateWaitingForParticipants && in.State != StatePositioning && in.State != StateAccepted {
		return false
	}
	turnDur := int64(m.cfg.Social.Interaction.TurnDurationSeconds)
	if turnDur <= 0 {
		turnDur = 120
	}
	in.State = StateActive
	in.StartTime = now
	in.NextTurnAt = now
	in.EndTime = now + int64(in.MaxTurns)*turnDur
	return true
}

func (m *Manager) Finish(interactionID string, finalState State, now int64) (*Interaction, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	in, ok := m.active[interactionID]
	if !ok {
		return nil, false
	}
	in.State = finalState
	in.EndTime = now
	for _, pid := range in.Participants {
		if m.agentBusy[pid] == interactionID {
			delete(m.agentBusy, pid)
		}
	}
	delete(m.active, interactionID)
	m.history = append(m.history, in)
	if len(m.history) > 500 {
		m.history = m.history[len(m.history)-500:]
	}
	return in, true
}

// Commitments
func (m *Manager) CreateCommitment(initiatorID string, participants []string, locID, locName string, pt config.Point, scheduledTime, duration int64, importance float64, reason string, now int64) *Commitment {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.commitSeq++
	id := fmt.Sprintf("cmt_%08d", m.commitSeq)
	c := &Commitment{
		CommitmentID:  id,
		InitiatorID:   initiatorID,
		Participants:  participants,
		LocationID:    locID,
		LocationName:  locName,
		TargetPoint:   pt,
		ScheduledTime: scheduledTime,
		Duration:      duration,
		Importance:    importance,
		Status:        CommitAccepted,
		Reason:        reason,
		CreatedAt:     now,
	}
	m.commitments[id] = c
	return c
}

func (m *Manager) AllCommitments() []*Commitment {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]*Commitment, 0, len(m.commitments))
	for _, c := range m.commitments {
		out = append(out, c)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ScheduledTime != out[j].ScheduledTime {
			return out[i].ScheduledTime < out[j].ScheduledTime
		}
		return out[i].CommitmentID < out[j].CommitmentID
	})
	return out
}

func (m *Manager) PendingCommitmentsFor(agentID string) []*Commitment {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*Commitment
	for _, c := range m.commitments {
		if c.Status != CommitAccepted {
			continue
		}
		for _, pid := range c.Participants {
			if pid == agentID {
				out = append(out, c)
				break
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ScheduledTime != out[j].ScheduledTime {
			return out[i].ScheduledTime < out[j].ScheduledTime
		}
		return out[i].CommitmentID < out[j].CommitmentID
	})
	return out
}

func (m *Manager) UpdateCommitmentStatus(id string, status CommitmentStatus) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if c, ok := m.commitments[id]; ok {
		c.Status = status
	}
}

func computeArcPositions(participants []string, center config.Point) (map[string]Position, map[string]Direction) {
	pos := make(map[string]Position, len(participants))
	fac := make(map[string]Direction, len(participants))
	n := len(participants)
	if n == 2 {
		pos[participants[0]] = Position{X: float64(center.X) - 0.55, Y: float64(center.Y)}
		pos[participants[1]] = Position{X: float64(center.X) + 0.55, Y: float64(center.Y)}
		fac[participants[0]] = Direction{X: 1, Y: 0}
		fac[participants[1]] = Direction{X: -1, Y: 0}
		return pos, fac
	}
	radius := 1.05
	for i, pid := range participants {
		ang := (2 * math.Pi * float64(i)) / float64(n)
		px := float64(center.X) + math.Cos(ang)*radius
		py := float64(center.Y) + math.Sin(ang)*radius
		pos[pid] = Position{X: px, Y: py}
		fac[pid] = Direction{X: -math.Cos(ang), Y: -math.Sin(ang)}
	}
	return pos, fac
}
