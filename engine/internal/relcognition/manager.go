package relcognition

import (
	"fmt"
	"math"
	"sort"
	"sync"

	"between-mountains/engine/internal/config"
)

// PersistedState is the serializable snapshot of the entire relcognition Manager.
type PersistedState struct {
	Pairs      []*RelationshipPair                      `json:"pairs,omitempty"`
	Schemas    map[string]RelationshipSchemaProfile     `json:"schemas,omitempty"`
	Boundaries map[string][]PersonalRelationshipBoundary `json:"boundaries,omitempty"`
	ThirdParty []*ThirdPartyRelationshipBelief          `json:"third_party,omitempty"`
}

// Manager manages sparse active RelationshipPairs, schemas, boundaries, and third-party beliefs.
type Manager struct {
	mu         sync.RWMutex
	cfg        config.RelCognitionConfig
	pairs      map[string]*RelationshipPair
	schemas    map[string]RelationshipSchemaProfile
	boundaries map[string][]PersonalRelationshipBoundary
	thirdParty map[string]map[string]*ThirdPartyRelationshipBelief // pairID -> observerID -> belief
	seenEvents map[string]map[string]struct{}                      // "obs->tgt" -> set[eventID]
}

// NewManager creates a sparse Relationship Cognition Manager.
func NewManager(cfg config.RelCognitionConfig) *Manager {
	if cfg.Evidence.MaxEventsPerPair <= 0 {
		cfg.Evidence.MaxEventsPerPair = 64
	}
	if cfg.Evidence.RecencyHalfLifeHours <= 0 {
		cfg.Evidence.RecencyHalfLifeHours = 168.0
	}
	if cfg.Discrepancy.SignificantGapThreshold <= 0 {
		cfg.Discrepancy.SignificantGapThreshold = 0.25
	}
	if cfg.Biases.PluralisticIgnoranceThresh <= 0 {
		cfg.Biases.PluralisticIgnoranceThresh = 0.45
	}
	if cfg.ThirdParty.MaxObserversPerPair <= 0 {
		cfg.ThirdParty.MaxObserversPerPair = 24
	}
	return &Manager{
		cfg:        cfg,
		pairs:      make(map[string]*RelationshipPair),
		schemas:    make(map[string]RelationshipSchemaProfile),
		boundaries: make(map[string][]PersonalRelationshipBoundary),
		thirdParty: make(map[string]map[string]*ThirdPartyRelationshipBelief),
		seenEvents: make(map[string]map[string]struct{}),
	}
}

func (m *Manager) SetSchema(schema RelationshipSchemaProfile) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.schemas[schema.AgentID] = schema
}

func (m *Manager) getSchemaLocked(agentID string) RelationshipSchemaProfile {
	if s, ok := m.schemas[agentID]; ok {
		return s
	}
	s := DefaultSchemaProfile(agentID, m.cfg)
	m.schemas[agentID] = s
	return s
}

func newDirectional(observerID, targetID string, now int64) *DirectionalRelationship {
	return &DirectionalRelationship{
		ObserverID: observerID,
		TargetID:   targetID,
		Dimensions: DefaultDirectionalDimensions(),
		Identity: RelationshipIdentity{
			Structural: []StructuralType{StructuralAcquaintance},
			Social:     []SocialType{SocialAcquaintance},
			Romantic:   []RomanticType{RomanticNone},
		},
		Belief: NewInitialBelief(observerID, targetID),
		Expectations: RelationshipExpectation{
			Desired:               ExpectationVector{ContactFrequency: 0.4, EmotionalSupport: 0.5, PrivacyRespect: 0.7},
			Expected:              ExpectationVector{ContactFrequency: 0.3, EmotionalSupport: 0.4, PrivacyRespect: 0.6},
			BelievedTargetExpects: ExpectationVector{ContactFrequency: 0.3, EmotionalSupport: 0.4, PrivacyRespect: 0.6},
		},
		Uncertainty: RelationshipUncertainty{
			StatusUncertainty:      0.8,
			ReciprocityUncertainty: 0.8,
			FutureUncertainty:      0.8,
			BoundaryUncertainty:    0.8,
			Overall:                0.8,
		},
		LastUpdatedAt: now,
	}
}

