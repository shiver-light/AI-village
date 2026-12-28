package template

import (
	"fmt"
	"math/rand"

	"between-mountains/engine/internal/config"
)

// GenerateTemplatePopulation deterministically generates adult characters for a template,
// supporting manual, random, and hybrid (partial specified + generated) modes.
func GenerateTemplatePopulation(baseBundle *config.Bundle, tmpl WorldTemplate, seed int64) ([]config.CharacterConfig, error) {
	if err := ValidateTemplate(tmpl); err != nil {
		return nil, err
	}
	count := tmpl.Population.Count
	mode := tmpl.Population.GenerationMode
	if mode == "mixed" {
		mode = "hybrid"
	}
	if mode == "manual" && len(tmpl.Population.PartialAgents) < count {
		return nil, fmt.Errorf("manual generation_mode requires %d partial_agents, got %d", count, len(tmpl.Population.PartialAgents))
	}

	var homes, workplaces []string
	for _, loc := range tmpl.Environment.Locations {
		if !loc.Accessible {
			continue
		}
		if loc.Type == "residential" {
			homes = append(homes, loc.ID)
		} else if loc.Type == "work" || loc.Type == "social" {
			workplaces = append(workplaces, loc.ID)
		}
	}
	if len(homes) == 0 {
		homes = []string{"house_01"}
	}
	if len(workplaces) == 0 {
		workplaces = []string{"tea_house"}
	}

	rng := rand.New(rand.NewSource(seed))
	out := make([]config.CharacterConfig, 0, count)
	usedIDs := make(map[string]bool, count)

	// 1. Copy partial/manual specified agents first (unless explicit random mode)
	if mode != "random" {
		for i := 0; i < len(tmpl.Population.PartialAgents) && len(out) < count; i++ {
			ag := tmpl.Population.PartialAgents[i]
			if ag.ID == "" {
				ag.ID = fmt.Sprintf("agent_%02d", len(out)+1)
			}
			if usedIDs[ag.ID] {
				return nil, fmt.Errorf("duplicate agent id %q in partial_agents", ag.ID)
			}
			if ag.Age < 18 {
				return nil, fmt.Errorf("agent %q must be adult (>=18), got %d", ag.ID, ag.Age)
			}
			if ag.Home == "" {
				ag.Home = homes[len(out)%len(homes)]
			}
			if ag.Workplace == "" {
				ag.Workplace = workplaces[len(out)%len(workplaces)]
			}
			usedIDs[ag.ID] = true
			out = append(out, ag)
		}
	}

	// 2. Fill remaining slots from baseBundle pool or deterministic synthetic generation
	occupations := tmpl.Population.OccupationPool
	if len(occupations) == 0 {
		occupations = []string{"居民", "自由职业者", "手艺人", "研究员"}
	}
	surnames := []string{"林", "陈", "沈", "苏", "周", "许", "李", "白", "江", "夏", "方", "叶", "谢", "唐", "顾", "陆"}
	givens := []string{"川", "雨", "安", "晴", "然", "言", "默", "露", "野", "禾", "远", "青", "清", "叙", "知", "宁"}
	colors := []string{"#5B7065", "#7B8A9E", "#A67C52", "#8E6C88", "#6B7C8E", "#9C5B4D"}

	baseIdx := 0
	for len(out) < count {
		idx := len(out)
		var ag config.CharacterConfig
		if mode != "random" && baseBundle != nil && baseIdx < len(baseBundle.Characters) {
			for baseIdx < len(baseBundle.Characters) && usedIDs[baseBundle.Characters[baseIdx].ID] {
				baseIdx++
			}
			if baseIdx < len(baseBundle.Characters) {
				ag = baseBundle.Characters[baseIdx]
				baseIdx++
			}
		}
		if ag.ID == "" {
			ag = config.CharacterConfig{
				ID:         fmt.Sprintf("agent_%02d", idx+1),
				Name:       surnames[idx%len(surnames)] + givens[(idx*3+rng.Intn(len(givens)))%len(givens)],
				Age:        tmpl.Population.MinAge + rng.Intn(tmpl.Population.MaxAge-tmpl.Population.MinAge+1),
				Occupation: occupations[rng.Intn(len(occupations))],
				Schedule:   config.CharacterSchedule{WakeHour: 6 + rng.Intn(3), SleepHour: 22 + rng.Intn(2), WorkStart: 8 + rng.Intn(2), WorkEnd: 16 + rng.Intn(3)},
				Personality: samplePersonality(rng, tmpl.Population.PersonalityMode),
				Likes:      []string{"散步", "聊天"},
				Dislikes:   []string{"喧闹"},
				Appearance: config.CharacterAppearance{
					ClothingColor: colors[idx%len(colors)],
					HairColor:     "#2A2622",
					HairStyle:     "short_neat",
					Height:        0.95 + rng.Float64()*0.12,
					WalkSpeed:     1.75 + rng.Float64()*0.20,
				},
			}
		}
		if ag.Age < 18 {
			ag.Age = 18
		}
		ag.Home = homes[idx%len(homes)]
		ag.Workplace = workplaces[idx%len(workplaces)]
		usedIDs[ag.ID] = true
		out = append(out, ag)
	}
	return out, nil
}

func samplePersonality(rng *rand.Rand, mode string) config.CharacterPersonality {
	r := func(base, spread float64) float64 {
		v := base + (rng.Float64()*2-1)*spread
		if v < 0.15 {
			v = 0.15
		}
		if v > 0.90 {
			v = 0.90
		}
		return v
	}
	extBase := 0.55
	if mode == "high_extraversion" {
		extBase = 0.72
	}
	return config.CharacterPersonality{
		Openness:          r(0.60, 0.25),
		Conscientiousness: r(0.58, 0.22),
		Extraversion:      r(extBase, 0.20),
		Agreeableness:     r(0.62, 0.20),
		Neuroticism:       r(0.42, 0.22),
		Empathy:           r(0.64, 0.20),
		Jealousy:          r(0.32, 0.18),
		Honesty:           r(0.68, 0.18),
		Ambition:          r(0.52, 0.22),
		SelfEsteem:        r(0.60, 0.18),
		Curiosity:         r(0.60, 0.22),
		Independence:      r(0.56, 0.20),
	}
}
