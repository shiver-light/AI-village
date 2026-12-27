package app

import (
	"strings"
	"testing"

	"between-mountains/engine/internal/interaction"
	"psychsexual"
)

func TestVillagePsychsexualLoopIntegration(t *testing.T) {
	e, a, b := socialWorld(t)
	e.EnablePsychsexual = true
	e.InitVillagePsychAgent(e.Agents[a], "SMCognitiveOffload")
	e.InitVillagePsychAgent(e.Agents[b], "SMDominantCaretaker")
	e.VillagePsych.SetRelation(a, b, 0.76, 0.65)

	in := &interaction.Interaction{
		ID:                "psych-int-1",
		InitiatorID:       a,
		Participants:      []string{a, b},
		Type:              interaction.TypePsychIntimacy,
		PsychSexualIntent: "Initiate",
		LocationID:        "bedroom_01",
		LocationName:      "卧室",
		StartTime:         1000,
	}

	var stages []string
	for step := 1; step <= 8; step++ {
		now := int64(1000 + step*120)
		e.advanceDialogueTurnLocked(in, now)
		if len(in.Turns) != step {
			t.Fatalf("expected %d turns, got %d", step, len(in.Turns))
		}
		turn := in.Turns[step-1]
		if strings.TrimSpace(turn.PsychPromptBlock) == "" {
			t.Fatalf("turn %d expected non-empty PsychPromptBlock", step)
		}
		for _, bad := range []string{"CurrAlphaGap", "SIS1", "SIS2", "AFree", "UFan", "UAct"} {
			if strings.Contains(turn.PsychPromptBlock, bad) {
				t.Fatalf("turn %d PsychPromptBlock leaked internal term %q", step, bad)
			}
		}

		dirA, _, err := e.VillagePsych.TickDyad(a, b, psychsexual.WorldContext{
			LocationType:         "bedroom",
			PartnerDominanceTone: 0.75,
			RomanticAtmosphere:   0.70,
		})
		if err == nil {
			stages = append(stages, dirA.StageSummary)
		}
		if step == 1 {
			prompt := interaction.BuildDialoguePrompt(interaction.DialogueInput{
				SpeakerName:      turn.SpeakerName,
				ListenerName:     e.Agents[b].Name,
				LocationName:     in.LocationName,
				PrevTopic:        turn.Topic,
				PrevTone:         turn.Tone,
				PsychPromptBlock: turn.PsychPromptBlock,
			})
			t.Logf("\n=== Turn 1 Injected LLM Prompt ===\n%s\n", prompt)
		}
	}

	t.Logf("Evolution Stage progression across 8 steps: %s", strings.Join(stages, " | "))
}
