package relationship

import (
	"fmt"
	"math"
	"sort"
	"sync"

	"between-mountains/engine/internal/config"
)

// Relationship represents a directed social tie from SourceID to TargetID (Phase 3).
type Relationship struct {
	ID       string `json:"id"`
	SourceID string `json:"source_id"`
	TargetID string `json:"target_id"`

	// Signed [-100, 100]
	Affection float64 `json:"affection"`
	Trust     float64 `json:"trust"`
	Respect   float64 `json:"respect"`

	// Unsigned [0, 100]
	Attraction  float64 `json:"attraction"`
	Dependence  float64 `json:"dependence"`
	Jealousy    float64 `json:"jealousy"`
	Fear        float64 `json:"fear"`
	Guilt       float64 `json:"guilt"`
	Familiarity float64 `json:"familiarity"`
	Interest    float64 `json:"interest"`

	// Phase 3.6B-2 Long-Term Multi-Dimensional Evaluation & Trust Facets [0, 1]
	Disappointment           float64 `json:"disappointment"`
	Resentment               float64 `json:"resentment"`
	EmotionalSafety          float64 `json:"emotional_safety"`
	RelationshipSatisfaction float64 `json:"relationship_satisfaction"`
	Avoidance                float64 `json:"avoidance"`
	PerceivedReciprocity     float64 `json:"perceived_reciprocity"`
	BenevolenceTrust         float64 `json:"benevolence_trust"`
	CompetenceTrust          float64 `json:"competence_trust"`
	ReliabilityTrust         float64 `json:"reliability_trust"`
	Degraded                 bool    `json:"degraded,omitempty"`
	Terminated               bool    `json:"terminated,omitempty"`
	TerminationReason        string  `json:"termination_reason,omitempty"`

	FirstMetAt       int64 `json:"first_met_at"`
	LastContactAt    int64 `json:"last_contact_at"`
	LastPositiveAt   int64 `json:"last_positive_at"`
	LastNegativeAt   int64 `json:"last_negative_at"`
	InteractionCount int   `json:"interaction_count"`
	PositiveCount    int   `json:"positive_count"`
	NegativeCount    int   `json:"negative_count"`

	DailyMinorGain float64 `json:"daily_minor_gain"`
	LastMinorDay   int     `json:"last_minor_day"`

	Labels               []string `json:"labels"`
	SubjectiveImpression string   `json:"subjective_impression"`
	Version              uint64   `json:"version"`
}

type RelationshipDelta struct {
	EventID   string  `json:"event_id"`
	SourceID  string  `json:"source_id"`
	TargetID  string  `json:"target_id"`
	Dimension string  `json:"dimension"`
	OldValue  float64 `json:"old_value"`
	NewValue  float64 `json:"new_value"`
	Delta     float64 `json:"delta"`
	Reason    string  `json:"reason"`
	WorldTime int64   `json:"world_time"`
}

type DailySnapshot struct {
	Day          int     `json:"day"`
	SourceID     string  `json:"source_id"`
	TargetID     string  `json:"target_id"`
	Affection    float64 `json:"affection"`
	Trust        float64 `json:"trust"`
	Respect      float64 `json:"respect"`
	Attraction   float64 `json:"attraction"`
	Familiarity  float64 `json:"familiarity"`
	Jealousy     float64 `json:"jealousy"`
}

type NetworkStats struct {
	TotalRelationships   int            `json:"total_relationships"`
	KnownPairs           int            `json:"known_pairs"`
	FriendEdges          int            `json:"friend_edges"`
	MutualFriendPairs    int            `json:"mutual_friend_pairs"`
	OneSidedAffection    int            `json:"one_sided_affection"`
	ConflictEdges        int            `json:"conflict_edges"`
	IsolatedAgents       []string       `json:"isolated_agents"`
	AvgFamiliarity       float64        `json:"avg_familiarity"`
	AvgTrust             float64        `json:"avg_trust"`
	NetworkDensity       float64        `json:"network_density"`
	Clusters             [][]string     `json:"clusters"`
	FriendCountsByAgent  map[string]int `json:"friend_counts_by_agent"`
}

