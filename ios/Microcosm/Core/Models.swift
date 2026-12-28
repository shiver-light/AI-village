import Foundation

struct WorldSummary: Identifiable, Decodable, Hashable {
    var id: String { world_id }
    let world_id: String
    var world_name: String
    let seed: Int64
    let population: Int
    let created_at_unix: Int64
    let updated_at_unix: Int64
    let is_open: Bool
    let state: String?
    let day: Int?
    let time: String?
    let world_seconds: Int64?
    let archived: Bool?
    let last_event: String?
}

struct WorldStateDetail: Decodable {
    let world_id: String
    let world_name: String
    let day: Int
    let date: String
    let time: String
    let world_seconds: Int64
    let season: String
    let phase: String
    let weather: String
    let population: Int
    let event_seq: Int64
    let steps_run: Int64
    let db_size_bytes: Int64
    let paused: Bool
    let time_scale: Double
}

struct AgentSummary: Identifiable, Decodable, Hashable {
    let id: String
    let name: String
    let age: Int
    let occupation: String
    let home_id: String?
    let workplace_id: String?
    let source_profile_id: String?
    let profile_version: Int?
    let current_action: AgentActionSummary?
    let personality: PersonalitySummary?
    let emotions: EmotionSummary?
    let needs: NeedsSummary?
}

struct AgentActionSummary: Decodable, Hashable {
    let type: String?
    let target: String?
    let status: String?
}

struct PersonalitySummary: Decodable, Hashable {
    let openness: Double?
    let conscientiousness: Double?
    let extraversion: Double?
    let agreeableness: Double?
    let neuroticism: Double?
    let empathy: Double?
}

struct EmotionSummary: Decodable, Hashable {
    let happiness: Double?
    let anxiety: Double?
    let loneliness: Double?
}

struct NeedsSummary: Decodable, Hashable {
    let hunger: Double?
    let energy: Double?
    let social: Double?
}

struct WorldEventItem: Identifiable, Decodable, Hashable {
    var id: String { event_id }
    let event_id: String
    let sequence: Int64
    let world_time: Int64
    let event_type: String
    let summary: String
}

struct WorldTemplateItem: Identifiable, Codable, Hashable {
    var id: String { metadata.id }
    var schema_version: Int?
    var metadata: TemplateMeta
    var population: TemplatePop
    var environment: TemplateEnv?
    var scenario_rules: TemplateRules
    var motivation: TemplateMotivation
    var psychology: TemplatePsychology?
    var evolution: TemplateEvolution?
    var runtime: TemplateRuntime
    var initial_state: TemplateInitialState

    struct TemplateMeta: Codable, Hashable {
        var id: String
        var name: String
        var description: String
        var version: Int
        var built_in: Bool
    }
    struct TemplatePop: Codable, Hashable {
        var count: Int
        var min_age: Int
        var max_age: Int
        var personality_mode: String
        var generation_mode: String
    }
    struct TemplateLocation: Identifiable, Codable, Hashable {
        var id: String
        var name: String
        var type: String
        var capacity: Int
        var privacy: Double
        var accessible: Bool
        var allowed_activities: [String]?
        var available_resources: [String]?
        var connected_to: [String]?
    }
    struct TemplateEnv: Codable, Hashable {
        var map_id: String
        var map_file: String
        var enclosure: String
        var locations: [TemplateLocation]
    }
    struct TemplateRules: Codable, Hashable {
        var daily_schedule_mode: String
        var group_tasks: [String]?
        var random_task_pool: [String]?
        var allow_cooperation: Bool?
        var allow_competition: Bool?
        var free_grouping: Bool?
        var resource_limits: String?
        var end_condition: String
        var max_days: Int
    }
    struct TemplateMotivation: Codable, Hashable {
        var preset: String
        var psychsexual_mode: String
        var psychsexual_active_weight: Double
    }
    struct TemplatePsychology: Codable, Hashable {
        var dual_control_enabled: Bool
        var attraction_enabled: Bool
        var metacognition_enabled: Bool
        var courtship_enabled: Bool
        var intimacy_enabled: Bool
        var consent_enabled: Bool
    }
    struct TemplateEvolution: Codable, Hashable {
        var evolution_enabled: Bool
        var individual_adaptation: Bool
        var directional_adaptation: Bool
        var coupled_evolution: Bool
        var shame_mode: Bool
    }
    struct TemplateRuntime: Codable, Hashable {
        var default_days: Int
        var time_scale: Double
        var step_seconds: Double
        var disable_llm: Bool?
    }
    struct TemplateInitialState: Codable, Hashable {
        var relationship_mode: String
    }
}

