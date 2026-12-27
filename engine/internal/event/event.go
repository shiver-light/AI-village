package event

import (
	"fmt"
	"sync"
)

type Type string

const (
	WorldStarted        Type = "WorldStarted"
	DayStarted          Type = "DayStarted"
	DayEnded            Type = "DayEnded"
	AgentCreated        Type = "AgentCreated"
	AgentMoved          Type = "AgentMoved"
	ActionStarted       Type = "ActionStarted"
	ActionCompleted     Type = "ActionCompleted"
	ActionCancelled     Type = "ActionCancelled"
	AgentEnteredBuilding Type = "AgentEnteredBuilding"
	AgentExitedBuilding  Type = "AgentExitedBuilding"
	WeatherChanged      Type = "WeatherChanged"
	EmotionChanged      Type = "EmotionChanged"
	NeedChanged         Type = "NeedChanged"

	// Reserved for Phase 3-5
	InteractionStarted  Type = "InteractionStarted"
	InteractionEnded    Type = "InteractionEnded"
	RelationshipChanged Type = "RelationshipChanged"
	MemoryCreated       Type = "MemoryCreated"
	BeliefChanged       Type = "BeliefChanged"
	DecisionRequested   Type = "DecisionRequested"
	DecisionCompleted   Type = "DecisionCompleted"

	// Phase 3 Social Events
	FirstMeeting          Type = "FirstMeeting"
	Greeting              Type = "Greeting"
	ConversationStarted   Type = "ConversationStarted"
	ConversationEnded     Type = "ConversationEnded"
	InvitationSent        Type = "InvitationSent"
	InvitationAccepted    Type = "InvitationAccepted"
	InvitationRejected    Type = "InvitationRejected"
	SharedActivity        Type = "SharedActivity"
	HelpOffered           Type = "HelpOffered"
	HelpReceived          Type = "HelpReceived"
	ConflictStarted       Type = "ConflictStarted"
	ConflictEnded         Type = "ConflictEnded"
	PromiseCreated        Type = "PromiseCreated"
	PromiseFulfilled      Type = "PromiseFulfilled"
	PromiseBroken         Type = "PromiseBroken"
	ApologyOffered        Type = "ApologyOffered"
	ApologyAccepted       Type = "ApologyAccepted"
	ApologyRejected       Type = "ApologyRejected"
	RelationshipMilestone Type = "RelationshipMilestone"
	FriendshipFormed      Type = "FriendshipFormed"
	FriendshipLost        Type = "FriendshipLost"
	AttractionDeveloped   Type = "AttractionDeveloped"
	ThirdPartyObservation Type = "ThirdPartyObservation"
	PsychSexualEvent      Type = "PsychSexualEvent"
	HomeVisitRequested    Type = "HomeVisitRequested"
	HomeVisitAccepted     Type = "HomeVisitAccepted"
	HomeVisitRejected     Type = "HomeVisitRejected"
	HomeVisitRevoked      Type = "HomeVisitRevoked"
)

type Location struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Target string  `json:"target,omitempty"`
}

type Event struct {
	EventID       string         `json:"event_id"`
	Sequence      int64          `json:"sequence"`
	WorldID       string         `json:"world_id"`
	WorldTime     int64          `json:"world_time"`
	EventType     Type           `json:"event_type"`
	Level         int            `json:"level"` // 0=debug, 1=daily, 2=notable social, 3=milestone, 4=major
	ActorIDs      []string       `json:"actor_ids"`
	Location      Location       `json:"location"`
	Summary       string         `json:"summary"`
	Payload       map[string]any `json:"payload,omitempty"`
	CauseEventIDs []string       `json:"cause_event_ids,omitempty"`
}

type Listener func(Event)

type Bus struct {
	mu        sync.RWMutex
	worldID   string
	seq       int64
	recent    []Event
	maxRecent int
	listeners []Listener
}

func NewBus(worldID string, initialSeq int64, maxRecent int) *Bus {
	if maxRecent <= 0 {
		maxRecent = 500
	}
	return &Bus{
		worldID:   worldID,
		seq:       initialSeq,
		recent:    make([]Event, 0, maxRecent),
		maxRecent: maxRecent,
	}
}

func (b *Bus) Subscribe(fn Listener) {
	b.mu.Lock()
	b.listeners = append(b.listeners, fn)
	b.mu.Unlock()
}

func (b *Bus) Sequence() int64 {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.seq
}

func (b *Bus) Emit(worldTime int64, typ Type, actors []string, loc Location, summary string, payload map[string]any, causes []string) Event {
	b.mu.Lock()
	b.seq++
	seq := b.seq
	ev := Event{
		EventID:       fmt.Sprintf("ev_%08d", seq),
		Sequence:      seq,
		WorldID:       b.worldID,
		WorldTime:     worldTime,
		EventType:     typ,
		Level:         eventLevel(typ),
		ActorIDs:      actors,
		Location:      loc,
		Summary:       summary,
		Payload:       payload,
		CauseEventIDs: causes,
	}
	if len(b.recent) >= b.maxRecent {
		copy(b.recent, b.recent[1:])
		b.recent[len(b.recent)-1] = ev
	} else {
		b.recent = append(b.recent, ev)
	}
	listeners := make([]Listener, len(b.listeners))
	copy(listeners, b.listeners)
	b.mu.Unlock()

	for _, fn := range listeners {
		fn(ev)
	}
	return ev
}

func eventLevel(t Type) int {
	switch t {
	case AgentMoved, NeedChanged, EmotionChanged:
		return 0
	case ActionStarted, ActionCompleted, ActionCancelled, AgentEnteredBuilding, AgentExitedBuilding, Greeting, InvitationSent, InvitationRejected:
		return 1
	case FirstMeeting, ConversationStarted, ConversationEnded, InvitationAccepted, SharedActivity, HelpOffered, HelpReceived, PromiseCreated, PromiseFulfilled, ApologyOffered, ApologyAccepted, ApologyRejected, ThirdPartyObservation, RelationshipChanged:
		return 2
	case ConflictStarted, ConflictEnded, PromiseBroken, RelationshipMilestone, FriendshipFormed, FriendshipLost, AttractionDeveloped:
		return 3
	case WorldStarted, DayStarted, DayEnded, WeatherChanged:
		return 4
	default:
		return 1
	}
}

func (b *Bus) Recent(limit int) []Event {
	b.mu.RLock()
	defer b.mu.RUnlock()
	if limit <= 0 || limit > len(b.recent) {
		limit = len(b.recent)
	}
	start := len(b.recent) - limit
	out := make([]Event, limit)
	copy(out, b.recent[start:])
	return out
}

func (b *Bus) Since(seq int64) []Event {
	b.mu.RLock()
	defer b.mu.RUnlock()
	var out []Event
	for _, ev := range b.recent {
		if ev.Sequence > seq {
			out = append(out, ev)
		}
	}
	return out
}
