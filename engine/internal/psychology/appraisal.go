package psychology

import (
	"fmt"
	"math"

	"between-mountains/engine/internal/personality"
)

type PerceivedEvent struct {
	EventID          string   `json:"event_id"`
	EventType        string   `json:"event_type"`
	AgentID          string   `json:"agent_id"`
	OtherAgentID     string   `json:"other_agent_id,omitempty"`
	WitnessCount     int      `json:"witness_count"`
	ImportantWitness bool     `json:"important_witness"`
	IsPublic         bool     `json:"is_public"`
	HasExplanation   bool     `json:"has_explanation"`
	ExplanationKind  string   `json:"explanation_kind,omitempty"` // "busy", "unwell", "self_mistake", "other_mistake", "unfair", "random"
	Repairability    float64  `json:"repairability"`              // [0,1], -1 if unspecified
	ExpectedOutcome  float64  `json:"expected_outcome"`           // [0,1] pre-action expectation
	ActualOutcome    float64  `json:"actual_outcome"`             // [0,1] perceived outcome
	Importance       float64  `json:"importance"`                 // [0,1]
	RelAffection     float64  `json:"rel_affection"`              // [-1,1] normalized
	RelTrust         float64  `json:"rel_trust"`                  // [-1,1] normalized
	RelImportance    float64  `json:"rel_importance"`             // [0,1]
	RelRivalry       float64  `json:"rel_rivalry"`                // [0,1]
	Summary          string   `json:"summary"`
	EvidenceIDs      []string `json:"evidence_ids,omitempty"`
	WorldTime        int64    `json:"world_time"`
}

type Interpretation struct {
	ID          string   `json:"id"`
	EventID     string   `json:"event_id"`
	AgentID     string   `json:"agent_id"`
	Hypothesis  string   `json:"hypothesis"`
	CauseHint   string   `json:"cause_hint"` // "busy", "dislike", "self_mistake", "other_mistake", "env", "unknown"
	Confidence  float64  `json:"confidence"`
	EvidenceIDs []string `json:"evidence_ids,omitempty"`
	CreatedAt   int64    `json:"created_at"`
}

// AppraisalResult holds the 20 cognitive appraisal dimensions.
// Pleasantness, GoalCompatibility, SocialEvaluation are in [-1, 1]; all others in [0, 1].
type AppraisalResult struct {
	ID                  string   `json:"id"`
	EventID             string   `json:"event_id"`
	AgentID             string   `json:"agent_id"`
	Novelty             float64  `json:"novelty"`
	Relevance           float64  `json:"relevance"`
	Pleasantness        float64  `json:"pleasantness"`          // [-1, 1]
	Attention           float64  `json:"attention"`
	GoalCompatibility   float64  `json:"goal_compatibility"`    // [-1, 1]
	ExpectedBenefit     float64  `json:"expected_benefit"`
	ExpectedLoss        float64  `json:"expected_loss"`
	Urgency             float64  `json:"urgency"`
	Controllability     float64  `json:"controllability"`
	CopingAbility       float64  `json:"coping_ability"`
	Repairability       float64  `json:"repairability"`
	Predictability      float64  `json:"predictability"`
	SelfResponsibility  float64  `json:"self_responsibility"`
	OtherResponsibility float64  `json:"other_responsibility"`
	Intentionality      float64  `json:"intentionality"`
	Stability           float64  `json:"stability"`
	MoralConflict       float64  `json:"moral_conflict"`
	IdentityConflict    float64  `json:"identity_conflict"`
	PublicExposure      float64  `json:"public_exposure"`
	SocialEvaluation    float64  `json:"social_evaluation"`     // [-1, 1]
	Confidence          float64  `json:"confidence"`
	ActivatedDimensions []string `json:"activated_dimensions"`
	Importance          float64  `json:"importance"`
	EvidenceIDs         []string `json:"evidence_ids,omitempty"`
	UpdatedAt           int64    `json:"updated_at"`
	Version             int      `json:"version"`
}

