package privatespace

import (
	"fmt"
	"sort"
	"sync"
)

type Config struct {
	Enabled                bool  `yaml:"enabled" json:"enabled"`
	JointActivitiesEnabled bool  `yaml:"joint_activities_enabled" json:"joint_activities_enabled"`
	AllowPartnerAutoEntry  bool  `yaml:"allow_partner_auto_entry" json:"allow_partner_auto_entry"`
	VisitCooldownSeconds   int64 `yaml:"visit_cooldown_seconds" json:"visit_cooldown_seconds"`
	MaxGuestsPerHome       int   `yaml:"max_guests_per_home" json:"max_guests_per_home"`
}

func DefaultConfig() Config {
	return Config{
		Enabled:                true,
		JointActivitiesEnabled: true,
		AllowPartnerAutoEntry:  true,
		VisitCooldownSeconds:   900,
		MaxGuestsPerHome:       3,
	}
}

type AccessGrant struct {
	VisitorID string `json:"visitor_id"`
	Motive    string `json:"motive"`
	GrantedAt int64  `json:"granted_at"`
	ExpiresAt int64  `json:"expires_at"`
	Reason    string `json:"reason"`
}

type SpaceInfo struct {
	SpaceID       string                 `json:"space_id"`
	OwnerID       string                 `json:"owner_id"`
	SpaceType     string                 `json:"space_type"` // "residence" | "private_room" | "public_building"
	BasePrivacy   float64                `json:"base_privacy"`
	Occupants     map[string]bool        `json:"occupants"`
	AllowedGuests map[string]AccessGrant `json:"allowed_guests"`
	RevokedGuests map[string]int64       `json:"revoked_guests"`
}

type VisitRequestInput struct {
	SpaceID          string
	VisitorID        string
	Motive           string // "social" | "romantic" | "psychsexual"
	Hour             int
	WorldTime        int64
	OwnerIndoors     bool
	OwnerBuildingID  string
	OwnerSleeping    bool
	OwnerEnergy      float64
	OwnerSolitude    float64
	OwnerShameBroken bool
	HostTrust        float64 // [-100, 100]
	HostAffection    float64 // [-100, 100]
	HostAgreeable    float64 // [0, 1]
	IsPartner        bool
	BoundaryBlocked  bool
	ConflictBlocked  bool
}

type VisitDecision struct {
	Allowed bool   `json:"allowed"`
	Outcome string `json:"outcome"` // "accepted" | "rejected" | "owner_absent" | "revoked" | "full"
	Reason  string `json:"reason"`
}

type VisitLogEntry struct {
	WorldTime int64  `json:"world_time"`
	SpaceID   string `json:"space_id"`
	OwnerID   string `json:"owner_id"`
	VisitorID string `json:"visitor_id"`
	Motive    string `json:"motive"`
	Outcome   string `json:"outcome"`
	Reason    string `json:"reason"`
}

type Manager struct {
	mu         sync.RWMutex
	Cfg        Config
	spaces     map[string]*SpaceInfo
	byOwner    map[string]string
	sessions   map[string]*VisitSession
	sessionSeq int64
	logs       []VisitLogEntry
	maxLogs    int
}

func NewManager(cfg Config) *Manager {
	if cfg.VisitCooldownSeconds <= 0 {
		cfg.VisitCooldownSeconds = 900
	}
	if cfg.MaxGuestsPerHome <= 0 {
		cfg.MaxGuestsPerHome = 3
	}
	return &Manager{
		Cfg:      cfg,
		spaces:   make(map[string]*SpaceInfo),
		byOwner:  make(map[string]string),
		sessions: make(map[string]*VisitSession),
		maxLogs:  500,
	}
}

func (m *Manager) RegisterSpace(spaceID, ownerID, spaceType string, basePrivacy float64) {
	if m == nil || spaceID == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.spaces[spaceID] = &SpaceInfo{
		SpaceID:       spaceID,
		OwnerID:       ownerID,
		SpaceType:     spaceType,
		BasePrivacy:   basePrivacy,
		Occupants:     make(map[string]bool),
		AllowedGuests: make(map[string]AccessGrant),
		RevokedGuests: make(map[string]int64),
	}
	if ownerID != "" {
		m.byOwner[ownerID] = spaceID
	}
}

