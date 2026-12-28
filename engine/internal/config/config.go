package config

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type WorldConfig struct {
	World struct {
		ID         string `yaml:"id"`
		Name       string `yaml:"name"`
		Seed       int64  `yaml:"seed"`
		Population int    `yaml:"population"`
	} `yaml:"world"`
	Clock struct {
		StartTime    string  `yaml:"start_time"`
		StartDay     int     `yaml:"start_day"`
		StartSeason  string  `yaml:"start_season"`
		StartWeather string  `yaml:"start_weather"`
		TimeScale    float64 `yaml:"time_scale"`
		TickRate     int     `yaml:"tick_rate"`
		Paused       bool    `yaml:"paused"`
	} `yaml:"clock"`
	Map struct {
		Width  int    `yaml:"width"`
		Height int    `yaml:"height"`
		File   string `yaml:"file"`
	} `yaml:"map"`
	Storage struct {
		Driver                  string `yaml:"driver"`
		Path                    string `yaml:"path"`
		SnapshotIntervalSeconds int    `yaml:"snapshot_interval_seconds"`
	} `yaml:"storage"`
	Server struct {
		Host string `yaml:"host"`
		Port int    `yaml:"port"`
	} `yaml:"server"`
}

type CharacterSchedule struct {
	WakeHour  int `yaml:"wake_hour" json:"wake_hour"`
	SleepHour int `yaml:"sleep_hour" json:"sleep_hour"`
	WorkStart int `yaml:"work_start" json:"work_start"`
	WorkEnd   int `yaml:"work_end" json:"work_end"`
}

type CharacterPersonality struct {
	Openness          float64 `yaml:"openness" json:"openness"`
	Conscientiousness float64 `yaml:"conscientiousness" json:"conscientiousness"`
	Extraversion      float64 `yaml:"extraversion" json:"extraversion"`
	Agreeableness     float64 `yaml:"agreeableness" json:"agreeableness"`
	Neuroticism       float64 `yaml:"neuroticism" json:"neuroticism"`
	Empathy           float64 `yaml:"empathy" json:"empathy"`
	Jealousy          float64 `yaml:"jealousy" json:"jealousy"`
	Honesty           float64 `yaml:"honesty" json:"honesty"`
	Ambition          float64 `yaml:"ambition" json:"ambition"`
	SelfEsteem        float64 `yaml:"self_esteem" json:"self_esteem"`
	Curiosity         float64 `yaml:"curiosity" json:"curiosity"`
	Independence      float64 `yaml:"independence" json:"independence"`
}

type CharacterAppearance struct {
	ClothingColor string  `yaml:"clothing_color" json:"clothing_color"`
	HairColor     string  `yaml:"hair_color" json:"hair_color"`
	HairStyle     string  `yaml:"hair_style" json:"hair_style"`
	Height        float64 `yaml:"height" json:"height"`
	Accessory     string  `yaml:"accessory" json:"accessory"`
	WalkSpeed     float64 `yaml:"walk_speed" json:"walk_speed"`
}

type PsychSexualTraitsConfig struct {
	Preset       string             `yaml:"preset,omitempty" json:"preset,omitempty"`
	SES          *float64           `yaml:"ses,omitempty" json:"ses,omitempty"`
	SIS1         *float64           `yaml:"sis1,omitempty" json:"sis1,omitempty"`
	SIS2         *float64           `yaml:"sis2,omitempty" json:"sis2,omitempty"`
	Wet          *float64           `yaml:"wet,omitempty" json:"wet,omitempty"`
	Gamma        *float64           `yaml:"gamma,omitempty" json:"gamma,omitempty"`
	AlphaGap     *float64           `yaml:"alpha_gap,omitempty" json:"alpha_gap,omitempty"`
	LambdaP      *float64           `yaml:"lambda_p,omitempty" json:"lambda_p,omitempty"`
	LambdaC      *float64           `yaml:"lambda_c,omitempty" json:"lambda_c,omitempty"`
	Tau          *float64           `yaml:"tau,omitempty" json:"tau,omitempty"`
	MinSIS1      *float64           `yaml:"min_sis1,omitempty" json:"min_sis1,omitempty"`
	MinSIS2      *float64           `yaml:"min_sis2,omitempty" json:"min_sis2,omitempty"`
	MinAlphaGap  *float64           `yaml:"min_alpha_gap,omitempty" json:"min_alpha_gap,omitempty"`
	MinGroupSIS2 *float64           `yaml:"min_group_sis2,omitempty" json:"min_group_sis2,omitempty"`
	Plasticity   *float64           `yaml:"plasticity,omitempty" json:"plasticity,omitempty"`
	Preferences  map[string]float64 `yaml:"preferences,omitempty" json:"preferences,omitempty"`
	HardLimits   map[string]bool    `yaml:"hard_limits,omitempty" json:"hard_limits,omitempty"`
}

type PsychSexualModuleConfig struct {
	PsychSexual struct {
		Enabled               bool    `yaml:"enabled"`
		IntegrationMode       string  `yaml:"integration_mode"` // off | shadow | active
		ShadowMode            bool    `yaml:"shadow_mode"`
		ActiveDriveWeight     float64 `yaml:"active_drive_weight"`
		CounterfactualEnabled bool    `yaml:"counterfactual_enabled"`
		EvolutionEnabled      bool    `yaml:"evolution_enabled"`
		Evolution        struct {
			IndividualAdaptationEnabled  bool `yaml:"individual_adaptation_enabled"`
			DirectionalAdaptationEnabled bool `yaml:"directional_adaptation_enabled"`
			CoupledEvolutionEnabled      bool `yaml:"coupled_evolution_enabled"`
			ShameModeEnabled             bool `yaml:"shame_mode_enabled"`
		} `yaml:"evolution"`
		UpdateIntervalSimSeconds int64   `yaml:"update_interval_sim_seconds"`
		TraitDerivationEnabled   bool    `yaml:"trait_derivation_enabled"`
		TelemetryEnabled         bool    `yaml:"telemetry_enabled"`
		TelemetryLevel           string  `yaml:"telemetry_level"`
		StateChangeThreshold     float64 `yaml:"state_change_threshold"`
		PersistenceEnabled       bool    `yaml:"persistence_enabled"`
		MinAdultAge              int     `yaml:"min_adult_age"`
		DefaultTraits            struct {
			SES          float64 `yaml:"ses"`
			SIS1         float64 `yaml:"sis1"`
			SIS2         float64 `yaml:"sis2"`
			Wet          float64 `yaml:"wet"`
			Gamma        float64 `yaml:"gamma"`
			AlphaGap     float64 `yaml:"alpha_gap"`
			LambdaP      float64 `yaml:"lambda_p"`
			LambdaC      float64 `yaml:"lambda_c"`
			Tau          float64 `yaml:"tau"`
			MinSIS1      float64 `yaml:"min_sis1"`
			MinSIS2      float64 `yaml:"min_sis2"`
			MinAlphaGap  float64 `yaml:"min_alpha_gap"`
			MinGroupSIS2 float64 `yaml:"min_group_sis2"`
			Plasticity   float64 `yaml:"plasticity"`
		} `yaml:"default_traits"`
	} `yaml:"psychsexual"`
}

type CharacterConfig struct {
	ID          string                   `yaml:"id" json:"id"`
	Name        string                   `yaml:"name" json:"name"`
	Gender      string                   `yaml:"gender,omitempty" json:"gender,omitempty"`
	Age         int                      `yaml:"age" json:"age"`
	Occupation  string                   `yaml:"occupation" json:"occupation"`
	Home        string                   `yaml:"home" json:"home"`
	Workplace   string                   `yaml:"workplace" json:"workplace"`
	Schedule    CharacterSchedule        `yaml:"schedule" json:"schedule"`
	Personality CharacterPersonality     `yaml:"personality" json:"personality"`
	Likes       []string                 `yaml:"likes" json:"likes"`
	Dislikes    []string                 `yaml:"dislikes" json:"dislikes"`
	Appearance  CharacterAppearance      `yaml:"appearance" json:"appearance"`
	PsychSexual *PsychSexualTraitsConfig `yaml:"psychsexual,omitempty" json:"psychsexual,omitempty"`
}

type CharactersFile struct {
	Characters []CharacterConfig `yaml:"characters"`
}

type BehaviorsConfig struct {
	NeedsRates struct {
		HungerDecayPerHour         float64 `yaml:"hunger_decay_per_hour"`
		EnergyDecayAwakePerHour    float64 `yaml:"energy_decay_awake_per_hour"`
		EnergyRestoreSleepPerHour  float64 `yaml:"energy_restore_sleep_per_hour"`
		EnergyRestoreRestPerHour   float64 `yaml:"energy_restore_rest_per_hour"`
		SocialDecayPerHour         float64 `yaml:"social_decay_per_hour"`
		SolitudeDecayInCrowdPerHr  float64 `yaml:"solitude_decay_in_crowd_per_hour"`
		SolitudeRestoreAlonePerHr  float64 `yaml:"solitude_restore_alone_per_hour"`
		ComfortDecayPerHour        float64 `yaml:"comfort_decay_per_hour"`
		EntertainmentDecayPerHour  float64 `yaml:"entertainment_decay_per_hour"`
		AchievementDecayPerHour    float64 `yaml:"achievement_decay_per_hour"`
		SafetyDecayBadWeatherPerHr float64 `yaml:"safety_decay_bad_weather_per_hour"`
	} `yaml:"needs_rates"`
	EmotionRates struct {
		BaselineRecoveryPerHour float64 `yaml:"baseline_recovery_per_hour"`
	} `yaml:"emotion_rates"`
	Decision struct {
		MinReevaluateSeconds int     `yaml:"min_reevaluate_seconds"`
		UrgentThreshold      float64 `yaml:"urgent_threshold"`
		InertiaBonus         float64 `yaml:"inertia_bonus"`
		NoiseAmplitude       float64 `yaml:"noise_amplitude"`
	} `yaml:"decision"`
}

