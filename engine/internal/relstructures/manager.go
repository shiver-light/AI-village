package relstructures

import (
	"fmt"
	"sort"
	"sync"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/relcognition"
)

type StructureTimelineEntry struct {
	EventID           string                    `json:"event_id"`
	Timestamp         int64                     `json:"timestamp"`
	ParticipantIDs    []string                  `json:"participant_ids"`
	PreviousStructure RelationshipStructureType `json:"previous_structure"`
	CurrentStructure  RelationshipStructureType `json:"current_structure"`
	AgreementVersion  uint64                    `json:"agreement_version"`
	Visibility        string                    `json:"visibility"`
}

type RelStructuresStats struct {
	MonogamyCount          int   `json:"monogamy_count"`
	OpenCount              int   `json:"open_count"`
	PolyamoryCount         int   `json:"polyamory_count"`
	PolyfidelityCount      int   `json:"polyfidelity_count"`
	UndefinedCount         int   `json:"undefined_count"`
	ConflictingCount       int   `json:"conflicting_count"`
	MultiPartyAgreements   int   `json:"multi_party_agreements"`
	AgreementRevisions     int64 `json:"agreement_revisions"`
	ResourceConflicts      int64 `json:"resource_conflicts"`
	ConsentViolations      int64 `json:"consent_violations"`
	PrivacyLeaks           int64 `json:"privacy_leaks"`
}

type PersistedState struct {
	Profiles    map[string]RelationshipStructureProfile `json:"profiles,omitempty"`
	Agreements  []*NetworkAgreement                     `json:"agreements,omitempty"`
	PartnerSets map[string][]string                     `json:"partner_sets,omitempty"`
	Compersion  map[string]CompersionState              `json:"compersion,omitempty"`
	Assessments []AgreementAssessment                   `json:"assessments,omitempty"`
	Timelines   []StructureTimelineEntry                `json:"timelines,omitempty"`
	Stats       RelStructuresStats                      `json:"stats"`
}

// Manager maintains sparse multi-partner network indexes (AgentEdgeIndex & AgreementParticipantIndex)
// to avoid O(N^3) triplet scans.
type Manager struct {
	mu                sync.RWMutex
	cfg               config.RelStructuresConfig
	profiles          map[string]RelationshipStructureProfile
	agreements        map[string]*NetworkAgreement
	agentAgreements   map[string]map[string]struct{} // AgreementParticipantIndex: agentID -> set[agreementID]
	partnerEdges      map[string]map[string]struct{} // AgentEdgeIndex: agentID -> set[partnerID]
	resources         map[string]*ResourceAllocation
	compersion        map[string]CompersionState     // "agent->partner" -> state
	assessments       []AgreementAssessment
	timelines         []StructureTimelineEntry
	seenAssessmentIDs map[string]struct{}
	stats             RelStructuresStats
}

func NewManager(cfg config.RelStructuresConfig) *Manager {
	if cfg.Defaults.DailyAvailableSocialHours <= 0 {
		cfg.Defaults.DailyAvailableSocialHours = 8.0
	}
	return &Manager{
		cfg:               cfg,
		profiles:          make(map[string]RelationshipStructureProfile),
		agreements:        make(map[string]*NetworkAgreement),
		agentAgreements:   make(map[string]map[string]struct{}),
		partnerEdges:      make(map[string]map[string]struct{}),
		resources:         make(map[string]*ResourceAllocation),
		compersion:        make(map[string]CompersionState),
		seenAssessmentIDs: make(map[string]struct{}),
	}
}

func (m *Manager) InitAgent(agentID string, traits personality.Traits) RelationshipStructureProfile {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.profiles[agentID]; ok {
		return p
	}
	p := DeriveStructureProfile(agentID, traits)
	m.profiles[agentID] = p
	m.resources[agentID] = NewResourceAllocation(agentID, m.cfg.Defaults.DailyAvailableSocialHours)
	return p
}

func (m *Manager) SetProfile(p RelationshipStructureProfile) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.profiles[p.AgentID] = p
}

func (m *Manager) GetProfile(agentID string) (RelationshipStructureProfile, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.profiles[agentID]
	return p, ok
}

