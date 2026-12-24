package memory

import (
	"fmt"
	"math"
	"sort"
	"sync"
)

// Kind categorizes cognitive memory entries (Phase 5).
type Kind string

const (
	KindShortTerm Kind = "short_term"
	KindLongTerm  Kind = "long_term"
	KindEmotional Kind = "emotional"
	KindShared    Kind = "shared"
	KindSecret    Kind = "secret"
	KindFalse     Kind = "false"
)

type Entry struct {
	MemoryID        string   `json:"memory_id"`
	AgentID         string   `json:"agent_id"`
	EventID         string   `json:"event_id"`
	WorldTime       int64    `json:"world_time"`
	Kind            Kind     `json:"kind"`
	Content         string   `json:"content"`
	Participants    []string `json:"participants"`
	Importance      float64  `json:"importance"`
	EmotionStrength float64  `json:"emotion_strength"`
	Credibility     float64  `json:"credibility"`
	Strength        float64  `json:"strength"`
	LastRecalledAt  int64    `json:"last_recalled_at"`
	Source          string   `json:"source"`
}

// Store defines the Phase 5 personal memory retrieval interface.
type Store interface {
	Add(entry Entry)
	QueryRelevant(agentID string, limit int) []Entry
}

// SocialMemory is the Phase 3 working social memory record per agent.
type SocialMemory struct {
	ID            string   `json:"id"`
	OwnerID       string   `json:"owner_id"`
	EventID       string   `json:"event_id"`
	OtherAgentIDs []string `json:"other_agent_ids"`

	Type       string  `json:"type"`
	Summary    string  `json:"summary"`
	Importance float64 `json:"importance"`
	Valence    float64 `json:"valence"`    // [-1.0, 1.0]
	Confidence float64 `json:"confidence"` // [0.0, 1.0]

	CreatedAt    int64   `json:"created_at"`
	LastRecallAt int64   `json:"last_recall_at"`
	Strength     float64 `json:"strength"` // [0.0, 1.0]
}

type SocialStore struct {
	mu      sync.RWMutex
	byOwner map[string][]SocialMemory
	maxCap  int
	seq     int64
}

func NewSocialStore(maxPerAgent int) *SocialStore {
	if maxPerAgent <= 0 {
		maxPerAgent = 100
	}
	return &SocialStore{
		byOwner: make(map[string][]SocialMemory, 16),
		maxCap:  maxPerAgent,
	}
}

func (s *SocialStore) Add(m SocialMemory) SocialMemory {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	if m.ID == "" {
		m.ID = fmt.Sprintf("mem_%08d", s.seq)
	}
	if m.Strength <= 0 {
		m.Strength = 1.0
	}
	if m.Confidence <= 0 {
		m.Confidence = 1.0
	}
	list := append(s.byOwner[m.OwnerID], m)
	if len(list) > s.maxCap {
		// Evict weakest memory
		weakIdx := 0
		weakScore := list[0].Strength * (0.5 + list[0].Importance)
		for i := 1; i < len(list); i++ {
			sc := list[i].Strength * (0.5 + list[i].Importance)
			if sc < weakScore {
				weakScore = sc
				weakIdx = i
			}
		}
		list = append(list[:weakIdx], list[weakIdx+1:]...)
	}
	s.byOwner[m.OwnerID] = list
	return m
}

func (s *SocialStore) Restore(list []SocialMemory) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.byOwner = make(map[string][]SocialMemory, 16)
	for _, m := range list {
		s.byOwner[m.OwnerID] = append(s.byOwner[m.OwnerID], m)
	}
}

func (s *SocialStore) All() []SocialMemory {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var out []SocialMemory
	for _, list := range s.byOwner {
		out = append(out, list...)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt < out[j].CreatedAt })
	return out
}

func (s *SocialStore) ForAgent(ownerID string, limit int) []SocialMemory {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := s.byOwner[ownerID]
	n := len(list)
	if limit > 0 && n > limit {
		list = list[n-limit:]
	}
	out := make([]SocialMemory, len(list))
	copy(out, list)
	return out
}

func (s *SocialStore) DecayAll(simSeconds, decayPerDay float64) {
	days := simSeconds / 86400.0
	if days <= 0 || decayPerDay <= 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for owner, list := range s.byOwner {
		kept := list[:0]
		for _, m := range list {
			// Important memories decay slower
			rate := decayPerDay * (1.2 - 0.8*math.Min(1.0, m.Importance))
			m.Strength -= rate * days
			if m.Strength > 0.05 {
				kept = append(kept, m)
			}
		}
		s.byOwner[owner] = kept
	}
}

func (s *SocialStore) HasRecentType(ownerID, otherID, memType string, now, windowSec int64) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, m := range s.byOwner[ownerID] {
		if m.Type != memType {
			continue
		}
		if now-m.CreatedAt > windowSec {
			continue
		}
		for _, o := range m.OtherAgentIDs {
			if o == otherID {
				return true
			}
		}
	}
	return false
}

func (s *SocialStore) CountTypeWith(ownerID, otherID, memType string) int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	cnt := 0
	for _, m := range s.byOwner[ownerID] {
		if m.Type != memType {
			continue
		}
		for _, o := range m.OtherAgentIDs {
			if o == otherID {
				cnt++
				break
			}
		}
	}
	return cnt
}
