package psychsexual

import (
	"math"
	"math/rand"
	"testing"
)

func findBuiltinPreset(name string) Traits {
	for _, p := range BuiltinPresets() {
		if p.Name == name {
			return p.Traits
		}
	}
	panic("preset not found: " + name)
}

func runDyadicEvoTestPair(seed int64, steps int) (State, int) {
	tA := findBuiltinPreset("SMCognitiveOffload")
	tB := findBuiltinPreset("SMDominantCaretaker")
	engA := NewEngine(tA, seed+7)
	engB := NewEngine(tB, seed+17)
	engA.EnableEvolution = true
	engB.EnableEvolution = true

	rngEnv := rand.New(rand.NewSource(seed))
	rngA := rand.New(rand.NewSource(seed + 29))
	rngB := rand.New(rand.NewSource(seed + 41))
	catalog := DefaultActionCatalog()

	trust := 0.50
	intimacy := 0.40
	prevActA, prevActB := ActionIgnore, ActionIgnore
	var prevConcA, prevConcB *ConcreteAction
	prevPrivacy := 0.50
	rollbacks := 0

	for s := 1; s <= steps; s++ {
		privacy := 0.25 + 0.75*rngEnv.Float64()
		offload := 0.0
		if privacy > 0.6 && trust > 0.45 && rngA.Float64() < 0.45 {
			offload = 0.6 + rngA.Float64()*0.4
		}
		if trust >= 0.50 && offload < 0.75 {
			offload = 0.75
		}

		negA, negB := 0.0, 0.0
		if rngA.Float64() < 0.22 {
			negA = 0.35 + 0.65*rngA.Float64()
		}
		if rngB.Float64() < 0.22 {
			negB = 0.35 + 0.65*rngB.Float64()
		}
		disA, disB := 0.0, 0.0
		if rngA.Float64() < 0.15 {
			disA = 0.20 + 0.45*rngA.Float64()
		}
		if rngB.Float64() < 0.15 {
			disB = 0.20 + 0.45*rngB.Float64()
		}

		sigA := ContextSignal{
			Dt:               1.0,
			NegEvent:         negA,
			SexCue:           0.10 + 0.85*rngA.Float64(),
			Privacy:          privacy,
			PerceivedConsent: clamp(0.45*trust+0.45*intimacy, 0, 1),
			Disinhibition:    disA,
			PerfAnxiety:      (0.15 + 0.65*rngA.Float64()) * 0.6,
			OffloadCue:       offload,
			Trust:            trust,
		}
		sigB := ContextSignal{
			Dt:               1.0,
			NegEvent:         negB,
			SexCue:           0.10 + 0.85*rngB.Float64(),
			Privacy:          privacy,
			PerceivedConsent: clamp(0.45*trust+0.45*intimacy, 0, 1),
			Disinhibition:    disB,
			PerfAnxiety:      0.15 + 0.65*rngB.Float64(),
		}
		if prevActB == ActionProbe {
			sigA.SexCue = clamp(sigA.SexCue+0.35, 0, 1)
		} else if prevActB == ActionInitiate {
			sigA.SexCue = clamp(sigA.SexCue+0.65, 0, 1)
		}
		if prevConcB != nil && prevConcB.Type == PrefSMDom {
			sigA.OffloadCue = clamp(sigA.OffloadCue+0.80, 0, 1)
		}
		if prevActA == ActionProbe {
			sigB.SexCue = clamp(sigB.SexCue+0.35, 0, 1)
		} else if prevActA == ActionInitiate {
			sigB.SexCue = clamp(sigB.SexCue+0.65, 0, 1)
		}

		resA := engA.Step(sigA)
		resB := engB.Step(sigB)
		concA := ResolveActionWithHabituation(rngA, engA.Traits, resA, sigA, intimacy, trust, engA.State.Habituation, catalog)
		concB := ResolveActionWithHabituation(rngB, engB.Traits, resB, sigB, intimacy, trust, engB.State.Habituation, catalog)

		accA, hlA := false, false
		if prevActA == ActionProbe || prevActA == ActionInitiate {
			if prevConcA != nil && engB.Traits.HardLimits[prevConcA.Type] {
				hlA = true
				trust = clamp(trust-0.10, 0, 1)
			} else {
				accA = resB.Action != ActionWithdraw
				if accA {
					intimacy = clamp(intimacy+0.05, 0, 1)
					trust = clamp(trust+0.03, 0, 1)
				}
			}
			engA.ApplyFeedback(accA)
			ev := UpdateEvolution(rngA, engA.Traits, &engA.State, prevActA, prevConcA, accA, hlA, prevPrivacy, trust)
			if ev == "TraumaRollback" {
				trust = clamp(trust-0.06, 0, 1)
				rollbacks++
			}
		} else {
			UpdateEvolution(rngA, engA.Traits, &engA.State, prevActA, prevConcA, false, false, prevPrivacy, trust)
		}

		prevActA, prevActB = resA.Action, resB.Action
		prevConcA, prevConcB = concA, concB
		prevPrivacy = privacy
	}
	return engA.State, rollbacks
}

