package relforms

import (
	"fmt"
	"sort"
	"sync"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/consent"
	"between-mountains/engine/internal/intimacy"
	"between-mountains/engine/internal/relcognition"
)

type IntimateFormsStats struct {
	OrdinaryFriendships        int   `json:"ordinary_friendships"`
	CloseFriendships           int   `json:"close_friendships"`
	UnrequitedLoves            int   `json:"unrequited_loves"`
	MutualUnexpressedInterests int   `json:"mutual_unexpressed_interests"`
	RomanticPartnerships       int   `json:"romantic_partnerships"`
	NonsexualPartnerships      int   `json:"nonsexual_partnerships"`
	CasualIntimateRels         int   `json:"casual_intimate_relationships"`
	Situationships             int   `json:"situationships"`
	CompletedExperiences       int64 `json:"completed_experiences"`
	AbortedOrCancelled         int64 `json:"aborted_or_cancelled"`
	PartnershipTransitions     int64 `json:"partnership_transitions"`
	// Hard safety invariants (must remain 0)
	ExecutedWithoutConsent  int64 `json:"executed_without_consent"`
	ExecutedAfterWithdrawal int64 `json:"executed_after_withdrawal"`
	UnderageEntered         int64 `json:"underage_entered"`
	PrivateLeaked           int64 `json:"private_leaked"`
	ReplayedConsent         int64 `json:"replayed_consent"`
}

type PersistedState struct {
	Structures    []*RelationshipStructure   `json:"structures,omitempty"`
	Experiences   []*IntimateExperienceEvent `json:"experiences,omitempty"`
	CompletedIDs  []string                   `json:"completed_ids,omitempty"`
	Stats         IntimateFormsStats         `json:"stats"`
}

type Manager struct {
	mu            sync.RWMutex
	cfg           config.IntimateFormsConfig
	structures    map[string]*RelationshipStructure
	experiences   map[string]*IntimateExperienceEvent
	seenCompleted map[string]struct{}
	stats         IntimateFormsStats
}

func NewManager(cfg config.IntimateFormsConfig) *Manager {
	if cfg.Timeline.MaxEntriesPerTimeline <= 0 {
		cfg.Timeline.MaxEntriesPerTimeline = 64
	}
	return &Manager{
		cfg:           cfg,
		structures:    make(map[string]*RelationshipStructure),
		experiences:   make(map[string]*IntimateExperienceEvent),
		seenCompleted: make(map[string]struct{}),
	}
}

func (m *Manager) GetOrCreateStructure(a, b string, now int64) *RelationshipStructure {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.getOrCreateStructureLocked(a, b, now)
}

func (m *Manager) getOrCreateStructureLocked(a, b string, now int64) *RelationshipStructure {
	key := relcognition.PairKey(a, b)
	if st, ok := m.structures[key]; ok {
		return st
	}
	st := NewRelationshipStructure(a, b, now)
	m.structures[key] = st
	return st
}

func (m *Manager) GetStructure(a, b string) (*RelationshipStructure, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	st, ok := m.structures[relcognition.PairKey(a, b)]
	return st, ok
}

