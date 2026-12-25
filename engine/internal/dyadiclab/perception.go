package dyadiclab

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// ObservableActionEvent represents a public, observable outcome from a previous step.
type ObservableActionEvent struct {
	Step     int        `json:"step"`
	ActorID  string     `json:"actor_id"`
	TargetID string     `json:"target_id"`
	Action   ActionType `json:"action"`
	Outcome  string     `json:"outcome"`
}

// Observation is the strict information-isolation boundary for an agent's decision.
// It NEVER contains the target's private psychological state (Traits, Needs,
// RomanticAttraction, SexualAttraction, Intimacy, Trust, Attachment, Commitment,
// ExpectedPositiveResponse, PerceivedRejectionRisk, or private Memory).
type Observation struct {
	Step                  int                       `json:"step"`
	Day                   int                       `json:"day"`
	Slot                  int                       `json:"slot"`
	SelfID                string                    `json:"self_id"`
	SelfAvailability      float64                   `json:"self_availability"`
	SelfStatus            RelationshipStatus        `json:"self_status"`
	SelfInConversation    bool                      `json:"self_in_conversation"`
	PendingInvitationFrom string                    `json:"pending_invitation_from,omitempty"`
	PendingProposalFrom   string                    `json:"pending_proposal_from,omitempty"`
	PendingIntimacyFrom   string                    `json:"pending_intimacy_from,omitempty"`
	SpaceCooldownSteps    int                       `json:"space_cooldown_steps"`
	TargetID              string                    `json:"target_id"`
	TargetAge             int                       `json:"target_age"`
	TargetProfile         ObservableProfile         `json:"target_profile"`
	TargetAvailability    float64                   `json:"target_availability"`
	TargetStatus          RelationshipStatus        `json:"target_status"`
	TargetLastAction      ActionType                `json:"target_last_action,omitempty"`
	ExpressedBoundaries   map[BoundaryScope]BoundaryStatus `json:"expressed_boundaries"`
	RecentObservableEvents []ObservableActionEvent  `json:"recent_observable_events,omitempty"`
}

// Digest returns a deterministic cryptographic digest of the Observation.
func (o Observation) Digest() string {
	raw := fmt.Sprintf(
		"%d|%d|%d|%s|%.4f|%s|%v|%s|%s|%s|%d|%s|%d|%.4f|%.4f|%.4f|%.4f|%.4f|%.4f|%.4f|%s|%s|%v|%v",
		o.Step, o.Day, o.Slot,
		o.SelfID, o.SelfAvailability, o.SelfStatus, o.SelfInConversation,
		o.PendingInvitationFrom, o.PendingProposalFrom, o.PendingIntimacyFrom, o.SpaceCooldownSteps,
		o.TargetID, o.TargetAge,
		o.TargetProfile.Warmth, o.TargetProfile.Expressiveness, o.TargetProfile.Humor,
		o.TargetProfile.Values, o.TargetProfile.PhysicalAppeal, o.TargetProfile.Reliability,
		o.TargetAvailability, o.TargetStatus, o.TargetLastAction,
		o.ExpressedBoundaries, o.RecentObservableEvents,
	)
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:8])
}

// BuildObservation constructs an isolated Observation snapshot for observer about target.
// Notice: target.Psych and target.Memory are NEVER accessed here.
func BuildObservation(
	observer *Agent,
	target *Agent,
	step, day, slot int,
	recentEvents []ObservableActionEvent,
) Observation {
	expressed := make(map[BoundaryScope]BoundaryStatus)
	for scope, rule := range target.Boundaries {
		// Only boundaries that are not default-Allowed (i.e. explicitly communicated/enforced)
		// or explicitly set are exposed as observable boundaries.
		if rule.Status != BoundAllowed {
			expressed[scope] = rule.Status
		}
	}
	evCopy := make([]ObservableActionEvent, len(recentEvents))
	copy(evCopy, recentEvents)

	return Observation{
		Step:                   step,
		Day:                    day,
		Slot:                   slot,
		SelfID:                 observer.ID,
		SelfAvailability:       observer.Availability,
		SelfStatus:             observer.Status,
		SelfInConversation:     observer.InConversation,
		PendingInvitationFrom:  observer.PendingInvitationFrom,
		PendingProposalFrom:    observer.PendingProposalFrom,
		PendingIntimacyFrom:    observer.PendingIntimacyFrom,
		SpaceCooldownSteps:     observer.SpaceCooldownSteps,
		TargetID:               target.ID,
		TargetAge:              target.Age,
		TargetProfile:          target.Profile,
		TargetAvailability:     target.Availability,
		TargetStatus:           target.Status,
		TargetLastAction:       target.LastAction,
		ExpressedBoundaries:    expressed,
		RecentObservableEvents: evCopy,
	}
}

// UpdateBeliefFromObservation updates observer's subjective predictions using ONLY
// observable events and observable profile cues (never target's private state).
func UpdateBeliefFromObservation(observer *Agent, obs Observation) {
	// Slight natural regression toward baseline uncertainty only when no recent interaction occurred,
	// without ever erasing learned rejection risk or boundaries.
	if len(obs.RecentObservableEvents) == 0 {
		return
	}
	for _, ev := range obs.RecentObservableEvents {
		if ev.ActorID == obs.TargetID && ev.TargetID == obs.SelfID {
			switch ev.Action {
			case ActionApproach, ActionStartConversation, ActionContinueConversation, ActionSelfDisclosure:
				if ev.Outcome == "executed" || ev.Outcome == "accepted" {
					observer.Psych.Predictions.ExpectedPositiveResponse = Clamp01(observer.Psych.Predictions.ExpectedPositiveResponse + 0.02)
					observer.Psych.Predictions.PerceivedRejectionRisk = Clamp01(observer.Psych.Predictions.PerceivedRejectionRisk - 0.01)
				}
			case ActionRequestSpace, ActionWithdraw:
				observer.Psych.Predictions.ExpectedPositiveResponse = Clamp01(observer.Psych.Predictions.ExpectedPositiveResponse - 0.04)
				observer.Psych.Predictions.PerceivedRejectionRisk = Clamp01(observer.Psych.Predictions.PerceivedRejectionRisk + 0.05)
			}
		}
	}
	observer.ClampAll()
}