func TestEvolutionStageProgressionAndNondeterminism(t *testing.T) {
	const runs = 8
	const steps = 200

	progressed := false
	seenStages := make(map[int]bool)
	seenSIS2 := make(map[int]bool)
	seenRollbacks := make(map[int]bool)

	for r := 0; r < runs; r++ {
		st, rb := runDyadicEvoTestPair(int64(2026)+int64(r)*1009, steps)
		if st.CurrSIS1 < 0.85 && st.Stage >= 1 {
			progressed = true
		}
		seenStages[st.Stage] = true
		seenSIS2[int(math.Round(st.CurrSIS2*100))] = true
		seenRollbacks[rb] = true
	}

	if !progressed {
		t.Fatalf("expected SMCognitiveOffload <-> SMDominantCaretaker to drop SIS1 and advance beyond Stage 0 within 200 steps")
	}
	if len(seenStages) < 2 && len(seenSIS2) < 2 && len(seenRollbacks) < 2 {
		t.Fatalf("expected non-deterministic variation across seeds, got stages=%v sis2=%v rollbacks=%v",
			seenStages, seenSIS2, seenRollbacks)
	}
}

func TestEvolutionMinSIS2Floor(t *testing.T) {
	balanced := findBuiltinPreset("Balanced")
	eng := NewEngine(balanced, 2026)
	eng.EnableEvolution = true
	rng := rand.New(rand.NewSource(2026))

	// 强制处于高信任、高习惯化、低SIS1 条件，连续尝试边界松动
	eng.State.CurrSIS1 = 0.20
	eng.State.Habituation = 0.80
	conc := &ConcreteAction{ID: "init_intimate_sex", ParentAction: ActionInitiate, Type: PrefVanilla}

	for i := 0; i < 100; i++ {
		UpdateEvolution(rng, eng.Traits, &eng.State, ActionInitiate, conc, true, false, 0.90, 0.95)
	}

	if eng.State.CurrSIS2 < balanced.SIS2-1e-9 && eng.State.CurrSIS2 < balanced.MinSIS2-1e-9 {
		t.Fatalf("expected Balanced CurrSIS2 (%.4f) never to drop below MinSIS2 (%.4f)",
			eng.State.CurrSIS2, balanced.MinSIS2)
	}
	if eng.Traits.HardLimits[PrefExhibitionism] != true {
		t.Fatalf("expected Balanced HardLimits[Exhibitionism] to remain locked when MinSIS2=%.2f", balanced.MinSIS2)
	}
}