type Store interface {
	Get(sourceID, targetID string) (Relationship, bool)
	Set(rel Relationship)
}

type Manager struct {
	mu           sync.RWMutex
	rels         map[string]*Relationship
	history      []RelationshipDelta
	dailySnaps   []DailySnapshot
	seenDeltaKey map[string]bool
	cfg          config.SocialConfig
}

func keyOf(src, dst string) string {
	return src + "->" + dst
}

func NewManager(agentIDs []string, cfg config.SocialConfig) *Manager {
	m := &Manager{
		rels:         make(map[string]*Relationship, len(agentIDs)*len(agentIDs)),
		seenDeltaKey: make(map[string]bool, 512),
		cfg:          cfg,
	}
	m.EnsureAgents(agentIDs)
	return m
}

func (m *Manager) EnsureAgents(agentIDs []string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range agentIDs {
		for _, t := range agentIDs {
			if s == t {
				continue
			}
			k := keyOf(s, t)
			if _, ok := m.rels[k]; !ok {
				m.rels[k] = &Relationship{
					ID:                       k,
					SourceID:                 s,
					TargetID:                 t,
					Labels:                   []string{"Unknown"},
					EmotionalSafety:          0.50,
					RelationshipSatisfaction: 0.50,
					PerceivedReciprocity:     0.50,
					BenevolenceTrust:         0.50,
					CompetenceTrust:          0.50,
					ReliabilityTrust:         0.50,
				}
			}
		}
	}
}

// RemoveAgent removes all directed relationships involving agentID.
func (m *Manager) RemoveAgent(agentID string) {
	if agentID == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, r := range m.rels {
		if r.SourceID == agentID || r.TargetID == agentID {
			delete(m.rels, k)
		}
	}
}

func (m *Manager) Get(sourceID, targetID string) (Relationship, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	r, ok := m.rels[keyOf(sourceID, targetID)]
	if !ok {
		return Relationship{}, false
	}
	cp := *r
	cp.Labels = append([]string(nil), r.Labels...)
	return cp, true
}

func (m *Manager) Set(rel Relationship) {
	if rel.SourceID == rel.TargetID || rel.SourceID == "" || rel.TargetID == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if rel.ID == "" {
		rel.ID = keyOf(rel.SourceID, rel.TargetID)
	}
	clampRel(&rel, m.cfg)
	cp := rel
	cp.Labels = append([]string(nil), rel.Labels...)
	m.rels[rel.ID] = &cp
}

func (m *Manager) All() []Relationship {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]Relationship, 0, len(m.rels))
	for _, r := range m.rels {
		cp := *r
		cp.Labels = append([]string(nil), r.Labels...)
		out = append(out, cp)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (m *Manager) ForAgent(sourceID string) []Relationship {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []Relationship
	for _, r := range m.rels {
		if r.SourceID == sourceID {
			cp := *r
			cp.Labels = append([]string(nil), r.Labels...)
			out = append(out, cp)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (m *Manager) HistoryForPair(sourceID, targetID string) []RelationshipDelta {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []RelationshipDelta
	for _, d := range m.history {
		if (d.SourceID == sourceID && d.TargetID == targetID) ||
			(d.SourceID == targetID && d.TargetID == sourceID) {
			out = append(out, d)
		}
	}
	return out
}

func (m *Manager) AllHistory() []RelationshipDelta {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]RelationshipDelta, len(m.history))
	copy(out, m.history)
	return out
}

func (m *Manager) RecordDailySnapshot(day int) []DailySnapshot {
	m.mu.Lock()
	defer m.mu.Unlock()
	var batch []DailySnapshot
	for _, r := range m.rels {
		if r.FirstMetAt == 0 {
			continue
		}
		sn := DailySnapshot{
			Day:         day,
			SourceID:    r.SourceID,
			TargetID:    r.TargetID,
			Affection:   r.Affection,
			Trust:       r.Trust,
			Respect:     r.Respect,
			Attraction:  r.Attraction,
			Familiarity: r.Familiarity,
			Jealousy:    r.Jealousy,
		}
		m.dailySnaps = append(m.dailySnaps, sn)
		batch = append(batch, sn)
	}
	return batch
}

func (m *Manager) DailySnapshotsForPair(sourceID, targetID string) []DailySnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []DailySnapshot
	for _, s := range m.dailySnaps {
		if (s.SourceID == sourceID && s.TargetID == targetID) ||
			(s.SourceID == targetID && s.TargetID == sourceID) {
			out = append(out, s)
		}
	}
	return out
}

func (m *Manager) TotalChangesCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.history)
}

