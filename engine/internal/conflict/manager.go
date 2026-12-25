package conflict

import (
	"fmt"
	"sort"
	"sync"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/relcognition"
)

// TriggerInput carries the objective event parameters for TriggerOrMergeConflict.
type TriggerInput struct {
	InitiatorID       string
	ResponderID       string
	TriggerType       ConflictTriggerType
	SurfaceIssue      string
	ObjectiveSeverity float64
	Ambiguity         float64
	UnderlyingNeeds   []UnderlyingNeed
	TrustAtoB         float64
	TrustBtoA         float64
	SentimentAtoB     float64
	SentimentBtoA     float64
	StressA           float64
	StressB           float64
	Now               int64
}

// ApologyInput carries parameters for OfferApology.
type ApologyInput struct {
	EpisodeID             string
	SenderID              string
	ReceiverID            string
	InternalMotivation    ApologyMotivation
	AcknowledgesHarm      float64
	AcceptsResponsibility float64
	OffersRepair          float64
	ExpressesRegret       float64
	DefensiveQualifier    float64
	ReceiverTrust         float64
	ReceiverNSO           float64
	CommitmentDesc        string
	CommitmentDueAt       int64
	Now                   int64
}

// AgentConflictSummary provides a per-agent view for HTTP/Godot inspection.
type AgentConflictSummary struct {
	AgentID     string                          `json:"agent_id"`
	Profile     ConflictHandlingProfile         `json:"profile"`
	Episodes    []*ConflictEpisode              `json:"episodes"`
	Grievances  []*GrievanceMemory              `json:"grievances"`
	Withdrawals []*CommunicationWithdrawalState `json:"withdrawals"`
	Apologies   []*ApologyRecord                `json:"apologies"`
	Commitments []*RepairCommitment             `json:"commitments"`
}

// ConflictStats provides aggregate metrics for /conflicts/statistics.
type ConflictStats struct {
	TotalEpisodes              int                        `json:"total_episodes"`
	ActiveEpisodes             int                        `json:"active_episodes"`
	ResolvedEpisodes           int                        `json:"resolved_episodes"`
	SurfaceReconciledEpisodes  int                        `json:"surface_reconciled_episodes"`
	TotalGrievances            int                        `json:"total_grievances"`
	ActiveWithdrawals          int                        `json:"active_withdrawals"`
	BoundaryWithdrawals        int                        `json:"boundary_withdrawals"`
	TotalApologies             int                        `json:"total_apologies"`
	AcceptedApologies          int                        `json:"accepted_apologies"`
	TotalCommitments           int                        `json:"total_commitments"`
	FulfilledCommitments       int                        `json:"fulfilled_commitments"`
	BrokenCommitments          int                        `json:"broken_commitments"`
	StageDistribution          map[ConflictStage]int      `json:"stage_distribution"`
	TriggerDistribution        map[ConflictTriggerType]int `json:"trigger_distribution"`
}

// SnapshotPayload is serialized into SQLite WorldSnapshot.ConflictJSON.
type SnapshotPayload struct {
	Profiles    map[string]ConflictHandlingProfile       `json:"profiles,omitempty"`
	Episodes    map[string]*ConflictEpisode              `json:"episodes,omitempty"`
	Grievances  map[string][]*GrievanceMemory            `json:"grievances,omitempty"`
	Withdrawals map[string]*CommunicationWithdrawalState `json:"withdrawals,omitempty"`
	Apologies   []*ApologyRecord                         `json:"apologies,omitempty"`
	Commitments []*RepairCommitment                      `json:"commitments,omitempty"`
	Seq         int64                                    `json:"seq"`
}