func runCoupledTestPair(seed int64, steps int) (Engine, Engine, float64) {
	tA := findBuiltinPreset("NTRInitiatorMale")
	tB := findBuiltinPreset("PartnerGroupFemale")
	engA := NewEngine(tA, seed+7)
	engB := NewEngine(tB, seed+17)
	engA.EnableEvolution = true
	engB.EnableEvolution = true

	rngEnv := rand.New(rand.NewSource(seed))
	rngA := rand.New(rand.NewSource(seed + 29))
	rngB := rand.New(rand.NewSource(seed + 41))
	catalog := DefaultActionCatalog()

	trust, intimacy := 0.50, 0.40
	prevActA, prevActB := ActionIgnore, ActionIgnore
	var prevConcA, prevConcB *ConcreteAction
	prevPrivacy := 0.50

	for s := 1; s <= steps; s++ {
		privacy := 0.25 + 0.75*rngEnv.Float64()
		negA, negB := 0.0, 0.0
		if rngA.Float64() < 0.22 {
			negA = 0.35 + 0.65*rngA.Float64()
		}
		if rngB.Float64() < 0.22 {
			negB = 0.35 + 0.65*rngB.Float64()
		}
		disA, disB := 0.0, 0.0
		if rngA.Float64() < 0.15 {
			disA = 0.20 + 0.45*rngA.Float64()
		}
		if rngB.Float64() < 0.15 {
			disB = 0.20 + 0.45*rngB.Float64()
		}

		sigA := ContextSignal{
			Dt:               1.0,
			NegEvent:         negA,
			SexCue:           0.10 + 0.85*rngA.Float64(),
			Privacy:          privacy,
			PerceivedConsent: clamp(0.45*trust+0.45*intimacy, 0, 1),
			Disinhibition:    disA,
			PerfAnxiety:      0.15 + 0.65*rngA.Float64(),
		}
		sigB := ContextSignal{
			Dt:               1.0,
			NegEvent:         negB,
			SexCue:           0.10 + 0.85*rngB.Float64(),
			Privacy:          privacy,
			PerceivedConsent: clamp(0.45*trust+0.45*intimacy, 0, 1),
			Disinhibition:    disB,
			PerfAnxiety:      0.15 + 0.65*rngB.Float64(),
		}
		if prevActB == ActionProbe {
			sigA.SexCue = clamp(sigA.SexCue+0.35, 0, 1)
		} else if prevActB == ActionInitiate {
			sigA.SexCue = clamp(sigA.SexCue+0.65, 0, 1)
		}
		if prevActA == ActionProbe {
			sigB.SexCue = clamp(sigB.SexCue+0.35, 0, 1)
		} else if prevActA == ActionInitiate {
			sigB.SexCue = clamp(sigB.SexCue+0.65, 0, 1)
		}

		resA := engA.Step(sigA)
		resB := engB.Step(sigB)
		concA := ResolveActionWithState(rngA, engA.Traits, engA.State, true, resA, sigA, intimacy, trust, catalog)
		concB := ResolveActionWithState(rngB, engB.Traits, engB.State, true, resB, sigB, intimacy, trust, catalog)

		accA, hlA := false, false
		if prevActA == ActionProbe || prevActA == ActionInitiate {
			if prevConcA != nil && engB.Traits.HardLimits[prevConcA.Type] {
				hlA = true
				trust = clamp(trust-0.10, 0, 1)
			} else {
				accA = resB.Action != ActionWithdraw
				if accA {
					intimacy = clamp(intimacy+0.05, 0, 1)
					trust = clamp(trust+0.04, 0, 1)
				}
			}
			engA.ApplyFeedback(accA)
		}
		accB, hlB := false, false
		if prevActB == ActionProbe || prevActB == ActionInitiate {
			if prevConcB != nil && engA.Traits.HardLimits[prevConcB.Type] {
				hlB = true
				trust = clamp(trust-0.10, 0, 1)
			} else {
				accB = resA.Action != ActionWithdraw
				if accB {
					intimacy = clamp(intimacy+0.05, 0, 1)
					trust = clamp(trust+0.04, 0, 1)
				}
			}
			engB.ApplyFeedback(accB)
		}

		if ev := UpdateEvolution(rngA, engA.Traits, &engA.State, prevActA, prevConcA, accA, hlA, prevPrivacy, trust); ev == "TraumaRollback" {
			trust = clamp(trust-0.06, 0, 1)
		}
		UpdateCoupledEvolution(rngA, engA.Traits, &engA.State, prevActA, prevConcA, accA, hlA, prevPrivacy, &trust, CoupledEvoSignal{
			PartnerConc:           concB,
			JustEnteredRefractory: prevActA == ActionInitiate && accA,
		})

		if ev := UpdateEvolution(rngB, engB.Traits, &engB.State, prevActB, prevConcB, accB, hlB, prevPrivacy, trust); ev == "TraumaRollback" {
			trust = clamp(trust-0.06, 0, 1)
		}
		partnerPermB := trust >= 0.68 && ((concA != nil && concA.Type == PrefNTR) || (prevConcA != nil && prevConcA.Type == PrefNTR))
		UpdateCoupledEvolution(rngB, engB.Traits, &engB.State, prevActB, prevConcB, accB, hlB, prevPrivacy, &trust, CoupledEvoSignal{
			PartnerPermission:     partnerPermB,
			PartnerConc:           concA,
			JustEnteredRefractory: prevActB == ActionInitiate && accB,
		})

		prevActA, prevActB = resA.Action, resB.Action
		prevConcA, prevConcB = concA, concB
		prevPrivacy = privacy
	}
	return *engA, *engB, trust
}

