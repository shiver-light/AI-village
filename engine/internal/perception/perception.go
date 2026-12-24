package perception

import (
	"math"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/world"
)

type ObservableAgent struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	X          float64 `json:"x"`
	Y          float64 `json:"y"`
	Indoors    bool    `json:"indoors"`
	BuildingID string  `json:"building_id,omitempty"`
	ActionType string  `json:"action_type"`
	IsTalking  bool    `json:"is_talking"`
	IsArguing  bool    `json:"is_arguing"`
}

type Perception struct {
	ObserverID      string   `json:"observer_id"`
	VisibleAgents   []string `json:"visible_agents"`
	AudibleAgents   []string `json:"audible_agents"`
	NearbyEvents    []string `json:"nearby_events"`
	CurrentLocation string   `json:"current_location"`
	VisionRadius    float64  `json:"vision_radius"`
	UpdatedAt       int64    `json:"updated_at"`
}

// ComputePerception determines which agents an observer can see and hear,
// enforcing indoor/outdoor isolation, weather/night vision radius, and building occlusion.
func ComputePerception(
	observer ObservableAgent,
	all []ObservableAgent,
	m *world.Map,
	weather world.Weather,
	isNight bool,
	worldTime int64,
	cfg config.SocialConfig,
) Perception {
	pc := cfg.Social.Perception
	visRad := pc.VisionRadius
	if visRad <= 0 {
		visRad = 8
	}
	if isNight && pc.NightVisionRadius > 0 {
		visRad = math.Min(visRad, pc.NightVisionRadius)
	}
	if weather == world.WeatherRain && pc.RainVisionRadius > 0 {
		visRad = math.Min(visRad, pc.RainVisionRadius)
	}
	if weather == world.WeatherFog && pc.FogVisionRadius > 0 {
		visRad = math.Min(visRad, pc.FogVisionRadius)
	}

	hearRad := pc.HearingRadius
	if hearRad <= 0 {
		hearRad = 4
	}
	argHearRad := pc.ArgumentHearingRadius
	if argHearRad <= 0 {
		argHearRad = 8
	}

	loc := "outdoor"
	if observer.Indoors {
		loc = observer.BuildingID
	}

	p := Perception{
		ObserverID:      observer.ID,
		CurrentLocation: loc,
		VisionRadius:    visRad,
		UpdatedAt:       worldTime,
	}

	for _, other := range all {
		if other.ID == observer.ID {
			continue
		}
		// Indoor / outdoor isolation: cannot see or hear across building walls
		if observer.Indoors != other.Indoors {
			continue
		}
		if observer.Indoors && observer.BuildingID != other.BuildingID {
			continue
		}

		dx := other.X - observer.X
		dy := other.Y - observer.Y
		dist := math.Sqrt(dx*dx + dy*dy)

		if observer.Indoors {
			// Same building interior: visible and audible
			p.VisibleAgents = append(p.VisibleAgents, other.ID)
			p.AudibleAgents = append(p.AudibleAgents, other.ID)
			continue
		}

		if dist <= visRad && hasLineOfSight(observer.X, observer.Y, other.X, other.Y, m) {
			p.VisibleAgents = append(p.VisibleAgents, other.ID)
		}

		effectiveHear := hearRad
		if other.IsArguing {
			effectiveHear = argHearRad
		}
		if dist <= effectiveHear && hasLineOfSight(observer.X, observer.Y, other.X, other.Y, m) {
			p.AudibleAgents = append(p.AudibleAgents, other.ID)
		}
	}

	return p
}

// hasLineOfSight steps along the segment (x0,y0)->(x1,y1) and checks for building footprints.
func hasLineOfSight(x0, y0, x1, y1 float64, m *world.Map) bool {
	if m == nil {
		return true
	}
	dx := x1 - x0
	dy := y1 - y0
	dist := math.Sqrt(dx*dx + dy*dy)
	steps := int(math.Ceil(dist * 2.0))
	if steps <= 1 {
		return true
	}
	for i := 1; i < steps; i++ {
		t := float64(i) / float64(steps)
		gx := int(math.Round(x0 + dx*t))
		gy := int(math.Round(y0 + dy*t))
		if isInsideAnyBuilding(gx, gy, m) {
			return false
		}
	}
	return true
}

func isInsideAnyBuilding(x, y int, m *world.Map) bool {
	for _, b := range m.Buildings {
		if x >= b.Position.X && x < b.Position.X+b.Footprint.W &&
			y >= b.Position.Y && y < b.Position.Y+b.Footprint.H {
			return true
		}
	}
	return false
}
