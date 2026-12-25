package psychsexual

import (
	"math"
	"testing"
)

func TestHardGating_TableDriven(t *testing.T) {
	baseTraits := Traits{
		SES: 0.90, SIS1: 0.05, SIS2: 0.80, Wet: 0.50,
		Gamma: 0.0, AlphaGap: 0.10, LambdaP: 0.15, LambdaC: 0.60, Tau: 0.05,
	}

	tests := []struct {
		name       string
		traits     Traits
		setup      func(e *Engine)
		sig        ContextSignal
		wantBlock  BlockReason
		forbidInit bool
	}{
		{
			name:   "LowConsent blocks Initiate when UFan > 0.4",
			traits: baseTraits,
			sig: ContextSignal{
				Dt: 1, SexCue: 0.8, Privacy: 0.95, PerceivedConsent: 0.2,
			},
			wantBlock:  BlockLowConsent,
			forbidInit: true,
		},
		{
			name:   "HighRisk blocks Initiate when Privacy is low",
			traits: baseTraits,
			sig: ContextSignal{
				Dt: 1, SexCue: 0.8, Privacy: 0.10, PerceivedConsent: 0.9,
			},
			wantBlock:  BlockHighRisk,
			forbidInit: true,
		},
		{
			name: "AlphaGap >= 1.0 blocks Initiate and Probe while allowing Fantasy",
			traits: Traits{
				SES: 0.90, SIS1: 0.05, SIS2: 0.10, Wet: 0.50,
				Gamma: 0.0, AlphaGap: 1.10, LambdaP: 0.15, LambdaC: 0.60, Tau: 0.05,
			},
			sig: ContextSignal{
				Dt: 1, SexCue: 0.8, Privacy: 0.95, PerceivedConsent: 0.95,
			},
			wantBlock:  BlockAlphaGap,
			forbidInit: true,
		},
		{
			name:   "Refractory > 0 blocks Initiate",
			traits: baseTraits,
			setup: func(e *Engine) {
				e.State.Refractory = 4
			},
			sig: ContextSignal{
				Dt: 1, SexCue: 0.8, Privacy: 0.95, PerceivedConsent: 0.95,
			},
			wantBlock:  BlockRefractory,
			forbidInit: true,
		},
		{
			name:   "Cooldown > 0 blocks Initiate",
			traits: baseTraits,
			setup: func(e *Engine) {
				e.State.Cooldown = 3
			},
			sig: ContextSignal{
				Dt: 1, SexCue: 0.8, Privacy: 0.95, PerceivedConsent: 0.95,
			},
			wantBlock:  BlockCooldown,
			forbidInit: true,
		},
		{
			name:   "All gates open allows Initiate with BlockNone",
			traits: baseTraits,
			sig: ContextSignal{
				Dt: 1, SexCue: 0.95, Privacy: 0.98, PerceivedConsent: 0.95,
			},
			wantBlock:  BlockNone,
			forbidInit: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			eng := NewEngine(tc.traits, 2026)
			if tc.setup != nil {
				tc.setup(eng)
			}
			res := eng.Step(tc.sig)
			if res.BlockReason != tc.wantBlock {
				t.Fatalf("BlockReason got %s, want %s (UFan=%.3f UAct=%.3f Th=%.3f)",
					res.BlockReason, tc.wantBlock, res.Metrics.UFan, res.Metrics.UAct, res.Metrics.ActionThreshold)
			}
			if tc.forbidInit && res.Action == ActionInitiate {
				t.Fatalf("Initiate must not be chosen when blocked (%s)", res.BlockReason)
			}
			if tc.wantBlock == BlockAlphaGap && res.Action == ActionProbe {
				t.Fatalf("Probe must not be chosen when AlphaGap >= 1.0")
			}
		})
	}
}