func InterpretEvent(pe PerceivedEvent, sc *SelfConcept, traits personality.Traits, mood MoodState) []Interpretation {
	var hyps []Interpretation
	if pe.HasExplanation {
		switch pe.ExplanationKind {
		case "busy", "unwell":
			hyps = append(hyps,
				Interpretation{ID: pe.EventID + "_h1", EventID: pe.EventID, AgentID: pe.AgentID, Hypothesis: "对方因自身忙碌或身体原因无法参与", CauseHint: "busy", Confidence: 0.80, EvidenceIDs: pe.EvidenceIDs, CreatedAt: pe.WorldTime},
				Interpretation{ID: pe.EventID + "_h2", EventID: pe.EventID, AgentID: pe.AgentID, Hypothesis: "仍有少量不确定因素", CauseHint: "unknown", Confidence: 0.20, EvidenceIDs: pe.EvidenceIDs, CreatedAt: pe.WorldTime},
			)
			return hyps
		case "self_mistake":
			hyps = append(hyps,
				Interpretation{ID: pe.EventID + "_h1", EventID: pe.EventID, AgentID: pe.AgentID, Hypothesis: "主要是自身准备或操作失误所致", CauseHint: "self_mistake", Confidence: 0.78, EvidenceIDs: pe.EvidenceIDs, CreatedAt: pe.WorldTime},
				Interpretation{ID: pe.EventID + "_h2", EventID: pe.EventID, AgentID: pe.AgentID, Hypothesis: "外部条件也有部分影响", CauseHint: "env", Confidence: 0.22, EvidenceIDs: pe.EvidenceIDs, CreatedAt: pe.WorldTime},
			)
			return hyps
		case "other_mistake":
			hyps = append(hyps,
				Interpretation{ID: pe.EventID + "_h1", EventID: pe.EventID, AgentID: pe.AgentID, Hypothesis: "主要是对方未能履行职责或配合", CauseHint: "other_mistake", Confidence: 0.80, EvidenceIDs: pe.EvidenceIDs, CreatedAt: pe.WorldTime},
				Interpretation{ID: pe.EventID + "_h2", EventID: pe.EventID, AgentID: pe.AgentID, Hypothesis: "或许存在尚未了解的隐情", CauseHint: "unknown", Confidence: 0.20, EvidenceIDs: pe.EvidenceIDs, CreatedAt: pe.WorldTime},
			)
			return hyps
		case "env", "random":
			hyps = append(hyps,
				Interpretation{ID: pe.EventID + "_h1", EventID: pe.EventID, AgentID: pe.AgentID, Hypothesis: "受外部环境或偶然因素影响", CauseHint: "env", Confidence: 0.78, EvidenceIDs: pe.EvidenceIDs, CreatedAt: pe.WorldTime},
				Interpretation{ID: pe.EventID + "_h2", EventID: pe.EventID, AgentID: pe.AgentID, Hypothesis: "原因尚不完全明确", CauseHint: "unknown", Confidence: 0.22, EvidenceIDs: pe.EvidenceIDs, CreatedAt: pe.WorldTime},
			)
			return hyps
		}
	}

	// Ambiguous event without explicit explanation: personality, mood, and relationship shape hypotheses
	negBias := Clamp01(0.30 + 0.35*sc.Core.RejectionSensitivity - 0.25*mood.Valence - 0.20*pe.RelTrust)
	if pe.EventType == "InvitationRejected" || pe.EventType == "HelpRefused" || pe.EventType == "SocialExclusion" {
		wBusy := math.Max(0.15, 0.55-negBias*0.40)
		wDislike := math.Max(0.10, negBias*0.75)
		wUnknown := 0.25
		sum := wBusy + wDislike + wUnknown
		hyps = append(hyps,
			Interpretation{ID: pe.EventID + "_h1", EventID: pe.EventID, AgentID: pe.AgentID, Hypothesis: "对方可能只是时间不便或正忙", CauseHint: "busy", Confidence: wBusy / sum, CreatedAt: pe.WorldTime},
			Interpretation{ID: pe.EventID + "_h2", EventID: pe.EventID, AgentID: pe.AgentID, Hypothesis: "对方可能对自己有所不满或疏远", CauseHint: "dislike", Confidence: wDislike / sum, CreatedAt: pe.WorldTime},
			Interpretation{ID: pe.EventID + "_h3", EventID: pe.EventID, AgentID: pe.AgentID, Hypothesis: "尚不清楚具体原因", CauseHint: "unknown", Confidence: wUnknown / sum, CreatedAt: pe.WorldTime},
		)
		return hyps
	}

	// Default interpretation
	hyps = append(hyps,
		Interpretation{ID: pe.EventID + "_h1", EventID: pe.EventID, AgentID: pe.AgentID, Hypothesis: fmt.Sprintf("感知到事件：%s", pe.EventType), CauseHint: "unknown", Confidence: 0.75 + 0.15*traits.Openness, CreatedAt: pe.WorldTime},
	)
	return hyps
}

