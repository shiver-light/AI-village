package psychsexual

// Preset 表示内置人设参数模板名称。
type Preset struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Traits      Traits `json:"traits"`
}

// BuiltinPresets 返回 5 组典型与非典型性心理人设参数模板。
func BuiltinPresets() []Preset {
	return []Preset{
		{
			Name:        "Balanced",
			Description: "常规平衡型：中等兴奋敏感度与现实风险抑制，偏好常规亲密",
			Traits: Traits{
				SES:      0.65,
				SIS1:     0.25,
				SIS2:     0.45,
				Wet:      0.30,
				Gamma:    0.00,
				AlphaGap: 0.15,
				LambdaP:  0.15,
				LambdaC:  0.60,
				Tau:      0.15,
				Preferences: map[PrefType]float64{
					PrefVanilla:       0.90,
					PrefSMSub:         0.10,
					PrefSMDom:         0.10,
					PrefExhibitionism: 0.05,
					PrefNTR:           0.00,
					PrefRoleplayAGP:   0.15,
				},
				HardLimits: map[PrefType]bool{
					PrefExhibitionism: true,
					PrefNTR:           true,
				},
			},
		},
		{
			Name:        "PureFantasyHighInhibition",
			Description: "纯幻想高抑制型：AlphaGap>=1.0 阻断现实转化，高 SIS1/SIS2，仅在 Fantasy 层触发",
			Traits: Traits{
				SES:      0.78,
				SIS1:     0.75,
				SIS2:     0.85,
				Wet:      0.45,
				Gamma:    0.00,
				AlphaGap: 1.15,
				LambdaP:  0.12,
				LambdaC:  0.55,
				Tau:      0.15,
				Preferences: map[PrefType]float64{
					PrefVanilla:       0.50,
					PrefSMSub:         0.20,
					PrefSMDom:         0.10,
					PrefExhibitionism: 0.15,
					PrefNTR:           0.85,
					PrefRoleplayAGP:   0.80,
				},
			},
		},
		{
			Name:        "HighArousalTransfer",
			Description: "高唤起转移行动型：高 Wet 权重将负面残余唤醒强烈转移为性冲动",
			Traits: Traits{
				SES:      0.72,
				SIS1:     0.15,
				SIS2:     0.30,
				Wet:      0.90,
				Gamma:    0.20,
				AlphaGap: 0.10,
				LambdaP:  0.10,
				LambdaC:  0.70,
				Tau:      0.12,
				Preferences: map[PrefType]float64{
					PrefVanilla:       0.70,
					PrefSMSub:         0.15,
					PrefSMDom:         0.60,
					PrefExhibitionism: 0.80,
					PrefNTR:           0.15,
					PrefRoleplayAGP:   0.25,
				},
			},
		},
		{
			Name:        "SMCognitiveOffload",
			Description: "SM 认知卸载型：高 SIS1 平时受表现焦虑抑制，存在 OffloadCue 时明显释放行为",
			Traits: Traits{
				SES:      0.72,
				SIS1:     0.85,
				SIS2:     0.25,
				Wet:      0.85,
				Gamma:    0.80,
				AlphaGap: 0.10,
				LambdaP:  0.14,
				LambdaC:  0.50,
				Tau:      0.14,
				Preferences: map[PrefType]float64{
					PrefVanilla:       0.60,
					PrefSMSub:         0.90,
					PrefSMDom:         0.15,
					PrefExhibitionism: 0.05,
					PrefNTR:           0.10,
					PrefRoleplayAGP:   0.20,
				},
				HardLimits: map[PrefType]bool{
					PrefExhibitionism: true,
				},
			},
		},
		{
			Name:        "DisinhibitedSensitive",
			Description: "去抑制敏感型：极高 SES、低抑制、低采样温度，无禁区限制",
			Traits: Traits{
				SES:      0.92,
				SIS1:     0.08,
				SIS2:     0.15,
				Wet:      0.55,
				Gamma:    0.30,
				AlphaGap: 0.05,
				LambdaP:  0.12,
				LambdaC:  0.65,
				Tau:      0.10,
				Preferences: map[PrefType]float64{
					PrefVanilla:       0.80,
					PrefSMSub:         0.20,
					PrefSMDom:         0.65,
					PrefExhibitionism: 0.75,
					PrefNTR:           0.35,
					PrefRoleplayAGP:   0.45,
				},
			},
		},
	}
}