// GetOrCreatePair returns the sparse RelationshipPair for (a,b), creating it if absent.
func (m *Manager) GetOrCreatePair(a, b string, now int64) *RelationshipPair {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.getOrCreatePairLocked(a, b, now)
}

func (m *Manager) getOrCreatePairLocked(a, b string, now int64) *RelationshipPair {
	if a == b || a == "" || b == "" {
		return nil
	}
	ax, bx := NormalizePair(a, b)
	key := ax + "|" + bx
	if p, ok := m.pairs[key]; ok {
		return p
	}
	p := &RelationshipPair{
		PairID:        key,
		AgentA:        ax,
		AgentB:        bx,
		DirectionAtoB: newDirectional(ax, bx, now),
		DirectionBtoA: newDirectional(bx, ax, now),
		CreatedAt:     now,
		LastUpdatedAt: now,
	}
	m.pairs[key] = p
	return p
}

// GetPair returns an existing pair without allocating.
func (m *Manager) GetPair(a, b string) (*RelationshipPair, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.pairs[PairKey(a, b)]
	return p, ok
}

// GetDirection returns the directional relationship observer -> target.
func (m *Manager) GetDirection(observerID, targetID string) (*DirectionalRelationship, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.pairs[PairKey(observerID, targetID)]
	if !ok {
		return nil, false
	}
	if p.AgentA == observerID {
		return p.DirectionAtoB, true
	}
	return p.DirectionBtoA, true
}

// GetRepresentation returns the 4-layer RelationshipRepresentation for (a, b).
func (m *Manager) GetRepresentation(a, b string) *RelationshipRepresentation {
	m.mu.RLock()
	defer m.mu.RUnlock()
	key := PairKey(a, b)
	p, ok := m.pairs[key]
	if !ok {
		return nil
	}
	rep := &RelationshipRepresentation{
		PairID:          key,
		APerception:     &p.DirectionAtoB.Belief,
		BPerception:     &p.DirectionBtoA.Belief,
		MutualAgreement: append([]RelationshipAgreement(nil), p.Agreements...),
	}
	if tpMap, exists := m.thirdParty[key]; exists {
		for _, tb := range tpMap {
			rep.ThirdPartyBeliefs = append(rep.ThirdPartyBeliefs, *tb)
		}
		sort.Slice(rep.ThirdPartyBeliefs, func(i, j int) bool {
			return rep.ThirdPartyBeliefs[i].ThirdPartyID < rep.ThirdPartyBeliefs[j].ThirdPartyID
		})
	}
	return rep
}

