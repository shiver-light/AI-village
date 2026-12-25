package population

import (
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/personality"
)

type PopulationSpec struct {
	PopulationSize             int    `json:"population_size"`
	RandomSeed                 int64  `json:"random_seed"`
	RelationshipInitialization string `json:"relationship_initialization"` // "strangers"
	MemoryInitialization       string `json:"memory_initialization"`       // "empty"
	ResourceDistribution       string `json:"resource_distribution"`       // "balanced"
	PersonalityDistribution    string `json:"personality_distribution"`    // "diverse"
}

// BenchmarkGender is descriptive metadata only; never determines personality, orientation, or drives.
var BenchmarkGender = map[string]string{
	"A001": "Male",
	"A002": "Female",
	"A003": "Male",
	"A004": "Female",
	"A005": "Male",
	"A006": "Female",
	"A007": "Male",
	"A008": "Female",
	"A009": "Male",
	"A010": "Female",
}

// LoadBenchmark10 loads the fixed 10-agent benchmark population from configs/population_10.yaml.
func LoadBenchmark10(rootDir string) ([]config.CharacterConfig, error) {
	raw, err := os.ReadFile(filepath.Join(rootDir, "configs", "population_10.yaml"))
	if err != nil {
		return nil, fmt.Errorf("read population_10.yaml: %w", err)
	}
	var cf config.CharactersFile
	if err := yaml.Unmarshal(raw, &cf); err != nil {
		return nil, fmt.Errorf("parse population_10.yaml: %w", err)
	}
	return cf.Characters, nil
}

// GeneratePopulation deterministically produces 6..12 adult agents from the benchmark pool
// plus seed-controlled parameter variation (same seed => identical output).
func GeneratePopulation(rootDir string, spec PopulationSpec) ([]config.CharacterConfig, error) {
	if spec.PopulationSize < 6 || spec.PopulationSize > 12 {
		return nil, fmt.Errorf("population_size must be in [6, 12], got %d", spec.PopulationSize)
	}
	base, err := LoadBenchmark10(rootDir)
	if err != nil {
		return nil, err
	}
	extraWorkplaces := []string{"tea_house", "market", "library", "clinic", "carpenter_shop", "farm_east_1", "farm_east_2", "forest_north", "riverside_rest", "square"}

	// Append up to 2 extra valid adult templates if size == 11 or 12
	extras := []config.CharacterConfig{
		{
			ID: "A011", Name: "谢清", Age: 27, Occupation: "教师", Home: "house_11", Workplace: "library",
			Schedule: config.CharacterSchedule{WakeHour: 6, SleepHour: 22, WorkStart: 8, WorkEnd: 16},
			Personality: config.CharacterPersonality{
				Openness: 0.68, Conscientiousness: 0.70, Extraversion: 0.56, Agreeableness: 0.72,
				Neuroticism: 0.36, Empathy: 0.74, Jealousy: 0.28, Honesty: 0.80,
				Ambition: 0.52, SelfEsteem: 0.64, Curiosity: 0.68, Independence: 0.58,
			},
			Likes: []string{"阅读", "交流"}, Dislikes: []string{"浮躁"},
			Appearance: config.CharacterAppearance{ClothingColor: "#6B7C8E", HairColor: "#242426", HairStyle: "short_neat", Height: 1.00, Accessory: "book", WalkSpeed: 1.82},
		},
		{
			ID: "A012", Name: "唐叙", Age: 32, Occupation: "茶馆帮手", Home: "house_12", Workplace: "tea_house",
			Schedule: config.CharacterSchedule{WakeHour: 7, SleepHour: 23, WorkStart: 9, WorkEnd: 17},
			Personality: config.CharacterPersonality{
				Openness: 0.58, Conscientiousness: 0.62, Extraversion: 0.64, Agreeableness: 0.66,
				Neuroticism: 0.42, Empathy: 0.62, Jealousy: 0.34, Honesty: 0.72,
				Ambition: 0.58, SelfEsteem: 0.60, Curiosity: 0.56, Independence: 0.54,
			},
			Likes: []string{"茶香", "散步"}, Dislikes: []string{"冷清"},
			Appearance: config.CharacterAppearance{ClothingColor: "#7A846B", HairColor: "#2A2622", HairStyle: "tied_back", Height: 1.01, Accessory: "apron", WalkSpeed: 1.84},
		},
	}
	pool := append(base, extras...)
	out := make([]config.CharacterConfig, spec.PopulationSize)
	copy(out, pool[:spec.PopulationSize])

	// If RandomSeed != 0 and != 20261224 (benchmark default), apply deterministic bounded diversity perturbation
	if spec.RandomSeed != 0 && spec.RandomSeed != 20261224 {
		rng := rand.New(rand.NewSource(spec.RandomSeed))
		jitter := func(v float64) float64 {
			nv := v + (rng.Float64()*0.20 - 0.10)
			if nv < 0.15 {
				nv = 0.15
			}
			if nv > 0.90 {
				nv = 0.90
			}
			return math.Round(nv*100) / 100
		}
		for i := range out {
			out[i].Personality.Openness = jitter(out[i].Personality.Openness)
			out[i].Personality.Conscientiousness = jitter(out[i].Personality.Conscientiousness)
			out[i].Personality.Extraversion = jitter(out[i].Personality.Extraversion)
			out[i].Personality.Agreeableness = jitter(out[i].Personality.Agreeableness)
			out[i].Personality.Neuroticism = jitter(out[i].Personality.Neuroticism)
			out[i].Personality.Empathy = jitter(out[i].Personality.Empathy)
			out[i].Personality.Jealousy = jitter(out[i].Personality.Jealousy)
			out[i].Personality.Honesty = jitter(out[i].Personality.Honesty)
			out[i].Personality.Ambition = jitter(out[i].Personality.Ambition)
			out[i].Personality.SelfEsteem = jitter(out[i].Personality.SelfEsteem)
			out[i].Personality.Curiosity = jitter(out[i].Personality.Curiosity)
			out[i].Personality.Independence = jitter(out[i].Personality.Independence)
			if out[i].Workplace == "" {
				out[i].Workplace = extraWorkplaces[i%len(extraWorkplaces)]
			}
		}
	}
	return out, nil
}

