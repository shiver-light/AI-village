package courtship

import (
	"fmt"
	"math"
)

type InvitationType string

const (
	InvGroup           InvitationType = "GroupInvitation"
	InvSharedActivity  InvitationType = "SharedActivityInvitation"
	InvPrivateMeeting  InvitationType = "PrivateMeetingInvitation"
	InvCasualDate      InvitationType = "CasualDateInvitation"
	InvExplicitDate    InvitationType = "ExplicitRomanticDateInvitation"
)

type InvitationStatus string

const (
	InvProposed        InvitationStatus = "Proposed"
	InvDelivered       InvitationStatus = "Delivered"
	InvPending         InvitationStatus = "Pending"
	InvAccepted        InvitationStatus = "Accepted"
	InvDeclined        InvitationStatus = "Declined"
	InvCounterProposed InvitationStatus = "CounterProposed"
	InvCancelled       InvitationStatus = "Cancelled"
	InvExpired         InvitationStatus = "Expired"
	InvCompleted       InvitationStatus = "Completed"
)

// Invitation represents a scheduled social or romantic invitation with a full lifecycle.
type Invitation struct {
	InvitationID          string           `json:"invitation_id"`
	Type                  InvitationType   `json:"type"`
	SenderID              string           `json:"sender_id"`
	RecipientIDs          []string         `json:"recipient_ids"`
	Activity              string           `json:"activity"`
	ObservableDescription string           `json:"observable_description"`
	ProposedTime          int64            `json:"proposed_time"`
	ProposedLocation      string           `json:"proposed_location"`
	PrivacyLevel          float64          `json:"privacy_level"`
	CreatedAt             int64            `json:"created_at"`
	ExpiresAt             int64            `json:"expires_at"`
	Status                InvitationStatus `json:"status"`
	CounterProposedTime   int64            `json:"counter_proposed_time,omitempty"`
	// Simulator-only field (never read by recipient)
	IntendedMeaning string `json:"intended_meaning,omitempty"`
}

func (inv *Invitation) Accept(now int64) error {
	if inv.Status == InvExpired || inv.Status == InvCancelled || inv.Status == InvDeclined || inv.Status == InvCompleted {
		return fmt.Errorf("invitation %s in terminal status %s", inv.InvitationID, inv.Status)
	}
	if inv.ExpiresAt > 0 && now > inv.ExpiresAt {
		inv.Status = InvExpired
		return fmt.Errorf("invitation %s expired", inv.InvitationID)
	}
	inv.Status = InvAccepted
	return nil
}

func (inv *Invitation) Decline() {
	if inv.Status == InvCompleted || inv.Status == InvExpired || inv.Status == InvCancelled {
		return
	}
	inv.Status = InvDeclined
}

func (inv *Invitation) CounterPropose(newTime int64) error {
	if inv.Status == InvExpired || inv.Status == InvCancelled || inv.Status == InvCompleted {
		return fmt.Errorf("cannot counter-propose terminal invitation %s", inv.InvitationID)
	}
	inv.CounterProposedTime = newTime
	inv.Status = InvCounterProposed
	return nil
}

func (inv *Invitation) Cancel() {
	if inv.Status == InvCompleted || inv.Status == InvExpired {
		return
	}
	inv.Status = InvCancelled
}

func (inv *Invitation) Complete() error {
	if inv.Status != InvAccepted {
		return fmt.Errorf("only accepted invitation can complete, got %s", inv.Status)
	}
	inv.Status = InvCompleted
	return nil
}

type DisclosureType string

const (
	DiscAppreciation         DisclosureType = "ExpressAppreciation"
	DiscLiking               DisclosureType = "ExpressLiking"
	DiscRomanticInterest     DisclosureType = "ExpressRomanticInterest"
	DiscAskMutualFeelings    DisclosureType = "AskMutualFeelings"
	DiscProposeRelationship  DisclosureType = "ProposeRelationship"
)

type DisclosureStatus string

const (
	DiscPending   DisclosureStatus = "Pending"
	DiscDelivered DisclosureStatus = "Delivered"
	DiscResponded DisclosureStatus = "Responded"
)

type RomanticDisclosure struct {
	DisclosureID     string           `json:"disclosure_id"`
	SenderID         string           `json:"sender_id"`
	RecipientID      string           `json:"recipient_id"`
	Type             DisclosureType   `json:"type"`
	ExpressedMeaning string           `json:"expressed_meaning"`
	Clarity          float64          `json:"clarity"`
	Vulnerability    float64          `json:"vulnerability"`
	Intensity        float64          `json:"emotional_intensity"`
	CreatedAt        int64            `json:"created_at"`
	DeliveredAt      int64            `json:"delivered_at"`
	Status           DisclosureStatus `json:"status"`
	Response         RomanticResponseType `json:"response,omitempty"`
	// Simulator-only
	IntendedMeaning string `json:"intended_meaning,omitempty"`
}

type RomanticResponseType string

const (
	RespReciprocateInterest         RomanticResponseType = "ReciprocateInterest"
	RespAcceptDate                  RomanticResponseType = "AcceptDate"
	RespAcceptRelationshipProposal  RomanticResponseType = "AcceptRelationshipProposal"
	RespInterestWithoutCommitment   RomanticResponseType = "ExpressInterestWithoutCommitment"
	RespNeedTime                    RomanticResponseType = "NeedTime"
	RespAskForClarification         RomanticResponseType = "AskForClarification"
	RespMaintainFriendship          RomanticResponseType = "MaintainFriendship"
	RespDeclineDate                 RomanticResponseType = "DeclineDate"
	RespDeclineRelationship         RomanticResponseType = "DeclineRelationship"
	RespExplicitRejection           RomanticResponseType = "ExplicitRejection"
	RespSetBoundary                 RomanticResponseType = "SetBoundary"
	RespRequestDistance             RomanticResponseType = "RequestDistance"
	RespNoResponse                  RomanticResponseType = "NoResponse"
)

// EvaluateRomanticResponse determines a recipient's independent response based solely on
// their own attraction, readiness, friendship preservation, and boundaries.
// Silence / NeedTime NEVER counts as acceptance.
func EvaluateRomanticResponse(
	disclosure RomanticDisclosure,
	recipientRomanticAttraction float64,
	recipientReadiness float64,
	recipientCommitmentReadiness float64,
	friendshipValue float64,
	friendshipPreservation float64,
	recipThreshold float64,
) RomanticResponseType {
	if recipThreshold <= 0 {
		recipThreshold = 0.50
	}
	if recipientRomanticAttraction < 0.25 {
		if friendshipValue*friendshipPreservation > 0.45 {
			return RespMaintainFriendship
		}
		if disclosure.Type == DiscProposeRelationship {
			return RespDeclineRelationship
		}
		return RespExplicitRejection
	}
	if recipientRomanticAttraction < recipThreshold {
		if disclosure.Clarity < 0.45 {
			return RespAskForClarification
		}
		if friendshipValue*friendshipPreservation > 0.50 {
			return RespMaintainFriendship
		}
		return RespExplicitRejection
	}
	// Recipient IS attracted (>= recipThreshold)
	if disclosure.Type == DiscProposeRelationship {
		if recipientReadiness >= 0.55 && recipientCommitmentReadiness >= 0.50 {
			return RespAcceptRelationshipProposal
		}
		if recipientReadiness < 0.40 {
			return RespNeedTime
		}
		return RespInterestWithoutCommitment
	}
	if recipientReadiness < 0.35 {
		return RespInterestWithoutCommitment
	}
	_ = math.Abs(0) // keep math import used if needed
	return RespReciprocateInterest
}