// MarkContact updates FirstMetAt/LastContactAt and returns true if this is a FirstMeeting.
func (m *Manager) MarkContact(sourceID, targetID string, worldTime int64, positive bool, negative bool, impression string) bool {
	if sourceID == targetID {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.rels[keyOf(sourceID, targetID)]
	if !ok {
		r = &Relationship{ID: keyOf(sourceID, targetID), SourceID: sourceID, TargetID: targetID, Labels: []string{"Unknown"}}
		m.rels[r.ID] = r
	}
	firstMet := r.FirstMetAt == 0
	if firstMet {
		r.FirstMetAt = worldTime
	}
	r.LastContactAt = worldTime
	r.InteractionCount++
	if positive {
		r.PositiveCount++
		r.LastPositiveAt = worldTime
	}
	if negative {
		r.NegativeCount++
		r.LastNegativeAt = worldTime
	}
	if impression != "" {
		r.SubjectiveImpression = impression
	}
	r.Version++
	m.refreshLabelsLocked(sourceID, targetID, worldTime)
	return firstMet
}

// ApplyDelta applies a directed relationship change with idempotency, saturation,
// diminishing returns, daily minor cap, and bounds checking.
func (m *Manager) ApplyDelta(
	eventID, sourceID, targetID, dimension string,
	rawDelta float64,
	isMinor bool,
	reason string,
	worldTime int64,
) (RelationshipDelta, bool) {
	if sourceID == targetID || math.IsNaN(rawDelta) || math.IsInf(rawDelta, 0) || rawDelta == 0 {
		return RelationshipDelta{}, false
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	idemKey := fmt.Sprintf("%s|%s|%s|%s", eventID, sourceID, targetID, dimension)
	if eventID != "" && m.seenDeltaKey[idemKey] {
		return RelationshipDelta{}, false
	}

	r, ok := m.rels[keyOf(sourceID, targetID)]
	if !ok {
		r = &Relationship{ID: keyOf(sourceID, targetID), SourceID: sourceID, TargetID: targetID, Labels: []string{"Unknown"}}
		m.rels[r.ID] = r
	}

	day := int(worldTime/86400) + 1
	if r.LastMinorDay != day {
		r.LastMinorDay = day
		r.DailyMinorGain = 0
	}

	oldVal := getDim(r, dimension)
	adjDelta := rawDelta

	// High-intimacy growth saturation for positive signed/familiarity dimensions
	if adjDelta > 0 && (dimension == "affection" || dimension == "trust" || dimension == "respect" || dimension == "familiarity") {
		sat := 1.0 - (math.Max(0, oldVal)/100.0)*0.85
		if sat < 0.05 {
			sat = 0.05
		}
		adjDelta *= sat
		// Routine small-talk cannot endlessly farm affection/trust above 65 or restore damaged trust
		if isMinor || reason == "日常闲聊" || reason == "轻松交谈" {
			if oldVal >= 75 && adjDelta > 0.02 {
				adjDelta = 0.02
			} else if oldVal >= 65 && adjDelta > 0.15 {
				adjDelta = 0.15
			}
			if dimension == "trust" && (r.ReliabilityTrust < 0.35 || r.Resentment > 0.45) && oldVal < 0 {
				return RelationshipDelta{}, false
			}
		}
	}

	// Daily minor cap prevents farming friendliness via 100 greetings in one day
	if isMinor && adjDelta > 0 {
		capVal := m.cfg.Social.Relationships.DailyMinorCap
		if capVal <= 0 {
			capVal = 12.0
		}
		if r.DailyMinorGain >= capVal {
			return RelationshipDelta{}, false
		}
		if r.DailyMinorGain+adjDelta > capVal {
			adjDelta = capVal - r.DailyMinorGain
		}
		r.DailyMinorGain += adjDelta
	}

	newVal := clampDim(dimension, oldVal+adjDelta, m.cfg)
	actualDelta := newVal - oldVal
	if math.Abs(actualDelta) < 0.001 {
		return RelationshipDelta{}, false
	}

	setDim(r, dimension, newVal)
	r.Version++
	if eventID != "" {
		m.seenDeltaKey[idemKey] = true
	}

	rd := RelationshipDelta{
		EventID:   eventID,
		SourceID:  sourceID,
		TargetID:  targetID,
		Dimension: dimension,
		OldValue:  math.Round(oldVal*100) / 100,
		NewValue:  math.Round(newVal*100) / 100,
		Delta:     math.Round(actualDelta*100) / 100,
		Reason:    reason,
		WorldTime: worldTime,
	}
	m.history = append(m.history, rd)
	if len(m.history) > 10000 {
		m.history = m.history[len(m.history)-10000:]
	}
	m.refreshLabelsLocked(sourceID, targetID, worldTime)
	return rd, true
}

// DecayAll applies world-time-based natural decay (independent of FPS/speed).
func (m *Manager) DecayAll(simSeconds float64, worldTime int64) {
	days := simSeconds / 86400.0
	if days <= 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	rc := m.cfg.Social.Relationships
	for _, r := range m.rels {
		if r.FirstMetAt == 0 {
			continue
		}
		// Familiarity decays slowly if no recent contact
		if worldTime-r.LastContactAt > 86400 {
			r.Familiarity = math.Max(0, r.Familiarity-rc.DecayFamiliarityPerDay*days)
		}
		// Affection slowly drifts toward 0 (neutral baseline)
		if r.Affection > 0 {
			r.Affection = math.Max(0, r.Affection-rc.DecayAffectionPerDay*days)
		} else if r.Affection < 0 {
			r.Affection = math.Min(0, r.Affection+rc.DecayAffectionPerDay*0.6*days)
		}
		// Short-term jealousy/fear fade faster than deep distrust
		if r.Jealousy > 0 {
			r.Jealousy = math.Max(0, r.Jealousy-rc.DecayJealousyPerDay*days)
		}
		if r.Fear > 0 {
			r.Fear = math.Max(0, r.Fear-rc.DecayJealousyPerDay*days)
		}
		if r.Trust < 0 {
			r.Trust = math.Min(0, r.Trust+rc.DecayTrustPerDay*days)
		}
		if r.Guilt > 0 {
			r.Guilt = math.Max(0, r.Guilt-rc.DecayGuiltPerDay*days)
		}
		clampRel(r, m.cfg)
	}
	for _, r := range m.rels {
		if r.FirstMetAt > 0 {
			m.refreshLabelsLocked(r.SourceID, r.TargetID, worldTime)
		}
	}
}

func (m *Manager) refreshLabelsLocked(src, dst string, now int64) {
	r, ok := m.rels[keyOf(src, dst)]
	if !ok {
		return
	}
	rev := m.rels[keyOf(dst, src)]
	r.Labels = deriveLabels(r, rev, now, m.cfg)
	if rev != nil && rev.FirstMetAt > 0 {
		rev.Labels = deriveLabels(rev, r, now, m.cfg)
	}
}

func hasLabel(labels []string, target string) bool {
	for _, l := range labels {
		if l == target {
			return true
		}
	}
	return false
}

func deriveLabels(r, rev *Relationship, now int64, cfg config.SocialConfig) []string {
	if r.FirstMetAt == 0 {
		return []string{"Unknown"}
	}
	lt := cfg.Social.LabelThresholds
	h := lt.Hysteresis
	if h <= 0 {
		h = 5
	}
	var out []string

	acqTh := lt.AcquaintanceFamiliarity
	if hasLabel(r.Labels, "Acquaintance") {
		acqTh -= h
	}
	if r.Familiarity < acqTh {
		out = append(out, "Stranger")
	} else {
		out = append(out, "Acquaintance")
	}

	cfFam, cfAff, cfTr := lt.CloseFriendFamiliarity, lt.CloseFriendAffection, lt.CloseFriendTrust
	if hasLabel(r.Labels, "CloseFriend") {
		cfFam -= h
		cfAff -= h
		cfTr -= h
	}
	fFam, fAff := lt.FriendFamiliarity, lt.FriendAffection
	if hasLabel(r.Labels, "Friend") {
		fFam -= h
		fAff -= h
	}

	if r.Familiarity >= cfFam && r.Affection >= cfAff && r.Trust >= cfTr {
		out = append(out, "CloseFriend", "Friend")
	} else if r.Familiarity >= fFam && r.Affection >= fAff {
		out = append(out, "Friend")
	}

	admTh := lt.AdmirationRespect
	if hasLabel(r.Labels, "Admiration") {
		admTh -= h
	}
	if r.Respect >= admTh {
		out = append(out, "Admiration")
	}

	crushTh := lt.CrushAttraction
	if hasLabel(r.Labels, "Crush") || hasLabel(r.Labels, "MutualAttraction") {
		crushTh -= h
	}
	if r.Attraction >= crushTh {
		if rev != nil && rev.Attraction >= crushTh {
			out = append(out, "MutualAttraction")
		} else {
			out = append(out, "Crush")
		}
	}

	rivTh := lt.RivalJealousy
	if hasLabel(r.Labels, "Rival") {
		rivTh -= h
	}
	if r.Jealousy >= rivTh {
		out = append(out, "Rival")
	}

	hostAff, hostTr := lt.HostilityAffection, lt.HostilityTrust
	if hasLabel(r.Labels, "Hostility") {
		hostAff += h
		hostTr += h
	}
	disAff := lt.DislikeAffection
	if hasLabel(r.Labels, "Dislike") {
		disAff += h
	}
	if r.Affection <= hostAff || (r.Affection <= disAff && r.Trust <= hostTr) {
		out = append(out, "Hostility")
	} else if r.Affection <= disAff {
		out = append(out, "Dislike")
	}

	depTh := lt.DependencyThreshold
	if hasLabel(r.Labels, "Dependency") {
		depTh -= h
	}
	if r.Dependence >= depTh {
		out = append(out, "Dependency")
	}

	// Historical evidence required for Estranged & Reconciled
	gapSec := int64(lt.EstrangedGapDays) * 86400
	if gapSec > 0 && r.Familiarity >= 20 && r.LastContactAt > 0 && (now-r.LastContactAt) >= gapSec {
		out = append(out, "Estranged")
	}
	if r.NegativeCount > 0 && r.LastPositiveAt > r.LastNegativeAt && r.Affection > -10 && r.Trust > -10 {
		out = append(out, "Reconciled")
	}

	return out
}

func (m *Manager) ComputeNetworkStats(agentIDs []string) NetworkStats {
	m.mu.RLock()
	defer m.mu.RUnlock()

	stats := NetworkStats{
		FriendCountsByAgent: make(map[string]int, len(agentIDs)),
	}
	var sumFam, sumTrust float64
	adj := make(map[string]map[string]bool, len(agentIDs))
	for _, id := range agentIDs {
		adj[id] = make(map[string]bool)
		stats.FriendCountsByAgent[id] = 0
	}

	for _, r := range m.rels {
		if r.FirstMetAt == 0 {
			continue
		}
		stats.TotalRelationships++
		sumFam += r.Familiarity
		sumTrust += r.Trust
		if hasLabel(r.Labels, "Friend") || hasLabel(r.Labels, "CloseFriend") {
			stats.FriendEdges++
			stats.FriendCountsByAgent[r.SourceID]++
			adj[r.SourceID][r.TargetID] = true
		}
		if hasLabel(r.Labels, "Hostility") || hasLabel(r.Labels, "Dislike") {
			stats.ConflictEdges++
		}
	}

	// Pairwise checks
	for i := 0; i < len(agentIDs); i++ {
		for j := i + 1; j < len(agentIDs); j++ {
			a, b := agentIDs[i], agentIDs[j]
			ra := m.rels[keyOf(a, b)]
			rb := m.rels[keyOf(b, a)]
			if (ra != nil && ra.FirstMetAt > 0) || (rb != nil && rb.FirstMetAt > 0) {
				stats.KnownPairs++
			}
			aFri := ra != nil && (hasLabel(ra.Labels, "Friend") || hasLabel(ra.Labels, "CloseFriend"))
			bFri := rb != nil && (hasLabel(rb.Labels, "Friend") || hasLabel(rb.Labels, "CloseFriend"))
			if aFri && bFri {
				stats.MutualFriendPairs++
			}
			aLike := ra != nil && ra.Affection >= 25
			bLike := rb != nil && rb.Affection >= 25
			if aLike != bLike {
				stats.OneSidedAffection++
			}
		}
	}

	for _, id := range agentIDs {
		if stats.FriendCountsByAgent[id] == 0 {
			stats.IsolatedAgents = append(stats.IsolatedAgents, id)
		}
	}
	if stats.TotalRelationships > 0 {
		stats.AvgFamiliarity = math.Round((sumFam/float64(stats.TotalRelationships))*100) / 100
		stats.AvgTrust = math.Round((sumTrust/float64(stats.TotalRelationships))*100) / 100
	}
	maxEdges := len(agentIDs) * (len(agentIDs) - 1)
	if maxEdges > 0 {
		stats.NetworkDensity = math.Round((float64(stats.FriendEdges)/float64(maxEdges))*1000) / 1000
	}

	// Identify mutual-friend connected components (clusters of size >= 2)
	visited := make(map[string]bool, len(agentIDs))
	for _, id := range agentIDs {
		if visited[id] {
			continue
		}
		var comp []string
		q := []string{id}
		visited[id] = true
		for len(q) > 0 {
			cur := q[0]
			q = q[1:]
			comp = append(comp, cur)
			for _, other := range agentIDs {
				if !visited[other] && adj[cur][other] && adj[other][cur] {
					visited[other] = true
					q = append(q, other)
				}
			}
		}
		if len(comp) >= 2 {
			sort.Strings(comp)
			stats.Clusters = append(stats.Clusters, comp)
		}
	}
	return stats
}

func getDim(r *Relationship, dim string) float64 {
	switch dim {
	case "affection":
		return r.Affection
	case "trust":
		return r.Trust
	case "respect":
		return r.Respect
	case "attraction":
		return r.Attraction
	case "dependence":
		return r.Dependence
	case "jealousy":
		return r.Jealousy
	case "fear":
		return r.Fear
	case "guilt":
		return r.Guilt
	case "familiarity":
		return r.Familiarity
	case "interest":
		return r.Interest
	case "disappointment":
		return r.Disappointment
	case "resentment":
		return r.Resentment
	case "emotional_safety":
		return r.EmotionalSafety
	case "satisfaction":
		return r.RelationshipSatisfaction
	case "avoidance":
		return r.Avoidance
	case "perceived_reciprocity":
		return r.PerceivedReciprocity
	case "benevolence_trust":
		return r.BenevolenceTrust
	case "competence_trust":
		return r.CompetenceTrust
	case "reliability_trust":
		return r.ReliabilityTrust
	default:
		return 0
	}
}

func setDim(r *Relationship, dim string, v float64) {
	switch dim {
	case "affection":
		r.Affection = v
	case "trust":
		r.Trust = v
	case "respect":
		r.Respect = v
	case "attraction":
		r.Attraction = v
	case "dependence":
		r.Dependence = v
	case "jealousy":
		r.Jealousy = v
	case "fear":
		r.Fear = v
	case "guilt":
		r.Guilt = v
	case "familiarity":
		r.Familiarity = v
	case "interest":
		r.Interest = v
	case "disappointment":
		r.Disappointment = v
	case "resentment":
		r.Resentment = v
	case "emotional_safety":
		r.EmotionalSafety = v
	case "satisfaction":
		r.RelationshipSatisfaction = v
	case "avoidance":
		r.Avoidance = v
	case "perceived_reciprocity":
		r.PerceivedReciprocity = v
	case "benevolence_trust":
		r.BenevolenceTrust = v
	case "competence_trust":
		r.CompetenceTrust = v
	case "reliability_trust":
		r.ReliabilityTrust = v
	}
}

func clampDim(dim string, v float64, cfg config.SocialConfig) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	minS := cfg.Social.Relationships.MinSignedValue
	maxS := cfg.Social.Relationships.MaxSignedValue
	minU := cfg.Social.Relationships.MinUnsignedValue
	maxU := cfg.Social.Relationships.MaxUnsignedValue
	if maxS == 0 {
		minS, maxS = -100, 100
	}
	if maxU == 0 {
		minU, maxU = 0, 100
	}
	switch dim {
	case "disappointment", "resentment", "emotional_safety", "satisfaction", "avoidance", "perceived_reciprocity", "benevolence_trust", "competence_trust", "reliability_trust":
		if v < 0 {
			return 0
		}
		if v > 1 {
			return 1
		}
		return v
	case "affection", "trust", "respect":
		if v < minS {
			return minS
		}
		if v > maxS {
			return maxS
		}
		return v
	default:
		if v < minU {
			return minU
		}
		if v > maxU {
			return maxU
		}
		return v
	}
}

func clampRel(r *Relationship, cfg config.SocialConfig) {
	r.Affection = clampDim("affection", r.Affection, cfg)
	r.Trust = clampDim("trust", r.Trust, cfg)
	r.Respect = clampDim("respect", r.Respect, cfg)
	r.Attraction = clampDim("attraction", r.Attraction, cfg)
	r.Dependence = clampDim("dependence", r.Dependence, cfg)
	r.Jealousy = clampDim("jealousy", r.Jealousy, cfg)
	r.Fear = clampDim("fear", r.Fear, cfg)
	r.Guilt = clampDim("guilt", r.Guilt, cfg)
	r.Familiarity = clampDim("familiarity", r.Familiarity, cfg)
	r.Interest = clampDim("interest", r.Interest, cfg)
}

// DegradeOrTerminate marks a directed relationship as degraded or terminated while preserving all history.
func (m *Manager) DegradeOrTerminate(sourceID, targetID, reason string, terminate bool, now int64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.rels[keyOf(sourceID, targetID)]
	if !ok {
		return false
	}
	r.Degraded = true
	if terminate {
		r.Terminated = true
		r.TerminationReason = reason
		r.Labels = []string{"Estranged"}
	} else {
		r.Labels = []string{"Distant"}
	}
	r.Version++
	m.history = append(m.history, RelationshipDelta{
		SourceID:  sourceID,
		TargetID:  targetID,
		Dimension: "lifecycle",
		Reason:    reason,
		WorldTime: now,
	})
	return true
}

// StepDailyLifecycle evaluates natural cooling from long absence (>45 days) and chronic resentment termination.
func (m *Manager) StepDailyLifecycle(now int64) (degradedCount, terminatedCount int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range m.rels {
		if r.FirstMetAt == 0 || r.Terminated {
			continue
		}
		// Chronic resentment + severe trust breach -> relationship termination (history preserved)
		if r.Resentment >= 0.72 && r.Trust <= -30.0 {
			r.Terminated = true
			r.Degraded = true
			r.TerminationReason = "chronic_resentment_and_trust_breach"
			r.Labels = []string{"Estranged"}
			r.Version++
			terminatedCount++
			continue
		}
		// Natural cooling only after >45 days without contact
		if r.LastContactAt > 0 && now-r.LastContactAt > 45*86400 {
			if r.Affection > 15 {
				r.Affection -= 0.15
			}
			if !r.Degraded && r.RelationshipSatisfaction < 0.35 {
				r.Degraded = true
				degradedCount++
			}
		}
		// Slow natural cooling of resentment only when not chronically reinforced
		if r.Resentment > 0 && r.LastNegativeAt > 0 && now-r.LastNegativeAt > 3*86400 {
			r.Resentment = math.Max(0, r.Resentment-0.008)
		}
	}
	return degradedCount, terminatedCount
}
