package courtship

import (
	"fmt"
	"math"
	"sort"
	"sync"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/relcognition"
)

type CourtshipStats struct {
	ActiveRomanticInterests int   `json:"active_romantic_interests"`
	ProactiveApproaches     int64 `json:"proactive_approaches"`
	IndirectExpressions     int64 `json:"indirect_expressions"`
	DirectExpressions       int64 `json:"direct_expressions"`
	InvitationsSent         int64 `json:"invitations_sent"`
	InvitationsAccepted     int64 `json:"invitations_accepted"`
	InvitationsDeclined     int64 `json:"invitations_declined"`
	InvitationsCancelled    int64 `json:"invitations_cancelled"`
	SignalsSent             int64 `json:"signals_sent"`
	SignalsMisinterpreted   int64 `json:"signals_misinterpreted"`
	RelationshipProposals   int64 `json:"relationship_proposals"`
	ConfirmedRelationships  int64 `json:"confirmed_relationships"`
	PostRejectionViolations int64 `json:"post_rejection_violations"`
	ExpiredOpportunities    int64 `json:"expired_opportunities"`
}

type PersistedState struct {
	Profiles    map[string]CourtshipProfile `json:"profiles,omitempty"`
	States      []*CourtshipState           `json:"states,omitempty"`
	Invitations []*Invitation               `json:"invitations,omitempty"`
	Disclosures []*RomanticDisclosure       `json:"disclosures,omitempty"`
	Rejections     []RejectionRecord                    `json:"rejections,omitempty"`
	Stats          CourtshipStats                       `json:"stats"`
	ActionStats    map[RomanticActionType]ActionLifecycleCounts `json:"action_stats,omitempty"`
	DecisionTraces []CourtshipDecisionTrace             `json:"decision_traces,omitempty"`
}

type Manager struct {
	mu              sync.RWMutex
	cfg             config.CourtshipConfig
	profiles        map[string]CourtshipProfile
	states          map[string]*CourtshipState
	invitations     map[string]*Invitation
	disclosures     map[string]*RomanticDisclosure
	signals         []SocialSignal
	interpretations []SignalInterpretation
	rejections      []RejectionRecord
	seenActionIDs   map[string]map[string]struct{} // receiverID -> set[sourceActionID]
	recordedExecIDs map[string]string              // actionInstanceID -> last stage
	actionStats     map[RomanticActionType]ActionLifecycleCounts
	decisionTraces  []CourtshipDecisionTrace
	stats           CourtshipStats
	seq             int64
}

func NewManager(cfg config.CourtshipConfig) *Manager {
	return &Manager{
		cfg:             cfg,
		profiles:        make(map[string]CourtshipProfile),
		states:          make(map[string]*CourtshipState),
		invitations:     make(map[string]*Invitation),
		disclosures:     make(map[string]*RomanticDisclosure),
		seenActionIDs:   make(map[string]map[string]struct{}),
		recordedExecIDs: make(map[string]string),
		actionStats:     make(map[RomanticActionType]ActionLifecycleCounts),
	}
}

func (m *Manager) InitAgent(agentID string, traits personality.Traits) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.profiles[agentID]; !ok {
		m.profiles[agentID] = DeriveCourtshipProfile(agentID, traits, m.cfg)
	}
}

func (m *Manager) SetProfile(p CourtshipProfile) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.profiles[p.AgentID] = p
}

func (m *Manager) GetProfile(agentID string) (CourtshipProfile, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.profiles[agentID]
	return p, ok
}

func (m *Manager) getOrCreateStateLocked(actorID, targetID string) *CourtshipState {
	k := DirKey(actorID, targetID)
	if st, ok := m.states[k]; ok {
		return st
	}
	st := &CourtshipState{
		ActorID:          actorID,
		TargetID:         targetID,
		InterestState:    InterestNone,
		ExpressionState:  ExprUnexpressed,
		OpportunityState: OppNone,
		ResponseState:    RespUnknown,
		PursuitState:     PursuitInactive,
		ProposalState:    PropNone,
	}
	m.states[k] = st
	return st
}

func (m *Manager) GetState(actorID, targetID string) (*CourtshipState, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	st, ok := m.states[DirKey(actorID, targetID)]
	return st, ok
}

func (m *Manager) ForActor(actorID string) []*CourtshipState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*CourtshipState
	for _, st := range m.states {
		if st.ActorID == actorID {
			out = append(out, st)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].TargetID < out[j].TargetID })
	return out
}

