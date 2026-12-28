package mobile

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/event"
)

type BuildingView struct {
	ID         string  `json:"id"`
	Name       string  `json:"name"`
	Type       string  `json:"type"`
	X          int     `json:"x"`
	Y          int     `json:"y"`
	W          int     `json:"w"`
	H          int     `json:"h"`
	DoorX      int     `json:"door_x"`
	DoorY      int     `json:"door_y"`
	Capacity   int     `json:"capacity"`
	Occupants  int     `json:"occupants"`
	Privacy    float64 `json:"privacy"`
}

type MapLayoutView struct {
	WorldID   string                `json:"world_id"`
	WorldName string                `json:"world_name"`
	Template  string                `json:"template"`
	Width     int                   `json:"width"`
	Height    int                   `json:"height"`
	Day       int                   `json:"day"`
	Phase     string                `json:"phase"`
	Weather   string                `json:"weather"`
	Buildings []BuildingView        `json:"buildings"`
	Landmarks []config.LandmarkConfig `json:"landmarks,omitempty"`
}

func inferTemplateStyle(worldID, worldName string) string {
	lower := strings.ToLower(worldID + " " + worldName)
	switch {
	case strings.Contains(lower, "island") || strings.Contains(lower, "海岛"):
		return "island"
	case strings.Contains(lower, "coliving") || strings.Contains(lower, "合租"):
		return "coliving"
	case strings.Contains(lower, "psych_lab") || strings.Contains(lower, "实验"):
		return "psych_lab"
	default:
		return "village"
	}
}

func buildingPrivacy(bType string) float64 {
	switch bType {
	case "house", "residential":
		return 0.90
	case "library", "clinic":
		return 0.60
	case "tea_house", "social":
		return 0.35
	default:
		return 0.20
	}
}

func (s *Session) GetMapLayoutJSON() (string, error) {
	s.mu.Lock()
	rt := s.rt
	s.mu.Unlock()
	if rt == nil || rt.Engine() == nil {
		return "", errors.New("world is not open")
	}
	eng := rt.Engine()
	ws := rt.GetWorldState()

	occ := make(map[string]int)
	for _, ag := range ws.Agents {
		if ag.Indoors && ag.BuildingID != "" {
			occ[ag.BuildingID]++
		}
	}

	blds := make([]BuildingView, 0, len(eng.Map.Buildings))
	for _, b := range eng.Map.Buildings {
		blds = append(blds, BuildingView{
			ID:        b.ID,
			Name:      b.Name,
			Type:      b.Type,
			X:         b.Position.X,
			Y:         b.Position.Y,
			W:         b.Footprint.W,
			H:         b.Footprint.H,
			DoorX:     b.Entrance.X,
			DoorY:     b.Entrance.Y,
			Capacity:  b.Capacity,
			Occupants: occ[b.ID],
			Privacy:   buildingPrivacy(b.Type),
		})
	}
	out := MapLayoutView{
		WorldID:   ws.WorldID,
		WorldName: ws.WorldName,
		Template:  inferTemplateStyle(ws.WorldID, ws.WorldName),
		Width:     eng.Map.Width,
		Height:    eng.Map.Height,
		Day:       ws.Day,
		Phase:     string(ws.Phase),
		Weather:   string(ws.Weather),
		Buildings: blds,
		Landmarks: eng.Cfg.Map.Landmarks,
	}
	raw, err := json.Marshal(out)
	return string(raw), err
}

type AgentObservationItem struct {
	ID              string                    `json:"id"`
	Name            string                    `json:"name"`
	Gender          string                    `json:"gender"`
	Age             int                       `json:"age"`
	Occupation      string                    `json:"occupation"`
	X               float64                   `json:"x"`
	Y               float64                   `json:"y"`
	Indoors         bool                      `json:"indoors"`
	BuildingID      string                    `json:"building_id"`
	ActionType      string                    `json:"action_type"`
	ActionTarget    string                    `json:"action_target"`
	ActionStatus    string                    `json:"action_status"`
	BehaviorVisual  string                    `json:"behavior_visual"`
	DominantEmotion string                    `json:"dominant_emotion"`
	Happiness       float64                   `json:"happiness"`
	Anxiety         float64                   `json:"anxiety"`
	Appearance      config.CharacterAppearance `json:"appearance"`
}

