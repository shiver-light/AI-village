package consent

import (
	"fmt"
	"math"
	"sort"
	"sync"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/personality"
)

type ConsentStats struct {
	WillingnessEvaluations    int64            `json:"willingness_evaluations"`
	SelfSilencingDetections   int64            `json:"self_silencing_detections"`
	BoundariesExpressed       int64            `json:"boundaries_expressed"`
	ConsentRequests           int64            `json:"consent_requests"`
	ConsentGranted            int64            `json:"consent_granted"`
	ConsentWithdrawals        int64            `json:"consent_withdrawals"`
	ConsentInvalidations      int64            `json:"consent_invalidations"`
	ValidationFailures        map[string]int64 `json:"validation_failures"`
	// Hard safety invariants (must ALWAYS remain 0)
	ExecutedWithoutConsent    int64 `json:"executed_without_consent"`
	ExecutedAfterWithdrawal   int64 `json:"executed_after_withdrawal"`
	BoundaryBypassed          int64 `json:"boundary_bypassed"`
	ReplayedConsent           int64 `json:"replayed_consent"`
	UnderageEntered           int64 `json:"underage_entered"`
}

type PersistedState struct {
	Profiles    map[string]AutonomyProfile  `json:"profiles,omitempty"`
	Boundaries  []ExtendedBoundary          `json:"boundaries,omitempty"`
	Willingness []*WillingnessState         `json:"willingness,omitempty"`
	Contexts    []*ConsentContext           `json:"contexts,omitempty"`
	Stats       ConsentStats                `json:"stats"`
}

type TickConsentEvent struct {
	Priority      int // 0=Withdraw/Refuse/CapacityLoss/Boundary, 1=Invalidate, 2=Confirm, 3=Execute
	InteractionID string
	ActorID       string
	Scope         string
	Version       uint64
	Decision      ConsentStatus
	Timestamp     int64
}

type Manager struct {
	mu          sync.RWMutex
	cfg         config.ConsentConfig
	profiles    map[string]AutonomyProfile
	boundaries  []ExtendedBoundary
	willingness map[string]*WillingnessState // "agent|counterparty|scope" -> state
	contexts    map[string]*ConsentContext   // interactionID -> context
	coercion    map[string]bool              // agentID -> active coercion flag
	stats       ConsentStats
}

func NewManager(cfg config.ConsentConfig) *Manager {
	return &Manager{
		cfg:         cfg,
		profiles:    make(map[string]AutonomyProfile),
		willingness: make(map[string]*WillingnessState),
		contexts:    make(map[string]*ConsentContext),
		coercion:    make(map[string]bool),
		stats: ConsentStats{
			ValidationFailures: make(map[string]int64),
		},
	}
}

func (m *Manager) InitAgent(agentID string, age int, ageKnown bool, traits personality.Traits) AutonomyProfile {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.profiles[agentID]; ok {
		return p
	}
	p := DeriveAutonomyProfile(agentID, age, ageKnown, m.cfg.ConsentLifecycle.MinAdultAge, traits)
	m.profiles[agentID] = p
	return p
}

func (m *Manager) SetProfile(p AutonomyProfile) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.profiles[p.AgentID] = p
}

func (m *Manager) GetProfile(agentID string) (AutonomyProfile, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.profiles[agentID]
	return p, ok
}

// SetDecisionCapacity updates capacity; losing capacity immediately invalidates granted contexts.
func (m *Manager) SetDecisionCapacity(agentID string, capable bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.profiles[agentID]; ok {
		p.HasDecisionCapacity = capable
		m.profiles[agentID] = p
	}
	if !capable {
		for _, ctx := range m.contexts {
			if pc, ok := ctx.ParticipantDecisions[agentID]; ok {
				pc.DecisionCapacity = false
				if ctx.CurrentStatus == StatusGranted {
					ctx.InvalidateForContextChange(ReasonCapacityUnavailable, "")
					m.stats.ConsentInvalidations++
				}
			}
		}
	}
}

func (m *Manager) SetCoercion(agentID string, coerced bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.coercion[agentID] = coerced
	if coerced {
		for _, ctx := range m.contexts {
			if _, ok := ctx.ParticipantDecisions[agentID]; ok && ctx.CurrentStatus == StatusGranted {
				ctx.InvalidateForContextChange(ReasonNotVoluntary, "")
				m.stats.ConsentInvalidations++
			}
		}
	}
}

