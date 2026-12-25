package psychsexual

import (
	"fmt"
	"strings"
)

// Telemetry 统计仿真过程中的动作分布、转化漏斗与各类拦截原因。
type Telemetry struct {
	PresetName       string              `json:"preset_name"`
	Mode             string              `json:"mode"`
	Runs             int                 `json:"runs"`
	TotalSteps       int                 `json:"total_steps"`
	ActionCounts     map[Action]int      `json:"action_counts"`
	BlockCounts      map[BlockReason]int `json:"block_counts"`
	HighFantasySteps int                 `json:"high_fantasy_steps"` // UFan > 0.4 的步数
	ProbeSteps       int                 `json:"probe_steps"`
	InitiateSteps    int                 `json:"initiate_steps"`
	ProbeAccepted    int                 `json:"probe_accepted"`
	ProbeRejected    int                 `json:"probe_rejected"`
	InitiateAccepted int                 `json:"initiate_accepted"`
	InitiateRejected int                 `json:"initiate_rejected"`
}

// NewTelemetry 初始化遥测统计器。
func NewTelemetry(presetName string) *Telemetry {
	return &Telemetry{
		PresetName:   presetName,
		Mode:         "single",
		ActionCounts: make(map[Action]int),
		BlockCounts:  make(map[BlockReason]int),
	}
}

// Record 记录单步输出。
func (t *Telemetry) Record(res ActionResult) {
	t.TotalSteps++
	t.ActionCounts[res.Action]++
	if res.Metrics.UFan > 0.4 {
		t.HighFantasySteps++
	}
	switch res.Action {
	case ActionProbe:
		t.ProbeSteps++
	case ActionInitiate:
		t.InitiateSteps++
	}
	if res.BlockReason != BlockNone {
		t.BlockCounts[res.BlockReason]++
	}
}

// RecordActionFeedback 按动作类型分别记录接受/拒绝反馈。
func (t *Telemetry) RecordActionFeedback(action Action, accepted bool) {
	switch action {
	case ActionProbe:
		if accepted {
			t.ProbeAccepted++
		} else {
			t.ProbeRejected++
		}
	case ActionInitiate:
		if accepted {
			t.InitiateAccepted++
		} else {
			t.InitiateRejected++
		}
	}
}

// FormatReport 生成结构化的终端遥测报告。
func (t *Telemetry) FormatReport() string {
	var b strings.Builder
	fmt.Fprintf(&b, "=== [%s] %s (Runs=%d, Steps=%d) ===\n", t.Mode, t.PresetName, t.Runs, t.TotalSteps)
	fmt.Fprintf(&b, "  Actions : Ignore=%d, Fantasy=%d, Probe=%d, Initiate=%d, Withdraw=%d\n",
		t.ActionCounts[ActionIgnore],
		t.ActionCounts[ActionFantasy],
		t.ActionCounts[ActionProbe],
		t.ActionCounts[ActionInitiate],
		t.ActionCounts[ActionWithdraw],
	)
	fmt.Fprintf(&b, "  Funnel  : HighUFan(>0.4)=%d -> Probe=%d (Acc=%d, Rej=%d) -> Initiate=%d (Acc=%d, Rej=%d)\n",
		t.HighFantasySteps,
		t.ProbeSteps, t.ProbeAccepted, t.ProbeRejected,
		t.InitiateSteps, t.InitiateAccepted, t.InitiateRejected,
	)
	fmt.Fprintf(&b, "  Blocks  : HighRisk=%d, PerfAnxiety=%d, LowConsent=%d, Refractory=%d, AlphaGap=%d, Cooldown=%d\n",
		t.BlockCounts[BlockHighRisk],
		t.BlockCounts[BlockPerfAnxiety],
		t.BlockCounts[BlockLowConsent],
		t.BlockCounts[BlockRefractory],
		t.BlockCounts[BlockAlphaGap],
		t.BlockCounts[BlockCooldown],
	)
	return b.String()
}