type LLMConfig struct {
	LLM struct {
		Enabled        bool   `yaml:"enabled"`
		Provider       string `yaml:"provider"`
		Concurrency    int    `yaml:"concurrency"`
		TimeoutSeconds int    `yaml:"timeout_seconds"`
		MaxRetries     int    `yaml:"max_retries"`
	} `yaml:"llm"`
	Budget struct {
		Enabled                    bool    `yaml:"enabled"`
		Currency                   string  `yaml:"currency"`
		MaxCostPerRealDay          float64 `yaml:"max_cost_per_real_day"`
		MaxCostPerRealMonth        float64 `yaml:"max_cost_per_real_month"`
		MaxTokensPerWorldDay       int64   `yaml:"max_tokens_per_world_day"`
		MaxCallsPerAgentPerWorldDay int    `yaml:"max_calls_per_agent_per_world_day"`
		WarningThreshold           float64 `yaml:"warning_threshold"`
		OnExceeded                 string  `yaml:"on_exceeded"`
	} `yaml:"budget"`
}

type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

type Size struct {
	W int `json:"w"`
	H int `json:"h"`
}

type BuildingConfig struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	Type              string  `json:"type"`
	Position          Point   `json:"position"`
	Footprint         Size    `json:"footprint"`
	Entrance          Point   `json:"entrance"`
	Capacity          int     `json:"capacity"`
	InteractionPoints []Point `json:"interaction_points"`
}

type LandmarkConfig struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	Type              string  `json:"type"`
	Position          Point   `json:"position"`
	InteractionPoints []Point `json:"interaction_points"`
}

type BenchConfig struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Position Point  `json:"position"`
}

type DecorationConfig struct {
	Type string `json:"type"`
	X    int    `json:"x"`
	Y    int    `json:"y"`
}

type MapConfig struct {
	Version     int                `json:"version"`
	Name        string             `json:"name"`
	Width       int                `json:"width"`
	Height      int                `json:"height"`
	Tiles       [][]string         `json:"tiles"`
	Buildings   []BuildingConfig   `json:"buildings"`
	Landmarks   []LandmarkConfig   `json:"landmarks"`
	Benches     []BenchConfig      `json:"benches"`
	Decorations []DecorationConfig `json:"decorations"`
}

type SocialConfig struct {
	Social struct {
		Enabled    bool `yaml:"enabled"`
		Perception struct {
			VisionRadius          float64 `yaml:"vision_radius"`
			NightVisionRadius     float64 `yaml:"night_vision_radius"`
			RainVisionRadius      float64 `yaml:"rain_vision_radius"`
			FogVisionRadius       float64 `yaml:"fog_vision_radius"`
			HearingRadius         float64 `yaml:"hearing_radius"`
			ArgumentHearingRadius float64 `yaml:"argument_hearing_radius"`
		} `yaml:"perception"`
		Interaction struct {
			MaxParticipants           int `yaml:"max_participants"`
			InvitationTimeoutMinutes  int `yaml:"invitation_timeout_minutes"`
			WaitingTimeoutMinutes     int `yaml:"waiting_timeout_minutes"`
			MinConversationTurns      int `yaml:"min_conversation_turns"`
			MaxConversationTurns      int `yaml:"max_conversation_turns"`
			TurnDurationSeconds       int `yaml:"turn_duration_seconds"`
			WalkTogetherDurationSecs  int `yaml:"walk_together_duration_seconds"`
		} `yaml:"interaction"`
		Cooldown struct {
			GreetingMinutes              int     `yaml:"greeting_minutes"`
			ConversationMinutes          int     `yaml:"conversation_minutes"`
			InvitationMinutes            int     `yaml:"invitation_minutes"`
			RejectionMinutes             int     `yaml:"rejection_minutes"`
			ConflictAvoidanceMinutes     int     `yaml:"conflict_avoidance_minutes"`
			SocialFatiguePerInteraction  float64 `yaml:"social_fatigue_per_interaction"`
			SocialFatigueRecoveryPerHour float64 `yaml:"social_fatigue_recovery_per_hour"`
		} `yaml:"cooldown"`
		Relationships struct {
			MinSignedValue          float64 `yaml:"min_signed_value"`
			MaxSignedValue          float64 `yaml:"max_signed_value"`
			MinUnsignedValue        float64 `yaml:"min_unsigned_value"`
			MaxUnsignedValue        float64 `yaml:"max_unsigned_value"`
			DecayFamiliarityPerDay  float64 `yaml:"decay_familiarity_per_day"`
			DecayAffectionPerDay    float64 `yaml:"decay_affection_per_day"`
			DecayJealousyPerDay     float64 `yaml:"decay_jealousy_per_day"`
			DecayTrustPerDay        float64 `yaml:"decay_trust_per_day"`
			DecayGuiltPerDay        float64 `yaml:"decay_guilt_per_day"`
			RepeatDiminishingFactor float64 `yaml:"repeat_diminishing_factor"`
			DailyMinorCap           float64 `yaml:"daily_minor_cap"`
		} `yaml:"relationships"`
		LabelThresholds struct {
			AcquaintanceFamiliarity float64 `yaml:"acquaintance_familiarity"`
			FriendFamiliarity       float64 `yaml:"friend_familiarity"`
			FriendAffection         float64 `yaml:"friend_affection"`
			CloseFriendFamiliarity  float64 `yaml:"close_friend_familiarity"`
			CloseFriendAffection    float64 `yaml:"close_friend_affection"`
			CloseFriendTrust        float64 `yaml:"close_friend_trust"`
			AdmirationRespect       float64 `yaml:"admiration_respect"`
			CrushAttraction         float64 `yaml:"crush_attraction"`
			RivalJealousy           float64 `yaml:"rival_jealousy"`
			DislikeAffection        float64 `yaml:"dislike_affection"`
			HostilityAffection      float64 `yaml:"hostility_affection"`
			HostilityTrust          float64 `yaml:"hostility_trust"`
			DependencyThreshold     float64 `yaml:"dependency_threshold"`
			EstrangedGapDays        int     `yaml:"estranged_gap_days"`
			Hysteresis              float64 `yaml:"hysteresis"`
		} `yaml:"label_thresholds"`
		Memory struct {
			MaxRecentMemories int     `yaml:"max_recent_memories"`
			DecayPerDay       float64 `yaml:"decay_per_day"`
		} `yaml:"memory"`
		Commitments struct {
			MissedTrustPenalty       float64 `yaml:"missed_trust_penalty"`
			MissedAffectionPenalty   float64 `yaml:"missed_affection_penalty"`
			FulfilledTrustBonus      float64 `yaml:"fulfilled_trust_bonus"`
			FulfilledAffectionBonus  float64 `yaml:"fulfilled_affection_bonus"`
			LateGraceMinutes         int     `yaml:"late_grace_minutes"`
		} `yaml:"commitments"`
		Statistics struct {
			DailySnapshot bool `yaml:"daily_snapshot"`
		} `yaml:"statistics"`
	} `yaml:"social"`
}

type PsychologyConfig struct {
	Psychology struct {
		Enabled      bool   `yaml:"enabled"`
		ModelVersion string `yaml:"model_version"`
		SelfConcept  struct {
			Enabled               bool    `yaml:"enabled"`
			DiscrepancyEnabled    bool    `yaml:"discrepancy_enabled"`
			DimensionCount        int     `yaml:"dimension_count"`
			DefaultLearningRate   float64 `yaml:"default_learning_rate"`
			IdealOughtLearningRate float64 `yaml:"ideal_ought_learning_rate"`
			MaxDailyChange        float64 `yaml:"max_daily_change"`
			MaxSingleChange       float64 `yaml:"max_single_change"`
		} `yaml:"self_concept"`
		Appraisal struct {
			Enabled           bool    `yaml:"enabled"`
			MinimumRelevance  float64 `yaml:"minimum_relevance"`
			EnableReappraisal bool    `yaml:"enable_reappraisal"`
		} `yaml:"appraisal"`
		Attribution struct {
			Enabled           bool `yaml:"enabled"`
			AllowUnknownCause bool `yaml:"allow_unknown_cause"`
		} `yaml:"attribution"`
		Emotion struct {
			ComplexEmotionsEnabled bool               `yaml:"complex_emotions_enabled"`
			MetaEmotionsEnabled    bool               `yaml:"meta_emotions_enabled"`
			MaxMetaDepth           int                `yaml:"max_meta_depth"`
			MinimumIntensity       float64            `yaml:"minimum_intensity"`
			HalfLifeMinutes        map[string]float64 `yaml:"half_life_minutes"`
		} `yaml:"emotion"`
		Mood struct {
			Enabled                  bool    `yaml:"enabled"`
			SmoothingHalfLifeMinutes float64 `yaml:"smoothing_half_life_minutes"`
		} `yaml:"mood"`
		MemoryTrigger struct {
			Enabled           bool    `yaml:"enabled"`
			CooldownMinutes   int     `yaml:"cooldown_minutes"`
			MinimumSimilarity float64 `yaml:"minimum_similarity"`
		} `yaml:"memory_trigger"`
		Conflict struct {
			Enabled              bool `yaml:"enabled"`
			MaxHesitationMinutes int  `yaml:"max_hesitation_minutes"`
		} `yaml:"conflict"`
		SelfLearning struct {
			Enabled bool `yaml:"enabled"`
		} `yaml:"self_learning"`
		Trace struct {
			Enabled           bool    `yaml:"enabled"`
			MinimumImportance float64 `yaml:"minimum_importance"`
			RetainDays        int     `yaml:"retain_days"`
		} `yaml:"trace"`
		Experiment struct {
			EnableInterventions bool  `yaml:"enable_interventions"`
			Seed                int64 `yaml:"seed"`
		} `yaml:"experiment"`
	} `yaml:"psychology"`
}

