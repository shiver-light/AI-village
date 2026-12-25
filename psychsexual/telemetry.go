package psychsexual

import (
	"fmt"
	"sort"
	"strings"
)

// Telemetry 统计仿真过程中的动作分布、转化漏斗、具体动作频次与各类拦截原因。
type Telemetry struct {
	PresetName       string              `json:"preset_name"`
	Mode             string              `json:"mode"`
	Runs             int                 `json:"runs"`
	TotalSteps       int                 `json:"total_steps"`
	ActionCounts     map[Action]int      `json:"action_counts"`
	BlockCounts      map[BlockReason]int `json:"block_counts"`
	ConcreteCounts   map[string]int      `json:"concrete_counts"`
	HighFantasySteps int                 `json:"high_fantasy_steps"` // UFan > 0.4 的步数
	ProbeSteps       int                 `json:"probe_steps"`
	InitiateSteps    int                 `json:"initiate_steps"`
	ProbeAccepted    int                 `json:"probe_accepted"`
	ProbeRejected    int                 `json:"probe_rejected"`
	InitiateAccepted int                 `json:"initiate_accepted"`
	InitiateRejected int                 `json:"initiate_rejected"`
	HardLimitReject  int                 `json:"hard_limit_reject"`
}

// NewTelemetry 初始化遥测统计器。
func NewTelemetry(presetName string) *Telemetry {
	return &Telemetry{
		PresetName:     presetName,
		Mode:           "single",
		ActionCounts:   make(map[Action]int),
		BlockCounts:    make(map[BlockReason]int),
		ConcreteCounts: make(map[string]int),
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

// RecordConcrete 记录解析出的具体动作 ID。
func (t *Telemetry) RecordConcrete(c *ConcreteAction) {
	if c != nil {
		t.ConcreteCounts[c.ID]++
	}
}

// TopConcrete 返回触发频次最高的前 n 个具体动作摘要。
func (t *Telemetry) TopConcrete(n int) string {
	if len(t.ConcreteCounts) == 0 {
		return "none"
	}
	type kv struct {
		id  string
		cnt int
	}
	items := make([]kv, 0, len(t.ConcreteCounts))
	for k, v := range t.ConcreteCounts {
		items = append(items, kv{k, v})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].cnt != items[j].cnt {
			return items[i].cnt > items[j].cnt
		}
		return items[i].id < items[j].id
	})
	if n > len(items) {
		n = len(items)
	}
	parts := make([]string, n)
	for i := 0; i < n; i++ {
		parts[i] = fmt.Sprintf("%s(%d)", items[i].id, items[i].cnt)
	}
	return strings.Join(parts, ", ")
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