// AddPartnerEdge records an independent partner link (A-B) WITHOUT creating transitive B-C links.
func (m *Manager) AddPartnerEdge(a, b string) {
	if a == b || a == "" || b == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.partnerEdges[a] == nil {
		m.partnerEdges[a] = make(map[string]struct{})
	}
	if m.partnerEdges[b] == nil {
		m.partnerEdges[b] = make(map[string]struct{})
	}
	m.partnerEdges[a][b] = struct{}{}
	m.partnerEdges[b][a] = struct{}{}
}

// RemovePartnerEdge removes ONLY the (a, b) edge without affecting other relationships in the network.
func (m *Manager) RemovePartnerEdge(a, b string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.partnerEdges[a] != nil {
		delete(m.partnerEdges[a], b)
	}
	if m.partnerEdges[b] != nil {
		delete(m.partnerEdges[b], a)
	}
}

func (m *Manager) PartnersOf(agentID string) []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []string
	for p := range m.partnerEdges[agentID] {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

func (m *Manager) ProposeNetworkAgreement(
	id string,
	participants, signatories []string,
	stType RelationshipStructureType,
	terms []ExclusivityRule,
	proposerID, visibility string,
) (*NetworkAgreement, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.agreements[id]; exists {
		return nil, fmt.Errorf("agreement %s already exists", id)
	}
	ag := NewNetworkAgreement(id, participants, signatories, stType, terms, proposerID, visibility)
	m.agreements[id] = ag
	for _, pid := range participants {
		if m.agentAgreements[pid] == nil {
			m.agentAgreements[pid] = make(map[string]struct{})
		}
		m.agentAgreements[pid][id] = struct{}{}
	}
	if len(participants) > 2 {
		m.stats.MultiPartyAgreements++
	}
	return ag, nil
}

func (m *Manager) AcceptNetworkAgreement(id, actorID string, version uint64, now int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	ag, ok := m.agreements[id]
	if !ok {
		return fmt.Errorf("agreement %s not found", id)
	}
	prevSt := ag.Status
	if err := ag.AcceptVersion(actorID, version, now); err != nil {
		return err
	}
	if prevSt != AgActive && ag.Status == AgActive {
		// Record structure timeline entry
		m.timelines = append(m.timelines, StructureTimelineEntry{
			EventID:          id,
			Timestamp:        now,
			ParticipantIDs:   append([]string(nil), ag.ParticipantIDs...),
			CurrentStructure: ag.StructureType,
			AgreementVersion: ag.Version,
			Visibility:       ag.Visibility,
		})
		if len(m.timelines) > 200 {
			m.timelines = m.timelines[len(m.timelines)-200:]
		}
	}
	return nil
}

func (m *Manager) WithdrawFromAgreement(id, actorID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	ag, ok := m.agreements[id]
	if !ok {
		return fmt.Errorf("agreement %s not found", id)
	}
	return ag.WithdrawParticipant(actorID)
}

func (m *Manager) ReviseNetworkAgreement(oldID, newID, proposerID string, newParticipants []string, newTerms []ExclusivityRule) (*NetworkAgreement, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	oldAg, ok := m.agreements[oldID]
	if !ok {
		return nil, fmt.Errorf("agreement %s not found", oldID)
	}
	next := oldAg.ReviseAsNewProposal(newID, proposerID, newParticipants, newTerms)
	m.agreements[newID] = next
	for _, pid := range newParticipants {
		if m.agentAgreements[pid] == nil {
			m.agentAgreements[pid] = make(map[string]struct{})
		}
		m.agentAgreements[pid][newID] = struct{}{}
	}
	m.stats.AgreementRevisions++
	return next, nil
}

func (m *Manager) ActiveAgreementsForAgent(agentID string) []*NetworkAgreement {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*NetworkAgreement
	for agID := range m.agentAgreements[agentID] {
		if ag, ok := m.agreements[agID]; ok && ag.Status == AgActive {
			out = append(out, ag)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].AgreementID < out[j].AgreementID })
	return out
}

func (m *Manager) GetAgreement(id string) (*NetworkAgreement, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ag, ok := m.agreements[id]
	return ag, ok
}

