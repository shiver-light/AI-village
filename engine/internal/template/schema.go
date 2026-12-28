package template

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"

	"between-mountains/engine/internal/config"
)

const TemplateSchemaVersion = 1

type Metadata struct {
	ID          string `yaml:"id" json:"id"`
	Name        string `yaml:"name" json:"name"`
	Description string `yaml:"description" json:"description"`
	Version     int    `yaml:"version" json:"version"`
	BuiltIn     bool   `yaml:"built_in" json:"built_in"`
}

type PopulationConfig struct {
	Count               int                    `yaml:"count" json:"count"`
	MinAge              int                    `yaml:"min_age" json:"min_age"`
	MaxAge              int                    `yaml:"max_age" json:"max_age"`
	GenderWeights       map[string]float64     `yaml:"gender_weights,omitempty" json:"gender_weights,omitempty"`
	OccupationPool      []string               `yaml:"occupation_pool,omitempty" json:"occupation_pool,omitempty"`
	PersonalityMode     string                 `yaml:"personality_mode" json:"personality_mode"` // diverse | balanced | high_extraversion
	GenerationMode      string                 `yaml:"generation_mode" json:"generation_mode"`   // hybrid | random | manual
	PartialAgents       []config.CharacterConfig `yaml:"partial_agents,omitempty" json:"partial_agents,omitempty"`
	MinCapacityPerHouse int                    `yaml:"min_capacity_per_house" json:"min_capacity_per_house"`
}

type LocationSpec struct {
	ID                 string   `yaml:"id" json:"id"`
	Name               string   `yaml:"name" json:"name"`
	Type               string   `yaml:"type" json:"type"` // residential | social | work | private | outdoor
	Capacity           int      `yaml:"capacity" json:"capacity"`
	Privacy            float64  `yaml:"privacy" json:"privacy"` // 0..1
	Accessible         bool     `yaml:"accessible" json:"accessible"`
	AllowedActivities  []string `yaml:"allowed_activities,omitempty" json:"allowed_activities,omitempty"`
	AvailableResources []string `yaml:"available_resources,omitempty" json:"available_resources,omitempty"`
	ConnectedTo        []string `yaml:"connected_to,omitempty" json:"connected_to,omitempty"`
}

type EnvironmentConfig struct {
	MapID     string         `yaml:"map_id" json:"map_id"`
	MapFile   string         `yaml:"map_file" json:"map_file"`
	Enclosure string         `yaml:"enclosure" json:"enclosure"` // open | closed
	Locations []LocationSpec `yaml:"locations" json:"locations"`
}

type ScenarioRules struct {
	DailyScheduleMode string   `yaml:"daily_schedule_mode" json:"daily_schedule_mode"` // standard | flexible | lab
	GroupTasks        []string `yaml:"group_tasks,omitempty" json:"group_tasks,omitempty"`
	RandomTaskPool    []string `yaml:"random_task_pool,omitempty" json:"random_task_pool,omitempty"`
	AllowCooperation  bool     `yaml:"allow_cooperation" json:"allow_cooperation"`
	AllowCompetition  bool     `yaml:"allow_competition" json:"allow_competition"`
	FreeGrouping      bool     `yaml:"free_grouping" json:"free_grouping"`
	ResourceLimits    string   `yaml:"resource_limits" json:"resource_limits"` // abundant | moderate | scarce
	EndCondition      string   `yaml:"end_condition" json:"end_condition"`     // none | fixed_days
	MaxDays           int      `yaml:"max_days" json:"max_days"`               // 0 = unlimited
}

type MotivationTemplateConfig struct {
	Preset                  string                                      `yaml:"preset" json:"preset"`
	Modules                 map[string]config.MotivationModuleEntry     `yaml:"modules,omitempty" json:"modules,omitempty"`
	AgentOverrides          map[string]map[string]config.MotivationModuleEntry `yaml:"agent_overrides,omitempty" json:"agent_overrides,omitempty"`
	PsychSexualMode         string                                      `yaml:"psychsexual_mode" json:"psychsexual_mode"` // off | shadow | active
	PsychSexualActiveWeight float64                                     `yaml:"psychsexual_active_weight" json:"psychsexual_active_weight"`
}

type PsychologyTemplateConfig struct {
	DualControlEnabled   bool `yaml:"dual_control_enabled" json:"dual_control_enabled"`
	AttractionEnabled    bool `yaml:"attraction_enabled" json:"attraction_enabled"`
	MetacognitionEnabled bool `yaml:"metacognition_enabled" json:"metacognition_enabled"`
	CourtshipEnabled     bool `yaml:"courtship_enabled" json:"courtship_enabled"`
	IntimacyEnabled      bool `yaml:"intimacy_enabled" json:"intimacy_enabled"`
	ConsentEnabled       bool `yaml:"consent_enabled" json:"consent_enabled"`
}

type EvolutionTemplateConfig struct {
	EvolutionEnabled      bool `yaml:"evolution_enabled" json:"evolution_enabled"`
	IndividualAdaptation  bool `yaml:"individual_adaptation" json:"individual_adaptation"`
	DirectionalAdaptation bool `yaml:"directional_adaptation" json:"directional_adaptation"`
	CoupledEvolution      bool `yaml:"coupled_evolution" json:"coupled_evolution"`
	ShameMode             bool `yaml:"shame_mode" json:"shame_mode"`
}

