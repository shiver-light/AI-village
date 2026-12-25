package dyadiclab

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// AblationFlags allows disabling individual psychological mechanisms for ablation studies.
// Consent, adult requirement, and personal boundaries are NEVER ablated.
type AblationFlags struct {
	DisableRomanticMotivation bool `json:"disable_romantic_motivation" yaml:"disable_romantic_motivation"`
	DisableSexualMotivation   bool `json:"disable_sexual_motivation" yaml:"disable_sexual_motivation"`
	DisableAvoidance          bool `json:"disable_avoidance" yaml:"disable_avoidance"`
	DisableLearning           bool `json:"disable_learning" yaml:"disable_learning"`
	DisableNeedFeedback       bool `json:"disable_need_feedback" yaml:"disable_need_feedback"`
}

// ScenarioConfig defines a complete dyadic psychology experiment configuration.
type ScenarioConfig struct {
	Name                      string               `json:"name" yaml:"name"`
	Description               string               `json:"description" yaml:"description"`
	Mode                      string               `json:"mode" yaml:"mode"` // "controlled" or "free_evolution"
	Days                      int                  `json:"days" yaml:"days"`
	StepsPerDay               int                  `json:"steps_per_day" yaml:"steps_per_day"`
	Seed                      int64                `json:"seed" yaml:"seed"`
	SoftmaxTemperature        float64              `json:"softmax_temperature" yaml:"softmax_temperature"`
	LearningRate              float64              `json:"learning_rate" yaml:"learning_rate"`
	AttractionEquilibriumRate float64              `json:"attraction_equilibrium_rate" yaml:"attraction_equilibrium_rate"`
	InitialStatus             RelationshipStatus   `json:"initial_status" yaml:"initial_status"`
	PresetInitialAttract      bool                 `json:"preset_initial_attraction" yaml:"preset_initial_attraction"`
	ForceInitialSpace         bool                 `json:"force_initial_space_test" yaml:"force_initial_space_test"`
	Ablation                  AblationFlags        `json:"ablation" yaml:"ablation"`
	Agents                    [2]AgentInitConfig   `json:"agents" yaml:"agents"`
	Weights                   UtilityWeightsConfig `json:"weights" yaml:"weights"`
}

// AgentInitConfig configures one of the two agents in a scenario.
type AgentInitConfig struct {
	ID          string                `json:"id" yaml:"id"`
	Age         int                   `json:"age" yaml:"age"`
	Profile     ObservableProfile     `json:"profile" yaml:"profile"`
	Preferences AttractionPreferences `json:"preferences" yaml:"preferences"`
	Traits      Traits                `json:"traits" yaml:"traits"`
	Needs       Needs                 `json:"needs" yaml:"needs"`
	Relation    TargetRelationState   `json:"relation" yaml:"relation"`
	Predictions CognitivePredictions  `json:"predictions" yaml:"predictions"`
	Boundaries  map[string]string     `json:"boundaries,omitempty" yaml:"boundaries,omitempty"`
}

// ActionWeightProfile defines the externalized utility weights for an action type.
type ActionWeightProfile struct {
	RomanticNeedWeight    float64 `json:"romantic_need_weight" yaml:"romantic_need_weight"`
	SexualNeedWeight      float64 `json:"sexual_need_weight" yaml:"sexual_need_weight"`
	IntimacyNeedWeight    float64 `json:"intimacy_need_weight" yaml:"intimacy_need_weight"`
	SecurityNeedWeight    float64 `json:"security_need_weight" yaml:"security_need_weight"`
	AutonomyNeedWeight    float64 `json:"autonomy_need_weight" yaml:"autonomy_need_weight"`
	RomanticAttractWeight float64 `json:"romantic_attract_weight" yaml:"romantic_attract_weight"`
	SexualAttractWeight   float64 `json:"sexual_attract_weight" yaml:"sexual_attract_weight"`
	TrustWeight           float64 `json:"trust_weight" yaml:"trust_weight"`
	IntimacyWeight        float64 `json:"intimacy_weight" yaml:"intimacy_weight"`
	CommitmentWeight      float64 `json:"commitment_weight" yaml:"commitment_weight"`
	LearnedRewardWeight   float64 `json:"learned_reward_weight" yaml:"learned_reward_weight"`
	RejectionCostWeight   float64 `json:"rejection_cost_weight" yaml:"rejection_cost_weight"`
	AutonomyCostWeight    float64 `json:"autonomy_cost_weight" yaml:"autonomy_cost_weight"`
	AvoidanceCostWeight   float64 `json:"avoidance_cost_weight" yaml:"avoidance_cost_weight"`
	ActionEffort          float64 `json:"action_effort" yaml:"action_effort"`
	BaselineBias          float64 `json:"baseline_bias" yaml:"baseline_bias"`
}