// ValidatePopulation verifies uniqueness, adult age, legal bounds, and valid map targets.
func ValidatePopulation(chars []config.CharacterConfig, mapCfg config.MapConfig) error {
	seenIDs := make(map[string]struct{}, len(chars))
	seenHomes := make(map[string]struct{}, len(chars))
	targets := make(map[string]struct{}, len(mapCfg.Buildings)+len(mapCfg.Landmarks))
	for _, b := range mapCfg.Buildings {
		targets[b.ID] = struct{}{}
	}
	for _, l := range mapCfg.Landmarks {
		targets[l.ID] = struct{}{}
	}

	for _, c := range chars {
		if c.ID == "" || c.Name == "" {
			return fmt.Errorf("agent missing ID or Name")
		}
		if _, dup := seenIDs[c.ID]; dup {
			return fmt.Errorf("duplicate agent ID %s", c.ID)
		}
		seenIDs[c.ID] = struct{}{}
		if c.Age < 18 {
			return fmt.Errorf("agent %s is underage (%d)", c.ID, c.Age)
		}
		if _, dupH := seenHomes[c.Home]; dupH {
			return fmt.Errorf("home conflict on %s", c.Home)
		}
		seenHomes[c.Home] = struct{}{}
		if len(targets) > 0 {
			if _, ok := targets[c.Home]; !ok {
				return fmt.Errorf("agent %s invalid home %s", c.ID, c.Home)
			}
			if _, ok := targets[c.Workplace]; !ok {
				return fmt.Errorf("agent %s invalid workplace %s", c.ID, c.Workplace)
			}
		}
		vals := []float64{
			c.Personality.Openness, c.Personality.Conscientiousness, c.Personality.Extraversion,
			c.Personality.Agreeableness, c.Personality.Neuroticism, c.Personality.Empathy,
			c.Personality.Jealousy, c.Personality.Honesty, c.Personality.Ambition,
			c.Personality.SelfEsteem, c.Personality.Curiosity, c.Personality.Independence,
		}
		for _, v := range vals {
			if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 1 {
				return fmt.Errorf("agent %s has out-of-range personality value %v", c.ID, v)
			}
		}
	}
	return nil
}

type TraitStats struct {
	Trait  string  `json:"trait"`
	Min    float64 `json:"min"`
	Max    float64 `json:"max"`
	Mean   float64 `json:"mean"`
	StdDev float64 `json:"std_dev"`
}

func ComputeTraitDistribution(chars []config.CharacterConfig) []TraitStats {
	extractors := []struct {
		name string
		fn   func(config.CharacterPersonality) float64
	}{
		{"Openness", func(p config.CharacterPersonality) float64 { return p.Openness }},
		{"Conscientiousness", func(p config.CharacterPersonality) float64 { return p.Conscientiousness }},
		{"Extraversion", func(p config.CharacterPersonality) float64 { return p.Extraversion }},
		{"Agreeableness", func(p config.CharacterPersonality) float64 { return p.Agreeableness }},
		{"Neuroticism", func(p config.CharacterPersonality) float64 { return p.Neuroticism }},
		{"Empathy", func(p config.CharacterPersonality) float64 { return p.Empathy }},
		{"Jealousy", func(p config.CharacterPersonality) float64 { return p.Jealousy }},
		{"Honesty", func(p config.CharacterPersonality) float64 { return p.Honesty }},
		{"Ambition", func(p config.CharacterPersonality) float64 { return p.Ambition }},
		{"SelfEsteem", func(p config.CharacterPersonality) float64 { return p.SelfEsteem }},
		{"Curiosity", func(p config.CharacterPersonality) float64 { return p.Curiosity }},
		{"Independence", func(p config.CharacterPersonality) float64 { return p.Independence }},
	}
	var res []TraitStats
	n := float64(len(chars))
	if n == 0 {
		return res
	}
	for _, ex := range extractors {
		minV, maxV, sum := 1.0, 0.0, 0.0
		for _, c := range chars {
			v := ex.fn(c.Personality)
			if v < minV {
				minV = v
			}
			if v > maxV {
				maxV = v
			}
			sum += v
		}
		mean := sum / n
		var sq float64
		for _, c := range chars {
			d := ex.fn(c.Personality) - mean
			sq += d * d
		}
		res = append(res, TraitStats{
			Trait:  ex.name,
			Min:    math.Round(minV*100) / 100,
			Max:    math.Round(maxV*100) / 100,
			Mean:   math.Round(mean*1000) / 1000,
			StdDev: math.Round(math.Sqrt(sq/n)*1000) / 1000,
		})
	}
	return res
}

var _ = personality.Traits{}
