package psychology

import (
	"fmt"
	"sort"

	"between-mountains/engine/internal/personality"
)

type ActionTendency struct {
	Type            string  `json:"type"` // Approach, Avoid, Withdraw, Hide, Explain, Repair, Apologize, SeekSupport, SeekApproval, Improve, Cooperate, Confront, ProtectSelf, Rest, Reflect, Share, Reassure, Explore
	Strength        float64 `json:"strength"`
	TargetID        string  `json:"target_id,omitempty"`
	TargetLocation  string  `json:"target_location,omitempty"`
	SourceEmotion   string  `json:"source_emotion"`
	SourceEventID   string  `json:"source_event_id"`
	ExpectedBenefit float64 `json:"expected_benefit"`
	ExpectedCost    float64 `json:"expected_cost"`
	ExpiresAt       int64   `json:"expires_at"`
}

type PsychologicalConflict struct {
	ID             string   `json:"id"`
	AgentID        string   `json:"agent_id"`
	ConflictType   string   `json:"conflict_type"` // Approach-Avoidance, Approach-Approach, Avoidance-Avoidance, Self-Value, Presentation
	MotiveA        string   `json:"motive_a"`
	MotiveB        string   `json:"motive_b"`
	StrengthA      float64  `json:"strength_a"`
	StrengthB      float64  `json:"strength_b"`
	Tension        float64  `json:"tension"`
	Resolution     string   `json:"resolution,omitempty"`
	CreatedAt      int64    `json:"created_at"`
	ExpiresAt      int64    `json:"expires_at"`
	ResolvedAt     int64    `json:"resolved_at"`
	SourceEventIDs []string `json:"source_event_ids,omitempty"`
}

type MotiveExplanation struct {
	SelectedAction    string             `json:"selected_action"`
	ActualFactors     map[string]float64 `json:"actual_factors"`
	ExperiencedEmo    []string           `json:"experienced_emotions"`
	RecognizedMotives []string           `json:"recognized_motives"`
	SelfExplanation   string             `json:"self_explanation"`
	PublicExplanation string             `json:"public_explanation"`
	WorldTime         int64              `json:"world_time"`
}

// DeriveActionTendencies maps active emotions + appraisal repairability + traits into action tendencies.
// Shame does NOT always force Avoid: high repairability -> Repair/Improve; low repairability -> Avoid/Withdraw.
func DeriveActionTendencies(
	episodes map[string]*EmotionEpisode,
	app AppraisalResult,
	sc *SelfConcept,
	traits personality.Traits,
	now int64,
) []ActionTendency {
	var list []ActionTendency
	exp := now + 7200
	add := func(typ, target, emo, evID string, strength, ben, cost float64) {
		strength = Clamp01(strength)
		if strength < 0.10 {
			return
		}
		list = append(list, ActionTendency{
			Type:            typ,
			Strength:        strength,
			TargetID:        target,
			SourceEmotion:   emo,
			SourceEventID:   evID,
			ExpectedBenefit: Clamp01(ben),
			ExpectedCost:    Clamp01(cost),
			ExpiresAt:       exp,
		})
	}

	for _, ep := range episodes {
		if !ep.Active || ep.Intensity < 0.12 {
			continue
		}
		switch ep.EmotionType {
		case "Shame", "Embarrassment", "Humiliation":
			if app.Repairability >= 0.50 {
				add("Repair", ep.TargetID, ep.EmotionType, ep.SourceEventID, ep.Intensity*(0.5+0.5*app.Repairability), 0.7, 0.3)
				add("Improve", "self", ep.EmotionType, ep.SourceEventID, ep.Intensity*0.75, 0.7, 0.3)
				add("Explain", ep.TargetID, ep.EmotionType, ep.SourceEventID, ep.Intensity*0.55, 0.5, 0.3)
			} else {
				add("Avoid", ep.TargetID, ep.EmotionType, ep.SourceEventID, ep.Intensity*(0.6+0.4*(1-app.Repairability)), 0.4, 0.5)
				add("Withdraw", "self", ep.EmotionType, ep.SourceEventID, ep.Intensity*0.65, 0.3, 0.4)
				add("Hide", "self", ep.EmotionType, ep.SourceEventID, ep.Intensity*0.45, 0.3, 0.5)
			}
		case "Guilt":
			add("Apologize", ep.TargetID, ep.EmotionType, ep.SourceEventID, ep.Intensity*(0.55+0.45*traits.Empathy), 0.75, 0.35)
			add("Repair", ep.TargetID, ep.EmotionType, ep.SourceEventID, ep.Intensity*0.70, 0.70, 0.30)
		case "Pride", "Gratitude", "Contentment":
			add("Share", ep.TargetID, ep.EmotionType, ep.SourceEventID, ep.Intensity*0.65, 0.65, 0.15)
			add("Cooperate", ep.TargetID, ep.EmotionType, ep.SourceEventID, ep.Intensity*0.60, 0.70, 0.20)
		case "Disappointment", "Regret", "Inferiority":
			add("Reflect", "self", ep.EmotionType, ep.SourceEventID, ep.Intensity*0.60, 0.55, 0.20)
			if sc.Core.SelfEfficacy > 0.40 || app.Repairability > 0.45 {
				add("Improve", "self", ep.EmotionType, ep.SourceEventID, ep.Intensity*0.65, 0.70, 0.30)
			}
		case "Helplessness":
			add("SeekSupport", ep.TargetID, ep.EmotionType, ep.SourceEventID, ep.Intensity*(0.45+0.40*traits.Agreeableness), 0.65, 0.25)
			add("Rest", "self", ep.EmotionType, ep.SourceEventID, ep.Intensity*0.50, 0.45, 0.15)
		case "Resentment":
			if traits.Agreeableness < 0.55 {
				add("Confront", ep.TargetID, ep.EmotionType, ep.SourceEventID, ep.Intensity*0.65, 0.40, 0.65)
			} else {
				add("Avoid", ep.TargetID, ep.EmotionType, ep.SourceEventID, ep.Intensity*0.65, 0.50, 0.25)
			}
		case "Jealousy":
			add("Reassure", ep.TargetID, ep.EmotionType, ep.SourceEventID, ep.Intensity*0.60, 0.55, 0.35)
			add("ProtectSelf", ep.TargetID, ep.EmotionType, ep.SourceEventID, ep.Intensity*0.50, 0.45, 0.30)
		case "Hope":
			add("Approach", ep.TargetID, ep.EmotionType, ep.SourceEventID, ep.Intensity*0.65, 0.70, 0.20)
		}
	}

	sort.Slice(list, func(i, j int) bool { return list[i].Strength > list[j].Strength })
	if len(list) > 8 {
		list = list[:8]
	}
	return list
}

