package main

import (
	"flag"
	"fmt"
	"math/rand"

	"psychsexual"
)

// sharedStreamProvider 为所有预设人设提供完全相同的共享事件流，便于横向比较分化轨迹。
type sharedStreamProvider struct {
	signals []psychsexual.ContextSignal
}

func (p *sharedStreamProvider) NextContext(step int) psychsexual.ContextSignal {
	return p.signals[(step-1)%len(p.signals)]
}

// dyadicFeedbackHandler 模拟双人交互中的对方独立响应（根据感知意愿与随机门限决定接受或拒绝）。
type dyadicFeedbackHandler struct {
	signals []psychsexual.ContextSignal
	rng     *rand.Rand
}

func (h *dyadicFeedbackHandler) HandleAction(step int, res psychsexual.ActionResult) (bool, bool) {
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
		signals[i] = psychsexual.ContextSignal{
			Dt:               1.0,
			NegEvent:         neg,
			SexCue:           sexCue,
			Privacy:          privacy,
			PerceivedConsent: consent,
			Disinhibition:    disinhib,
		}
	}
	return signals
}

func main() {
	seed := flag.Int64("seed", 2026, "Random seed for reproducible simulation")
	steps := flag.Int("steps", 100, "Number of steps per run")
	runs := flag.Int("runs", 10, "Number of independent runs per preset")
	flag.Parse()

	presets := psychsexual.BuiltinPresets()
	fmt.Printf("PsychSexual Simulation (seed=%d, steps=%d, runs=%d)\n\n", *seed, *steps, *runs)

	for _, preset := range presets {
		tel := psychsexual.NewTelemetry(preset.Name)
		for r := 0; r < *runs; r++ {
			runSeed := *seed + int64(r)*1009
			stream := generateEventStream(runSeed, *steps)
			eng := psychsexual.NewEngine(preset.Traits, runSeed+7)
			runner := &psychsexual.Runner{
				Engine:    eng,
				Provider:  &sharedStreamProvider{signals: stream},
				Handler:   &dyadicFeedbackHandler{signals: stream, rng: rand.New(rand.NewSource(runSeed + 13))},
				Telemetry: tel,
			}
			runner.RunSteps(*steps)
		}
		fmt.Println(tel.FormatReport())
	}
}