// Manager manages sparse conflict state across all agents.
type Manager struct {
	mu          sync.RWMutex
	cfg         config.ConflictConfig
	profiles    map[string]ConflictHandlingProfile
	traits      map[string]personality.Traits
	episodes    map[string]*ConflictEpisode              // episodeID -> episode
	pairIndex   map[string][]string                      // pairKey -> []episodeID
	grievances  map[string][]*GrievanceMemory            // pairKey -> grievances
	withdrawals map[string]*CommunicationWithdrawalState // dirKey(withdrawer|target) -> state
	apologies   []*ApologyRecord
	commitments []*RepairCommitment
	seq         int64
}

// NewManager creates a new sparse conflict Manager.
func NewManager(cfg config.ConflictConfig) *Manager {
	return &Manager{
		cfg:         cfg,
		profiles:    make(map[string]ConflictHandlingProfile),
		traits:      make(map[string]personality.Traits),
		episodes:    make(map[string]*ConflictEpisode),
		pairIndex:   make(map[string][]string),
		grievances:  make(map[string][]*GrievanceMemory),
		withdrawals: make(map[string]*CommunicationWithdrawalState),
	}
}

func dirKey(a, b string) string {
	return a + "->" + b
}

// InitAgent initializes an agent's ConflictHandlingProfile from Big Five + personality traits.
func (m *Manager) InitAgent(agentID string, t personality.Traits) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.traits[agentID] = t
	m.profiles[agentID] = ConflictHandlingProfile{
		AgentID:               agentID,
		Collaborating:         clamp01(0.30 + 0.35*t.Agreeableness + 0.25*t.Openness + 0.15*t.Empathy),
		Compromising:          clamp01(0.35 + 0.30*t.Agreeableness + 0.20*t.Conscientiousness),
		Competing:             clamp01(0.20 + 0.35*(1-t.Agreeableness) + 0.25*t.Ambition + 0.15*t.Independence),
		Avoiding:              clamp01(0.20 + 0.35*(1-t.Extraversion) + 0.25*t.Neuroticism),
		Accommodating:         clamp01(0.20 + 0.40*t.Agreeableness - 0.20*t.Independence),
		FloodingThreshold:     clamp01(0.82 - 0.28*t.Neuroticism + 0.10*t.Conscientiousness),
		CoolingRate:           clamp01(0.25 + 0.30*(1-t.Neuroticism) + 0.20*t.Conscientiousness),
		RepairTendency:        clamp01(0.25 + 0.35*t.Agreeableness + 0.25*t.Empathy + 0.15*t.Conscientiousness),
		ForgivenessPropensity: clamp01(0.25 + 0.40*t.Agreeableness + 0.25*t.Empathy - 0.20*t.Neuroticism),
		ResentmentRetention:   clamp01(0.25 + 0.35*t.Neuroticism + 0.20*t.Jealousy - 0.20*t.Agreeableness),
	}
}

func (m *Manager) getProfileLocked(id string) ConflictHandlingProfile {
	if p, ok := m.profiles[id]; ok {
		return p
	}
	return ConflictHandlingProfile{
		AgentID:               id,
		Collaborating:         0.5,
		Compromising:          0.5,
		Competing:             0.4,
		Avoiding:              0.4,
		Accommodating:         0.4,
		FloodingThreshold:     0.72,
		CoolingRate:           0.35,
		RepairTendency:        0.5,
		ForgivenessPropensity: 0.5,
		ResentmentRetention:   0.4,
	}
}