func (m *Manager) AllocateTime(agentID, targetID string, hours float64, exclusive bool) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	res, ok := m.resources[agentID]
	if !ok {
		res = NewResourceAllocation(agentID, m.cfg.Defaults.DailyAvailableSocialHours)
		m.resources[agentID] = res
	}
	if err := res.AllocateTime(targetID, hours, exclusive); err != nil {
		m.stats.ResourceConflicts++
		return err
	}
	return nil
}

func (m *Manager) ReleaseTime(agentID, targetID string, hours float64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if res, ok := m.resources[agentID]; ok {
		res.ReleaseTime(targetID, hours)
	}
}

func (m *Manager) ResetDailyResources() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for id := range m.resources {
		m.resources[id] = NewResourceAllocation(id, m.cfg.Defaults.DailyAvailableSocialHours)
	}
}

func (m *Manager) RecordCompersion(agentID, partnerID string, empathy, security, perceivedHappiness float64, now int64) CompersionState {
	m.mu.Lock()
	defer m.mu.Unlock()
	prof := m.profiles[agentID]
	cs := ComputeCompersion(prof, empathy, security, perceivedHappiness, now)
	cs.PartnerID = partnerID
	m.compersion[agentID+"->"+partnerID] = cs
	return cs
}

// AssessEvent records an immutable factual AgreementAssessment at event time (idempotent by assessmentID).
func (m *Manager) AssessEvent(assessmentID, eventID, actorID, targetID, actionType string, now int64) AgreementAssessment {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, dup := m.seenAssessmentIDs[assessmentID]; dup {
		for _, a := range m.assessments {
			if a.AssessmentID == assessmentID {
				return a
			}
		}
	}
	var active []*NetworkAgreement
	for agID := range m.agentAgreements[actorID] {
		if ag, ok := m.agreements[agID]; ok && ag.Status == AgActive {
			active = append(active, ag)
		}
	}
	ass := AssessEventAgainstAgreements(assessmentID, eventID, actorID, targetID, actionType, active, now)
	m.seenAssessmentIDs[assessmentID] = struct{}{}
	m.assessments = append(m.assessments, ass)
	if len(m.assessments) > 500 {
		m.assessments = m.assessments[len(m.assessments)-500:]
	}
	return ass
}

// DeriveMetamourView computes a metamour view ONLY if observer actually knows about the shared partner's
// other relationship (via public agreement or direct disclosure in relCog). Never leaks private relationships.
func (m *Manager) DeriveMetamourView(observerID, sharedPartnerID, metamourID string, relCog *relcognition.Manager) MetamourView {
	m.mu.RLock()
	defer m.mu.RUnlock()
	view := MetamourView{
		ObserverID:      observerID,
		SharedPartnerID: sharedPartnerID,
		MetamourID:      metamourID,
	}
	// Check if there is a Public agreement involving sharedPartnerID & metamourID, or explicit disclosure
	knows := false
	for agID := range m.agentAgreements[sharedPartnerID] {
		ag := m.agreements[agID]
		if ag != nil && ag.Status == AgActive && ag.Visibility == "Public" {
			for _, pid := range ag.ParticipantIDs {
				if pid == metamourID {
					knows = true
					break
				}
			}
		}
	}
	if !knows && relCog != nil {
		if dir, ok := relCog.GetDirection(sharedPartnerID, metamourID); ok {
			for _, disc := range dir.Disclosures {
				if disc.AudienceID == observerID && disc.Level >= 3 {
					knows = true
					break
				}
			}
		}
	}
	view.KnowsExistence = knows
	view.KnowsIdentity = knows
	return view
}