func TestCoupledNTRAndGroupUnlock(t *testing.T) {
	foundDropAndUnlock := false
	for r := 0; r < 10; r++ {
		engA, engB, _ := runCoupledTestPair(int64(2026)+int64(r)*1009, 200)
		if engA.State.CurrAlphaGap < 0.78 && !engB.Traits.HardLimits[PrefGroup] {
			foundDropAndUnlock = true
			break
		}
	}
	if !foundDropAndUnlock {
		t.Fatalf("expected NTRInitiatorMale <-> PartnerGroupFemale to drop A.CurrAlphaGap (<0.80) and unlock B.HardLimits[PrefGroup] within 200 steps")
	}
}

func TestPureFantasyAlphaGapLocked(t *testing.T) {
	pf := findBuiltinPreset("PureFantasyHighInhibition")
	eng := NewEngine(pf, 2026)
	eng.EnableEvolution = true
	rng := rand.New(rand.NewSource(2026))

	eng.State.Habituation = 0.80
	trust := 0.95
	conc := &ConcreteAction{ID: "init_safe_roleplay", ParentAction: ActionInitiate, Type: PrefNTR, Intensity: 0.65}

	for i := 0; i < 100; i++ {
		UpdateCoupledEvolution(rng, eng.Traits, &eng.State, ActionInitiate, conc, true, false, 0.90, &trust, CoupledEvoSignal{})
		if eng.State.CurrAlphaGap < 1.0 {
			t.Fatalf("expected PureFantasyHighInhibition CurrAlphaGap (>=1.0) never to sink, got %.4f", eng.State.CurrAlphaGap)
		}
	}
}

func TestNTRBacklashDecoupling(t *testing.T) {
	engA := NewEngine(findBuiltinPreset("NTRInitiatorMale"), 2026)
	engB := NewEngine(findBuiltinPreset("PartnerGroupFemale"), 2026)
	engA.EnableEvolution = true
	engB.EnableEvolution = true

	// 模拟双方均已演化至高阶段 (S2/S3)
	engA.State.CurrAlphaGap = 0.15
	engA.State.NTRStage = 3
	engB.State.CurrSIS2 = 0.25
	engB.State.CurrGroupPref = 0.70
	engB.State.GroupStage = 3
	bGroupPrefBefore := engB.State.CurrGroupPref

	rng := rand.New(rand.NewSource(42))
	trust := 0.60
	conc := &ConcreteAction{ID: "init_real_ntr", ParentAction: ActionInitiate, Type: PrefNTR, Intensity: 0.90}

	triggered := false
	for i := 0; i < 50; i++ {
		ev := UpdateCoupledEvolution(rng, engA.Traits, &engA.State, ActionInitiate, conc, true, false, 0.80, &trust, CoupledEvoSignal{
			JustEnteredRefractory: true,
		})
		if ev == "NTRBacklash" {
			triggered = true
			break
		}
	}
	if !triggered {
		t.Fatalf("expected NTRBacklash to trigger for NTRStage>=2 on high-intensity NTR initiation")
	}
	if engA.State.CurrAlphaGap <= 0.45 {
		t.Fatalf("expected A.CurrAlphaGap to rebound sharply after NTRBacklash, got %.4f", engA.State.CurrAlphaGap)
	}
	if engB.State.CurrGroupPref != bGroupPrefBefore || engB.State.GroupStage != 3 {
		t.Fatalf("expected B.CurrGroupPref (%.2f) and GroupStage (%d) to remain decoupled when A has NTRBacklash",
			engB.State.CurrGroupPref, engB.State.GroupStage)
	}
}

func TestStageGatingForCoupledActions(t *testing.T) {
	catalog := DefaultActionCatalog()
	rng := rand.New(rand.NewSource(2026))
	resInit := ActionResult{Action: ActionInitiate, Metrics: StepMetrics{UAct: 0.90}}
	sig := ContextSignal{Privacy: 0.80}

	// 1. NTRStage < 3 时绝不能解析出 init_real_ntr
	ntrTraits := findBuiltinPreset("NTRInitiatorMale")
	ntrTraits.Tau = 0.05
	stNTR := State{CurrNTRPref: 0.95, NTRStage: 2}
	for i := 0; i < 50; i++ {
		act := ResolveActionWithState(rng, ntrTraits, stNTR, true, resInit, sig, 0.90, 0.90, catalog)
		if act != nil && act.ID == "init_real_ntr" {
			t.Fatalf("expected init_real_ntr to be gated when NTRStage=%d (<3)", stNTR.NTRStage)
		}
	}

	// 2. GroupStage < 3 时绝不能解析出 init_threesome
	grpTraits := findBuiltinPreset("PartnerGroupFemale")
	grpTraits.Tau = 0.05
	stGrp := State{CurrGroupPref: 0.95, CurrSIS2: 0.35, GroupStage: 2}
	for i := 0; i < 50; i++ {
		act := ResolveActionWithState(rng, grpTraits, stGrp, true, resInit, sig, 0.90, 0.90, catalog)
		if act != nil && act.ID == "init_threesome" {
			t.Fatalf("expected init_threesome to be gated when GroupStage=%d (<3)", stGrp.GroupStage)
		}
	}
}