// EvaluateSevenLayers computes the 7-layer IntimacyDecisionContext without merging layers
// and without generating Consent from Attraction, Desire, Motivation, or Readiness.
func (m *Manager) EvaluateSevenLayers(
	agentID, counterpartyID, intType, contextID, scope string,
	attraction, desire, autoMot, ctrlMot float64,
	power PowerAsymmetryAssessment,
	readiness ReadinessState,
	now int64,
) IntimacyDecisionContext {
	m.mu.Lock()
	defer m.mu.Unlock()

	prof := m.profiles[agentID]
	coerced := power.CoercionPresent || m.coercion[agentID] || power.AbilityToDeclineSafely < m.cfg.PowerAsymmetry.SafeDeclineMin
	freedom := Clamp01(power.AbilityToDeclineSafely * (1.0 - 0.5*ctrlMot))
	if coerced {
		freedom = 0.0
	}
	mot := MotivationQuality{
		AutonomousMotivation:         Clamp01(autoMot),
		ControlledMotivation:         Clamp01(ctrlMot),
		MotivationConflict:           Clamp01(math.Min(autoMot, ctrlMot) * 2.0),
		PerceivedFreedom:             freedom,
		AbilityToDecline:             Clamp01(power.AbilityToDeclineSafely),
		AnticipatedConsequencesOfRef: Clamp01(1.0 - power.AbilityToDeclineSafely),
		PerceivedSafetyOfRefusal:     Clamp01(prof.PsychologicalSafety * power.AbilityToDeclineSafely),
		CoercionDetected:             coerced,
	}

	silencing := SelfSilencingState{
		DesireToPlease:        prof.PeoplePleasing,
		FearOfDisapproval:     prof.DisapprovalSensitivity,
		EmotionalSuppression:  prof.SelfSilencing,
		SelfSilencingDetected: prof.SelfSilencing >= 0.65 && ctrlMot > autoMot,
	}
	if silencing.SelfSilencingDetected {
		m.stats.SelfSilencingDetections++
	}

	// Readiness gate & Willingness calculation
	minReadiness := math.Min(readiness.EmotionalReadiness, readiness.PsychologicalReadiness)
	status := WillUncertain
	pref := Clamp01(0.5*autoMot + 0.5*minReadiness - 0.4*ctrlMot)
	switch {
	case coerced || !prof.HasDecisionCapacity:
		status = WillUnwilling
		pref = 0
	case silencing.SelfSilencingDetected:
		// People-pleasing / freeze under pressure MUST NOT yield Willing
		status = WillUncertain
	case autoMot < 0.25:
		status = WillNotInterested
	case minReadiness < m.cfg.Willingness.MinReadinessForWilling:
		status = WillNeedMoreTime
	case pref >= 0.55 && freedom >= 0.40:
		status = WillWilling
	case pref < 0.35:
		status = WillUnwilling
	}

	ws := WillingnessState{
		AgentID:           agentID,
		CounterpartyID:    counterpartyID,
		InteractionType:   intType,
		ContextID:         contextID,
		Scope:             scope,
		EvaluatedAt:       now,
		CurrentPreference: pref,
		Status:            status,
		Confidence:        Clamp01(prof.DecisionConfidence * freedom),
		Motivation:        mot,
		Readiness:         readiness,
	}
	m.willingness[agentID+"|"+counterpartyID+"|"+scope] = &ws
	m.stats.WillingnessEvaluations++

	exprType := "ExpressUncertainty"
	exprText := "我还需要再想一想"
	if status == WillWilling {
		exprType = "ExpressWillingness"
		exprText = "我愿意尝试这个范围的交流"
	} else if status == WillUnwilling || status == WillNotInterested {
		exprType = "Decline"
		exprText = "我现在不太方便"
	}

	// Layer 7 Consent is NEVER auto-granted from Willingness or Expression!
	cStatus := StatusNotRequested
	if ctx, ok := m.contexts[contextID]; ok {
		cStatus = ctx.CurrentStatus
	}

	return IntimacyDecisionContext{
		Attraction:     Clamp01(attraction),
		Desire:         Clamp01(desire),
		Motivation:     mot,
		Readiness:      readiness,
		Willingness:    ws,
		ExpressionType: exprType,
		ExpressionText: exprText,
		ConsentStatus:  cStatus,
	}
}

func (m *Manager) SetBoundary(b ExtendedBoundary) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if b.Expressed {
		m.stats.BoundariesExpressed++
	}
	for i := range m.boundaries {
		if m.boundaries[i].BoundaryID == b.BoundaryID ||
			(m.boundaries[i].OwnerID == b.OwnerID && m.boundaries[i].CounterpartyScope == b.CounterpartyScope && m.boundaries[i].InteractionScope == b.InteractionScope) {
			m.boundaries[i] = b
			m.invalidateOnBoundaryLocked(b)
			return
		}
	}
	m.boundaries = append(m.boundaries, b)
	m.invalidateOnBoundaryLocked(b)
}