type DriveInteractionRule struct {
	Source  string  `yaml:"source"`
	Target  string  `yaml:"target"`
	Weight  float64 `yaml:"weight"`
	Enabled bool    `yaml:"enabled"`
}

type DrivesConfig struct {
	Drives struct {
		EnableDriveSystem       bool `yaml:"enable_drive_system"`
		EnableSexualPsychology  bool `yaml:"enable_sexual_psychology"`
		EnableIdentitySystem    bool `yaml:"enable_identity_system"`
		EnablePreferenceSystem  bool `yaml:"enable_preference_system"`
		EnableDriveInteractions bool `yaml:"enable_drive_interactions"`
		EnableDriveConflicts    bool `yaml:"enable_drive_conflicts"`
		Defaults                struct {
			RecoveryRatePerHour          float64 `yaml:"recovery_rate_per_hour"`
			DecayRatePerHour             float64 `yaml:"decay_rate_per_hour"`
			SatisfactionDecayPerHour     float64 `yaml:"satisfaction_decay_per_hour"`
			FrustrationAccumPerHour      float64 `yaml:"frustration_accumulation_per_hour"`
			FrustrationReliefPerHour     float64 `yaml:"frustration_relief_rate_per_hour"`
			AdaptationRatePerDay         float64 `yaml:"adaptation_rate_per_day"`
			MaxStepInteractionDelta      float64 `yaml:"max_step_interaction_delta"`
		} `yaml:"defaults"`
		Conflict struct {
			Threshold       float64 `yaml:"threshold"`
			CooldownMinutes int     `yaml:"cooldown_minutes"`
		} `yaml:"conflict"`
		PopulationDistribution struct {
			GenderWeights map[string]float64 `yaml:"gender_weights"`
			MinAdultAge   int                `yaml:"min_adult_age"`
		} `yaml:"population_distribution"`
		Interactions []DriveInteractionRule `yaml:"interactions"`
	} `yaml:"drives"`
}

type AttractionConfig struct {
	Attraction struct {
		Enabled               bool `yaml:"enabled"`
		AttentionBudget       int  `yaml:"attention_budget"`
		WorkingMemoryCapacity int  `yaml:"working_memory_capacity"`
		ExpirationDays        int  `yaml:"expiration_days"`
		Mechanisms            struct {
			Familiarity            bool `yaml:"familiarity"`
			MereExposure           bool `yaml:"mere_exposure"`
			Novelty                bool `yaml:"novelty"`
			Habituation            bool `yaml:"habituation"`
			Similarity             bool `yaml:"similarity"`
			Complementarity        bool `yaml:"complementarity"`
			ReciprocalLiking       bool `yaml:"reciprocal_liking"`
			EmotionalAssociation   bool `yaml:"emotional_association"`
			MisattributionOfArousal bool `yaml:"misattribution_of_arousal"`
			Idealization           bool `yaml:"idealization"`
			HaloEffect             bool `yaml:"halo_effect"`
			SelfExpansion          bool `yaml:"self_expansion"`
			UncertaintyAttention   bool `yaml:"uncertainty_attention"`
			PsychologicalReactance bool `yaml:"psychological_reactance"`
			MimeticDesire          bool `yaml:"mimetic_desire"`
			ExpectancyViolation    bool `yaml:"expectancy_violation"`
		} `yaml:"mechanisms"`
		Weights struct {
			MereExposureGain           float64 `yaml:"mere_exposure_gain"`
			HabituationRatePerDay      float64 `yaml:"habituation_rate_per_day"`
			NoveltyDecayPerContact     float64 `yaml:"novelty_decay_per_contact"`
			NoveltyRecoveryPerDay      float64 `yaml:"novelty_recovery_per_day"`
			ArousalMisattributionWt    float64 `yaml:"arousal_misattribution_weight"`
			IdealizationWeight         float64 `yaml:"idealization_weight"`
			HaloEffectMaxBoost         float64 `yaml:"halo_effect_max_boost"`
			MimeticDesireWeight        float64 `yaml:"mimetic_desire_weight"`
			ReciprocityWeight          float64 `yaml:"reciprocity_weight"`
			SelfExpansionWeight        float64 `yaml:"self_expansion_weight"`
		} `yaml:"weights"`
		Rates struct {
			AestheticGrowthPerHour    float64 `yaml:"aesthetic_growth_per_hour"`
			AestheticDecayPerDay      float64 `yaml:"aesthetic_decay_per_day"`
			SexualGrowthPerHour       float64 `yaml:"sexual_growth_per_hour"`
			SexualDecayPerDay         float64 `yaml:"sexual_decay_per_day"`
			RomanticGrowthPerHour     float64 `yaml:"romantic_growth_per_hour"`
			RomanticDecayPerDay       float64 `yaml:"romantic_decay_per_day"`
			EmotionalGrowthPerHour    float64 `yaml:"emotional_growth_per_hour"`
			EmotionalDecayPerDay      float64 `yaml:"emotional_decay_per_day"`
			IntellectualGrowthPerHour float64 `yaml:"intellectual_growth_per_hour"`
			IntellectualDecayPerDay   float64 `yaml:"intellectual_decay_per_day"`
			SensualGrowthPerHour      float64 `yaml:"sensual_growth_per_hour"`
			SensualDecayPerDay        float64 `yaml:"sensual_decay_per_day"`
			SocialGrowthPerHour       float64 `yaml:"social_growth_per_hour"`
			SocialDecayPerDay         float64 `yaml:"social_decay_per_day"`
		} `yaml:"rates"`
	} `yaml:"attraction"`
}

type MetacognitionConfig struct {
	Metacognition struct {
		EnableSelfAwareness        bool `yaml:"enable_self_awareness"`
		EnableDesireMisattribution bool `yaml:"enable_desire_misattribution"`
		EnableMotivatedReasoning   bool `yaml:"enable_motivated_reasoning"`
		EnableCognitiveDissonance  bool `yaml:"enable_cognitive_dissonance"`
		EnableSelfDiscrepancy      bool `yaml:"enable_self_discrepancy"`
		EnableSelfDeception        bool `yaml:"enable_self_deception"`
		EnableConfirmationBias     bool `yaml:"enable_confirmation_bias"`
		EnableThoughtSuppression   bool `yaml:"enable_thought_suppression"`
		EnableReboundEffect        bool `yaml:"enable_rebound_effect"`
		EnableRumination           bool `yaml:"enable_rumination"`
		EnableAmbivalence          bool `yaml:"enable_ambivalence"`
		EnableImplicitMotivation   bool `yaml:"enable_implicit_motivation"`
		EnableImpressionManagement bool `yaml:"enable_impression_management"`
		EnablePsychodynamicSnap    bool `yaml:"enable_psychodynamic_snapshot"`

		MaxHypothesesPerSignal int `yaml:"max_hypotheses_per_signal"`
		MaxRuminationRecords   int `yaml:"max_rumination_records"`
		MaxSuppressionRecords  int `yaml:"max_suppression_records"`
		MaxDissonanceRecords   int `yaml:"max_dissonance_records"`
		MaxTraceHistory        int `yaml:"max_trace_history"`

		Awareness struct {
			BaseWeight       float64 `yaml:"base_weight"`
			SalienceWeight   float64 `yaml:"salience_weight"`
			StressPenalty    float64 `yaml:"stress_penalty"`
			DefensivePenalty float64 `yaml:"defensive_penalty"`
		} `yaml:"awareness"`
		Suppression struct {
			CognitiveLoadCost    float64 `yaml:"cognitive_load_cost"`
			ReboundLoadThreshold float64 `yaml:"rebound_load_threshold"`
		} `yaml:"suppression"`
		Motivation struct {
			MaxImplicitBonus       float64 `yaml:"max_implicit_bonus"`
			MaxTotalMotivationBonus float64 `yaml:"max_total_motivation_bonus"`
		} `yaml:"motivation"`
	} `yaml:"metacognition"`
}

