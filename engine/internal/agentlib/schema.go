package agentlib

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"gopkg.in/yaml.v3"

	"between-mountains/engine/internal/config"
)

type ParamCategory string

const (
	CatTrait   ParamCategory = "Trait"
	CatState   ParamCategory = "State"
	CatContext ParamCategory = "Context"
	CatDerived ParamCategory = "Derived"
)

type ParameterMetadata struct {
	FieldID      string        `json:"field_id"`
	EnglishName  string        `json:"english_name"`
	ChineseName  string        `json:"chinese_name"`
	Module       string        `json:"module"`
	Category     ParamCategory `json:"category"`
	DataType     string        `json:"data_type"`
	Min          float64       `json:"min"`
	Max          float64       `json:"max"`
	DefaultValue float64       `json:"default_value"`
	Editable     bool          `json:"editable"`
	PsychMeaning string        `json:"psych_meaning"`
	EngineRole   string        `json:"engine_role"`
}

// GetParameterSchema returns the unified parameter metadata list directly from Go.
func GetParameterSchema() []ParameterMetadata {
	return []ParameterMetadata{
		// Personality Traits (12)
		{FieldID: "personality.openness", EnglishName: "Openness", ChineseName: "开放性", Module: "Personality", Category: CatTrait, DataType: "float64", Min: 0, Max: 1, DefaultValue: 0.55, Editable: true, PsychMeaning: "对新奇体验、抽象思考与艺术的接纳度", EngineRole: "影响探索、阅读与吸引偏好"},
		{FieldID: "personality.conscientiousness", EnglishName: "Conscientiousness", ChineseName: "尽责性", Module: "Personality", Category: CatTrait, DataType: "float64", Min: 0, Max: 1, DefaultValue: 0.60, Editable: true, PsychMeaning: "自律、计划性与履行承诺的倾向", EngineRole: "影响工作、日程遵守与违约惩罚"},
		{FieldID: "personality.extraversion", EnglishName: "Extraversion", ChineseName: "外向性", Module: "Personality", Category: CatTrait, DataType: "float64", Min: 0, Max: 1, DefaultValue: 0.55, Editable: true, PsychMeaning: "从社交互动中获取能量的倾向", EngineRole: "影响社交需求衰减与主动搭话效用"},
		{FieldID: "personality.agreeableness", EnglishName: "Agreeableness", ChineseName: "宜人性", Module: "Personality", Category: CatTrait, DataType: "float64", Min: 0, Max: 1, DefaultValue: 0.60, Editable: true, PsychMeaning: "合作、友善与回避冲突的倾向", EngineRole: "影响冲突缓解、安慰与合作效用"},
		{FieldID: "personality.neuroticism", EnglishName: "Neuroticism", ChineseName: "神经质", Module: "Personality", Category: CatTrait, DataType: "float64", Min: 0, Max: 1, DefaultValue: 0.40, Editable: true, PsychMeaning: "情绪波动与焦虑敏感度", EngineRole: "影响负面情绪响应与表现焦虑基线"},
		{FieldID: "personality.empathy", EnglishName: "Empathy", ChineseName: "共情能力", Module: "Personality", Category: CatTrait, DataType: "float64", Min: 0, Max: 1, DefaultValue: 0.62, Editable: true, PsychMeaning: "理解并响应他人情绪的能力", EngineRole: "影响倾听、安慰与亲密关系建立"},
		{FieldID: "personality.jealousy", EnglishName: "Jealousy", ChineseName: "嫉妒倾向", Module: "Personality", Category: CatTrait, DataType: "float64", Min: 0, Max: 1, DefaultValue: 0.30, Editable: true, PsychMeaning: "面对竞争或伴侣关注转移时的嫉妒敏感度", EngineRole: "影响排他性反应与冲突触发"},
		{FieldID: "personality.honesty", EnglishName: "Honesty", ChineseName: "诚实度", Module: "Personality", Category: CatTrait, DataType: "float64", Min: 0, Max: 1, DefaultValue: 0.68, Editable: true, PsychMeaning: "坦诚沟通与遵守约定的倾向", EngineRole: "影响自我表露与信任积累"},
		{FieldID: "personality.ambition", EnglishName: "Ambition", ChineseName: "抱负/成就动机", Module: "Personality", Category: CatTrait, DataType: "float64", Min: 0, Max: 1, DefaultValue: 0.52, Editable: true, PsychMeaning: "追求个人目标与职业成就的驱动力", EngineRole: "影响 Goals 任务效用竞争"},
		{FieldID: "personality.self_esteem", EnglishName: "Self-esteem", ChineseName: "自尊", Module: "Personality", Category: CatTrait, DataType: "float64", Min: 0, Max: 1, DefaultValue: 0.60, Editable: true, PsychMeaning: "自我价值感与抗拒否定评价的稳定性", EngineRole: "影响拒绝后情绪恢复与元认知偏差"},
		{FieldID: "personality.curiosity", EnglishName: "Curiosity", ChineseName: "好奇心", Module: "Personality", Category: CatTrait, DataType: "float64", Min: 0, Max: 1, DefaultValue: 0.58, Editable: true, PsychMeaning: "探索新地点、新话题与新关系的意愿", EngineRole: "影响探访与社交试探"},
		{FieldID: "personality.independence", EnglishName: "Independence", ChineseName: "独立性", Module: "Personality", Category: CatTrait, DataType: "float64", Min: 0, Max: 1, DefaultValue: 0.55, Editable: true, PsychMeaning: "自主决策与独处需求强度", EngineRole: "影响自主需求与回避依恋倾向"},

		// Psychsexual Stable Traits (Editable)
		{FieldID: "psychsexual.ses", EnglishName: "SES (Excitation Sensitivity)", ChineseName: "性兴奋敏感度", Module: "Psychsexual", Category: CatTrait, DataType: "float64", Min: 0, Max: 1, DefaultValue: 0.60, Editable: true, PsychMeaning: "对外部性线索产生生理/心理唤醒的敏感程度", EngineRole: "UFan = SexCue * SES + Wet * AFree"},
		{FieldID: "psychsexual.sis1", EnglishName: "SIS1 (Performance Inhibition)", ChineseName: "表现焦虑抑制", Module: "Psychsexual", Category: CatTrait, DataType: "float64", Min: 0, Max: 1, DefaultValue: 0.40, Editable: true, PsychMeaning: "因自我审视与表现担忧产生的抑制", EngineRole: "在 PerfAnxiety 存在时压低行动效用 UAct"},
		{FieldID: "psychsexual.sis2", EnglishName: "SIS2 (Consequence Inhibition)", ChineseName: "现实后果抑制", Module: "Psychsexual", Category: CatTrait, DataType: "float64", Min: 0, Max: 1, DefaultValue: 0.50, Editable: true, PsychMeaning: "对隐私风险、社会评价与现实后果的抑制", EngineRole: "在 Risk = 1 - Privacy 时压低行动效用 UAct"},
		{FieldID: "psychsexual.wet", EnglishName: "Wet (Excitation Transfer)", ChineseName: "唤醒转移权重", Module: "Psychsexual", Category: CatTrait, DataType: "float64", Min: 0, Max: 1, DefaultValue: 0.35, Editable: true, PsychMeaning: "游离生理唤醒转化为幻想/驱力的系数", EngineRole: "UFan 中 Wet * AFree 项的权重"},
		{FieldID: "psychsexual.gamma", EnglishName: "Gamma (Synchronous Leakage)", ChineseName: "同步泄漏率", Module: "Psychsexual", Category: CatTrait, DataType: "float64", Min: 0, Max: 1, DefaultValue: 0.15, Editable: true, PsychMeaning: "允许负性高唤醒不等待认知脱钩而直接泄漏为兴奋的比率", EngineRole: "AFree = APhys * (1 - (1 - Gamma) * C1)"},
		{FieldID: "psychsexual.alpha_gap", EnglishName: "AlphaGap (Reality Discount)", ChineseName: "现实失控折价", Module: "Psychsexual", Category: CatTrait, DataType: "float64", Min: 0, Max: 1.5, DefaultValue: 0.25, Editable: true, PsychMeaning: "幻想转化为现实行动时的效用折价（>=1.0 为纯幻想型）", EngineRole: "UAct = UFan*(1 - AlphaGap) - 抑制项"},
		{FieldID: "psychsexual.plasticity", EnglishName: "Plasticity", ChineseName: "心理可塑性", Module: "Psychsexual", Category: CatTrait, DataType: "float64", Min: 0, Max: 1, DefaultValue: 0.15, Editable: true, PsychMeaning: "长期经验对动态抑制下限的适应速率", EngineRole: "Evolution 开启时控制 CurrSIS1/SIS2 演化速度"},

		// Reference-only State / Context / Derived Variables (Read-only in Agent Profile)
		{FieldID: "psychsexual.a_free", EnglishName: "AFree (Free Arousal)", ChineseName: "游离生理唤醒", Module: "Psychsexual", Category: CatDerived, DataType: "float64", Min: 0, Max: 1.5, DefaultValue: 0, Editable: false, PsychMeaning: "经认知归因过滤后的可用唤醒", EngineRole: "每步由 APhys, C1, Gamma 派生计算"},
		{FieldID: "psychsexual.u_fan", EnglishName: "UFan (Fantasy Utility)", ChineseName: "幻想阶段效用", Module: "Psychsexual", Category: CatDerived, DataType: "float64", Min: 0, Max: 2, DefaultValue: 0, Editable: false, PsychMeaning: "内部性幻想驱力强度", EngineRole: "UFan = SexCue * SES + Wet * AFree"},
		{FieldID: "psychsexual.u_act", EnglishName: "UAct (Action Utility)", ChineseName: "现实行动效用", Module: "Psychsexual", Category: CatDerived, DataType: "float64", Min: -2, Max: 2, DefaultValue: 0, Editable: false, PsychMeaning: "扣除现实风险与表现焦虑后的行动倾向", EngineRole: "与 Utility AI 竞争并决定 Probe/Initiate"},
		{FieldID: "psychsexual.sex_cue", EnglishName: "SexCue", ChineseName: "外部性线索强度", Module: "Psychsexual", Category: CatContext, DataType: "float64", Min: 0, Max: 1, DefaultValue: 0, Editable: false, PsychMeaning: "来自感知对象与情境的即时性线索", EngineRole: "ContextSignal 运行时输入，非静态人物特质"},
		{FieldID: "attraction.sexual", EnglishName: "SexualAttraction", ChineseName: "定向性吸引", Module: "Attraction", Category: CatDerived, DataType: "float64", Min: 0, Max: 1, DefaultValue: 0, Editable: false, PsychMeaning: "对特定目标居民在交互中形成的定向性吸引", EngineRole: "运行期保存于 Attraction SparseGraph，不在人物库预设"},
	}
}

