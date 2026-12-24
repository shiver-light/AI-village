package relcognition

import (
	"fmt"
	"math"
)

// AgreementStatus tracks the strict lifecycle of a mutual relationship agreement.
type AgreementStatus string

const (
	AgreementProposed          AgreementStatus = "Proposed"
	AgreementPending           AgreementStatus = "Pending"
	AgreementAcceptedByOne     AgreementStatus = "AcceptedByOne"
	AgreementMutuallyConfirmed AgreementStatus = "MutuallyConfirmed"
	AgreementRejected          AgreementStatus = "Rejected"
	AgreementExpired           AgreementStatus = "Expired"
	AgreementRevoked           AgreementStatus = "Revoked"
	AgreementSuperseded        AgreementStatus = "Superseded"
)

// RelationshipAgreement represents an explicit shared commitment or boundary pact.
type RelationshipAgreement struct {
	AgreementID      string          `json:"agreement_id"`
	AgreementType    string          `json:"agreement_type"`
	ProposerID       string          `json:"proposer_id"`
	ResponderID      string          `json:"responder_id"`
	Terms            []string        `json:"terms,omitempty"`
	Exclusivity      bool            `json:"exclusivity"`
	PrivacyRule      string          `json:"privacy_rule,omitempty"`
	Status           AgreementStatus `json:"status"`
	ProposerVersion  uint64          `json:"proposer_version"`
	ResponderVersion uint64          `json:"responder_version"`
	ProposedAt       int64           `json:"proposed_at"`
	ConfirmedAt      int64           `json:"confirmed_at,omitempty"`
	ExpiresAt        int64           `json:"expires_at,omitempty"`
	RevokedBy        string          `json:"revoked_by,omitempty"`
	RevokedAt        int64           `json:"revoked_at,omitempty"`
}

// ProposeAgreement creates a new agreement in AcceptedByOne (proposer implicitly accepts v1).
func ProposeAgreement(id, agType, proposerID, responderID string, terms []string, exclusivity bool, privacyRule string, now, expirySec int64) RelationshipAgreement {
	var exp int64
	if expirySec > 0 {
		exp = now + expirySec
	}
	return RelationshipAgreement{
		AgreementID:      id,
		AgreementType:    agType,
		ProposerID:       proposerID,
		ResponderID:      responderID,
		Terms:            terms,
		Exclusivity:      exclusivity,
		PrivacyRule:      privacyRule,
		Status:           AgreementAcceptedByOne,
		ProposerVersion:  1,
		ResponderVersion: 0,
		ProposedAt:       now,
		ExpiresAt:        exp,
	}
}

// AcceptAgreement transitions an agreement to MutuallyConfirmed ONLY if responder matches proposer's version.
func (a *RelationshipAgreement) AcceptAgreement(responderID string, version uint64, now int64) error {
	if a.Status == AgreementRevoked || a.Status == AgreementRejected || a.Status == AgreementExpired || a.Status == AgreementSuperseded {
		return fmt.Errorf("agreement %s is in terminal status %s", a.AgreementID, a.Status)
	}
	if a.ExpiresAt > 0 && now > a.ExpiresAt {
		a.Status = AgreementExpired
		return fmt.Errorf("agreement %s expired", a.AgreementID)
	}
	if responderID != a.ResponderID {
		return fmt.Errorf("only responder %s can accept agreement %s", a.ResponderID, a.AgreementID)
	}
	if version != a.ProposerVersion {
		return fmt.Errorf("version mismatch: expected %d, got %d", a.ProposerVersion, version)
	}
	a.ResponderVersion = version
	a.Status = AgreementMutuallyConfirmed
	a.ConfirmedAt = now
	return nil
}

// RejectAgreement marks a pending/proposed agreement as Rejected.
func (a *RelationshipAgreement) RejectAgreement(actorID string) error {
	if actorID != a.ResponderID && actorID != a.ProposerID {
		return fmt.Errorf("unauthorized actor %s", actorID)
	}
	if a.Status == AgreementMutuallyConfirmed {
		return fmt.Errorf("cannot reject confirmed agreement; revoke instead")
	}
	a.Status = AgreementRejected
	return nil
}

