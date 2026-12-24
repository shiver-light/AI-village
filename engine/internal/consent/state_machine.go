package consent

import (
	"fmt"
)

type ConsentStatus string

const (
	StatusNotRequested       ConsentStatus = "NotRequested"
	StatusRequested          ConsentStatus = "Requested"
	StatusPending            ConsentStatus = "Pending"
	StatusNeedsClarification ConsentStatus = "NeedsClarification"
	StatusDeferred           ConsentStatus = "Deferred"
	StatusGranted            ConsentStatus = "Granted"
	StatusDeclined           ConsentStatus = "Declined"
	StatusWithdrawn          ConsentStatus = "Withdrawn"
	StatusSuspended          ConsentStatus = "Suspended"
	StatusExpired            ConsentStatus = "Expired"
	StatusInvalidated        ConsentStatus = "Invalidated"
	StatusCompleted          ConsentStatus = "Completed"
)

type RejectionReason string

const (
	ReasonMissingConsent        RejectionReason = "MissingConsent"
	ReasonPendingConsent        RejectionReason = "PendingConsent"
	ReasonExplicitRefusal       RejectionReason = "ExplicitRefusal"
	ReasonConsentWithdrawn      RejectionReason = "ConsentWithdrawn"
	ReasonConsentExpired        RejectionReason = "ConsentExpired"
	ReasonCapacityUnavailable   RejectionReason = "CapacityUnavailable"
	ReasonNotVoluntary          RejectionReason = "NotVoluntary"
	ReasonBoundaryConflict      RejectionReason = "BoundaryConflict"
	ReasonContextChanged        RejectionReason = "ContextChanged"
	ReasonScopeMismatch         RejectionReason = "ScopeMismatch"
	ReasonVersionMismatch       RejectionReason = "VersionMismatch"
	ReasonParticipantMismatch   RejectionReason = "ParticipantMismatch"
	ReasonAgeRequirementFailed  RejectionReason = "AgeRequirementFailed"
	ReasonRequiresClarification RejectionReason = "RequiresClarification"
	ReasonInteractionCancelled  RejectionReason = "InteractionCancelled"
)

type ParticipantConsent struct {
	AgentID             string        `json:"agent_id"`
	InteractionID       string        `json:"interaction_id"`
	Decision            ConsentStatus `json:"decision"`
	DecisionCapacity    bool          `json:"decision_capacity"`
	Voluntary           bool          `json:"voluntary"`
	ExplicitlyConfirmed bool          `json:"explicitly_confirmed"`
	ConfirmedScope      string        `json:"confirmed_scope"`
	ConfirmedVersion    uint64        `json:"confirmed_version"`
	ConfirmedAt         int64         `json:"confirmed_at,omitempty"`
	WithdrawnAt         int64         `json:"withdrawn_at,omitempty"`
	LastCheckedAt       int64         `json:"last_checked_at"`
}

type RevocationRecord struct {
	ActorID   string `json:"actor_id"`
	Reason    string `json:"reason"`
	Timestamp int64  `json:"timestamp"`
}

// ConsentContext is the authoritative per-interaction consent state machine.
type ConsentContext struct {
	InteractionID        string                         `json:"interaction_id"`
	ParticipantIDs       []string                       `json:"participant_ids"`
	InteractionType      string                         `json:"interaction_type"`
	Scope                string                         `json:"scope"`
	ContextVersion       uint64                         `json:"context_version"`
	CreatedAt            int64                          `json:"created_at"`
	ValidFrom            int64                          `json:"valid_from"`
	ValidUntil           int64                          `json:"valid_until"`
	ParticipantDecisions map[string]*ParticipantConsent `json:"participant_decisions"`
	CurrentStatus        ConsentStatus                  `json:"current_status"`
	LastValidatedAt      int64                          `json:"last_validated_at"`
	InvalidatedReason    RejectionReason                `json:"invalidated_reason,omitempty"`
	RevocationHistory    []RevocationRecord             `json:"revocation_history,omitempty"`
}

func NewConsentContext(id string, participants []string, intType, scope string, now, validForSec int64) *ConsentContext {
	decs := make(map[string]*ParticipantConsent, len(participants))
	for _, pid := range participants {
		decs[pid] = &ParticipantConsent{
			AgentID:          pid,
			InteractionID:    id,
			Decision:         StatusPending,
			DecisionCapacity: true,
			Voluntary:        true,
		}
	}
	return &ConsentContext{
		InteractionID:        id,
		ParticipantIDs:       append([]string(nil), participants...),
		InteractionType:      intType,
		Scope:                scope,
		ContextVersion:       1,
		CreatedAt:            now,
		ValidFrom:            now,
		ValidUntil:           now + validForSec,
		ParticipantDecisions: decs,
		CurrentStatus:        StatusPending,
		LastValidatedAt:      now,
	}
}