// TriggerOrMergeConflict records a new conflict episode or merges into an active episode within the merge window.
func (m *Manager) TriggerOrMergeConflict(in TriggerInput) *ConflictEpisode {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.cfg.Enabled || !m.cfg.Modules.ConflictTriggers {
		return nil
	}
	if in.InitiatorID == "" || in.ResponderID == "" || in.InitiatorID == in.ResponderID {
		return nil
	}
	a, b := relcognition.NormalizePair(in.InitiatorID, in.ResponderID)
	pk := relcognition.PairKey(a, b)

	// Merge window check (default 48h = 172800s if unset)
	mergeWindowSec := int64(m.cfg.Dynamics.ConflictMergeWindowHours * 3600)
	if mergeWindowSec <= 0 {
		mergeWindowSec = 48 * 3600
	}

	var ep *ConflictEpisode
	for _, eid := range m.pairIndex[pk] {
		cand := m.episodes[eid]
		if cand != nil && !cand.Resolved && (in.Now-cand.LastActivityAt) <= mergeWindowSec {
			ep = cand
			break
		}
	}

	isNew := ep == nil
	if isNew {
		m.seq++
		ep = &ConflictEpisode{
			ID:                fmt.Sprintf("ce_%d", m.seq),
			PairKey:           pk,
			AgentA:            a,
			AgentB:            b,
			InitiatorID:       in.InitiatorID,
			TriggerType:       in.TriggerType,
			SurfaceIssue:      in.SurfaceIssue,
			ObjectiveSeverity: clamp01(in.ObjectiveSeverity),
			Stage:             StageTriggered,
			GottmanCounts: map[string]map[GottmanPattern]int{
				a: make(map[GottmanPattern]int),
				b: make(map[GottmanPattern]int),
			},
			CreatedAt:      in.Now,
			LastActivityAt: in.Now,
		}
		m.episodes[ep.ID] = ep
		m.pairIndex[pk] = append(m.pairIndex[pk], ep.ID)
		m.pruneEpisodesLocked()
	} else {
		ep.LastActivityAt = in.Now
		if in.ObjectiveSeverity > ep.ObjectiveSeverity {
			ep.ObjectiveSeverity = clamp01(ep.ObjectiveSeverity*0.5 + in.ObjectiveSeverity*0.5)
		}
		if ep.Stage == StageCooling || ep.Stage == StageSurfaceReconciliation {
			ep.Stage = StageEscalating
			ep.SurfaceReconciliation = false
		}
	}

	// Build/update directional appraisals
	if ep.AppraisalAtoB == nil {
		ep.AppraisalAtoB = &DirectionalConflictAppraisal{
			SourceID: a, TargetID: b, PairKey: pk, EpisodeID: ep.ID,
			SurfaceIssue: in.SurfaceIssue, UnderlyingNeeds: in.UnderlyingNeeds,
		}
	}
	if ep.AppraisalBtoA == nil {
		ep.AppraisalBtoA = &DirectionalConflictAppraisal{
			SourceID: b, TargetID: a, PairKey: pk, EpisodeID: ep.ID,
			SurfaceIssue: in.SurfaceIssue, UnderlyingNeeds: in.UnderlyingNeeds,
		}
	}

	resentA, resentB := m.pairResentmentLocked(pk, a, b)
	ComputeAttributionAndFlooding(m.cfg, AttributionContext{
		Profile:               m.getProfileLocked(a),
		Traits:                m.traits[a],
		Trigger:               in.TriggerType,
		ObjectiveSeverity:     ep.ObjectiveSeverity,
		Ambiguity:             clamp01(in.Ambiguity),
		IsInitiator:           in.InitiatorID == a,
		RelationshipTrust:     in.TrustAtoB,
		RelationshipSentiment: in.SentimentAtoB,
		CurrentStress:         in.StressA,
		AccumulatedResentment: resentA,
		PriorFlooding:         ep.AppraisalAtoB.FloodingLevel,
	}, ep.AppraisalAtoB)
	ep.AppraisalAtoB.UpdatedAt = in.Now

	ComputeAttributionAndFlooding(m.cfg, AttributionContext{
		Profile:               m.getProfileLocked(b),
		Traits:                m.traits[b],
		Trigger:               in.TriggerType,
		ObjectiveSeverity:     ep.ObjectiveSeverity,
		Ambiguity:             clamp01(in.Ambiguity),
		IsInitiator:           in.InitiatorID == b,
		RelationshipTrust:     in.TrustBtoA,
		RelationshipSentiment: in.SentimentBtoA,
		CurrentStress:         in.StressB,
		AccumulatedResentment: resentB,
		PriorFlooding:         ep.AppraisalBtoA.FloodingLevel,
	}, ep.AppraisalBtoA)
	ep.AppraisalBtoA.UpdatedAt = in.Now

	if ep.AppraisalAtoB.IsFlooded || ep.AppraisalBtoA.IsFlooded {
		ep.Stage = StageFlooded
	} else if !isNew && (ep.AppraisalAtoB.Anger > 0.5 || ep.AppraisalBtoA.Anger > 0.5) {
		ep.Stage = StageEscalating
	}

	// Record/update grievance for the non-initiator (or both if high severity)
	if m.cfg.Modules.GrievanceMemory {
		m.recordGrievanceLocked(pk, in.ResponderID, in.InitiatorID, ep.ID, in.TriggerType, in.SurfaceIssue, in.ObjectiveSeverity, in.Now)
	}
	return ep
}

