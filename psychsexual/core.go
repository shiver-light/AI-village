package psychsexual

import (
	"math"
	"math/rand"
)

// Engine 为“性心理状态 -> 性行动决策”正向仿真核心引擎。
// 使用独立 *rand.Rand 实例以保证严格可复现。
type Engine struct {
	Traits Traits
	State  State
	rng    *rand.Rand
}

// NewEngine 创建并初始化仿真引擎实例。
func NewEngine(traits Traits, seed int64) *Engine {
	if traits.LambdaP <= 0 {
		traits.LambdaP = 0.15
	}
	if traits.LambdaC <= 0 {
		traits.LambdaC = 0.60
	}
	if traits.Tau <= 0 {
		traits.Tau = 0.15
	}
	return &Engine{
		Traits: traits,
		State: State{
			ECtrl: 1.0,
		},
		rng: rand.New(rand.NewSource(seed)),
	}
}

func clamp(v, lo, hi float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Step 执行单步正向仿真：双轨衰减 -> 输入注入 -> 游离唤醒与双阶段效用 -> 硬门控 -> Softmax 采样 -> 状态反馈。
func (e *Engine) Step(sig ContextSignal) ActionResult {
	dt := math.Max(0, sig.Dt)

	// 1. 双轨自然衰减：生理唤醒（慢轨）与认知归因（快轨）分离衰减
	e.State.APhys = e.State.APhys * math.Exp(-e.Traits.LambdaP*dt)
	e.State.C1 = e.State.C1 * math.Exp(-e.Traits.LambdaC*dt)
	if e.State.Refractory > 0 {
		e.State.Refractory--
	}
	if e.State.Cooldown > 0 {
		e.State.Cooldown--
	}

	// 2. 输入注入与执行控制力更新
	neg := clamp(sig.NegEvent, 0, 1)
	if neg > 0 {
		e.State.APhys = math.Min(1.5, e.State.APhys+neg)
		e.State.C1 = math.Min(1.0, e.State.C1+neg)
	}
	disinhib := clamp(sig.Disinhibition, 0, 0.8)
	e.State.ECtrl = math.Max(0.2, 1.0-disinhib)

	// 3. 游离唤醒与双阶段效用计算
	// 游离唤醒 = 残留生理唤醒 * (1 - (1 - 同步泄漏率) * 负面认知归因)
	aFree := e.State.APhys * (1.0 - (1.0-e.Traits.Gamma)*e.State.C1)
	sexCue := clamp(sig.SexCue, 0, 1)
	uFan := sexCue*e.Traits.SES + e.Traits.Wet*aFree
	risk := 1.0 - clamp(sig.Privacy, 0, 1)
	offload := clamp(sig.OffloadCue, 0, 1)
	perfAnx := clamp(sig.PerfAnxiety, 0, 1)
	// 安全卸载信号 OffloadCue 可降低表现焦虑 SIS1 的有效抑制
	effectiveSIS1 := e.Traits.SIS1 * (1.0 - 0.8*offload)
	uAct := uFan*(1.0-e.Traits.AlphaGap) - (e.Traits.SIS2*risk + effectiveSIS1*perfAnx)
	actionThreshold := 0.4 * e.State.ECtrl

	metrics := StepMetrics{
		AFree:           aFree,
		UFan:            uFan,
		UAct:            uAct,
		ActionThreshold: actionThreshold,
	}

	// 4. 硬性门控与候选动作打分
	type candidate struct {
		action  Action
		utility float64
	}
	candidates := make([]candidate, 0, 5)
	candidates = append(candidates, candidate{action: ActionIgnore, utility: 0.38})
	// 仅当幻想效用 > 0.30 时才允许 Fantasy 参与竞争，避免低刺激下过度停留在幻想
	if uFan > 0.30 {
		candidates = append(candidates, candidate{action: ActionFantasy, utility: uFan})
	}

	if e.State.Cooldown > 0 {
		// 被拒冷却期内激活退缩倾向，表现焦虑越高越倾向退缩
		candidates = append(candidates, candidate{action: ActionWithdraw, utility: 0.35 + 0.15*e.Traits.SIS1})
	}

	if uAct > 0 && e.State.Cooldown == 0 {
		candidates = append(candidates, candidate{action: ActionProbe, utility: uAct - 0.05*e.Traits.SIS1})
	}

	consent := clamp(sig.PerceivedConsent, 0, 1)
	canInitiate := uAct > actionThreshold &&
		consent >= 0.5 &&
		e.State.Refractory == 0 &&
		e.State.Cooldown == 0

	if canInitiate {
		candidates = append(candidates, candidate{action: ActionInitiate, utility: uAct + 0.10 - 0.10*e.Traits.SIS1})
	}

	// 若幻想效用 > 0.4 但 Initiate 被阻断，按因果优先级记录精确拦截原因
	blockReason := BlockNone
	if uFan > 0.4 && !canInitiate {
		riskPenalty := e.Traits.SIS2 * risk
		perfPenalty := effectiveSIS1 * perfAnx
		switch {
		case e.State.Refractory > 0:
			blockReason = BlockRefractory
		case e.State.Cooldown > 0:
			blockReason = BlockCooldown
		case e.Traits.AlphaGap >= 1.0:
			blockReason = BlockAlphaGap
		case uAct <= actionThreshold:
			if perfPenalty > riskPenalty {
				blockReason = BlockPerfAnxiety
			} else {
				blockReason = BlockHighRisk
			}
		case consent < 0.5:
			blockReason = BlockLowConsent
		}
	}

	// 5. 数值稳定的 Softmax 采样（减去最大效用防止 exp 溢出）
	maxU := candidates[0].utility
	for i := 1; i < len(candidates); i++ {
		if candidates[i].utility > maxU {
			maxU = candidates[i].utility
		}
	}
	tau := e.Traits.Tau
	if tau <= 1e-6 {
		tau = 1e-6
	}
	exps := make([]float64, len(candidates))
	sumExp := 0.0
	for i, c := range candidates {
		v := math.Exp((c.utility - maxU) / tau)
		if math.IsNaN(v) || math.IsInf(v, 0) {
			v = 0
		}
		exps[i] = v
		sumExp += v
	}

	chosen := candidates[0].action
	if sumExp > 0 {
		r := e.rng.Float64() * sumExp
		cum := 0.0
		for i, v := range exps {
			cum += v
			if r <= cum {
				chosen = candidates[i].action
				break
			}
		}
	}

	// 6. 状态反馈闭环
	switch chosen {
	case ActionInitiate:
		e.State.APhys = 0
		e.State.Refractory = 5
	case ActionFantasy:
		e.State.APhys *= 0.7
	}

	return ActionResult{
		Action:      chosen,
		BlockReason: blockReason,
		Metrics:     metrics,
	}
}

// ApplyFeedback 处理外部交互结果反馈：被拒绝时进入 3 步冷却并轻微提升临时焦虑归因。
func (e *Engine) ApplyFeedback(accepted bool) {
	if !accepted {
		e.State.Cooldown = 3
		e.State.C1 = math.Min(1.0, e.State.C1+0.15)
	}
}