// UpdateMotivation updates CourtshipMotivation from attraction and readiness,
// keeping Attraction, RomanticInterest, RelationshipDesire, CourtshipIntent, and ExpressionIntent distinct.
func (m *Manager) UpdateMotivation(
	actorID, targetID string,
	romanticAttraction, sexualAttraction, emotionalAttraction float64,
	now int64,
) CourtshipMotivation {
	m.mu.Lock()
	defer m.mu.Unlock()
	prof, ok := m.profiles[actorID]
	if !ok {
		prof = DeriveCourtshipProfile(actorID, personality.Traits{Openness: 0.5, Extraversion: 0.5, Agreeableness: 0.5, Conscientiousness: 0.5, SelfEsteem: 0.5, Honesty: 0.5}, m.cfg)
		m.profiles[actorID] = prof
	}
	st := m.getOrCreateStateLocked(actorID, targetID)

	overallAttr := Clamp01(0.55*romanticAttraction + 0.25*emotionalAttraction + 0.20*sexualAttraction)
	romInt := st.Motivation.RomanticInterest
	if romanticAttraction >= m.cfg.CourtshipMotivation.MinAttractionForInterest {
		romInt = Clamp01(romInt + m.cfg.CourtshipMotivation.InterestGrowthRate*(romanticAttraction-romInt))
	} else {
		romInt = Clamp01(romInt * 0.92)
	}

	relDesire := Clamp01(romInt * (0.4 + 0.6*prof.RelationshipReadiness))
	courtIntent := Clamp01(relDesire * (0.35 + 0.65*prof.Initiative) * (1.0 - 0.35*prof.RejectionSensitivity))
	exprIntent := Clamp01(romInt * (0.35 + 0.65*prof.RomanticExpressiveness) * (1.0 - 0.35*prof.Shyness))

	st.Motivation = CourtshipMotivation{
		Attraction:            overallAttr,
		SexualAttraction:      Clamp01(sexualAttraction),
		RomanticInterest:      romInt,
		RelationshipDesire:    relDesire,
		CourtshipIntent:       courtIntent,
		ExpressionIntent:      exprIntent,
		RelationshipReadiness: prof.RelationshipReadiness,
		CommitmentReadiness:   prof.CommitmentReadiness,
	}

	if romInt >= 0.60 {
		if st.InterestState == InterestNone || st.InterestState == InterestEmerging {
			st.Timeline = append(st.Timeline, DecisionTimelineEntry{Timestamp: now, Stage: "InterestEstablished", Summary: "形成稳定浪漫兴趣"})
		}
		st.InterestState = InterestEstablished
	} else if romInt >= 0.30 {
		if st.InterestState == InterestNone {
			st.Timeline = append(st.Timeline, DecisionTimelineEntry{Timestamp: now, Stage: "InterestEmerging", Summary: "开始产生浪漫兴趣"})
		}
		st.InterestState = InterestEmerging
	} else if st.InterestState == InterestEstablished || st.InterestState == InterestEmerging {
		st.InterestState = InterestDeclining
	}
	st.LastEvaluatedAt = now
	return st.Motivation
}

