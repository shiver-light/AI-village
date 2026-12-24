package relstructures

import (
	"fmt"
	"sort"
)

type AgreementStatus string

const (
	AgProposed          AgreementStatus = "Proposed"
	AgUnderNegotiation  AgreementStatus = "UnderNegotiation"
	AgMutuallyConfirmed AgreementStatus = "MutuallyConfirmed"
	AgActive            AgreementStatus = "Active"
	AgSuperseded        AgreementStatus = "Superseded"
	AgWithdrawn         AgreementStatus = "Withdrawn"
	AgRejected          AgreementStatus = "Rejected"
	AgExpired           AgreementStatus = "Expired"
)

type NegotiationResponse string

const (
	NegAccept           NegotiationResponse = "Accept"
	NegReject           NegotiationResponse = "Reject"
	NegNeedTime         NegotiationResponse = "NeedTime"
	NegClarify          NegotiationResponse = "Clarify"
	NegCounterProposal  NegotiationResponse = "CounterProposal"
	NegPartialAgreement NegotiationResponse = "PartialAgreement"
	NegWithdraw         NegotiationResponse = "Withdraw"
	NegMaintainExisting NegotiationResponse = "MaintainExistingAgreement"
)

// NetworkAgreement supports 2-party or multi-party versioned relationship agreements.
// Activated ONLY when ALL RequiredSignatories accept the exact same Version.
type NetworkAgreement struct {
	AgreementID         string                    `json:"agreement_id"`
	ParticipantIDs      []string                  `json:"participant_ids"`
	RequiredSignatories []string                  `json:"required_signatories"`
	StructureType       RelationshipStructureType `json:"structure_type"`
	Terms               []ExclusivityRule         `json:"terms,omitempty"`
	Version             uint64                    `json:"version"`
	ProposedBy          string                    `json:"proposed_by"`
	AcceptedBy          map[string]uint64         `json:"accepted_by"`
	RejectedBy          []string                  `json:"rejected_by,omitempty"`
	WithdrawnBy         []string                  `json:"withdrawn_by,omitempty"`
	EffectiveAt         int64                     `json:"effective_at,omitempty"`
	ExpiresAt           int64                     `json:"expires_at,omitempty"`
	Status              AgreementStatus           `json:"status"`
	Visibility          string                    `json:"visibility"` // Private, ParticipantsOnly, Public
	SupersededVersion   uint64                    `json:"superseded_version,omitempty"`
}

func NewNetworkAgreement(
	id string,
	participants, signatories []string,
	stType RelationshipStructureType,
	terms []ExclusivityRule,
	proposerID, visibility string,
) *NetworkAgreement {
	if len(signatories) == 0 {
		signatories = append([]string(nil), participants...)
	}
	acc := map[string]uint64{proposerID: 1}
	for i := range terms {
		terms[i].AgreementID = id
		terms[i].Version = 1
		terms[i].Status = RuleUnderDiscussion
	}
	return &NetworkAgreement{
		AgreementID:         id,
		ParticipantIDs:      append([]string(nil), participants...),
		RequiredSignatories: append([]string(nil), signatories...),
		StructureType:       stType,
		Terms:               terms,
		Version:             1,
		ProposedBy:          proposerID,
		AcceptedBy:          acc,
		Status:              AgUnderNegotiation,
		Visibility:          visibility,
	}
}

func (a *NetworkAgreement) isSignatory(id string) bool {
	for _, s := range a.RequiredSignatories {
		if s == id {
			return true
		}
	}
	return false
}