func TestSubjectSnapbackRaisesAlphaGapAndSIS1(t *testing.T) {
	agpTraits := findBuiltinPreset("AGPProjectionMale")
	eng := NewEngine(agpTraits, 2026)
	eng.EnableEvolution = true
	eng.State.CurrAlphaGap = 0.15
	eng.State.NTRStage = 3
	eng.State.CurrSIS1 = 0.25

	rng := rand.New(rand.NewSource(7))
	trust := 0.55
	conc := &ConcreteAction{ID: "init_proxy_group", ParentAction: ActionInitiate, Type: PrefRoleplayAGP, Intensity: 0.90}

	triggered := false
	for i := 0; i < 50; i++ {
		ev := UpdateCoupledEvolution(rng, eng.Traits, &eng.State, ActionInitiate, conc, true, false, 0.80, &trust, CoupledEvoSignal{
			JustEnteredRefractory: true,
		})
		if ev == "SubjectSnapback" {
			triggered = true
			break
		}
	}
	if !triggered {
		t.Fatalf("expected SubjectSnapback to trigger for AGPProjectionMale at NTRStage>=2")
	}
	if eng.State.CurrAlphaGap <= 0.50 {
		t.Fatalf("expected CurrAlphaGap to rebound sharply, got %.4f", eng.State.CurrAlphaGap)
	}
	if eng.State.CurrSIS1 <= 0.40 {
		t.Fatalf("expected CurrSIS1 to spike on SubjectSnapback, got %.4f", eng.State.CurrSIS1)
	}
}

func TestExchangeSymmetryGatingAndAsymmetryRollback(t *testing.T) {
	catalog := DefaultActionCatalog()
	ntrTraits := findBuiltinPreset("NTRInitiatorMale")
	grpTraits := findBuiltinPreset("PartnerGroupFemale")
	rng := rand.New(rand.NewSource(2026))
	resInit := ActionResult{Action: ActionInitiate, Metrics: StepMetrics{UAct: 0.90}}
	sig := ContextSignal{Privacy: 0.70}

	// 1. 伴侣 Group 禁区未解锁时，RequireSymmetry 动作被过滤
	stA := State{CurrNTRPref: 0.85, CurrGroupPref: 0.45, NTRStage: 2, GroupStage: 1}
	stBLocked := State{CurrGroupPref: 0.10, CurrSIS2: 0.70, GroupStage: 0}
	for i := 0; i < 30; i++ {
		act := ResolveActionWithPartner(rng, ntrTraits, stA, grpTraits, stBLocked, true, resInit, sig, 0.90, 0.85, catalog)
		if act != nil && act.RequireSymmetry {
			t.Fatalf("expected RequireSymmetry action %s to be gated when partner Group HardLimit is locked", act.ID)
		}
	}

	// 2. 一方 NTRStage >= 2 且伴侣已解锁并达到 GroupStage >= 2 且 trust >= 0.75 时，可协商进入 init_soft_exchange
	stBReady := State{CurrGroupPref: 0.55, CurrSIS2: 0.35, GroupStage: 2}
	foundExchange := false
	for i := 0; i < 50; i++ {
		act := ResolveActionWithPartner(rng, ntrTraits, stA, grpTraits, stBReady, true, resInit, sig, 0.90, 0.85, catalog)
		if act != nil && act.ID == "init_soft_exchange" {
			foundExchange = true
			break
		}
	}
	if !foundExchange {
		t.Fatalf("expected negotiated init_soft_exchange when NTRStage>=2 and partner GroupStage>=2")
	}

	// 3. 发起 RequireSymmetry 被拒绝时触发 AsymmetryRollback
	stBReady.CurrSIS2 = 0.30
	stA.CurrSIS2 = 0.30
	trust := 0.80
	symConc := &ConcreteAction{ID: "init_soft_exchange", ParentAction: ActionInitiate, Type: PrefGroup, RequireSymmetry: true, Intensity: 0.70}
	rolledBack := false
	for i := 0; i < 30; i++ {
		ev := UpdateCoupledEvolution(rng, ntrTraits, &stA, ActionInitiate, symConc, false, false, 0.70, &trust, CoupledEvoSignal{
			PartnerGroupStage: 2,
			PartnerTraits:     &grpTraits,
			PartnerState:      &stBReady,
		})
		if ev == "AsymmetryRollback" {
			rolledBack = true
			break
		}
	}
	if !rolledBack {
		t.Fatalf("expected AsymmetryRollback when RequireSymmetry action is rejected")
	}
	if stA.CurrSIS2 <= 0.30 || stBReady.CurrSIS2 <= 0.30 {
		t.Fatalf("expected both sides CurrSIS2 to rebound on AsymmetryRollback, got self=%.2f partner=%.2f", stA.CurrSIS2, stBReady.CurrSIS2)
	}
}

