package groups

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"

	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/relationship"
)

type SnapshotPayload struct {
	Groups         map[string]*SocialGroup  `json:"groups,omitempty"`
	CoOccurrences  map[string]int           `json:"co_occurrences,omitempty"`
	LastNetwork    NetworkMetricsSnapshot   `json:"last_network"`
	Stats          GroupStats               `json:"stats"`
	Seq            int64                    `json:"seq"`
}

type Manager struct {
	mu            sync.RWMutex
	traits        map[string]personality.Traits
	groups        map[string]*SocialGroup
	coOccurrences map[string]int // sorted key "a|b|c" -> count of shared group interactions
	lastNetwork   NetworkMetricsSnapshot
	stats         GroupStats
	seq           int64
}

func NewManager() *Manager {
	return &Manager{
		traits:        make(map[string]personality.Traits),
		groups:        make(map[string]*SocialGroup),
		coOccurrences: make(map[string]int),
	}
}

func (m *Manager) InitAgent(agID string, p personality.Traits) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.traits[agID] = p
}

func groupKey(ids []string) string {
	cp := append([]string(nil), ids...)
	sort.Strings(cp)
	return strings.Join(cp, "|")
}

// RecordGroupInteraction records a multi-agent interaction (>=2 or >=3 participants) with
// differentiated participation modes and individual subjective quality.
// A RecognizedSocialGroup forms only after >=3 repeated shared group activities (never from community detection alone).
func (m *Manager) RecordGroupInteraction(
	participants []string,
	modes map[string]ParticipationMode,
	activityContext string,
	qualityByAgent map[string]float64,
	now int64,
) *SocialGroup {
	if len(participants) < 2 {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stats.TotalGroupInteractions++

	sorted := append([]string(nil), participants...)
	sort.Strings(sorted)
	gk := strings.Join(sorted, "|")
	m.coOccurrences[gk]++

	// Find existing active group covering >=2 of these participants, or create once coOccurrences >= 3 for >=3 members
	var grp *SocialGroup
	for _, g := range m.groups {
		if !g.Active || g.ActivityContext != activityContext {
			continue
		}
		overlap := 0
		for _, pid := range sorted {
			if mem, ok := g.Members[pid]; ok && !mem.Exited {
				overlap++
			}
		}
		if overlap >= 2 && overlap >= len(sorted)-1 {
			grp = g
			break
		}
	}

	if grp == nil && len(sorted) >= 3 && m.coOccurrences[gk] >= 3 {
		m.seq++
		gid := fmt.Sprintf("grp_%05d", m.seq)
		grp = &SocialGroup{
			GroupID:            gid,
			CreationTime:       now,
			ActivityContext:    activityContext,
			Members:            make(map[string]*GroupMember, len(sorted)),
			Norms:              make(map[NormKind]*GroupNorm),
			RecognizedIdentity: fmt.Sprintf("%s同好群", activityContext),
			Stability:          0.45,
			LastActiveTime:     now,
			Active:             true,
		}
		for _, pid := range sorted {
			grp.Members[pid] = &GroupMember{
				AgentID:                pid,
				JoinTime:               now,
				ParticipationLevel:     0.50,
				PerceivedBelonging:     0.35,
				PerceivedAcceptance:    0.50,
				IdentificationStrength: 0.25,
				GroupSatisfaction:      0.50,
				SocialSafety:           0.55,
				GroupCommitment:        0.35,
				Role:                   RoleActiveParticipant,
				LastParticipationAt:    now,
			}
		}
		m.groups[gid] = grp
		m.stats.ActiveGroupCount++
	}

	if grp == nil {
		return nil
	}

	grp.GroupActivityCount++
	grp.LastActiveTime = now
	grp.Stability = math.Min(1.0, grp.Stability+0.03)
	grp.InteractionHistory = append(grp.InteractionHistory, fmt.Sprintf("%d:%s", now, activityContext))
	if len(grp.InteractionHistory) > 40 {
		grp.InteractionHistory = grp.InteractionHistory[len(grp.InteractionHistory)-40:]
	}

	// Differentiated individual updates per participation mode & subjective quality
	for _, pid := range sorted {
		mem, ok := grp.Members[pid]
		if !ok {
			mem = &GroupMember{
				AgentID: pid, JoinTime: now, ParticipationLevel: 0.35,
				PerceivedBelonging: 0.20, PerceivedAcceptance: 0.45,
				Role: RolePeripheralParticipant, LastParticipationAt: now,
			}
			grp.Members[pid] = mem
		}
		mem.Exited = false
		mem.LastParticipationAt = now
		q := qualityByAgent[pid]
		mode := modes[pid]
		switch mode {
		case PartInitiate:
			mem.InitiatedCount++
			mem.ParticipationLevel = clamp01(mem.ParticipationLevel + 0.08)
			mem.PerceivedBelonging = clamp01(mem.PerceivedBelonging + 0.06*q)
			if mem.InitiatedCount >= 3 {
				mem.Role = RoleInitiator
			}
		case PartActive, PartAgree:
			mem.ParticipationLevel = clamp01(mem.ParticipationLevel + 0.05)
			mem.PerceivedBelonging = clamp01(mem.PerceivedBelonging + 0.05*q)
			mem.PerceivedAcceptance = clamp01(mem.PerceivedAcceptance + 0.04*q)
			if mem.ParticipationLevel >= 0.65 && mem.Role == RolePeripheralParticipant {
				mem.Role = RoleActiveParticipant
			}
		case PartListen:
			mem.ParticipationLevel = clamp01(mem.ParticipationLevel + 0.01)
			mem.PerceivedBelonging = clamp01(mem.PerceivedBelonging + 0.02*q)
		case PartDissent:
			mem.ParticipationLevel = clamp01(mem.ParticipationLevel + 0.03)
			mem.PerceivedAcceptance = clamp01(mem.PerceivedAcceptance - 0.03)
		case PartSilent, PartEarlyLeave:
			mem.ParticipationLevel = clamp01(mem.ParticipationLevel - 0.06)
			mem.PerceivedBelonging = clamp01(mem.PerceivedBelonging - 0.05)
			mem.GroupSatisfaction = clamp01(mem.GroupSatisfaction - 0.04)
			if mem.ParticipationLevel < 0.30 {
				mem.Role = RolePeripheralParticipant
			}
		}
		mem.IdentificationStrength = clamp01(0.7*mem.IdentificationStrength + 0.3*mem.PerceivedBelonging)
	}

	// Gradually form DescriptiveNorms from repeated group behavior
	if grp.Norms == nil {
		grp.Norms = make(map[NormKind]*GroupNorm)
	}
	if _, ok := grp.Norms[NormTurnTaking]; !ok {
		grp.Norms[NormTurnTaking] = &GroupNorm{
			NormID: "nrm_turn_" + grp.GroupID, GroupID: grp.GroupID, Kind: NormTurnTaking,
			DescriptiveStrength: 0.30, InjunctiveStrength: 0.25, UpdatedAt: now,
		}
	}
	grp.Norms[NormTurnTaking].DescriptiveStrength = clamp01(grp.Norms[NormTurnTaking].DescriptiveStrength + 0.02)
	grp.Norms[NormTurnTaking].UpdatedAt = now
	return grp
}

// LeaveGroup marks a member as exited while preserving all membership history.
func (m *Manager) LeaveGroup(groupID, agentID, reason string, now int64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	g := m.groups[groupID]
	if g == nil {
		return false
	}
	mem := g.Members[agentID]
	if mem == nil {
		return false
	}
	mem.Exited = true
	mem.ExitReason = reason
	mem.LastParticipationAt = now
	return true
}

// SplitGroup splits a SocialGroup into two without forcing animosity among members.
func (m *Manager) SplitGroup(groupID string, subsetA, subsetB []string, now int64) (*SocialGroup, *SocialGroup) {
	m.mu.Lock()
	defer m.mu.Unlock()
	orig := m.groups[groupID]
	if orig == nil || !orig.Active {
		return nil, nil
	}
	orig.Active = false
	orig.DisbandedReason = "split"
	m.stats.ActiveGroupCount--
	m.stats.DisbandedGroupCount++
	m.stats.GroupSplits++

	mk := func(ids []string, suffix string) *SocialGroup {
		m.seq++
		gid := fmt.Sprintf("grp_%05d", m.seq)
		ng := &SocialGroup{
			GroupID:            gid,
			CreationTime:       now,
			ActivityContext:    orig.ActivityContext,
			Members:            make(map[string]*GroupMember, len(ids)),
			RecognizedIdentity: orig.RecognizedIdentity + suffix,
			Stability:          0.40,
			LastActiveTime:     now,
			Active:             true,
		}
		for _, id := range ids {
			ng.Members[id] = &GroupMember{
				AgentID: id, JoinTime: now, ParticipationLevel: 0.5,
				PerceivedBelonging: 0.4, PerceivedAcceptance: 0.5,
				Role: RoleActiveParticipant, LastParticipationAt: now,
			}
		}
		m.groups[gid] = ng
		m.stats.ActiveGroupCount++
		return ng
	}
	return mk(subsetA, "_A"), mk(subsetB, "_B")
}

// EvaluateSocialInfluence separates informational vs normative social influence,
// allowing public compliance to differ from private judgment.
func (m *Manager) EvaluateSocialInfluence(
	agentID, groupID, sourceID string,
	trustInSource, sourceCompetence, groupConsensus, autonomy, uncertainty float64,
) (publicResp, privateJudgment SocialInfluenceOutcome) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stats.SocialInfluenceEvents++

	belonging := 0.30
	if g := m.groups[groupID]; g != nil {
		if mem := g.Members[agentID]; mem != nil {
			belonging = mem.PerceivedBelonging
		}
	}
	infoPull := (0.45*trustInSource + 0.35*sourceCompetence + 0.20*uncertainty) * (1.0 - 0.35*autonomy)
	normPull := (0.50*belonging + 0.50*groupConsensus) * (1.0 - 0.65*autonomy)

	if infoPull >= 0.60 {
		privateJudgment = InflInternalChange
	} else if infoPull >= 0.40 {
		privateJudgment = InflPartial
	} else if autonomy >= 0.65 && trustInSource < 0.45 {
		privateJudgment = InflOppose
		m.stats.IndependentDissents++
	} else {
		privateJudgment = InflSkeptical
	}

	if privateJudgment == InflInternalChange {
		publicResp = InflAccept
	} else if normPull >= 0.52 && autonomy < 0.70 {
		publicResp = InflSurfaceComply
		m.stats.SurfaceCompliances++
	} else if privateJudgment == InflOppose {
		publicResp = InflOppose
	} else {
		publicResp = InflObserve
	}
	return publicResp, privateJudgment
}

