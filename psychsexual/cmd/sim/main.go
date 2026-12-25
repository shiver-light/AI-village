package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"math"
	"math/rand"
	"os"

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

func sampleAgentSignal(rng *rand.Rand, privacy float64, rel DyadicState) psychsexual.ContextSignal {
	neg := 0.0
	if rng.Float64() < 0.22 {
		neg = 0.35 + 0.65*rng.Float64()
	}
	sexCue := 0.10 + 0.85*rng.Float64()
	disinhib := 0.0
	if rng.Float64() < 0.15 {
		disinhib = 0.20 + 0.45*rng.Float64()
	}
	perfAnxiety := 0.15 + 0.65*rng.Float64()
	offloadCue := 0.0
	if privacy > 0.6 && rel.Trust > 0.45 && rng.Float64() < 0.45 {
		offloadCue = 0.6 + rng.Float64()*0.4
	}
	noise := (rng.Float64()*2.0 - 1.0) * 0.10
	return psychsexual.ContextSignal{
		Dt:               1.0,
		NegEvent:         neg,
		SexCue:           sexCue,
		Privacy:          privacy,
		PerceivedConsent: clamp01(0.45*rel.Trust + 0.45*rel.Intimacy + noise),
		Disinhibition:    disinhib,
		PerfAnxiety:      perfAnxiety,
		OffloadCue:       offloadCue,
	}
}

func applyCrossCue(sig *psychsexual.ContextSignal, partnerPrev psychsexual.Action) {
	switch partnerPrev {
	case psychsexual.ActionProbe:
		sig.SexCue = clamp01(sig.SexCue + 0.35)
	case psychsexual.ActionInitiate:
		sig.SexCue = clamp01(sig.SexCue + 0.65)
	}
}

func evaluateResponseAndFeedback(
	prevActorAction psychsexual.Action,
	prevActorConc *psychsexual.ConcreteAction,
	responderRes psychsexual.ActionResult,
	responderTraits psychsexual.Traits,
	actorEng *psychsexual.Engine,
	actorTel *psychsexual.Telemetry,
	rel *DyadicState,
) {
	if prevActorAction != psychsexual.ActionProbe && prevActorAction != psychsexual.ActionInitiate {
		return
	}

	// 硬边界禁区拦截：100% 拒绝并触发双倍信任惩罚 (Trust -0.10)
	if prevActorConc != nil && responderTraits.HardLimits[prevActorConc.Type] {
		rel.Trust = clamp01(rel.Trust - 0.10)
		actorEng.ApplyFeedback(false)
		if actorTel != nil {
			actorTel.HardLimitReject++
			actorTel.RecordActionFeedback(prevActorAction, false)
		}
		return
	}

	compat := 0.5
	if prevActorConc != nil {
		compat = psychsexual.CompatScore(responderTraits, prevActorConc.Type)
	}

	switch prevActorAction {
	case psychsexual.ActionProbe:
		probeThresh := 0.12 - 0.15*(compat-0.5)
		accepted := (responderRes.Action != psychsexual.ActionWithdraw) &&
			(responderRes.Action == psychsexual.ActionProbe ||
				responderRes.Action == psychsexual.ActionInitiate ||
				responderRes.Metrics.UAct > probeThresh)
		if accepted {
			rel.Intimacy = clamp01(rel.Intimacy + 0.03)
			rel.Trust = clamp01(rel.Trust + 0.01)
		} else {
			rel.Intimacy = clamp01(rel.Intimacy - 0.01)
		}
		actorEng.ApplyFeedback(accepted)
		if actorTel != nil {
			actorTel.RecordActionFeedback(psychsexual.ActionProbe, accepted)
		}

	case psychsexual.ActionInitiate:
		initThresh := 0.35 - 0.20*(compat-0.5)
		accepted := responderRes.Action == psychsexual.ActionInitiate || responderRes.Metrics.UAct > initThresh
		if accepted {
			rel.Intimacy = clamp01(rel.Intimacy + 0.06)
			rel.Trust = clamp01(rel.Trust + 0.04)
		} else {
			rel.Trust = clamp01(rel.Trust - 0.05)
			rel.Intimacy = clamp01(rel.Intimacy - 0.03)
		}
		actorEng.ApplyFeedback(accepted)
		if actorTel != nil {
			actorTel.RecordActionFeedback(psychsexual.ActionInitiate, accepted)
		}
	}
}

