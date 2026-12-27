package living

import (
	"fmt"
	"math"
	"sort"
	"sync"
)

type LivingMode string

const (
	ModeIndependent     LivingMode = "independent"
	ModePartnerVisiting LivingMode = "partner_visiting"
	ModeSleepover       LivingMode = "sleepover"
	ModeCohabiting      LivingMode = "cohabiting"
	ModeSeparated       LivingMode = "separated"
)

type Config struct {
	Enabled                  bool    `yaml:"enabled" json:"enabled"`
	MinTrustForSleepover     float64 `yaml:"min_trust_for_sleepover" json:"min_trust_for_sleepover"`
	MinTrustForCohabitation  float64 `yaml:"min_trust_for_cohabitation" json:"min_trust_for_cohabitation"`
	MinInteractionsForCohab  int     `yaml:"min_interactions_for_cohab" json:"min_interactions_for_cohab"`
	ExpectationGapThreshold  float64 `yaml:"expectation_gap_threshold" json:"expectation_gap_threshold"`
}

func DefaultConfig() Config {
	return Config{
		Enabled:                 true,
		MinTrustForSleepover:    0.60,
		MinTrustForCohabitation: 0.75,
		MinInteractionsForCohab: 3,
		ExpectationGapThreshold: 0.45,
	}
}

type LivingAgreement struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"` // "sleepover" | "shared_dinner" | "cohabitation"
	CreatedAt int64  `json:"created_at"`
	Active    bool   `json:"active"`
}

type LivingHistoryEntry struct {
	WorldTime      int64      `json:"world_time"`
	FromMode       LivingMode `json:"from_mode"`
	ToMode         LivingMode `json:"to_mode"`
	Reason         string     `json:"reason"`
	InitiatorID    string     `json:"initiator_id"`
	ResponderID    string     `json:"responder_id"`
	ExpectationGap float64    `json:"expectation_gap,omitempty"`
}

type Arrangement struct {
	PairKey           string               `json:"pair_key"`
	AgentA            string               `json:"agent_a"`
	AgentB            string               `json:"agent_b"`
	Mode              LivingMode           `json:"mode"`
	SharedHomeID      string               `json:"shared_home_id,omitempty"`
	RomanticConfirmed bool                 `json:"romantic_confirmed"`
	SexualRelation    bool                 `json:"sexual_relation"`
	AttachmentScore   float64              `json:"attachment_score"`
	CommitmentLevel   float64              `json:"commitment_level"`
	ExpectationGap    float64              `json:"expectation_gap"`
	Agreements        []LivingAgreement    `json:"agreements,omitempty"`
	History           []LivingHistoryEntry `json:"history,omitempty"`
	UpdatedAt         int64                `json:"updated_at"`
}

type TransitionInput struct {
	InitiatorID       string
	ResponderID       string
	TargetMode        LivingMode
	ProposedHomeID    string
	WorldTime         int64
	InitiatorTrust    float64 // [0, 1]
	ResponderTrust    float64 // [0, 1]
	RomanticConfirmed bool
	SexualRelation    bool
	AttachmentScore   float64
	CommitmentLevel   float64
	SharedIntCount    int
	HasConflict       bool
	InitiatorAgrees   bool
	ResponderAgrees   bool
	Reason            string
}

type TransitionDecision struct {
	Accepted bool       `json:"accepted"`
	NewMode  LivingMode `json:"new_mode"`
	Reason   string     `json:"reason"`
}

type PersistedState struct {
	Arrangements map[string]*Arrangement `json:"arrangements"`
}

type Manager struct {
	mu           sync.RWMutex
	Cfg          Config
	arrangements map[string]*Arrangement
}

func NewManager(cfg Config) *Manager {
	if cfg.MinTrustForSleepover <= 0 {
		cfg.MinTrustForSleepover = 0.60
	}
	if cfg.MinTrustForCohabitation <= 0 {
		cfg.MinTrustForCohabitation = 0.75
	}
	if cfg.MinInteractionsForCohab <= 0 {
		cfg.MinInteractionsForCohab = 3
	}
	if cfg.ExpectationGapThreshold <= 0 {
		cfg.ExpectationGapThreshold = 0.45
	}
	return &Manager{
		Cfg:          cfg,
		arrangements: make(map[string]*Arrangement),
	}
}