struct ValidationIssueItem: Identifiable, Decodable, Hashable {
    var id: String { "\(level)_\(field)_\(message)" }
    let level: String
    let field: String
    let message: String
}

struct ValidationReportItem: Decodable {
    let valid: Bool
    let errors: [ValidationIssueItem]
    let warnings: [ValidationIssueItem]
}

struct TrialRunResultItem: Decodable {
    let template_id: String
    let valid: Bool
    let initialized: Bool
    let population: Int
    let agents_active: Int
    let event_count: Int64
    let locations_visited: [String]?
    let invariant_violations: Int
    let elapsed_ms: Double
    let error: String?
}

struct CharacterTemplateItem: Identifiable, Codable, Hashable {
    var id: String
    var name: String
    var gender: String?
    var age: Int
    var occupation: String
    var gender_identity: String?
    var education: String?
    var bio: String?
    var avatar_id: String?
    var preset_id: String?
    var relationship_values: String?
    var evolution_enabled: Bool?
    var goals: [String]?
    var likes: [String]?
    var dislikes: [String]?
    var personality: CharacterPersonalityItem?
    var psychsexual: PsychSexualTraitsItem?
}

struct CharacterPersonalityItem: Codable, Hashable {
    var openness: Double
    var conscientiousness: Double
    var extraversion: Double
    var agreeableness: Double
    var neuroticism: Double
    var empathy: Double
    var jealousy: Double?
    var honesty: Double?
    var ambition: Double?
    var self_esteem: Double?
    var curiosity: Double?
    var independence: Double?
}

struct PsychSexualTraitsItem: Codable, Hashable {
    var preset: String?
    var ses: Double?
    var sis1: Double?
    var sis2: Double?
    var wet: Double?
    var gamma: Double?
    var alpha_gap: Double?
    var plasticity: Double?
}

struct AgentPresetItem: Identifiable, Decodable, Hashable {
    let id: String
    let name: String
    let chinese_name: String
    let description: String
    let personality: CharacterPersonalityItem
}

struct ParameterMetadataItem: Identifiable, Decodable, Hashable {
    var id: String { field_id }
    let field_id: String
    let english_name: String
    let chinese_name: String
    let module: String
    let category: String
    let min: Double
    let max: Double
    let default_value: Double
    let editable: Bool
    let psych_meaning: String
    let engine_role: String
}

struct BuildingViewItem: Identifiable, Decodable, Hashable {
    let id: String
    let name: String
    let type: String
    let x: Int
    let y: Int
    let w: Int
    let h: Int
    let capacity: Int
    let occupants: Int
    let privacy: Double
}

struct MapLayoutItem: Decodable {
    let world_id: String
    let world_name: String
    let template: String
    let width: Int
    let height: Int
    let day: Int
    let phase: String
    let weather: String
    let buildings: [BuildingViewItem]
}

struct AgentAppearanceItem: Decodable, Hashable {
    let clothing_color: String
    let hair_color: String
    let hair_style: String
    let height: Double
    let accessory: String
}

struct AgentObservationItem: Identifiable, Decodable, Hashable {
    let id: String
    let name: String
    let gender: String
    let age: Int
    let occupation: String
    let x: Double
    let y: Double
    let indoors: Bool
    let building_id: String
    let action_type: String
    let action_target: String
    let behavior_visual: String
    let dominant_emotion: String
    let happiness: Double
    let anxiety: Double
    let appearance: AgentAppearanceItem
}

struct LocationDetailItem: Identifiable, Decodable, Hashable {
    let id: String
    let name: String
    let type: String
    let capacity: Int
    let privacy: Double
    let occupant_ids: [String]?
    let occupants: [String]?
    let recent_events: [String]?
}

struct DailyChronicleItem: Decodable {
    let day: Int
    let total_events: Int
    let highlights: [String]?
    let relationship_notes: [String]?
    let conflict_notes: [String]?
    let group_notes: [String]?
    let goal_notes: [String]?
}

struct SchedulerJobResult: Decodable {
    let job_id: String
    let status: String
    let target_sim_seconds: Int64
    let completed_sim_seconds: Int64
    let progress_fraction: Double
    let elapsed_ms: Double
    let throttle_reason: String?
}