// RecordSharedInteraction records an objective shared event once on the pair and independently
// updates each agent's directional perception, dimensions, belief, and meta-perception.
func (m *Manager) RecordSharedInteraction(
	eventID, actorID, targetID, eventType, signalHint string,
	valence, intensity float64,
	actorAttr, targetAttr AttractionSnapshot,
	now int64,
) {
	if actorID == targetID || actorID == "" || targetID == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	pair := m.getOrCreatePairLocked(actorID, targetID, now)
	if pair == nil {
		return
	}
	// Deduplicate shared event at pair level
	if eventID != "" {
		for _, se := range pair.SharedEvents {
			if se.EventID == eventID {
				goto updateDirections
			}
		}
	}
	pair.SharedEvents = append(pair.SharedEvents, SharedEventRecord{
		EventID:   eventID,
		EventType: eventType,
		ActorID:   actorID,
		TargetID:  targetID,
		Timestamp: now,
		Intensity: Clamp01(intensity),
	})
	if len(pair.SharedEvents) > m.cfg.Evidence.MaxEventsPerPair {
		pair.SharedEvents = pair.SharedEvents[len(pair.SharedEvents)-m.cfg.Evidence.MaxEventsPerPair:]
	}

updateDirections:
	pair.LastInteractionAt = now
	pair.LastUpdatedAt = now

	diag := 0.30
	if w, ok := m.cfg.Evidence.DiagnosticityWeights[eventType]; ok && w > 0 {
		diag = w
	}

	var actorDir, targetDir *DirectionalRelationship
	if pair.AgentA == actorID {
		actorDir = pair.DirectionAtoB
		targetDir = pair.DirectionBtoA
	} else {
		actorDir = pair.DirectionBtoA
		targetDir = pair.DirectionAtoB
	}

	m.applyEvidenceToDirectionLocked(actorDir, eventID, eventType, signalHint, valence, diag, intensity, 0.85, now)
	m.applyEvidenceToDirectionLocked(targetDir, eventID, eventType, signalHint, valence, diag, intensity, 0.80, now)

	UpdateBeliefAndMeta(actorDir, actorAttr, m.getSchemaLocked(actorID), m.cfg, now)
	UpdateBeliefAndMeta(targetDir, targetAttr, m.getSchemaLocked(targetID), m.cfg, now)

	if m.cfg.Modules.DiscrepancyTracking {
		pair.Discrepancy = ComputePairDiscrepancy(pair, m.cfg.Biases.PluralisticIgnoranceThresh, m.cfg.Discrepancy.SignificantGapThreshold)
	}
}

func (m *Manager) applyEvidenceToDirectionLocked(
	dir *DirectionalRelationship,
	eventID, source, signalHint string,
	valence, diag, intensity, reliability float64,
	now int64,
) {
	dirKey := dir.ObserverID + "->" + dir.TargetID
	if eventID != "" {
		if m.seenEvents[dirKey] == nil {
			m.seenEvents[dirKey] = make(map[string]struct{})
		}
		if _, dup := m.seenEvents[dirKey][eventID]; dup {
			return
		}
		m.seenEvents[dirKey][eventID] = struct{}{}
	}

	ev := RelationshipEvidence{
		EventID:       eventID,
		Source:        source,
		Valence:       math.Max(-1, math.Min(1, valence)),
		Diagnosticity: Clamp01(diag),
		Reliability:   Clamp01(reliability),
		SignalHint:    signalHint,
		Timestamp:     now,
	}
	dir.EvidenceLog = append(dir.EvidenceLog, ev)
	if len(dir.EvidenceLog) > m.cfg.Evidence.MaxEventsPerPair {
		dir.EvidenceLog = dir.EvidenceLog[len(dir.EvidenceLog)-m.cfg.Evidence.MaxEventsPerPair:]
	}

	// Update directional dimensions based on valence & intensity
	step := Clamp01(intensity) * (0.04 + 0.06*diag)
	d := &dir.Dimensions
	d.SharedHistory = Clamp01(d.SharedHistory + 0.02*Clamp01(intensity))
	d.TimeInvestment = Clamp01(d.TimeInvestment + 0.025*Clamp01(intensity))
	d.Predictability = Clamp01(d.Predictability + 0.015)

	if valence >= 0 {
		gain := step * valence
		d.EmotionalCloseness += gain * 0.8
		d.EmotionalSafety += gain * 0.6
		d.PerceivedResponsiveness += gain * 0.7
		d.GeneralTrust += gain * 0.5
		d.BenevolenceTrust += gain * 0.5
		d.EmotionalInvestment += gain * 0.5
		d.WillingnessToMaintain += gain * 0.4
		if signalHint == "trust" || source == "private_disclosure" {
			d.EmotionalTrust += gain * 0.9
			d.ConfidentialityTrust += gain * 0.8
		}
		if source == "emotional_support" || source == "proactive_help" {
			d.Gratitude += gain * 0.8
			d.Compassion += gain * 0.5
			d.Attachment += gain * 0.4
		}
	} else {
		loss := step * (-valence)
		d.Disappointment += loss * 0.8
		d.Resentment += loss * 0.6
		d.Distrust += loss * 0.6
		d.GeneralTrust -= loss * 0.5
		d.EmotionalSafety -= loss * 0.6
		d.Avoidance += loss * 0.5
		d.EmotionalExhaustion += loss * 0.4
		if source == "boundary_violation" {
			d.Grievance += loss * 1.1
			d.EmotionalSafety -= loss * 0.8
		}
	}
	d.ClampAll()
	dir.LastUpdatedAt = now
}

