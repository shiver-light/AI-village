package behavior

import (
	"fmt"
	"math"
	"math/rand"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/emotion"
	"between-mountains/engine/internal/needs"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/world"
)

type ActionType string

const (
	ActionIdle          ActionType = "Idle"
	ActionWakeUp        ActionType = "WakeUp"
	ActionSleep         ActionType = "Sleep"
	ActionEat           ActionType = "Eat"
	ActionDrink         ActionType = "Drink"
	ActionWalk          ActionType = "Walk"
	ActionWork          ActionType = "Work"
	ActionRest          ActionType = "Rest"
	ActionSit           ActionType = "Sit"
	ActionWander        ActionType = "Wander"
	ActionVisitTeaHouse ActionType = "VisitTeaHouse"
	ActionVisitMarket   ActionType = "VisitMarket"
	ActionVisitLibrary  ActionType = "VisitLibrary"
	ActionVisitSquare   ActionType = "VisitSquare"
	ActionReturnHome    ActionType = "ReturnHome"
	ActionGoToWork      ActionType = "GoToWork"
	ActionFarm          ActionType = "Farm"
	ActionFish          ActionType = "Fish"
	ActionRead          ActionType = "Read"
	ActionObserve       ActionType = "Observe"
	ActionRelaxByRiver  ActionType = "RelaxByRiver"
	ActionExplore       ActionType = "Explore"
	ActionWait          ActionType = "Wait"
	ActionSeekShelter   ActionType = "SeekShelter"

	// Phase 3.6A Goal & Artifact Actions
	ActionCollectMaterial   ActionType = "CollectMaterial"
	ActionRecordObservation ActionType = "RecordObservation"
	ActionCreateDraft       ActionType = "CreateDraft"
	ActionContinueProject   ActionType = "ContinueProject"
	ActionReviseArtifact    ActionType = "ReviseArtifact"
	ActionOrganizeMaterial  ActionType = "OrganizeMaterial"
	ActionReviewProject     ActionType = "ReviewProject"
	ActionPracticeActivity  ActionType = "PracticeActivity"

	// Phase 3 Social Actions
	ActionApproach         ActionType = "Approach"
	ActionGreet            ActionType = "Greet"
	ActionSmallTalk        ActionType = "SmallTalk"
	ActionWalkTogether     ActionType = "WalkTogether"
	ActionDrinkTeaTogether ActionType = "DrinkTeaTogether"
	ActionHelp             ActionType = "Help"
	ActionComfort          ActionType = "Comfort"
	ActionArgue            ActionType = "Argue"
	ActionApologize        ActionType = "Apologize"
	ActionExpressInterest  ActionType = "ExpressInterest"
	ActionAvoid            ActionType = "Avoid"
	ActionVisitHome        ActionType = "VisitHome"
	ActionLeaveHome        ActionType = "LeaveHome"

	// Phase 3.8 Psychosexual Behavior Mapping Actions (decoupled from romantic courtship)
	ActionPsychPrivateMoment    ActionType = "PsychPrivateMoment"
	ActionPsychFlirtProbe       ActionType = "PsychFlirtProbe"
	ActionPsychIntimateInvite   ActionType = "PsychIntimateInvite"
	ActionPsychBoundaryWithdraw ActionType = "PsychBoundaryWithdraw"
	ActionPsychVoyeurObserve    ActionType = "PsychVoyeurObserve"
)

// IsPsychsexualAction reports whether t is a mapped Psychosexual behavior action.
func IsPsychsexualAction(t ActionType) bool {
	switch t {
	case ActionPsychPrivateMoment, ActionPsychFlirtProbe, ActionPsychIntimateInvite,
		ActionPsychBoundaryWithdraw, ActionPsychVoyeurObserve:
		return true
	default:
		return false
	}
}

type Status string

const (
	StatusPending   Status = "Pending"
	StatusRunning   Status = "Running"
	StatusCompleted Status = "Completed"
	StatusCancelled Status = "Cancelled"
	StatusFailed    Status = "Failed"
)

