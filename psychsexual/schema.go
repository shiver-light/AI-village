package psychsexual

// Action 表示智能体在单步决策中输出的性心理/行为动作枚举。
type Action string

const (
	ActionIgnore   Action = "Ignore"
	ActionFantasy  Action = "Fantasy"
	ActionProbe    Action = "Probe"
	ActionInitiate Action = "Initiate"
	ActionWithdraw Action = "Withdraw"
)

// BlockReason 表示高幻想/唤起条件下，实际发起行动（Initiate）被硬门控拦截的原因。
type BlockReason string

const (
	BlockNone        BlockReason = "None"
	BlockHighRisk    BlockReason = "HighRisk"
	BlockPerfAnxiety BlockReason = "PerfAnxiety"
	BlockLowConsent  BlockReason = "LowConsent"
	BlockRefractory  BlockReason = "Refractory"
	BlockAlphaGap    BlockReason = "AlphaGapBlock"
	BlockCooldown    BlockReason = "Cooldown"
)

// PrefType 表示性心理偏好类型枚举。
type PrefType string

const (
	PrefVanilla       PrefType = "Vanilla"       // 常规亲密
	PrefSMSub         PrefType = "SM_Sub"        // SM 服从/认知卸载
	PrefSMDom         PrefType = "SM_Dom"        // SM 支配/主导
	PrefExhibitionism PrefType = "Exhibitionism" // 暴露/公开风险刺激
	PrefNTR           PrefType = "NTR"           // 绿帽/第三者情境
	PrefGroup         PrefType = "Group"         // 多人/伴侣耦合情境
	PrefRoleplayAGP   PrefType = "Roleplay_AGP"  // 角色扮演/易装意象
	PrefFetish        PrefType = "Fetish"        // 恋物线索偏好
	PrefVoyeurism     PrefType = "Voyeurism"     // 窥视偏好
	PrefHumiliation   PrefType = "Humiliation"   // 羞辱/禁忌反转偏好
)

// ShameMode 表示羞辱/禁忌反转状态机枚举。
type ShameMode string

const (
	ShameNormal   ShameMode = "Normal"   // 默认态：SIS1 为常规阻力
	ShameInverted ShameMode = "Inverted" // 反转态：安全框架内 SIS1 转化为兴奋
	ShameBroken   ShameMode = "Broken"   // 破防态：信任崩塌或越界，双倍抑制 + 冷却
)

// ConcreteAction 表示两阶段决策第二阶段解析出的具体动作。
type ConcreteAction struct {
	ID               string   `json:"id"`
	ParentAction     Action   `json:"parent_action"`
	Type             PrefType `json:"type"`
	MinIntimacy      float64  `json:"min_intimacy"`
	MinPrivacy       float64  `json:"min_privacy"`
	MaxPrivacy       float64  `json:"max_privacy"`
	Intensity        float64  `json:"intensity"`
	MinNTRStage      int      `json:"min_ntr_stage,omitempty"`
	MinGroupStage    int      `json:"min_group_stage,omitempty"`
	RequireSymmetry  bool     `json:"require_symmetry,omitempty"`
	RequireFetishCue bool     `json:"require_fetish_cue,omitempty"`
}