func findPreset(presets []psychsexual.Preset, name string) psychsexual.Preset {
	for _, p := range presets {
		if p.Name == name {
			return p
		}
	}
	return presets[0]
}

// runSymmetricDyadicPair 执行单拍同步推进 + 上一拍信号响应的双向对称闭环仿真（含两阶段具体动作解析）。
func runSymmetricDyadicPair(
	pairLabel string,
	runIdx int,
	steps int,
	engA, engB *psychsexual.Engine,
	rngEnv, rngA, rngB *rand.Rand,
	telA, telB *psychsexual.Telemetry,
	catalog []psychsexual.ConcreteAction,
	csvWriter *csv.Writer,
) (DyadicState, int) {
	rel := DyadicState{Trust: 0.5, Intimacy: 0.4}
	telA.Runs++
	telB.Runs++

	prevActA := psychsexual.ActionIgnore
	prevActB := psychsexual.ActionIgnore
	var prevConcA, prevConcB *psychsexual.ConcreteAction
	mutualInit := 0

	for s := 1; s <= steps; s++ {
		privacy := 0.25 + 0.75*rngEnv.Float64()

		sigA := sampleAgentSignal(rngA, privacy, rel)
		sigB := sampleAgentSignal(rngB, privacy, rel)
		applyCrossCue(&sigA, prevActB)
		applyCrossCue(&sigB, prevActA)

		resA := engA.Step(sigA)
		resB := engB.Step(sigB)
		telA.Record(resA)
		telB.Record(resB)

		concA := psychsexual.ResolveAction(rngA, engA.Traits, resA, sigA, rel.Intimacy, rel.Trust, catalog)
		concB := psychsexual.ResolveAction(rngB, engB.Traits, resB, sigB, rel.Intimacy, rel.Trust, catalog)
		telA.RecordConcrete(concA)
		telB.RecordConcrete(concB)

		// 评估 A 上一拍发起（由 B 当步响应）与 B 上一拍发起（由 A 当步响应）
		evaluateResponseAndFeedback(prevActA, prevConcA, resB, engB.Traits, engA, telA, &rel)
		evaluateResponseAndFeedback(prevActB, prevConcB, resA, engA.Traits, engB, telB, &rel)

		if resA.Action == psychsexual.ActionInitiate && resB.Action == psychsexual.ActionInitiate {
			mutualInit++
		}

		if csvWriter != nil {
			aID, aType := "", ""
			if concA != nil {
				aID, aType = concA.ID, string(concA.Type)
			}
			bID, bType := "", ""
			if concB != nil {
				bID, bType = concB.ID, string(concB.Type)
			}
			row := []string{
				pairLabel,
				fmt.Sprintf("%d", runIdx),
				fmt.Sprintf("%d", s),
				fmt.Sprintf("%.4f", privacy),
				fmt.Sprintf("%.4f", rel.Trust),
				fmt.Sprintf("%.4f", rel.Intimacy),
				string(resA.Action),
				fmt.Sprintf("%.4f", resA.Metrics.AFree),
				fmt.Sprintf("%.4f", resA.Metrics.UFan),
				fmt.Sprintf("%.4f", resA.Metrics.UAct),
				string(resA.BlockReason),
				string(resB.Action),
				fmt.Sprintf("%.4f", resB.Metrics.AFree),
				fmt.Sprintf("%.4f", resB.Metrics.UFan),
				fmt.Sprintf("%.4f", resB.Metrics.UAct),
				string(resB.BlockReason),
				aID,
				aType,
				bID,
				bType,
			}
			_ = csvWriter.Write(row)
		}

		prevActA = resA.Action
		prevActB = resB.Action
		prevConcA = concA
		prevConcB = concB
	}
	return rel, mutualInit
}