type ExperienceConfig struct {
	Experience struct {
		EnableExperienceLearning     bool `yaml:"enable_experience_learning"`
		EnableRewardPrediction       bool `yaml:"enable_reward_prediction"`
		EnablePreferenceLearning     bool `yaml:"enable_preference_learning"`
		EnableRevealedPreference     bool `yaml:"enable_revealed_preference"`
		EnableHedonicAdaptation      bool `yaml:"enable_hedonic_adaptation"`
		EnableHabitLearning          bool `yaml:"enable_habit_learning"`
		EnableGeneralization         bool `yaml:"enable_experience_generalization"`
		EnableMemoryReappraisal      bool `yaml:"enable_memory_reappraisal"`
		EnableCounterfactualThinking bool `yaml:"enable_counterfactual_thinking"`
		EnableNostalgia              bool `yaml:"enable_nostalgia"`
		EnableSelfDiscovery          bool `yaml:"enable_self_discovery"`
		EnableAutobiographicalMemory bool `yaml:"enable_autobiographical_memory"`
		EnablePersonalNarrative      bool `yaml:"enable_personal_narrative"`
		EnablePeakEndRule            bool `yaml:"enable_peak_end_rule"`
		Learning                     struct {
			DefaultLearningRate       float64 `yaml:"default_learning_rate"`
			PositiveLearningRate      float64 `yaml:"positive_learning_rate"`
			NegativeLearningRate      float64 `yaml:"negative_learning_rate"`
			MaxSinglePreferenceChange float64 `yaml:"max_single_preference_change"`
			MinEvidenceForDiscovery   int     `yaml:"min_evidence_for_discovery"`
			HabitFormationRate        float64 `yaml:"habit_formation_rate"`
			HabitDecayPerDay          float64 `yaml:"habit_decay_per_day"`
			HedonicAdaptationRate     float64 `yaml:"hedonic_adaptation_rate"`
		} `yaml:"learning"`
		DelayedEvaluationDays []int `yaml:"delayed_evaluation_days"`
		MaxExperienceHistory  int   `yaml:"max_experience_history"`
		MaxMilestones         int   `yaml:"max_milestones"`
	} `yaml:"experience"`
}

type Bundle struct {
	RootDir       string
	World         WorldConfig
	Characters    []CharacterConfig
	Behaviors     BehaviorsConfig
	LLM           LLMConfig
	Social        SocialConfig
	Psychology    PsychologyConfig
	Drives        DrivesConfig
	Attraction    AttractionConfig
	Metacognition MetacognitionConfig
	Experience    ExperienceConfig
	RelCognition  RelCognitionConfig
	Courtship     CourtshipConfig
	Intimacy      IntimacyConfig
	Consent       ConsentConfig
	IntimateForms IntimateFormsConfig
	RelStructures RelStructuresConfig
	PostIntimacy  PostIntimacyConfig
	SocialInfo    SocialInfoConfig
	LongTerm      LongTermConfig
	Conflict      ConflictConfig
	Goals         GoalsConfig
	Tasks         TasksConfig
	PsychSexual   PsychSexualModuleConfig
	Motivation    MotivationConfig
	PrivateSpace      PrivateSpaceConfig
	LivingArrangement LivingArrangementConfig
	Map               MapConfig
}

type LivingArrangementConfig struct {
	LivingArrangement struct {
		Enabled                 bool    `yaml:"enabled"`
		MinTrustForSleepover    float64 `yaml:"min_trust_for_sleepover"`
		MinTrustForCohabitation float64 `yaml:"min_trust_for_cohabitation"`
		MinInteractionsForCohab int     `yaml:"min_interactions_for_cohab"`
		ExpectationGapThreshold float64 `yaml:"expectation_gap_threshold"`
	} `yaml:"living_arrangement"`
}

type PrivateSpaceConfig struct {
	PrivateSpace struct {
		Enabled                bool  `yaml:"enabled"`
		JointActivitiesEnabled bool  `yaml:"joint_activities_enabled"`
		AllowPartnerAutoEntry  bool  `yaml:"allow_partner_auto_entry"`
		VisitCooldownSeconds   int64 `yaml:"visit_cooldown_seconds"`
		MaxGuestsPerHome       int   `yaml:"max_guests_per_home"`
	} `yaml:"private_space"`
}

type MotivationModuleEntry struct {
	Mode   string  `yaml:"mode"`
	Weight float64 `yaml:"weight"`
}

type MotivationConfig struct {
	Motivation struct {
		Preset         string                                      `yaml:"preset"`
		Modules        map[string]MotivationModuleEntry            `yaml:"modules"`
		AgentOverrides map[string]map[string]MotivationModuleEntry `yaml:"agent_overrides"`
	} `yaml:"motivation"`
}

type GoalMilestoneTemplate struct {
	ID            string `yaml:"id"`
	Title         string `yaml:"title"`
	RequiredTasks int    `yaml:"required_tasks"`
}

type GoalTemplateConfig struct {
	ID                        string                  `yaml:"id"`
	Category                  string                  `yaml:"category"`
	Semantics                 string                  `yaml:"semantics"`
	Title                     string                  `yaml:"title"`
	Description               string                  `yaml:"description"`
	SupportedInterests        []string                `yaml:"supported_interests"`
	SupportedProfessions      []string                `yaml:"supported_professions"`
	ArtifactType              string                  `yaml:"artifact_type"`
	RequiredDistinctLocations int                     `yaml:"required_distinct_locations"`
	Milestones                []GoalMilestoneTemplate `yaml:"milestones"`
}

type GoalsConfig struct {
	Enabled                   bool                   `yaml:"enabled"`
	GoalUtilityWeight         float64                `yaml:"goal_utility_weight"`
	MaxActiveProjects         int                    `yaml:"max_active_projects"`
	ReevaluateIntervalSeconds int64                  `yaml:"reevaluate_interval_seconds"`
	RetryBlockedAfterSeconds  int64                  `yaml:"retry_blocked_after_seconds"`
	Templates                 []GoalTemplateConfig   `yaml:"templates"`
}

type TaskTemplateConfig struct {
	ID           string `yaml:"id"`
	Action       string `yaml:"action"`
	DurationSec  int64  `yaml:"duration_sec"`
	EvidenceType string `yaml:"evidence_type"`
}

type TasksConfig struct {
	TaskTemplates []TaskTemplateConfig `yaml:"task_templates"`
}

type ConflictConfig struct {
	Enabled bool `yaml:"enabled"`
	Modules struct {
		ConflictTriggers        bool `yaml:"conflict_triggers"`
		ConflictAppraisal       bool `yaml:"conflict_appraisal"`
		ConflictAttribution     bool `yaml:"conflict_attribution"`
		NegativeSentiment       bool `yaml:"negative_sentiment"`
		EmotionalFlooding       bool `yaml:"emotional_flooding"`
		ConflictHandling        bool `yaml:"conflict_handling"`
		DemandWithdraw          bool `yaml:"demand_withdraw"`
		GrievanceMemory         bool `yaml:"grievance_memory"`
		Resentment              bool `yaml:"resentment"`
		CommunicationWithdrawal bool `yaml:"communication_withdrawal"`
		ConflictRepair          bool `yaml:"conflict_repair"`
		Apology                 bool `yaml:"apology"`
		Forgiveness             bool `yaml:"forgiveness"`
		TrustRecovery           bool `yaml:"trust_recovery"`
		RelationshipResilience  bool `yaml:"relationship_resilience"`
	} `yaml:"modules"`
	Dynamics struct {
		ConflictMergeWindowHours            float64 `yaml:"conflict_merge_window_hours"`
		FloodingDecayPerHour                float64 `yaml:"flooding_decay_per_hour"`
		AngerDecayPerHour                   float64 `yaml:"anger_decay_per_hour"`
		ResentmentDecayPerDay               float64 `yaml:"resentment_decay_per_day"`
		RepairCooldownHours                 float64 `yaml:"repair_cooldown_hours"`
		HostileAttributionWeight            float64 `yaml:"hostile_attribution_weight"`
		NegativeSentimentWeight             float64 `yaml:"negative_sentiment_weight"`
		TrustRecoveryPerFulfilledCommitment float64 `yaml:"trust_recovery_per_fulfilled_commitment"`
		MaxGrievancesPerPair                int     `yaml:"max_grievances_per_pair"`
		MaxEpisodesRetained                 int     `yaml:"max_episodes_retained"`
	} `yaml:"dynamics"`
}