// GenerateRomanticIntent evaluates all candidate courtship actions, records a bounded causal trace,
// updates Evaluated/Selected/Blocked lifecycle stats, and returns a unified RomanticActionIntent.
func (m *Manager) GenerateRomanticIntent(
	actorID, targetID string,
	perceivedReciprocity, uncertainty, friendshipValue, opportunityScarcity float64,
	opp *SocialOpportunity,
	targetBoundaries []relcognition.PersonalRelationshipBoundary,
	sourceEventIDs []string,
	now int64,
) RomanticActionIntent {
	m.mu.Lock()
	defer m.mu.Unlock()
	prof := m.profiles[actorID]
	st := m.getOrCreateStateLocked(actorID, targetID)
	st.PerceivedReciprocity = perceivedReciprocity
	st.Uncertainty = uncertainty

	// Bounded opportunity cost from waiting (strictly from actor's known info)
	if st.WaitingSince > 0 && now > st.WaitingSince {
		waitHours := float64(now-st.WaitingSince) / 3600.0
		oppBoost := Clamp01(waitHours/168.0)*0.30 + Clamp01(float64(st.MissedOpportunities)*0.08) + Clamp01(float64(st.ObservedPositiveSignals)*0.06)
		if oppBoost > 0.45 {
			oppBoost = 0.45
		}
		opportunityScarcity = Clamp01(opportunityScarcity + oppBoost)
	}

	evals := EvaluateCandidateActions(
		prof, st.Motivation, perceivedReciprocity, uncertainty, friendshipValue,
		opp, targetBoundaries, m.rejections, st.NeedTimeUntil, opportunityScarcity, now, m.cfg,
	)
	st.LastEvaluations = evals
	st.LastEvaluatedAt = now
	if opp != nil {
		st.OpportunityState = OppAvailable
	} else {
		st.OpportunityState = OppNone
	}

	candNames := make([]string, 0, len(evals))
	rejected := make([]string, 0)
	blockedReasons := make(map[string]string)
	for _, ev := range evals {
		candNames = append(candNames, string(ev.Action))
		lc := m.actionStats[ev.Action]
		lc.Evaluated++
		if !ev.Allowed {
			lc.Blocked++
			rejected = append(rejected, string(ev.Action))
			if ev.DisallowedReason != "" {
				blockedReasons[string(ev.Action)] = ev.DisallowedReason
			}
		}
		m.actionStats[ev.Action] = lc
	}

	m.seq++
	decID := fmt.Sprintf("cdec_%06d", m.seq)

	chosen := ActionUtilityResult{Action: ActWait, Category: CatWithdrawalOrWait, TargetID: targetID, Allowed: true}
	if len(evals) > 0 && evals[0].Allowed {
		chosen = evals[0]
	}

	lcSel := m.actionStats[chosen.Action]
	lcSel.Selected++
	m.actionStats[chosen.Action] = lcSel
	st.LastSelectedAction = chosen.Action

	noActionReason := ""
	executable := chosen.Category != CatWithdrawalOrWait
	if !executable {
		if st.WaitingSince == 0 {
			st.WaitingSince = now
		}
		noActionReason = classifyNoActionReason(st, perceivedReciprocity, opp, blockedReasons)
		st.LastNoActionReason = noActionReason
		if chosen.Action == ActAbandonPursuit {
			st.PursuitState = PursuitStopped
		} else if chosen.Action == ActWithdraw || chosen.Action == ActReduceContact {
			st.PursuitState = PursuitWithdrawn
		} else if chosen.Action == ActDelayExpression {
			st.PursuitState = PursuitPaused
		}
	} else {
		st.WaitingSince = 0
		st.LastNoActionReason = ""
		st.PursuitState = PursuitActive
	}

	trace := CourtshipDecisionTrace{
		DecisionID:         decID,
		WorldTime:          now,
		ActorID:            actorID,
		TargetID:           targetID,
		CandidateActions:   candNames,
		SelectedAction:     chosen.Action,
		ExpectedRewards:    chosen.ExpectedEmotionalReward + chosen.ExpectedRelationshipProg + chosen.ExpectedInformationGain,
		ExpectedCosts:      chosen.ExpectedRejectionCost + chosen.ExpectedEmbarrassmentCost + chosen.ExpectedFriendshipLoss + chosen.ExpectedOpportunityCost,
		FinalUtility:       chosen.FinalUtility,
		RejectedCandidates: rejected,
		BlockedReasons:     blockedReasons,
		ExecutionResult:    "selected",
		NoActionReason:     noActionReason,
		SourceEventIDs:     sourceEventIDs,
	}
	m.decisionTraces = append(m.decisionTraces, trace)
	if len(m.decisionTraces) > 500 {
		m.decisionTraces = m.decisionTraces[len(m.decisionTraces)-500:]
	}

	oppID := ""
	if opp != nil {
		oppID = opp.OpportunityID
	}
	return RomanticActionIntent{
		ActorID:          actorID,
		TargetID:         targetID,
		ActionType:       chosen.Action,
		Category:         chosen.Category,
		DecisionID:       decID,
		Motivation:       st.Motivation.CourtshipIntent,
		Utility:          chosen.FinalUtility,
		ExpectedDuration: 1800,
		OpportunityID:    oppID,
		SourceEventIDs:   sourceEventIDs,
		NoActionReason:   noActionReason,
		Executable:       executable,
	}
}