type Action struct {
	ActionID          string         `json:"action_id"`
	AgentID           string         `json:"agent_id"`
	Type              ActionType     `json:"type"`
	Target            string         `json:"target"`
	TargetPoint       config.Point   `json:"target_point"`
	StartTime         int64          `json:"start_time"`
	ArriveTime        int64          `json:"arrive_time"`
	EndTime           int64          `json:"end_time"`
	Priority          float64        `json:"priority"`
	Status            Status         `json:"status"`
	Interruptible     bool           `json:"interruptible"`
	Reason            string         `json:"reason"`
	Path              []config.Point `json:"path,omitempty"`
	SegmentDurations  []float64      `json:"segment_durations,omitempty"`
	Speed             float64        `json:"speed"`
	EntersBuilding    bool           `json:"enters_building"`
	BuildingID        string         `json:"building_id,omitempty"`
	TaskID            string         `json:"task_id,omitempty"`
	GoalID            string         `json:"goal_id,omitempty"`
	TargetAgentID     string         `json:"target_agent_id,omitempty"`
	PsychCausalID     string         `json:"psych_causal_id,omitempty"`
	PsychIntent       string         `json:"psych_intent,omitempty"`
	PsychSubType      string         `json:"psych_sub_type,omitempty"`
	MotivationSource  string         `json:"motivation_source,omitempty"`
}

type EvalContext struct {
	AgentID      string
	HomeID       string
	WorkplaceID  string
	Occupation   string
	Schedule     config.CharacterSchedule
	Personality  personality.Traits
	Needs        needs.State
	Emotions     emotion.State
	Pos          config.Point
	CurrentAct   *Action
	Hour         int
	IsNight      bool
	Weather      world.Weather
	WorldTime    int64
	Cooldowns    map[ActionType]int64
	Map          *world.Map
	BehaviorsCfg config.BehaviorsConfig
	RNG          *rand.Rand
}

type Candidate struct {
	Type           ActionType
	Target         string
	TargetPoint    config.Point
	DurationSec    int64
	Priority       float64
	Score          float64
	Interruptible  bool
	Reason         string
	EntersBuilding bool
	BuildingID     string
	TaskID           string
	GoalID           string
	TargetAgentID    string
	PsychCausalID    string
	PsychIntent      string
	PsychSubType     string
	MotivationSource string
}

func dist(a, b config.Point) float64 {
	dx := float64(a.X - b.X)
	dy := float64(a.Y - b.Y)
	return math.Sqrt(dx*dx + dy*dy)
}

func distPenalty(a, b config.Point) float64 {
	return math.Min(0.35, dist(a, b)/120.0)
}

func isWorkHour(h int, s config.CharacterSchedule) bool {
	if s.WorkStart <= s.WorkEnd {
		return h >= s.WorkStart && h < s.WorkEnd
	}
	return h >= s.WorkStart || h < s.WorkEnd
}

func isSleepHour(h int, s config.CharacterSchedule) bool {
	if s.SleepHour < s.WakeHour {
		return h >= s.SleepHour && h < s.WakeHour
	}
	return h >= s.SleepHour || h < s.WakeHour
}

