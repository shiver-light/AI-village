package psychology

import (
	"math"

	"between-mountains/engine/internal/personality"
)

// 16 self-evaluation dimensions grouped into 4 categories.
var DimensionIDs = []string{
	// Ability
	"Intelligence", "WorkCompetence", "SocialCompetence", "Creativity",
	// Moral
	"Kindness", "Honesty", "Responsibility", "Fairness",
	// Personality
	"Courage", "Independence", "SelfDiscipline", "Resilience",
	// Social
	"Popularity", "Influence", "Respectability", "Attractiveness",
}

var DimensionLabelsCN = map[string]string{
	"Intelligence":     "聪慧",
	"WorkCompetence":   "工作能力",
	"SocialCompetence": "社交能力",
	"Creativity":       "创造力",
	"Kindness":         "善良",
	"Honesty":          "诚实",
	"Responsibility":   "责任感",
	"Fairness":         "公平",
	"Courage":          "勇气",
	"Independence":     "独立性",
	"SelfDiscipline":   "自律",
	"Resilience":       "韧性",
	"Popularity":       "受欢迎度",
	"Influence":        "影响力",
	"Respectability":   "受尊重度",
	"Attractiveness":   "吸引力",
}

type SelfDimension struct {
	ID           string  `json:"id"`
	Actual       float64 `json:"actual"`
	Ideal        float64 `json:"ideal"`
	Ought        float64 `json:"ought"`
	Presented    float64 `json:"presented"`
	Importance   float64 `json:"importance"`
	Certainty    float64 `json:"certainty"`
	LearningRate float64 `json:"learning_rate"`
	UpdatedAt    int64   `json:"updated_at"`

	DailyChange   float64 `json:"daily_change"`
	LastChangeDay int     `json:"last_change_day"`
	LastReason    string  `json:"last_reason,omitempty"`
}

// ReflectedEvaluation stores what Agent thinks Observer thinks of Agent on DimensionID.
// Known=false means explicit Unknown/missing state (never defaulted to negative).
type ReflectedEvaluation struct {
	ObserverID  string   `json:"observer_id"`
	DimensionID string   `json:"dimension_id"`
	Value       float64  `json:"value"`
	Confidence  float64  `json:"confidence"`
	Known       bool     `json:"known"`
	EvidenceIDs []string `json:"evidence_ids,omitempty"`
	UpdatedAt   int64    `json:"updated_at"`
}

// ObjectiveMetrics tracks observable world performance proxies (world-engine owned).
// Moral/value dimensions with no absolute ground truth remain unset (Known=false).
type ObjectiveMetrics struct {
	WorkCompletionRate  float64 `json:"work_completion_rate"`
	WorkSamples         int     `json:"work_samples"`
	PromiseFulfillRate  float64 `json:"promise_fulfill_rate"`
	PromiseSamples      int     `json:"promise_samples"`
	HelpGivenCount      int     `json:"help_given_count"`
	SocialAcceptRate    float64 `json:"social_accept_rate"`
	SocialSamples       int     `json:"social_samples"`
}

// CoreSelfParams holds the 11 dynamic self-parameters + 3 emotional awareness fields.
// SelfEsteem is initialized from personality.Traits.SelfEsteem (single source of truth).
type CoreSelfParams struct {
	SelfEsteem           float64 `json:"self_esteem"`
	SelfAcceptance       float64 `json:"self_acceptance"`
	SelfClarity          float64 `json:"self_clarity"`
	SelfCompassion       float64 `json:"self_compassion"`
	SelfEfficacy         float64 `json:"self_efficacy"`
	ApprovalDependence   float64 `json:"approval_dependence"`
	RejectionSensitivity float64 `json:"rejection_sensitivity"`
	EvaluationAnxiety    float64 `json:"evaluation_anxiety"`
	ShameSensitivity     float64 `json:"shame_sensitivity"`
	MoralSensitivity     float64 `json:"moral_sensitivity"`
	PerceivedControl     float64 `json:"perceived_control"`

	EmotionalAwareness  float64 `json:"emotional_awareness"`
	EmotionalAcceptance float64 `json:"emotional_acceptance"`
	EmotionalClarity    float64 `json:"emotional_clarity"`
}

type SelfConcept struct {
	Dimensions map[string]*SelfDimension       `json:"dimensions"`
	Reflected  map[string]*ReflectedEvaluation `json:"reflected"` // key: observerID|dimensionID
	Core       CoreSelfParams                  `json:"core"`
	Objective  ObjectiveMetrics                `json:"objective"`
}

func Clamp01(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0.5
	}
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func ClampSigned1(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	if v < -1 {
		return -1
	}
	if v > 1 {
		return 1
	}
	return v
}

