package psychsexual

import (
	"math"
	"math/rand"
)

// Engine 为“性心理状态 -> 性行动决策”正向仿真核心引擎。
// 使用独立 *rand.Rand 实例以保证严格可复现。
type Engine struct {
	Traits          Traits
	State           State
	EnableEvolution bool
	EvolutionFlags  EvolutionConfig
	rng             *rand.Rand
	rngSeed         int64
	rngCalls        int64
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
	if traits.MinSIS1 <= 0 {
		traits.MinSIS1 = math.Min(0.15, traits.SIS1)
	}
	if traits.MinSIS2 <= 0 {
		traits.MinSIS2 = 0.15
	}
	if traits.MinAlphaGap <= 0 && traits.AlphaGap > 0 {
		traits.MinAlphaGap = traits.AlphaGap
	}
	if traits.MinGroupSIS2 <= 0 {
		traits.MinGroupSIS2 = traits.MinSIS2
	}
	if traits.Plasticity <= 0 {
		traits.Plasticity = 0.50
	}
	if traits.Preferences != nil {
		prefs := make(map[PrefType]float64, len(traits.Preferences))
		for k, v := range traits.Preferences {
			prefs[k] = v
		}
		traits.Preferences = prefs
	}
	if traits.HardLimits != nil {
		limits := make(map[PrefType]bool, len(traits.HardLimits))
		for k, v := range traits.HardLimits {
			limits[k] = v
		}
		traits.HardLimits = limits
	}
	exhPref := traits.Preferences[PrefExhibitionism]
	ntrPref := traits.Preferences[PrefNTR]
	groupPref := traits.Preferences[PrefGroup]
	return &Engine{
		Traits: traits,
		State: State{
			ECtrl:         1.0,
			CurrSIS1:      traits.SIS1,
			CurrSIS2:      traits.SIS2,
			CurrAlphaGap:  traits.AlphaGap,
			CurrExhPref:   exhPref,
			CurrNTRPref:   ntrPref,
			CurrGroupPref: groupPref,
			Stage:         EvalStage(traits.SIS1, traits.SIS2, exhPref),
			NTRStage:      EvalNTRStage(traits.AlphaGap),
			GroupStage:    EvalGroupStage(traits.SIS2, groupPref),
			ShameMode:     ShameNormal,
		},
		rng:     rand.New(rand.NewSource(seed)),
		rngSeed: seed,
	}
}

func (e *Engine) activeSIS() (float64, float64) {
	if e.EnableEvolution {
		return e.State.CurrSIS1, e.State.CurrSIS2
	}
	return e.Traits.SIS1, e.Traits.SIS2
}

func (e *Engine) activeAlphaGap() float64 {
	if e.EnableEvolution {
		return e.State.CurrAlphaGap
	}
	return e.Traits.AlphaGap
}

// RestoreEngine 从持久化快照确定性恢复引擎实例，兼容旧版 SchemaVersion < 2 快照。
func RestoreEngine(ps PersistedEngineState) *Engine {
	eng := NewEngine(ps.Traits, ps.RNGSeed)
	eng.EnableEvolution = ps.EnableEvolution
	eng.EvolutionFlags = ps.EvolutionFlags
	if ps.SchemaVersion < SnapshotSchemaVersion {
		// 迁移 Phase 3.7A-1 旧快照：保留动态即时状态，安全补齐 3.7A-1B 新增适应状态默认值
		st := eng.State
		st.APhys = ps.State.APhys
		st.C1 = ps.State.C1
		if ps.State.ECtrl >= 0.2 {
			st.ECtrl = ps.State.ECtrl
		}
		st.Refractory = ps.State.Refractory
		st.Cooldown = ps.State.Cooldown
		st.RefractorySec = ps.State.RefractorySec
		st.CooldownSec = ps.State.CooldownSec
		eng.State = st
	} else {
		eng.State = ps.State
		if eng.State.ShameMode == "" {
			eng.State.ShameMode = ShameNormal
		}
	}
	eng.rngCalls = ps.RNGCalls
	for i := int64(0); i < ps.RNGCalls; i++ {
		_ = eng.rng.Float64()
	}
	return eng
}