func classifyNoActionReason(st *CourtshipState, percRecip float64, opp *SocialOpportunity, blocked map[string]string) string {
	for _, reason := range blocked {
		if reason == "blocked by RequestForDistance" || reason == "blocked by NoContactBoundary" {
			return "requested_distance"
		}
		if len(reason) >= 19 && reason[:19] == "blocked by explicit" {
			return "explicit_rejection"
		}
	}
	if opp == nil {
		return "no_social_opportunity"
	}
	if opp.PrivacyLevel < 0.35 {
		return "insufficient_privacy"
	}
	if st.Motivation.RomanticInterest < 0.35 {
		return "insufficient_romantic_interest"
	}
	if st.Motivation.RelationshipReadiness < 0.45 {
		return "insufficient_readiness"
	}
	if percRecip < 0.35 {
		return "low_perceived_reciprocity"
	}
	return "high_rejection_risk"
}

// RecordActionOutcome tracks Started/Completed/Failed/Cancelled lifecycle stages and
// updates ProactiveApproaches / IndirectExpressions / DirectExpressions without double counting.
func (m *Manager) RecordActionOutcome(
	actionInstanceID string,
	stage string, // "Started", "Completed", "Failed", "Cancelled"
	action RomanticActionType,
	actorID, targetID string,
	now int64,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if actionInstanceID == "" {
		return
	}
	prevStage := m.recordedExecIDs[actionInstanceID]
	if prevStage == stage {
		return
	}
	m.recordedExecIDs[actionInstanceID] = stage

	lc := m.actionStats[action]
	switch stage {
	case "Started":
		lc.Started++
	case "Completed":
		lc.Completed++
		st := m.getOrCreateStateLocked(actorID, targetID)
		switch actionCategory(action) {
		case CatProactiveAttention:
			m.stats.ProactiveApproaches++
			st.PursuitState = PursuitActive
		case CatIndirectExpression:
			m.stats.IndirectExpressions++
			if st.ExpressionState == ExprUnexpressed {
				st.ExpressionState = ExprIndirectlyExpressed
				st.Timeline = append(st.Timeline, DecisionTimelineEntry{Timestamp: now, Stage: "IndirectExpression", Summary: string(action)})
			}
			st.PursuitState = PursuitActive
		case CatDirectExpression:
			m.stats.DirectExpressions++
			st.ExpressionState = ExprDirectlyExpressed
			st.PursuitState = PursuitActive
			st.Timeline = append(st.Timeline, DecisionTimelineEntry{Timestamp: now, Stage: "DirectExpression", Summary: string(action)})
		}
	case "Failed":
		lc.Failed++
	case "Cancelled":
		lc.Cancelled++
	}
	m.actionStats[action] = lc
}

func actionCategory(a RomanticActionType) RomanticActionCategory {
	for _, c := range defaultCandidates {
		if c.action == a {
			return c.category
		}
	}
	return CatOrdinarySocial
}

// UpdateReadinessFromExperience updates RelationshipReadiness and CommitmentReadiness from real interaction outcomes.
func (m *Manager) UpdateReadinessFromExperience(actorID, targetID string, quality, safetyDelta, trustDelta float64, fulfilledCommitment bool, now int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.getOrCreateStateLocked(actorID, targetID)
	prof, ok := m.profiles[actorID]
	if !ok {
		return
	}
	deltaR := (quality-0.45)*0.04 + safetyDelta*0.05 + trustDelta*0.03
	if fulfilledCommitment {
		deltaR += 0.03
	}
	prof.RelationshipReadiness = Clamp01(prof.RelationshipReadiness + deltaR*0.5)
	prof.CommitmentReadiness = Clamp01(prof.CommitmentReadiness + (trustDelta*0.04 + deltaR*0.3))
	m.profiles[actorID] = prof

	st.Motivation.RelationshipReadiness = Clamp01(0.6*prof.RelationshipReadiness + 0.4*st.Motivation.RelationshipReadiness + deltaR)
	st.Motivation.CommitmentReadiness = Clamp01(0.6*prof.CommitmentReadiness + 0.4*st.Motivation.CommitmentReadiness + trustDelta*0.04)
	if quality > 0.65 {
		st.ObservedPositiveSignals++
	}
	st.LastEvaluatedAt = now
}

