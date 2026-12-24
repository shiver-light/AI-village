package socialinfo

import (
	"fmt"
	"sort"
	"sync"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/personality"
)

type SocialInfoStats struct {
	ObjectiveFactsCount   int   `json:"objective_facts_count"`
	TotalBeliefRecords    int   `json:"total_belief_records"`
	TransmissionsSent     int64 `json:"transmissions_sent"`
	CircularDeduplications int64 `json:"circular_deduplications"`
	DistortionsApplied    int64 `json:"distortions_applied"`
	CorrectionsApplied    int64 `json:"corrections_applied"`
	SecretsCreated        int   `json:"secrets_created"`
	SecretsDisclosed      int64 `json:"secrets_disclosed"`
	UnauthorizedAccess    int64 `json:"unauthorized_access"` // Must remain 0
}

type PersistedState struct {
	Identities    map[string]SocialIdentityProfile `json:"identities,omitempty"`
	Propositions  map[string]*SocialProposition    `json:"propositions,omitempty"`
	Beliefs       []*BeliefRecord                  `json:"beliefs,omitempty"`
	Transmissions []InformationTransmission        `json:"transmissions,omitempty"`
	Secrets       map[string]*SecretRecord         `json:"secrets,omitempty"`
	Reputations   map[string]*ObserverReputation   `json:"reputations,omitempty"`
	Stats         SocialInfoStats                  `json:"stats"`
}

type Manager struct {
	mu            sync.RWMutex
	cfg           config.SocialInfoConfig
	identities    map[string]SocialIdentityProfile
	propositions  map[string]*SocialProposition          // Layer 1 (Simulator-only)
	beliefs       map[string]map[string]*BeliefRecord    // agentID -> propID -> BeliefRecord
	transmissions []InformationTransmission              // Layer 4
	secrets       map[string]*SecretRecord               // secretID -> SecretRecord
	reputations   map[string]*ObserverReputation         // "obs|tgt|grp" -> rep
	seenTxIDs     map[string]struct{}                    // idempotent transmission tracking
	stats         SocialInfoStats
	seq           int64
}

func NewManager(cfg config.SocialInfoConfig) *Manager {
	if cfg.Performance.MaxBeliefsPerAgent <= 0 {
		cfg.Performance.MaxBeliefsPerAgent = 128
	}
	if cfg.Performance.MaxTransmissionsRetained <= 0 {
		cfg.Performance.MaxTransmissionsRetained = 500
	}
	return &Manager{
		cfg:          cfg,
		identities:   make(map[string]SocialIdentityProfile),
		propositions: make(map[string]*SocialProposition),
		beliefs:      make(map[string]map[string]*BeliefRecord),
		secrets:      make(map[string]*SecretRecord),
		reputations:  make(map[string]*ObserverReputation),
		seenTxIDs:    make(map[string]struct{}),
	}
}

func (m *Manager) InitAgent(agentID string, traits personality.Traits) SocialIdentityProfile {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.identities[agentID]; ok {
		return p
	}
	p := DeriveSocialIdentity(agentID, traits)
	m.identities[agentID] = p
	return p
}

// RecordObjectiveFact stores a Layer 1 objective fact (simulator-only).
func (m *Manager) RecordObjectiveFact(prop SocialProposition) {
	m.mu.Lock()
	defer m.mu.Unlock()
	cp := prop
	m.propositions[prop.PropositionID] = &cp
	m.stats.ObjectiveFactsCount = len(m.propositions)
}

func (m *Manager) getOrCreateBeliefLocked(agentID, propID, predicate string, now int64) *BeliefRecord {
	if m.beliefs[agentID] == nil {
		m.beliefs[agentID] = make(map[string]*BeliefRecord)
	}
	if b, ok := m.beliefs[agentID][propID]; ok {
		return b
	}
	b := &BeliefRecord{
		BeliefID:          fmt.Sprintf("bel_%s_%s", agentID, propID),
		OwnerAgentID:      agentID,
		PropositionID:     propID,
		BelievedPredicate: predicate,
		BeliefStrength:    0.50,
		Confidence:        0.0,
		Uncertainty:       1.0,
		SeenOrigins:       make(map[string]struct{}),
		FirstLearnedAt:    now,
		LastUpdatedAt:     now,
	}
	m.beliefs[agentID][propID] = b
	m.stats.TotalBeliefRecords++
	return b
}

