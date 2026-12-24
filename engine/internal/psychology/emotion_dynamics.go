package psychology

import (
	"fmt"
	"math"
	"sort"

	"between-mountains/engine/internal/config"
)

func halfLifeSeconds(emotionType string, cfg config.PsychologyConfig) float64 {
	mins := 240.0
	if cfg.Psychology.Emotion.HalfLifeMinutes != nil {
		if m, ok := cfg.Psychology.Emotion.HalfLifeMinutes[toSnake(emotionType)]; ok && m > 0 {
			mins = m
		}
	}
	return mins * 60.0
}

func toSnake(s string) string {
	var out []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			if i > 0 {
				out = append(out, '_')
			}
			out = append(out, c+32)
		} else {
			out = append(out, c)
		}
	}
	return string(out)
}

// AccumulateEpisode applies bounded saturation: new = old + (1 - old) * stim.
// Re-applying the exact same SourceEventID + EmotionType + TargetID updates rather than stacking infinitely.
func AccumulateEpisode(
	episodes map[string]*EmotionEpisode,
	agentID, sourceEventID, appraisalID string,
	stim EmotionStimulus,
	now int64,
	cfg config.PsychologyConfig,
) (*EmotionEpisode, EmotionDelta) {
	key := stim.EmotionType + "|" + stim.TargetID
	ep, exists := episodes[key]
	if !exists {
		ep = &EmotionEpisode{
			ID:            fmt.Sprintf("ep_%s_%s_%d", agentID, stim.EmotionType, now),
			AgentID:       agentID,
			EmotionType:   stim.EmotionType,
			TargetID:      stim.TargetID,
			SourceEventID: sourceEventID,
			AppraisalID:   appraisalID,
			Reason:        stim.Reason,
			StartedAt:     now,
			UpdatedAt:     now,
			HalfLife:      halfLifeSeconds(stim.EmotionType, cfg),
			MetaDepth:     stim.MetaDepth,
			Active:        true,
		}
		episodes[key] = ep
	}

	oldVal := ep.Intensity
	var newVal float64
	if ep.SourceEventID == sourceEventID && sourceEventID != "" {
		// Same event reappraisal: adjust directly toward stim.Intensity
		newVal = Clamp01(stim.Intensity)
	} else {
		// Distinct event: bounded saturation
		newVal = Clamp01(oldVal + (1.0-oldVal)*stim.Intensity)
		ep.SourceEventID = sourceEventID
		ep.AppraisalID = appraisalID
		ep.Reason = stim.Reason
	}
	ep.Intensity = newVal
	if newVal > ep.PeakIntensity {
		ep.PeakIntensity = newVal
	}
	ep.UpdatedAt = now
	ep.Active = newVal >= cfg.Psychology.Emotion.MinimumIntensity

	return ep, EmotionDelta{
		EmotionType: stim.EmotionType,
		TargetID:    stim.TargetID,
		OldValue:    math.Round(oldVal*1000) / 1000,
		NewValue:    math.Round(newVal*1000) / 1000,
		Reason:      stim.Reason,
	}
}

// DecayEpisodes applies continuous world-time half-life decay:
// E(t) = B + (E0 - B) * 2^(-t/H)
func DecayEpisodes(episodes map[string]*EmotionEpisode, simSeconds float64, now int64, minIntensity float64) {
	if simSeconds <= 0 {
		return
	}
	for k, ep := range episodes {
		if !ep.Active {
			continue
		}
		h := ep.HalfLife
		if h <= 0 {
			h = 14400
		}
		factor := math.Pow(2.0, -simSeconds/h)
		ep.Intensity = Clamp01(ep.Baseline + (ep.Intensity-ep.Baseline)*factor)
		ep.UpdatedAt = now
		if ep.Intensity < minIntensity {
			ep.Intensity = 0
			ep.Active = false
			delete(episodes, k)
		}
	}
}

// UpdateMood smoothly updates VAD MoodState from active complex emotions and self-efficacy.
func UpdateMood(mood *MoodState, episodes map[string]*EmotionEpisode, sc *SelfConcept, simSeconds float64, now int64, halfLifeMinutes float64) {
	if simSeconds <= 0 {
		return
	}
	if halfLifeMinutes <= 0 {
		halfLifeMinutes = 240
	}
	targetVal := 0.10 * (sc.Core.SelfEsteem - 0.5)
	targetArousal := 0.35
	targetDom := 0.35 + 0.45*sc.Core.PerceivedControl

	for _, ep := range episodes {
		if !ep.Active {
			continue
		}
		switch ep.EmotionType {
		case "Pride", "Gratitude", "Hope", "Relief", "Contentment", "Admiration", "Nostalgia":
			targetVal += ep.Intensity * 0.35
			targetArousal += ep.Intensity * 0.15
		case "Shame", "Guilt", "Embarrassment", "Inferiority", "Sadness", "Disappointment", "Regret", "Humiliation", "Helplessness", "Resentment", "Jealousy", "Envy":
			targetVal -= ep.Intensity * 0.38
			targetArousal += ep.Intensity * 0.20
			targetDom -= ep.Intensity * 0.25
		}
	}

	targetVal = ClampSigned1(targetVal)
	targetArousal = Clamp01(targetArousal)
	targetDom = Clamp01(targetDom)

	alpha := 1.0 - math.Pow(2.0, -simSeconds/(halfLifeMinutes*60.0))
	mood.Valence = ClampSigned1(mood.Valence + (targetVal-mood.Valence)*alpha)
	mood.Arousal = Clamp01(mood.Arousal + (targetArousal-mood.Arousal)*alpha)
	mood.Dominance = Clamp01(mood.Dominance + (targetDom-mood.Dominance)*alpha)
	mood.UpdatedAt = now
}

// ActiveEmotionsSorted returns active emotion episodes sorted descending by intensity.
func ActiveEmotionsSorted(episodes map[string]*EmotionEpisode) []*EmotionEpisode {
	out := make([]*EmotionEpisode, 0, len(episodes))
	for _, ep := range episodes {
		if ep.Active && ep.Intensity > 0 {
			cp := *ep
			out = append(out, &cp)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Intensity > out[j].Intensity })
	return out
}