// RevokeAgreement allows unilateral revocation by either party without requiring partner approval.
func (a *RelationshipAgreement) RevokeAgreement(actorID string, now int64) error {
	if actorID != a.ProposerID && actorID != a.ResponderID {
		return fmt.Errorf("unauthorized actor %s", actorID)
	}
	a.Status = AgreementRevoked
	a.RevokedBy = actorID
	a.RevokedAt = now
	return nil
}

// BoundaryVisibility tracks whether a boundary is private, expressed, known, or mutual.
type BoundaryVisibility string

const (
	BoundaryPrivate   BoundaryVisibility = "Private"
	BoundaryExpressed BoundaryVisibility = "Expressed"
	BoundaryKnown     BoundaryVisibility = "Known"
	BoundaryMutual    BoundaryVisibility = "Mutual"
)

// PersonalRelationshipBoundary defines an agent's personal limit toward another agent (or global "*").
type PersonalRelationshipBoundary struct {
	OwnerID      string             `json:"owner_id"`
	TargetID     string             `json:"target_id"` // specific agent ID or "*"
	BoundaryType string             `json:"boundary_type"`
	Severity     float64            `json:"severity"` // [0,1]
	Visibility   BoundaryVisibility `json:"visibility"`
	UpdatedAt    int64              `json:"updated_at"`
}

// CanPerformAction checks if any personal boundary on target blocks the proposed action.
// High attraction or affection NEVER overrides an explicit boundary or refusal.
func CanPerformAction(boundaries []PersonalRelationshipBoundary, targetID, actionType string) (bool, string) {
	for _, b := range boundaries {
		if b.TargetID != targetID && b.TargetID != "*" {
			continue
		}
		if b.Severity < 0.25 {
			continue
		}
		if b.BoundaryType == actionType ||
			(b.BoundaryType == "NoRomanticAdvances" && (actionType == "Flirt" || actionType == "Confess" || actionType == "RomanticAdvance")) ||
			(b.BoundaryType == "NoPhysicalAffection" && (actionType == "Hug" || actionType == "Touch" || actionType == "PhysicalAffection")) ||
			(b.BoundaryType == "PersonalSpace" && actionType == "CloseApproach") {
			return false, fmt.Sprintf("blocked by %s boundary (%s)", b.Visibility, b.BoundaryType)
		}
	}
	return true, ""
}

// RelationshipUncertainty captures ambiguity across 4 facets.
type RelationshipUncertainty struct {
	StatusUncertainty      float64 `json:"status_uncertainty"`
	ReciprocityUncertainty float64 `json:"reciprocity_uncertainty"`
	FutureUncertainty      float64 `json:"future_uncertainty"`
	BoundaryUncertainty    float64 `json:"boundary_uncertainty"`
	Overall                float64 `json:"overall"`
}

// RelationshipDiscrepancy separates simulator-ground-truth gaps from subjective perceived/suspected gaps.
type RelationshipDiscrepancy struct {
	// Simulator-only metrics (never exposed directly to agents for decision making)
	ActualPerceptionGap  float64 `json:"actual_perception_gap"`
	ActualExpectationGap float64 `json:"actual_expectation_gap"`
	PluralisticIgnorance bool    `json:"pluralistic_ignorance"`

	// Agent-accessible subjective indicators
	APerceivedGap float64 `json:"a_perceived_gap"`
	BPerceivedGap float64 `json:"b_perceived_gap"`
	ASuspectsGap  bool    `json:"a_suspects_gap"`
	BSuspectsGap  bool    `json:"b_suspects_gap"`
}