func PairKey(a, b string) string {
	if a > b {
		a, b = b, a
	}
	return a + "<->" + b
}

func (m *Manager) getOrCreateLocked(a, b string) *Arrangement {
	if a > b {
		a, b = b, a
	}
	k := a + "<->" + b
	arr, ok := m.arrangements[k]
	if !ok {
		arr = &Arrangement{
			PairKey: k,
			AgentA:  a,
			AgentB:  b,
			Mode:    ModeIndependent,
		}
		m.arrangements[k] = arr
	}
	return arr
}

// SyncDimensions updates decoupled relationship dimensions without altering living mode.
func (m *Manager) SyncDimensions(a, b string, romantic, sexual bool, attachment, commitment float64, now int64) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	arr := m.getOrCreateLocked(a, b)
	arr.RomanticConfirmed = romantic
	arr.SexualRelation = sexual
	arr.AttachmentScore = math.Max(0, math.Min(1, attachment))
	arr.CommitmentLevel = math.Max(0, math.Min(1, commitment))
	arr.UpdatedAt = now
}

// RequestTransition evaluates a bilateral living arrangement transition.
// Never creates cohabitation/sleepover from a single interaction without mutual readiness & agreement.
func (m *Manager) RequestTransition(in TransitionInput) TransitionDecision {
	if m == nil || !m.Cfg.Enabled {
		return TransitionDecision{Accepted: false, NewMode: ModeIndependent, Reason: "living_arrangement_disabled"}
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	arr := m.getOrCreateLocked(in.InitiatorID, in.ResponderID)
	arr.RomanticConfirmed = in.RomanticConfirmed
	arr.SexualRelation = in.SexualRelation
	arr.AttachmentScore = in.AttachmentScore
	arr.CommitmentLevel = in.CommitmentLevel

	// Unilateral separation or restoring independence is always allowed
	if in.TargetMode == ModeSeparated || in.TargetMode == ModeIndependent {
		if !in.InitiatorAgrees && !in.ResponderAgrees {
			return TransitionDecision{Accepted: false, NewMode: arr.Mode, Reason: "no_party_requested_separation"}
		}
		prev := arr.Mode
		arr.Mode = in.TargetMode
		arr.SharedHomeID = ""
		arr.UpdatedAt = in.WorldTime
		for i := range arr.Agreements {
			arr.Agreements[i].Active = false
		}
		arr.History = append(arr.History, LivingHistoryEntry{
			WorldTime:      in.WorldTime,
			FromMode:       prev,
			ToMode:         in.TargetMode,
			Reason:         in.Reason,
			InitiatorID:    in.InitiatorID,
			ResponderID:    in.ResponderID,
			ExpectationGap: arr.ExpectationGap,
		})
		return TransitionDecision{Accepted: true, NewMode: in.TargetMode, Reason: in.Reason}
	}

	if !in.InitiatorAgrees || !in.ResponderAgrees {
		return TransitionDecision{Accepted: false, NewMode: arr.Mode, Reason: "双方未达成共同同意"}
	}
	if in.HasConflict {
		return TransitionDecision{Accepted: false, NewMode: arr.Mode, Reason: "存在未化解冲突，暂不升级居住安排"}
	}

	switch in.TargetMode {
	case ModePartnerVisiting:
		if in.SharedIntCount < 2 {
			return TransitionDecision{Accepted: false, NewMode: arr.Mode, Reason: "互动积累不足，不因单次互动自动建立"}
		}
	case ModeSleepover:
		if in.SharedIntCount < 2 {
			return TransitionDecision{Accepted: false, NewMode: arr.Mode, Reason: "互动积累不足，无法留宿"}
		}
		if in.InitiatorTrust < m.Cfg.MinTrustForSleepover || in.ResponderTrust < m.Cfg.MinTrustForSleepover {
			return TransitionDecision{Accepted: false, NewMode: arr.Mode, Reason: "双方信任度未达到留宿门槛"}
		}
	case ModeCohabiting:
		if in.SharedIntCount < m.Cfg.MinInteractionsForCohab {
			return TransitionDecision{Accepted: false, NewMode: arr.Mode, Reason: "共同经历不足，不能因单次互动同居"}
		}
		if !in.RomanticConfirmed && in.CommitmentLevel < 0.65 {
			return TransitionDecision{Accepted: false, NewMode: arr.Mode, Reason: "尚未建立正式伴侣关系或足够承诺"}
		}
		if in.InitiatorTrust < m.Cfg.MinTrustForCohabitation || in.ResponderTrust < m.Cfg.MinTrustForCohabitation {
			return TransitionDecision{Accepted: false, NewMode: arr.Mode, Reason: "双方信任度未达到共同生活门槛"}
		}
	}

	prev := arr.Mode
	arr.Mode = in.TargetMode
	if in.TargetMode == ModeSleepover || in.TargetMode == ModeCohabiting {
		arr.SharedHomeID = in.ProposedHomeID
	}
	arr.UpdatedAt = in.WorldTime
	arr.History = append(arr.History, LivingHistoryEntry{
		WorldTime:   in.WorldTime,
		FromMode:    prev,
		ToMode:      in.TargetMode,
		Reason:      in.Reason,
		InitiatorID: in.InitiatorID,
		ResponderID: in.ResponderID,
	})
	return TransitionDecision{Accepted: true, NewMode: in.TargetMode, Reason: in.Reason}
}

// AddAgreement records an explicit bilateral living/relationship agreement.
func (m *Manager) AddAgreement(a, b, kind string, now int64) {
	if m == nil || !m.Cfg.Enabled {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	arr := m.getOrCreateLocked(a, b)
	arr.Agreements = append(arr.Agreements, LivingAgreement{
		ID:        fmt.Sprintf("agr_%d_%d", now, len(arr.Agreements)+1),
		Kind:      kind,
		CreatedAt: now,
		Active:    true,
	})
	arr.UpdatedAt = now
}

// RecordExpectationGap records a broken agreement or unmet expectation; if it exceeds threshold,
// triggers temporary separation (ModeSeparated).
func (m *Manager) RecordExpectationGap(a, b string, delta float64, reason string, now int64) (separated bool, gap float64) {
	if m == nil || !m.Cfg.Enabled {
		return false, 0
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	arr := m.getOrCreateLocked(a, b)
	arr.ExpectationGap = math.Max(0, math.Min(1, arr.ExpectationGap+delta))
	arr.UpdatedAt = now
	if arr.ExpectationGap >= m.Cfg.ExpectationGapThreshold && (arr.Mode == ModeCohabiting || arr.Mode == ModeSleepover) {
		prev := arr.Mode
		arr.Mode = ModeSeparated
		arr.SharedHomeID = ""
		arr.History = append(arr.History, LivingHistoryEntry{
			WorldTime:      now,
			FromMode:       prev,
			ToMode:         ModeSeparated,
			Reason:         reason,
			InitiatorID:    a,
			ResponderID:    b,
			ExpectationGap: arr.ExpectationGap,
		})
		return true, arr.ExpectationGap
	}
	return false, arr.ExpectationGap
}

func (m *Manager) EffectiveHomeFor(agentID string) (homeID string, partnerID string, mode LivingMode, ok bool) {
	if m == nil || !m.Cfg.Enabled {
		return "", "", ModeIndependent, false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, arr := range m.arrangements {
		if arr == nil || (arr.AgentA != agentID && arr.AgentB != agentID) {
			continue
		}
		if (arr.Mode == ModeCohabiting || arr.Mode == ModeSleepover) && arr.SharedHomeID != "" {
			other := arr.AgentB
			if other == agentID {
				other = arr.AgentA
			}
			return arr.SharedHomeID, other, arr.Mode, true
		}
	}
	return "", "", ModeIndependent, false
}

func (m *Manager) ForAgent(agentID string) []*Arrangement {
	if m == nil {
		return nil
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*Arrangement
	for _, arr := range m.arrangements {
		if arr != nil && (arr.AgentA == agentID || arr.AgentB == agentID) {
			cp := *arr
			out = append(out, &cp)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UpdatedAt > out[j].UpdatedAt })
	return out
}

func (m *Manager) SnapshotState() PersistedState {
	if m == nil {
		return PersistedState{}
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	return PersistedState{Arrangements: m.arrangements}
}

func (m *Manager) RestoreState(ps PersistedState) {
	if m == nil || ps.Arrangements == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.arrangements = ps.Arrangements
}
