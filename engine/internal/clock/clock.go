package clock

import (
	"fmt"
	"strconv"
	"strings"
)

type Season string

const (
	SeasonSpring Season = "spring"
	SeasonSummer Season = "summer"
	SeasonAutumn Season = "autumn"
	SeasonWinter Season = "winter"
)

type DayPhase string

const (
	PhaseDawn      DayPhase = "dawn"
	PhaseMorning   DayPhase = "morning"
	PhaseNoon      DayPhase = "noon"
	PhaseAfternoon DayPhase = "afternoon"
	PhaseDusk      DayPhase = "dusk"
	PhaseNight     DayPhase = "night"
)

type ScheduledEvent struct {
	ID         string
	TriggerSec int64
	Callback   func(worldTime int64)
}

// WorldClock manages simulated world time independently of real wall-clock time.
// WorldTime is measured in total simulated seconds since Day 1 00:00:00.
type WorldClock struct {
	WorldSeconds int64   `json:"world_seconds"` // Total seconds since Day 1 00:00:00
	FracSeconds  float64 `json:"frac_seconds"`
	TimeScale    float64 `json:"time_scale"`
	TickRate     int     `json:"tick_rate"`
	Paused       bool    `json:"paused"`

	events []ScheduledEvent
}

func NewWorldClock(startTime string, startDay int, timeScale float64, tickRate int, paused bool) (*WorldClock, error) {
	if startDay < 1 {
		startDay = 1
	}
	if tickRate <= 0 {
		tickRate = 10
	}
	secOfDay, err := parseHHMM(startTime)
	if err != nil {
		return nil, err
	}
	total := int64(startDay-1)*86400 + secOfDay
	return &WorldClock{
		WorldSeconds: total,
		TimeScale:    timeScale,
		TickRate:     tickRate,
		Paused:       paused,
	}, nil
}

func parseHHMM(s string) (int64, error) {
	parts := strings.Split(strings.TrimSpace(s), ":")
	if len(parts) != 2 {
		return 0, fmt.Errorf("invalid start_time %q, expected HH:MM", s)
	}
	h, err := strconv.Atoi(parts[0])
	if err != nil || h < 0 || h > 23 {
		return 0, fmt.Errorf("invalid hour in %q", s)
	}
	m, err := strconv.Atoi(parts[1])
	if err != nil || m < 0 || m > 59 {
		return 0, fmt.Errorf("invalid minute in %q", s)
	}
	return int64(h*3600 + m*60), nil
}

// Advance steps the clock by realDt seconds (clamped to avoid sleep-resume jumps).
// Returns the simulated delta seconds advanced during this step and whether a new day began.
func (c *WorldClock) Advance(realDt float64) (simDt float64, dayChanged bool) {
	if c.Paused || c.TimeScale <= 0 {
		return 0, false
	}
	// Clamp realDt so system sleep/resume does not cause huge jumps.
	if realDt > 0.5 {
		realDt = 0.5
	}
	if realDt <= 0 {
		return 0, false
	}
	return c.AdvanceSim(realDt * c.TimeScale)
}

// AdvanceSim advances the clock directly by simSeconds (used by headless fast simulation and stepping).
func (c *WorldClock) AdvanceSim(simSeconds float64) (simDt float64, dayChanged bool) {
	if simSeconds <= 0 {
		return 0, false
	}
	prevDay := c.Day()
	c.FracSeconds += simSeconds
	whole := int64(c.FracSeconds)
	if whole > 0 {
		c.WorldSeconds += whole
		c.FracSeconds -= float64(whole)
	}
	c.dispatchScheduled()
	return simSeconds, c.Day() > prevDay
}

func (c *WorldClock) SetPaused(p bool) {
	c.Paused = p
}

// SetTimeScale updates the speed multiplier without jumping WorldSeconds.
func (c *WorldClock) SetTimeScale(scale float64) {
	if scale < 0 {
		scale = 0
	}
	if scale == 0 {
		c.Paused = true
		c.TimeScale = 0
		return
	}
	c.TimeScale = scale
	c.Paused = false
}

func (c *WorldClock) Schedule(id string, triggerSec int64, cb func(int64)) {
	c.events = append(c.events, ScheduledEvent{
		ID:         id,
		TriggerSec: triggerSec,
		Callback:   cb,
	})
}

func (c *WorldClock) dispatchScheduled() {
	if len(c.events) == 0 {
		return
	}
	remaining := c.events[:0]
	for _, ev := range c.events {
		if c.WorldSeconds >= ev.TriggerSec {
			if ev.Callback != nil {
				ev.Callback(c.WorldSeconds)
			}
		} else {
			remaining = append(remaining, ev)
		}
	}
	c.events = remaining
}

func (c *WorldClock) Day() int {
	return int(c.WorldSeconds/86400) + 1
}

func (c *WorldClock) Month() int {
	return ((c.Day() - 1) / 30) % 12 + 1
}

func (c *WorldClock) Year() int {
	return (c.Day()-1)/360 + 1
}

func (c *WorldClock) DayOfMonth() int {
	return (c.Day()-1)%30 + 1
}

func (c *WorldClock) Season() Season {
	m := c.Month()
	switch {
	case m >= 1 && m <= 3:
		return SeasonSpring
	case m >= 4 && m <= 6:
		return SeasonSummer
	case m >= 7 && m <= 9:
		return SeasonAutumn
	default:
		return SeasonWinter
	}
}

func (c *WorldClock) SecondOfDay() int {
	return int(c.WorldSeconds % 86400)
}

func (c *WorldClock) Hour() int {
	return c.SecondOfDay() / 3600
}

func (c *WorldClock) Minute() int {
	return (c.SecondOfDay() % 3600) / 60
}

func (c *WorldClock) Second() int {
	return c.SecondOfDay() % 60
}

func (c *WorldClock) FormattedTime() string {
	return fmt.Sprintf("%02d:%02d", c.Hour(), c.Minute())
}

func (c *WorldClock) FormattedDate() string {
	return fmt.Sprintf("第%d年 %d月%d日", c.Year(), c.Month(), c.DayOfMonth())
}

func (c *WorldClock) Phase() DayPhase {
	h := c.Hour()
	switch {
	case h >= 5 && h < 7:
		return PhaseDawn
	case h >= 7 && h < 11:
		return PhaseMorning
	case h >= 11 && h < 14:
		return PhaseNoon
	case h >= 14 && h < 17:
		return PhaseAfternoon
	case h >= 17 && h < 19:
		return PhaseDusk
	default:
		return PhaseNight
	}
}

func (c *WorldClock) IsNight() bool {
	h := c.Hour()
	return h >= 19 || h < 5
}