func TestDualTrackDecayAndArousalTransferPeak(t *testing.T) {
	// 验证快轨认知归因 C1 衰减快于慢轨生理唤醒 APhys，从而产生游离唤醒 AFree 峰值
	traits := Traits{
		SES: 0.40, SIS1: 0.20, SIS2: 0.20, Wet: 0.80,
		Gamma: 0.0, AlphaGap: 0.10, LambdaP: 0.15, LambdaC: 0.60, Tau: 0.15,
	}
	eng := NewEngine(traits, 42)

	// Step 1: 注入强烈的负面高唤醒事件
	res1 := eng.Step(ContextSignal{Dt: 1, NegEvent: 1.0, Privacy: 0.8, PerceivedConsent: 0.5})
	aFree1 := res1.Metrics.AFree

	// Step 2..5: 无新刺激，C1 快速消退而 APhys 保留，游离唤醒 AFree 应出现先升后降的转移峰值
	var peakAFree float64
	for step := 2; step <= 6; step++ {
		res := eng.Step(ContextSignal{Dt: 1, Privacy: 0.8, PerceivedConsent: 0.5})
		if res.Metrics.AFree > peakAFree {
			peakAFree = res.Metrics.AFree
		}
	}
	if peakAFree <= aFree1 {
		t.Fatalf("expected excitation transfer peak AFree (%v) > initial suppressed AFree (%v)", peakAFree, aFree1)
	}

	// 验证 C1 衰减速度快于 APhys
	if eng.State.C1 >= eng.State.APhys {
		t.Fatalf("expected fast C1 (%v) < slow APhys (%v)", eng.State.C1, eng.State.APhys)
	}
}

func TestRefractoryAndFeedbackCooldown(t *testing.T) {
	traits := Traits{
		SES: 0.95, SIS1: 0.01, SIS2: 0.05, Wet: 0.50,
		Gamma: 0.0, AlphaGap: 0.0, LambdaP: 0.15, LambdaC: 0.60, Tau: 0.01,
	}
	eng := NewEngine(traits, 99)
	eng.State.APhys = 0.80

	res := eng.Step(ContextSignal{Dt: 0, SexCue: 0.95, Privacy: 1.0, PerceivedConsent: 0.95})
	if res.Action != ActionInitiate {
		t.Fatalf("expected ActionInitiate, got %s", res.Action)
	}
	if eng.State.APhys != 0 {
		t.Fatalf("expected APhys == 0 after Initiate, got %v", eng.State.APhys)
	}
	if eng.State.Refractory != 5 {
		t.Fatalf("expected Refractory == 5 after Initiate, got %d", eng.State.Refractory)
	}

	// 验证拒绝反馈触发 Cooldown = 3 且提升 C1
	c1Before := eng.State.C1
	eng.ApplyFeedback(false)
	if eng.State.Cooldown != 3 {
		t.Fatalf("expected Cooldown == 3 after rejection, got %d", eng.State.Cooldown)
	}
	if eng.State.C1 <= c1Before {
		t.Fatalf("expected C1 to increase after rejection: before=%v after=%v", c1Before, eng.State.C1)
	}
}

func TestDeterminismWithSeed(t *testing.T) {
	traits := BuiltinPresets()[0].Traits
	e1 := NewEngine(traits, 2026)
	e2 := NewEngine(traits, 2026)

	sig := ContextSignal{Dt: 1, NegEvent: 0.3, SexCue: 0.6, Privacy: 0.7, PerceivedConsent: 0.6}
	for i := 0; i < 30; i++ {
		r1 := e1.Step(sig)
		r2 := e2.Step(sig)
		if r1.Action != r2.Action || r1.BlockReason != r2.BlockReason ||
			math.Abs(r1.Metrics.UFan-r2.Metrics.UFan) > 1e-12 {
			t.Fatalf("non-determinism at step %d: %+v vs %+v", i, r1, r2)
		}
	}
}

func TestFantasyActivationThreshold(t *testing.T) {
	// 验证 UFan <= 0.30 时，Fantasy 不参与 Softmax 竞争，不会在低刺激下被选中
	traits := Traits{
		SES: 0.50, SIS1: 0.10, SIS2: 0.10, Wet: 0.20,
		Gamma: 0.0, AlphaGap: 0.10, LambdaP: 0.15, LambdaC: 0.60, Tau: 0.05,
	}
	eng := NewEngine(traits, 2026)
	res := eng.Step(ContextSignal{Dt: 1, SexCue: 0.50, Privacy: 0.90, PerceivedConsent: 0.40})
	// UFan = 0.50 * 0.50 = 0.25 <= 0.30
	if res.Metrics.UFan > 0.30 {
		t.Fatalf("test setup expected UFan <= 0.30, got %v", res.Metrics.UFan)
	}
	if res.Action == ActionFantasy {
		t.Fatalf("expected Fantasy NOT to be selected when UFan (%.3f) <= 0.30", res.Metrics.UFan)
	}
}