// EvaluateCandidates scores all valid behaviors using Utility AI.
func EvaluateCandidates(ctx EvalContext) []Candidate {
	var list []Candidate
	n := ctx.Needs
	p := ctx.Personality
	e := ctx.Emotions
	h := ctx.Hour
	isBadWeather := ctx.Weather == world.WeatherRain

	add := func(c Candidate) {
		if until, ok := ctx.Cooldowns[c.Type]; ok && ctx.WorldTime < until {
			return
		}
		// Inertia bonus to prevent action oscillation
		if ctx.CurrentAct != nil && ctx.CurrentAct.Status == StatusRunning && ctx.CurrentAct.Type == c.Type {
			c.Score += ctx.BehaviorsCfg.Decision.InertiaBonus
		}
		// Small reproducible noise
		if ctx.RNG != nil && ctx.BehaviorsCfg.Decision.NoiseAmplitude > 0 {
			c.Score += (ctx.RNG.Float64()*2 - 1) * ctx.BehaviorsCfg.Decision.NoiseAmplitude
		}
		list = append(list, c)
	}

	homeTarget, hasHome := ctx.Map.GetTarget(ctx.HomeID)
	workTarget, hasWork := ctx.Map.GetTarget(ctx.WorkplaceID)

	// 1. Sleep (at home)
	if hasHome {
		sleepScore := (1.0 - n.Energy) * 1.45
		if isSleepHour(h, ctx.Schedule) {
			sleepScore += 0.55
		} else if n.Energy > 0.55 {
			sleepScore -= 0.45
		}
		if n.Energy < 0.22 {
			sleepScore += 0.70
		}
		if sleepScore > 0.15 {
			dur := int64(21600) // ~6 hours max sleep chunk
			if !isSleepHour(h, ctx.Schedule) {
				dur = 7200
			}
			add(Candidate{
				Type:           ActionSleep,
				Target:         homeTarget.ID,
				TargetPoint:    homeTarget.Entrance,
				DurationSec:    dur,
				Priority:       0.95,
				Score:          sleepScore - distPenalty(ctx.Pos, homeTarget.Entrance)*0.4,
				Interruptible:  n.Energy > 0.35,
				Reason:         "夜深或精力不足，回家休息睡眠",
				EntersBuilding: true,
				BuildingID:     homeTarget.ID,
			})
		}
	}

	// 2. Eat (at home or tea_house/market)
	{
		eatScore := (1.0 - n.Hunger) * 1.50
		if h == 7 || h == 12 || h == 18 {
			eatScore += 0.25
		}
		if n.Hunger < 0.25 {
			eatScore += 0.65
		}
		if eatScore > 0.20 {
			target := homeTarget
			enters := true
			bID := homeTarget.ID
			reason := "感到饥饿，回家用餐"
			if tea, ok := ctx.Map.GetTarget("tea_house"); ok && !isSleepHour(h, ctx.Schedule) && p.Extraversion > 0.55 && dist(ctx.Pos, tea.Entrance) < dist(ctx.Pos, homeTarget.Entrance) {
				target = tea
				bID = tea.ID
				reason = "感到饥饿，前往茶馆用点茶点"
			}
			if hasHome || bID != "" {
				add(Candidate{
					Type:           ActionEat,
					Target:         target.ID,
					TargetPoint:    target.Entrance,
					DurationSec:    1800,
					Priority:       0.90,
					Score:          eatScore - distPenalty(ctx.Pos, target.Entrance)*0.5,
					Interruptible:  n.Hunger > 0.20,
					Reason:         reason,
					EntersBuilding: enters,
					BuildingID:     bID,
				})
			}
		}
	}

	// 3. Drink (at tea_house or home)
	if tea, ok := ctx.Map.GetTarget("tea_house"); ok && !ctx.IsNight {
		drinkScore := (1.0-n.Hunger)*0.45 + (1.0-n.Comfort)*0.35 + p.Extraversion*0.18
		add(Candidate{
			Type:           ActionDrink,
			Target:         tea.ID,
			TargetPoint:    tea.Entrance,
			DurationSec:    1200,
			Priority:       0.50,
			Score:          drinkScore - distPenalty(ctx.Pos, tea.Entrance),
			Interruptible:  true,
			Reason:         "去山间茶馆喝茶解渴",
			EntersBuilding: true,
			BuildingID:     tea.ID,
		})
	}

	// 4. SeekShelter in rain
	if isBadWeather {
		shelterTarget := homeTarget
		if tea, ok := ctx.Map.GetTarget("tea_house"); ok && dist(ctx.Pos, tea.Entrance) < dist(ctx.Pos, homeTarget.Entrance) {
			shelterTarget = tea
		}
		if shelterTarget.ID != "" {
			add(Candidate{
				Type:           ActionSeekShelter,
				Target:         shelterTarget.ID,
				TargetPoint:    shelterTarget.Entrance,
				DurationSec:    2400,
				Priority:       0.85,
				Score:          0.78 + (1.0-n.Safety)*0.6 + e.Fear*0.3 - distPenalty(ctx.Pos, shelterTarget.Entrance)*0.5,
				Interruptible:  true,
				Reason:         "山间降雨，寻找屋檐避雨",
				EntersBuilding: true,
				BuildingID:     shelterTarget.ID,
			})
		}
	}

	// 5. Work / GoToWork / Farm / Fish (based on occupation and schedule)
	if hasWork && !isSleepHour(h, ctx.Schedule) && n.Energy > 0.25 && n.Hunger > 0.22 {
		workScore := 0.30 + p.Conscientiousness*0.42 + p.Ambition*0.18 + (1.0-n.Achievement)*0.45
		if isWorkHour(h, ctx.Schedule) {
			workScore += 0.45
		} else {
			workScore -= 0.30
		}
		if isBadWeather && workTarget.Kind == "landmark" {
			workScore -= 0.35
		}
		actType := ActionWork
		reason := fmt.Sprintf("前往%s工作", workTarget.Name)
		enters := workTarget.Kind == "building"
		bID := ""
		if enters {
			bID = workTarget.ID
		}
		if workTarget.ID == "farm_east_1" || workTarget.ID == "farm_east_2" {
			actType = ActionFarm
			reason = fmt.Sprintf("前往%s耕作照料作物", workTarget.Name)
		} else if ctx.Occupation == "渔夫" {
			actType = ActionFish
			reason = "前往南溪垂钓"
		}
		pt := workTarget.Entrance
		if len(workTarget.InteractionPoints) > 0 && ctx.RNG != nil {
			pt = workTarget.InteractionPoints[ctx.RNG.Intn(len(workTarget.InteractionPoints))]
		}
		add(Candidate{
			Type:           actType,
			Target:         workTarget.ID,
			TargetPoint:    pt,
			DurationSec:    5400,
			Priority:       0.72,
			Score:          workScore - distPenalty(ctx.Pos, pt)*0.5,
			Interruptible:  true,
			Reason:         reason,
			EntersBuilding: enters,
			BuildingID:     bID,
		})
	}

	// 6. VisitTeaHouse (social & comfort)
	if tea, ok := ctx.Map.GetTarget("tea_house"); ok && !isSleepHour(h, ctx.Schedule) {
		score := (1.0-n.Social)*0.55*p.Extraversion + (1.0-n.Comfort)*0.35 + e.Loneliness*0.35
		add(Candidate{
			Type:           ActionVisitTeaHouse,
			Target:         tea.ID,
			TargetPoint:    tea.Entrance,
			DurationSec:    2700,
			Priority:       0.55,
			Score:          score - distPenalty(ctx.Pos, tea.Entrance),
			Interruptible:  true,
			Reason:         "想与人聊聊天，前往山间茶馆",
			EntersBuilding: true,
			BuildingID:     tea.ID,
		})
	}

	// 7. VisitMarket (social & entertainment)
	if mkt, ok := ctx.Map.GetTarget("market"); ok && h >= 7 && h <= 18 && !isBadWeather {
		score := (1.0-n.Social)*0.45*p.Extraversion + (1.0-n.Entertainment)*0.35 + p.Curiosity*0.15
		add(Candidate{
			Type:           ActionVisitMarket,
			Target:         mkt.ID,
			TargetPoint:    mkt.Entrance,
			DurationSec:    2400,
			Priority:       0.52,
			Score:          score - distPenalty(ctx.Pos, mkt.Entrance),
			Interruptible:  true,
			Reason:         "去村口集市逛逛看看",
			EntersBuilding: true,
			BuildingID:     mkt.ID,
		})
	}

	// 8. VisitLibrary / Read
	if lib, ok := ctx.Map.GetTarget("library"); ok && h >= 8 && h <= 21 {
		score := p.Openness*0.30 + p.Curiosity*0.28 + (1.0-n.Entertainment)*0.35 + (1.0-n.Solitude)*0.25*(1.0-p.Extraversion)
		actType := ActionVisitLibrary
		if p.Openness > 0.7 {
			actType = ActionRead
		}
		add(Candidate{
			Type:           actType,
			Target:         lib.ID,
			TargetPoint:    lib.Entrance,
			DurationSec:    3000,
			Priority:       0.50,
			Score:          score - distPenalty(ctx.Pos, lib.Entrance),
			Interruptible:  true,
			Reason:         "前往青瓦书屋静静阅读",
			EntersBuilding: true,
			BuildingID:     lib.ID,
		})
	}

	// 9. VisitSquare / Observe
	if sq, ok := ctx.Map.GetTarget("square"); ok && !ctx.IsNight && !isBadWeather {
		score := (1.0-n.Social)*0.45 + p.Extraversion*0.25 + (1.0-n.Entertainment)*0.20
		pt := sq.Entrance
		if len(sq.InteractionPoints) > 0 && ctx.RNG != nil {
			pt = sq.InteractionPoints[ctx.RNG.Intn(len(sq.InteractionPoints))]
		}
		actType := ActionVisitSquare
		if p.Independence > 0.7 {
			actType = ActionObserve
		}
		add(Candidate{
			Type:          actType,
			Target:        sq.ID,
			TargetPoint:   pt,
			DurationSec:   2100,
			Priority:      0.48,
			Score:         score - distPenalty(ctx.Pos, pt),
			Interruptible: true,
			Reason:        "在村中广场散步观察往来行人",
		})
	}

	// 10. RelaxByRiver (solitude, calm, independence)
	if riv, ok := ctx.Map.GetTarget("riverside_rest"); ok && !ctx.IsNight && !isBadWeather {
		score := (1.0-n.Solitude)*0.55*p.Independence + (1.0-n.Comfort)*0.35 + (1.0-e.Calm)*0.25
		pt := riv.Entrance
		if len(riv.InteractionPoints) > 0 && ctx.RNG != nil {
			pt = riv.InteractionPoints[ctx.RNG.Intn(len(riv.InteractionPoints))]
		}
		add(Candidate{
			Type:          ActionRelaxByRiver,
			Target:        riv.ID,
			TargetPoint:   pt,
			DurationSec:   2400,
			Priority:      0.48,
			Score:         score - distPenalty(ctx.Pos, pt)*0.7,
			Interruptible: true,
			Reason:        "独自到南溪柳岸听水放松",
		})
	}

	// 11. Explore forest (curiosity & openness)
	if fst, ok := ctx.Map.GetTarget("forest_north"); ok && !ctx.IsNight && !isBadWeather {
		score := p.Curiosity*0.42 + p.Openness*0.25 + (1.0-n.Solitude)*0.25*p.Independence + e.Curiosity*0.20
		pt := fst.Entrance
		if len(fst.InteractionPoints) > 0 && ctx.RNG != nil {
			pt = fst.InteractionPoints[ctx.RNG.Intn(len(fst.InteractionPoints))]
		}
		add(Candidate{
			Type:          ActionExplore,
			Target:        fst.ID,
			TargetPoint:   pt,
			DurationSec:   2700,
			Priority:      0.46,
			Score:         score - distPenalty(ctx.Pos, pt)*0.7,
			Interruptible: true,
			Reason:        "对北岭山林感到好奇，前去探幽",
		})
	}

	// 12. Sit on a bench
	if len(ctx.Map.Benches) > 0 && !ctx.IsNight && !isBadWeather {
		var bestBench config.BenchConfig
		bestD := 9999.0
		for _, bn := range ctx.Map.Benches {
			d := dist(ctx.Pos, bn.Position)
			if d < bestD {
				bestD = d
				bestBench = bn
			}
		}
		score := (1.0-n.Energy)*0.45 + (1.0-n.Comfort)*0.30
		add(Candidate{
			Type:          ActionSit,
			Target:        bestBench.ID,
			TargetPoint:   bestBench.Position,
			DurationSec:   1500,
			Priority:      0.44,
			Score:         score - distPenalty(ctx.Pos, bestBench.Position),
			Interruptible: true,
			Reason:        fmt.Sprintf("在%s小坐歇息", bestBench.Name),
		})
	}

	// 13. Rest / ReturnHome
	if hasHome {
		score := (1.0-n.Energy)*0.55 + (1.0-n.Solitude)*0.30*(1.0-p.Extraversion) + (1.0-n.Comfort)*0.30
		if ctx.IsNight {
			score += 0.25
		}
		add(Candidate{
			Type:           ActionRest,
			Target:         homeTarget.ID,
			TargetPoint:    homeTarget.Entrance,
			DurationSec:    2400,
			Priority:       0.60,
			Score:          score - distPenalty(ctx.Pos, homeTarget.Entrance)*0.6,
			Interruptible:  true,
			Reason:         "返回家中静静休整",
			EntersBuilding: true,
			BuildingID:     homeTarget.ID,
		})
	}

	// 14. Wander fallback (always available)
	{
		pt := ctx.Pos
		if ctx.RNG != nil {
			for tries := 0; tries < 10; tries++ {
				nx := ctx.Pos.X + ctx.RNG.Intn(13) - 6
				ny := ctx.Pos.Y + ctx.RNG.Intn(13) - 6
				if ctx.Map.IsWalkable(nx, ny) {
					pt = config.Point{X: nx, Y: ny}
					break
				}
			}
		}
		add(Candidate{
			Type:          ActionWander,
			Target:        "village",
			TargetPoint:   pt,
			DurationSec:   900,
			Priority:      0.20,
			Score:         0.22 + p.Curiosity*0.10,
			Interruptible: true,
			Reason:        "在村中随意漫步",
		})
	}

	return list
}