func TestHumiliationInversionAndRealShameBreak(t *testing.T) {
	// 状态与类型正交：在 SMCognitiveOffload 上叠加 PrefHumiliation，验证 ShameMode 三态相变
	traits := findBuiltinPreset("SMCognitiveOffload")
	eng := NewEngine(traits, 2026)
	eng.Traits.Preferences[PrefHumiliation] = 0.70
	eng.EnableEvolution = true
	eng.State.APhys = 0.80
	eng.State.C1 = 0.10

	// 1. Trust >= 0.70 且 OffloadCue >= 0.30 时，ShameMode=Inverted，AFree 获得正向增益且 SIS1 扣分为 0
	drvSafe := eng.EvaluateDrive(ContextSignal{
		SexCue: 0.70, Privacy: 0.90, PerceivedConsent: 0.90, PerfAnxiety: 0.80, OffloadCue: 0.80, Trust: 0.80,
	})
	baseAFree := eng.State.APhys * (1.0 - (1.0-traits.Gamma)*eng.State.C1)
	if drvSafe.ShameMode != ShameInverted {
		t.Fatalf("expected ShameInverted when trust>=0.70 and AFree>=0.25, got %s", drvSafe.ShameMode)
	}
	if drvSafe.Metrics.AFree <= baseAFree+0.10 {
		t.Fatalf("expected positive AFree boost from humiliation inversion, got %.4f vs base %.4f", drvSafe.Metrics.AFree, baseAFree)
	}
	if drvSafe.SIS1Penalty != 0 {
		t.Fatalf("expected SIS1Penalty=0 in safe humiliation inversion, got %.4f", drvSafe.SIS1Penalty)
	}

	// 2. Trust < 0.65 时，ShameMode=Broken 且 Step() 更新 State.ShameMode
	eng.Step(ContextSignal{
		Dt: 1.0, SexCue: 0.70, Privacy: 0.90, PerceivedConsent: 0.50, PerfAnxiety: 0.80, OffloadCue: 0.80, Trust: 0.55,
	})
	if eng.State.ShameMode != ShameBroken {
		t.Fatalf("expected State.ShameMode=ShameBroken when trust<0.65, got %s", eng.State.ShameMode)
	}

	// 3. Trust < 0.65 执行 PrefHumiliation 触发 RealShameBreak
	rng := rand.New(rand.NewSource(2026))
	trust := 0.55
	sis1Before := eng.State.CurrSIS1
	humConc := &ConcreteAction{ID: "init_verbal_humiliation", ParentAction: ActionInitiate, Type: PrefHumiliation, Intensity: 0.70}
	ev := UpdateCoupledEvolution(rng, eng.Traits, &eng.State, ActionInitiate, humConc, true, false, 0.80, &trust, CoupledEvoSignal{})
	if ev != "RealShameBreak" {
		t.Fatalf("expected RealShameBreak when trust < 0.65, got %q", ev)
	}
	if eng.State.CurrSIS1 <= sis1Before {
		t.Fatalf("expected CurrSIS1 to rise on RealShameBreak, before=%.2f after=%.2f", sis1Before, eng.State.CurrSIS1)
	}
}