type LongTermConfig struct {
	Enabled bool `yaml:"enabled"`
	Modules struct {
		PassionDynamics           bool `yaml:"passion_dynamics"`
		CompanionateLove          bool `yaml:"companionate_love"`
		RelationshipHabituation   bool `yaml:"relationship_habituation"`
		RelationshipBoredom       bool `yaml:"relationship_boredom"`
		SharedGrowth              bool `yaml:"shared_growth"`
		IdealSelfSupport          bool `yaml:"ideal_self_support"`
		RelationshipMaintenance   bool `yaml:"relationship_maintenance"`
		PartnerResponsiveness     bool `yaml:"partner_responsiveness"`
		PositiveEventSharing      bool `yaml:"positive_event_sharing"`
		SharedRoutines            bool `yaml:"shared_routines"`
		RelationshipEffort        bool `yaml:"relationship_effort"`
		StressTransfer            bool `yaml:"stress_transfer"`
		DyadicCoping              bool `yaml:"dyadic_coping"`
		RelationshipSatisfaction  bool `yaml:"relationship_satisfaction"`
		RelationshipPhaseAnalysis bool `yaml:"relationship_phase_analysis"`
		SharedMilestones          bool `yaml:"shared_milestones"`
		RelationshipIdentity      bool `yaml:"relationship_identity"`
	} `yaml:"modules"`
	Passion struct {
		RecoveryRatePerDay            float64 `yaml:"recovery_rate_per_day"`
		HabituationRatePerInteraction float64 `yaml:"habituation_rate_per_interaction"`
		NoveltyRecoveryPerNewActivity float64 `yaml:"novelty_recovery_per_new_activity"`
		StressDampeningWeight         float64 `yaml:"stress_dampening_weight"`
	} `yaml:"passion"`
	Satisfaction struct {
		TauDailyHours    float64 `yaml:"tau_daily_hours"`
		TauWeeklyHours   float64 `yaml:"tau_weekly_hours"`
		TauLongTermHours float64 `yaml:"tau_long_term_hours"`
	} `yaml:"satisfaction"`
	Maintenance struct {
		EffortFatiguePerInteraction float64 `yaml:"effort_fatigue_per_interaction"`
		FatigueRecoveryPerDay       float64 `yaml:"fatigue_recovery_per_day"`
	} `yaml:"maintenance"`
	PhaseAnalysis struct {
		HysteresisMargin float64 `yaml:"hysteresis_margin"`
		MinPhaseDays     int     `yaml:"min_phase_days"`
	} `yaml:"phase_analysis"`
	Performance struct {
		MaxTrajectoryPoints int `yaml:"max_trajectory_points"`
		MaxMilestones       int `yaml:"max_milestones"`
	} `yaml:"performance"`
}

type SocialInfoConfig struct {
	Enabled bool `yaml:"enabled"`
	Modules struct {
		SocialInformation       bool `yaml:"social_information"`
		IndividualBeliefs       bool `yaml:"individual_beliefs"`
		InformationEvidence     bool `yaml:"information_evidence"`
		InformationProvenance   bool `yaml:"information_provenance"`
		InformationTransmission bool `yaml:"information_transmission"`
		RumorDynamics           bool `yaml:"rumor_dynamics"`
		SourceMemory            bool `yaml:"source_memory"`
		BeliefCorrection        bool `yaml:"belief_correction"`
		SocialIdentity          bool `yaml:"social_identity"`
		PersonalSecrets         bool `yaml:"personal_secrets"`
		SharedSecrets           bool `yaml:"shared_secrets"`
		PrivacyManagement       bool `yaml:"privacy_management"`
		SelfConcealment         bool `yaml:"self_concealment"`
		ReputationDynamics      bool `yaml:"reputation_dynamics"`
		CollectiveBeliefs       bool `yaml:"collective_beliefs"`
		PluralisticIgnorance    bool `yaml:"pluralistic_ignorance"`
		SocialExpression        bool `yaml:"social_expression"`
	} `yaml:"modules"`
	BeliefUpdate struct {
		BaseEvidenceWeight     float64 `yaml:"base_evidence_weight"`
		RepeatedOriginDiscount float64 `yaml:"repeated_origin_discount"`
		FamiliarityGainPerHear float64 `yaml:"familiarity_gain_per_hear"`
		DecayPerHour           float64 `yaml:"decay_per_hour"`
	} `yaml:"belief_update"`
	RumorDynamics struct {
		DetailLossProb          float64 `yaml:"detail_loss_prob"`
		InterpretationShiftProb float64 `yaml:"interpretation_shift_prob"`
	} `yaml:"rumor_dynamics"`
	Secrets struct {
		MaxSecretsPerAgent int `yaml:"max_secrets_per_agent"`
	} `yaml:"secrets"`
	Performance struct {
		MaxBeliefsPerAgent       int `yaml:"max_beliefs_per_agent"`
		MaxTransmissionsRetained int `yaml:"max_transmissions_retained"`
	} `yaml:"performance"`
}

type PostIntimacyConfig struct {
	Enabled bool `yaml:"enabled"`
	Modules struct {
		PostIntimacyPsychology      bool `yaml:"post_intimacy_psychology"`
		EmotionalAftereffects       bool `yaml:"emotional_aftereffects"`
		DelayedEmotionalEvaluation  bool `yaml:"delayed_emotional_evaluation"`
		AttachmentResponse          bool `yaml:"attachment_response"`
		EmotionalDistancing         bool `yaml:"emotional_distancing"`
		PostExperienceAffect        bool `yaml:"post_experience_affect"`
		VulnerabilityResponse       bool `yaml:"vulnerability_response"`
		ReassuranceSeeking          bool `yaml:"reassurance_seeking"`
		PostExperienceExpectation   bool `yaml:"post_experience_expectation"`
		IntimacyRegret              bool `yaml:"intimacy_regret"`
		LongingProfile              bool `yaml:"longing_profile"`
		RelationshipReevaluation    bool `yaml:"relationship_reevaluation"`
		IntimateMemoryConsolidation bool `yaml:"intimate_memory_consolidation"`
	} `yaml:"modules"`
	Aftereffects struct {
		ShortTermDecayPerHour float64 `yaml:"short_term_decay_per_hour"`
		DelayedRisePerHour    float64 `yaml:"delayed_rise_per_hour"`
		DelayedDecayPerHour   float64 `yaml:"delayed_decay_per_hour"`
		MaxEffectImpact       float64 `yaml:"max_effect_impact"`
		MaxHistoryPerState    int     `yaml:"max_history_per_state"`
	} `yaml:"aftereffects"`
	DelayedEvaluationHours []float64 `yaml:"delayed_evaluation_hours"`
}

type RelStructuresConfig struct {
	Enabled bool `yaml:"enabled"`
	Modules struct {
		RelationshipStructure        bool `yaml:"relationship_structure"`
		RelationshipStructureProfile bool `yaml:"relationship_structure_profile"`
		RelationshipAcceptance       bool `yaml:"relationship_acceptance"`
		ExclusivityDimensions        bool `yaml:"exclusivity_dimensions"`
		RelationshipNegotiation      bool `yaml:"relationship_negotiation"`
		MultiPartyAgreement          bool `yaml:"multi_party_agreement"`
		RelationshipNetwork          bool `yaml:"relationship_network"`
		RelationshipPriority         bool `yaml:"relationship_priority"`
		RelationshipResourceAlloc    bool `yaml:"relationship_resource_allocation"`
		RelationshipFairness         bool `yaml:"relationship_fairness"`
		Compersion                   bool `yaml:"compersion"`
		RelationshipComparison       bool `yaml:"relationship_comparison"`
		RelationshipStructureLearn   bool `yaml:"relationship_structure_learning"`
	} `yaml:"modules"`
	Defaults struct {
		DailyAvailableSocialHours float64 `yaml:"daily_available_social_hours"`
		AttentionBudget           float64 `yaml:"attention_budget"`
		CompersionWeight          float64 `yaml:"compersion_weight"`
		FairnessSensitivity       float64 `yaml:"fairness_sensitivity"`
		MaxTimelineEntries        int     `yaml:"max_timeline_entries"`
	} `yaml:"defaults"`
}

type IntimateFormsConfig struct {
	Enabled bool `yaml:"enabled"`
	Modules struct {
		EnableIntimateRelationships    bool `yaml:"enable_intimate_relationships"`
		EnableIntimateExperienceEvents bool `yaml:"enable_intimate_experience_events"`
		EnableRelationshipFormAnalysis bool `yaml:"enable_relationship_form_analysis"`
		EnableRelationshipHistory      bool `yaml:"enable_relationship_history"`
		EnableIntimacyExpectation      bool `yaml:"enable_intimacy_expectation"`
		EnableIntimacyLearning         bool `yaml:"enable_intimacy_learning"`
		EnableRelationshipTimeline     bool `yaml:"enable_relationship_timeline"`
	} `yaml:"modules"`
	Classification struct {
		CloseFriendIntimacyThreshold float64 `yaml:"close_friend_intimacy_threshold"`
		UnrequitedRomanticThreshold  float64 `yaml:"unrequited_romantic_threshold"`
		SituationshipIntimacyThresh  float64 `yaml:"situationship_intimacy_threshold"`
		AsymmetryGapThreshold        float64 `yaml:"asymmetry_gap_threshold"`
	} `yaml:"relationship_classification"`
	Timeline struct {
		MaxEntriesPerTimeline int `yaml:"max_entries_per_timeline"`
	} `yaml:"relationship_timeline"`
	Privacy struct {
		DefaultPrivateIntimacy bool `yaml:"default_private_intimacy"`
		AllowAutoBroadcast     bool `yaml:"allow_auto_broadcast"`
	} `yaml:"relationship_privacy"`
}