// ComputePairDiscrepancy calculates both simulator-level actual gaps and subjective perceived gaps.
func ComputePairDiscrepancy(pair *RelationshipPair, piThreshold, sigGapThreshold float64) RelationshipDiscrepancy {
	a := pair.DirectionAtoB
	b := pair.DirectionBtoA

	// Actual perception gap between A's and B's primary labels & closeness
	labelMismatch := 0.0
	if a.Belief.PrimaryLabel != b.Belief.PrimaryLabel {
		labelMismatch = 0.5
	}
	closenessGap := math.Abs(a.Dimensions.EmotionalCloseness - b.Dimensions.EmotionalCloseness)
	actualPercGap := Clamp01(labelMismatch + 0.5*closenessGap)

	// Actual expectation gap between A's Expected and B's Expected
	expDiff := (math.Abs(a.Expectations.Expected.Exclusivity-b.Expectations.Expected.Exclusivity) +
		math.Abs(a.Expectations.Expected.Commitment-b.Expectations.Expected.Commitment) +
		math.Abs(a.Expectations.Expected.ContactFrequency-b.Expectations.Expected.ContactFrequency) +
		math.Abs(a.Expectations.Expected.EmotionalSupport-b.Expectations.Expected.EmotionalSupport)) / 4.0

	// Pluralistic Ignorance: both have high closeness/romantic belief internally,
	// yet both underestimate the other's affection below threshold.
	bothCare := a.Dimensions.EmotionalCloseness >= piThreshold && b.Dimensions.EmotionalCloseness >= piThreshold
	bothUnderestimate := a.MetaPerception.BelievedTargetAffection < piThreshold && b.MetaPerception.BelievedTargetAffection < piThreshold
	pi := bothCare && bothUnderestimate

	// Subjective perceived gaps (based only on each agent's own Expectations vs BelievedTargetExpects)
	aPercGap := Clamp01((math.Abs(a.Expectations.Desired.Commitment-a.Expectations.BelievedTargetExpects.Commitment) +
		math.Abs(a.Expectations.Desired.Exclusivity-a.Expectations.BelievedTargetExpects.Exclusivity)) / 2.0)
	bPercGap := Clamp01((math.Abs(b.Expectations.Desired.Commitment-b.Expectations.BelievedTargetExpects.Commitment) +
		math.Abs(b.Expectations.Desired.Exclusivity-b.Expectations.BelievedTargetExpects.Exclusivity)) / 2.0)

	return RelationshipDiscrepancy{
		ActualPerceptionGap:  actualPercGap,
		ActualExpectationGap: Clamp01(expDiff),
		PluralisticIgnorance: pi,
		APerceivedGap:        aPercGap,
		BPerceivedGap:        bPercGap,
		ASuspectsGap:         aPercGap >= sigGapThreshold,
		BSuspectsGap:         bPercGap >= sigGapThreshold,
	}
}

// ThirdPartyRelationshipBelief stores a sparse observer's subjective judgment of (AgentA, AgentB).
type ThirdPartyRelationshipBelief struct {
	ThirdPartyID     string             `json:"third_party_id"`
	PairID           string             `json:"pair_id"`
	BelievedTypes    map[string]float64 `json:"believed_types"`
	Confidence       float64            `json:"confidence"`
	ObservationCount int                `json:"observation_count"`
	LastObservedAt   int64              `json:"last_observed_at"`
}

// SocialDisclosure tracks what an agent selectively discloses to a specific audience (Levels 0..5).
type SocialDisclosure struct {
	AudienceID     string `json:"audience_id"`
	Level          int    `json:"level"` // 0=Secret, 1=Neutral, 2=Acquaintance, 3=Friend, 4=Close, 5=Full
	DisclosedLabel string `json:"disclosed_label"`
	DisclosedAt    int64  `json:"disclosed_at"`
}

// RelationshipEvaluation tracks subjective relationship satisfaction and fairness.
type RelationshipEvaluation struct {
	Satisfaction      float64 `json:"satisfaction"`
	PerceivedFairness float64 `json:"perceived_fairness"`
	InvestmentBalance float64 `json:"investment_balance"`
	NetReward         float64 `json:"net_reward"`
	LastEvaluatedAt   int64   `json:"last_evaluated_at"`
}