func (m *Manager) pairResentmentLocked(pk, a, b string) (float64, float64) {
	var ra, rb float64
	for _, g := range m.grievances[pk] {
		if g.Resolved {
			continue
		}
		if g.HolderID == a {
			ra += g.CurrentWeight * 0.4
		} else if g.HolderID == b {
			rb += g.CurrentWeight * 0.4
		}
	}
	return clamp01(ra), clamp01(rb)
}

func (m *Manager) recordGrievanceLocked(pk, holderID, targetID, epID string, trig ConflictTriggerType, issue string, sev float64, now int64) {
	for _, g := range m.grievances[pk] {
		if g.HolderID == holderID && g.TriggerType == trig && !g.Resolved {
			// Actual new occurrence of same trigger -> increment RecurrenceCount
			g.RecurrenceCount++
			g.CurrentWeight = clamp01(g.CurrentWeight + sev*0.45)
			g.UnresolvedPortion = clamp01(g.UnresolvedPortion + sev*0.35)
			g.LastReactivatedAt = now
			return
		}
	}
	m.seq++
	g := &GrievanceMemory{
		ID:                fmt.Sprintf("grv_%d", m.seq),
		PairKey:           pk,
		HolderID:          holderID,
		TargetID:          targetID,
		EpisodeID:         epID,
		TriggerType:       trig,
		SurfaceIssue:      issue,
		InitialSeverity:   clamp01(sev),
		CurrentWeight:     clamp01(sev),
		UnresolvedPortion: clamp01(sev),
		RecurrenceCount:   1,
		LastReactivatedAt: now,
		CreatedAt:         now,
	}
	m.grievances[pk] = append(m.grievances[pk], g)
	maxG := m.cfg.Dynamics.MaxGrievancesPerPair
	if maxG <= 0 {
		maxG = 24
	}
	if len(m.grievances[pk]) > maxG {
		m.grievances[pk] = m.grievances[pk][len(m.grievances[pk])-maxG:]
	}
}

// RuminateGrievance reactivates a grievance internally: increments RuminationCount, NEVER RecurrenceCount.
func (m *Manager) RuminateGrievance(grievanceID string, now int64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, list := range m.grievances {
		for _, g := range list {
			if g.ID == grievanceID && !g.Resolved {
				g.RuminationCount++
				g.LastReactivatedAt = now
				g.CurrentWeight = clamp01(g.CurrentWeight + 0.04)
				return true
			}
		}
	}
	return false
}