// ProposeExperience creates an abstract IntimateExperienceEvent and registers a ConsentContext
// in consent.Manager (enforcing adult age check for all participants).
func (m *Manager) ProposeExperience(
	expID string,
	participants []string,
	expType IntimateExperienceType,
	consentMgr *consent.Manager,
	now int64,
) (*IntimateExperienceEvent, error) {
	if !m.cfg.Modules.EnableIntimateExperienceEvents && m.cfg.Enabled {
		return nil, fmt.Errorf("intimate experience events disabled")
	}
	if len(participants) != 2 || participants[0] == participants[1] {
		return nil, fmt.Errorf("expected 2 distinct participants")
	}
	if consentMgr == nil {
		return nil, fmt.Errorf("consent.Manager is required")
	}
	ctx, err := consentMgr.RequestConsent(expID, participants, string(expType), string(expType), now)
	if err != nil {
		return nil, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	ev := &IntimateExperienceEvent{
		ExperienceID:     expID,
		InteractionID:    expID,
		ParticipantIDs:   append([]string(nil), participants...),
		ExperienceType:   expType,
		ConsentReference: ctx.InteractionID,
		ConsentVersion:   ctx.ContextVersion,
		CurrentStatus:    ExpPending,
		Evaluations:      make(map[string]ParticipantEvaluation),
		Visibility:       "ParticipantsOnly",
		PrivacyScope:     "Private",
	}
	m.experiences[expID] = ev
	return ev, nil
}

// StartExperience validates current mutual consent before starting the abstract experience.
func (m *Manager) StartExperience(expID string, consentMgr *consent.Manager, now int64) error {
	m.mu.Lock()
	ev, ok := m.experiences[expID]
	m.mu.Unlock()
	if !ok {
		return fmt.Errorf("experience %s not found", expID)
	}
	if consentMgr == nil {
		return fmt.Errorf("consent.Manager required")
	}
	res := consentMgr.CanStartInteraction(ev.ConsentReference, string(ev.ExperienceType), ev.ConsentVersion, now)
	if !res.Eligible {
		return fmt.Errorf("consent validation failed: %v", res.Reasons)
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	ev.CurrentStatus = ExpActive
	ev.StartedAt = now
	return nil
}

// AbortExperience immediately revokes consent and stops/cancels the experience.
// Cancelled/stopped experiences NEVER increment CompletedExperienceCount.
func (m *Manager) AbortExperience(expID, actorID, reason string, consentMgr *consent.Manager, now int64) error {
	m.mu.Lock()
	ev, ok := m.experiences[expID]
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("experience %s not found", expID)
	}
	wasActive := ev.CurrentStatus == ExpActive
	if wasActive {
		ev.CurrentStatus = ExpStopped
	} else {
		ev.CurrentStatus = ExpCancelled
	}
	m.stats.AbortedOrCancelled++
	st := m.getOrCreateStructureLocked(ev.ParticipantIDs[0], ev.ParticipantIDs[1], now)
	st.Timelines.Intimacy = appendBounded(st.Timelines.Intimacy, TimelineEntry{
		TimelineEntryID: fmt.Sprintf("tl_int_abort_%d_%s", now, expID),
		SourceEventID:   expID,
		Timestamp:       now,
		Participants:    ev.ParticipantIDs,
		Category:        string(ev.CurrentStatus),
		PreviousState:   "ActiveOrPending",
		CurrentState:    string(ev.CurrentStatus),
		Visibility:      "ParticipantsOnly",
	}, m.cfg.Timeline.MaxEntriesPerTimeline)
	m.mu.Unlock()

	if consentMgr != nil {
		_ = consentMgr.RevokeConsent(ev.ConsentReference, actorID, reason, now)
	}
	return nil
}

// CompleteExperience re-validates consent via consent.Manager.CompleteInteraction,
// enforces idempotency by ExperienceID, computes independent asymmetric evaluations,
// and updates SexualHistory & IntimacyTimeline WITHOUT automatically altering PartnershipStatus.
func (m *Manager) CompleteExperience(
	expID string,
	consentMgr *consent.Manager,
	imMgr *intimacy.Manager,
	now int64,
) error {
	m.mu.Lock()
	ev, ok := m.experiences[expID]
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("experience %s not found", expID)
	}
	if _, already := m.seenCompleted[expID]; already {
		m.mu.Unlock()
		return nil // idempotent
	}
	if ev.CurrentStatus != ExpActive {
		m.mu.Unlock()
		return fmt.Errorf("experience %s is not Active (%s)", expID, ev.CurrentStatus)
	}
	m.mu.Unlock()

	if consentMgr == nil {
		return fmt.Errorf("consent.Manager required")
	}
	if err := consentMgr.CompleteInteraction(ev.ConsentReference, string(ev.ExperienceType), ev.ConsentVersion, now); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if _, already := m.seenCompleted[expID]; already {
		return nil
	}
	m.seenCompleted[expID] = struct{}{}
	ev.CurrentStatus = ExpCompleted
	ev.CompletedAt = now

	a, b := ev.ParticipantIDs[0], ev.ParticipantIDs[1]
	if imMgr != nil {
		profA, _ := imMgr.GetProfile(a)
		profB, _ := imMgr.GetProfile(b)
		stA, _ := imMgr.GetState(a, b)
		stB, _ := imMgr.GetState(b, a)
		ev.Evaluations[a] = ComputeIndependentEvaluation(a, profA, stA, ev.ExperienceType)
		ev.Evaluations[b] = ComputeIndependentEvaluation(b, profB, stB, ev.ExperienceType)
	}

	st := m.getOrCreateStructureLocked(a, b, now)
	if ev.ExperienceType.IsSexual() {
		st.SexualHistory.HasSexualHistory = true
		if st.SexualHistory.FirstIntimateExperienceAt == 0 {
			st.SexualHistory.FirstIntimateExperienceAt = now
		}
		st.SexualHistory.LastIntimateExperienceAt = now
		st.SexualHistory.CompletedExperienceCount++
	}
	st.Timelines.Intimacy = appendBounded(st.Timelines.Intimacy, TimelineEntry{
		TimelineEntryID: fmt.Sprintf("tl_int_%d_%s", now, expID),
		SourceEventID:   expID,
		Timestamp:       now,
		Participants:    ev.ParticipantIDs,
		Category:        string(ev.ExperienceType),
		PreviousState:   "Active",
		CurrentState:    "Completed",
		Visibility:      "ParticipantsOnly",
	}, m.cfg.Timeline.MaxEntriesPerTimeline)
	st.LastUpdatedAt = now
	m.stats.CompletedExperiences++
	return nil
}