// UtilityWeightsConfig holds per-action utility weights.
type UtilityWeightsConfig struct {
	Actions map[ActionType]ActionWeightProfile `json:"actions" yaml:"actions"`
}

// DefaultUtilityWeights returns balanced, externalizable default utility weights
// for all 19 supported actions.
func DefaultUtilityWeights() UtilityWeightsConfig {
	return UtilityWeightsConfig{
		Actions: map[ActionType]ActionWeightProfile{
			ActionObserve: {
				SecurityNeedWeight:  0.15,
				AutonomyNeedWeight:  0.10,
				LearnedRewardWeight: 0.10,
				ActionEffort:        0.04,
				BaselineBias:        0.10,
			},
			ActionApproach: {
				RomanticNeedWeight:    0.25,
				IntimacyNeedWeight:    0.25,
				RomanticAttractWeight: 0.30,
				SexualAttractWeight:   0.15,
				LearnedRewardWeight:   0.25,
				RejectionCostWeight:   0.20,
				AvoidanceCostWeight:   0.25,
				ActionEffort:          0.08,
			},
			ActionStartConversation: {
				IntimacyNeedWeight:    0.35,
				RomanticNeedWeight:    0.15,
				SecurityNeedWeight:    0.15,
				RomanticAttractWeight: 0.25,
				TrustWeight:           0.15,
				LearnedRewardWeight:   0.25,
				RejectionCostWeight:   0.18,
				AvoidanceCostWeight:   0.20,
				ActionEffort:          0.08,
			},
			ActionContinueConversation: {
				IntimacyNeedWeight:    0.35,
				RomanticNeedWeight:    0.15,
				TrustWeight:           0.20,
				IntimacyWeight:        0.20,
				LearnedRewardWeight:   0.25,
				RejectionCostWeight:   0.10,
				AvoidanceCostWeight:   0.15,
				ActionEffort:          0.05,
			},
			ActionInvite: {
				RomanticNeedWeight:    0.30,
				IntimacyNeedWeight:    0.25,
				RomanticAttractWeight: 0.35,
				TrustWeight:           0.20,
				LearnedRewardWeight:   0.25,
				RejectionCostWeight:   0.30,
				AutonomyCostWeight:    0.05,
				AvoidanceCostWeight:   0.25,
				ActionEffort:          0.12,
			},
			ActionAcceptInvitation: {
				RomanticNeedWeight:    0.25,
				IntimacyNeedWeight:    0.25,
				RomanticAttractWeight: 0.35,
				TrustWeight:           0.25,
				LearnedRewardWeight:   0.20,
				AutonomyCostWeight:    0.10,
				AvoidanceCostWeight:   0.20,
				ActionEffort:          0.06,
			},
			ActionDeclineInvitation: {
				AutonomyNeedWeight:  0.35,
				SecurityNeedWeight:  0.20,
				AvoidanceCostWeight: -0.15, // avoidance increases tendency to decline
				ActionEffort:        0.04,
				BaselineBias:        0.15,
			},
			ActionSelfDisclosure: {
				IntimacyNeedWeight:    0.40,
				SecurityNeedWeight:    0.15,
				TrustWeight:           0.40,
				IntimacyWeight:        0.30,
				LearnedRewardWeight:   0.25,
				RejectionCostWeight:   0.25,
				AvoidanceCostWeight:   0.30,
				ActionEffort:          0.12,
			},
			ActionExpressRomanticInterest: {
				RomanticNeedWeight:    0.45,
				RomanticAttractWeight: 0.55,
				TrustWeight:           0.20,
				IntimacyWeight:        0.15,
				LearnedRewardWeight:   0.25,
				RejectionCostWeight:   0.35,
				AvoidanceCostWeight:   0.28,
				ActionEffort:          0.14,
			},
			ActionExpressSexualInterest: {
				SexualNeedWeight:    0.50,
				SexualAttractWeight: 0.55,
				TrustWeight:         0.15,
				LearnedRewardWeight: 0.25,
				RejectionCostWeight: 0.38,
				AvoidanceCostWeight: 0.25,
				ActionEffort:        0.14,
			},
			ActionProposeRelationship: {
				RomanticNeedWeight:    0.35,
				SecurityNeedWeight:    0.30,
				RomanticAttractWeight: 0.35,
				TrustWeight:           0.35,
				IntimacyWeight:        0.30,
				CommitmentWeight:      0.30,
				LearnedRewardWeight:   0.25,
				RejectionCostWeight:   0.40,
				AutonomyCostWeight:    0.20,
				AvoidanceCostWeight:   0.35,
				ActionEffort:          0.18,
			},
			ActionAcceptProposal: {
				RomanticNeedWeight:    0.30,
				SecurityNeedWeight:    0.25,
				RomanticAttractWeight: 0.35,
				TrustWeight:           0.35,
				IntimacyWeight:        0.30,
				CommitmentWeight:      0.30,
				AutonomyCostWeight:    0.20,
				AvoidanceCostWeight:   0.30,
				ActionEffort:          0.08,
			},
			ActionDeclineProposal: {
				AutonomyNeedWeight: 0.45,
				SecurityNeedWeight: 0.20,
				ActionEffort:       0.05,
				BaselineBias:       0.20,
			},
			ActionIntimateInteraction: {
				SexualNeedWeight:      0.40,
				IntimacyNeedWeight:    0.25,
				SexualAttractWeight:   0.40,
				RomanticAttractWeight: 0.20,
				TrustWeight:           0.30,
				IntimacyWeight:        0.25,
				LearnedRewardWeight:   0.25,
				RejectionCostWeight:   0.35,
				AvoidanceCostWeight:   0.25,
				ActionEffort:          0.14,
			},
			ActionRequestSpace: {
				AutonomyNeedWeight:  0.45,
				SecurityNeedWeight:  0.20,
				RejectionCostWeight: 0.05,
				AvoidanceCostWeight: -0.25,
				ActionEffort:        0.04,
				BaselineBias:        0.04,
			},
			ActionWithdraw: {
				AutonomyNeedWeight:  0.35,
				SecurityNeedWeight:  0.25,
				AvoidanceCostWeight: -0.25,
				ActionEffort:        0.03,
				BaselineBias:        0.02,
			},
			ActionEndRelationship: {
				AutonomyNeedWeight:    0.55,
				SecurityNeedWeight:    0.20,
				RomanticAttractWeight: -0.30,
				TrustWeight:           -0.20,
				CommitmentWeight:      -0.45,
				ActionEffort:          0.15,
				BaselineBias:          -0.35,
			},
			ActionWait: {
				SecurityNeedWeight: 0.10,
				AutonomyNeedWeight: 0.10,
				ActionEffort:       0.01,
				BaselineBias:       0.08,
			},
			ActionDoNothing: {
				AutonomyNeedWeight: 0.08,
				ActionEffort:       0.0,
				BaselineBias:       0.05,
			},
		},
	}
}