func NewSelfConcept(t personality.Traits, defaultLR float64) *SelfConcept {
	if defaultLR <= 0 {
		defaultLR = 0.03
	}
	core := CoreSelfParams{
		SelfEsteem:           Clamp01(t.SelfEsteem),
		SelfAcceptance:       Clamp01(0.55 + 0.20*t.Agreeableness - 0.25*t.Neuroticism),
		SelfClarity:          Clamp01(0.45 + 0.25*t.Conscientiousness + 0.15*t.Independence - 0.15*t.Neuroticism),
		SelfCompassion:       Clamp01(0.45 + 0.30*t.Empathy - 0.20*t.Neuroticism),
		SelfEfficacy:         Clamp01(0.45 + 0.25*t.SelfEsteem + 0.20*t.Conscientiousness),
		ApprovalDependence:   Clamp01(0.35 + 0.35*(1.0-t.Independence) + 0.20*t.Extraversion),
		RejectionSensitivity: Clamp01(0.25 + 0.45*t.Neuroticism + 0.15*(1.0-t.SelfEsteem)),
		EvaluationAnxiety:    Clamp01(0.25 + 0.45*t.Neuroticism + 0.20*(1.0-t.Independence)),
		ShameSensitivity:     Clamp01(0.25 + 0.40*t.Neuroticism + 0.20*t.Conscientiousness),
		MoralSensitivity:     Clamp01(0.40 + 0.30*t.Honesty + 0.25*t.Empathy),
		PerceivedControl:     Clamp01(0.45 + 0.25*t.Independence + 0.20*t.Conscientiousness - 0.20*t.Neuroticism),
		EmotionalAwareness:   Clamp01(0.40 + 0.30*t.Openness + 0.25*t.Empathy),
		EmotionalAcceptance:  Clamp01(0.45 + 0.25*t.Agreeableness - 0.25*t.Neuroticism),
		EmotionalClarity:     Clamp01(0.45 + 0.25*t.Openness - 0.20*t.Neuroticism),
	}

	dims := make(map[string]*SelfDimension, len(DimensionIDs))
	for _, id := range DimensionIDs {
		actual, ideal, ought, presented, imp := initDimensionValues(id, t)
		dims[id] = &SelfDimension{
			ID:           id,
			Actual:       Clamp01(actual),
			Ideal:        Clamp01(ideal),
			Ought:        Clamp01(ought),
			Presented:    Clamp01(presented),
			Importance:   Clamp01(imp),
			Certainty:    Clamp01(0.45 + 0.25*t.SelfEsteem + 0.15*t.Conscientiousness),
			LearningRate: defaultLR,
		}
	}

	return &SelfConcept{
		Dimensions: dims,
		Reflected:  make(map[string]*ReflectedEvaluation),
		Core:       core,
	}
}

