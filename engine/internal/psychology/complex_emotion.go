package psychology

import (
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/needs"
	"between-mountains/engine/internal/personality"
)

var ComplexEmotionTypes = []string{
	"Shame", "Guilt", "Embarrassment", "Inferiority",
	"Pride", "HubristicPride", "Regret", "Disappointment",
	"Jealousy", "Envy", "Schadenfreude", "Gratitude",
	"Admiration", "Resentment", "Humiliation", "Helplessness",
	"Hope", "Relief", "Nostalgia", "Contentment",
}

type EmotionEpisode struct {
	ID            string   `json:"id"`
	AgentID       string   `json:"agent_id"`
	EmotionType   string   `json:"emotion_type"`
	TargetID      string   `json:"target_id,omitempty"`
	SourceEventID string   `json:"source_event_id"`
	AppraisalID   string   `json:"appraisal_id"`
	Reason        string   `json:"reason"`
	Intensity     float64  `json:"intensity"`
	PeakIntensity float64  `json:"peak_intensity"`
	Baseline      float64  `json:"baseline"`
	StartedAt     int64    `json:"started_at"`
	UpdatedAt     int64    `json:"updated_at"`
	HalfLife      float64  `json:"half_life"` // seconds
	TriggerIDs    []string `json:"trigger_ids,omitempty"`
	MetaDepth     int      `json:"meta_depth"`
	Active        bool     `json:"active"`
}

type EmotionDelta struct {
	EmotionType string  `json:"emotion_type"`
	TargetID    string  `json:"target_id,omitempty"`
	OldValue    float64 `json:"old_value"`
	NewValue    float64 `json:"new_value"`
	Reason      string  `json:"reason"`
}

type MoodState struct {
	Valence   float64 `json:"valence"`   // [-1, 1]
	Arousal   float64 `json:"arousal"`   // [0, 1]
	Dominance float64 `json:"dominance"` // [0, 1]
	UpdatedAt int64   `json:"updated_at"`
}

type EmotionStimulus struct {
	EmotionType string
	TargetID    string
	Intensity   float64
	Reason      string
	MetaDepth   int
}