// ObserveFact records a direct observation for an agent actually present in visibility range.
// Never reads TruthStatus; uses only observable predicate & context.
func (m *Manager) ObserveFact(observerID, propID, observablePredicate string, perceivedCred, directness, confBias float64, now int64) *BeliefRecord {
	m.mu.Lock()
	defer m.mu.Unlock()
	b := m.getOrCreateBeliefLocked(observerID, propID, observablePredicate, now)
	m.seq++
	ev := KnowledgeEvidence{
		EvidenceID:           fmt.Sprintf("ev_%d_%d", now, m.seq),
		RecipientID:          observerID,
		SourceAgentID:        observerID,
		ObservedContent:      observablePredicate,
		SourceType:           SrcDirectObservation,
		ActualSourceType:     SrcDirectObservation,
		RememberedSourceType: SrcDirectObservation,
		SourceReliability:    0.95,
		PerceivedCredibility: Clamp01(perceivedCred),
		Directness:           Clamp01(directness),
		Direction:            1.0,
		OriginReference:      "obs:" + propID + ":" + observerID,
		Timestamp:            now,
	}
	UpdateBeliefFromEvidence(b, ev, confBias, m.cfg)
	return b
}

// TransmitMessage sends a Layer 4 transmission from sender to recipient.
// Enforces privacy checks against SecretRecords and deduplicates circular provenance.
func (m *Manager) TransmitMessage(
	txID, senderID, recipientID, propID, predicate, originRef string,
	senderConfidence, perceivedCred float64,
	distort bool,
	confirmationBias float64,
	now int64,
) (*InformationTransmission, error) {
	if senderID == recipientID || senderID == "" || recipientID == "" {
		return nil, fmt.Errorf("invalid sender/recipient")
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	if txID != "" {
		if _, dup := m.seenTxIDs[txID]; dup {
			return nil, fmt.Errorf("duplicate transmission %s", txID)
		}
	}

	// Enforce Secret privacy: sender cannot transmit a Private secret to non-owner unless disclosed
	for _, sec := range m.secrets {
		if sec.PrivacyScope == "Private" && sec.Status == "Concealed" {
			for _, pid := range sec.RelatedPropIDs {
				if pid == propID && !sec.IsKnownBy(recipientID) {
					return nil, fmt.Errorf("transmission blocked: proposition %s is protected by concealed secret %s", propID, sec.SecretID)
				}
			}
		}
	}

	commPred, expConf, distTag := DistortPredicate(predicate, senderConfidence, distort)
	if distTag != "" {
		m.stats.DistortionsApplied++
	}
	if txID == "" {
		m.seq++
		txID = fmt.Sprintf("tx_%d_%d", now, m.seq)
	}
	m.seenTxIDs[txID] = struct{}{}

	tx := InformationTransmission{
		TransmissionID:        txID,
		SenderID:              senderID,
		RecipientIDs:          []string{recipientID},
		PropositionID:         propID,
		CommunicatedPredicate: commPred,
		ExpressedConfidence:   expConf,
		DistortionApplied:     distTag,
		OriginReference:       originRef,
		Visibility:            "ParticipantsOnly",
		Timestamp:             now,
	}
	m.transmissions = append(m.transmissions, tx)
	if len(m.transmissions) > m.cfg.Performance.MaxTransmissionsRetained {
		m.transmissions = m.transmissions[len(m.transmissions)-m.cfg.Performance.MaxTransmissionsRetained:]
	}
	m.stats.TransmissionsSent++

	b := m.getOrCreateBeliefLocked(recipientID, propID, commPred, now)
	if originRef != "" {
		if _, seen := b.SeenOrigins[originRef]; seen {
			m.stats.CircularDeduplications++
		}
	}
	b.BelievedPredicate = commPred
	m.seq++
	srcType := SrcSecondhand
	if distTag != "" {
		srcType = SrcRumor
	}
	ev := KnowledgeEvidence{
		EvidenceID:           fmt.Sprintf("ev_%d_%d", now, m.seq),
		RecipientID:          recipientID,
		SourceAgentID:        senderID,
		ObservedContent:      commPred,
		SourceType:           srcType,
		ActualSourceType:     srcType,
		RememberedSourceType: srcType,
		SourceReliability:    Clamp01(expConf),
		PerceivedCredibility: Clamp01(perceivedCred),
		Directness:           0.60,
		Direction:            1.0,
		OriginReference:      originRef,
		Timestamp:            now,
	}
	UpdateBeliefFromEvidence(b, ev, confirmationBias, m.cfg)
	return &tx, nil
}

// CorrectBelief applies contradicting or clarifying evidence without deleting historical transmissions.
func (m *Manager) CorrectBelief(recipientID, sourceID, propID, correctedPredicate string, cred, confBias float64, now int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	b := m.getOrCreateBeliefLocked(recipientID, propID, correctedPredicate, now)
	m.seq++
	ev := KnowledgeEvidence{
		EvidenceID:           fmt.Sprintf("ev_corr_%d_%d", now, m.seq),
		RecipientID:          recipientID,
		SourceAgentID:        sourceID,
		ObservedContent:      correctedPredicate,
		SourceType:           SrcDirectComm,
		ActualSourceType:     SrcDirectComm,
		RememberedSourceType: SrcDirectComm,
		SourceReliability:    0.95,
		PerceivedCredibility: Clamp01(cred),
		Directness:           0.95,
		Direction:            -1.0,
		OriginReference:      "corr:" + propID + ":" + sourceID,
		Timestamp:            now,
	}
	UpdateBeliefFromEvidence(b, ev, confBias, m.cfg)
	if b.BeliefStrength < 0.5 {
		b.BelievedPredicate = correctedPredicate
	}
	m.stats.CorrectionsApplied++
}

func (m *Manager) CreateSecret(
	secretID, secretType string,
	ownerIDs, propIDs []string,
	scope string,
	burden, anxiety, satisfaction float64,
	now int64,
) *SecretRecord {
	m.mu.Lock()
	defer m.mu.Unlock()
	sec := &SecretRecord{
		SecretID:            secretID,
		SecretType:          secretType,
		OwnerIDs:            append([]string(nil), ownerIDs...),
		RelatedPropIDs:      append([]string(nil), propIDs...),
		PrivacyScope:        scope,
		KnownBy:             append([]string(nil), ownerIDs...),
		PerceivedKnownBy:    append([]string(nil), ownerIDs...),
		SecrecyBurden:       Clamp01(burden),
		ExposureAnxiety:     Clamp01(anxiety),
		PrivateSatisfaction: Clamp01(satisfaction),
		CreatedAt:           now,
		Status:              "Concealed",
	}
	m.secrets[secretID] = sec
	m.stats.SecretsCreated = len(m.secrets)
	return sec
}

// DiscloseSecret authorizes an owner to disclose a secret to a specific recipient.
func (m *Manager) DiscloseSecret(secretID, actorID, recipientID string, now int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	sec, ok := m.secrets[secretID]
	if !ok {
		return fmt.Errorf("secret %s not found", secretID)
	}
	if !sec.IsOwner(actorID) {
		return fmt.Errorf("only secret owner can disclose %s", secretID)
	}
	if !sec.IsKnownBy(recipientID) {
		sec.KnownBy = append(sec.KnownBy, recipientID)
		sec.PerceivedKnownBy = append(sec.PerceivedKnownBy, recipientID)
	}
	sec.Status = "PartiallyDisclosed"
	sec.ExposureAnxiety = Clamp01(sec.ExposureAnxiety * 0.75)
	sec.SecrecyBurden = Clamp01(sec.SecrecyBurden * 0.80)
	m.stats.SecretsDisclosed++
	return nil
}

func (m *Manager) UpdateReputation(observerID, targetID, groupID string, honestyD, relD, kindD, confD float64, now int64) *ObserverReputation {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := observerID + "|" + targetID + "|" + groupID
	rep, ok := m.reputations[k]
	if !ok {
		rep = &ObserverReputation{
			ObserverID:      observerID,
			TargetID:        targetID,
			GroupID:         groupID,
			Honesty:         0.5,
			Reliability:     0.5,
			Kindness:        0.5,
			Competence:      0.5,
			Confidentiality: 0.5,
			MoralAlignment:  0.5,
		}
		m.reputations[k] = rep
	}
	rep.Honesty = Clamp01(rep.Honesty + honestyD)
	rep.Reliability = Clamp01(rep.Reliability + relD)
	rep.Kindness = Clamp01(rep.Kindness + kindD)
	rep.Confidentiality = Clamp01(rep.Confidentiality + confD)
	rep.UpdatedAt = now
	return rep
}

func (m *Manager) GetReputation(observerID, targetID, groupID string) (*ObserverReputation, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rep, ok := m.reputations[observerID+"|"+targetID+"|"+groupID]
	return rep, ok
}

func (m *Manager) EvaluateCollectiveBelief(propID, groupID string, memberIDs []string, publicOpinions map[string]string) CollectiveBeliefSummary {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if len(memberIDs) == 0 {
		return CollectiveBeliefSummary{PropositionID: propID, GroupID: groupID}
	}
	var privSupport, pubSupport, silent, unknown int
	var confSum float64
	for _, mid := range memberIDs {
		b := m.beliefs[mid][propID]
		if b == nil || b.Confidence < 0.05 {
			unknown++
		} else {
			confSum += b.Confidence
			if b.BeliefStrength >= 0.60 {
				privSupport++
			}
		}
		op, hasOp := publicOpinions[mid]
		if !hasOp || op == "Silent" {
			silent++
		} else if op == "Support" {
			pubSupport++
		}
	}
	n := float64(len(memberIDs))
	privRate := float64(privSupport) / n
	pubRate := float64(pubSupport) / n
	return CollectiveBeliefSummary{
		PropositionID:              propID,
		GroupID:                    groupID,
		PrivateSupportRate:         privRate,
		PublicSupportRate:          pubRate,
		SilenceRate:                float64(silent) / n,
		UnknownRate:                float64(unknown) / n,
		AverageConfidence:          confSum / n,
		PluralisticIgnoranceActive: privRate >= 0.55 && pubRate <= 0.25,
	}
}

func (m *Manager) GetBelief(agentID, propID string) (*BeliefRecord, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if m.beliefs[agentID] == nil {
		return nil, false
	}
	b, ok := m.beliefs[agentID][propID]
	return b, ok
}

func (m *Manager) CompareRealities(propID string) *RealityComparison {
	m.mu.RLock()
	defer m.mu.RUnlock()
	rc := &RealityComparison{
		Proposition: m.propositions[propID],
		Beliefs:     make(map[string]*BeliefRecord),
	}
	for aid, bmap := range m.beliefs {
		if b, ok := bmap[propID]; ok {
			rc.Beliefs[aid] = b
		}
	}
	for _, tx := range m.transmissions {
		if tx.PropositionID == propID {
			rc.Transmissions = append(rc.Transmissions, tx)
		}
	}
	return rc
}

func (m *Manager) AgentKnowledgeSummary(agentID string) map[string]any {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var bels []*BeliefRecord
	for _, b := range m.beliefs[agentID] {
		bels = append(bels, b)
	}
	sort.Slice(bels, func(i, j int) bool { return bels[i].LastUpdatedAt > bels[j].LastUpdatedAt })
	var ownedSecrets []*SecretRecord
	for _, sec := range m.secrets {
		if sec.IsOwner(agentID) {
			ownedSecrets = append(ownedSecrets, sec)
		}
	}
	var reps []*ObserverReputation
	for _, r := range m.reputations {
		if r.TargetID == agentID {
			reps = append(reps, r)
		}
	}
	return map[string]any{
		"agent_id":    agentID,
		"identity":    m.identities[agentID],
		"beliefs":     bels,
		"secrets":     ownedSecrets,
		"reputations": reps,
	}
}

func (m *Manager) Stats() SocialInfoStats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.stats
}