func AppraiseEvent(pe PerceivedEvent, hyps []Interpretation, sc *SelfConcept, traits personality.Traits, mood MoodState, version int) AppraisalResult {
	res := AppraisalResult{
		ID:                  fmt.Sprintf("app_%s_%s_v%d", pe.EventID, pe.AgentID, version),
		EventID:             pe.EventID,
		AgentID:             pe.AgentID,
		Novelty:             0.35,
		Relevance:           Clamp01(0.30 + 0.55*pe.Importance + 0.15*pe.RelImportance),
		Attention:           Clamp01(0.35 + 0.50*pe.Importance),
		Controllability:     Clamp01(sc.Core.PerceivedControl),
		CopingAbility:       Clamp01(0.40 + 0.35*sc.Core.SelfEfficacy + 0.15*mood.Dominance),
		Repairability:       0.55,
		Predictability:      0.50,
		Confidence:          0.65,
		Importance:          pe.Importance,
		EvidenceIDs:         pe.EvidenceIDs,
		UpdatedAt:           pe.WorldTime,
		Version:             version,
		ActivatedDimensions: activatedDimsForEvent(pe.EventType),
	}
	if pe.Repairability >= 0 && pe.Repairability <= 1 {
		res.Repairability = pe.Repairability
	}
	if pe.IsPublic || pe.WitnessCount > 0 {
		baseExp := 0.30 + math.Min(0.50, float64(pe.WitnessCount)*0.15)
		if pe.ImportantWitness {
			baseExp += 0.25
		}
		res.PublicExposure = Clamp01(baseExp * (0.6 + 0.5*sc.Core.EvaluationAnxiety))
	}
	if !pe.HasExplanation {
		res.Confidence = 0.45
	}

	topCause := "unknown"
	if len(hyps) > 0 {
		best := hyps[0]
		for _, h := range hyps[1:] {
			if h.Confidence > best.Confidence {
				best = h
			}
		}
		topCause = best.CauseHint
	}

	switch pe.EventType {
	case "WorkSucceeded", "TaskCompleted", "PersonalGoalAchieved", "CooperationSucceeded":
		res.Pleasantness = ClampSigned1(0.60 + 0.25*pe.Importance + 0.15*mood.Valence)
		res.GoalCompatibility = ClampSigned1(0.75)
		res.ExpectedBenefit = Clamp01(0.65 + 0.25*pe.Importance)
		res.SelfResponsibility = 0.70
		res.SocialEvaluation = ClampSigned1(0.45 * res.PublicExposure)
		if topCause == "env" {
			res.SelfResponsibility = 0.25
		}
	case "WorkFailed", "TaskAbandoned", "PersonalGoalFailed", "CooperationFailed", "PublicMistake":
		res.Pleasantness = ClampSigned1(-0.55 - 0.30*pe.Importance)
		res.GoalCompatibility = ClampSigned1(-0.70)
		res.ExpectedLoss = Clamp01(0.50 + 0.35*pe.Importance)
		res.Urgency = 0.65
		res.SocialEvaluation = ClampSigned1(-0.65 * res.PublicExposure)
		if pe.EventType == "PublicMistake" {
			res.IdentityConflict = Clamp01(0.55 + 0.30*res.PublicExposure)
			res.Novelty = 0.65
		} else {
			res.IdentityConflict = Clamp01(0.35 + 0.25*pe.Importance)
		}
		switch topCause {
		case "self_mistake":
			res.SelfResponsibility = 0.80
			res.OtherResponsibility = 0.10
		case "other_mistake":
			res.SelfResponsibility = 0.15
			res.OtherResponsibility = 0.80
		case "env":
			res.SelfResponsibility = 0.15
			res.OtherResponsibility = 0.10
			res.Controllability = 0.22
		default:
			res.SelfResponsibility = 0.45 + 0.20*sc.Core.ShameSensitivity
			res.OtherResponsibility = 0.25
		}
	case "InvitationRejected", "HelpRefused", "SocialExclusion":
		res.Pleasantness = ClampSigned1(-0.40 - 0.30*pe.RelImportance)
		res.GoalCompatibility = ClampSigned1(-0.55)
		res.ExpectedLoss = Clamp01(0.35 + 0.40*pe.RelImportance)
		res.SocialEvaluation = ClampSigned1(-0.45 - 0.35*sc.Core.RejectionSensitivity)
		if topCause == "busy" {
			res.Pleasantness = ClampSigned1(-0.15)
			res.OtherResponsibility = 0.20
			res.Intentionality = 0.15
			res.SocialEvaluation = ClampSigned1(-0.10)
			res.IdentityConflict = 0.12
		} else if topCause == "dislike" {
			res.OtherResponsibility = 0.65
			res.Intentionality = 0.70
			res.IdentityConflict = Clamp01(0.40 + 0.35*sc.Core.RejectionSensitivity)
		} else {
			res.SelfResponsibility = 0.30
			res.OtherResponsibility = 0.35
			res.Intentionality = 0.30
		}
	case "ComplimentReceived", "InvitationAccepted", "ApologyAccepted", "HelpReceived", "PromiseFulfilled":
		res.Pleasantness = ClampSigned1(0.55 + 0.30*pe.Importance)
		res.GoalCompatibility = ClampSigned1(0.65)
		res.ExpectedBenefit = Clamp01(0.55 + 0.30*pe.RelImportance)
		res.SocialEvaluation = ClampSigned1(0.55)
		res.OtherResponsibility = 0.75
		res.Intentionality = 0.75
	case "CriticismReceived", "Argument", "PromiseBroken", "ApologyRejected":
		res.Pleasantness = ClampSigned1(-0.65 - 0.25*pe.Importance)
		res.GoalCompatibility = ClampSigned1(-0.70)
		res.ExpectedLoss = Clamp01(0.55 + 0.30*pe.RelImportance)
		res.Urgency = 0.60
		res.OtherResponsibility = 0.70
		res.Intentionality = 0.65
		res.MoralConflict = Clamp01(0.35 + 0.40*sc.Core.MoralSensitivity)
		res.IdentityConflict = Clamp01(0.45 + 0.35*res.PublicExposure)
		res.SocialEvaluation = ClampSigned1(-0.60)
	case "CompetitorFailed":
		// Triggers potential Schadenfreude + Empathy + Meta-emotion conflict
		res.Pleasantness = ClampSigned1(0.25*pe.RelRivalry - 0.20*traits.Empathy)
		res.GoalCompatibility = ClampSigned1(0.35 * pe.RelRivalry)
		res.OtherResponsibility = 0.60
		res.MoralConflict = Clamp01(0.30 + 0.45*sc.Core.MoralSensitivity)
	default:
		res.Pleasantness = ClampSigned1(0.15)
		res.GoalCompatibility = ClampSigned1(0.15)
	}

	return res
}

func activatedDimsForEvent(evType string) []string {
	switch evType {
	case "WorkSucceeded", "WorkFailed", "TaskCompleted", "TaskAbandoned", "PublicMistake":
		return []string{"WorkCompetence", "Responsibility", "SelfDiscipline", "Resilience"}
	case "InvitationRejected", "InvitationAccepted", "SocialExclusion", "Greeting", "ConversationCompleted", "ComplimentReceived":
		return []string{"SocialCompetence", "Popularity", "Attractiveness", "Respectability"}
	case "HelpOffered", "HelpReceived", "HelpRefused", "PromiseFulfilled", "PromiseBroken", "ApologyReceived", "ApologyAccepted", "ApologyRejected":
		return []string{"Kindness", "Honesty", "Responsibility", "Fairness"}
	case "Argument", "CriticismReceived":
		return []string{"Respectability", "SelfDiscipline", "Courage", "Fairness"}
	default:
		return []string{"SocialCompetence", "Resilience"}
	}
}