func TestDependenceNormalizedOffload(t *testing.T) {
	traits := findBuiltinPreset("SMCognitiveOffload")
	engNoDep := NewEngine(traits, 2026)
	engDep := NewEngine(traits, 2026)
	engDep.State.Dependence = 0.65

	sig := ContextSignal{SexCue: 0.80, Privacy: 0.90, PerceivedConsent: 0.80, PerfAnxiety: 0.85, OffloadCue: 0.0}
	drvNoDep := engNoDep.EvaluateDrive(sig)
	drvDep := engDep.EvaluateDrive(sig)

	if drvDep.SIS1Penalty >= drvNoDep.SIS1Penalty {
		t.Fatalf("expected Dependence>=0.60 to enforce normalized offload (lower SIS1Penalty), got dep=%.4f vs nodep=%.4f",
			drvDep.SIS1Penalty, drvNoDep.SIS1Penalty)
	}
}

func TestExchangePartnerIcebreakWithProbeGroupTalk(t *testing.T) {
	catalog := DefaultActionCatalog()
	exTraits := Traits{
		SIS2: 0.50, MinSIS2: 0.20, MinGroupSIS2: 0.20, Plasticity: 0.75, Tau: 0.14,
		Preferences: map[PrefType]float64{PrefGroup: 0.60, PrefVanilla: 0.55},
	}
	pTraits := exTraits
	rng := rand.New(rand.NewSource(2026))

	st := State{CurrSIS2: exTraits.SIS2, CurrGroupPref: 0.60, GroupStage: 1, Habituation: 0.25}
	pState := State{CurrSIS2: pTraits.SIS2, CurrGroupPref: 0.60, GroupStage: 1, Habituation: 0.25}

	// 1. GroupStage==1 时能解析出 probe_group_talk
	resProbe := ActionResult{Action: ActionProbe, Metrics: StepMetrics{UAct: 0.50}}
	sig := ContextSignal{Privacy: 0.70}
	foundProbe := false
	for i := 0; i < 30; i++ {
		act := ResolveActionWithPartner(rng, exTraits, st, pTraits, pState, true, resProbe, sig, 0.50, 0.75, catalog)
		if act != nil && act.ID == "probe_group_talk" {
			foundProbe = true
			break
		}
	}
	if !foundProbe {
		t.Fatalf("expected dynamic Group-capable traits at GroupStage=1 to resolve probe_group_talk")
	}

	// 2. probe_group_talk 被接受时同步下沉双方 CurrSIS2 并抬升 CurrGroupPref
	trust := 0.75
	sis2Before := st.CurrSIS2
	probeConc := &ConcreteAction{ID: "probe_group_talk", ParentAction: ActionProbe, Type: PrefGroup, Intensity: 0.40}
	UpdateCoupledEvolution(rng, exTraits, &st, ActionProbe, probeConc, true, false, 0.70, &trust, CoupledEvoSignal{
		PartnerGroupStage: pState.GroupStage,
		PartnerTraits:     &pTraits,
		PartnerState:      &pState,
	})
	if st.CurrSIS2 >= sis2Before || pState.CurrSIS2 >= sis2Before {
		t.Fatalf("expected both sides CurrSIS2 to sink after probe_group_talk, got self=%.4f partner=%.4f (before=%.4f)",
			st.CurrSIS2, pState.CurrSIS2, sis2Before)
	}
}

func TestNTRPairNeverTriggersAsymmetryRollback(t *testing.T) {
	ntrTraits := findBuiltinPreset("NTRInitiatorMale")
	grpTraits := findBuiltinPreset("PartnerGroupFemale")
	stNTR := State{CurrAlphaGap: 0.15, NTRStage: 3, GroupStage: 0}
	stGrp := State{CurrSIS2: 0.30, CurrGroupPref: 0.70, GroupStage: 3}

	rng := rand.New(rand.NewSource(2026))
	trust := 0.80
	// 单向 NTR 动作（RequireSymmetry=false）绝不会串台触发 AsymmetryRollback
	ntrConc := &ConcreteAction{ID: "init_real_ntr", ParentAction: ActionInitiate, Type: PrefNTR, RequireSymmetry: false, Intensity: 0.90}

	for i := 0; i < 50; i++ {
		ev := UpdateCoupledEvolution(rng, ntrTraits, &stNTR, ActionInitiate, ntrConc, false, false, 0.70, &trust, CoupledEvoSignal{
			PartnerGroupStage: stGrp.GroupStage,
			PartnerTraits:     &grpTraits,
			PartnerState:      &stGrp,
		})
		if ev == "AsymmetryRollback" {
			t.Fatalf("expected one-way NTR action never to trigger AsymmetryRollback")
		}
	}
}