// AcceptVersion records a signatory's acceptance of a specific version.
// Non-signatories cannot impose obligations; version mismatch fails.
func (a *NetworkAgreement) AcceptVersion(actorID string, version uint64, now int64) error {
	if !a.isSignatory(actorID) {
		return fmt.Errorf("agent %s is not a required signatory", actorID)
	}
	if a.Status == AgWithdrawn || a.Status == AgRejected || a.Status == AgSuperseded || a.Status == AgExpired {
		return fmt.Errorf("agreement %s in terminal status %s", a.AgreementID, a.Status)
	}
	if version != a.Version {
		return fmt.Errorf("version mismatch: expected %d, got %d", a.Version, version)
	}
	if a.AcceptedBy == nil {
		a.AcceptedBy = make(map[string]uint64)
	}
	a.AcceptedBy[actorID] = version

	allSigned := len(a.RequiredSignatories) > 0
	for _, req := range a.RequiredSignatories {
		if a.AcceptedBy[req] != a.Version {
			allSigned = false
			break
		}
	}
	if allSigned {
		a.Status = AgActive
		a.EffectiveAt = now
		for i := range a.Terms {
			a.Terms[i].Status = RuleActive
			a.Terms[i].EffectiveAt = now
		}
	}
	return nil
}

func (a *NetworkAgreement) Reject(actorID string) error {
	if !a.isSignatory(actorID) {
		return fmt.Errorf("agent %s is not a signatory", actorID)
	}
	if a.Status == AgActive {
		return fmt.Errorf("cannot reject already active agreement; withdraw or renegotiate")
	}
	a.RejectedBy = append(a.RejectedBy, actorID)
	a.Status = AgRejected
	return nil
}

// WithdrawParticipant allows unilateral exit without requiring unanimous approval.
func (a *NetworkAgreement) WithdrawParticipant(actorID string) error {
	found := false
	for _, p := range a.ParticipantIDs {
		if p == actorID {
			found = true
			break
		}
	}
	if !found {
		return fmt.Errorf("agent %s is not a participant in %s", actorID, a.AgreementID)
	}
	a.WithdrawnBy = append(a.WithdrawnBy, actorID)
	a.Status = AgWithdrawn
	for i := range a.Terms {
		a.Terms[i].Status = RuleWithdrawn
	}
	return nil
}

// ReviseAgreement creates a new version (v+1) without invalidating existing active v until v+1 is confirmed.
func (a *NetworkAgreement) ReviseAsNewProposal(newID, proposerID string, newParticipants []string, newTerms []ExclusivityRule) *NetworkAgreement {
	next := NewNetworkAgreement(newID, newParticipants, newParticipants, a.StructureType, newTerms, proposerID, a.Visibility)
	next.Version = a.Version + 1
	next.SupersededVersion = a.Version
	next.AcceptedBy[proposerID] = next.Version
	for i := range next.Terms {
		next.Terms[i].Version = next.Version
	}
	return next
}

// ClassifyAgentStructure derives an agent's RelationshipStructureType from their active
// confirmed agreements and partner edges. Multiple unnegotiated partners NEVER auto-classify as CNM.
func ClassifyAgentStructure(agentID string, partnerIDs []string, activeAgreements []*NetworkAgreement) RelationshipStructureType {
	if len(activeAgreements) == 0 {
		if len(partnerIDs) > 1 {
			return StructUnknownConflicting
		}
		return StructUndefined
	}
	hasMonogamy := false
	hasOpen := false
	hasPoly := false
	hasPolyfid := false
	for _, ag := range activeAgreements {
		if ag.Status != AgActive {
			continue
		}
		switch ag.StructureType {
		case StructMonogamy:
			hasMonogamy = true
		case StructOpenRelationship:
			hasOpen = true
		case StructPolyamory:
			hasPoly = true
		case StructPolyfidelity:
			hasPolyfid = true
		case StructRelAnarchy:
			return StructRelAnarchy
		}
	}
	if hasMonogamy && len(partnerIDs) > 1 {
		return StructUnknownConflicting
	}
	if hasPolyfid {
		return StructPolyfidelity
	}
	if hasPoly {
		return StructPolyamory
	}
	if hasOpen {
		return StructOpenRelationship
	}
	if hasMonogamy {
		return StructMonogamy
	}
	sort.Strings(partnerIDs)
	return StructCustom
}