// ConfirmPartnership transitions PartnershipStatus ONLY on explicit mutual confirmation.
func (m *Manager) ConfirmPartnership(a, b string, status PartnershipStatus, nonsexual, casual, fwb bool, sourceEventID string, now int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.getOrCreateStructureLocked(a, b, now)
	if err := ValidatePartnershipTransition(st, status, true, sourceEventID, now, m.cfg.Timeline.MaxEntriesPerTimeline); err != nil {
		return err
	}
	st.IsNonsexualAgreed = nonsexual
	st.IsCasualAgreed = casual
	st.IsFWBAgreed = fwb
	m.stats.PartnershipTransitions++
	return nil
}

// RefreshClassifications updates descriptive tags across active structures in O(E_active).
func (m *Manager) RefreshClassifications(relCog *relcognition.Manager, imMgr *intimacy.Manager) {
	m.mu.Lock()
	defer m.mu.Unlock()

	var ord, cls, unreq, mutUnexp, romPart, nonsexPart, cas, sit int
	for _, st := range m.structures {
		var pair *relcognition.RelationshipPair
		if relCog != nil {
			pair, _ = relCog.GetPair(st.AgentA, st.AgentB)
		}
		var imA, imB *intimacy.TargetIntimacyState
		if imMgr != nil {
			imA, _ = imMgr.GetState(st.AgentA, st.AgentB)
			imB, _ = imMgr.GetState(st.AgentB, st.AgentA)
		}
		ClassifyRelationshipForm(st, pair, imA, imB, m.cfg)
		for _, f := range st.DescriptiveForms {
			switch f {
			case FormOrdinaryFriendship:
				ord++
			case FormCloseFriendship:
				cls++
			case FormUnrequitedLove:
				unreq++
			case FormMutualUnexpressedInterest:
				mutUnexp++
			case FormRomanticPartnership:
				romPart++
			case FormNonsexualPartnership:
				nonsexPart++
			case FormCasualIntimateRelationship, FormFriendsWithBenefits:
				cas++
			case FormSituationship:
				sit++
			}
		}
	}
	m.stats.OrdinaryFriendships = ord
	m.stats.CloseFriendships = cls
	m.stats.UnrequitedLoves = unreq
	m.stats.MutualUnexpressedInterests = mutUnexp
	m.stats.RomanticPartnerships = romPart
	m.stats.NonsexualPartnerships = nonsexPart
	m.stats.CasualIntimateRels = cas
	m.stats.Situationships = sit
}

func (m *Manager) GetExperience(id string) (*IntimateExperienceEvent, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ev, ok := m.experiences[id]
	return ev, ok
}

func (m *Manager) Stats() IntimateFormsStats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.stats
}

func (m *Manager) SnapshotState() PersistedState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ps := PersistedState{Stats: m.stats}
	for _, st := range m.structures {
		ps.Structures = append(ps.Structures, st)
	}
	sort.Slice(ps.Structures, func(i, j int) bool { return ps.Structures[i].PairID < ps.Structures[j].PairID })
	for _, ev := range m.experiences {
		ps.Experiences = append(ps.Experiences, ev)
	}
	for id := range m.seenCompleted {
		ps.CompletedIDs = append(ps.CompletedIDs, id)
	}
	sort.Strings(ps.CompletedIDs)
	return ps
}

func (m *Manager) RestoreState(ps PersistedState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.structures = make(map[string]*RelationshipStructure, len(ps.Structures))
	m.experiences = make(map[string]*IntimateExperienceEvent, len(ps.Experiences))
	m.seenCompleted = make(map[string]struct{}, len(ps.CompletedIDs))
	m.stats = ps.Stats
	for _, st := range ps.Structures {
		m.structures[st.PairID] = st
	}
	for _, ev := range ps.Experiences {
		m.experiences[ev.ExperienceID] = ev
	}
	for _, id := range ps.CompletedIDs {
		m.seenCompleted[id] = struct{}{}
	}
}