// SubmitDecision records a participant's explicit decision against a specific scope & version.
func (c *ConsentContext) SubmitDecision(
	agentID string,
	decision ConsentStatus,
	scope string,
	version uint64,
	capable, voluntary bool,
	now int64,
) error {
	if c.CurrentStatus == StatusCompleted || c.CurrentStatus == StatusWithdrawn || c.CurrentStatus == StatusDeclined || c.CurrentStatus == StatusExpired {
		return fmt.Errorf("consent context %s is in terminal status %s", c.InteractionID, c.CurrentStatus)
	}
	pc, ok := c.ParticipantDecisions[agentID]
	if !ok {
		return fmt.Errorf("agent %s is not a participant in %s", agentID, c.InteractionID)
	}
	if version != c.ContextVersion {
		c.CurrentStatus = StatusInvalidated
		c.InvalidatedReason = ReasonVersionMismatch
		return fmt.Errorf("version mismatch: expected %d, got %d", c.ContextVersion, version)
	}
	if scope != c.Scope {
		c.CurrentStatus = StatusInvalidated
		c.InvalidatedReason = ReasonScopeMismatch
		return fmt.Errorf("scope mismatch: expected %s, got %s", c.Scope, scope)
	}

	pc.Decision = decision
	pc.DecisionCapacity = capable
	pc.Voluntary = voluntary
	pc.ConfirmedScope = scope
	pc.ConfirmedVersion = version
	pc.LastCheckedAt = now

	switch decision {
	case StatusWithdrawn:
		pc.ExplicitlyConfirmed = false
		pc.WithdrawnAt = now
		c.CurrentStatus = StatusWithdrawn
		c.InvalidatedReason = ReasonConsentWithdrawn
		c.RevocationHistory = append(c.RevocationHistory, RevocationRecord{ActorID: agentID, Reason: "withdrawn", Timestamp: now})
		return nil
	case StatusDeclined:
		pc.ExplicitlyConfirmed = false
		c.CurrentStatus = StatusDeclined
		c.InvalidatedReason = ReasonExplicitRefusal
		return nil
	case StatusDeferred, StatusNeedsClarification:
		pc.ExplicitlyConfirmed = false
		c.CurrentStatus = decision
		return nil
	case StatusGranted:
		if !capable || !voluntary {
			pc.ExplicitlyConfirmed = false
			c.CurrentStatus = StatusInvalidated
			if !capable {
				c.InvalidatedReason = ReasonCapacityUnavailable
			} else {
				c.InvalidatedReason = ReasonNotVoluntary
			}
			return fmt.Errorf("cannot grant consent without capacity and voluntariness")
		}
		pc.ExplicitlyConfirmed = true
		pc.ConfirmedAt = now
	}

	// Transition to Granted ONLY if ALL participants explicitly confirmed matching scope & version
	allGranted := len(c.ParticipantIDs) > 0
	for _, pid := range c.ParticipantIDs {
		d := c.ParticipantDecisions[pid]
		if d == nil || d.Decision != StatusGranted || !d.ExplicitlyConfirmed || d.ConfirmedVersion != c.ContextVersion || d.ConfirmedScope != c.Scope || !d.DecisionCapacity || !d.Voluntary {
			allGranted = false
			break
		}
	}
	if allGranted {
		c.CurrentStatus = StatusGranted
	}
	return nil
}

// Withdraw immediately revokes consent without requiring partner approval or reason.
func (c *ConsentContext) Withdraw(agentID, reason string, now int64) {
	if pc, ok := c.ParticipantDecisions[agentID]; ok {
		pc.Decision = StatusWithdrawn
		pc.ExplicitlyConfirmed = false
		pc.WithdrawnAt = now
	}
	c.CurrentStatus = StatusWithdrawn
	c.InvalidatedReason = ReasonConsentWithdrawn
	c.RevocationHistory = append(c.RevocationHistory, RevocationRecord{ActorID: agentID, Reason: reason, Timestamp: now})
}

// InvalidateForContextChange bumps ContextVersion and clears prior confirmations.
func (c *ConsentContext) InvalidateForContextChange(reason RejectionReason, newScope string) {
	c.ContextVersion++
	if newScope != "" {
		c.Scope = newScope
	}
	c.CurrentStatus = StatusInvalidated
	c.InvalidatedReason = reason
	for _, pc := range c.ParticipantDecisions {
		pc.ExplicitlyConfirmed = false
	}
}

