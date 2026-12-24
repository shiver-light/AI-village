package needs

import (
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/personality"
)

// State represents 8 physiological and psychological needs as satisfaction levels in [0.0, 1.0].
// 0.0 = completely unsatisfied (urgent), 1.0 = completely satisfied.
type State struct {
	Hunger        float64 `json:"hunger"`
	Energy        float64 `json:"energy"`
	Social        float64 `json:"social"`
	Safety        float64 `json:"safety"`
	Comfort       float64 `json:"comfort"`
	Entertainment float64 `json:"entertainment"`
	Achievement   float64 `json:"achievement"`
	Solitude      float64 `json:"solitude"`
}

func DefaultState() State {
	return State{
		Hunger:        0.82,
		Energy:        0.88,
		Social:        0.70,
		Safety:        0.92,
		Comfort:       0.80,
		Entertainment: 0.72,
		Achievement:   0.65,
		Solitude:      0.75,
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
	s.Hunger = clamp(s.Hunger)
	s.Energy = clamp(s.Energy)
	s.Social = clamp(s.Social)
	s.Safety = clamp(s.Safety)
	s.Comfort = clamp(s.Comfort)
	s.Entertainment = clamp(s.Entertainment)
	s.Achievement = clamp(s.Achievement)
	s.Solitude = clamp(s.Solitude)
}

// UpdatePassive applies time-based decay/recovery over simSeconds.
func (s *State) UpdatePassive(
	simSeconds float64,
	rates config.BehaviorsConfig,
	traits personality.Traits,
	isSleeping bool,
	isResting bool,
	nearbyOthers int,
	isBadWeather bool,
	isIndoors bool,
) {
	hours := simSeconds / 3600.0
	if hours <= 0 {
		return
	}
	nr := rates.NeedsRates

	// Hunger always decays slowly (slower during sleep)
	hungerRate := nr.HungerDecayPerHour
	if isSleeping {
		hungerRate *= 0.45
	}
	s.Hunger -= hungerRate * hours

	// Energy
	if isSleeping {
		s.Energy += nr.EnergyRestoreSleepPerHour * hours
	} else if isResting {
		s.Energy += nr.EnergyRestoreRestPerHour * hours
	} else {
		s.Energy -= nr.EnergyDecayAwakePerHour * hours
	}

	// Social vs Solitude modulated by Extraversion & Independence
	if nearbyOthers > 0 {
		s.Social += (0.04 + 0.04*traits.Extraversion) * hours
		crowdFactor := float64(nearbyOthers) * (0.6 + 0.8*(1.0-traits.Extraversion) + 0.4*traits.Independence)
		s.Solitude -= nr.SolitudeDecayInCrowdPerHr * crowdFactor * hours
	} else {
		socialDecay := nr.SocialDecayPerHour * (0.5 + traits.Extraversion)
		s.Social -= socialDecay * hours
		s.Solitude += nr.SolitudeRestoreAlonePerHr * hours
	}

	// Comfort & Safety
	if isBadWeather && !isIndoors {
		s.Safety -= nr.SafetyDecayBadWeatherPerHr * hours
		s.Comfort -= nr.ComfortDecayPerHour * 2.5 * hours
	} else {
		if isIndoors {
			s.Safety += 0.05 * hours
			s.Comfort += 0.02 * hours
		} else {
			s.Comfort -= nr.ComfortDecayPerHour * hours
		}
	}

	s.Entertainment -= nr.EntertainmentDecayPerHour * hours
	s.Achievement -= nr.AchievementDecayPerHour * hours

	s.ClampAll()
}

// LowestNeed returns the name and satisfaction value of the most urgent need.
func (s State) LowestNeed() (string, float64) {
	type pair struct {
		k string
		v float64
	}
	all := []pair{
		{"hunger", s.Hunger},
		{"energy", s.Energy},
		{"social", s.Social},
		{"safety", s.Safety},
		{"comfort", s.Comfort},
		{"entertainment", s.Entertainment},
		{"achievement", s.Achievement},
		{"solitude", s.Solitude},
	}
	best := all[0]
	for _, p := range all[1:] {
		if p.v < best.v {
			best = p
		}
	}
	return best.k, best.v
}
