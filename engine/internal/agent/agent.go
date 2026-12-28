package agent

import (
	"math"

	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/emotion"
	"between-mountains/engine/internal/needs"
	"between-mountains/engine/internal/personality"
)

type HistoryEntry struct {
	WorldTime int64               `json:"world_time"`
	Action    behavior.ActionType `json:"action"`
	Target    string              `json:"target"`
	Reason    string              `json:"reason"`
	Status    behavior.Status     `json:"status"`
}

type Stats struct {
	ActionCount       int            `json:"action_count"`
	SleepSeconds      int64          `json:"sleep_seconds"`
	EatCount          int            `json:"eat_count"`
	WorkSeconds       int64          `json:"work_seconds"`
	VisitedLocations  map[string]int `json:"visited_locations"`
	FailedActions     int            `json:"failed_actions"`
	InitiatedCount    int            `json:"initiated_count"`
	InvitedCount      int            `json:"invited_count"`
	RejectedCount     int            `json:"rejected_count"`
	HelpedCount       int            `json:"helped_count"`
	HelpReceivedCount int            `json:"help_received_count"`
	SocialSeconds     int64          `json:"social_seconds"`
	LonelinessSum     float64        `json:"loneliness_sum"`
	LonelinessSamples int            `json:"loneliness_samples"`
}

type Agent struct {
	ID          string                     `json:"id"`
	Name        string                     `json:"name"`
	Age         int                        `json:"age"`
	Occupation  string                     `json:"occupation"`
	HomeID      string                     `json:"home_id"`
	WorkplaceID string                     `json:"workplace_id"`
	Schedule    config.CharacterSchedule   `json:"schedule"`
	Personality personality.Traits         `json:"personality"`
	Needs       needs.State                `json:"needs"`
	Emotions    emotion.State              `json:"emotions"`
	Appearance  config.CharacterAppearance `json:"appearance"`
	Likes       []string                   `json:"likes"`
	Dislikes    []string                   `json:"dislikes"`

	// Dynamic world state
	X               float64                    `json:"x"`
	Y               float64                    `json:"y"`
	FacingX         float64                    `json:"facing_x"`
	FacingY         float64                    `json:"facing_y"`
	Indoors         bool                       `json:"indoors"`
	BuildingID      string                     `json:"building_id,omitempty"`
	InteractionID   string                     `json:"interaction_id,omitempty"`
	SocialFatigue   float64                    `json:"social_fatigue"`
	SocialGoal      string                     `json:"social_goal,omitempty"`
	CurrentAction   *behavior.Action           `json:"current_action,omitempty"`
	NextPlan        string                     `json:"next_plan,omitempty"`
	LastDecisionAt  int64                      `json:"last_decision_at"`
	Cooldowns       map[behavior.ActionType]int64 `json:"cooldowns,omitempty"`
	History         []HistoryEntry             `json:"history,omitempty"`
	Stats           Stats                      `json:"stats"`

	// Profile provenance (instance isolation from AgentLibrary)
	SourceProfileID  string `json:"source_profile_id,omitempty"`
	ProfileVersion   int    `json:"profile_version,omitempty"`
	JoinedAtWorldSec int64  `json:"joined_at_world_sec,omitempty"`
}

func NewFromConfig(c config.CharacterConfig, startPos config.Point) *Agent {
	p := personality.Traits{
		Openness:          c.Personality.Openness,
		Conscientiousness: c.Personality.Conscientiousness,
		Extraversion:      c.Personality.Extraversion,
		Agreeableness:     c.Personality.Agreeableness,
		Neuroticism:       c.Personality.Neuroticism,
		Empathy:           c.Personality.Empathy,
		Jealousy:          c.Personality.Jealousy,
		Honesty:           c.Personality.Honesty,
		Ambition:          c.Personality.Ambition,
		SelfEsteem:        c.Personality.SelfEsteem,
		Curiosity:         c.Personality.Curiosity,
		Independence:      c.Personality.Independence,
	}
	p.Normalize()
	n := needs.DefaultState()
	e := emotion.BaselineFromPersonality(p)

	return &Agent{
		ID:          c.ID,
		Name:        c.Name,
		Age:         c.Age,
		Occupation:  c.Occupation,
		HomeID:      c.Home,
		WorkplaceID: c.Workplace,
		Schedule:    c.Schedule,
		Personality: p,
		Needs:       n,
		Emotions:    e,
		Appearance:  c.Appearance,
		Likes:       c.Likes,
		Dislikes:    c.Dislikes,
		X:           float64(startPos.X),
		Y:           float64(startPos.Y),
		FacingX:     0,
		FacingY:     1,
		Indoors:     true,
		BuildingID:  c.Home,
		Cooldowns:   make(map[behavior.ActionType]int64),
		Stats: Stats{
			VisitedLocations: make(map[string]int),
		},
	}
}

func (a *Agent) GridPos() config.Point {
	return config.Point{
		X: int(math.Round(a.X)),
		Y: int(math.Round(a.Y)),
	}
}

func (a *Agent) RecordHistory(entry HistoryEntry) {
	a.History = append(a.History, entry)
	if len(a.History) > 30 {
		a.History = a.History[len(a.History)-30:]
	}
}

// UpdatePositionFromPath interpolates the agent's position at worldTime along CurrentAction.Path.
// Returns true if the agent has arrived at the destination.
func (a *Agent) UpdatePositionFromPath(worldTime int64) bool {
	act := a.CurrentAction
	if act == nil || len(act.Path) == 0 {
		return true
	}
	if len(act.Path) == 1 {
		a.X = float64(act.Path[0].X)
		a.Y = float64(act.Path[0].Y)
		return true
	}
	if worldTime >= act.ArriveTime {
		last := act.Path[len(act.Path)-1]
		a.X = float64(last.X)
		a.Y = float64(last.Y)
		return true
	}
	elapsed := float64(worldTime - act.StartTime)
	if elapsed <= 0 {
		a.X = float64(act.Path[0].X)
		a.Y = float64(act.Path[0].Y)
		return false
	}

	acc := 0.0
	for i := 0; i < len(act.SegmentDurations); i++ {
		segDur := act.SegmentDurations[i]
		if elapsed <= acc+segDur || i == len(act.SegmentDurations)-1 {
			t := 0.0
			if segDur > 0 {
				t = (elapsed - acc) / segDur
			}
			if t < 0 {
				t = 0
			}
			if t > 1 {
				t = 1
			}
			p0 := act.Path[i]
			p1 := act.Path[i+1]
			a.X = float64(p0.X) + (float64(p1.X)-float64(p0.X))*t
			a.Y = float64(p0.Y) + (float64(p1.Y)-float64(p0.Y))*t
			dx := float64(p1.X - p0.X)
			dy := float64(p1.Y - p0.Y)
			if dx != 0 || dy != 0 {
				a.FacingX = dx
				a.FacingY = dy
			}
			return false
		}
		acc += segDur
	}
	return true
}