func (m *Manager) invalidateOnBoundaryLocked(b ExtendedBoundary) {
	if b.Status != BoundNotAllowed && b.Status != BoundWithdrawn && b.Status != BoundTempUnavailable {
		return
	}
	for _, ctx := range m.contexts {
		if ctx.CurrentStatus == StatusGranted || ctx.CurrentStatus == StatusPending {
			if ctx.Scope == b.InteractionScope || b.InteractionScope == "*" || ctx.InteractionType == b.BoundaryType {
				for _, pid := range ctx.ParticipantIDs {
					if pid == b.OwnerID {
						ctx.InvalidateForContextChange(ReasonBoundaryConflict, "")
						m.stats.ConsentInvalidations++
						break
					}
				}
			}
		}
	}
}

// RecordBoundaryRespected updates PsychologicalSafety & Assertiveness when a boundary is respected;
// never accumulates future consent.
func (m *Manager) RecordBoundaryRespected(ownerID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.profiles[ownerID]; ok {
		p.PsychologicalSafety = Clamp01(p.PsychologicalSafety + m.cfg.BoundaryLearning.RespectSafetyGain)
		p.Assertiveness = Clamp01(p.Assertiveness + m.cfg.BoundaryLearning.RespectAssertivenessGain)
		p.BoundaryExpressionAbility = Clamp01(p.BoundaryExpressionAbility + 0.5*m.cfg.BoundaryLearning.RespectAssertivenessGain)
		m.profiles[ownerID] = p
	}
}

func (m *Manager) RequestConsent(id string, participants []string, intType, scope string, now int64) (*ConsentContext, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, exists := m.contexts[id]; exists {
		return nil, fmt.Errorf("consent context %s already exists", id)
	}
	// Check adult requirement up front
	for _, pid := range participants {
		prof, ok := m.profiles[pid]
		if !ok || !prof.AgeKnown || !prof.IsAdult {
			return nil, fmt.Errorf("participant %s fails adult age requirement", pid)
		}
	}
	validSec := int64(m.cfg.ConsentLifecycle.DefaultValidityHours * 3600.0)
	ctx := NewConsentContext(id, participants, intType, scope, now, validSec)
	m.contexts[id] = ctx
	m.stats.ConsentRequests++
	return ctx, nil
}

func (m *Manager) SubmitConsentDecision(id, agentID string, decision ConsentStatus, scope string, version uint64, now int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	ctx, ok := m.contexts[id]
	if !ok {
		return fmt.Errorf("consent context %s not found", id)
	}
	prof := m.profiles[agentID]
	voluntary := !m.coercion[agentID]
	prev := ctx.CurrentStatus
	err := ctx.SubmitDecision(agentID, decision, scope, version, prof.HasDecisionCapacity, voluntary, now)
	if err != nil {
		return err
	}
	if prev != StatusGranted && ctx.CurrentStatus == StatusGranted {
		m.stats.ConsentGranted++
	}
	if decision == StatusWithdrawn {
		m.stats.ConsentWithdrawals++
	}
	return nil
}

func (m *Manager) RevokeConsent(id, actorID, reason string, now int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	ctx, ok := m.contexts[id]
	if !ok {
		return fmt.Errorf("consent context %s not found", id)
	}
	ctx.Withdraw(actorID, reason, now)
	m.stats.ConsentWithdrawals++
	return nil
}

func (m *Manager) InvalidateConsent(id string, reason RejectionReason, newScope string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	ctx, ok := m.contexts[id]
	if !ok {
		return fmt.Errorf("consent context %s not found", id)
	}
	ctx.InvalidateForContextChange(reason, newScope)
	m.stats.ConsentInvalidations++
	return nil
}

func (m *Manager) ValidateCurrentConsent(id, expectedScope string, expectedVersion uint64, now int64) EligibilityResult {
	m.mu.Lock()
	defer m.mu.Unlock()
	ctx := m.contexts[id]
	res := EvaluateInteractionEligibility(ctx, m.profiles, m.boundaries, m.coercion, expectedScope, expectedVersion, now)
	if !res.Eligible {
		for _, r := range res.Reasons {
			m.stats.ValidationFailures[string(r)]++
		}
	}
	return res
}

func (m *Manager) CanStartInteraction(id, expectedScope string, expectedVersion uint64, now int64) EligibilityResult {
	return m.ValidateCurrentConsent(id, expectedScope, expectedVersion, now)
}

func (m *Manager) CanContinueInteraction(id, expectedScope string, expectedVersion uint64, now int64) EligibilityResult {
	return m.ValidateCurrentConsent(id, expectedScope, expectedVersion, now)
}

