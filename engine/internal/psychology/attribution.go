package psychology

import (
	"between-mountains/engine/internal/personality"
)

type Attribution struct {
	ID           string   `json:"id"`
	EventID      string   `json:"event_id"`
	AgentID      string   `json:"agent_id"`
	Internal     float64  `json:"internal"`     // [0, 1] 1=self, 0=external
	Stable       float64  `json:"stable"`       // [0, 1] 1=long-term, 0=temporary
	Controllable float64  `json:"controllable"` // [0, 1]
	Global       float64  `json:"global"`       // [0, 1] 1=whole self, 0=specific behavior
	Confidence   float64  `json:"confidence"`
	CauseType    string   `json:"cause_type"` // Ability, Effort, Strategy, Luck, Environment, OtherPerson, SocialSituation, TemporaryCondition, Unknown
	EvidenceIDs  []string `json:"evidence_ids,omitempty"`
}

// AttributeEvent infers causal dimensions from perceived event, hypotheses, appraisal,
// self-concept, mood, and personality without forcing all low-self-esteem agents into internal negative bias.
func AttributeEvent(
	pe PerceivedEvent,
	hyps []Interpretation,
	app AppraisalResult,
	sc *SelfConcept,
	traits personality.Traits,
	mood MoodState,
	allowUnknown bool,
) Attribution {
	attr := Attribution{
		ID:           "attr_" + pe.EventID + "_" + pe.AgentID,
		EventID:      pe.EventID,
		AgentID:      pe.AgentID,
		Internal:     Clamp01(app.SelfResponsibility),
		Stable:       0.40,
		Controllable: Clamp01(app.Controllability),
		Global:       0.30,
		Confidence:   app.Confidence,
		CauseType:    "Unknown",
		EvidenceIDs:  pe.EvidenceIDs,
	}

	topCause := "unknown"
	topConf := 0.0
	for _, h := range hyps {
		if h.Confidence > topConf {
			topConf = h.Confidence
			topCause = h.CauseHint
		}
	}

	isSuccess := app.GoalCompatibility > 0.2
	isFailure := app.GoalCompatibility < -0.2

	if isSuccess {
		if topCause == "env" {
			attr.Internal = 0.25
			attr.Stable = 0.25
			attr.Controllable = 0.20
			attr.CauseType = "Luck"
		} else if traits.SelfEsteem > 0.72 && traits.Honesty < 0.65 && app.PublicExposure > 0.4 {
			attr.Internal = 0.85
			attr.Stable = 0.75
			attr.Global = 0.70
			attr.CauseType = "Ability"
		} else {
			attr.Internal = Clamp01(0.60 + 0.25*sc.Core.SelfEfficacy)
			attr.Stable = 0.55
			attr.Controllable = Clamp01(0.65 + 0.20*sc.Core.PerceivedControl)
			attr.Global = 0.30
			attr.CauseType = "Effort"
		}
		return attr
	}

	if isFailure {
		switch topCause {
		case "self_mistake":
			attr.Internal = 0.82
			if pe.ExplanationKind == "effort" {
				attr.Stable = 0.25
				attr.Controllable = 0.80
				attr.Global = 0.22
				attr.CauseType = "Effort"
			} else if pe.ExplanationKind == "strategy" {
				attr.Stable = 0.30
				attr.Controllable = 0.75
				attr.Global = 0.25
				attr.CauseType = "Strategy"
			} else if sc.Core.SelfEfficacy < 0.38 && mood.Valence < -0.25 {
				attr.Stable = 0.72
				attr.Controllable = 0.30
				attr.Global = Clamp01(0.55 + 0.25*sc.Core.ShameSensitivity)
				attr.CauseType = "Ability"
			} else {
				attr.Stable = 0.35
				attr.Controllable = Clamp01(0.60 + 0.20*sc.Core.PerceivedControl)
				attr.Global = Clamp01(0.25 + 0.30*sc.Core.ShameSensitivity)
				attr.CauseType = "Effort"
			}
		case "other_mistake", "dislike":
			attr.Internal = 0.18
			attr.Stable = 0.45
			attr.Controllable = 0.25
			attr.Global = 0.25
			attr.CauseType = "OtherPerson"
		case "busy":
			attr.Internal = 0.15
			attr.Stable = 0.20
			attr.Controllable = 0.20
			attr.Global = 0.15
			attr.CauseType = "TemporaryCondition"
		case "env":
			attr.Internal = 0.12
			attr.Stable = 0.25
			attr.Controllable = 0.15
			attr.Global = 0.15
			attr.CauseType = "Environment"
		default:
			if allowUnknown && !pe.HasExplanation {
				attr.Internal = Clamp01(0.35 + 0.25*sc.Core.ShameSensitivity)
				attr.Stable = 0.35
				attr.Global = Clamp01(0.25 + 0.20*sc.Core.ShameSensitivity)
				attr.CauseType = "Unknown"
				attr.Confidence = 0.35
			} else {
				attr.CauseType = "SocialSituation"
			}
		}
	}

	return attr
}