type AgentProfile struct {
	config.CharacterConfig `yaml:",inline"`
	ProfileVersion         int                                     `yaml:"profile_version,omitempty" json:"profile_version,omitempty"`
	GenderIdentity         string                                  `yaml:"gender_identity,omitempty" json:"gender_identity,omitempty"`
	Education              string                                  `yaml:"education,omitempty" json:"education,omitempty"`
	Bio                    string                                  `yaml:"bio,omitempty" json:"bio,omitempty"`
	AvatarID               string                                  `yaml:"avatar_id,omitempty" json:"avatar_id,omitempty"`
	PresetID               string                                  `yaml:"preset_id,omitempty" json:"preset_id,omitempty"`
	MotivationOverrides    map[string]config.MotivationModuleEntry `yaml:"motivation_overrides,omitempty" json:"motivation_overrides,omitempty"`
	Goals                  []string                                `yaml:"goals,omitempty" json:"goals,omitempty"`
	RelationshipValues     string                                  `yaml:"relationship_values,omitempty" json:"relationship_values,omitempty"`
	EvolutionEnabled       bool                                    `yaml:"evolution_enabled,omitempty" json:"evolution_enabled,omitempty"`
}

func check01(name string, v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 1 {
		return fmt.Errorf("%s must be finite in [0, 1], got %v", name, v)
	}
	return nil
}