// StepDaily updates objective global network metrics once per day and retires long-inactive groups.
func (m *Manager) StepDaily(agentIDs []string, rels []relationship.Relationship, now int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.lastNetwork = ComputeObjectiveNetworkMetrics(agentIDs, rels, now)
	m.stats.EmergentCircleCount = len(m.lastNetwork.EmergentCircles)
	m.stats.AvgNetworkDensity = m.lastNetwork.Density
	m.stats.AvgClustering = m.lastNetwork.AvgClustering
	m.stats.Reciprocity = m.lastNetwork.Reciprocity

	for _, g := range m.groups {
		if g.Active && now-g.LastActiveTime > 45*86400 {
			g.Active = false
			g.DisbandedReason = "inactive_45_days"
			m.stats.ActiveGroupCount--
			m.stats.DisbandedGroupCount++
		}
	}
}

// RecordTriadicEvent records triadic introductions or observations without blind hatred inheritance.
func (m *Manager) RecordTriadicEvent() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.stats.TriadicIntroductions++
}

// UtilityBonusForTarget returns a social target score adjustment based on shared active groups.
func (m *Manager) UtilityBonusForTarget(actorID, targetID string) float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	bonus := 0.0
	for _, g := range m.groups {
		if !g.Active {
			continue
		}
		mA, okA := g.Members[actorID]
		mB, okB := g.Members[targetID]
		if okA && okB && !mA.Exited && !mB.Exited {
			bonus += 0.08 * mA.PerceivedBelonging
		}
	}
	if bonus > 0.25 {
		bonus = 0.25
	}
	return bonus
}