func TestSMCognitiveOffloadRecordsShameInvertedIn200Steps(t *testing.T) {
	tA := findBuiltinPreset("SMCognitiveOffload")
	tB := findBuiltinPreset("SMDominantCaretaker")
	engA := NewEngine(tA, 2026+7)
	engB := NewEngine(tB, 2026+17)
	engA.EnableEvolution = true
	engB.EnableEvolution = true

	rngEnv := rand.New(rand.NewSource(2026))
	rngA := rand.New(rand.NewSource(2026 + 29))
	rngB := rand.New(rand.NewSource(2026 + 41))
	catalog := DefaultActionCatalog()

	trust, intimacy := 0.50, 0.40
	prevActA, prevActB := ActionIgnore, ActionIgnore
	var prevConcA, prevConcB *ConcreteAction
	prevPrivacy := 0.50
	invertedSteps := 0

	for s := 1; s <= 200; s++ {
		privacy := 0.25 + 0.75*rngEnv.Float64()
		negA, negB := 0.0, 0.0
		if rngA.Float64() < 0.22 {
			negA = 0.35 + 0.65*rngA.Float64()
		}
		if rngB.Float64() < 0.22 {
			negB = 0.35 + 0.65*rngB.Float64()
		}
		offload := 0.0
		if trust >= 0.50 {
			offload = 0.75
		}
		sigA := ContextSignal{
			Dt: 1.0, NegEvent: negA, SexCue: 0.10 + 0.85*rngA.Float64(), Privacy: privacy,
			PerceivedConsent: clamp(0.45*trust+0.45*intimacy, 0, 1), PerfAnxiety: (0.15 + 0.65*rngA.Float64()) * 0.6,
			OffloadCue: offload, Trust: trust,
		}
		sigB := ContextSignal{
			Dt: 1.0, NegEvent: negB, SexCue: 0.10 + 0.85*rngB.Float64(), Privacy: privacy,
			PerceivedConsent: clamp(0.45*trust+0.45*intimacy, 0, 1), PerfAnxiety: 0.15 + 0.65*rngB.Float64(), Trust: trust,
		}
		if prevActB == ActionProbe {
			sigA.SexCue = clamp(sigA.SexCue+0.35, 0, 1)
		} else if prevActB == ActionInitiate {
			sigA.SexCue = clamp(sigA.SexCue+0.65, 0, 1)
		}
		if prevConcB != nil && prevConcB.Type == PrefSMDom {
			sigA.OffloadCue = clamp(sigA.OffloadCue+0.80, 0, 1)
		}

		resA := engA.Step(sigA)
		resB := engB.Step(sigB)
		concA := ResolveActionCoupled(rngA, engA.Traits, engA.State, engB.State.GroupStage, true, resA, sigA, intimacy, trust, catalog)
		concB := ResolveActionCoupled(rngB, engB.Traits, engB.State, engA.State.GroupStage, true, resB, sigB, intimacy, trust, catalog)

		if engA.State.ShameMode == ShameInverted {
			invertedSteps++
		}

		accA, hlA := false, false
		if prevActA == ActionProbe || prevActA == ActionInitiate {
			if prevConcA != nil && engB.Traits.HardLimits[prevConcA.Type] {
				if prevActA == ActionProbe {
					trust = clamp(trust-0.02, 0, 1)
				} else {
					hlA = true
					trust = clamp(trust-0.10, 0, 1)
				}
			} else {
				accA = resB.Action != ActionWithdraw
				if accA {
					intimacy = clamp(intimacy+0.05, 0, 1)
					trust = clamp(trust+0.03, 0, 1)
				}
			}
			engA.ApplyFeedback(accA)
		}
		UpdateEvolution(rngA, engA.Traits, &engA.State, prevActA, prevConcA, accA, hlA, prevPrivacy, trust)
		UpdateCoupledEvolution(rngA, engA.Traits, &engA.State, prevActA, prevConcA, accA, hlA, prevPrivacy, &trust, CoupledEvoSignal{})

		prevActA, prevActB = resA.Action, resB.Action
		prevConcA, prevConcB = concA, concB
		prevPrivacy = privacy
	}
	if invertedSteps == 0 {
		t.Fatalf("expected SMCognitiveOffload <-> SMDominantCaretaker to record non-zero ShameInverted steps in 200 steps")
	}
}