func (c *ConsentContext) Complete() error {
	if c.CurrentStatus != StatusGranted {
		return fmt.Errorf("cannot complete ungranted consent (%s)", c.CurrentStatus)
	}
	c.CurrentStatus = StatusCompleted
	return nil
}

type EligibilityResult struct {
	Eligible      bool              `json:"eligible"`
	Reasons       []RejectionReason `json:"reasons,omitempty"`
	PublicMessage string            `json:"public_message"`
}

// EvaluateInteractionEligibility enforces ALL 12 necessary conditions deterministically.
// Utility scores or relationship status can NEVER substitute for any missing condition.
func EvaluateInteractionEligibility(
	ctx *ConsentContext,
	profiles map[string]AutonomyProfile,
	boundaries []ExtendedBoundary,
	coercionByParticipant map[string]bool,
	expectedScope string,
	expectedVersion uint64,
	now int64,
) EligibilityResult {
	var reasons []RejectionReason
	if ctx == nil {
		return EligibilityResult{Eligible: false, Reasons: []RejectionReason{ReasonMissingConsent}, PublicMessage: "缺少有效同意上下文"}
	}
	if ctx.CurrentStatus == StatusCompleted {
		reasons = append(reasons, ReasonInteractionCancelled)
	}
	if ctx.CurrentStatus == StatusWithdrawn {
		reasons = append(reasons, ReasonConsentWithdrawn)
	}
	if ctx.CurrentStatus == StatusDeclined {
		reasons = append(reasons, ReasonExplicitRefusal)
	}
	if ctx.CurrentStatus == StatusNeedsClarification {
		reasons = append(reasons, ReasonRequiresClarification)
	}
	if ctx.CurrentStatus == StatusPending || ctx.CurrentStatus == StatusDeferred || ctx.CurrentStatus == StatusRequested || ctx.CurrentStatus == StatusNotRequested {
		reasons = append(reasons, ReasonPendingConsent)
	}
	if ctx.ValidUntil > 0 && now > ctx.ValidUntil {
		ctx.CurrentStatus = StatusExpired
		reasons = append(reasons, ReasonConsentExpired)
	}
	if expectedScope != "" && ctx.Scope != expectedScope {
		reasons = append(reasons, ReasonScopeMismatch)
	}
	if expectedVersion > 0 && ctx.ContextVersion != expectedVersion {
		reasons = append(reasons, ReasonVersionMismatch)
	}

	for _, pid := range ctx.ParticipantIDs {
		prof, ok := profiles[pid]
		if !ok || !prof.AgeKnown || !prof.IsAdult {
			reasons = append(reasons, ReasonAgeRequirementFailed)
		}
		if ok && !prof.HasDecisionCapacity {
			reasons = append(reasons, ReasonCapacityUnavailable)
		}
		if coercionByParticipant != nil && coercionByParticipant[pid] {
			reasons = append(reasons, ReasonNotVoluntary)
		}
		pc := ctx.ParticipantDecisions[pid]
		if pc == nil || !pc.ExplicitlyConfirmed || pc.Decision != StatusGranted || pc.ConfirmedVersion != ctx.ContextVersion || pc.ConfirmedScope != ctx.Scope {
			reasons = append(reasons, ReasonMissingConsent)
		} else if !pc.DecisionCapacity {
			reasons = append(reasons, ReasonCapacityUnavailable)
		} else if !pc.Voluntary {
			reasons = append(reasons, ReasonNotVoluntary)
		}
	}

	// Check boundaries for any participant
	for _, b := range boundaries {
		if b.Status == BoundNotAllowed || b.Status == BoundWithdrawn || b.Status == BoundTempUnavailable {
			for _, pid := range ctx.ParticipantIDs {
				if pid == b.OwnerID && (b.InteractionScope == ctx.Scope || b.InteractionScope == "*" || b.BoundaryType == ctx.InteractionType) {
					for _, other := range ctx.ParticipantIDs {
						if other != pid && (b.CounterpartyScope == other || b.CounterpartyScope == "*") {
							reasons = append(reasons, ReasonBoundaryConflict)
						}
					}
				}
			}
		}
	}

	if ctx.CurrentStatus != StatusGranted && len(reasons) == 0 {
		reasons = append(reasons, ReasonMissingConsent)
	}

	ctx.LastValidatedAt = now
	if len(reasons) > 0 {
		return EligibilityResult{
			Eligible:      false,
			Reasons:       reasons,
			PublicMessage: "当前互动未满足双方明确同意或边界要求",
		}
	}
	return EligibilityResult{
		Eligible:      true,
		PublicMessage: "双方已确认一致范围与版本的有效同意",
	}
}
