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
	PrefRoleplayAGP   PrefType = "Roleplay_AGP"  // 角色扮演/易装意象
)

// ConcreteAction 表示两阶段决策第二阶段解析出的具体动作。
type ConcreteAction struct {
	ID           string   `json:"id"`
	ParentAction Action   `json:"parent_action"`
	Type         PrefType `json:"type"`
	MinIntimacy  float64  `json:"min_intimacy"`
	MinPrivacy   float64  `json:"min_privacy"`
	MaxPrivacy   float64  `json:"max_privacy"`
	Intensity    float64  `json:"intensity"`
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
	Preferences map[PrefType]float64 `json:"preferences,omitempty"`  // 各偏好类型权重 (0~1)
	HardLimits  map[PrefType]bool    `json:"hard_limits,omitempty"`  // 绝对禁区，作为响应方时 100% 拒绝
}

// State 为快变量动态状态（每步更新）。
type State struct {
	APhys      float64 `json:"a_phys"`     // 残留生理唤醒
	C1         float64 `json:"c1"`         // 对负面事件的认知归因权重 (0~1)
	ECtrl      float64 `json:"e_ctrl"`     // 当前执行控制力 (0.2~1.0)
	Refractory int     `json:"refractory"` // 不应期剩余步数
	Cooldown   int     `json:"cooldown"`   // 被拒绝后的退缩冷却步数
}

// ContextSignal 为单步环境与情境输入。
type ContextSignal struct {
	Dt               float64 `json:"dt"`                // 距上一步的时间步长（分钟）
	NegEvent         float64 `json:"neg_event"`         // 负面高唤醒刺激 (0~1)
	SexCue           float64 `json:"sex_cue"`           // 外部性线索/吸引力刺激 (0~1)
	Privacy          float64 `json:"privacy"`           // 环境私密性 (0~1)，Risk = 1 - Privacy
	PerceivedConsent float64 `json:"perceived_consent"` // 感知到的对方意愿度 (0~1)
	Disinhibition    float64 `json:"disinhibition"`     // 去抑制因子 (0~0.8)
	PerfAnxiety      float64 `json:"perf_anxiety"`      // 当前表现焦虑/自我审视压力 (0~1)
	OffloadCue       float64 `json:"offload_cue"`       // 权力让渡/服从/安全语境信号 (0~1)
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