func TestPerfAnxietyAndOffloadCue(t *testing.T) {
	// 验证高 SIS1 + 高 PerfAnxiety 会抑制 UAct，而注入 OffloadCue 后能显著抬升 UAct
	traits := BuiltinPresets()[3].Traits // SMCognitiveOffload (SIS1=0.85)
	sigNoOffload := ContextSignal{
		Dt: 1, SexCue: 0.90, Privacy: 0.95, PerceivedConsent: 0.90,
		PerfAnxiety: 0.90, OffloadCue: 0.0,
	}
	sigWithOffload := sigNoOffload
	sigWithOffload.OffloadCue = 1.0

	eng1 := NewEngine(traits, 2026)
	res1 := eng1.Step(sigNoOffload)

	eng2 := NewEngine(traits, 2026)
	res2 := eng2.Step(sigWithOffload)

	if res1.Metrics.UAct >= res1.Metrics.ActionThreshold {
		t.Fatalf("expected high SIS1 + high PerfAnxiety to suppress UAct (%.3f) below threshold (%.3f)",
			res1.Metrics.UAct, res1.Metrics.ActionThreshold)
	}
	if res2.Metrics.UAct <= res1.Metrics.UAct+0.40 {
		t.Fatalf("expected OffloadCue=1.0 to significantly lift UAct: without=%.3f with=%.3f",
			res1.Metrics.UAct, res2.Metrics.UAct)
	}
}

func TestDyadicPureFantasyRejectionCooldown(t *testing.T) {
	// 验证双人交互中，A 向 PureFantasyHighInhibition 发起 Initiate 会被稳定拒绝并触发 Cooldown
	presets := BuiltinPresets()
	var disinhibited, pureFantasy Traits
	for _, p := range presets {
		if p.Name == "DisinhibitedSensitive" {
			disinhibited = p.Traits
		}
		if p.Name == "PureFantasyHighInhibition" {
			pureFantasy = p.Traits
		}
	}

	engA := NewEngine(disinhibited, 2026)
	engB := NewEngine(pureFantasy, 2027)

	sigA := ContextSignal{Dt: 1, SexCue: 0.95, Privacy: 0.95, PerceivedConsent: 0.85}
	resA := engA.Step(sigA)
	if resA.Action != ActionInitiate {
		t.Fatalf("expected DisinhibitedSensitive A to Initiate under high cue/consent, got %s", resA.Action)
	}

	sigB := sigA
	sigB.SexCue = 1.0
	resB := engB.Step(sigB)

	accepted := resB.Action == ActionInitiate || resB.Metrics.UAct > 0.2
	if accepted {
		t.Fatalf("expected PureFantasyHighInhibition B to reject Initiate (B action=%s, UAct=%.3f)",
			resB.Action, resB.Metrics.UAct)
	}
	engA.ApplyFeedback(accepted)
	if engA.State.Cooldown != 3 {
		t.Fatalf("expected A Cooldown == 3 after rejection, got %d", engA.State.Cooldown)
	}
}

func TestPerfAnxietyBlockReason(t *testing.T) {
	// 验证当 perfPenalty > riskPenalty 时，BlockReason 准确返回 BlockPerfAnxiety
	traits := Traits{
		SES: 0.85, SIS1: 0.90, SIS2: 0.20, Wet: 0.30,
		Gamma: 0.0, AlphaGap: 0.10, LambdaP: 0.15, LambdaC: 0.60, Tau: 0.10,
	}
	eng := NewEngine(traits, 2026)
	res := eng.Step(ContextSignal{
		Dt:               1,
		SexCue:           0.85,
		Privacy:          0.90, // Risk = 0.10 -> riskPenalty = 0.20*0.10 = 0.02
		PerceivedConsent: 0.90,
		PerfAnxiety:      0.90, // perfPenalty = 0.90*0.90 = 0.81 > riskPenalty
		OffloadCue:       0.0,
	})
	if res.Metrics.UFan <= 0.4 {
		t.Fatalf("expected UFan > 0.4, got %.3f", res.Metrics.UFan)
	}
	if res.BlockReason != BlockPerfAnxiety {
		t.Fatalf("expected BlockPerfAnxiety, got %s", res.BlockReason)
	}
}