// ApplyRejectionFeedback updates confidence, perceived reciprocity, and pursuit strategy by rejection scope.
func (m *Manager) ApplyRejectionFeedback(actorID, targetID string, scope RejectionScope, now int64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.getOrCreateStateLocked(actorID, targetID)
	prof := m.profiles[actorID]
	st.LastRejectedAt = now
	st.LastRejectionScope = scope

	switch scope {
	case RejectSpecificTime, RejectActivity:
		st.PerceivedReciprocity = Clamp01(st.PerceivedReciprocity - 0.05)
		st.NeedTimeUntil = now + 4*3600
	case RejectRomanticInterest, RejectRelationship:
		st.PerceivedReciprocity = Clamp01(st.PerceivedReciprocity - 0.25)
		st.Motivation.CourtshipIntent = Clamp01(st.Motivation.CourtshipIntent * 0.45)
		st.ResponseState = RespDeclined
		st.PursuitState = PursuitStopped
		prof.SocialConfidence = Clamp01(prof.SocialConfidence - m.cfg.RomanticLearning.ConfidenceLossOnRejection)
		m.profiles[actorID] = prof
	case RejectRequestDistance, RejectNoContact:
		st.PerceivedReciprocity = 0
		st.Motivation.CourtshipIntent = 0
		st.Motivation.ExpressionIntent = 0
		st.ResponseState = RespDeclined
		st.PursuitState = PursuitWithdrawn
		prof.SocialConfidence = Clamp01(prof.SocialConfidence - m.cfg.RomanticLearning.ConfidenceLossOnRejection*1.5)
		m.profiles[actorID] = prof
	}
}

// EvaluateAndSelectAction runs hard boundary/rejection filtering + bounded signaling utility.
func (m *Manager) EvaluateAndSelectAction(
	actorID, targetID string,
	perceivedReciprocity, uncertainty, friendshipValue, opportunityScarcity float64,
	opp *SocialOpportunity,
	targetBoundaries []relcognition.PersonalRelationshipBoundary,
	now int64,
) ActionUtilityResult {
	intent := m.GenerateRomanticIntent(actorID, targetID, perceivedReciprocity, uncertainty, friendshipValue, opportunityScarcity, opp, targetBoundaries, nil, now)
	return ActionUtilityResult{
		Action:       intent.ActionType,
		Category:     intent.Category,
		TargetID:     targetID,
		Allowed:      true,
		FinalUtility: intent.Utility,
	}
}

// SendAndInterpretSignal emits a SocialSignal (isolating ActualIntent) and interprets it on receiver side.
func (m *Manager) SendAndInterpretSignal(
	sig SocialSignal,
	existingRomanticBelief, actorFriendlinessBaseline, desiredRomanticOutcome float64,
) (SignalInterpretation, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check Illusion of Transparency: sender overestimates clarity by bias
	if sig.PerceivedSignalClarity == 0 {
		sig.PerceivedSignalClarity = Clamp01(sig.Clarity + m.cfg.SocialSignals.TransparencyIllusionBias)
	}
	m.signals = append(m.signals, sig)
	if len(m.signals) > 500 {
		m.signals = m.signals[len(m.signals)-500:]
	}
	m.stats.SignalsSent++

	// Deduplicate by SourceActionID per receiver
	if sig.SourceActionID != "" {
		if m.seenActionIDs[sig.RecipientID] == nil {
			m.seenActionIDs[sig.RecipientID] = make(map[string]struct{})
		}
		if _, dup := m.seenActionIDs[sig.RecipientID][sig.SourceActionID]; dup {
			return SignalInterpretation{}, false
		}
		m.seenActionIDs[sig.RecipientID][sig.SourceActionID] = struct{}{}
	}

	interp := InterpretSignal(sig, sig.RecipientID, existingRomanticBelief, actorFriendlinessBaseline, desiredRomanticOutcome, m.cfg)
	if (sig.ActualIntent == "Romantic" && interp.TopInterpretation != "RomanticInterest") ||
		(sig.ActualIntent == "Friendly" && interp.TopInterpretation == "RomanticInterest") {
		m.stats.SignalsMisinterpreted++
	}
	m.interpretations = append(m.interpretations, interp)
	if len(m.interpretations) > 500 {
		m.interpretations = m.interpretations[len(m.interpretations)-500:]
	}
	return interp, true
}