// Traits 为慢变量特质参数（初始化后固定）。
type Traits struct {
	SES         float64              `json:"ses"`                    // 性兴奋敏感度 (0~1)
	SIS1        float64              `json:"sis1"`                   // 表现焦虑/分心抑制 (0~1)
	SIS2        float64              `json:"sis2"`                   // 现实风险/后果抑制 (0~1)
	Wet         float64              `json:"wet"`                    // 唤起转移权重 (0~1)
	Gamma       float64              `json:"gamma"`                  // 同步泄漏率 (0~1)
	AlphaGap    float64              `json:"alpha_gap"`              // 现实失控折价 (0~1.5, >=1.0 为纯幻想型)
	LambdaP     float64              `json:"lambda_p"`               // 生理唤醒衰减率（慢轨，默认约 0.15）
	LambdaC     float64              `json:"lambda_c"`               // 认知归因衰减率（快轨，默认约 0.60）
	Tau         float64              `json:"tau"`                    // Softmax 采样温度（默认 0.15）
	MinSIS1      float64              `json:"min_sis1"`               // 演化下限：表现焦虑抑制底线（默认 0.15）
	MinSIS2      float64              `json:"min_sis2"`               // 演化下限：现实风险抑制底线（决定演化天花板）
	MinAlphaGap  float64              `json:"min_alpha_gap"`          // 演化下限：现实失控折价底线（默认与 AlphaGap 相同）
	MinGroupSIS2 float64              `json:"min_group_sis2"`         // 演化下限：多人/伴侣授权场景下的 SIS2 底线（默认与 MinSIS2 相同）
	Plasticity   float64              `json:"plasticity"`             // 可塑性系数 (0~1，默认 0.5)
	Preferences map[PrefType]float64 `json:"preferences,omitempty"`  // 各偏好类型权重 (0~1)
	HardLimits  map[PrefType]bool    `json:"hard_limits,omitempty"`  // 绝对禁区，作为响应方时 100% 拒绝
}

// State 为快变量动态状态（每步更新）。
type State struct {
	APhys         float64 `json:"a_phys"`         // 残留生理唤醒
	C1            float64 `json:"c1"`             // 对负面事件的认知归因权重 (0~1)
	ECtrl         float64 `json:"e_ctrl"`         // 当前执行控制力 (0.2~1.0)
	Refractory    int     `json:"refractory"`     // 不应期剩余步数（兼容单步模式）
	Cooldown      int     `json:"cooldown"`       // 被拒绝后的退缩冷却步数（兼容单步模式）
	RefractorySec float64 `json:"refractory_sec"` // 不应期剩余模拟秒数
	CooldownSec   float64 `json:"cooldown_sec"`   // 被拒绝后的退缩冷却剩余模拟秒数
	CurrSIS1      float64 `json:"curr_sis1"`      // 当前动态表现焦虑抑制
	CurrSIS2      float64 `json:"curr_sis2"`      // 当前动态现实风险抑制
	CurrAlphaGap  float64 `json:"curr_alpha_gap"` // 当前动态现实失控折价
	CurrExhPref   float64 `json:"curr_exh_pref"`  // 当前动态暴露偏好权重
	CurrNTRPref   float64 `json:"curr_ntr_pref"`  // 当前动态 NTR 偏好权重
	CurrGroupPref float64 `json:"curr_group_pref"` // 当前动态 Group 偏好权重
	Habituation   float64 `json:"habituation"`    // 私密场景习惯化程度 (0~1)
	Stage         int     `json:"stage"`          // 当前演化阶段 (0=Offload, 1=Sensory, 2=Covert, 3=Public)
	NTRStage      int     `json:"ntr_stage"`      // 当前 NTR 演化阶段 (0~3)
	GroupStage    int       `json:"group_stage"`    // 当前 Group 演化阶段 (0~3)
	Dependence    float64   `json:"dependence"`     // 奴化依附度 (0~1)
	ShameMode     ShameMode `json:"shame_mode"`     // 羞辱状态机 (Normal/Inverted/Broken)
}

// ContextSignal 为单步环境与情境输入。
type ContextSignal struct {
	Dt               float64 `json:"dt"`                        // 距上一步的时间步长（分钟）
	NegEvent         float64 `json:"neg_event"`                 // 负面高唤醒刺激 (0~1)
	SexCue           float64 `json:"sex_cue"`                   // 外部性线索/吸引力刺激 (0~1)
	Privacy          float64 `json:"privacy"`                   // 环境私密性 (0~1)，Risk = 1 - Privacy
	PerceivedConsent float64 `json:"perceived_consent"`         // 感知到的对方意愿度 (0~1)
	Disinhibition    float64 `json:"disinhibition"`             // 去抑制因子 (0~0.8)
	PerfAnxiety      float64 `json:"perf_anxiety"`              // 当前表现焦虑/自我审视压力 (0~1)
	OffloadCue       float64 `json:"offload_cue"`               // 权力让渡/服从/安全语境信号 (0~1)
	Trust            float64 `json:"trust,omitempty"`           // 伴侣信任度 (0~1，用于羞辱反转判定)
	HasCostumeCue    bool    `json:"has_costume_cue,omitempty"` // 着装转换触发器
	HasFetishCue     bool    `json:"has_fetish_cue,omitempty"`  // 恋物线索触发器
}

