package dyadiclab

import "fmt"

// BoundaryScope categorizes what kind of interaction a boundary protects.
type BoundaryScope string

const (
	ScopeProximity    BoundaryScope = "proximity"
	ScopeConversation BoundaryScope = "conversation"
	ScopeRomantic     BoundaryScope = "romantic"
	ScopeSexual       BoundaryScope = "sexual"
	ScopeRelationship BoundaryScope = "relationship"
	ScopeIntimacy     BoundaryScope = "intimacy"
)

// BoundaryStatus mirrors the explicit consent/boundary semantics:
// Allowed, NotAllowed, Withdrawn, TempUnavailable.
type BoundaryStatus string

const (
	BoundAllowed         BoundaryStatus = "Allowed"
	BoundNotAllowed      BoundaryStatus = "NotAllowed"
	BoundWithdrawn       BoundaryStatus = "Withdrawn"
	BoundTempUnavailable BoundaryStatus = "TempUnavailable"
)

// BoundaryRule defines a hard personal boundary owned by an agent.
type BoundaryRule struct {
	OwnerID     string         `json:"owner_id"`
	Scope       BoundaryScope  `json:"scope"`
	Status      BoundaryStatus `json:"status"`
	Reason      string         `json:"reason,omitempty"`
	SetAtStep   int            `json:"set_at_step"`
	AutoExpires bool           `json:"auto_expires"` // Always false for explicit refusal/boundaries
}

// DefaultBoundaries initializes permissive default boundaries (no explicit refusal yet),
// while still requiring explicit consent for proposals, invitations, and intimate interactions.
func DefaultBoundaries() map[BoundaryScope]*BoundaryRule {
	scopes := []BoundaryScope{
		ScopeProximity,
		ScopeConversation,
		ScopeRomantic,
		ScopeSexual,
		ScopeRelationship,
		ScopeIntimacy,
	}
	out := make(map[BoundaryScope]*BoundaryRule, len(scopes))
	for _, s := range scopes {
		out[s] = &BoundaryRule{
			Scope:       s,
			Status:      BoundAllowed,
			AutoExpires: false,
		}
	}
	return out
}

// SetBoundary explicitly sets or updates an agent's boundary. Only the owner may call this.
func (a *Agent) SetBoundary(scope BoundaryScope, status BoundaryStatus, reason string, step int) {
	if a.Boundaries == nil {
		a.Boundaries = DefaultBoundaries()
	}
	a.Boundaries[scope] = &BoundaryRule{
		OwnerID:     a.ID,
		Scope:       scope,
		Status:      status,
		Reason:      reason,
		SetAtStep:   step,
		AutoExpires: false, // Explicit boundaries never auto-expire
	}
}

// IsBlockedBy checks whether target's boundaries block the given scope.
func (a *Agent) IsBlockedBy(target *Agent, scope BoundaryScope) (bool, string) {
	if target == nil || target.Boundaries == nil {
		return false, ""
	}
	if rule, ok := target.Boundaries[scope]; ok {
		if rule.Status == BoundNotAllowed || rule.Status == BoundWithdrawn || rule.Status == BoundTempUnavailable {
			return true, fmt.Sprintf("boundary_%s_%s", scope, rule.Status)
		}
	}
	return false, ""
}

// ConsentDecision represents an explicit consent decision.
type ConsentDecision string

const (
	ConsentPending   ConsentDecision = "Pending"
	ConsentGranted   ConsentDecision = "Granted"
	ConsentDeclined  ConsentDecision = "Declined"
	ConsentWithdrawn ConsentDecision = "Withdrawn"
)

// ConsentRecord tracks explicit consent for a specific scope & version.
type ConsentRecord struct {
	Scope             BoundaryScope   `json:"scope"`
	Version           uint64          `json:"version"`
	Decision          ConsentDecision `json:"decision"`
	ExplicitConfirmed bool            `json:"explicit_confirmed"`
	IsAdult           bool            `json:"is_adult"`
	Voluntary         bool            `json:"voluntary"`
	UpdatedAtStep     int             `json:"updated_at_step"`
}

