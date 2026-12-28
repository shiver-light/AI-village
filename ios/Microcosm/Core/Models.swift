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

struct WorldTemplateItem: Identifiable, Decodable, Hashable {
    var id: String { metadata.id }
    let metadata: TemplateMeta
    let population: TemplatePop
    let scenario_rules: TemplateRules
    let motivation: TemplateMotivation
    let runtime: TemplateRuntime
    let initial_state: TemplateInitialState

    struct TemplateMeta: Decodable, Hashable {
        let id: String
        let name: String
        let description: String
        let version: Int
        let built_in: Bool
    }
    struct TemplatePop: Decodable, Hashable {
        let count: Int
        let min_age: Int
        let max_age: Int
        let personality_mode: String
        let generation_mode: String
    }
    struct TemplateRules: Decodable, Hashable {
        let daily_schedule_mode: String
        let end_condition: String
        let max_days: Int
    }
    struct TemplateMotivation: Decodable, Hashable {
        let preset: String
        let psychsexual_mode: String
        let psychsexual_active_weight: Double
    }
    struct TemplateRuntime: Decodable, Hashable {
        let default_days: Int
        let time_scale: Double
        let step_seconds: Double
    }
    struct TemplateInitialState: Decodable, Hashable {
        let relationship_mode: String
    }
}

struct CharacterTemplateItem: Identifiable, Codable, Hashable {
    let id: String
    let name: String
    let age: Int
    let occupation: String
    let personality: CharacterPersonalityItem?
}

struct CharacterPersonalityItem: Codable, Hashable {
    let openness: Double
    let conscientiousness: Double
    let extraversion: Double
    let agreeableness: Double
    let neuroticism: Double
    let empathy: Double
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
