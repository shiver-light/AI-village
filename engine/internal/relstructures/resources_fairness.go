package relstructures

import (
	"fmt"
	"math"
)

// ResourceAllocation tracks finite daily social time & attention across multiple partners.
type ResourceAllocation struct {
	AgentID             string             `json:"agent_id"`
	AvailableHours      float64            `json:"available_hours"`
	AllocatedHours      map[string]float64 `json:"allocated_hours"`      // targetID -> hours
	PromisedHours       map[string]float64 `json:"promised_hours"`       // targetID -> hours
	SharedHours         map[string]float64 `json:"shared_hours"`         // targetID -> group hours
	ExclusiveHours      map[string]float64 `json:"exclusive_hours"`      // targetID -> 1:1 hours
	RemainingHours      float64            `json:"remaining_hours"`
}

func NewResourceAllocation(agentID string, availableHours float64) *ResourceAllocation {
	if availableHours < 0 {
		availableHours = 0
	}
	return &ResourceAllocation{
		AgentID:        agentID,
		AvailableHours: availableHours,
		AllocatedHours: make(map[string]float64),
		PromisedHours:  make(map[string]float64),
		SharedHours:    make(map[string]float64),
		ExclusiveHours: make(map[string]float64),
		RemainingHours: availableHours,
	}
}

// AllocateTime reserves non-negative hours without allowing negative remaining balance.
func (r *ResourceAllocation) AllocateTime(targetID string, hours float64, exclusive bool) error {
	if hours < 0 {
		return fmt.Errorf("cannot allocate negative hours")
	}
	if hours > r.RemainingHours+1e-9 {
		return fmt.Errorf("insufficient remaining time: requested %.2f, remaining %.2f", hours, r.RemainingHours)
	}
	r.AllocatedHours[targetID] += hours
	if exclusive {
		r.ExclusiveHours[targetID] += hours
	} else {
		r.SharedHours[targetID] += hours
	}
	r.RemainingHours = math.Max(0, r.RemainingHours-hours)
	return nil
}

func (r *ResourceAllocation) ReleaseTime(targetID string, hours float64) {
	if hours <= 0 {
		return
	}
	cur := r.AllocatedHours[targetID]
	rel := math.Min(cur, hours)
	r.AllocatedHours[targetID] = cur - rel
	r.RemainingHours = math.Min(r.AvailableHours, r.RemainingHours+rel)
}

type SymmetryAndFairness struct {
	AgentID                string  `json:"agent_id"`
	TargetID               string  `json:"target_id"`
	SymmetryGap            float64 `json:"symmetry_gap"`
	DoubleStandardDetected bool    `json:"double_standard_detected"`
	ExpectedHours          float64 `json:"expected_hours"`
	ReceivedHours          float64 `json:"received_hours"`
	PerceivedFairness      float64 `json:"perceived_fairness"`
	PerceivedNeglect       float64 `json:"perceived_neglect"`
}

func EvaluateSymmetryAndFairness(
	prof RelationshipStructureProfile,
	targetID string,
	expectedHours, receivedHours float64,
) SymmetryAndFairness {
	symGap := math.Abs(prof.SelfRomanticFreedom - prof.PartnerRomanticFreedomAccept)
	doubleStd := (prof.SelfRomanticFreedom - prof.PartnerRomanticFreedomAccept) >= 0.25
	ratio := 1.0
	if expectedHours > 0 {
		ratio = Clamp01(receivedHours / expectedHours)
	}
	fairness := Clamp01(ratio*(1.0-0.25*prof.FairnessSensitivity) + 0.25*(1.0-symGap))
	neglect := Clamp01((1.0 - ratio) * (0.5 + 0.5*prof.ComparisonSensitivity))
	return SymmetryAndFairness{
		AgentID:                prof.AgentID,
		TargetID:               targetID,
		SymmetryGap:            symGap,
		DoubleStandardDetected: doubleStd,
		ExpectedHours:          expectedHours,
		ReceivedHours:          receivedHours,
		PerceivedFairness:      fairness,
		PerceivedNeglect:       neglect,
	}
}

type AssessmentStatus string

const (
	AssessNoApplicable       AssessmentStatus = "NoApplicableAgreement"
	AssessWithinConfirmed    AssessmentStatus = "WithinConfirmedAgreement"
	AssessAmbiguous          AssessmentStatus = "AgreementAmbiguous"
	AssessRequiresClarif     AssessmentStatus = "RequiresClarification"
	AssessPotentialConflict  AssessmentStatus = "PotentialConflict"
	AssessOutsideConfirmed   AssessmentStatus = "OutsideConfirmedTerms"
)

// AgreementAssessment records objective facts at event time without retroactive alteration.
// Prepares factual ground for Phase 3.5D without classifying events as betrayal prematurely.
type AgreementAssessment struct {
	AssessmentID         string           `json:"assessment_id"`
	EventID              string           `json:"event_id"`
	ActorID              string           `json:"actor_id"`
	TargetID             string           `json:"target_id"`
	ActionType           string           `json:"action_type"`
	RelevantAgreementIDs []string         `json:"relevant_agreement_ids,omitempty"`
	AgreementVersion     uint64           `json:"agreement_version"`
	OccurredAt           int64            `json:"occurred_at"`
	Status               AssessmentStatus `json:"status"`
}

func AssessEventAgainstAgreements(
	assessmentID, eventID, actorID, targetID, actionType string,
	activeAgreements []*NetworkAgreement,
	now int64,
) AgreementAssessment {
	out := AgreementAssessment{
		AssessmentID: assessmentID,
		EventID:      eventID,
		ActorID:      actorID,
		TargetID:     targetID,
		ActionType:   actionType,
		OccurredAt:   now,
		Status:       AssessNoApplicable,
	}
	for _, ag := range activeAgreements {
		if ag.Status != AgActive {
			continue
		}
		out.RelevantAgreementIDs = append(out.RelevantAgreementIDs, ag.AgreementID)
		out.AgreementVersion = ag.Version
		for _, term := range ag.Terms {
			if term.Status != RuleActive {
				continue
			}
			for _, restr := range term.RestrictedActions {
				if restr == actionType {
					out.Status = AssessOutsideConfirmed
					return out
				}
			}
			for _, allow := range term.AllowedActions {
				if allow == actionType {
					out.Status = AssessWithinConfirmed
				}
			}
		}
	}
	if len(out.RelevantAgreementIDs) > 0 && out.Status == AssessNoApplicable {
		out.Status = AssessWithinConfirmed
	}
	return out
}
