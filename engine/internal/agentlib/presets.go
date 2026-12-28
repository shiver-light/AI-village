package agentlib

import "between-mountains/engine/internal/config"

type AgentPreset struct {
	ID          string                      `json:"id"`
	Name        string                      `json:"name"`
	ChineseName string                      `json:"chinese_name"`
	Description string                      `json:"description"`
	BuiltIn     bool                        `json:"built_in"`
	Personality config.CharacterPersonality `json:"personality"`
}

func BuiltInPresets() []AgentPreset {
	return []AgentPreset{
		{
			ID: "balanced", Name: "Balanced", ChineseName: "均衡型", Description: "各人格维度处于温和均衡区间", BuiltIn: true,
			Personality: config.CharacterPersonality{Openness: 0.58, Conscientiousness: 0.62, Extraversion: 0.55, Agreeableness: 0.64, Neuroticism: 0.36, Empathy: 0.64, Jealousy: 0.30, Honesty: 0.72, Ambition: 0.52, SelfEsteem: 0.62, Curiosity: 0.58, Independence: 0.56},
		},
		{
			ID: "introverted", Name: "Introverted", ChineseName: "内向沉静型", Description: "低外向、高独立性与内省倾向", BuiltIn: true,
			Personality: config.CharacterPersonality{Openness: 0.68, Conscientiousness: 0.66, Extraversion: 0.25, Agreeableness: 0.60, Neuroticism: 0.44, Empathy: 0.66, Jealousy: 0.26, Honesty: 0.76, Ambition: 0.45, SelfEsteem: 0.56, Curiosity: 0.64, Independence: 0.78},
		},
		{
			ID: "extraverted", Name: "Extraverted", ChineseName: "外向社交型", Description: "高外向、高好奇心与积极社交意愿", BuiltIn: true,
			Personality: config.CharacterPersonality{Openness: 0.70, Conscientiousness: 0.54, Extraversion: 0.84, Agreeableness: 0.68, Neuroticism: 0.32, Empathy: 0.64, Jealousy: 0.36, Honesty: 0.66, Ambition: 0.64, SelfEsteem: 0.70, Curiosity: 0.76, Independence: 0.48},
		},
		{
			ID: "empathetic", Name: "Empathetic", ChineseName: "高共情型", Description: "极高共情与宜人性，重视情感联结", BuiltIn: true,
			Personality: config.CharacterPersonality{Openness: 0.64, Conscientiousness: 0.62, Extraversion: 0.56, Agreeableness: 0.82, Neuroticism: 0.46, Empathy: 0.88, Jealousy: 0.28, Honesty: 0.80, Ambition: 0.44, SelfEsteem: 0.58, Curiosity: 0.60, Independence: 0.42},
		},
		{
			ID: "independent", Name: "Independent", ChineseName: "独立自主型", Description: "高独立与高自尊，注重个人边界", BuiltIn: true,
			Personality: config.CharacterPersonality{Openness: 0.66, Conscientiousness: 0.70, Extraversion: 0.42, Agreeableness: 0.50, Neuroticism: 0.28, Empathy: 0.52, Jealousy: 0.22, Honesty: 0.74, Ambition: 0.68, SelfEsteem: 0.80, Curiosity: 0.62, Independence: 0.88},
		},
		{
			ID: "ambitious", Name: "Ambitious", ChineseName: "高成就动机型", Description: "高尽责与高抱负，目标导向显著", BuiltIn: true,
			Personality: config.CharacterPersonality{Openness: 0.62, Conscientiousness: 0.82, Extraversion: 0.62, Agreeableness: 0.52, Neuroticism: 0.38, Empathy: 0.50, Jealousy: 0.44, Honesty: 0.64, Ambition: 0.88, SelfEsteem: 0.72, Curiosity: 0.66, Independence: 0.70},
		},
		{
			ID: "emotionally_sensitive", Name: "Emotionally Sensitive", ChineseName: "高情绪敏感型", Description: "高神经质与情绪敏感，容易受环境与关系波动影响", BuiltIn: true,
			Personality: config.CharacterPersonality{Openness: 0.72, Conscientiousness: 0.52, Extraversion: 0.44, Agreeableness: 0.64, Neuroticism: 0.78, Empathy: 0.76, Jealousy: 0.56, Honesty: 0.68, Ambition: 0.46, SelfEsteem: 0.40, Curiosity: 0.64, Independence: 0.42},
		},
	}
}