func initDimensionValues(id string, t personality.Traits) (actual, ideal, ought, presented, imp float64) {
	se := t.SelfEsteem
	switch id {
	case "Intelligence":
		actual = 0.45 + 0.25*t.Curiosity + 0.15*se
		ideal = 0.65 + 0.25*t.Curiosity
		ought = 0.55 + 0.15*t.Conscientiousness
		presented = Clamp01(actual + 0.10*(1.0-t.Honesty) + 0.08*t.Ambition)
		imp = 0.45 + 0.35*t.Curiosity
	case "WorkCompetence":
		actual = 0.40 + 0.30*t.Conscientiousness + 0.20*se
		ideal = 0.65 + 0.25*t.Ambition
		ought = 0.60 + 0.30*t.Conscientiousness
		presented = Clamp01(actual + 0.12*t.Ambition)
		imp = 0.50 + 0.35*t.Conscientiousness + 0.15*t.Ambition
	case "SocialCompetence":
		actual = 0.30 + 0.45*t.Extraversion + 0.15*se
		ideal = 0.55 + 0.35*t.Extraversion
		ought = 0.45 + 0.25*t.Agreeableness
		presented = Clamp01(actual + 0.12*(1.0-t.Independence))
		imp = 0.30 + 0.50*t.Extraversion
	case "Creativity":
		actual = 0.35 + 0.45*t.Openness + 0.10*t.Curiosity
		ideal = 0.55 + 0.35*t.Openness
		ought = 0.40 + 0.20*t.Openness
		presented = Clamp01(actual + 0.08*t.Openness)
		imp = 0.30 + 0.55*t.Openness
	case "Kindness":
		actual = 0.40 + 0.35*t.Agreeableness + 0.20*t.Empathy
		ideal = 0.65 + 0.25*t.Empathy
		ought = 0.65 + 0.25*t.Agreeableness
		presented = Clamp01(actual + 0.10*(1.0-t.Honesty))
		imp = 0.45 + 0.40*t.Empathy
	case "Honesty":
		actual = 0.35 + 0.50*t.Honesty
		ideal = 0.60 + 0.30*t.Honesty
		ought = 0.65 + 0.30*t.Honesty
		presented = Clamp01(0.75 + 0.15*t.Honesty)
		imp = 0.40 + 0.45*t.Honesty
	case "Responsibility":
		actual = 0.35 + 0.50*t.Conscientiousness
		ideal = 0.60 + 0.30*t.Conscientiousness
		ought = 0.65 + 0.30*t.Conscientiousness
		presented = Clamp01(actual + 0.10)
		imp = 0.45 + 0.45*t.Conscientiousness
	case "Fairness":
		actual = 0.40 + 0.30*t.Agreeableness + 0.25*t.Honesty
		ideal = 0.65 + 0.25*t.Honesty
		ought = 0.65 + 0.25*t.Agreeableness
		presented = Clamp01(actual + 0.08)
		imp = 0.40 + 0.35*t.Honesty
	case "Courage":
		actual = 0.35 + 0.30*se + 0.25*(1.0-t.Neuroticism)
		ideal = 0.65 + 0.20*t.Ambition
		ought = 0.55 + 0.20*t.Conscientiousness
		presented = Clamp01(actual + 0.15*(1.0-t.Independence))
		imp = 0.40 + 0.25*t.Ambition
	case "Independence":
		actual = 0.30 + 0.55*t.Independence
		ideal = 0.50 + 0.40*t.Independence
		ought = 0.45 + 0.35*t.Independence
		presented = Clamp01(actual + 0.10*t.SelfEsteem)
		imp = 0.35 + 0.50*t.Independence
	case "SelfDiscipline":
		actual = 0.35 + 0.50*t.Conscientiousness
		ideal = 0.60 + 0.30*t.Conscientiousness
		ought = 0.60 + 0.30*t.Conscientiousness
		presented = Clamp01(actual + 0.08)
		imp = 0.40 + 0.40*t.Conscientiousness
	case "Resilience":
		actual = 0.40 + 0.35*(1.0-t.Neuroticism) + 0.15*se
		ideal = 0.70 + 0.15*(1.0-t.Neuroticism)
		ought = 0.60 + 0.15*t.Conscientiousness
		presented = Clamp01(actual + 0.14*(1.0-t.Neuroticism))
		imp = 0.45 + 0.25*t.Conscientiousness
	case "Popularity":
		actual = 0.30 + 0.40*t.Extraversion + 0.20*se
		ideal = 0.45 + 0.40*t.Extraversion + 0.15*t.Ambition
		ought = 0.40 + 0.20*t.Agreeableness
		presented = Clamp01(actual + 0.10*t.Extraversion)
		imp = 0.25 + 0.50*t.Extraversion + 0.15*(1.0-t.Independence)
	case "Influence":
		actual = 0.30 + 0.35*t.Ambition + 0.25*se
		ideal = 0.45 + 0.45*t.Ambition
		ought = 0.40 + 0.25*t.Ambition
		presented = Clamp01(actual + 0.12*t.Ambition)
		imp = 0.25 + 0.55*t.Ambition
	case "Respectability":
		actual = 0.40 + 0.25*se + 0.25*t.Honesty
		ideal = 0.65 + 0.25*t.Ambition
		ought = 0.65 + 0.25*t.Conscientiousness
		presented = Clamp01(actual + 0.12)
		imp = 0.45 + 0.35*t.SelfEsteem
	case "Attractiveness":
		actual = 0.35 + 0.30*se + 0.20*t.Extraversion
		ideal = 0.55 + 0.25*t.Extraversion
		ought = 0.40 + 0.15*t.Agreeableness
		presented = Clamp01(actual + 0.12)
		imp = 0.30 + 0.35*(1.0-t.Independence)
	default:
		actual, ideal, ought, presented, imp = 0.5, 0.65, 0.60, 0.55, 0.5
	}
	return
}

func ReflectedKey(observerID, dimID string) string {
	return observerID + "|" + dimID
}

func (sc *SelfConcept) GetReflected(observerID, dimID string) (ReflectedEvaluation, bool) {
	if sc == nil || sc.Reflected == nil {
		return ReflectedEvaluation{}, false
	}
	r, ok := sc.Reflected[ReflectedKey(observerID, dimID)]
	if !ok || !r.Known {
		return ReflectedEvaluation{}, false
	}
	return *r, true
}

func (sc *SelfConcept) ObjectiveProxyFor(dimID string) (float64, bool) {
	if sc == nil {
		return 0, false
	}
	switch dimID {
	case "WorkCompetence", "SelfDiscipline":
		if sc.Objective.WorkSamples > 0 {
			return Clamp01(sc.Objective.WorkCompletionRate), true
		}
	case "Responsibility":
		if sc.Objective.PromiseSamples > 0 {
			return Clamp01(sc.Objective.PromiseFulfillRate), true
		}
	case "SocialCompetence", "Popularity":
		if sc.Objective.SocialSamples > 0 {
			return Clamp01(sc.Objective.SocialAcceptRate), true
		}
	}
	return 0, false
}
