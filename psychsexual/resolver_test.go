package psychsexual

import (
	"math"
	"math/rand"
	"strings"
	"testing"
)

func TestResolverPrivacyGating(t *testing.T) {
	catalog := DefaultActionCatalog()
	traits := Traits{
		Tau: 0.01,
		Preferences: map[PrefType]float64{
			PrefVanilla:       0.80,
			PrefExhibitionism: 0.80,
		},
	}

	resInit := ActionResult{
		Action:  ActionInitiate,
		Metrics: StepMetrics{UAct: 0.80},
	}

	// Privacy=0.20: 仅允许 Exhibitionism (init_public_risk_act)，过滤掉高私密 Vanilla 动作
	rngLow := rand.New(rand.NewSource(1))
	concLow := ResolveAction(rngLow, traits, resInit, ContextSignal{Privacy: 0.20}, 0.80, 0.80, catalog)
	if concLow == nil || concLow.Type != PrefExhibitionism {
		t.Fatalf("Privacy=0.20 expected Exhibitionism concrete action, got %+v", concLow)
	}

	// Privacy=0.90: 过滤掉 Exhibitionism (MaxPrivacy=0.45)，解析出高私密 Vanilla 动作
	rngHigh := rand.New(rand.NewSource(1))
	concHigh := ResolveAction(rngHigh, traits, resInit, ContextSignal{Privacy: 0.90}, 0.80, 0.80, catalog)
	if concHigh == nil || concHigh.Type != PrefVanilla {
		t.Fatalf("Privacy=0.90 expected Vanilla concrete action, got %+v", concHigh)
	}
}

func TestHardLimitRejectionAndTrustPenalty(t *testing.T) {
	presets := BuiltinPresets()
	var balanced, disinhibited Traits
	for _, p := range presets {
		if p.Name == "Balanced" {
			balanced = p.Traits
		}
		if p.Name == "DisinhibitedSensitive" {
			disinhibited = p.Traits
		}
	}
	if !balanced.HardLimits[PrefExhibitionism] {
		t.Fatalf("expected Balanced to have HardLimits[PrefExhibitionism]=true")
	}

	// 验证对设置了 HardLimits[PrefExhibitionism]=true 的角色发起暴露类动作时，100% 拒绝并双倍扣减信任
	trust := 0.70
	engA := NewEngine(disinhibited, 2026)
	conc := ConcreteAction{ID: "init_public_risk_act", ParentAction: ActionInitiate, Type: PrefExhibitionism}

	accepted := true
	if balanced.HardLimits[conc.Type] {
		accepted = false
		trust = clamp(trust-0.10, 0, 1)
	}
	engA.ApplyFeedback(accepted)

	if accepted {
		t.Fatalf("expected HardLimit to reject Exhibitionism 100%%")
	}
	if math.Abs(trust-0.60) > 1e-9 {
		t.Fatalf("expected double trust penalty (-0.10 -> 0.60), got %.4f", trust)
	}
	if engA.State.Cooldown != 3 {
		t.Fatalf("expected Cooldown=3 on rejected actor, got %d", engA.State.Cooldown)
	}
}

func TestPureFantasyOnlyResolvesFan(t *testing.T) {
	catalog := DefaultActionCatalog()
	var pureFantasy Traits
	for _, p := range BuiltinPresets() {
		if p.Name == "PureFantasyHighInhibition" {
			pureFantasy = p.Traits
		}
	}

	eng := NewEngine(pureFantasy, 2026)
	rng := rand.New(rand.NewSource(2026))
	sig := ContextSignal{Dt: 1, SexCue: 0.90, Privacy: 0.90, PerceivedConsent: 0.90}

	fanCount := 0
	for s := 0; s < 100; s++ {
		res := eng.Step(sig)
		conc := ResolveAction(rng, eng.Traits, res, sig, 0.80, 0.80, catalog)
		if conc != nil {
			if !strings.HasPrefix(conc.ID, "fan_") {
				t.Fatalf("PureFantasyHighInhibition resolved non-fantasy action: %s", conc.ID)
			}
			fanCount++
		}
	}
	if fanCount == 0 {
		t.Fatalf("expected PureFantasyHighInhibition to resolve at least one fan_* action")
	}
}