type RuntimeTemplateConfig struct {
	DefaultDays int     `yaml:"default_days" json:"default_days"` // 0 = unlimited
	TimeScale   float64 `yaml:"time_scale" json:"time_scale"`
	StepSeconds float64 `yaml:"step_seconds" json:"step_seconds"`
	DisableLLM  bool    `yaml:"disable_llm" json:"disable_llm"`
}

type InitialRelationshipSpec struct {
	SourceID    string  `yaml:"source_id" json:"source_id"`
	TargetID    string  `yaml:"target_id" json:"target_id"`
	Familiarity float64 `yaml:"familiarity" json:"familiarity"`
	Trust       float64 `yaml:"trust" json:"trust"`
	Affection   float64 `yaml:"affection" json:"affection"`
}

type InitialStateConfig struct {
	RelationshipMode     string                    `yaml:"relationship_mode" json:"relationship_mode"` // strangers | partial_acquaintance | custom
	MemoryMode           string                    `yaml:"memory_mode" json:"memory_mode"`             // empty | light
	ResourceDistribution string                    `yaml:"resource_distribution" json:"resource_distribution"`
	InitialRelationships []InitialRelationshipSpec `yaml:"initial_relationships,omitempty" json:"initial_relationships,omitempty"`
}

type WorldTemplate struct {
	SchemaVersion int                      `yaml:"schema_version" json:"schema_version"`
	Metadata      Metadata                 `yaml:"metadata" json:"metadata"`
	Population    PopulationConfig         `yaml:"population" json:"population"`
	Environment   EnvironmentConfig        `yaml:"environment" json:"environment"`
	ScenarioRules ScenarioRules            `yaml:"scenario_rules" json:"scenario_rules"`
	Motivation    MotivationTemplateConfig `yaml:"motivation" json:"motivation"`
	Psychology    PsychologyTemplateConfig `yaml:"psychology" json:"psychology"`
	Evolution     EvolutionTemplateConfig  `yaml:"evolution" json:"evolution"`
	Runtime       RuntimeTemplateConfig    `yaml:"runtime" json:"runtime"`
	InitialState  InitialStateConfig       `yaml:"initial_state" json:"initial_state"`
}

func ValidateTemplate(t WorldTemplate) error {
	if strings.TrimSpace(t.Metadata.ID) == "" {
		return errors.New("template metadata.id must not be empty")
	}
	if strings.TrimSpace(t.Metadata.Name) == "" {
		return errors.New("template metadata.name must not be empty")
	}
	if t.Population.Count < 2 || t.Population.Count > 24 {
		return fmt.Errorf("population.count must be in [2, 24], got %d", t.Population.Count)
	}
	if t.Population.MinAge < 18 {
		return fmt.Errorf("population.min_age must be >= 18 (adult-only safety constraint), got %d", t.Population.MinAge)
	}
	if t.Population.MaxAge < t.Population.MinAge {
		return fmt.Errorf("population.max_age (%d) must be >= min_age (%d)", t.Population.MaxAge, t.Population.MinAge)
	}
	for _, ag := range t.Population.PartialAgents {
		if ag.Age > 0 && ag.Age < 18 {
			return fmt.Errorf("partial_agents[%s].age must be >= 18, got %d", ag.ID, ag.Age)
		}
	}
	if len(t.Environment.Locations) == 0 {
		return errors.New("environment.locations must contain at least 1 location")
	}
	totalCap := 0
	for _, loc := range t.Environment.Locations {
		if loc.ID == "" {
			return errors.New("location.id must not be empty")
		}
		if loc.Capacity <= 0 {
			return fmt.Errorf("location %q capacity must be > 0", loc.ID)
		}
		if loc.Privacy < 0 || loc.Privacy > 1 {
			return fmt.Errorf("location %q privacy must be in [0, 1], got %v", loc.ID, loc.Privacy)
		}
		if loc.Accessible {
			totalCap += loc.Capacity
		}
	}
	if totalCap < t.Population.Count {
		return fmt.Errorf("environment accessible capacity (%d) is smaller than population.count (%d)", totalCap, t.Population.Count)
	}
	switch t.Motivation.PsychSexualMode {
	case "", "off", "shadow", "active":
	default:
		return fmt.Errorf("invalid motivation.psychsexual_mode %q", t.Motivation.PsychSexualMode)
	}
	if t.Runtime.StepSeconds <= 0 {
		return fmt.Errorf("runtime.step_seconds must be > 0, got %v", t.Runtime.StepSeconds)
	}
	if t.ScenarioRules.EndCondition == "fixed_days" && t.ScenarioRules.MaxDays <= 0 {
		return errors.New("scenario_rules.max_days must be > 0 when end_condition is fixed_days")
	}
	return nil
}

func ExportTemplateYAML(t WorldTemplate) ([]byte, error) {
	return yaml.Marshal(t)
}

func ExportTemplateJSON(t WorldTemplate) ([]byte, error) {
	return json.MarshalIndent(t, "", "  ")
}

func ImportTemplateYAML(raw []byte) (WorldTemplate, error) {
	var t WorldTemplate
	if err := yaml.Unmarshal(raw, &t); err != nil {
		return t, fmt.Errorf("parse template yaml: %w", err)
	}
	if err := ValidateTemplate(t); err != nil {
		return t, err
	}
	return t, nil
}

func ImportTemplateJSON(raw []byte) (WorldTemplate, error) {
	var t WorldTemplate
	if err := json.Unmarshal(raw, &t); err != nil {
		return t, fmt.Errorf("parse template json: %w", err)
	}
	if err := ValidateTemplate(t); err != nil {
		return t, err
	}
	return t, nil
}
