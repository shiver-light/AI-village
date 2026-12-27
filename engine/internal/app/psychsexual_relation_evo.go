package app

import (
	"fmt"
	"math"

	"between-mountains/engine/internal/event"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/longterm"
	"between-mountains/engine/internal/relcognition"
)

// applyPsychsexualRelationEvolutionLocked updates both participants' Attraction, Intimacy, LongTerm,
// RelCognition, and Relationship states asymmetrically after a Psychosexual interaction finishes,
// accounting for habituation, expectation gaps, and without forcing RomanticPartner status.
func (e *Engine) applyPsychsexualRelationEvolutionLocked(in *interaction.Interaction, st interaction.State, now int64, reason string) {
	if in == nil || len(in.Participants) < 2 {
		return
	}
	if in.Type != interaction.TypePsychProbe && in.Type != interaction.TypePsychIntimacy && in.PsychSexualIntent == "" {
		return
	}

	aID, bID := in.InitiatorID, in.Participants[1]
	if aID == bID && len(in.Participants) >= 2 {
		aID, bID = in.Participants[0], in.Participants[1]
	}
	agA, agB := e.Agents[aID], e.Agents[bID]
	if agA == nil || agB == nil {
		return
	}

	evalSide := func(actorID, targetID string) (sat float64, habit float64, gapDelta float64) {
		base := 0.45
		if st != interaction.StateCompleted {
			base = -0.35
			gapDelta = 0.20
		}
		if e.PsychSexual != nil {
			if snap, ok := e.PsychSexual.GetAgentSnapshot(actorID); ok {
				aFree, _ := snap["a_free"].(float64)
				sis1, _ := snap["sis1"].(float64)
				habit, _ = snap["habituation"].(float64)
				shame, _ := snap["shame_mode"].(string)
				if st == interaction.StateCompleted {
					base = 0.35 + aFree*0.40 - sis1*0.18 - habit*0.20
					if shame == "Broken" {
						base = -0.45
						gapDelta = 0.28
					}
				} else if shame == "Broken" {
					gapDelta += 0.12
				}
			}
		}
		return math.Max(-1.0, math.Min(1.0, base)), habit, gapDelta
	}

	satA, habA, gapA := evalSide(aID, bID)
	satB, habB, gapB := evalSide(bID, aID)

	// 1. Update Sexual/Sensual Attraction independently from Romantic attraction
	if e.AttrGraph != nil {
		bumpDim := func(obsID, tgtID, dim string, delta float64) {
			if att, ok := e.AttrGraph.GetAttraction(obsID, tgtID); ok && att != nil {
				if d := att.Dimensions[dim]; d != nil {
					d.Current = math.Max(0, math.Min(1, d.Current+delta))
				}
			}
		}
		bumpDim(aID, bID, "Sexual", satA*0.06)
		bumpDim(aID, bID, "Sensual", satA*0.04)
		bumpDim(bID, aID, "Sexual", satB*0.06)
		bumpDim(bID, aID, "Sensual", satB*0.04)
	}

	// 2. Update LongTerm maintenance/satisfaction & Living expectation gap
	durHrs := math.Max(0.05, float64(in.EndTime-in.StartTime)/3600.0)
	if e.LongTerm != nil {
		e.LongTerm.RecordMaintenanceInteraction(aID, bID, longterm.StyleSharedTime, satA, durHrs, false, false, longterm.CapActiveConstructive, agA.Emotions.Anxiety, now)
		e.LongTerm.RecordMaintenanceInteraction(bID, aID, longterm.StyleSharedTime, satB, durHrs, false, false, longterm.CapActiveConstructive, agB.Emotions.Anxiety, now)
	}
	if gapA > 0 {
		e.RecordLivingExpectationGapLocked(aID, bID, gapA, "亲密互动未达预期或中断", now)
	}
	if gapB > 0 {
		e.RecordLivingExpectationGapLocked(bID, aID, gapB, "亲密互动引发心理不适", now)
	}

	// 3. Update RelCognition non-romantic intimacy identity (never forces RomanticPartner)
	if st == interaction.StateCompleted && in.Type == interaction.TypePsychIntimacy && e.RelCog != nil && satA > 0.25 && satB > 0.25 {
		addNonRom := func(obsID, tgtID string) {
			if dir, ok := e.RelCog.GetDirection(obsID, tgtID); ok && dir != nil {
				for _, x := range dir.Identity.Intimacy {
					if x == relcognition.IntimacyNonRomantic {
						return
					}
				}
				dir.Identity.Intimacy = append(dir.Identity.Intimacy, relcognition.IntimacyNonRomantic)
			}
		}
		addNonRom(aID, bID)
		addNonRom(bID, aID)
	}

	if e.RunLogger != nil {
		e.RunLogger.LogRelationship("psychsexual_relation_evo", map[string]any{
			"world_time":     now,
			"interaction_id": in.ID,
			"actor_id":       aID,
			"target_id":      bID,
			"state":          st,
			"sat_actor":      satA,
			"sat_target":     satB,
			"habit_actor":    habA,
			"habit_target":   habB,
			"gap_actor":      gapA,
			"gap_target":     gapB,
		})
	}
	if math.Abs(satA-satB) >= 0.25 || gapA > 0 || gapB > 0 {
		e.Bus.Emit(now, event.RelationshipChanged, []string{aID, bID}, event.Location{Target: in.LocationID},
			fmt.Sprintf("%s与%s的亲密互动关系演化（满意度 %.2f / %.2f）。", agA.Name, agB.Name, satA, satB),
			map[string]any{"sat_a": satA, "sat_b": satB, "gap_a": gapA, "gap_b": gapB}, nil)
	}
	if st == interaction.StateCompleted && in.Type == interaction.TypePsychProbe {
		e.schedulePsychsexualFollowUpLocked(in, aID, bID, satA, satB, now)
	}
	if e.PsychSexual != nil && in.PsychSexualCausalID != "" {
		e.PsychSexual.RecordRelationChangedByCausalID(in.PsychSexualCausalID)
	}
}