// DetectConflicts identifies opposing motives among active tendencies & presentation gaps.
func DetectConflicts(
	agentID string,
	tendencies []ActionTendency,
	disc DiscrepancyReport,
	episodes map[string]*EmotionEpisode,
	now int64,
	maxHesitationMinutes int,
) []*PsychologicalConflict {
	if maxHesitationMinutes <= 0 {
		maxHesitationMinutes = 30
	}
	exp := now + int64(maxHesitationMinutes)*60
	var out []*PsychologicalConflict

	var appStr, avoStr, apolStr, protStr float64
	for _, t := range tendencies {
		switch t.Type {
		case "Approach", "Share", "Cooperate":
			if t.Strength > appStr {
				appStr = t.Strength
			}
		case "Avoid", "Withdraw", "Hide":
			if t.Strength > avoStr {
				avoStr = t.Strength
			}
		case "Apologize", "Repair":
			if t.Strength > apolStr {
				apolStr = t.Strength
			}
		case "ProtectSelf":
			if t.Strength > protStr {
				protStr = t.Strength
			}
		}
	}

	if appStr > 0.25 && avoStr > 0.25 {
		out = append(out, &PsychologicalConflict{
			ID:           fmt.Sprintf("conf_%s_aa_%d", agentID, now),
			AgentID:      agentID,
			ConflictType: "Approach-Avoidance",
			MotiveA:      "渴望靠近与交流",
			MotiveB:      "害怕受挫或回避尴尬",
			StrengthA:    appStr,
			StrengthB:    avoStr,
			Tension:      Clamp01((appStr + avoStr) * 0.5),
			CreatedAt:    now,
			ExpiresAt:    exp,
		})
	}
	if apolStr > 0.25 && protStr > 0.25 {
		out = append(out, &PsychologicalConflict{
			ID:           fmt.Sprintf("conf_%s_avav_%d", agentID, now),
			AgentID:      agentID,
			ConflictType: "Avoidance-Avoidance",
			MotiveA:      "想主动道歉弥补",
			MotiveB:      "担心丢面子或维护自尊",
			StrengthA:    apolStr,
			StrengthB:    protStr,
			Tension:      Clamp01((apolStr + protStr) * 0.5),
			CreatedAt:    now,
			ExpiresAt:    exp,
		})
	}
	if disc.PresentationDiscrepancy > 0.22 {
		out = append(out, &PsychologicalConflict{
			ID:           fmt.Sprintf("conf_%s_pres_%d", agentID, now),
			AgentID:      agentID,
			ConflictType: "Presentation",
			MotiveA:      "内心真实感受",
			MotiveB:      "希望对外维持的形象",
			StrengthA:    0.6,
			StrengthB:    disc.PresentationDiscrepancy,
			Tension:      Clamp01(disc.PresentationDiscrepancy * 1.4),
			CreatedAt:    now,
			ExpiresAt:    exp,
		})
	}
	if ep, ok := episodes["Schadenfreude|self"]; ok && ep.Active {
		out = append(out, &PsychologicalConflict{
			ID:           fmt.Sprintf("conf_%s_sv_%d", agentID, now),
			AgentID:      agentID,
			ConflictType: "Self-Value",
			MotiveA:      "竞争带来的暗自欣喜",
			MotiveB:      "内在道德与同理心标准",
			StrengthA:    ep.Intensity,
			StrengthB:    0.6,
			Tension:      Clamp01(ep.Intensity),
			CreatedAt:    now,
			ExpiresAt:    exp,
		})
	}

	return out
}