// ProposeAgreement adds a new agreement proposal to the RelationshipPair.
func (m *Manager) ProposeAgreement(id, agType, proposerID, responderID string, terms []string, exclusivity bool, privacyRule string, now int64) (RelationshipAgreement, error) {
	if proposerID == responderID || proposerID == "" || responderID == "" {
		return RelationshipAgreement{}, fmt.Errorf("invalid proposer/responder")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	pair := m.getOrCreatePairLocked(proposerID, responderID, now)
	expirySec := int64(m.cfg.Agreements.ProposalExpiryHours * 3600.0)
	ag := ProposeAgreement(id, agType, proposerID, responderID, terms, exclusivity, privacyRule, now, expirySec)
	pair.Agreements = append(pair.Agreements, ag)
	pair.LastUpdatedAt = now
	return ag, nil
}

// AcceptAgreement confirms an agreement if responderID and version match.
func (m *Manager) AcceptAgreement(proposerOrA, responderID, agreementID string, version uint64, now int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	pair, ok := m.pairs[PairKey(proposerOrA, responderID)]
	if !ok {
		return fmt.Errorf("pair not found")
	}
	for i := range pair.Agreements {
		if pair.Agreements[i].AgreementID == agreementID {
			if err := pair.Agreements[i].AcceptAgreement(responderID, version, now); err != nil {
				return err
			}
			m.syncConfirmedAgreementLocked(pair, pair.Agreements[i])
			pair.LastUpdatedAt = now
			return nil
		}
	}
	return fmt.Errorf("agreement %s not found", agreementID)
}

func (m *Manager) syncConfirmedAgreementLocked(pair *RelationshipPair, ag RelationshipAgreement) {
	excl := 0.0
	if ag.Exclusivity {
		excl = 1.0
	}
	for _, dir := range []*DirectionalRelationship{pair.DirectionAtoB, pair.DirectionBtoA} {
		dir.Expectations.MutuallyAgreed.Exclusivity = excl
		dir.Expectations.MutuallyAgreed.Commitment = math.Max(dir.Expectations.MutuallyAgreed.Commitment, 0.7)
		switch ag.AgreementType {
		case "BestFriend":
			dir.Identity.AddSocial(SocialBestFriend)
		case "Friendship":
			dir.Identity.AddSocial(SocialFriend)
		case "RomanticPartner", "ExclusiveDating":
			dir.Identity.AddRomantic(RomanticPartner)
			dir.Belief.Hypotheses["RomanticPartner"] = 0.95
			dir.Belief.PrimaryLabel = "RomanticPartner"
		}
	}
}

// RevokeAgreement allows unilateral revocation by either party; preserves Historical identity.
func (m *Manager) RevokeAgreement(a, b, agreementID, actorID string, now int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	pair, ok := m.pairs[PairKey(a, b)]
	if !ok {
		return fmt.Errorf("pair not found")
	}
	for i := range pair.Agreements {
		if pair.Agreements[i].AgreementID == agreementID {
			wasConfirmed := pair.Agreements[i].Status == AgreementMutuallyConfirmed
			agType := pair.Agreements[i].AgreementType
			if err := pair.Agreements[i].RevokeAgreement(actorID, now); err != nil {
				return err
			}
			if wasConfirmed {
				for _, dir := range []*DirectionalRelationship{pair.DirectionAtoB, pair.DirectionBtoA} {
					if agType == "RomanticPartner" || agType == "ExclusiveDating" {
						dir.Identity.AddHistorical(HistFormerPartner)
						dir.Identity.AddRomantic(RomanticFormerPartner)
					} else if agType == "BestFriend" || agType == "Friendship" {
						dir.Identity.AddHistorical(HistFormerFriend)
					}
					dir.Expectations.MutuallyAgreed = ExpectationVector{}
				}
			}
			pair.LastUpdatedAt = now
			return nil
		}
	}
	return fmt.Errorf("agreement %s not found", agreementID)
}

// AddBoundary registers or updates an agent's personal boundary.
func (m *Manager) AddBoundary(b PersonalRelationshipBoundary) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b.Severity = Clamp01(b.Severity)
	list := m.boundaries[b.OwnerID]
	for i := range list {
		if list[i].TargetID == b.TargetID && list[i].BoundaryType == b.BoundaryType {
			list[i] = b
			m.boundaries[b.OwnerID] = list
			return
		}
	}
	m.boundaries[b.OwnerID] = append(list, b)
}