func mapBehaviorVisual(t behavior.ActionType, moving bool) string {
	if moving || t == behavior.ActionWalk || t == behavior.ActionWander || t == behavior.ActionGoToWork || t == behavior.ActionReturnHome || t == behavior.ActionExplore {
		return "walking"
	}
	switch t {
	case behavior.ActionSleep:
		return "sleeping"
	case behavior.ActionEat, behavior.ActionDrink:
		return "eating"
	case behavior.ActionWork, behavior.ActionFarm, behavior.ActionFish, behavior.ActionRead,
		behavior.ActionCreateDraft, behavior.ActionContinueProject, behavior.ActionReviseArtifact:
		return "working"
	case behavior.ActionRest, behavior.ActionSit, behavior.ActionObserve, behavior.ActionRelaxByRiver:
		return "resting"
	default:
		lower := strings.ToLower(string(t))
		if strings.Contains(lower, "group") {
			return "group"
		}
		if strings.Contains(lower, "private") || strings.Contains(lower, "intimacy") {
			return "private"
		}
		if strings.Contains(lower, "chat") || strings.Contains(lower, "talk") || strings.Contains(lower, "social") || strings.Contains(lower, "visit") {
			return "conversation"
		}
		return "resting"
	}
}

func (s *Session) GetAgentsObservationJSON() (string, error) {
	s.mu.Lock()
	rt := s.rt
	s.mu.Unlock()
	if rt == nil {
		return "", errors.New("world is not open")
	}
	eng := rt.Engine()
	ws := rt.GetWorldState()
	genderByID := make(map[string]string, len(eng.Cfg.Characters))
	for _, ch := range eng.Cfg.Characters {
		genderByID[ch.ID] = ch.Gender
	}
	out := make([]AgentObservationItem, 0, len(ws.Agents))
	for _, ag := range ws.Agents {
		actType := "idle"
		actTarget := ""
		actStatus := ""
		var vis string
		if ag.CurrentAction != nil {
			actType = string(ag.CurrentAction.Type)
			actTarget = ag.CurrentAction.Target
			actStatus = string(ag.CurrentAction.Status)
			vis = mapBehaviorVisual(ag.CurrentAction.Type, len(ag.CurrentAction.Path) > 0)
		} else {
			vis = mapBehaviorVisual("", false)
		}
		domEmo, _ := ag.Emotions.Dominant()
		out = append(out, AgentObservationItem{
			ID:              ag.ID,
			Name:            ag.Name,
			Gender:          genderByID[ag.ID],
			Age:             ag.Age,
			Occupation:      ag.Occupation,
			X:               ag.X,
			Y:               ag.Y,
			Indoors:         ag.Indoors,
			BuildingID:      ag.BuildingID,
			ActionType:      actType,
			ActionTarget:    actTarget,
			ActionStatus:    actStatus,
			BehaviorVisual:  vis,
			DominantEmotion: domEmo,
			Happiness:       ag.Emotions.Joy,
			Anxiety:         ag.Emotions.Anxiety,
			Appearance:      ag.Appearance,
		})
	}
	raw, err := json.Marshal(out)
	return string(raw), err
}

type LocationDetailItem struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Type         string   `json:"type"`
	Capacity     int      `json:"capacity"`
	Privacy      float64  `json:"privacy"`
	OccupantIDs  []string `json:"occupant_ids"`
	Occupants    []string `json:"occupants"`
	RecentEvents []string `json:"recent_events"`
}

func (s *Session) GetLocationDetailsJSON() (string, error) {
	s.mu.Lock()
	rt := s.rt
	s.mu.Unlock()
	if rt == nil || rt.Engine() == nil {
		return "", errors.New("world is not open")
	}
	eng := rt.Engine()
	ws := rt.GetWorldState()

	occIDs := make(map[string][]string)
	occNames := make(map[string][]string)
	for _, ag := range ws.Agents {
		locID := ag.BuildingID
		if locID == "" && ag.CurrentAction != nil {
			locID = ag.CurrentAction.Target
		}
		if locID != "" {
			occIDs[locID] = append(occIDs[locID], ag.ID)
			occNames[locID] = append(occNames[locID], ag.Name)
		}
	}

	locEvents := make(map[string][]string)
	for _, ev := range rt.GetEvents(120) {
		if ev.Location.Target != "" && len(locEvents[ev.Location.Target]) < 5 {
			locEvents[ev.Location.Target] = append(locEvents[ev.Location.Target], ev.Summary)
		}
	}

	out := make([]LocationDetailItem, 0, len(eng.Map.Buildings))
	for _, b := range eng.Map.Buildings {
		out = append(out, LocationDetailItem{
			ID:           b.ID,
			Name:         b.Name,
			Type:         b.Type,
			Capacity:     b.Capacity,
			Privacy:      buildingPrivacy(b.Type),
			OccupantIDs:  occIDs[b.ID],
			Occupants:    occNames[b.ID],
			RecentEvents: locEvents[b.ID],
		})
	}
	raw, err := json.Marshal(out)
	return string(raw), err
}