func ValidateAgentProfile(p AgentProfile) error {
	if strings.TrimSpace(p.ID) == "" {
		return errors.New("agent id must not be empty")
	}
	if strings.TrimSpace(p.Name) == "" {
		return errors.New("agent name must not be empty")
	}
	if p.Age < 18 || p.Age > 100 {
		return fmt.Errorf("agent age must be in [18, 100] (adult-only safety constraint), got %d", p.Age)
	}
	traits := map[string]float64{
		"openness": p.Personality.Openness, "conscientiousness": p.Personality.Conscientiousness,
		"extraversion": p.Personality.Extraversion, "agreeableness": p.Personality.Agreeableness,
		"neuroticism": p.Personality.Neuroticism, "empathy": p.Personality.Empathy,
		"jealousy": p.Personality.Jealousy, "honesty": p.Personality.Honesty,
		"ambition": p.Personality.Ambition, "self_esteem": p.Personality.SelfEsteem,
		"curiosity": p.Personality.Curiosity, "independence": p.Personality.Independence,
	}
	for k, v := range traits {
		if err := check01("personality."+k, v); err != nil {
			return err
		}
	}
	if ps := p.PsychSexual; ps != nil {
		for k, ptr := range map[string]*float64{
			"ses": ps.SES, "sis1": ps.SIS1, "sis2": ps.SIS2, "wet": ps.Wet,
			"gamma": ps.Gamma, "plasticity": ps.Plasticity,
		} {
			if ptr != nil {
				if err := check01("psychsexual."+k, *ptr); err != nil {
					return err
				}
			}
		}
		if ps.AlphaGap != nil && (*ps.AlphaGap < 0 || *ps.AlphaGap > 1.5 || math.IsNaN(*ps.AlphaGap)) {
			return fmt.Errorf("psychsexual.alpha_gap must be in [0, 1.5], got %v", *ps.AlphaGap)
		}
		if ps.Tau != nil && (*ps.Tau <= 0 || math.IsNaN(*ps.Tau)) {
			return fmt.Errorf("psychsexual.tau must be > 0, got %v", *ps.Tau)
		}
	}
	return nil
}

func ExportAgentYAML(p AgentProfile) ([]byte, error) {
	return yaml.Marshal(p)
}

func ExportAgentJSON(p AgentProfile) ([]byte, error) {
	return json.MarshalIndent(p, "", "  ")
}

func ImportAgentsYAML(raw []byte) ([]AgentProfile, error) {
	// Try CharactersFile wrapper first, then single AgentProfile
	var cf struct {
		Characters []AgentProfile `yaml:"characters"`
	}
	if err := yaml.Unmarshal(raw, &cf); err == nil && len(cf.Characters) > 0 {
		for _, p := range cf.Characters {
			if err := ValidateAgentProfile(p); err != nil {
				return nil, err
			}
		}
		return cf.Characters, nil
	}
	var single AgentProfile
	if err := yaml.Unmarshal(raw, &single); err != nil {
		return nil, fmt.Errorf("parse agent yaml: %w", err)
	}
	if err := ValidateAgentProfile(single); err != nil {
		return nil, err
	}
	return []AgentProfile{single}, nil
}