// GetBoundaries returns all personal boundaries owned by ownerID.
func (m *Manager) GetBoundaries(ownerID string) []PersonalRelationshipBoundary {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]PersonalRelationshipBoundary, len(m.boundaries[ownerID]))
	copy(out, m.boundaries[ownerID])
	return out
}

// CheckActionAllowed checks whether targetID's boundaries allow actorID to perform actionType.
func (m *Manager) CheckActionAllowed(actorID, targetID, actionType string) (bool, string) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return CanPerformAction(m.boundaries[targetID], actorID, actionType)
}

// RecordThirdPartyObservation updates a sparse observer's subjective belief about (a, b).
func (m *Manager) RecordThirdPartyObservation(observerID, a, b, observedType string, gain float64, now int64) {
	if observerID == a || observerID == b || observerID == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	key := PairKey(a, b)
	if m.thirdParty[key] == nil {
		m.thirdParty[key] = make(map[string]*ThirdPartyRelationshipBelief)
	}
	tb, exists := m.thirdParty[key][observerID]
	if !exists {
		if len(m.thirdParty[key]) >= m.cfg.ThirdParty.MaxObserversPerPair {
			return
		}
		tb = &ThirdPartyRelationshipBelief{
			ThirdPartyID:  observerID,
			PairID:        key,
			BelievedTypes: make(map[string]float64),
		}
		m.thirdParty[key][observerID] = tb
	}
	if gain <= 0 {
		gain = m.cfg.ThirdParty.ObservationConfidenceGain
	}
	tb.BelievedTypes[observedType] = Clamp01(tb.BelievedTypes[observedType] + gain)
	tb.Confidence = Clamp01(tb.Confidence + 0.5*gain)
	tb.ObservationCount++
	tb.LastObservedAt = now
}

// RecordSocialDisclosure records what ownerID discloses about their relationship with targetID to audienceID.
func (m *Manager) RecordSocialDisclosure(ownerID, targetID, audienceID string, level int, label string, now int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	pair := m.getOrCreatePairLocked(ownerID, targetID, now)
	if pair == nil {
		return
	}
	dir := pair.DirectionAtoB
	if pair.AgentB == ownerID {
		dir = pair.DirectionBtoA
	}
	if level < 0 {
		level = 0
	}
	if level > 5 {
		level = 5
	}
	for i := range dir.Disclosures {
		if dir.Disclosures[i].AudienceID == audienceID {
			dir.Disclosures[i].Level = level
			dir.Disclosures[i].DisclosedLabel = label
			dir.Disclosures[i].DisclosedAt = now
			return
		}
	}
	dir.Disclosures = append(dir.Disclosures, SocialDisclosure{
		AudienceID:     audienceID,
		Level:          level,
		DisclosedLabel: label,
		DisclosedAt:    now,
	})
}