// MergeWithDefaults fills missing action weights with defaults.
func (w UtilityWeightsConfig) MergeWithDefaults() UtilityWeightsConfig {
	def := DefaultUtilityWeights()
	if w.Actions == nil {
		return def
	}
	for k, v := range w.Actions {
		def.Actions[k] = v
	}
	return def
}

// LoadScenarioConfig loads a YAML scenario file and applies defaults.
func LoadScenarioConfig(path string) (ScenarioConfig, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ScenarioConfig{}, fmt.Errorf("read scenario config %s: %w", path, err)
	}
	var cfg ScenarioConfig
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		return ScenarioConfig{}, fmt.Errorf("parse scenario config %s: %w", path, err)
	}
	if cfg.Days <= 0 {
		cfg.Days = 30
	}
	if cfg.StepsPerDay <= 0 {
		cfg.StepsPerDay = 8
	}
	if cfg.Seed == 0 {
		cfg.Seed = 20261224
	}
	if cfg.SoftmaxTemperature <= 0 {
		cfg.SoftmaxTemperature = 0.25
	}
	if cfg.LearningRate <= 0 {
		cfg.LearningRate = 0.25
	}
	if cfg.AttractionEquilibriumRate <= 0 {
		cfg.AttractionEquilibriumRate = 0.35
	}
	if cfg.InitialStatus == "" {
		cfg.InitialStatus = StatusStranger
	}
	cfg.Weights = cfg.Weights.MergeWithDefaults()
	return cfg, nil
}