func (m *Manager) IsResidence(spaceID string) bool {
	if m == nil {
		return false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	sp, ok := m.spaces[spaceID]
	return ok && (sp.SpaceType == "residence" || sp.SpaceType == "private_room")
}

func (m *Manager) SpaceForOwner(ownerID string) (string, bool) {
	if m == nil {
		return "", false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	sid, ok := m.byOwner[ownerID]
	return sid, ok
}

func (m *Manager) EnterSpace(spaceID, agentID string) {
	if m == nil || spaceID == "" || agentID == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if sp, ok := m.spaces[spaceID]; ok {
		sp.Occupants[agentID] = true
	}
}

func (m *Manager) LeaveSpace(spaceID, agentID string) {
	if m == nil || spaceID == "" || agentID == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if sp, ok := m.spaces[spaceID]; ok {
		delete(sp.Occupants, agentID)
	}
}

func (m *Manager) IsOccupant(spaceID, agentID string) bool {
	if m == nil {
		return false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	if sp, ok := m.spaces[spaceID]; ok {
		return sp.Occupants[agentID]
	}
	return false
}

// OwnerOf returns the owner ID of a registered space.
func (m *Manager) OwnerOf(spaceID string) (string, bool) {
	if m == nil {
		return "", false
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	if sp, ok := m.spaces[spaceID]; ok && sp.OwnerID != "" {
		return sp.OwnerID, true
	}
	return "", false
}

// HasValidAccess checks whether agentID is the owner or holds a non-revoked, non-expired guest grant.
func (m *Manager) HasValidAccess(spaceID, agentID string, now int64) bool {
	if m == nil || !m.Cfg.Enabled {
		return true
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	sp, ok := m.spaces[spaceID]
	if !ok {
		return false
	}
	if sp.OwnerID == agentID {
		return true
	}
	if sp.RevokedGuests[agentID] > 0 {
		return false
	}
	if g, has := sp.AllowedGuests[agentID]; has && (g.ExpiresAt == 0 || now <= g.ExpiresAt) {
		return true
	}
	return false
}

// EvaluateVisitRequest independently determines whether a host allows a visitor into their private space.
// Spatial access permission is strictly decoupled from intimate/psychsexual consent.
func (m *Manager) EvaluateVisitRequest(in VisitRequestInput) VisitDecision {
	if m == nil || !m.Cfg.Enabled {
		return VisitDecision{Allowed: true, Outcome: "accepted", Reason: "private_space_disabled"}
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	sp, ok := m.spaces[in.SpaceID]
	if !ok {
		return VisitDecision{Allowed: false, Outcome: "unknown_space", Reason: "未知私人空间"}
	}

	var dec VisitDecision
	switch {
	case in.VisitorID == sp.OwnerID:
		dec = VisitDecision{Allowed: true, Outcome: "accepted", Reason: "住宅主人回家"}
	case sp.RevokedGuests[in.VisitorID] > 0:
		dec = VisitDecision{Allowed: false, Outcome: "revoked", Reason: "访问权限已被主人撤销"}
	case !in.OwnerIndoors || in.OwnerBuildingID != in.SpaceID:
		dec = VisitDecision{Allowed: false, Outcome: "owner_absent", Reason: "主人不在家中"}
	case len(sp.Occupants) >= m.Cfg.MaxGuestsPerHome+1:
		dec = VisitDecision{Allowed: false, Outcome: "full", Reason: "室内人数已满"}
	case in.OwnerSleeping || ((in.Hour >= 23 || in.Hour < 6) && !in.IsPartner):
		dec = VisitDecision{Allowed: false, Outcome: "rejected", Reason: "主人正在休息或深夜不便接待"}
	case in.OwnerEnergy < 0.18 || in.OwnerSolitude < 0.18:
		dec = VisitDecision{Allowed: false, Outcome: "rejected", Reason: "主人精力不足或需要独处"}
	case in.OwnerShameBroken:
		dec = VisitDecision{Allowed: false, Outcome: "rejected", Reason: "主人情绪防备，暂不接待来客"}
	case in.BoundaryBlocked || in.ConflictBlocked || in.HostAffection < -20:
		dec = VisitDecision{Allowed: false, Outcome: "rejected", Reason: "双方存在边界冲突或关系疏远"}
	default:
		if g, hasGrant := sp.AllowedGuests[in.VisitorID]; hasGrant && (g.ExpiresAt == 0 || in.WorldTime <= g.ExpiresAt) {
			dec = VisitDecision{Allowed: true, Outcome: "accepted", Reason: "已有有效访问许可"}
			break
		}
		if in.IsPartner && m.Cfg.AllowPartnerAutoEntry {
			dec = VisitDecision{Allowed: true, Outcome: "accepted", Reason: "伴侣自动获得入户许可"}
			break
		}
		score := 0.28 + (in.HostTrust/100.0)*0.35 + (in.HostAffection/100.0)*0.25 + in.HostAgreeable*0.15
		if in.Motive == "psychsexual" && in.HostTrust < 50 {
			score -= 0.18
		}
		if score >= 0.42 {
			dec = VisitDecision{Allowed: true, Outcome: "accepted", Reason: "主人同意邀请进入"}
		} else {
			dec = VisitDecision{Allowed: false, Outcome: "rejected", Reason: "信任或好感尚不足以允许进入私人住宅"}
		}
	}

	if dec.Allowed && in.VisitorID != sp.OwnerID {
		sp.AllowedGuests[in.VisitorID] = AccessGrant{
			VisitorID: in.VisitorID,
			Motive:    in.Motive,
			GrantedAt: in.WorldTime,
			ExpiresAt: in.WorldTime + 7200,
			Reason:    dec.Reason,
		}
	}

	m.appendLogLocked(VisitLogEntry{
		WorldTime: in.WorldTime,
		SpaceID:   in.SpaceID,
		OwnerID:   sp.OwnerID,
		VisitorID: in.VisitorID,
		Motive:    in.Motive,
		Outcome:   dec.Outcome,
		Reason:    dec.Reason,
	})
	return dec
}

// RevokeAccess revokes a guest's permission to enter or stay in owner's space.
// Returns true if the guest is currently inside the space and should be asked to leave.
func (m *Manager) RevokeAccess(spaceID, visitorID, reason string, now int64) (wasInside bool) {
	if m == nil {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	sp, ok := m.spaces[spaceID]
	if !ok {
		return false
	}
	delete(sp.AllowedGuests, visitorID)
	sp.RevokedGuests[visitorID] = now
	wasInside = sp.Occupants[visitorID]
	if wasInside {
		delete(sp.Occupants, visitorID)
	}
	m.appendLogLocked(VisitLogEntry{
		WorldTime: now,
		SpaceID:   spaceID,
		OwnerID:   sp.OwnerID,
		VisitorID: visitorID,
		Motive:    "revoke",
		Outcome:   "revoked",
		Reason:    reason,
	})
	return wasInside
}

// ClearRevocation lifts a prior revocation (e.g., after conflict repair/apology).
func (m *Manager) ClearRevocation(spaceID, visitorID string) {
	if m == nil {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if sp, ok := m.spaces[spaceID]; ok {
		delete(sp.RevokedGuests, visitorID)
	}
}

func (m *Manager) appendLogLocked(entry VisitLogEntry) {
	m.logs = append(m.logs, entry)
	if len(m.logs) > m.maxLogs {
		m.logs = m.logs[len(m.logs)-m.maxLogs:]
	}
}

func (m *Manager) RecentLogs(limit int) []VisitLogEntry {
	if m == nil {
		return nil
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	if limit <= 0 || limit > len(m.logs) {
		limit = len(m.logs)
	}
	out := make([]VisitLogEntry, limit)
	copy(out, m.logs[len(m.logs)-limit:])
	return out
}

func (m *Manager) Snapshot() map[string]any {
	if m == nil {
		return nil
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	ids := make([]string, 0, len(m.spaces))
	for id := range m.spaces {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	list := make([]*SpaceInfo, 0, len(ids))
	for _, id := range ids {
		sp := m.spaces[id]
		cp := *sp
		list = append(list, &cp)
	}
	return map[string]any{
		"enabled":          m.Cfg.Enabled,
		"joint_activities": m.Cfg.JointActivitiesEnabled,
		"spaces":           list,
		"recent_sessions":  m.RecentSessions(20),
		"recent_logs":      m.logs,
		"count":            fmt.Sprintf("%d", len(list)),
	}
}