// StepDecay advances time-based decay and agreement expiry across active pairs in O(E_active).
func (m *Manager) StepDecay(dtHours float64, now int64) {
	if dtHours <= 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	tpDecay := m.cfg.ThirdParty.DecayPerHour * dtHours
	for pairID, pair := range m.pairs {
		for i := range pair.Agreements {
			ag := &pair.Agreements[i]
			if (ag.Status == AgreementProposed || ag.Status == AgreementPending || ag.Status == AgreementAcceptedByOne) &&
				ag.ExpiresAt > 0 && now > ag.ExpiresAt {
				ag.Status = AgreementExpired
			}
		}
		if tpMap, ok := m.thirdParty[pairID]; ok {
			for obsID, tb := range tpMap {
				tb.Confidence = Clamp01(tb.Confidence - tpDecay)
				if tb.Confidence <= 0.01 && now-tb.LastObservedAt > 720*3600 {
					delete(tpMap, obsID)
				}
			}
		}
	}
}

// AllPairsForAgent returns all active RelationshipPairs involving agentID.
func (m *Manager) AllPairsForAgent(agentID string) []*RelationshipPair {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*RelationshipPair
	for _, p := range m.pairs {
		if p.AgentA == agentID || p.AgentB == agentID {
			out = append(out, p)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].PairID < out[j].PairID
	})
	return out
}

// ActivePairCount returns the number of active pairs in the sparse graph.
func (m *Manager) ActivePairCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.pairs)
}

// SnapshotState exports the manager state for SQLite persistence.
func (m *Manager) SnapshotState() PersistedState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	st := PersistedState{
		Schemas:    make(map[string]RelationshipSchemaProfile, len(m.schemas)),
		Boundaries: make(map[string][]PersonalRelationshipBoundary, len(m.boundaries)),
	}
	for k, v := range m.schemas {
		st.Schemas[k] = v
	}
	for k, v := range m.boundaries {
		cp := make([]PersonalRelationshipBoundary, len(v))
		copy(cp, v)
		st.Boundaries[k] = cp
	}
	for _, p := range m.pairs {
		st.Pairs = append(st.Pairs, p)
	}
	sort.Slice(st.Pairs, func(i, j int) bool { return st.Pairs[i].PairID < st.Pairs[j].PairID })
	for _, tpMap := range m.thirdParty {
		for _, tb := range tpMap {
			st.ThirdParty = append(st.ThirdParty, tb)
		}
	}
	return st
}

// RestoreState restores manager state from a SQLite snapshot.
func (m *Manager) RestoreState(st PersistedState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.pairs = make(map[string]*RelationshipPair, len(st.Pairs))
	m.schemas = make(map[string]RelationshipSchemaProfile, len(st.Schemas))
	m.boundaries = make(map[string][]PersonalRelationshipBoundary, len(st.Boundaries))
	m.thirdParty = make(map[string]map[string]*ThirdPartyRelationshipBelief)
	m.seenEvents = make(map[string]map[string]struct{})

	for k, v := range st.Schemas {
		m.schemas[k] = v
	}
	for k, v := range st.Boundaries {
		cp := make([]PersonalRelationshipBoundary, len(v))
		copy(cp, v)
		m.boundaries[k] = cp
	}
	for _, p := range st.Pairs {
		m.pairs[p.PairID] = p
		for _, dir := range []*DirectionalRelationship{p.DirectionAtoB, p.DirectionBtoA} {
			if dir == nil {
				continue
			}
			dirKey := dir.ObserverID + "->" + dir.TargetID
			m.seenEvents[dirKey] = make(map[string]struct{}, len(dir.EvidenceLog))
			for _, ev := range dir.EvidenceLog {
				if ev.EventID != "" {
					m.seenEvents[dirKey][ev.EventID] = struct{}{}
				}
			}
		}
	}
	for _, tb := range st.ThirdParty {
		if m.thirdParty[tb.PairID] == nil {
			m.thirdParty[tb.PairID] = make(map[string]*ThirdPartyRelationshipBelief)
		}
		m.thirdParty[tb.PairID][tb.ThirdPartyID] = tb
	}
}