func (m *Manager) SnapshotState() PersistedState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ps := PersistedState{
		Identities:    make(map[string]SocialIdentityProfile, len(m.identities)),
		Propositions:  make(map[string]*SocialProposition, len(m.propositions)),
		Transmissions: append([]InformationTransmission(nil), m.transmissions...),
		Secrets:       make(map[string]*SecretRecord, len(m.secrets)),
		Reputations:   make(map[string]*ObserverReputation, len(m.reputations)),
		Stats:         m.stats,
	}
	for k, v := range m.identities {
		ps.Identities[k] = v
	}
	for k, v := range m.propositions {
		ps.Propositions[k] = v
	}
	for _, bmap := range m.beliefs {
		for _, b := range bmap {
			ps.Beliefs = append(ps.Beliefs, b)
		}
	}
	for k, v := range m.secrets {
		ps.Secrets[k] = v
	}
	for k, v := range m.reputations {
		ps.Reputations[k] = v
	}
	return ps
}

func (m *Manager) RestoreState(ps PersistedState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.identities = make(map[string]SocialIdentityProfile, len(ps.Identities))
	m.propositions = make(map[string]*SocialProposition, len(ps.Propositions))
	m.beliefs = make(map[string]map[string]*BeliefRecord)
	m.transmissions = append([]InformationTransmission(nil), ps.Transmissions...)
	m.secrets = make(map[string]*SecretRecord, len(ps.Secrets))
	m.reputations = make(map[string]*ObserverReputation, len(ps.Reputations))
	m.seenTxIDs = make(map[string]struct{}, len(ps.Transmissions))
	m.stats = ps.Stats

	for k, v := range ps.Identities {
		m.identities[k] = v
	}
	for k, v := range ps.Propositions {
		m.propositions[k] = v
	}
	for _, b := range ps.Beliefs {
		if m.beliefs[b.OwnerAgentID] == nil {
			m.beliefs[b.OwnerAgentID] = make(map[string]*BeliefRecord)
		}
		m.beliefs[b.OwnerAgentID][b.PropositionID] = b
	}
	for _, tx := range ps.Transmissions {
		m.seenTxIDs[tx.TransmissionID] = struct{}{}
	}
	for k, v := range ps.Secrets {
		m.secrets[k] = v
	}
	for k, v := range ps.Reputations {
		m.reputations[k] = v
	}
}