func ChooseBest(candidates []Candidate) (Candidate, bool) {
	if len(candidates) == 0 {
		return Candidate{}, false
	}
	best := candidates[0]
	for _, c := range candidates[1:] {
		if c.Score > best.Score {
			best = c
		}
	}
	return best, true
}

// DecisionBreakdown records the Utility AI contribution breakdown for an evaluated candidate.
type DecisionBreakdown struct {
	ActionType              ActionType `json:"action_type"`
	Target                  string     `json:"target"`
	Feasible                bool       `json:"feasible"`
	NeedContribution        float64    `json:"need_contribution"`
	PersonalityContribution float64    `json:"personality_contribution"`
	EmotionContribution     float64    `json:"emotion_contribution"`
	PsychologyContribution  float64    `json:"psychology_contribution"`
	HabitContribution       float64    `json:"habit_contribution"`
	ContextContribution     float64    `json:"context_contribution"`
	FinalUtility            float64    `json:"final_utility"`
	Selected                bool       `json:"selected"`
	Reason                  string     `json:"reason"`
}

// BuildDecisionBreakdown computes an interpretable breakdown for candidates without consuming RNG.
func BuildDecisionBreakdown(ctx EvalContext, candidates []Candidate, selected ActionType, psychBiases, habitBiases map[ActionType]float64) []DecisionBreakdown {
	out := make([]DecisionBreakdown, 0, len(candidates))
	for _, c := range candidates {
		pb := psychBiases[c.Type]
		hb := habitBiases[c.Type]
		needC := (1.0 - ctx.Needs.Energy) * 0.25
		if c.Type == ActionEat || c.Type == ActionDrink {
			needC = (1.0 - ctx.Needs.Hunger) * 0.85
		} else if c.Type == ActionSleep {
			needC = (1.0 - ctx.Needs.Energy) * 0.85
		} else if c.Type == ActionVisitTeaHouse || c.Type == ActionVisitMarket || c.Type == ActionVisitSquare {
			needC = (1.0 - ctx.Needs.Social) * 0.65
		} else if c.Type == ActionWork || c.Type == ActionFarm || c.Type == ActionFish || c.Type == ActionGoToWork {
			needC = (1.0 - ctx.Needs.Achievement) * 0.45
		}
		persC := (ctx.Personality.Conscientiousness*0.15 + ctx.Personality.Extraversion*0.10 + ctx.Personality.Curiosity*0.10)
		emoC := (ctx.Emotions.Loneliness*0.15 + ctx.Emotions.Curiosity*0.10 - ctx.Emotions.Anxiety*0.10)
		ctxC := c.Score - pb - hb - needC - persC - emoC
		out = append(out, DecisionBreakdown{
			ActionType:              c.Type,
			Target:                  c.Target,
			Feasible:                true,
			NeedContribution:        needC,
			PersonalityContribution: persC,
			EmotionContribution:     emoC,
			PsychologyContribution:  pb,
			HabitContribution:       hb,
			ContextContribution:     ctxC,
			FinalUtility:            c.Score,
			Selected:                c.Type == selected,
			Reason:                  c.Reason,
		})
	}
	return out
}

