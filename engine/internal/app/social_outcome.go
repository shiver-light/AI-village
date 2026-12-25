package app

import (
	"math"

	"between-mountains/engine/internal/agent"
	"between-mountains/engine/internal/interaction"
)

// A later friendly turn cannot erase an earlier insult.
func outcomeTone(in *interaction.Interaction) interaction.Tone {
	rank := func(t interaction.Tone) int {
		switch t {
		case interaction.ToneAngry, interaction.ToneCritical:
			return 4
		case interaction.ToneImpatient:
			return 3
		case interaction.ToneDistant:
			return 2
		case interaction.ToneAwkward:
			return 1
		}
		return 0
	}
	tone := in.Tone
	for _, turn := range in.Turns {
		if rank(turn.Tone) > rank(tone) {
			tone = turn.Tone
		}
	}
	return tone
}

// Evaluate from the observer's needs before giving social rewards.
// Familiarity grows through contact, even when the experience is unpleasant.
func contactQuality(in *interaction.Interaction, t interaction.Tone, a *agent.Agent, conflict bool) float64 {
	if conflict {
		return -1
	}
	switch t {
	case interaction.ToneDistant:
		return -0.25
	case interaction.ToneImpatient:
		return -0.65
	case interaction.ToneAwkward:
		return -0.08
	}
	switch in.Type {
	case interaction.TypeHelp, interaction.TypeComfort, interaction.TypeApologize:
		return 1
	case interaction.TypeGreeting:
		return 0.12
	}
	value := 0.22
	switch t {
	case interaction.ToneNeutral, "":
		value = 0
	case interaction.ToneEnthusiastic, interaction.ToneSupportive:
		value = 0.38
	}
	pressure := math.Max(0, 0.55-a.Needs.Solitude) + math.Max(0, a.SocialFatigue-0.35)
	return math.Max(-1, value-pressure*(1.3-a.Personality.Extraversion))
}