type ConsentConfig struct {
	Enabled bool `yaml:"enabled"`
	Modules struct {
		AutonomyProfile         bool `yaml:"autonomy_profile"`
		AutonomousMotivation    bool `yaml:"autonomous_motivation"`
		ControlledMotivation    bool `yaml:"controlled_motivation"`
		PsychologicalPressure   bool `yaml:"psychological_pressure"`
		Willingness             bool `yaml:"willingness"`
		Readiness               bool `yaml:"readiness"`
		SelfSilencing           bool `yaml:"self_silencing"`
		Assertiveness           bool `yaml:"assertiveness"`
		BoundaryLearning        bool `yaml:"boundary_learning"`
		PowerAsymmetry          bool `yaml:"power_asymmetry"`
		RelationshipNegotiation bool `yaml:"relationship_negotiation"`
		ConsentLifecycle        bool `yaml:"consent_lifecycle"`
		InteractionValidation   bool `yaml:"interaction_validation"`
	} `yaml:"modules"`
	AutonomyProfile struct {
		DefaultAssertiveness       float64 `yaml:"default_assertiveness"`
		DefaultBoundaryAwareness   float64 `yaml:"default_boundary_awareness"`
		DefaultPeoplePleasing      float64 `yaml:"default_people_pleasing"`
		DefaultSelfSilencing       float64 `yaml:"default_self_silencing"`
	} `yaml:"autonomy_profile"`
	Willingness struct {
		DefaultExpiryHours     float64 `yaml:"default_expiry_hours"`
		MinReadinessForWilling float64 `yaml:"min_readiness_for_willing"`
	} `yaml:"willingness"`
	ConsentLifecycle struct {
		DefaultValidityHours       float64 `yaml:"default_validity_hours"`
		RequireExplicitVersionMatch bool   `yaml:"require_explicit_version_match"`
		MinAdultAge                int     `yaml:"min_adult_age"`
	} `yaml:"consent_lifecycle"`
	BoundaryLearning struct {
		RespectSafetyGain        float64 `yaml:"respect_safety_gain"`
		RespectAssertivenessGain float64 `yaml:"respect_assertiveness_gain"`
	} `yaml:"boundary_learning"`
	PowerAsymmetry struct {
		CoercionThreshold float64 `yaml:"coercion_threshold"`
		SafeDeclineMin    float64 `yaml:"safe_decline_min"`
	} `yaml:"power_asymmetry"`
}

type IntimacyConfig struct {
	Enabled bool `yaml:"enabled"`
	Modules struct {
		IntimacyPsychology  bool `yaml:"intimacy_psychology"`
		EmotionalCoupling   bool `yaml:"emotional_coupling"`
		IntimacyMotivation  bool `yaml:"intimacy_motivation"`
		DesireActivation    bool `yaml:"desire_activation"`
		ResponsiveDesire    bool `yaml:"responsive_desire"`
		IntimacyExpectation bool `yaml:"intimacy_expectation"`
		IntimacyMeaning     bool `yaml:"intimacy_meaning"`
		AttachmentDynamics  bool `yaml:"attachment_dynamics"`
		IntimacyAvoidance   bool `yaml:"intimacy_avoidance"`
		EmotionalCloseness  bool `yaml:"emotional_closeness"`
		IntimacyConflict    bool `yaml:"intimacy_conflict"`
	} `yaml:"modules"`
	EmotionalCoupling struct {
		GlobalDamping               float64            `yaml:"global_damping"`
		BaselineRecoveryRatePerHour float64            `yaml:"baseline_recovery_rate_per_hour"`
		MaxContributionPerRule      float64            `yaml:"max_contribution_per_rule"`
		SaturationK                 float64            `yaml:"saturation_k"`
		DefaultWeights              map[string]float64 `yaml:"default_weights"`
	} `yaml:"emotional_coupling"`
	DesireActivation struct {
		SpontaneousWeight       float64 `yaml:"spontaneous_weight"`
		ResponsiveWeight        float64 `yaml:"responsive_weight"`
		StressInhibitionWeight  float64 `yaml:"stress_inhibition_weight"`
		FatigueInhibitionWeight float64 `yaml:"fatigue_inhibition_weight"`
	} `yaml:"desire_activation"`
	IntimacyAvoidance struct {
		HysteresisMargin        float64 `yaml:"hysteresis_margin"`
		MinStateDurationHours   float64 `yaml:"min_state_duration_hours"`
		AutonomyThreatThreshold float64 `yaml:"autonomy_threat_threshold"`
	} `yaml:"intimacy_avoidance"`
	AttachmentDynamics struct {
		AnxietyDecayPerHour   float64 `yaml:"anxiety_decay_per_hour"`
		AvoidanceDecayPerHour float64 `yaml:"avoidance_decay_per_hour"`
		SecurityGainPerPos    float64 `yaml:"security_gain_per_positive_interaction"`
	} `yaml:"attachment_dynamics"`
	IntimacyConflict struct {
		InternalTensionThreshold float64 `yaml:"internal_tension_threshold"`
	} `yaml:"intimacy_conflict"`
	Performance struct {
		MaxTracesPerTarget int `yaml:"max_traces_per_target"`
		MinAdultAge        int `yaml:"min_adult_age"`
	} `yaml:"performance"`
}

type CourtshipConfig struct {
	Enabled bool `yaml:"enabled"`
	Modules struct {
		RomanticMotivation    bool `yaml:"romantic_motivation"`
		SocialOpportunity     bool `yaml:"social_opportunity"`
		SocialSignals         bool `yaml:"social_signals"`
		SignalInterpretation  bool `yaml:"signal_interpretation"`
		BoundedSignalingGame  bool `yaml:"bounded_signaling_game"`
		ProspectRiskEval      bool `yaml:"prospect_risk_evaluation"`
		ImpressionManagement  bool `yaml:"impression_management"`
		Invitations           bool `yaml:"invitations"`
		RomanticDisclosure    bool `yaml:"romantic_disclosure"`
		RomanticLearning      bool `yaml:"romantic_learning"`
	} `yaml:"modules"`
	CourtshipProfile struct {
		DefaultInitiative             float64 `yaml:"default_initiative"`
		DefaultExpressiveness         float64 `yaml:"default_expressiveness"`
		DefaultDirectness             float64 `yaml:"default_directness"`
		DefaultRejectionSensitivity   float64 `yaml:"default_rejection_sensitivity"`
		DefaultLossAversion           float64 `yaml:"default_loss_aversion"`
		DefaultRiskTolerance          float64 `yaml:"default_risk_tolerance"`
		DefaultPatience               float64 `yaml:"default_patience"`
		DefaultFriendshipPreservation float64 `yaml:"default_friendship_preservation"`
	} `yaml:"courtship_profile"`
	CourtshipMotivation struct {
		MinAttractionForInterest float64 `yaml:"min_attraction_for_interest"`
		InterestGrowthRate       float64 `yaml:"interest_growth_rate"`
		InterestDecayPerHour     float64 `yaml:"interest_decay_per_hour"`
		ReadinessBaseline        float64 `yaml:"readiness_baseline"`
	} `yaml:"courtship_motivation"`
	RomanticActions struct {
		MaxCandidatesPerEval int     `yaml:"max_candidates_per_eval"`
		WaitBaseUtility      float64 `yaml:"wait_base_utility"`
		TimeCostWeight       float64 `yaml:"time_cost_weight"`
		AttentionBudget      int     `yaml:"attention_budget"`
	} `yaml:"romantic_actions"`
	SocialOpportunity struct {
		DefaultExpiryHours           float64 `yaml:"default_expiry_hours"`
		PublicAudiencePressureWeight float64 `yaml:"public_audience_pressure_weight"`
		InterruptionCostWeight       float64 `yaml:"interruption_cost_weight"`
	} `yaml:"social_opportunity"`
	SocialSignals struct {
		BaseObservationProb      float64 `yaml:"base_observation_prob"`
		TransparencyIllusionBias float64 `yaml:"transparency_illusion_bias"`
		SpotlightEffectBias      float64 `yaml:"spotlight_effect_bias"`
		SignalExpiryHours        float64 `yaml:"signal_expiry_hours"`
	} `yaml:"social_signals"`
	SignalInterpretation struct {
		UnknownPrior            float64 `yaml:"unknown_prior"`
		EvidenceDedupWindowHrs  float64 `yaml:"evidence_dedup_window_hours"`
		MisinterpretationNoise  float64 `yaml:"misinterpretation_noise"`
	} `yaml:"signal_interpretation"`
	RomanticRisk struct {
		ProspectAlpha           float64 `yaml:"prospect_alpha"`
		ProspectBeta            float64 `yaml:"prospect_beta"`
		DefaultLambda           float64 `yaml:"default_lambda"`
		AnticipatedRegretWeight float64 `yaml:"anticipated_regret_weight"`
		FriendshipLossWeight    float64 `yaml:"friendship_loss_weight"`
	} `yaml:"romantic_risk"`
	RomanticUtility struct {
		EmotionalRewardWeight      float64 `yaml:"emotional_reward_weight"`
		RelationshipProgressWeight float64 `yaml:"relationship_progress_weight"`
		InformationGainWeight      float64 `yaml:"information_gain_weight"`
		ReliefWeight               float64 `yaml:"relief_weight"`
		RejectionCostWeight        float64 `yaml:"rejection_cost_weight"`
		EmbarrassmentCostWeight    float64 `yaml:"embarrassment_cost_weight"`
	} `yaml:"romantic_utility"`
	RomanticDisclosure struct {
		MinReadinessForProposal  float64 `yaml:"min_readiness_for_proposal"`
		MinInterestForExpression float64 `yaml:"min_interest_for_expression"`
	} `yaml:"romantic_disclosure"`
	Invitation struct {
		DefaultExpiryHours       float64 `yaml:"default_expiry_hours"`
		MaxActivePerAgent        int     `yaml:"max_active_per_agent"`
		CounterProposalAllowance bool    `yaml:"counter_proposal_allowance"`
	} `yaml:"invitation"`
	RomanticResponse struct {
		NeedTimeCooldownHours  float64 `yaml:"need_time_cooldown_hours"`
		ReciprocationThreshold float64 `yaml:"reciprocation_threshold"`
	} `yaml:"romantic_response"`
	RelationshipFormation struct {
		RequireMutualConfirmation      bool    `yaml:"require_mutual_confirmation"`
		InitialConfirmedTrustCap       float64 `yaml:"initial_confirmed_trust_cap"`
		InitialConfirmedSatisfactionCap float64 `yaml:"initial_confirmed_satisfaction_cap"`
	} `yaml:"relationship_formation"`
	RelationshipProposal struct {
		ExpiryHours float64 `yaml:"expiry_hours"`
	} `yaml:"relationship_proposal"`
	RomanticLearning struct {
		ConfidenceGainOnPositive   float64 `yaml:"confidence_gain_on_positive"`
		ConfidenceLossOnRejection  float64 `yaml:"confidence_loss_on_rejection"`
		MaxGeneralizationPenalty   float64 `yaml:"max_generalization_penalty"`
	} `yaml:"romantic_learning"`
}

