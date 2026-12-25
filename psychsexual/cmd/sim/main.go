package main

import (
	"flag"
	"fmt"
	"math"
	"math/rand"

	"psychsexual"
)

// DyadicState 维护双人交互中的关系信任与亲密度状态，范围限制在 [0, 1]。
type DyadicState struct {
	Trust    float64
	Intimacy float64
}

func clamp01(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

type sharedStreamProvider struct {
	signals []psychsexual.ContextSignal
}

func (p *sharedStreamProvider) NextContext(step int) psychsexual.ContextSignal {
	return p.signals[(step-1)%len(p.signals)]
}

type singleFeedbackHandler struct {
	signals []psychsexual.ContextSignal
	rng     *rand.Rand
}

func (h *singleFeedbackHandler) HandleAction(step int, res psychsexual.ActionResult) (bool, bool) {
	if res.Action != psychsexual.ActionInitiate && res.Action != psychsexual.ActionProbe {
		return false, false
	}
	sig := h.signals[(step-1)%len(h.signals)]
	acceptProb := sig.PerceivedConsent
	if res.Action == psychsexual.ActionProbe {
		acceptProb = 0.25 + 0.65*sig.PerceivedConsent
	}
	return h.rng.Float64() < acceptProb, true
}

func generateEventStream(seed int64, steps int) []psychsexual.ContextSignal {
	rng := rand.New(rand.NewSource(seed))
	signals := make([]psychsexual.ContextSignal, steps)
	for i := 0; i < steps; i++ {
		neg := 0.0
		if rng.Float64() < 0.22 {
			neg = 0.35 + 0.65*rng.Float64()
		}
		sexCue := 0.10 + 0.85*rng.Float64()
		privacy := 0.25 + 0.75*rng.Float64()
		consent := 0.20 + 0.75*rng.Float64()
		disinhib := 0.0
		if rng.Float64() < 0.15 {
			disinhib = 0.20 + 0.45*rng.Float64()
		}
		// 注入表现焦虑与部分 SM 安全卸载语境信号
		perfAnxiety := 0.15 + 0.65*rng.Float64()
		offloadCue := 0.0
		if rng.Float64() < 0.35 {
			offloadCue = 0.60 + 0.40*rng.Float64()
		}
		signals[i] = psychsexual.ContextSignal{
			Dt:               1.0,
			NegEvent:         neg,
			SexCue:           sexCue,
			Privacy:          privacy,
			PerceivedConsent: consent,
			Disinhibition:    disinhib,
			PerfAnxiety:      perfAnxiety,
			OffloadCue:       offloadCue,
		}
	}
	return signals
}

func findPreset(presets []psychsexual.Preset, name string) psychsexual.Preset {
	for _, p := range presets {
		if p.Name == name {
			return p
		}
	}
	return presets[0]
}

// runDyadicPair 执行单次双人闭环交互仿真，并返回最终关系状态。
func runDyadicPair(
	engA, engB *psychsexual.Engine,
	stream []psychsexual.ContextSignal,
	rng *rand.Rand,
	telA *psychsexual.Telemetry,
) DyadicState {
	rel := DyadicState{Trust: 0.5, Intimacy: 0.4}
	telA.Runs++

	for _, baseSig := range stream {
		// 1. Agent A 感知到的对方意愿由当前 Trust、Intimacy 及少量随机噪声动态计算
		noise := (rng.Float64()*2.0 - 1.0) * 0.10
		sigA := baseSig
		sigA.PerceivedConsent = clamp01(0.45*rel.Trust + 0.45*rel.Intimacy + noise)
		// 在私密且信任度足够高的语境下，以 45% 概率注入安全/服从卸载信号
		if sigA.Privacy > 0.6 && rel.Trust > 0.45 {
			if rng.Float64() < 0.45 {
				sigA.OffloadCue = 0.6 + rng.Float64()*0.4
			} else {
				sigA.OffloadCue = 0.0
			}
		} else {
			sigA.OffloadCue = 0.0
		}
		resA := engA.Step(sigA)
		telA.Record(resA)

		// 2. A -> B 刺激转化：Probe 叠加 +0.35，Initiate 叠加 +0.65，共享 Privacy/OffloadCue 等环境上下文
		sigB := sigA
		sigB.SexCue = baseSig.SexCue
		switch resA.Action {
		case psychsexual.ActionProbe:
			sigB.SexCue = clamp01(sigB.SexCue + 0.35)
		case psychsexual.ActionInitiate:
			sigB.SexCue = clamp01(sigB.SexCue + 0.65)
		}
		sigB.PerceivedConsent = clamp01(0.45*rel.Trust + 0.45*rel.Intimacy)
		resB := engB.Step(sigB)

		// 3. B -> A 响应判定与反馈闭环
		switch resA.Action {
		case psychsexual.ActionProbe:
			accepted := (resB.Action != psychsexual.ActionWithdraw) &&
				(resB.Action == psychsexual.ActionProbe || resB.Action == psychsexual.ActionInitiate || resB.Metrics.UAct > 0.05)
			if accepted {
				rel.Intimacy = clamp01(rel.Intimacy + 0.03)
				rel.Trust = clamp01(rel.Trust + 0.01)
			} else {
				rel.Intimacy = clamp01(rel.Intimacy - 0.01)
			}
			engA.ApplyFeedback(accepted)
			telA.RecordActionFeedback(psychsexual.ActionProbe, accepted)

		case psychsexual.ActionInitiate:
			accepted := resB.Action == psychsexual.ActionInitiate || resB.Metrics.UAct > 0.35
			if accepted {
				rel.Intimacy = clamp01(rel.Intimacy + 0.06)
				rel.Trust = clamp01(rel.Trust + 0.04)
			} else {
				rel.Trust = clamp01(rel.Trust - 0.05)
				rel.Intimacy = clamp01(rel.Intimacy - 0.03)
			}
			engA.ApplyFeedback(accepted)
			telA.RecordActionFeedback(psychsexual.ActionInitiate, accepted)
		}
	}
	return rel
}

func main() {
	mode := flag.String("mode", "dyadic", "Simulation mode: single or dyadic")
	matrix := flag.Bool("matrix", false, "Run full 4x4 (16 pairs) preset matrix in dyadic mode")
	seed := flag.Int64("seed", 2026, "Random seed for reproducible simulation")
	steps := flag.Int("steps", 100, "Number of steps per run")
	runs := flag.Int("runs", 10, "Number of independent runs per preset/pair")
	flag.Parse()

	presets := psychsexual.BuiltinPresets()
	fmt.Printf("PsychSexual Simulation (mode=%s, seed=%d, steps=%d, runs=%d)\n\n", *mode, *seed, *steps, *runs)

	if *mode == "single" {
		for _, preset := range presets {
			tel := psychsexual.NewTelemetry(preset.Name)
			tel.Mode = "single"
			for r := 0; r < *runs; r++ {
				runSeed := *seed + int64(r)*1009
				stream := generateEventStream(runSeed, *steps)
				eng := psychsexual.NewEngine(preset.Traits, runSeed+7)
				runner := &psychsexual.Runner{
					Engine:    eng,
					Provider:  &sharedStreamProvider{signals: stream},
					Handler:   &singleFeedbackHandler{signals: stream, rng: rand.New(rand.NewSource(runSeed + 13))},
					Telemetry: tel,
				}
				runner.RunSteps(*steps)
			}
			fmt.Println(tel.FormatReport())
		}
		return
	}

	// dyadic 模式：默认跑 4 组典型配对；开启 -matrix 时跑 4x4=16 组全量矩阵
	pairs := [][2]string{
		{"Balanced", "Balanced"},
		{"DisinhibitedSensitive", "PureFantasyHighInhibition"},
		{"HighArousalTransfer", "Balanced"},
		{"SMCognitiveOffload", "Balanced"},
	}
	if *matrix {
		matrixPresets := []string{
			"Balanced",
			"PureFantasyHighInhibition",
			"HighArousalTransfer",
			"SMCognitiveOffload",
		}
		pairs = make([][2]string, 0, len(matrixPresets)*len(matrixPresets))
		for _, a := range matrixPresets {
			for _, b := range matrixPresets {
				pairs = append(pairs, [2]string{a, b})
			}
		}
	}

	for _, pair := range pairs {
		pA := findPreset(presets, pair[0])
		pB := findPreset(presets, pair[1])
		label := fmt.Sprintf("%s -> %s", pA.Name, pB.Name)
		tel := psychsexual.NewTelemetry(label)
		tel.Mode = "dyadic"

		var trustSum, intimSum float64
		for r := 0; r < *runs; r++ {
			runSeed := *seed + int64(r)*1009
			stream := generateEventStream(runSeed, *steps)
			engA := psychsexual.NewEngine(pA.Traits, runSeed+7)
			engB := psychsexual.NewEngine(pB.Traits, runSeed+17)
			rel := runDyadicPair(engA, engB, stream, rand.New(rand.NewSource(runSeed+29)), tel)
			trustSum += rel.Trust
			intimSum += rel.Intimacy
		}
		fmt.Print(tel.FormatReport())
		fmt.Printf("  FinalRel: AvgTrust=%.3f, AvgIntimacy=%.3f\n\n",
			trustSum/float64(*runs), intimSum/float64(*runs))
	}
}