// EvaluateComplexEmotions computes targeted complex emotion stimuli from
// PerceivedEvent, AppraisalResult, Attribution, DiscrepancyReport, and traits.
// Multiple conflicting emotions (e.g., Pride+Guilt, Schadenfreude+Sympathy) can co-exist.
func EvaluateComplexEmotions(
	pe PerceivedEvent,
	app AppraisalResult,
	attr Attribution,
	disc DiscrepancyReport,
	sc *SelfConcept,
	traits personality.Traits,
	n needs.State,
	cfg config.PsychologyConfig,
) []EmotionStimulus {
	var out []EmotionStimulus
	add := func(typ, target string, val float64, reason string) {
		val = Clamp01(val)
		if val >= cfg.Psychology.Emotion.MinimumIntensity {
			out = append(out, EmotionStimulus{
				EmotionType: typ,
				TargetID:    target,
				Intensity:   val,
				Reason:      reason,
				MetaDepth:   0,
			})
		}
	}

	isFailure := app.GoalCompatibility < -0.2
	isSuccess := app.GoalCompatibility > 0.2
	target := pe.OtherAgentID
	if target == "" {
		target = "self"
	}

	// 1. Shame: NegativeSelfEvaluation x Internal x Global x ShameSensitivity x (1 - SelfAcceptance*0.5)
	if isFailure || app.IdentityConflict > 0.25 {
		selfThreat := Clamp01(0.45*app.IdentityConflict + 0.35*(-app.SocialEvaluation) + 0.25*disc.ActivatedIdealGap)
		evalFactor := 0.55 + 0.45*app.PublicExposure*(0.5+0.5*sc.Core.EvaluationAnxiety)
		regFactor := 1.0 - 0.40*sc.Core.SelfAcceptance - 0.25*sc.Core.SelfCompassion
		if regFactor < 0.25 {
			regFactor = 0.25
		}
		shame := selfThreat * (0.30 + 0.70*attr.Internal) * (0.25 + 0.75*attr.Global) * (0.45 + 0.55*sc.Core.ShameSensitivity) * evalFactor * regFactor * 1.45
		add("Shame", "self", shame, "事件触及整体自我评价与身份冲突")
	}

	// 2. Guilt: SelfResponsibility x MoralConflict x Empathy x MoralSensitivity (behavior-focused, independent of Shame)
	if app.SelfResponsibility > 0.25 && (app.MoralConflict > 0.15 || pe.EventType == "PromiseBroken" || (isFailure && attr.CauseType == "Effort")) {
		guilt := app.SelfResponsibility * (0.30 + 0.70*app.MoralConflict) * (0.45 + 0.55*traits.Empathy) * (0.45 + 0.55*sc.Core.MoralSensitivity)
		add("Guilt", target, guilt, "认为自身行为或未尽责任带来负面后果")
	}

	// 3. Embarrassment: PublicExposure x Novelty x EvaluationAnxiety (can occur without moral fault)
	if app.PublicExposure > 0.25 && (isFailure || pe.EventType == "PublicMistake" || pe.EventType == "InvitationRejected") {
		emb := app.PublicExposure * (0.35 + 0.45*app.Novelty + 0.30*app.IdentityConflict) * (0.45 + 0.55*sc.Core.EvaluationAnxiety)
		add("Embarrassment", "self", emb, "在他人注视下出现失误或社交受挫")
	}

	// 4. Inferiority: ActivatedIdealGap x Stable x (1 - SelfEfficacy*0.5)
	if isFailure || disc.ActivatedIdealGap > 0.15 {
		inf := (0.55*disc.ActivatedIdealGap + 0.45*disc.ReflectedDiscrepancy) * (0.40 + 0.60*attr.Stable) * (1.15 - 0.55*sc.Core.SelfEfficacy)
		add("Inferiority", target, inf, "现实表现与重视的理想或他人评价存在差距")
	}

	// 5. Pride & 6. HubristicPride
	if isSuccess {
		if attr.CauseType == "Ability" && attr.Global > 0.55 && traits.SelfEsteem > 0.70 {
			hp := app.Pleasantness * attr.Internal * attr.Global * 0.85
			add("HubristicPride", "self", hp, "将成功归因于自身整体优越")
		} else {
			pride := app.Pleasantness * (0.40 + 0.60*attr.Internal) * (0.40 + 0.60*attr.Controllable) * 0.85
			add("Pride", "self", pride, "通过自身努力与能力完成目标")
		}
	}

	// 7. Regret (counterfactual: controllable self-choice led to loss)
	if isFailure && attr.Controllable > 0.40 && attr.Internal > 0.35 {
		regret := app.ExpectedLoss * attr.Controllable * (0.40 + 0.60*attr.Internal) * 0.85
		add("Regret", "self", regret, "事后反思认为当时本可做出更好选择")
	}

	// 8. Disappointment (pre-action ExpectedOutcome - ActualOutcome)
	if pe.ExpectedOutcome > pe.ActualOutcome+0.15 {
		disapp := (pe.ExpectedOutcome - pe.ActualOutcome) * (0.50 + 0.50*pe.Importance)
		add("Disappointment", target, disapp, "实际结果低于事先预期")
	}

	// 9. Jealousy & 10. Envy
	if pe.EventType == "ThirdPartyObservation" && pe.RelImportance > 0.35 && traits.Jealousy > 0.25 {
		jeal := pe.RelImportance * traits.Jealousy * (1.1 - 0.4*sc.Core.SelfEsteem) * 0.85
		add("Jealousy", target, jeal, "在意的关系感到可能被替代的威胁")
	}
	if pe.EventType == "OtherSucceeded" && disc.ActivatedIdealGap > 0.15 {
		envy := disc.ActivatedIdealGap * (0.40 + 0.60*pe.Importance) * (0.40 + 0.60*traits.Jealousy)
		add("Envy", target, envy, "看到他人拥有自己看重的成果或特质")
	}

	// 11. Schadenfreude (when rival/competitor fails, can co-exist with Empathy/Guilt)
	if pe.EventType == "CompetitorFailed" && pe.RelRivalry > 0.25 {
		schad := pe.RelRivalry * (0.55 + 0.45*traits.Jealousy) * (1.0 - 0.45*traits.Empathy)
		add("Schadenfreude", target, schad, "竞争对象受挫带来的短暂相对满足")
	}

	// 12. Gratitude
	if pe.EventType == "HelpReceived" || pe.EventType == "ComplimentReceived" || pe.EventType == "ApologyAccepted" {
		grat := (0.45 + 0.55*app.Pleasantness) * (0.50 + 0.50*app.OtherResponsibility) * (0.50 + 0.50*traits.Empathy)
		add("Gratitude", target, grat, "感受到他人的善意帮助或接纳")
	}

	// 13. Admiration
	if pe.EventType == "WitnessedCompetence" || pe.EventType == "HelpOffered" {
		adm := pe.Importance * (0.50 + 0.50*traits.Openness)
		add("Admiration", target, adm, "对他人表现出的能力或品格产生欣赏")
	}

	// 14. Resentment (unfairness / other responsibility / broken promise)
	if isFailure && app.OtherResponsibility > 0.50 && (app.MoralConflict > 0.25 || pe.EventType == "PromiseBroken" || pe.EventType == "CriticismReceived") {
		res := app.ExpectedLoss * app.OtherResponsibility * (0.40 + 0.60*app.Intentionality) * (0.60 + 0.40*traits.Neuroticism)
		add("Resentment", target, res, "认为对方有意造成不公或伤害")
	}

	// 15. Humiliation (public + unfair + status loss)
	if app.PublicExposure > 0.35 && app.SocialEvaluation < -0.35 && (pe.EventType == "CriticismReceived" || pe.EventType == "PublicMistake" || pe.EventType == "SocialExclusion") {
		hum := app.PublicExposure * (-app.SocialEvaluation) * (0.40 + 0.60*app.OtherResponsibility) * 0.90
		add("Humiliation", target, hum, "感到尊严在公开场合受到贬损")
	}

	// 16. Helplessness (uncontrollable + stable failure)
	if isFailure && attr.Controllable < 0.40 && attr.Stable > 0.45 {
		help := (1.0 - attr.Controllable) * attr.Stable * (1.1 - 0.5*sc.Core.SelfEfficacy) * 0.85
		add("Helplessness", "self", help, "认为局面难以控制且问题短期难以改变")
	}

	// 17. Hope (repairable or controllable path forward)
	if app.Repairability > 0.50 || (isSuccess && sc.Core.PerceivedControl > 0.5) {
		hope := (0.45*app.Repairability + 0.35*sc.Core.PerceivedControl + 0.20*app.ExpectedBenefit) * 0.75
		add("Hope", "self", hope, "看到改善或继续推进的可行路径")
	}

	// 18. Relief (threat resolved / apology accepted / reappraisal lowered threat)
	if pe.EventType == "ApologyAccepted" || pe.EventType == "PromiseFulfilled" || (pe.HasExplanation && pe.ExplanationKind == "busy") {
		relief := 0.35 + 0.40*app.Repairability
		add("Relief", target, relief, "原有担忧或紧张局面得到缓解")
	}

	// 19. Nostalgia (only when linked to real existing social memory, handled in trigger or high-importance past tie)
	if pe.RelImportance > 0.65 && pe.EventType == "ConversationCompleted" && len(pe.EvidenceIDs) > 0 {
		nost := 0.22 * pe.RelImportance * (0.5 + 0.5*traits.Empathy)
		add("Nostalgia", target, nost, "由熟悉交流唤起对过往相处的怀念")
	}

	// 20. Contentment (needs satisfied + stable + self acceptance)
	if n.Hunger > 0.60 && n.Energy > 0.55 && app.Pleasantness >= 0 {
		cont := 0.30 * sc.Core.SelfAcceptance * (n.Comfort + n.Safety) * 0.5
		add("Contentment", "self", cont, "基础需求满足且内心安稳")
	}

	// Meta-emotions (max depth = 2): react to own primary emotions if EmotionalAwareness is sufficient
	if cfg.Psychology.Emotion.MetaEmotionsEnabled && cfg.Psychology.Emotion.MaxMetaDepth >= 2 && sc.Core.EmotionalAwareness > 0.40 {
		var meta []EmotionStimulus
		for _, s := range out {
			if s.MetaDepth >= 1 {
				continue
			}
			if s.EmotionType == "Schadenfreude" && s.Intensity > 0.25 && sc.Core.MoralSensitivity > 0.45 {
				meta = append(meta, EmotionStimulus{
					EmotionType: "Guilt",
					TargetID:    s.TargetID,
					Intensity:   Clamp01(s.Intensity * sc.Core.EmotionalAwareness * sc.Core.MoralSensitivity * 0.85),
					Reason:      "因自己产生幸灾乐祸而感到愧疚",
					MetaDepth:   1,
				})
			}
			if s.EmotionType == "Jealousy" && s.Intensity > 0.30 && sc.Core.ShameSensitivity > 0.40 {
				meta = append(meta, EmotionStimulus{
					EmotionType: "Shame",
					TargetID:    "self",
					Intensity:   Clamp01(s.Intensity * sc.Core.EmotionalAwareness * (1.0 - sc.Core.EmotionalAcceptance) * 0.70),
					Reason:      "因察觉自己心生嫉妒而感到羞愧",
					MetaDepth:   1,
				})
			}
		}
		out = append(out, meta...)
	}

	return out
}