// ExpressGottman records a Gottman communication pattern in an episode and checks demand-withdraw.
func (m *Manager) ExpressGottman(episodeID, speakerID string, pattern GottmanPattern, now int64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	ep := m.episodes[episodeID]
	if ep == nil || ep.Resolved {
		return false
	}
	if ep.GottmanCounts == nil {
		ep.GottmanCounts = make(map[string]map[GottmanPattern]int)
	}
	if ep.GottmanCounts[speakerID] == nil {
		ep.GottmanCounts[speakerID] = make(map[GottmanPattern]int)
	}
	ep.GottmanCounts[speakerID][pattern]++
	ep.LastActivityAt = now

	otherID := ep.AgentB
	if speakerID == ep.AgentB {
		otherID = ep.AgentA
	}
	if pattern == PatternWithdrawal {
		m.setWithdrawalLocked(ep.PairKey, speakerID, otherID, WithdrawalAvoidEscalation, 0.55, now, false)
		ep.Stage = StageWithdrawn
	} else if pattern == PatternContempt || pattern == PatternCriticism {
		if ep.AppraisalAtoB != nil && ep.AppraisalBtoA != nil {
			dw := EvaluateDemandWithdraw(ep, ep.AppraisalAtoB, ep.AppraisalBtoA,
				m.withdrawals[dirKey(ep.AgentA, ep.AgentB)],
				m.withdrawals[dirKey(ep.AgentB, ep.AgentA)])
			if dw.TriggeredCycle {
				ep.DemandWithdrawCycles++
				ep.ActiveDemanderID = dw.DemanderID
				ep.ActiveWithdrawerID = dw.WithdrawerID
			}
		}
	}
	return true
}

// SetWithdrawal sets an explicit communication withdrawal state (supports BoundaryRequestedDistance).
func (m *Manager) SetWithdrawal(withdrawerID, targetID string, reason WithdrawalReason, intensity float64, now int64, boundaryRequested bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	a, b := relcognition.NormalizePair(withdrawerID, targetID)
	pk := relcognition.PairKey(a, b)
	m.setWithdrawalLocked(pk, withdrawerID, targetID, reason, intensity, now, boundaryRequested)
}

func (m *Manager) setWithdrawalLocked(pk, withdrawerID, targetID string, reason WithdrawalReason, intensity float64, now int64, boundaryRequested bool) {
	if reason == WithdrawalBoundaryRequestedDistance {
		boundaryRequested = true
	}
	cooldown := now + 4*3600
	if boundaryRequested {
		cooldown = now + 24*3600
	}
	m.withdrawals[dirKey(withdrawerID, targetID)] = &CommunicationWithdrawalState{
		PairKey:                   pk,
		WithdrawerID:              withdrawerID,
		TargetID:                  targetID,
		Active:                    true,
		Reason:                    reason,
		Intensity:                 clamp01(intensity),
		StartedAt:                 now,
		CooldownUntil:             cooldown,
		BoundaryRequestedDistance: boundaryRequested,
	}
}

// OfferApology creates an ApologyRecord whose PerceivedSincerity NEVER reads InternalMotivation.
func (m *Manager) OfferApology(in ApologyInput) *ApologyRecord {
	m.mu.Lock()
	defer m.mu.Unlock()
	ep := m.episodes[in.EpisodeID]
	if ep == nil {
		return nil
	}
	// Observable cues only! InternalMotivation is strictly isolated.
	observableQuality := clamp01(
		in.AcknowledgesHarm*0.30 +
			in.AcceptsResponsibility*0.30 +
			in.OffersRepair*0.25 +
			in.ExpressesRegret*0.20 -
			in.DefensiveQualifier*0.35,
	)
	perceived := clamp01(observableQuality*(0.60+0.40*in.ReceiverTrust) - in.ReceiverNSO*0.30)

	m.seq++
	rec := &ApologyRecord{
		ID:                    fmt.Sprintf("apl_%d", m.seq),
		EpisodeID:             in.EpisodeID,
		PairKey:               ep.PairKey,
		SenderID:              in.SenderID,
		ReceiverID:            in.ReceiverID,
		InternalMotivation:    in.InternalMotivation,
		AcknowledgesHarm:      clamp01(in.AcknowledgesHarm),
		AcceptsResponsibility: clamp01(in.AcceptsResponsibility),
		OffersRepair:          clamp01(in.OffersRepair),
		ExpressesRegret:       clamp01(in.ExpressesRegret),
		DefensiveQualifier:    clamp01(in.DefensiveQualifier),
		PerceivedSincerity:    perceived,
		CreatedAt:             in.Now,
	}
	m.apologies = append(m.apologies, rec)
	ep.Stage = StageRepairAttempted
	ep.LastActivityAt = in.Now

	if in.CommitmentDesc != "" {
		m.seq++
		due := in.CommitmentDueAt
		if due <= in.Now {
			due = in.Now + 24*3600
		}
		m.commitments = append(m.commitments, &RepairCommitment{
			ID:            fmt.Sprintf("rcm_%d", m.seq),
			EpisodeID:     in.EpisodeID,
			PairKey:       ep.PairKey,
			PromiserID:    in.SenderID,
			BeneficiaryID: in.ReceiverID,
			Description:   in.CommitmentDesc,
			DueAt:         due,
			CreatedAt:     in.Now,
		})
	}
	return rec
}