// CreateInvitation creates a scheduled invitation with conflict and active-limit checks.
func (m *Manager) CreateInvitation(
	invType InvitationType,
	senderID string,
	recipients []string,
	activity, observableDesc, intendedMeaning, location string,
	proposedTime int64,
	privacy float64,
	now int64,
) (*Invitation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check time conflict for sender
	for _, ex := range m.invitations {
		if ex.SenderID == senderID && (ex.Status == InvAccepted || ex.Status == InvPending || ex.Status == InvDelivered || ex.Status == InvProposed || ex.Status == InvCounterProposed) {
			if abs64(ex.ProposedTime-proposedTime) < 1800 {
				return nil, fmt.Errorf("time conflict with existing invitation %s", ex.InvitationID)
			}
		}
	}
	m.seq++
	id := fmt.Sprintf("inv_%d_%d", now, m.seq)
	exp := now + int64(m.cfg.Invitation.DefaultExpiryHours*3600.0)
	inv := &Invitation{
		InvitationID:          id,
		Type:                  invType,
		SenderID:              senderID,
		RecipientIDs:          append([]string(nil), recipients...),
		Activity:              activity,
		ObservableDescription: observableDesc,
		IntendedMeaning:       intendedMeaning,
		ProposedTime:          proposedTime,
		ProposedLocation:      location,
		PrivacyLevel:          Clamp01(privacy),
		CreatedAt:             now,
		ExpiresAt:             exp,
		Status:                InvDelivered,
	}
	m.invitations[id] = inv
	m.stats.InvitationsSent++
	return inv, nil
}

func (m *Manager) RespondInvitation(invID string, accept bool, counterTime int64, now int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	inv, ok := m.invitations[invID]
	if !ok {
		return fmt.Errorf("invitation %s not found", invID)
	}
	if accept {
		if err := inv.Accept(now); err != nil {
			return err
		}
		m.stats.InvitationsAccepted++
		return nil
	}
	if counterTime > 0 && m.cfg.Invitation.CounterProposalAllowance {
		return inv.CounterPropose(counterTime)
	}
	inv.Decline()
	m.stats.InvitationsDeclined++
	return nil
}

func (m *Manager) CancelInvitation(invID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	inv, ok := m.invitations[invID]
	if !ok {
		return fmt.Errorf("invitation %s not found", invID)
	}
	inv.Cancel()
	m.stats.InvitationsCancelled++
	return nil
}

// SendDisclosure records a romantic disclosure and returns it.
func (m *Manager) SendDisclosure(
	senderID, recipientID string,
	dType DisclosureType,
	expressedMeaning, intendedMeaning string,
	clarity, vulnerability, intensity float64,
	now int64,
) *RomanticDisclosure {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.seq++
	id := fmt.Sprintf("disc_%d_%d", now, m.seq)
	d := &RomanticDisclosure{
		DisclosureID:     id,
		SenderID:         senderID,
		RecipientID:      recipientID,
		Type:             dType,
		ExpressedMeaning: expressedMeaning,
		IntendedMeaning:  intendedMeaning,
		Clarity:          Clamp01(clarity),
		Vulnerability:    Clamp01(vulnerability),
		Intensity:        Clamp01(intensity),
		CreatedAt:        now,
		DeliveredAt:      now,
		Status:           DiscDelivered,
	}
	m.disclosures[id] = d
	st := m.getOrCreateStateLocked(senderID, recipientID)
	st.ExpressionState = ExprDirectlyExpressed
	if dType == DiscProposeRelationship {
		st.ProposalState = PropProposed
		m.stats.RelationshipProposals++
	}
	st.Timeline = append(st.Timeline, DecisionTimelineEntry{Timestamp: now, Stage: string(dType), Summary: expressedMeaning})
	return d
}