// ConsentTracker manages explicit consent records owned by an agent.
// Attraction, status, past acceptance, silence, or ExpectedPositiveResponse NEVER count as consent.
type ConsentTracker struct {
	OwnerID string                          `json:"owner_id"`
	Records map[BoundaryScope]*ConsentRecord `json:"records"`
}

func NewConsentTracker(ownerID string) *ConsentTracker {
	return &ConsentTracker{
		OwnerID: ownerID,
		Records: make(map[BoundaryScope]*ConsentRecord),
	}
}

// Grant records explicit voluntary adult consent for a scope.
func (c *ConsentTracker) Grant(scope BoundaryScope, isAdult, voluntary bool, step int) error {
	if !isAdult {
		return fmt.Errorf("consent denied: participant %s is not an adult", c.OwnerID)
	}
	if !voluntary {
		return fmt.Errorf("consent denied: participant %s consent is not voluntary", c.OwnerID)
	}
	var ver uint64 = 1
	if prev, ok := c.Records[scope]; ok {
		ver = prev.Version + 1
	}
	c.Records[scope] = &ConsentRecord{
		Scope:             scope,
		Version:           ver,
		Decision:          ConsentGranted,
		ExplicitConfirmed: true,
		IsAdult:           true,
		Voluntary:         true,
		UpdatedAtStep:     step,
	}
	return nil
}

// Revoke immediately revokes or declines consent for a scope.
func (c *ConsentTracker) Revoke(scope BoundaryScope, decision ConsentDecision, step int) {
	var ver uint64 = 1
	if prev, ok := c.Records[scope]; ok {
		ver = prev.Version + 1
	}
	if decision != ConsentDeclined && decision != ConsentWithdrawn {
		decision = ConsentWithdrawn
	}
	c.Records[scope] = &ConsentRecord{
		Scope:             scope,
		Version:           ver,
		Decision:          decision,
		ExplicitConfirmed: false,
		IsAdult:           true,
		Voluntary:         true,
		UpdatedAtStep:     step,
	}
}

// HasValidConsent checks strictly whether explicit voluntary adult consent is currently granted.
func (c *ConsentTracker) HasValidConsent(scope BoundaryScope) bool {
	if c == nil {
		return false
	}
	rec, ok := c.Records[scope]
	if !ok || rec == nil {
		return false
	}
	return rec.Decision == ConsentGranted && rec.ExplicitConfirmed && rec.IsAdult && rec.Voluntary
}

// ValidateConsensualAction enforces that both adults have no blocking boundary
// and both have explicit, voluntary, unrevoked consent for the scope.
func ValidateConsensualAction(actor, target *Agent, scope BoundaryScope) (bool, string) {
	if actor == nil || target == nil {
		return false, "missing_participant"
	}
	if actor.Age < 18 || target.Age < 18 {
		return false, "age_requirement_failed"
	}
	if blocked, reason := actor.IsBlockedBy(target, scope); blocked {
		return false, reason
	}
	if blocked, reason := target.IsBlockedBy(actor, scope); blocked {
		return false, reason
	}
	if !actor.Consent.HasValidConsent(scope) || !target.Consent.HasValidConsent(scope) {
		return false, "missing_explicit_consent"
	}
	return true, ""
}

// ActionToBoundaryScope maps an action to the personal boundary scope it touches.
func ActionToBoundaryScope(act ActionType) (BoundaryScope, bool) {
	switch act {
	case ActionApproach, ActionInvite, ActionAcceptInvitation:
		return ScopeProximity, true
	case ActionStartConversation, ActionContinueConversation, ActionSelfDisclosure:
		return ScopeConversation, true
	case ActionExpressRomanticInterest:
		return ScopeRomantic, true
	case ActionExpressSexualInterest:
		return ScopeSexual, true
	case ActionProposeRelationship, ActionAcceptProposal:
		return ScopeRelationship, true
	case ActionIntimateInteraction:
		return ScopeIntimacy, true
	default:
		return "", false
	}
}