func formatDyadicSummary(
	label string,
	runs, steps int,
	telA, telB *psychsexual.Telemetry,
	mutualInit int,
	avgTrust, avgIntim float64,
) string {
	return fmt.Sprintf(
		"=== [dyadic] %s (Runs=%d, Steps=%d) ===\n"+
			"  A Actions : Ignore=%d, Fantasy=%d, Probe=%d, Initiate=%d, Withdraw=%d\n"+
			"  A Funnel  : Probe=%d (Acc=%d, Rej=%d) -> Initiate=%d (Acc=%d, Rej=%d) | HardLimitRej=%d\n"+
			"  A Top3    : %s\n"+
			"  A Blocks  : HighRisk=%d, PerfAnxiety=%d, LowConsent=%d, Refractory=%d, AlphaGap=%d, Cooldown=%d\n"+
			"  B Actions : Ignore=%d, Fantasy=%d, Probe=%d, Initiate=%d, Withdraw=%d\n"+
			"  B Funnel  : Probe=%d (Acc=%d, Rej=%d) -> Initiate=%d (Acc=%d, Rej=%d) | HardLimitRej=%d\n"+
			"  B Top3    : %s\n"+
			"  B Blocks  : HighRisk=%d, PerfAnxiety=%d, LowConsent=%d, Refractory=%d, AlphaGap=%d, Cooldown=%d\n"+
			"  Mutual    : MutualInitiate=%d | HardLimitReject=%d | FinalRel: AvgTrust=%.3f, AvgIntimacy=%.3f\n",
		label, runs, runs*steps,
		telA.ActionCounts[psychsexual.ActionIgnore], telA.ActionCounts[psychsexual.ActionFantasy],
		telA.ActionCounts[psychsexual.ActionProbe], telA.ActionCounts[psychsexual.ActionInitiate], telA.ActionCounts[psychsexual.ActionWithdraw],
		telA.ProbeSteps, telA.ProbeAccepted, telA.ProbeRejected,
		telA.InitiateSteps, telA.InitiateAccepted, telA.InitiateRejected, telA.HardLimitReject,
		telA.TopConcrete(3),
		telA.BlockCounts[psychsexual.BlockHighRisk], telA.BlockCounts[psychsexual.BlockPerfAnxiety],
		telA.BlockCounts[psychsexual.BlockLowConsent], telA.BlockCounts[psychsexual.BlockRefractory],
		telA.BlockCounts[psychsexual.BlockAlphaGap], telA.BlockCounts[psychsexual.BlockCooldown],
		telB.ActionCounts[psychsexual.ActionIgnore], telB.ActionCounts[psychsexual.ActionFantasy],
		telB.ActionCounts[psychsexual.ActionProbe], telB.ActionCounts[psychsexual.ActionInitiate], telB.ActionCounts[psychsexual.ActionWithdraw],
		telB.ProbeSteps, telB.ProbeAccepted, telB.ProbeRejected,
		telB.InitiateSteps, telB.InitiateAccepted, telB.InitiateRejected, telB.HardLimitReject,
		telB.TopConcrete(3),
		telB.BlockCounts[psychsexual.BlockHighRisk], telB.BlockCounts[psychsexual.BlockPerfAnxiety],
		telB.BlockCounts[psychsexual.BlockLowConsent], telB.BlockCounts[psychsexual.BlockRefractory],
		telB.BlockCounts[psychsexual.BlockAlphaGap], telB.BlockCounts[psychsexual.BlockCooldown],
		mutualInit, telA.HardLimitReject+telB.HardLimitReject, avgTrust, avgIntim,
	)
}