// RespondToDisclosure processes recipient's independent response, enforcing rejections/boundaries
// and optionally confirming mutual relationship agreement via relcognition.Manager.
func (m *Manager) RespondToDisclosure(
	discID string,
	resp RomanticResponseType,
	relCog *relcognition.Manager,
	agreementID string,
	now int64,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	d, ok := m.disclosures[discID]
	if !ok {
		return fmt.Errorf("disclosure %s not found", discID)
	}
	if d.Status != DiscDelivered {
		return fmt.Errorf("disclosure already answered")
	}
	if resp == RespAcceptRelationshipProposal {
		if d.Type != DiscProposeRelationship || relCog == nil || agreementID == "" {
			return fmt.Errorf("invalid relationship proposal")
		}
		if _, err := relCog.ProposeAgreement(agreementID, "RomanticPartner", d.SenderID, d.RecipientID, []string{"mutual_romance"}, true, "private", now); err != nil {
			return err
		}
		if err := relCog.AcceptAgreement(d.SenderID, d.RecipientID, agreementID, 1, now); err != nil {
			return err
		}
		m.stats.ConfirmedRelationships++
	}
	d.Status = DiscResponded
	d.Response = resp
	st := m.getOrCreateStateLocked(d.SenderID, d.RecipientID)

	switch resp {
	case RespReciprocateInterest, RespAcceptDate:
		st.ResponseState = RespPositive
		st.ExpressionState = ExprAcknowledged
		st.Timeline = append(st.Timeline, DecisionTimelineEntry{Timestamp: now, Stage: "PositiveResponse", Summary: string(resp)})
	case RespAcceptRelationshipProposal:
		st.ResponseState = RespPositive
		st.ProposalState = PropAccepted
		st.Timeline = append(st.Timeline, DecisionTimelineEntry{Timestamp: now, Stage: "ProposalAccepted", Summary: "双方确认建立浪漫关系"})
	case RespNeedTime:
		st.ResponseState = RespPending
		st.PursuitState = PursuitPaused
		st.NeedTimeUntil = now + int64(m.cfg.RomanticResponse.NeedTimeCooldownHours*3600.0)
	case RespAskForClarification, RespInterestWithoutCommitment:
		st.ResponseState = RespAmbiguous
	case RespExplicitRejection, RespDeclineRelationship, RespMaintainFriendship, RespSetBoundary, RespRequestDistance:
		st.ResponseState = RespDeclined
		st.PursuitState = PursuitStopped
		if d.Type == DiscProposeRelationship {
			st.ProposalState = PropRejected
		}
		scope := RejectRomanticInterest
		if resp == RespDeclineRelationship {
			scope = RejectRelationship
		} else if resp == RespRequestDistance {
			scope = RejectRequestDistance
		}
		m.seq++
		m.rejections = append(m.rejections, RejectionRecord{
			RejectionID:   fmt.Sprintf("rej_%d_%d", now, m.seq),
			RejectorID:    d.RecipientID,
			TargetID:      d.SenderID,
			Scope:         scope,
			SourceEventID: d.DisclosureID,
			EffectiveAt:   now,
			Active:        true,
		})
		if relCog != nil && (resp == RespSetBoundary || resp == RespExplicitRejection || resp == RespRequestDistance) {
			relCog.AddBoundary(relcognition.PersonalRelationshipBoundary{
				OwnerID:      d.RecipientID,
				TargetID:     d.SenderID,
				BoundaryType: "NoRomanticAdvances",
				Severity:     0.95,
				Visibility:   relcognition.BoundaryExpressed,
				UpdatedAt:    now,
			})
		}
		st.Timeline = append(st.Timeline, DecisionTimelineEntry{Timestamp: now, Stage: "Rejected", Summary: string(resp)})
	}
	return nil
}

// RevokeRejection allows ONLY the rejector to explicitly lift a prior rejection.
func (m *Manager) RevokeRejection(rejectorID, targetID string, scope RejectionScope) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	changed := false
	for i := range m.rejections {
		if m.rejections[i].RejectorID == rejectorID && m.rejections[i].TargetID == targetID && m.rejections[i].Scope == scope && m.rejections[i].Active {
			m.rejections[i].Active = false
			changed = true
		}
	}
	return changed
}

// StepLifecycle expires pending invitations and decays inactive interest in O(E_active).
// Explicit romantic/distance/no-contact rejections NEVER auto-expire.
func (m *Manager) StepLifecycle(dtHours float64, now int64) {
	if dtHours <= 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	for _, inv := range m.invitations {
		if (inv.Status == InvProposed || inv.Status == InvDelivered || inv.Status == InvPending) &&
			inv.ExpiresAt > 0 && now > inv.ExpiresAt {
			inv.Status = InvExpired
			m.stats.ExpiredOpportunities++
		}
	}

	decay := m.cfg.CourtshipMotivation.InterestDecayPerHour * dtHours
	activeCount := 0
	for _, st := range m.states {
		if st.PursuitState != PursuitActive && st.Motivation.RomanticInterest > 0 {
			st.Motivation.RomanticInterest = Clamp01(st.Motivation.RomanticInterest * math.Exp(-decay))
		}
		if st.Motivation.RomanticInterest >= m.cfg.CourtshipMotivation.MinAttractionForInterest {
			activeCount++
		}
	}
	m.stats.ActiveRomanticInterests = activeCount
}

func (m *Manager) Stats() CourtshipStats {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.stats
}

func (m *Manager) RejectionsFor(actorID, targetID string) []RejectionRecord {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []RejectionRecord
	for _, r := range m.rejections {
		if r.Active && r.TargetID == actorID && r.RejectorID == targetID {
			out = append(out, r)
		}
	}
	return out
}

func (m *Manager) RecentSignalsForAgent(agentID string) []SocialSignal {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []SocialSignal
	for _, s := range m.signals {
		if s.ActorID == agentID || s.RecipientID == agentID {
			out = append(out, s)
		}
	}
	return out
}