// RespondToApology processes the receiver's response.
// Forgiveness != Trust != Resolution; SurfaceReconciliation keeps Resolved=false.
func (m *Manager) RespondToApology(apologyID string, forgiveDelta float64, surfaceOnly bool, now int64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	var rec *ApologyRecord
	for _, a := range m.apologies {
		if a.ID == apologyID {
			rec = a
			break
		}
	}
	if rec == nil {
		return false
	}
	ep := m.episodes[rec.EpisodeID]
	if ep == nil {
		return false
	}

	if rec.PerceivedSincerity >= 0.55 && !surfaceOnly {
		rec.Accepted = true
		if rec.ReceiverID == ep.AgentA {
			ep.ForgivenessAtoB = clamp01(ep.ForgivenessAtoB + forgiveDelta)
		} else {
			ep.ForgivenessBtoA = clamp01(ep.ForgivenessBtoA + forgiveDelta)
		}
		// Forgiveness reduces acute anger/resentment, but Trust recovers via fulfilled commitments
		if ep.ForgivenessAtoB >= 0.65 || ep.ForgivenessBtoA >= 0.65 {
			ep.Stage = StageResolved
			ep.Resolved = true
			ep.ResolvedAt = now
		} else {
			ep.Stage = StageNegotiating
		}
	} else if surfaceOnly || rec.PerceivedSincerity >= 0.35 {
		rec.Conditional = true
		ep.SurfaceReconciliation = true
		ep.Stage = StageSurfaceReconciliation
		// SurfaceReconciliation does NOT set Resolved = true
	} else {
		rec.Rejected = true
		ep.Stage = StageStalemate
	}
	ep.LastActivityAt = now
	return true
}

// EvaluateRepairCommitment updates trust recovery when a RepairCommitment is fulfilled or broken.
func (m *Manager) EvaluateRepairCommitment(commitmentID string, fulfilled bool, now int64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	var rc *RepairCommitment
	for _, c := range m.commitments {
		if c.ID == commitmentID {
			rc = c
			break
		}
	}
	if rc == nil || rc.Fulfilled || rc.Broken {
		return false
	}
	rc.EvaluatedAt = now
	ep := m.episodes[rc.EpisodeID]
	delta := m.cfg.Dynamics.TrustRecoveryPerFulfilledCommitment
	if delta <= 0 {
		delta = 0.08
	}
	if fulfilled {
		rc.Fulfilled = true
		if ep != nil {
			if rc.BeneficiaryID == ep.AgentA {
				ep.TrustRecoveryAtoB = clamp01(ep.TrustRecoveryAtoB + delta)
			} else {
				ep.TrustRecoveryBtoA = clamp01(ep.TrustRecoveryBtoA + delta)
			}
		}
	} else {
		rc.Broken = true
		if ep != nil {
			if rc.BeneficiaryID == ep.AgentA {
				ep.TrustRecoveryAtoB = clamp01(ep.TrustRecoveryAtoB - delta*1.5)
			} else {
				ep.TrustRecoveryBtoA = clamp01(ep.TrustRecoveryBtoA - delta*1.5)
			}
			ep.Resolved = false
			ep.Stage = StageEscalating
		}
	}
	return true
}

