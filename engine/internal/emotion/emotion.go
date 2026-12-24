package emotion

import (
	"between-mountains/engine/internal/needs"
	"between-mountains/engine/internal/personality"
)

// State represents 8 basic emotional dimensions in [0.0, 1.0].
type State struct {
	Joy        float64 `json:"joy"`
	Sadness    float64 `json:"sadness"`
	Anger      float64 `json:"anger"`
	Fear       float64 `json:"fear"`
	Anxiety    float64 `json:"anxiety"`
	Loneliness float64 `json:"loneliness"`
	Curiosity  float64 `json:"curiosity"`
	Calm       float64 `json:"calm"`
}

func BaselineFromPersonality(t personality.Traits) State {
	return State{
		Joy:        clamp(0.45 + 0.25*t.Extraversion - 0.20*t.Neuroticism),
		Sadness:    clamp(0.10 + 0.20*t.Neuroticism),
		Anger:      clamp(0.08 + 0.15*t.Neuroticism - 0.10*t.Agreeableness),
		Fear:       clamp(0.08 + 0.18*t.Neuroticism),
		Anxiety:    clamp(0.12 + 0.28*t.Neuroticism),
		Loneliness: clamp(0.12 + 0.15*t.Extraversion*(1.0-t.Independence)),
		Curiosity:  clamp(0.30 + 0.45*t.Curiosity),
		Calm:       clamp(0.55 - 0.25*t.Neuroticism + 0.15*t.Agreeableness),
	}
}

func clamp(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func (s *State) ClampAll() {
	s.Joy = clamp(s.Joy)
	s.Sadness = clamp(s.Sadness)
	s.Anger = clamp(s.Anger)
	s.Fear = clamp(s.Fear)
	s.Anxiety = clamp(s.Anxiety)
	s.Loneliness = clamp(s.Loneliness)
	s.Curiosity = clamp(s.Curiosity)
	s.Calm = clamp(s.Calm)
}

// Update evolves emotions toward personal baseline and reacts to needs/environment.
func (s *State) Update(simSeconds float64, recoveryRatePerHour float64, t personality.Traits, n needs.State, isBadWeather bool) {
	hours := simSeconds / 3600.0
	if hours <= 0 {
		return
	}
	base := BaselineFromPersonality(t)
	alpha := clamp(recoveryRatePerHour * hours)

	s.Joy += (base.Joy - s.Joy) * alpha
	s.Sadness += (base.Sadness - s.Sadness) * alpha
	s.Anger += (base.Anger - s.Anger) * alpha
	s.Fear += (base.Fear - s.Fear) * alpha
	s.Anxiety += (base.Anxiety - s.Anxiety) * alpha
	s.Loneliness += (base.Loneliness - s.Loneliness) * alpha
	s.Curiosity += (base.Curiosity - s.Curiosity) * alpha
	s.Calm += (base.Calm - s.Calm) * alpha

	// Need-driven nudges
	if n.Hunger < 0.25 || n.Energy < 0.20 {
		s.Anxiety += 0.12 * hours * (0.5 + t.Neuroticism)
		s.Joy -= 0.08 * hours
	}
	if n.Social < 0.25 && t.Extraversion > 0.4 {
		s.Loneliness += 0.18 * hours * t.Extraversion
	}
	if n.Safety < 0.4 || isBadWeather {
		s.Fear += 0.08 * hours * (0.5 + t.Neuroticism)
		s.Calm -= 0.06 * hours
	}
	if n.Hunger > 0.7 && n.Energy > 0.7 && n.Comfort > 0.7 {
		s.Joy += 0.06 * hours
		s.Calm += 0.06 * hours
	}

	s.ClampAll()
}

// Dominant returns the name and intensity of the strongest current emotion.
func (s State) Dominant() (string, float64) {
	type pair struct {
		name string
		val  float64
	}
	list := []pair{
		{"平静", s.Calm},
		{"快乐", s.Joy},
		{"好奇", s.Curiosity},
		{"孤独", s.Loneliness},
		{"焦虑", s.Anxiety},
		{"悲伤", s.Sadness},
		{"恐惧", s.Fear},
		{"愤怒", s.Anger},
	}
	best := list[0]
	for _, p := range list[1:] {
		if p.val > best.val {
			best = p
		}
	}
	return best.name, best.val
}