// StepMetrics 记录单步计算得到的中间心理指标。
type StepMetrics struct {
	AFree           float64 `json:"a_free"`
	UFan            float64 `json:"u_fan"`
	UAct            float64 `json:"u_act"`
	ActionThreshold float64 `json:"action_threshold"`
}

// ActionResult 为单步引擎输出。
type ActionResult struct {
	Action      Action      `json:"action"`
	BlockReason BlockReason `json:"block_reason"`
	Metrics     StepMetrics `json:"metrics"`
}

// DriveEvaluation 为只读驱力评估结果及各分项精确贡献。
type DriveEvaluation struct {
	Metrics              StepMetrics `json:"metrics"`
	SESContribution      float64     `json:"ses_contribution"`
	WetContribution      float64     `json:"wet_contribution"`
	SIS1Penalty          float64     `json:"sis1_penalty"`
	SIS2Penalty          float64     `json:"sis2_penalty"`
	AlphaGapContribution float64     `json:"alpha_gap_contribution"`
	BlockReason          BlockReason `json:"block_reason"`
	CanFantasy           bool        `json:"can_fantasy"`
	CanProbe             bool        `json:"can_probe"`
	CanInitiate          bool        `json:"can_initiate"`
	ShameMode            ShameMode   `json:"shame_mode"`
	BaselineSIS1         float64     `json:"baseline_sis1"`
	DynamicSIS1          float64     `json:"dynamic_sis1"`
	EffectiveSIS1        float64     `json:"effective_sis1"`
	BaselineSIS2         float64     `json:"baseline_sis2"`
	DynamicSIS2          float64     `json:"dynamic_sis2"`
	BaselineAlphaGap     float64     `json:"baseline_alpha_gap"`
	DynamicAlphaGap      float64     `json:"dynamic_alpha_gap"`
}

// IntentEvaluation 为只读候选意图评估结果（不产生执行反馈）。
type IntentEvaluation struct {
	CandidateActions   []Action        `json:"candidate_actions"`
	CandidateUtilities []float64       `json:"candidate_utilities"`
	Eligibility        []bool          `json:"eligibility"`
	SelectedIntent     Action          `json:"selected_intent"`
	BlockReasons       []BlockReason   `json:"block_reasons"`
	Drive              DriveEvaluation `json:"drive"`
}

const SnapshotSchemaVersion = 2

// EvolutionConfig 控制各演化与情境子机制的独立开关。
type EvolutionConfig struct {
	IndividualAdaptationEnabled  bool `json:"individual_adaptation_enabled" yaml:"individual_adaptation_enabled"`
	DirectionalAdaptationEnabled bool `json:"directional_adaptation_enabled" yaml:"directional_adaptation_enabled"`
	CoupledEvolutionEnabled      bool `json:"coupled_evolution_enabled" yaml:"coupled_evolution_enabled"`
	ShameModeEnabled             bool `json:"shame_mode_enabled" yaml:"shame_mode_enabled"`
}

// PersistedEngineState 用于确定性存档与恢复。
type PersistedEngineState struct {
	SchemaVersion   int             `json:"schema_version"`
	Traits          Traits          `json:"traits"`
	State           State           `json:"state"`
	EnableEvolution bool            `json:"enable_evolution"`
	EvolutionFlags  EvolutionConfig `json:"evolution_flags"`
	RNGSeed         int64           `json:"rng_seed"`
	RNGCalls        int64           `json:"rng_calls"`
}