// ApplyCompletionEffects updates needs and emotions when an action finishes.
func ApplyCompletionEffects(actType ActionType, n *needs.State, e *emotion.State, p personality.Traits) {
	switch actType {
	case ActionSleep:
		n.Energy = math.Min(1.0, n.Energy+0.45)
		n.Comfort = math.Min(1.0, n.Comfort+0.25)
		n.Safety = math.Min(1.0, n.Safety+0.20)
		e.Calm = math.Min(1.0, e.Calm+0.15)
	case ActionEat:
		n.Hunger = math.Min(1.0, n.Hunger+0.58)
		n.Comfort = math.Min(1.0, n.Comfort+0.15)
		e.Joy = math.Min(1.0, e.Joy+0.08)
	case ActionDrink:
		n.Hunger = math.Min(1.0, n.Hunger+0.18)
		n.Comfort = math.Min(1.0, n.Comfort+0.18)
		n.Social = math.Min(1.0, n.Social+0.12)
	case ActionWork, ActionGoToWork, ActionFarm, ActionFish:
		n.Achievement = math.Min(1.0, n.Achievement+0.35)
		n.Energy = math.Max(0.0, n.Energy-0.12)
		e.Joy = math.Min(1.0, e.Joy+0.10*p.Conscientiousness)
	case ActionRest, ActionSit, ActionReturnHome, ActionSeekShelter:
		n.Energy = math.Min(1.0, n.Energy+0.18)
		n.Comfort = math.Min(1.0, n.Comfort+0.22)
		n.Safety = math.Min(1.0, n.Safety+0.18)
		e.Calm = math.Min(1.0, e.Calm+0.10)
	case ActionVisitTeaHouse, ActionVisitMarket, ActionVisitSquare:
		n.Social = math.Min(1.0, n.Social+0.32)
		n.Entertainment = math.Min(1.0, n.Entertainment+0.24)
		e.Loneliness = math.Max(0.0, e.Loneliness-0.18)
		e.Joy = math.Min(1.0, e.Joy+0.10*p.Extraversion)
	case ActionVisitLibrary, ActionRead:
		n.Entertainment = math.Min(1.0, n.Entertainment+0.28)
		n.Solitude = math.Min(1.0, n.Solitude+0.18)
		n.Achievement = math.Min(1.0, n.Achievement+0.12)
		e.Curiosity = math.Min(1.0, e.Curiosity+0.10)
	case ActionRelaxByRiver, ActionExplore, ActionObserve, ActionWander:
		n.Comfort = math.Min(1.0, n.Comfort+0.18)
		n.Entertainment = math.Min(1.0, n.Entertainment+0.18)
		n.Solitude = math.Min(1.0, n.Solitude+0.20)
		e.Calm = math.Min(1.0, e.Calm+0.12)
	}
	n.ClampAll()
	e.ClampAll()
}