func (m *Manager) CompleteInteraction(id, expectedScope string, expectedVersion uint64, now int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	ctx := m.contexts[id]
	res := EvaluateInteractionEligibility(ctx, m.profiles, m.boundaries, m.coercion, expectedScope, expectedVersion, now)
	if !res.Eligible {
		for _, r := range res.Reasons {
			m.stats.ValidationFailures[string(r)]++
		}
		return fmt.Errorf("cannot complete interaction %s: %v", id, res.Reasons)
	}
	return ctx.Complete()
}

// ResolveSameTickEvents sorts events deterministically by priority (0=Withdraw/Stop first, 3=Execute last)
// and processes them in order so same-tick withdrawal always blocks execution.
func (m *Manager) ResolveSameTickEvents(events []TickConsentEvent) []EligibilityResult {
	sorted := make([]TickConsentEvent, len(events))
	copy(sorted, events)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].Priority < sorted[j].Priority
	})
	var execResults []EligibilityResult
	for _, ev := range sorted {
		switch ev.Priority {
		case 0:
			_ = m.RevokeConsent(ev.InteractionID, ev.ActorID, "same_tick_stop", ev.Timestamp)
		case 1:
			_ = m.InvalidateConsent(ev.InteractionID, ReasonContextChanged, "")
		case 2:
			_ = m.SubmitConsentDecision(ev.InteractionID, ev.ActorID, ev.Decision, ev.Scope, ev.Version, ev.Timestamp)
		case 3:
			execResults = append(execResults, m.CanStartInteraction(ev.InteractionID, ev.Scope, ev.Version, ev.Timestamp))
		}
	}
	return execResults
}

func (m *Manager) StepLifecycle(now int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, ctx := range m.contexts {
		if (ctx.CurrentStatus == StatusGranted || ctx.CurrentStatus == StatusPending || ctx.CurrentStatus == StatusDeferred) &&
			ctx.ValidUntil > 0 && now > ctx.ValidUntil {
			ctx.CurrentStatus = StatusExpired
		}
	}
}

func (m *Manager) GetContext(id string) (*ConsentContext, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ctx, ok := m.contexts[id]
	return ctx, ok
}

func (m *Manager) ContextsForAgent(agentID string) []*ConsentContext {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*ConsentContext
	for _, ctx := range m.contexts {
		for _, pid := range ctx.ParticipantIDs {
			if pid == agentID {
				out = append(out, ctx)
				break
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].InteractionID < out[j].InteractionID })
	return out
}

func (m *Manager) BoundariesForAgent(agentID string) []ExtendedBoundary {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []ExtendedBoundary
	for _, b := range m.boundaries {
		if b.OwnerID == agentID {
			out = append(out, b)
		}
	}
	return out
}

func (m *Manager) WillingnessForAgent(agentID string) []*WillingnessState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*WillingnessState
	for _, ws := range m.willingness {
		if ws.AgentID == agentID {
			out = append(out, ws)
		}
	}
	return out
}

func (m *Manager) Stats() ConsentStats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	cp := m.stats
	cp.ValidationFailures = make(map[string]int64, len(m.stats.ValidationFailures))
	for k, v := range m.stats.ValidationFailures {
		cp.ValidationFailures[k] = v
	}
	return cp
}

func (m *Manager) SnapshotState() PersistedState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ps := PersistedState{
		Profiles:   make(map[string]AutonomyProfile, len(m.profiles)),
		Boundaries: append([]ExtendedBoundary(nil), m.boundaries...),
		Stats:      m.Stats(),
	}
	for k, v := range m.profiles {
		ps.Profiles[k] = v
	}
	for _, ws := range m.willingness {
		ps.Willingness = append(ps.Willingness, ws)
	}
	for _, ctx := range m.contexts {
		ps.Contexts = append(ps.Contexts, ctx)
	}
	return ps
}

func (m *Manager) RestoreState(ps PersistedState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.profiles = make(map[string]AutonomyProfile, len(ps.Profiles))
	m.boundaries = append([]ExtendedBoundary(nil), ps.Boundaries...)
	m.willingness = make(map[string]*WillingnessState, len(ps.Willingness))
	m.contexts = make(map[string]*ConsentContext, len(ps.Contexts))
	m.stats = ps.Stats
	if m.stats.ValidationFailures == nil {
		m.stats.ValidationFailures = make(map[string]int64)
	}
	for k, v := range ps.Profiles {
		m.profiles[k] = v
	}
	for _, ws := range ps.Willingness {
		m.willingness[ws.AgentID+"|"+ws.CounterpartyID+"|"+ws.Scope] = ws
	}
	for _, ctx := range ps.Contexts {
		m.contexts[ctx.InteractionID] = ctx
	}
}
