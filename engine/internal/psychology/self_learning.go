package psychology

import (
	"fmt"
	"math"

	"between-mountains/engine/internal/config"
)

type SelfChangeRecord struct {
	DimensionID string  `json:"dimension_id"`
	OldValue    float64 `json:"old_value"`
	NewValue    float64 `json:"new_value"`
	Reason      string  `json:"reason"`
	WorldTime   int64   `json:"world_time"`
}

// UpdateSelfConceptFromEvent updates Actual Self (and slowly Ideal/Ought) based on
// subjective feedback, attribution, and daily/single change caps.
// Only activated dimensions are updated; unrelated dimensions remain untouched.
func UpdateSelfConceptFromEvent(
	sc *SelfConcept,
	pe PerceivedEvent,
	app AppraisalResult,
	attr Attribution,
	cfg config.PsychologyConfig,
) []SelfChangeRecord {
	if sc == nil || !cfg.Psychology.SelfConcept.Enabled || !cfg.Psychology.SelfLearning.Enabled {
		return nil
	}
	// If agent attributes outcome externally with low internal responsibility, self-concept barely shifts
	internalWeight := 0.25 + 0.75*attr.Internal
	if attr.CauseType == "Luck" || attr.CauseType == "Environment" {
		internalWeight *= 0.35
	}

	maxSingle := cfg.Psychology.SelfConcept.MaxSingleChange
	if maxSingle <= 0 {
		maxSingle = 0.035
	}
	maxDaily := cfg.Psychology.SelfConcept.MaxDailyChange
	if maxDaily <= 0 {
		maxDaily = 0.10
	}
	day := int(pe.WorldTime/86400) + 1

	// Subjective feedback target in [0, 1]
	subjFeedback := Clamp01(0.5 + 0.45*app.GoalCompatibility*pe.Importance)
	if app.SocialEvaluation != 0 {
		subjFeedback = Clamp01(subjFeedback*0.6 + (0.5+0.45*app.SocialEvaluation)*0.4)
	}

	var changes []SelfChangeRecord
	for _, dimID := range app.ActivatedDimensions {
		d, ok := sc.Dimensions[dimID]
		if !ok {
			continue
		}
		if d.LastChangeDay != day {
			d.LastChangeDay = day
			d.DailyChange = 0
		}
		if d.DailyChange >= maxDaily {
			continue
		}

		lr := d.LearningRate
		if lr <= 0 {
			lr = cfg.Psychology.SelfConcept.DefaultLearningRate
		}
		evWeight := internalWeight * (0.4 + 0.6*pe.Importance) * (0.5 + 0.5*app.Confidence) * (1.1 - 0.5*d.Certainty)
		rawDelta := lr * evWeight * (subjFeedback - d.Actual)
		if math.Abs(rawDelta) > maxSingle {
			rawDelta = math.Copysign(maxSingle, rawDelta)
		}
		if d.DailyChange+math.Abs(rawDelta) > maxDaily {
			rawDelta = math.Copysign(maxDaily-d.DailyChange, rawDelta)
		}
		if math.Abs(rawDelta) < 0.0005 {
			continue
		}

		oldVal := d.Actual
		d.Actual = Clamp01(d.Actual + rawDelta)
		d.DailyChange += math.Abs(rawDelta)
		d.UpdatedAt = pe.WorldTime
		d.LastReason = pe.Summary

		// Certainty increases slightly with consistent evidence
		d.Certainty = Clamp01(d.Certainty + 0.01*pe.Importance)

		changes = append(changes, SelfChangeRecord{
			DimensionID: dimID,
			OldValue:    math.Round(oldVal*1000) / 1000,
			NewValue:    math.Round(d.Actual*1000) / 1000,
			Reason:      pe.Summary,
			WorldTime:   pe.WorldTime,
		})
	}

	// Update SelfEfficacy & PerceivedControl & SelfEsteem gradually
	if app.GoalCompatibility > 0.25 {
		sc.Core.SelfEfficacy = Clamp01(sc.Core.SelfEfficacy + 0.02*attr.Internal*pe.Importance)
		sc.Core.PerceivedControl = Clamp01(sc.Core.PerceivedControl + 0.015*attr.Controllable)
		sc.Core.SelfEsteem = Clamp01(sc.Core.SelfEsteem + 0.01*attr.Internal*pe.Importance)
	} else if app.GoalCompatibility < -0.25 {
		sc.Core.SelfEfficacy = Clamp01(sc.Core.SelfEfficacy - 0.02*attr.Internal*attr.Stable*pe.Importance)
		sc.Core.PerceivedControl = Clamp01(sc.Core.PerceivedControl - 0.02*(1.0-attr.Controllable)*pe.Importance)
		sc.Core.SelfEsteem = Clamp01(sc.Core.SelfEsteem - 0.012*attr.Internal*attr.Global*pe.Importance)
	}

	return changes
}

// UpdateReflectedSelf updates what Agent thinks Observer thinks of Agent,
// strictly from explicit observable feedback (never reading Observer's hidden state).
func UpdateReflectedSelf(
	sc *SelfConcept,
	observerID string,
	dimID string,
	feedbackVal float64,
	confidence float64,
	eventID string,
	worldTime int64,
) {
	if sc == nil || observerID == "" || dimID == "" {
		return
	}
	if sc.Reflected == nil {
		sc.Reflected = make(map[string]*ReflectedEvaluation)
	}
	key := ReflectedKey(observerID, dimID)
	re, ok := sc.Reflected[key]
	if !ok {
		re = &ReflectedEvaluation{
			ObserverID:  observerID,
			DimensionID: dimID,
			Value:       Clamp01(feedbackVal),
			Confidence:  Clamp01(confidence),
			Known:       true,
			UpdatedAt:   worldTime,
		}
		sc.Reflected[key] = re
	} else {
		// Weighted moving average modulated by evaluation anxiety
		w := Clamp01(0.25 + 0.35*confidence)
		re.Value = Clamp01(re.Value*(1.0-w) + feedbackVal*w)
		re.Confidence = Clamp01(math.Max(re.Confidence, confidence))
		re.Known = true
		re.UpdatedAt = worldTime
	}
	if eventID != "" {
		re.EvidenceIDs = append(re.EvidenceIDs, eventID)
		if len(re.EvidenceIDs) > 10 {
			re.EvidenceIDs = re.EvidenceIDs[len(re.EvidenceIDs)-10:]
		}
	}
}

func FormatTraceSummary(agentName, eventType string, topEmo string, topIntensity float64) string {
	if topEmo == "" {
		return fmt.Sprintf("%s对事件「%s」进行了主观评估。", agentName, eventType)
	}
	return fmt.Sprintf("%s在「%s」后产生%s（%.0f%%）。", agentName, eventType, topEmo, topIntensity*100)
}