func classifyEventCategory(evType string) string {
	l := strings.ToLower(evType)
	switch {
	case strings.Contains(l, "romantic") || strings.Contains(l, "courtship") || strings.Contains(l, "intimacy") || strings.Contains(l, "psychsexual"):
		return "romantic"
	case strings.Contains(l, "conflict") || strings.Contains(l, "apology") || strings.Contains(l, "forgive"):
		return "conflict"
	case strings.Contains(l, "relationship") || strings.Contains(l, "trust") || strings.Contains(l, "friend"):
		return "relationship"
	case strings.Contains(l, "group"):
		return "group"
	case strings.Contains(l, "goal") || strings.Contains(l, "milestone"):
		return "growth"
	case strings.Contains(l, "interaction") || strings.Contains(l, "conversation") || strings.Contains(l, "chat"):
		return "social"
	case strings.Contains(l, "day") || strings.Contains(l, "weather"):
		return "world"
	default:
		return "daily"
	}
}

func (s *Session) GetEventsPaginatedJSON(offset int, limit int, actorFilter string, locationFilter string, categoryFilter string) (string, error) {
	s.mu.Lock()
	rt := s.rt
	s.mu.Unlock()
	if rt == nil {
		return "", errors.New("world is not open")
	}
	if limit <= 0 {
		limit = 30
	}
	var events []event.Event
	if rt.Store() != nil {
		if dbEvs, err := rt.Store().QueryEvents(rt.WorldID(), offset, limit*2, actorFilter, locationFilter); err == nil {
			events = dbEvs
		}
	}
	if len(events) == 0 {
		recent := rt.GetEvents(200)
		for i := len(recent) - 1; i >= 0; i-- {
			ev := recent[i]
			if actorFilter != "" {
				found := false
				for _, a := range ev.ActorIDs {
					if a == actorFilter {
						found = true
						break
					}
				}
				if !found {
					continue
				}
			}
			if locationFilter != "" && ev.Location.Target != locationFilter {
				continue
			}
			events = append(events, ev)
		}
	}

	var filtered []event.Event
	for _, ev := range events {
		if categoryFilter != "" && categoryFilter != "all" && classifyEventCategory(string(ev.EventType)) != categoryFilter {
			continue
		}
		filtered = append(filtered, ev)
		if len(filtered) >= limit {
			break
		}
	}
	raw, err := json.Marshal(filtered)
	return string(raw), err
}

type DailyChronicleView struct {
	Day               int      `json:"day"`
	TotalEvents       int      `json:"total_events"`
	Highlights        []string `json:"highlights"`
	RelationshipNotes []string `json:"relationship_notes"`
	ConflictNotes     []string `json:"conflict_notes"`
	GroupNotes        []string `json:"group_notes"`
	GoalNotes         []string `json:"goal_notes"`
}

func (s *Session) GetDailyChronicleJSON(day int) (string, error) {
	s.mu.Lock()
	rt := s.rt
	s.mu.Unlock()
	if rt == nil {
		return "", errors.New("world is not open")
	}
	if day <= 0 {
		day = rt.GetWorldState().Day
	}
	startSec := int64(day-1) * 86400
	endSec := int64(day) * 86400

	var dayEvents []event.Event
	if rt.Store() != nil {
		if evs, err := rt.Store().QueryEventsByTimeRange(rt.WorldID(), startSec, endSec); err == nil {
			dayEvents = evs
		}
	}
	if len(dayEvents) == 0 {
		for _, ev := range rt.GetEvents(500) {
			if ev.WorldTime >= startSec && ev.WorldTime < endSec {
				dayEvents = append(dayEvents, ev)
			}
		}
	}

	ch := DailyChronicleView{
		Day:         day,
		TotalEvents: len(dayEvents),
	}
	for _, ev := range dayEvents {
		cat := classifyEventCategory(string(ev.EventType))
		switch cat {
		case "relationship", "romantic":
			if len(ch.RelationshipNotes) < 8 {
				ch.RelationshipNotes = append(ch.RelationshipNotes, ev.Summary)
			}
		case "conflict":
			if len(ch.ConflictNotes) < 8 {
				ch.ConflictNotes = append(ch.ConflictNotes, ev.Summary)
			}
		case "group":
			if len(ch.GroupNotes) < 6 {
				ch.GroupNotes = append(ch.GroupNotes, ev.Summary)
			}
		case "growth":
			if len(ch.GoalNotes) < 6 {
				ch.GoalNotes = append(ch.GoalNotes, ev.Summary)
			}
		default:
			if len(ch.Highlights) < 8 && ev.Summary != "" {
				ch.Highlights = append(ch.Highlights, fmt.Sprintf("[%s] %s", ev.EventType, ev.Summary))
			}
		}
	}
	raw, err := json.Marshal(ch)
	return string(raw), err
}