func (m *Manager) RefreshStructureStats() {
	m.mu.Lock()
	defer m.mu.Unlock()
	var mono, open, poly, polyf, undef, conf int
	for id := range m.profiles {
		var partners []string
		for p := range m.partnerEdges[id] {
			partners = append(partners, p)
		}
		var active []*NetworkAgreement
		for agID := range m.agentAgreements[id] {
			if ag, ok := m.agreements[agID]; ok && ag.Status == AgActive {
				active = append(active, ag)
			}
		}
		switch ClassifyAgentStructure(id, partners, active) {
		case StructMonogamy:
			mono++
		case StructOpenRelationship:
			open++
		case StructPolyamory:
			poly++
		case StructPolyfidelity:
			polyf++
		case StructUndefined:
			undef++
		case StructUnknownConflicting:
			conf++
		}
	}
	m.stats.MonogamyCount = mono
	m.stats.OpenCount = open
	m.stats.PolyamoryCount = poly
	m.stats.PolyfidelityCount = polyf
	m.stats.UndefinedCount = undef
	m.stats.ConflictingCount = conf
}

func (m *Manager) Stats() RelStructuresStats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.stats
}

func (m *Manager) AgentNetworkSummary(agentID string) map[string]any {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var partners []string
	for p := range m.partnerEdges[agentID] {
		partners = append(partners, p)
	}
	sort.Strings(partners)
	var ags []*NetworkAgreement
	for agID := range m.agentAgreements[agentID] {
		if ag, ok := m.agreements[agID]; ok {
			ags = append(ags, ag)
		}
	}
	stType := ClassifyAgentStructure(agentID, partners, ags)
	return map[string]any{
		"agent_id":       agentID,
		"profile":        m.profiles[agentID],
		"structure_type": stType,
		"partners":       partners,
		"agreements":     ags,
		"resources":      m.resources[agentID],
	}
}

func (m *Manager) SnapshotState() PersistedState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ps := PersistedState{
		Profiles:    make(map[string]RelationshipStructureProfile, len(m.profiles)),
		PartnerSets: make(map[string][]string, len(m.partnerEdges)),
		Compersion:  make(map[string]CompersionState, len(m.compersion)),
		Assessments: append([]AgreementAssessment(nil), m.assessments...),
		Timelines:   append([]StructureTimelineEntry(nil), m.timelines...),
		Stats:       m.stats,
	}
	for k, v := range m.profiles {
		ps.Profiles[k] = v
	}
	for _, ag := range m.agreements {
		ps.Agreements = append(ps.Agreements, ag)
	}
	for a, set := range m.partnerEdges {
		for b := range set {
			ps.PartnerSets[a] = append(ps.PartnerSets[a], b)
		}
		sort.Strings(ps.PartnerSets[a])
	}
	for k, v := range m.compersion {
		ps.Compersion[k] = v
	}
	return ps
}

func (m *Manager) RestoreState(ps PersistedState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.profiles = make(map[string]RelationshipStructureProfile, len(ps.Profiles))
	m.agreements = make(map[string]*NetworkAgreement, len(ps.Agreements))
	m.agentAgreements = make(map[string]map[string]struct{})
	m.partnerEdges = make(map[string]map[string]struct{})
	m.resources = make(map[string]*ResourceAllocation, len(ps.Profiles))
	m.compersion = make(map[string]CompersionState, len(ps.Compersion))
	m.assessments = append([]AgreementAssessment(nil), ps.Assessments...)
	m.timelines = append([]StructureTimelineEntry(nil), ps.Timelines...)
	m.seenAssessmentIDs = make(map[string]struct{}, len(ps.Assessments))
	m.stats = ps.Stats

	for k, v := range ps.Profiles {
		m.profiles[k] = v
		m.resources[k] = NewResourceAllocation(k, m.cfg.Defaults.DailyAvailableSocialHours)
	}
	for _, ag := range ps.Agreements {
		m.agreements[ag.AgreementID] = ag
		for _, pid := range ag.ParticipantIDs {
			if m.agentAgreements[pid] == nil {
				m.agentAgreements[pid] = make(map[string]struct{})
			}
			m.agentAgreements[pid][ag.AgreementID] = struct{}{}
		}
	}
	for a, list := range ps.PartnerSets {
		m.partnerEdges[a] = make(map[string]struct{}, len(list))
		for _, b := range list {
			m.partnerEdges[a][b] = struct{}{}
		}
	}
	for k, v := range ps.Compersion {
		m.compersion[k] = v
	}
	for _, a := range ps.Assessments {
		m.seenAssessmentIDs[a.AssessmentID] = struct{}{}
	}
}