// ExportState 导出可确定性恢复的引擎状态快照。
func (e *Engine) ExportState() PersistedEngineState {
	return PersistedEngineState{
		SchemaVersion:   SnapshotSchemaVersion,
		Traits:          e.Traits,
		State:           e.State,
		EnableEvolution: e.EnableEvolution,
		EvolutionFlags:  e.EvolutionFlags,
		RNGSeed:         e.rngSeed,
		RNGCalls:        e.rngCalls,
	}
}

func (e *Engine) nextRand() float64 {
	e.rngCalls++
	return e.rng.Float64()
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

// AdvanceState 按模拟时间 dtMinutes 推进一次全局心理状态（双轨衰减、时间冷却、刺激注入、控制力更新）。
// 每个模拟时间步只应调用一次，不得因遍历多个对象而重复调用。
func (e *Engine) AdvanceState(dtMinutes float64, negEvent float64, disinhibition float64) {
	dt := math.Max(0, dtMinutes)

	// 1. 双轨自然衰减：生理唤醒（慢轨）与认知归因（快轨）分离衰减
	e.State.APhys = e.State.APhys * math.Exp(-e.Traits.LambdaP*dt)
	e.State.C1 = e.State.C1 * math.Exp(-e.Traits.LambdaC*dt)

	dtSec := dt * 60.0
	if e.State.RefractorySec > 0 {
		e.State.RefractorySec = math.Max(0, e.State.RefractorySec-dtSec)
		e.State.Refractory = int(math.Ceil(e.State.RefractorySec / 60.0))
	}
	if e.State.CooldownSec > 0 {
		e.State.CooldownSec = math.Max(0, e.State.CooldownSec-dtSec)
		e.State.Cooldown = int(math.Ceil(e.State.CooldownSec / 60.0))
	}

	// 2. 输入注入与执行控制力更新
	neg := clamp(negEvent, 0, 1)
	if neg > 0 {
		e.State.APhys = math.Min(1.5, e.State.APhys+neg)
		e.State.C1 = math.Min(1.0, e.State.C1+neg)
	}
	disinhib := clamp(disinhibition, 0, 0.8)
	e.State.ECtrl = math.Max(0.2, 1.0-disinhib)
}

// EvaluateDrive 为只读驱力评估：基于当前全局心理状态快照与对象情境信号计算精确分项，不修改任何状态。
func (e *Engine) EvaluateDrive(sig ContextSignal) DriveEvaluation {
	aFree := e.State.APhys * (1.0 - (1.0-e.Traits.Gamma)*e.State.C1)
	sexCue := clamp(sig.SexCue, 0, 1)
	if e.Traits.Preferences[PrefFetish] >= 0.70 {
		if sig.HasFetishCue {
			sexCue = clamp(sexCue*1.35, 0, 1)
		} else {
			sexCue *= 0.75
		}
	}

	sis1, sis2 := e.activeSIS()
	risk := 1.0 - clamp(sig.Privacy, 0, 1)
	offload := clamp(sig.OffloadCue, 0, 1)
	if e.State.Dependence >= 0.60 && offload < 0.70 {
		offload = 0.70
	}
	perfAnx := clamp(sig.PerfAnxiety, 0, 1)
	effectiveSIS1 := sis1 * (1.0 - 0.8*offload)
	if sig.HasCostumeCue && e.Traits.Preferences[PrefRoleplayAGP] >= 0.50 {
		effectiveSIS1 *= 0.60
	}
	shameMode := ShameNormal
	shameActive := e.EvolutionFlags.ShameModeEnabled || (e.EnableEvolution && e.EvolutionFlags == (EvolutionConfig{}))
	if shameActive && e.Traits.Preferences[PrefHumiliation] >= 0.50 && (offload >= 0.30 || (e.EnableEvolution && e.State.Stage >= 1)) {
		if sig.Trust >= 0.70 && aFree >= 0.25 {
			shameMode = ShameInverted
			aFree += 0.40 * sis1 * e.Traits.Gamma
			effectiveSIS1 = 0
		} else if sig.Trust < 0.65 {
			shameMode = ShameBroken
			effectiveSIS1 *= 2.0
		}
	}

	sesContrib := sexCue * e.Traits.SES
	wetContrib := e.Traits.Wet * aFree
	uFan := sesContrib + wetContrib

	sis1Penalty := effectiveSIS1 * perfAnx
	sis2Penalty := sis2 * risk
	alphaGap := e.activeAlphaGap()
	consent := clamp(sig.PerceivedConsent, 0, 1)
	if e.EnableEvolution && e.Traits.MinAlphaGap < 0.50 && sig.Privacy >= 0.50 {
		alphaGap = math.Max(e.Traits.MinAlphaGap, alphaGap-1.25*consent)
	}
	alphaGapContrib := -uFan * alphaGap

	uAct := uFan + alphaGapContrib - (sis2Penalty + sis1Penalty)
	actionThreshold := 0.4 * e.State.ECtrl

	inCooldown := e.State.Cooldown > 0 || e.State.CooldownSec > 0
	inRefractory := e.State.Refractory > 0 || e.State.RefractorySec > 0

	canFantasy := uFan > 0.30
	canProbe := uAct > 0 && !inCooldown
	canInitiate := uAct > actionThreshold && consent >= 0.5 && !inRefractory && !inCooldown

	blockReason := BlockNone
	if uFan > 0.4 && !canInitiate {
		switch {
		case inRefractory:
			blockReason = BlockRefractory
		case inCooldown:
			blockReason = BlockCooldown
		case alphaGap >= 1.0:
			blockReason = BlockAlphaGap
		case uAct <= actionThreshold:
			if sis1Penalty > sis2Penalty {
				blockReason = BlockPerfAnxiety
			} else {
				blockReason = BlockHighRisk
			}
		case consent < 0.5:
			blockReason = BlockLowConsent
		}
	}

	return DriveEvaluation{
		Metrics: StepMetrics{
			AFree:           aFree,
			UFan:            uFan,
			UAct:            uAct,
			ActionThreshold: actionThreshold,
		},
		SESContribution:      sesContrib,
		WetContribution:      wetContrib,
		SIS1Penalty:          sis1Penalty,
		SIS2Penalty:          sis2Penalty,
		AlphaGapContribution: alphaGapContrib,
		BlockReason:          blockReason,
		CanFantasy:           canFantasy,
		CanProbe:             canProbe,
		CanInitiate:          canInitiate,
		ShameMode:            shameMode,
		BaselineSIS1:         e.Traits.SIS1,
		DynamicSIS1:          sis1,
		EffectiveSIS1:        effectiveSIS1,
		BaselineSIS2:         e.Traits.SIS2,
		DynamicSIS2:          sis2,
		BaselineAlphaGap:     e.Traits.AlphaGap,
		DynamicAlphaGap:      alphaGap,
	}
}

// EvaluateIntent 基于 EvaluateDrive 生成全部候选动作、合法性、效用及（可选）影子意图采样。
// 绝不修改 APhys、Refractory 或 Cooldown（仅在 sample=true 时消耗内部 RNG）。
func (e *Engine) EvaluateIntent(sig ContextSignal, sample bool) IntentEvaluation {
	drv := e.EvaluateDrive(sig)
	inCooldown := e.State.Cooldown > 0 || e.State.CooldownSec > 0

	allActions := []Action{ActionIgnore, ActionFantasy, ActionWithdraw, ActionProbe, ActionInitiate}
	allElig := []bool{
		true,
		drv.CanFantasy,
		inCooldown,
		drv.CanProbe,
		drv.CanInitiate,
	}
	sis1, _ := e.activeSIS()
	fanUtil := drv.Metrics.UFan
	if e.EnableEvolution {
		if drv.CanInitiate {
			fanUtil *= 0.45
		} else if drv.CanProbe && sig.PerceivedConsent >= 0.40 {
			fanUtil *= 0.65
		}
	}
	initUtil := drv.Metrics.UAct + 0.10 - 0.10*sis1
	if e.EnableEvolution && sig.Privacy >= 0.65 {
		initUtil *= 1.0 - 0.35*e.State.Habituation
	}
	allUtils := []float64{
		0.38,
		fanUtil,
		0.35 + 0.15*sis1,
		drv.Metrics.UAct - 0.05*sis1,
		initUtil,
	}

	type cand struct {
		act  Action
		util float64
	}
	eligible := make([]cand, 0, len(allActions))
	for i, ok := range allElig {
		if ok {
			eligible = append(eligible, cand{act: allActions[i], util: allUtils[i]})
		}
	}

	selected := ActionIgnore
	if sample && len(eligible) > 0 {
		maxU := eligible[0].util
		for i := 1; i < len(eligible); i++ {
			if eligible[i].util > maxU {
				maxU = eligible[i].util
			}
		}
		tau := e.Traits.Tau
		if tau <= 1e-6 {
			tau = 0.15
		}
		exps := make([]float64, len(eligible))
		sumExp := 0.0
		for i, c := range eligible {
			v := math.Exp((c.util - maxU) / tau)
			if math.IsNaN(v) || math.IsInf(v, 0) {
				v = 0
			}
			exps[i] = v
			sumExp += v
		}
		selected = eligible[0].act
		if sumExp > 0 {
			r := e.nextRand() * sumExp
			cum := 0.0
			for i, v := range exps {
				cum += v
				if r <= cum {
					selected = eligible[i].act
					break
				}
			}
		}
	} else if len(eligible) > 0 {
		best := 0
		for i := 1; i < len(eligible); i++ {
			if eligible[i].util > eligible[best].util {
				best = i
			}
		}
		selected = eligible[best].act
	}

	var blockReasons []BlockReason
	if drv.BlockReason != BlockNone {
		blockReasons = append(blockReasons, drv.BlockReason)
	}

	return IntentEvaluation{
		CandidateActions:   allActions,
		CandidateUtilities: allUtils,
		Eligibility:        allElig,
		SelectedIntent:     selected,
		BlockReasons:       blockReasons,
		Drive:              drv,
	}
}

// ApplyExecutionFeedback 仅在实际提交内部心理活动（如 Fantasy）或实际执行外部行动后调用。
func (e *Engine) ApplyExecutionFeedback(action Action, accepted bool, hasPartnerResponse bool) {
	switch action {
	case ActionInitiate:
		if !hasPartnerResponse || accepted {
			e.State.APhys = 0
			e.State.Refractory = 5
			e.State.RefractorySec = 300.0
		}
	case ActionFantasy:
		e.State.APhys *= 0.7
	}
	if hasPartnerResponse && !accepted {
		e.State.Cooldown = 3
		e.State.CooldownSec = 180.0
		e.State.C1 = math.Min(1.0, e.State.C1+0.15)
	}
}

// Step 为独立仿真模块保留的单步闭环接口，内部委托给拆分后的标准生命周期。
func (e *Engine) Step(sig ContextSignal) ActionResult {
	// 兼容单步整数步数语义：先按步数递减旧整数计数，再按 dt 衰减连续状态
	if e.State.Refractory > 0 {
		e.State.Refractory--
		e.State.RefractorySec = float64(e.State.Refractory) * 60.0
	}
	if e.State.Cooldown > 0 {
		e.State.Cooldown--
		e.State.CooldownSec = float64(e.State.Cooldown) * 60.0
	}
	dt := math.Max(0, sig.Dt)
	e.State.APhys = e.State.APhys * math.Exp(-e.Traits.LambdaP*dt)
	e.State.C1 = e.State.C1 * math.Exp(-e.Traits.LambdaC*dt)
	neg := clamp(sig.NegEvent, 0, 1)
	if neg > 0 {
		e.State.APhys = math.Min(1.5, e.State.APhys+neg)
		e.State.C1 = math.Min(1.0, e.State.C1+neg)
	}
	disinhib := clamp(sig.Disinhibition, 0, 0.8)
	e.State.ECtrl = math.Max(0.2, 1.0-disinhib)

	intent := e.EvaluateIntent(sig, true)
	e.State.ShameMode = intent.Drive.ShameMode
	e.ApplyExecutionFeedback(intent.SelectedIntent, true, false)

	return ActionResult{
		Action:      intent.SelectedIntent,
		BlockReason: intent.Drive.BlockReason,
		Metrics:     intent.Drive.Metrics,
	}
}

// ApplyFeedback 处理外部交互结果反馈：被拒绝时进入 3 步冷却并轻微提升临时焦虑归因。
func (e *Engine) ApplyFeedback(accepted bool) {
	if !accepted {
		e.State.Cooldown = 3
		e.State.CooldownSec = 180.0
		e.State.C1 = math.Min(1.0, e.State.C1+0.15)
	}
}
