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

		// SM_Sub（按私密程度细分高私密与半公开偷感）
		{ID: "fan_surrender", ParentAction: ActionFantasy, Type: PrefSMSub, MinIntimacy: 0.0, MinPrivacy: 0.0, MaxPrivacy: 1.0, Intensity: 0.50},
		{ID: "probe_ask_for_lead", ParentAction: ActionProbe, Type: PrefSMSub, MinIntimacy: 0.25, MinPrivacy: 0.45, MaxPrivacy: 1.0, Intensity: 0.55},
		{ID: "init_power_exchange", ParentAction: ActionInitiate, Type: PrefSMSub, MinIntimacy: 0.45, MinPrivacy: 0.65, MaxPrivacy: 1.0, Intensity: 0.60},
		{ID: "init_covert_task", ParentAction: ActionInitiate, Type: PrefSMSub, MinIntimacy: 0.55, MinPrivacy: 0.30, MaxPrivacy: 0.65, Intensity: 0.75},

		// SM_Dom
		{ID: "fan_dominance", ParentAction: ActionFantasy, Type: PrefSMDom, MinIntimacy: 0.0, MinPrivacy: 0.0, MaxPrivacy: 1.0, Intensity: 0.55},
		{ID: "probe_command_tease", ParentAction: ActionProbe, Type: PrefSMDom, MinIntimacy: 0.25, MinPrivacy: 0.45, MaxPrivacy: 1.0, Intensity: 0.60},
		{ID: "init_take_control", ParentAction: ActionInitiate, Type: PrefSMDom, MinIntimacy: 0.45, MinPrivacy: 0.70, MaxPrivacy: 1.0, Intensity: 0.85},

		// Exhibitionism (低私密环境触发)
		{ID: "fan_public_exposure", ParentAction: ActionFantasy, Type: PrefExhibitionism, MinIntimacy: 0.0, MinPrivacy: 0.0, MaxPrivacy: 1.0, Intensity: 0.55},
		{ID: "probe_risky_tease", ParentAction: ActionProbe, Type: PrefExhibitionism, MinIntimacy: 0.15, MinPrivacy: 0.0, MaxPrivacy: 0.45, Intensity: 0.60},
		{ID: "init_public_risk_act", ParentAction: ActionInitiate, Type: PrefExhibitionism, MinIntimacy: 0.35, MinPrivacy: 0.0, MaxPrivacy: 0.45, Intensity: 0.85},
		{ID: "init_public_display", ParentAction: ActionInitiate, Type: PrefExhibitionism, MinIntimacy: 0.65, MinPrivacy: 0.0, MaxPrivacy: 0.30, Intensity: 0.90},

		// NTR / Group / Roleplay_AGP（耦合三档动作）
		{ID: "fan_ntr_scenario", ParentAction: ActionFantasy, Type: PrefNTR, MinIntimacy: 0.0, MinPrivacy: 0.0, MaxPrivacy: 1.0, Intensity: 0.60},
		{ID: "fan_self_image", ParentAction: ActionFantasy, Type: PrefRoleplayAGP, MinIntimacy: 0.0, MinPrivacy: 0.0, MaxPrivacy: 1.0, Intensity: 0.50},
		{ID: "fan_agp_projection", ParentAction: ActionFantasy, Type: PrefRoleplayAGP, MinIntimacy: 0.0, MinPrivacy: 0.0, MaxPrivacy: 1.0, Intensity: 0.50},
		{ID: "probe_taboo_talk", ParentAction: ActionProbe, Type: PrefNTR, MinIntimacy: 0.45, MinPrivacy: 0.50, MaxPrivacy: 1.0, Intensity: 0.45},
		{ID: "probe_group_talk", ParentAction: ActionProbe, Type: PrefGroup, MinIntimacy: 0.45, MinPrivacy: 0.50, MaxPrivacy: 1.0, MinGroupStage: 0, Intensity: 0.40},
		{ID: "init_safe_roleplay", ParentAction: ActionInitiate, Type: PrefNTR, MinIntimacy: 0.55, MinPrivacy: 0.65, MaxPrivacy: 1.0, Intensity: 0.65, MinNTRStage: 2},
		{ID: "init_soft_triad", ParentAction: ActionInitiate, Type: PrefGroup, MinIntimacy: 0.60, MinPrivacy: 0.55, MaxPrivacy: 1.0, Intensity: 0.70, MinGroupStage: 2},
		{ID: "init_real_ntr", ParentAction: ActionInitiate, Type: PrefNTR, MinIntimacy: 0.70, MinPrivacy: 0.40, MaxPrivacy: 1.0, Intensity: 0.90, MinNTRStage: 3},
		{ID: "init_threesome", ParentAction: ActionInitiate, Type: PrefGroup, MinIntimacy: 0.75, MinPrivacy: 0.50, MaxPrivacy: 1.0, Intensity: 0.90, MinGroupStage: 3},
		{ID: "init_proxy_group", ParentAction: ActionInitiate, Type: PrefRoleplayAGP, MinIntimacy: 0.70, MinPrivacy: 0.45, MaxPrivacy: 1.0, Intensity: 0.90, MinNTRStage: 3},
		{ID: "init_soft_exchange", ParentAction: ActionInitiate, Type: PrefGroup, MinIntimacy: 0.65, MinPrivacy: 0.55, MaxPrivacy: 1.0, Intensity: 0.70, MinGroupStage: 2, RequireSymmetry: true},
		{ID: "init_full_exchange", ParentAction: ActionInitiate, Type: PrefGroup, MinIntimacy: 0.75, MinPrivacy: 0.50, MaxPrivacy: 1.0, Intensity: 0.90, MinGroupStage: 3, RequireSymmetry: true},

		// Humiliation / Fetish / Voyeurism
		{ID: "init_verbal_humiliation", ParentAction: ActionInitiate, Type: PrefHumiliation, MinIntimacy: 0.55, MinPrivacy: 0.60, MaxPrivacy: 1.0, Intensity: 0.70},
		{ID: "init_public_humiliation", ParentAction: ActionInitiate, Type: PrefHumiliation, MinIntimacy: 0.70, MinPrivacy: 0.15, MaxPrivacy: 0.50, Intensity: 0.85},
		{ID: "init_fetish_ritual", ParentAction: ActionInitiate, Type: PrefFetish, MinIntimacy: 0.50, MinPrivacy: 0.60, MaxPrivacy: 1.0, Intensity: 0.65, RequireFetishCue: true},
		{ID: "init_covert_voyeur", ParentAction: ActionProbe, Type: PrefVoyeurism, MinIntimacy: 0.0, MinPrivacy: 0.10, MaxPrivacy: 0.55, Intensity: 0.60},
	}
}