// StepDecay applies time-based cooling for flooding, anger, resentment, and non-boundary withdrawals.
func (m *Manager) StepDecay(hours float64, now int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.cfg.Enabled || hours <= 0 {
		return
	}
	floodDecay := m.cfg.Dynamics.FloodingDecayPerHour * hours
	if floodDecay <= 0 {
		floodDecay = 0.25 * hours
	}
	angerDecay := m.cfg.Dynamics.AngerDecayPerHour * hours
	if angerDecay <= 0 {
		angerDecay = 0.12 * hours
	}
	resentDecay := (m.cfg.Dynamics.ResentmentDecayPerDay / 24.0) * hours

	for _, ep := range m.episodes {
		if ep.Resolved {
			continue
		}
		for _, app := range []*DirectionalConflictAppraisal{ep.AppraisalAtoB, ep.AppraisalBtoA} {
			if app == nil {
				continue
			}
			app.FloodingLevel = clamp01(app.FloodingLevel - floodDecay)
			thresh := m.getProfileLocked(app.SourceID).FloodingThreshold
			app.IsFlooded = app.FloodingLevel >= thresh
			app.Anger = clamp01(app.Anger - angerDecay)
			app.Resentment = clamp01(app.Resentment - resentDecay)
		}
		if ep.Stage == StageFlooded &&
			(ep.AppraisalAtoB == nil || !ep.AppraisalAtoB.IsFlooded) &&
			(ep.AppraisalBtoA == nil || !ep.AppraisalBtoA.IsFlooded) {
			ep.Stage = StageCooling
		}
	}

	// Withdrawal cooling: NEVER auto-clear BoundaryRequestedDistance!
	for _, w := range m.withdrawals {
		if !w.Active || w.BoundaryRequestedDistance {
			continue
		}
		if now >= w.CooldownUntil {
			w.Intensity = clamp01(w.Intensity - 0.15*hours)
			if w.Intensity <= 0.1 {
				w.Active = false
			}
		}
	}

	for _, list := range m.grievances {
		for _, g := range list {
			if !g.Resolved {
				g.CurrentWeight = clamp01(g.CurrentWeight - resentDecay*0.5)
			}
		}
	}
}

// UtilityBonusForConflictAction returns a Utility AI score adjustment for interacting with targetID.
func (m *Manager) UtilityBonusForConflictAction(agentID, targetID string) float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	if !m.cfg.Enabled {
		return 0
	}
	if w := m.withdrawals[dirKey(agentID, targetID)]; w != nil && w.Active {
		if w.BoundaryRequestedDistance {
			return -0.60
		}
		return -0.30 * w.Intensity
	}
	a, b := relcognition.NormalizePair(agentID, targetID)
	pk := relcognition.PairKey(a, b)
	for _, eid := range m.pairIndex[pk] {
		ep := m.episodes[eid]
		if ep == nil || ep.Resolved {
			continue
		}
		var app *DirectionalConflictAppraisal
		if ep.AgentA == agentID {
			app = ep.AppraisalAtoB
		} else {
			app = ep.AppraisalBtoA
		}
		if app != nil {
			if app.IsFlooded {
				return -0.35
			}
			if app.ReadinessToRepair > 0.55 {
				return 0.18
			}
		}
	}
	return 0
}

