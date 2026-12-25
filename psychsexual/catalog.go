package psychsexual

// DefaultActionCatalog 返回覆盖 Fantasy / Probe / Initiate 三层级及 6 类偏好的默认具体动作目录。
func DefaultActionCatalog() []ConcreteAction {
	return []ConcreteAction{
		// Vanilla
		{ID: "fan_romantic", ParentAction: ActionFantasy, Type: PrefVanilla, MinIntimacy: 0.0, MinPrivacy: 0.0, MaxPrivacy: 1.0, Intensity: 0.35},
		{ID: "probe_flirt", ParentAction: ActionProbe, Type: PrefVanilla, MinIntimacy: 0.0, MinPrivacy: 0.20, MaxPrivacy: 1.0, Intensity: 0.35},
		{ID: "probe_light_touch", ParentAction: ActionProbe, Type: PrefVanilla, MinIntimacy: 0.20, MinPrivacy: 0.35, MaxPrivacy: 1.0, Intensity: 0.55},
		{ID: "init_kiss", ParentAction: ActionInitiate, Type: PrefVanilla, MinIntimacy: 0.30, MinPrivacy: 0.50, MaxPrivacy: 1.0, Intensity: 0.65},
		{ID: "init_intimate_sex", ParentAction: ActionInitiate, Type: PrefVanilla, MinIntimacy: 0.45, MinPrivacy: 0.65, MaxPrivacy: 1.0, Intensity: 0.90},

		// SM_Sub
		{ID: "fan_surrender", ParentAction: ActionFantasy, Type: PrefSMSub, MinIntimacy: 0.0, MinPrivacy: 0.0, MaxPrivacy: 1.0, Intensity: 0.50},
		{ID: "probe_ask_for_lead", ParentAction: ActionProbe, Type: PrefSMSub, MinIntimacy: 0.25, MinPrivacy: 0.45, MaxPrivacy: 1.0, Intensity: 0.55},
		{ID: "init_power_exchange", ParentAction: ActionInitiate, Type: PrefSMSub, MinIntimacy: 0.45, MinPrivacy: 0.70, MaxPrivacy: 1.0, Intensity: 0.85},

		// SM_Dom
		{ID: "fan_dominance", ParentAction: ActionFantasy, Type: PrefSMDom, MinIntimacy: 0.0, MinPrivacy: 0.0, MaxPrivacy: 1.0, Intensity: 0.55},
		{ID: "probe_command_tease", ParentAction: ActionProbe, Type: PrefSMDom, MinIntimacy: 0.25, MinPrivacy: 0.45, MaxPrivacy: 1.0, Intensity: 0.60},
		{ID: "init_take_control", ParentAction: ActionInitiate, Type: PrefSMDom, MinIntimacy: 0.45, MinPrivacy: 0.70, MaxPrivacy: 1.0, Intensity: 0.85},

		// Exhibitionism (低私密环境触发)
		{ID: "fan_public_exposure", ParentAction: ActionFantasy, Type: PrefExhibitionism, MinIntimacy: 0.0, MinPrivacy: 0.0, MaxPrivacy: 1.0, Intensity: 0.55},
		{ID: "probe_risky_tease", ParentAction: ActionProbe, Type: PrefExhibitionism, MinIntimacy: 0.15, MinPrivacy: 0.0, MaxPrivacy: 0.45, Intensity: 0.60},
		{ID: "init_public_risk_act", ParentAction: ActionInitiate, Type: PrefExhibitionism, MinIntimacy: 0.35, MinPrivacy: 0.0, MaxPrivacy: 0.45, Intensity: 0.85},

		// NTR / Roleplay_AGP
		{ID: "fan_ntr_scenario", ParentAction: ActionFantasy, Type: PrefNTR, MinIntimacy: 0.0, MinPrivacy: 0.0, MaxPrivacy: 1.0, Intensity: 0.60},
		{ID: "fan_self_image", ParentAction: ActionFantasy, Type: PrefRoleplayAGP, MinIntimacy: 0.0, MinPrivacy: 0.0, MaxPrivacy: 1.0, Intensity: 0.50},
		{ID: "probe_taboo_talk", ParentAction: ActionProbe, Type: PrefNTR, MinIntimacy: 0.30, MinPrivacy: 0.55, MaxPrivacy: 1.0, Intensity: 0.60},
		{ID: "init_safe_roleplay", ParentAction: ActionInitiate, Type: PrefRoleplayAGP, MinIntimacy: 0.40, MinPrivacy: 0.65, MaxPrivacy: 1.0, Intensity: 0.75},
	}
}