type RelCognitionConfig struct {
	Enabled bool `yaml:"enabled"`
	Modules struct {
		EvidenceInference   bool `yaml:"evidence_inference"`
		MetaPerception      bool `yaml:"meta_perception"`
		CognitiveBiases     bool `yaml:"cognitive_biases"`
		Agreements          bool `yaml:"agreements"`
		Boundaries          bool `yaml:"boundaries"`
		ThirdPartyBeliefs   bool `yaml:"third_party_beliefs"`
		SocialDisclosure    bool `yaml:"social_disclosure"`
		DiscrepancyTracking bool `yaml:"discrepancy_tracking"`
	} `yaml:"modules"`
	SchemaDefaults struct {
		ExclusivityThreshold  float64 `yaml:"exclusivity_threshold"`
		CommitmentThreshold   float64 `yaml:"commitment_threshold"`
		IntimacyThreshold     float64 `yaml:"intimacy_threshold"`
		TrustThreshold        float64 `yaml:"trust_threshold"`
		FriendThreshold       float64 `yaml:"friend_threshold"`
		CloseFriendThreshold  float64 `yaml:"close_friend_threshold"`
		RomanceThreshold      float64 `yaml:"romance_threshold"`
		AmbiguityTolerance    float64 `yaml:"ambiguity_tolerance"`
		UncertaintyThreshold  float64 `yaml:"uncertainty_threshold"`
	} `yaml:"schema_defaults"`
	Evidence struct {
		MaxEventsPerPair    int                `yaml:"max_events_per_pair"`
		RecencyHalfLifeHours float64           `yaml:"recency_half_life_hours"`
		MinConfidenceFloor  float64            `yaml:"min_confidence_floor"`
		DiagnosticityWeights map[string]float64 `yaml:"diagnosticity_weights"`
	} `yaml:"evidence"`
	Biases struct {
		FalseConsensusWeight         float64 `yaml:"false_consensus_weight"`
		ProjectionWeight             float64 `yaml:"projection_weight"`
		WishfulThinkingWeight        float64 `yaml:"wishful_thinking_weight"`
		PluralisticIgnoranceThresh   float64 `yaml:"pluralistic_ignorance_threshold"`
		RejectionSensitivityWeight   float64 `yaml:"rejection_sensitivity_weight"`
	} `yaml:"biases"`
	Agreements struct {
		ProposalExpiryHours     float64 `yaml:"proposal_expiry_hours"`
		RequireMutualVersionMatch bool  `yaml:"require_mutual_version_match"`
	} `yaml:"agreements"`
	Discrepancy struct {
		SignificantGapThreshold float64 `yaml:"significant_gap_threshold"`
		UncertaintyDecayPerHour float64 `yaml:"uncertainty_decay_per_hour"`
	} `yaml:"discrepancy"`
	ThirdParty struct {
		MaxObserversPerPair       int     `yaml:"max_observers_per_pair"`
		ObservationConfidenceGain float64 `yaml:"observation_confidence_gain"`
		DecayPerHour              float64 `yaml:"decay_per_hour"`
	} `yaml:"third_party"`
	Performance struct {
		MaxActivePairsPerAgent  int     `yaml:"max_active_pairs_per_agent"`
		EvidenceRetentionHours  float64 `yaml:"evidence_retention_hours"`
	} `yaml:"performance"`
}