// ForAgent returns a conflict summary for one agent (for HTTP/Godot inspection).
func (m *Manager) ForAgent(agentID string) AgentConflictSummary {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := AgentConflictSummary{
		AgentID: agentID,
		Profile: m.getProfileLocked(agentID),
	}
	for _, ep := range m.episodes {
		if ep.AgentA == agentID || ep.AgentB == agentID {
			out.Episodes = append(out.Episodes, ep)
		}
	}
	sort.Slice(out.Episodes, func(i, j int) bool {
		return out.Episodes[i].LastActivityAt > out.Episodes[j].LastActivityAt
	})
	for _, list := range m.grievances {
		for _, g := range list {
			if g.HolderID == agentID || g.TargetID == agentID {
				out.Grievances = append(out.Grievances, g)
			}
		}
	}
	for _, w := range m.withdrawals {
		if w.WithdrawerID == agentID || w.TargetID == agentID {
			out.Withdrawals = append(out.Withdrawals, w)
		}
	}
	for _, a := range m.apologies {
		if a.SenderID == agentID || a.ReceiverID == agentID {
			out.Apologies = append(out.Apologies, a)
		}
	}
	for _, c := range m.commitments {
		if c.PromiserID == agentID || c.BeneficiaryID == agentID {
			out.Commitments = append(out.Commitments, c)
		}
	}
	return out
}

// Stats computes aggregate conflict statistics.
func (m *Manager) Stats() ConflictStats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	st := ConflictStats{
		StageDistribution:   make(map[ConflictStage]int),
		TriggerDistribution: make(map[ConflictTriggerType]int),
	}
	for _, ep := range m.episodes {
		st.TotalEpisodes++
		if ep.Resolved {
			st.ResolvedEpisodes++
		} else {
			st.ActiveEpisodes++
		}
		if ep.SurfaceReconciliation {
			st.SurfaceReconciledEpisodes++
		}
		st.StageDistribution[ep.Stage]++
		st.TriggerDistribution[ep.TriggerType]++
	}
	for _, list := range m.grievances {
		st.TotalGrievances += len(list)
	}
	for _, w := range m.withdrawals {
		if w.Active {
			st.ActiveWithdrawals++
			if w.BoundaryRequestedDistance {
				st.BoundaryWithdrawals++
			}
		}
	}
	for _, a := range m.apologies {
		st.TotalApologies++
		if a.Accepted {
			st.AcceptedApologies++
		}
	}
	for _, c := range m.commitments {
		st.TotalCommitments++
		if c.Fulfilled {
			st.FulfilledCommitments++
		} else if c.Broken {
			st.BrokenCommitments++
		}
	}
	return st
}

// SnapshotState exports state for SQLite persistence.
func (m *Manager) SnapshotState() SnapshotPayload {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return SnapshotPayload{
		Profiles:    m.profiles,
		Episodes:    m.episodes,
		Grievances:  m.grievances,
		Withdrawals: m.withdrawals,
		Apologies:   m.apologies,
		Commitments: m.commitments,
		Seq:         m.seq,
	}
}

// RestoreState restores state from SQLite persistence.
func (m *Manager) RestoreState(p SnapshotPayload) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p.Profiles != nil {
		m.profiles = p.Profiles
	}
	if p.Episodes != nil {
		m.episodes = p.Episodes
		m.pairIndex = make(map[string][]string)
		for id, ep := range m.episodes {
			m.pairIndex[ep.PairKey] = append(m.pairIndex[ep.PairKey], id)
		}
	}
	if p.Grievances != nil {
		m.grievances = p.Grievances
	}
	if p.Withdrawals != nil {
		m.withdrawals = p.Withdrawals
	}
	m.apologies = p.Apologies
	m.commitments = p.Commitments
	m.seq = p.Seq
}

func (m *Manager) pruneEpisodesLocked() {
	maxEp := m.cfg.Dynamics.MaxEpisodesRetained
	if maxEp <= 0 || len(m.episodes) <= maxEp {
		return
	}
	// Remove oldest resolved episodes first
	var resolved []*ConflictEpisode
	for _, ep := range m.episodes {
		if ep.Resolved {
			resolved = append(resolved, ep)
		}
	}
	sort.Slice(resolved, func(i, j int) bool {
		return resolved[i].LastActivityAt < resolved[j].LastActivityAt
	})
	for _, ep := range resolved {
		if len(m.episodes) <= maxEp {
			break
		}
		delete(m.episodes, ep.ID)
	}
}