func (m *Manager) ForAgent(agID string) AgentGroupView {
	m.mu.RLock()
	defer m.mu.RUnlock()
	view := AgentGroupView{
		AgentID:     agID,
		Degree:      m.lastNetwork.DegreeCentrality[agID],
		Betweenness: m.lastNetwork.BetweennessCentrality[agID],
	}
	for _, iso := range m.lastNetwork.Isolates {
		if iso == agID {
			view.Isolated = true
			break
		}
	}
	roleSet := make(map[GroupRole]bool)
	for _, g := range m.groups {
		if mem, ok := g.Members[agID]; ok && !mem.Exited {
			view.Groups = append(view.Groups, g)
			if !roleSet[mem.Role] {
				roleSet[mem.Role] = true
				view.Roles = append(view.Roles, mem.Role)
			}
		}
	}
	sort.Slice(view.Groups, func(i, j int) bool { return view.Groups[i].GroupID < view.Groups[j].GroupID })
	return view
}

func (m *Manager) NetworkMetrics() NetworkMetricsSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.lastNetwork
}

func (m *Manager) Stats() GroupStats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.stats
}

func (m *Manager) SnapshotState() SnapshotPayload {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return SnapshotPayload{
		Groups:        m.groups,
		CoOccurrences: m.coOccurrences,
		LastNetwork:   m.lastNetwork,
		Stats:         m.stats,
		Seq:           m.seq,
	}
}

func (m *Manager) RestoreState(p SnapshotPayload) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p.Groups != nil {
		m.groups = p.Groups
	}
	if p.CoOccurrences != nil {
		m.coOccurrences = p.CoOccurrences
	}
	m.lastNetwork = p.LastNetwork
	m.stats = p.Stats
	m.seq = p.Seq
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