func LoadAll(rootDir string) (*Bundle, error) {
	b := &Bundle{RootDir: rootDir}

	if err := loadYAML(filepath.Join(rootDir, "configs", "world.yaml"), &b.World); err != nil {
		return nil, fmt.Errorf("load world.yaml: %w", err)
	}
	var cf CharactersFile
	if err := loadYAML(filepath.Join(rootDir, "configs", "characters.yaml"), &cf); err != nil {
		return nil, fmt.Errorf("load characters.yaml: %w", err)
	}
	b.Characters = cf.Characters

	if err := loadYAML(filepath.Join(rootDir, "configs", "behaviors.yaml"), &b.Behaviors); err != nil {
		return nil, fmt.Errorf("load behaviors.yaml: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "llm.yaml"), &b.LLM); err != nil {
		return nil, fmt.Errorf("load llm.yaml: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "social.yaml"), &b.Social); err != nil {
		return nil, fmt.Errorf("load social.yaml: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "psychology.yaml"), &b.Psychology); err != nil {
		return nil, fmt.Errorf("load psychology.yaml: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "drives.yaml"), &b.Drives); err != nil {
		return nil, fmt.Errorf("load drives.yaml: %w", err)
	}
	if err := validateDrivesConfig(&b.Drives); err != nil {
		return nil, fmt.Errorf("invalid drives.yaml: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "attraction.yaml"), &b.Attraction); err != nil {
		return nil, fmt.Errorf("load attraction.yaml: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "metacognition.yaml"), &b.Metacognition); err != nil {
		return nil, fmt.Errorf("load metacognition.yaml: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "experience.yaml"), &b.Experience); err != nil {
		return nil, fmt.Errorf("load experience.yaml: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "relationship_cognition.yaml"), &b.RelCognition); err != nil {
		return nil, fmt.Errorf("load relationship_cognition.yaml: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "courtship.yaml"), &b.Courtship); err != nil {
		return nil, fmt.Errorf("load courtship.yaml: %w", err)
	}
	if err := validateCourtshipConfig(&b.Courtship); err != nil {
		return nil, fmt.Errorf("invalid courtship.yaml: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "intimacy_psychology.yaml"), &b.Intimacy); err != nil {
		return nil, fmt.Errorf("load intimacy_psychology.yaml: %w", err)
	}
	if err := validateIntimacyConfig(&b.Intimacy); err != nil {
		return nil, fmt.Errorf("invalid intimacy_psychology.yaml: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "consent.yaml"), &b.Consent); err != nil {
		return nil, fmt.Errorf("load consent.yaml: %w", err)
	}
	if err := validateConsentConfig(&b.Consent); err != nil {
		return nil, fmt.Errorf("invalid consent.yaml: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "intimate_forms.yaml"), &b.IntimateForms); err != nil {
		return nil, fmt.Errorf("load intimate_forms.yaml: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "relationship_structures.yaml"), &b.RelStructures); err != nil {
		return nil, fmt.Errorf("load relationship_structures.yaml: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "post_intimacy.yaml"), &b.PostIntimacy); err != nil {
		return nil, fmt.Errorf("load post_intimacy.yaml: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "social_info.yaml"), &b.SocialInfo); err != nil {
		return nil, fmt.Errorf("load social_info.yaml: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "long_term_relationship.yaml"), &b.LongTerm); err != nil {
		return nil, fmt.Errorf("load long_term_relationship.yaml: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "conflict.yaml"), &b.Conflict); err != nil {
		return nil, fmt.Errorf("load conflict.yaml: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "goals.yaml"), &b.Goals); err != nil {
		return nil, fmt.Errorf("load goals.yaml: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "tasks.yaml"), &b.Tasks); err != nil {
		return nil, fmt.Errorf("load tasks.yaml: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "psychsexual.yaml"), &b.PsychSexual); err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("load psychsexual.yaml: %w", err)
		}
	}
	if err := ValidatePsychSexualConfig(&b.PsychSexual, b.Characters); err != nil {
		return nil, fmt.Errorf("invalid psychsexual config: %w", err)
	}
	if err := loadYAML(filepath.Join(rootDir, "configs", "motivation.yaml"), &b.Motivation); err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("load motivation.yaml: %w", err)
		}
	}
	b.PrivateSpace.PrivateSpace.Enabled = true
	b.PrivateSpace.PrivateSpace.JointActivitiesEnabled = true
	b.PrivateSpace.PrivateSpace.AllowPartnerAutoEntry = true
	b.PrivateSpace.PrivateSpace.VisitCooldownSeconds = 900
	b.PrivateSpace.PrivateSpace.MaxGuestsPerHome = 3
	if err := loadYAML(filepath.Join(rootDir, "configs", "private_space.yaml"), &b.PrivateSpace); err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("load private_space.yaml: %w", err)
		}
	}
	b.LivingArrangement.LivingArrangement.Enabled = true
	b.LivingArrangement.LivingArrangement.MinTrustForSleepover = 0.60
	b.LivingArrangement.LivingArrangement.MinTrustForCohabitation = 0.75
	b.LivingArrangement.LivingArrangement.MinInteractionsForCohab = 3
	b.LivingArrangement.LivingArrangement.ExpectationGapThreshold = 0.45
	if err := loadYAML(filepath.Join(rootDir, "configs", "living_arrangement.yaml"), &b.LivingArrangement); err != nil {
		if !os.IsNotExist(err) {
			return nil, fmt.Errorf("load living_arrangement.yaml: %w", err)
		}
	}

	mapPath := b.World.Map.File
	if !filepath.IsAbs(mapPath) {
		mapPath = filepath.Join(rootDir, mapPath)
	}
	rawMap, err := os.ReadFile(mapPath)
	if err != nil {
		return nil, fmt.Errorf("read map.json: %w", err)
	}
	if err := json.Unmarshal(rawMap, &b.Map); err != nil {
		return nil, fmt.Errorf("parse map.json: %w", err)
	}

	return b, nil
}

func loadYAML(path string, out any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(raw, out)
}

func validateDrivesConfig(c *DrivesConfig) error {
	d := c.Drives.Defaults
	if d.RecoveryRatePerHour < 0 || d.DecayRatePerHour < 0 || d.SatisfactionDecayPerHour < 0 || d.FrustrationAccumPerHour < 0 {
		return fmt.Errorf("rates must be non-negative")
	}
	if d.MaxStepInteractionDelta < 0 || d.MaxStepInteractionDelta > 1 {
		return fmt.Errorf("max_step_interaction_delta must be in [0,1]")
	}
	if c.Drives.PopulationDistribution.MinAdultAge <= 0 {
		c.Drives.PopulationDistribution.MinAdultAge = 18
	}
	return nil
}

func validateCourtshipConfig(c *CourtshipConfig) error {
	if c.RomanticRisk.DefaultLambda < 0 || c.RomanticRisk.ProspectAlpha <= 0 || c.RomanticRisk.ProspectBeta <= 0 {
		return fmt.Errorf("prospect parameters must be positive")
	}
	if c.Invitation.DefaultExpiryHours <= 0 {
		return fmt.Errorf("invitation.default_expiry_hours must be > 0")
	}
	if c.RomanticActions.AttentionBudget <= 0 {
		c.RomanticActions.AttentionBudget = 5
	}
	return nil
}

func validateIntimacyConfig(c *IntimacyConfig) error {
	if c.EmotionalCoupling.GlobalDamping < 0 || c.EmotionalCoupling.GlobalDamping > 1 {
		return fmt.Errorf("global_damping must be in [0,1]")
	}
	if c.EmotionalCoupling.SaturationK <= 0 {
		c.EmotionalCoupling.SaturationK = 1.4
	}
	if c.Performance.MinAdultAge <= 0 {
		c.Performance.MinAdultAge = 18
	}
	return nil
}

func validateConsentConfig(c *ConsentConfig) error {
	if c.ConsentLifecycle.MinAdultAge <= 0 {
		c.ConsentLifecycle.MinAdultAge = 18
	}
	if c.ConsentLifecycle.DefaultValidityHours <= 0 {
		c.ConsentLifecycle.DefaultValidityHours = 6.0
	}
	return nil
}

func checkFiniteRange(name string, v, lo, hi float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("%s must be finite", name)
	}
	if v < lo || v > hi {
		return fmt.Errorf("%s (%v) must be in [%v, %v]", name, v, lo, hi)
	}
	return nil
}

// ValidatePsychSexualConfig validates module-level and per-character psychsexual trait bounds.
func ValidatePsychSexualConfig(c *PsychSexualModuleConfig, chars []CharacterConfig) error {
	ps := &c.PsychSexual
	if ps.IntegrationMode == "" {
		if ps.Enabled || ps.ShadowMode {
			ps.IntegrationMode = "shadow"
		} else {
			ps.IntegrationMode = "off"
		}
	}
	switch ps.IntegrationMode {
	case "off", "shadow", "active":
	default:
		return fmt.Errorf("invalid integration_mode %q (supported: off | shadow | active)", ps.IntegrationMode)
	}
	if ps.ActiveDriveWeight <= 0 {
		ps.ActiveDriveWeight = 0.35
	}
	if ps.ActiveDriveWeight > 1.0 {
		return fmt.Errorf("active_drive_weight (%v) must be <= 1.0", ps.ActiveDriveWeight)
	}
	if ps.IntegrationMode == "off" {
		ps.Enabled = false
	}
	if ps.UpdateIntervalSimSeconds <= 0 {
		ps.UpdateIntervalSimSeconds = 300
	}
	if ps.MinAdultAge <= 0 {
		ps.MinAdultAge = 18
	}
	if ps.TelemetryLevel == "" {
		ps.TelemetryLevel = "Trace"
	}
	switch ps.TelemetryLevel {
	case "Summary", "Trace", "Debug":
	default:
		return fmt.Errorf("invalid telemetry_level %q", ps.TelemetryLevel)
	}
	if ps.StateChangeThreshold < 0 || math.IsNaN(ps.StateChangeThreshold) || math.IsInf(ps.StateChangeThreshold, 0) {
		return fmt.Errorf("state_change_threshold must be finite and >= 0")
	}

	dt := &ps.DefaultTraits
	if dt.LambdaP == 0 {
		dt.LambdaP = 0.15
	}
	if dt.LambdaC == 0 {
		dt.LambdaC = 0.60
	}
	if dt.Tau == 0 {
		dt.Tau = 0.15
	}
	for _, chk := range []struct {
		n      string
		v, l, h float64
	}{
		{"default_traits.ses", dt.SES, 0, 1},
		{"default_traits.sis1", dt.SIS1, 0, 1},
		{"default_traits.sis2", dt.SIS2, 0, 1},
		{"default_traits.wet", dt.Wet, 0, 1},
		{"default_traits.gamma", dt.Gamma, 0, 1},
		{"default_traits.alpha_gap", dt.AlphaGap, 0, 1.5},
		{"default_traits.lambda_p", dt.LambdaP, 0.0001, 10},
		{"default_traits.lambda_c", dt.LambdaC, 0.0001, 10},
		{"default_traits.tau", dt.Tau, 0.001, 10},
		{"default_traits.min_sis1", dt.MinSIS1, 0, 1},
		{"default_traits.min_sis2", dt.MinSIS2, 0, 1},
		{"default_traits.min_alpha_gap", dt.MinAlphaGap, 0, 1.5},
		{"default_traits.min_group_sis2", dt.MinGroupSIS2, 0, 1},
		{"default_traits.plasticity", dt.Plasticity, 0, 1},
	} {
		if err := checkFiniteRange(chk.n, chk.v, chk.l, chk.h); err != nil {
			return err
		}
	}

	for _, ch := range chars {
		if ch.PsychSexual == nil {
			continue
		}
		p := ch.PsychSexual
		ptrChecks := []struct {
			n      string
			ptr    *float64
			l, h   float64
		}{
			{"ses", p.SES, 0, 1},
			{"sis1", p.SIS1, 0, 1},
			{"sis2", p.SIS2, 0, 1},
			{"wet", p.Wet, 0, 1},
			{"gamma", p.Gamma, 0, 1},
			{"alpha_gap", p.AlphaGap, 0, 1.5},
			{"lambda_p", p.LambdaP, 0.0001, 10},
			{"lambda_c", p.LambdaC, 0.0001, 10},
			{"tau", p.Tau, 0.001, 10},
			{"min_sis1", p.MinSIS1, 0, 1},
			{"min_sis2", p.MinSIS2, 0, 1},
			{"min_alpha_gap", p.MinAlphaGap, 0, 1.5},
			{"min_group_sis2", p.MinGroupSIS2, 0, 1},
			{"plasticity", p.Plasticity, 0, 1},
		}
		for _, pc := range ptrChecks {
			if pc.ptr != nil {
				if err := checkFiniteRange(fmt.Sprintf("%s.psychsexual.%s", ch.ID, pc.n), *pc.ptr, pc.l, pc.h); err != nil {
					return err
				}
			}
		}
		if p.MinSIS1 != nil && p.SIS1 != nil && *p.MinSIS1 > *p.SIS1 {
			return fmt.Errorf("%s.psychsexual.min_sis1 (%v) > sis1 (%v)", ch.ID, *p.MinSIS1, *p.SIS1)
		}
		if p.MinSIS2 != nil && p.SIS2 != nil && *p.MinSIS2 > *p.SIS2 {
			return fmt.Errorf("%s.psychsexual.min_sis2 (%v) > sis2 (%v)", ch.ID, *p.MinSIS2, *p.SIS2)
		}
		if p.MinGroupSIS2 != nil && p.SIS2 != nil && *p.MinGroupSIS2 > *p.SIS2 {
			return fmt.Errorf("%s.psychsexual.min_group_sis2 (%v) > sis2 (%v)", ch.ID, *p.MinGroupSIS2, *p.SIS2)
		}
		if p.MinAlphaGap != nil && p.AlphaGap != nil && *p.MinAlphaGap > *p.AlphaGap {
			return fmt.Errorf("%s.psychsexual.min_alpha_gap (%v) > alpha_gap (%v)", ch.ID, *p.MinAlphaGap, *p.AlphaGap)
		}
		for pref, val := range p.Preferences {
			if err := checkFiniteRange(fmt.Sprintf("%s.psychsexual.preferences.%s", ch.ID, pref), val, 0, 1); err != nil {
				return err
			}
		}
	}
	return nil
}