func buildPairs(matrix bool) [][2]string {
	if !matrix {
		return [][2]string{
			{"Balanced", "Balanced"},
			{"DisinhibitedSensitive", "PureFantasyHighInhibition"},
			{"HighArousalTransfer", "Balanced"},
			{"SMCognitiveOffload", "Balanced"},
		}
	}
	matrixPresets := []string{
		"Balanced",
		"PureFantasyHighInhibition",
		"HighArousalTransfer",
		"SMCognitiveOffload",
	}
	pairs := make([][2]string, 0, len(matrixPresets)*len(matrixPresets))
	for _, a := range matrixPresets {
		for _, b := range matrixPresets {
			pairs = append(pairs, [2]string{a, b})
		}
	}
	return pairs
}

func runDyadicSimulation(mode string, matrix bool, seed int64, steps, runs int, csvPath string) error {
	presets := psychsexual.BuiltinPresets()
	pairs := buildPairs(matrix)
	catalog := psychsexual.DefaultActionCatalog()

	var csvWriter *csv.Writer
	var csvFile *os.File
	if csvPath != "" {
		f, err := os.Create(csvPath)
		if err != nil {
			return fmt.Errorf("create csv %s: %w", csvPath, err)
		}
		csvFile = f
		defer csvFile.Close()
		csvWriter = csv.NewWriter(csvFile)
		header := []string{
			"pair", "run", "step", "privacy", "trust", "intimacy",
			"a_action", "a_afree", "a_ufan", "a_uact", "a_block",
			"b_action", "b_afree", "b_ufan", "b_uact", "b_block",
			"a_concrete_id", "a_pref_type", "b_concrete_id", "b_pref_type",
		}
		if err := csvWriter.Write(header); err != nil {
			return fmt.Errorf("write csv header: %w", err)
		}
	}

	for _, pair := range pairs {
		pA := findPreset(presets, pair[0])
		pB := findPreset(presets, pair[1])
		label := fmt.Sprintf("%s <-> %s", pA.Name, pB.Name)
		telA := psychsexual.NewTelemetry(pA.Name)
		telB := psychsexual.NewTelemetry(pB.Name)
		telA.Mode = mode
		telB.Mode = mode

		var trustSum, intimSum float64
		var mutualTotal int
		for r := 0; r < runs; r++ {
			runSeed := seed + int64(r)*1009
			engA := psychsexual.NewEngine(pA.Traits, runSeed+7)
			engB := psychsexual.NewEngine(pB.Traits, runSeed+17)
			rel, mutual := runSymmetricDyadicPair(
				label, r+1, steps, engA, engB,
				rand.New(rand.NewSource(runSeed)),
				rand.New(rand.NewSource(runSeed+29)),
				rand.New(rand.NewSource(runSeed+41)),
				telA, telB, catalog, csvWriter,
			)
			trustSum += rel.Trust
			intimSum += rel.Intimacy
			mutualTotal += mutual
		}
		fmt.Println(formatDyadicSummary(
			label, runs, steps, telA, telB, mutualTotal,
			trustSum/float64(runs), intimSum/float64(runs),
		))
	}

	if csvWriter != nil {
		csvWriter.Flush()
		if err := csvWriter.Error(); err != nil {
			return fmt.Errorf("flush csv: %w", err)
		}
	}
	return nil
}

func main() {
	mode := flag.String("mode", "dyadic", "Simulation mode: single or dyadic")
	matrix := flag.Bool("matrix", false, "Run full 4x4 (16 pairs) preset matrix in dyadic mode")
	seed := flag.Int64("seed", 2026, "Random seed for reproducible simulation")
	steps := flag.Int("steps", 100, "Number of steps per run")
	runs := flag.Int("runs", 10, "Number of independent runs per preset/pair")
	csvPath := flag.String("csv", "", "Optional CSV trace output path (empty = disabled)")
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

	if err := runDyadicSimulation(*mode, *matrix, *seed, *steps, *runs, *csvPath); err != nil {
		fmt.Fprintf(os.Stderr, "dyadic simulation error: %v\n", err)
		os.Exit(1)
	}
}