func (m *Manager) InvitationsForAgent(agentID string) []*Invitation {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*Invitation
	for _, inv := range m.invitations {
		if inv.SenderID == agentID {
			out = append(out, inv)
			continue
		}
		for _, rid := range inv.RecipientIDs {
			if rid == agentID {
				out = append(out, inv)
				break
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CreatedAt < out[j].CreatedAt })
	return out
}

func (m *Manager) SnapshotState() PersistedState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ps := PersistedState{
		Profiles:       make(map[string]CourtshipProfile, len(m.profiles)),
		Rejections:     append([]RejectionRecord(nil), m.rejections...),
		Stats:          m.stats,
		ActionStats:    make(map[RomanticActionType]ActionLifecycleCounts, len(m.actionStats)),
		DecisionTraces: append([]CourtshipDecisionTrace(nil), m.decisionTraces...),
	}
	for k, v := range m.actionStats {
		ps.ActionStats[k] = v
	}
	for k, v := range m.profiles {
		ps.Profiles[k] = v
	}
	for _, st := range m.states {
		ps.States = append(ps.States, st)
	}
	sort.Slice(ps.States, func(i, j int) bool {
		return DirKey(ps.States[i].ActorID, ps.States[i].TargetID) < DirKey(ps.States[j].ActorID, ps.States[j].TargetID)
	})
	for _, inv := range m.invitations {
		ps.Invitations = append(ps.Invitations, inv)
	}
	for _, d := range m.disclosures {
		ps.Disclosures = append(ps.Disclosures, d)
	}
	sort.Slice(ps.Invitations, func(i, j int) bool { return ps.Invitations[i].InvitationID < ps.Invitations[j].InvitationID })
	sort.Slice(ps.Disclosures, func(i, j int) bool { return ps.Disclosures[i].DisclosureID < ps.Disclosures[j].DisclosureID })
	return ps
}

func (m *Manager) RestoreState(ps PersistedState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.profiles = make(map[string]CourtshipProfile, len(ps.Profiles))
	m.states = make(map[string]*CourtshipState, len(ps.States))
	m.invitations = make(map[string]*Invitation, len(ps.Invitations))
	m.disclosures = make(map[string]*RomanticDisclosure, len(ps.Disclosures))
	m.rejections = append([]RejectionRecord(nil), ps.Rejections...)
	m.stats = ps.Stats
	m.actionStats = make(map[RomanticActionType]ActionLifecycleCounts, len(ps.ActionStats))
	for k, v := range ps.ActionStats {
		m.actionStats[k] = v
	}
	m.decisionTraces = append([]CourtshipDecisionTrace(nil), ps.DecisionTraces...)
	m.seq = int64(len(ps.Invitations) + len(ps.Disclosures) + len(ps.Rejections) + len(ps.DecisionTraces))
	for k, v := range ps.Profiles {
		m.profiles[k] = v
	}
	for _, st := range ps.States {
		m.states[DirKey(st.ActorID, st.TargetID)] = st
	}
	for _, inv := range ps.Invitations {
		m.invitations[inv.InvitationID] = inv
	}
	for _, d := range ps.Disclosures {
		m.disclosures[d.DisclosureID] = d
	}
}

func abs64(v int64) int64 {
	if v < 0 {
		return -v
	}
	return v
}

// CompleteInvitation only succeeds after acceptance and an actual meeting.
func (m *Manager) CompleteInvitation(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	inv := m.invitations[id]
	if inv == nil {
		return fmt.Errorf("unknown invitation %s", id)
	}
	return inv.Complete()
}

// ActionStats returns a copy of lifecycle action counts per RomanticActionType.
func (m *Manager) ActionStats() map[RomanticActionType]ActionLifecycleCounts {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make(map[RomanticActionType]ActionLifecycleCounts, len(m.actionStats))
	for k, v := range m.actionStats {
		out[k] = v
	}
	return out
}

// DecisionTraces returns recent CourtshipDecisionTrace entries, optionally filtered by actor/target.
func (m *Manager) DecisionTraces(actorID, targetID string, limit int) []CourtshipDecisionTrace {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []CourtshipDecisionTrace
	for i := len(m.decisionTraces) - 1; i >= 0; i-- {
		tr := m.decisionTraces[i]
		if actorID != "" && tr.ActorID != actorID {
			continue
		}
		if targetID != "" && tr.TargetID != targetID {
			continue
		}
		out = append(out, tr)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out
}
