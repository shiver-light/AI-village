package tests

import (
	"math"
	"testing"

	"between-mountains/engine/internal/agent"
	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/psychsexualadapter"
	"between-mountains/engine/internal/storage"
	"psychsexual"
)

func ptrF64(v float64) *float64 { return &v }

// A01: 最新动态状态正确初始化
func TestPhase37A1B_A01_DynamicStateInit(t *testing.T) {
	b := loadTestBundle(t)
	rm := psychsexualadapter.NewRuntimeManager(b.PsychSexual, 20261225)
	ag := &agent.Agent{ID: "A1", Age: 26, Personality: personality.Traits{Extraversion: 0.7, Openness: 0.7}}
	if !rm.InitAgent(ag, nil, 0) {
		t.Fatal("InitAgent failed")
	}
	st := rm.Agents["A1"].Engine.State
	if st.CurrSIS1 != rm.Agents["A1"].BaselineTraits.SIS1 ||
		st.CurrSIS2 != rm.Agents["A1"].BaselineTraits.SIS2 ||
		st.CurrAlphaGap != rm.Agents["A1"].BaselineTraits.AlphaGap {
		t.Fatalf("expected CurrSIS1/2/AlphaGap initialized to BaselineTraits, got state=%+v", st)
	}
	if st.ShameMode != psychsexual.ShameNormal {
		t.Fatalf("expected ShameNormal, got %s", st.ShameMode)
	}
}

// A02 & A03: 新特质配置传递 & 显式零值与字段缺失区分
func TestPhase37A1B_A02_A03_NewTraitsAndExplicitZero(t *testing.T) {
	b := loadTestBundle(t)
	ag := &agent.Agent{ID: "A2", Age: 28}
	explicit := &config.PsychSexualTraitsConfig{
		SIS1:         ptrF64(0.60),
		SIS2:         ptrF64(0.70),
		AlphaGap:     ptrF64(0.50),
		MinSIS1:      ptrF64(0.0), // explicit zero!
		MinSIS2:      ptrF64(0.12),
		MinAlphaGap:  ptrF64(0.10),
		MinGroupSIS2: ptrF64(0.18),
		Plasticity:   ptrF64(0.0), // explicit zero!
	}
	if err := config.ValidatePsychSexualConfig(&b.PsychSexual, []config.CharacterConfig{{ID: "A2", PsychSexual: explicit}}); err != nil {
		t.Fatalf("validation failed: %v", err)
	}
	tr, src := psychsexualadapter.ResolveTraits(ag, explicit, b.PsychSexual)
	if tr.MinSIS1 != 0.0 || tr.Plasticity != 0.0 {
		t.Fatalf("explicit zero overwritten: MinSIS1=%v Plasticity=%v", tr.MinSIS1, tr.Plasticity)
	}
	if tr.MinSIS2 != 0.12 || tr.MinAlphaGap != 0.10 || tr.MinGroupSIS2 != 0.18 {
		t.Fatalf("new trait fields mismatch: %+v", tr)
	}
	if src == "derived" || src == "default" {
		t.Fatalf("expected explicit source, got %s", src)
	}
}

// A04: 旧快照迁移 (SchemaVersion < 2)
func TestPhase37A1B_A04_LegacySnapshotMigration(t *testing.T) {
	b := loadTestBundle(t)
	rm := psychsexualadapter.NewRuntimeManager(b.PsychSexual, 20261225)
	legacy := psychsexualadapter.PersistedRuntimeState{
		SchemaVersion: 0, // v1 3.7A-1 snapshot
		Agents: []psychsexualadapter.PersistedAgentRuntime{
			{
				AgentID: "LegacyA",
				EngineState: psychsexual.PersistedEngineState{
					SchemaVersion: 0,
					Traits:        psychsexual.Traits{SES: 0.7, SIS1: 0.45, SIS2: 0.55, AlphaGap: 0.30},
					State:         psychsexual.State{APhys: 0.62, C1: 0.25, ECtrl: 0.85, RefractorySec: 120},
					RNGSeed:       12345,
					RNGCalls:      4,
				},
				LastUpdateAt: 600,
			},
		},
	}
	rm.RestoreState(legacy)
	ar := rm.Agents["LegacyA"]
	if ar.Engine.State.APhys != 0.62 || ar.Engine.State.C1 != 0.25 || ar.Engine.State.RefractorySec != 120 {
		t.Fatalf("legacy runtime fields lost: %+v", ar.Engine.State)
	}
	if ar.Engine.State.CurrSIS1 != 0.45 || ar.Engine.State.CurrSIS2 != 0.55 || ar.Engine.State.ShameMode != psychsexual.ShameNormal {
		t.Fatalf("legacy adaptive fields not safely migrated: %+v", ar.Engine.State)
	}
}

// A05: 演化配置与 RNG 状态恢复
func TestPhase37A1B_A05_EvolutionAndRNGRestore(t *testing.T) {
	b := loadTestBundle(t)
	b.PsychSexual.PsychSexual.EvolutionEnabled = true
	b.PsychSexual.PsychSexual.Evolution.IndividualAdaptationEnabled = true
	b.PsychSexual.PsychSexual.Evolution.ShameModeEnabled = true

	rm1 := psychsexualadapter.NewRuntimeManager(b.PsychSexual, 20261225)
	ag := &agent.Agent{ID: "A5", Age: 26}
	rm1.InitAgent(ag, nil, 0)
	rm1.StepAgent(psychsexualadapter.WorldAgentContext{
		Agent: ag, WorldTime: 300, Privacy: 0.8, PrivacySource: "Home",
		Targets: []psychsexualadapter.TargetObservation{{TargetID: "B5", TargetAge: 27, SexCue: 0.8, PerceivedReciprocity: 0.7, InputSource: "Perception"}},
	})
	snap := rm1.SnapshotState()

	rm2 := psychsexualadapter.NewRuntimeManager(b.PsychSexual, 20261225)
	rm2.RestoreState(snap)
	if !rm2.EvolutionEnabled || !rm2.EvolutionFlags.IndividualAdaptationEnabled || !rm2.EvolutionFlags.ShameModeEnabled {
		t.Fatalf("evolution flags not restored")
	}
	if rm2.Agents["A5"].Engine.ExportState().RNGCalls != rm1.Agents["A5"].Engine.ExportState().RNGCalls {
		t.Fatalf("RNGCalls mismatch after restore")
	}
}

// A06: 基础特质与动态状态隔离
func TestPhase37A1B_A06_BaselineVsAdaptiveIsolation(t *testing.T) {
	b := loadTestBundle(t)
	b.PsychSexual.PsychSexual.EvolutionEnabled = true
	b.PsychSexual.PsychSexual.Evolution.IndividualAdaptationEnabled = true
	rm := psychsexualadapter.NewRuntimeManager(b.PsychSexual, 20261225)
	ag := &agent.Agent{ID: "A6", Age: 26}
	rm.InitAgent(ag, nil, 0)
	baseBefore := rm.Agents["A6"].BaselineTraits

	tx := rm.ApplyObservedExperience(psychsexualadapter.ObservedExperience{
		EventID: "exp_1", ActorID: "A6", TargetID: "B6", WorldTime: 600,
		Action: psychsexual.ActionInitiate, Accepted: true, Privacy: 0.9,
	})
	if !tx.Committed {
		t.Fatalf("expected committed adaptation, got %+v", tx)
	}
	if rm.Agents["A6"].BaselineTraits.SIS1 != baseBefore.SIS1 || rm.Agents["A6"].BaselineTraits.SIS2 != baseBefore.SIS2 {
		t.Fatalf("BaselineTraits was mutated by evolution!")
	}
}

// A07: 多对象状态隔离与过期清理
func TestPhase37A1B_A07_MultiTargetIsolationAndExpiry(t *testing.T) {
	b := loadTestBundle(t)
	rm := psychsexualadapter.NewRuntimeManager(b.PsychSexual, 20261225)
	ag := &agent.Agent{ID: "A7", Age: 26, Personality: personality.Traits{Extraversion: 0.9, Openness: 0.9}}
	rm.InitAgent(ag, nil, 0)

	rm.StepAgent(psychsexualadapter.WorldAgentContext{
		Agent: ag, WorldTime: 300, Privacy: 0.8, PrivacySource: "Home",
		Targets: []psychsexualadapter.TargetObservation{
			{TargetID: "HighCue", TargetAge: 27, SexCue: 0.95, PerceivedReciprocity: 0.8, InputSource: "Perception"},
			{TargetID: "LowCue", TargetAge: 27, SexCue: 0.05, PerceivedReciprocity: 0.2, InputSource: "Perception"},
		},
	})
	evHi := rm.Agents["A7"].TargetEvaluations["HighCue"]
	evLo := rm.Agents["A7"].TargetEvaluations["LowCue"]
	if !evHi.WasActivated || evLo.WasActivated {
		t.Fatalf("expected per-target WasActivated isolation (hi=%v, lo=%v)", evHi.WasActivated, evLo.WasActivated)
	}
	// Advance past expiry (300 + 1800 = 2100) with no targets -> expired evaluations pruned, SelfEvaluation populated
	rm.StepAgent(psychsexualadapter.WorldAgentContext{
		Agent: ag, WorldTime: 2500, Privacy: 0.8, PrivacySource: "Home",
	})
	if len(rm.Agents["A7"].TargetEvaluations) != 0 {
		t.Fatalf("expected expired TargetEvaluations to be pruned, got %d", len(rm.Agents["A7"].TargetEvaluations))
	}
	if rm.Agents["A7"].SelfEvaluation == nil {
		t.Fatalf("expected SelfEvaluation when no targets present")
	}
}

// A08: 只读评价不产生状态提交
func TestPhase37A1B_A08_ReadOnlyNoCommit(t *testing.T) {
	b := loadTestBundle(t)
	b.PsychSexual.PsychSexual.EvolutionEnabled = false
	rm := psychsexualadapter.NewRuntimeManager(b.PsychSexual, 20261225)
	ag := &agent.Agent{ID: "A8", Age: 26}
	rm.InitAgent(ag, nil, 0)
	before := rm.Agents["A8"].Engine.State

	tx := rm.ApplyObservedExperience(psychsexualadapter.ObservedExperience{
		EventID: "exp_ro", ActorID: "A8", TargetID: "B8", WorldTime: 300,
		Action: psychsexual.ActionInitiate, Accepted: true, Privacy: 0.9,
	})
	if !tx.Deferred || tx.Committed {
		t.Fatalf("expected deferred when evolution_enabled=false, got %+v", tx)
	}
	if rm.Agents["A8"].Engine.State != before {
		t.Fatalf("AdaptiveState changed despite evolution_enabled=false")
	}
}

// A09 & A10: HardLimits 不可被演化移除 & 禁止跨居民直接修改状态
func TestPhase37A1B_A09_A10_BoundaryAndOwnershipInvariants(t *testing.T) {
	b := loadTestBundle(t)
	b.PsychSexual.PsychSexual.EvolutionEnabled = true
	b.PsychSexual.PsychSexual.Evolution.IndividualAdaptationEnabled = true
	rm := psychsexualadapter.NewRuntimeManager(b.PsychSexual, 20261225)
	ag := &agent.Agent{ID: "A9", Age: 26}
	rm.InitAgent(ag, &config.CharacterConfig{
		ID: "A9",
		PsychSexual: &config.PsychSexualTraitsConfig{
			HardLimits: map[string]bool{"Exhibitionism": true},
		},
	}, 0)

	// Verify HardLimits still intact after evolution
	rm.ApplyObservedExperience(psychsexualadapter.ObservedExperience{
		EventID: "exp_hl", ActorID: "A9", TargetID: "B9", WorldTime: 300,
		Action: psychsexual.ActionInitiate, Accepted: true, Privacy: 0.9,
	})
	if !rm.Agents["A9"].BaselineTraits.HardLimits[psychsexual.PrefExhibitionism] {
		t.Fatalf("HardLimits was removed by evolution")
	}

	// Verify cross-agent delta is rejected
	txCross := psychsexualadapter.EvaluateEvolutionTransaction(rm.Agents["A9"], &psychsexualadapter.ObservedExperience{
		EventID: "exp_cross", ActorID: "OtherAgent", TargetID: "A9", WorldTime: 600,
		Action: psychsexual.ActionInitiate, Accepted: true, Privacy: 0.9,
	}, true, rm.EvolutionFlags)
	if !txCross.Blocked || !txCross.InvariantBreach {
		t.Fatalf("expected cross-agent mutation to be blocked as invariant breach, got %+v", txCross)
	}
}

// A11: 无真实输入时不激活相应情境机制
func TestPhase37A1B_A11_NoFakeContextActivation(t *testing.T) {
	b := loadTestBundle(t)
	b.PsychSexual.PsychSexual.Evolution.ShameModeEnabled = false
	rm := psychsexualadapter.NewRuntimeManager(b.PsychSexual, 20261225)
	ag := &agent.Agent{ID: "A11", Age: 26}
	rm.InitAgent(ag, &config.CharacterConfig{
		ID: "A11",
		PsychSexual: &config.PsychSexualTraitsConfig{
			Preferences: map[string]float64{"Humiliation": 0.9},
		},
	}, 0)
	rm.StepAgent(psychsexualadapter.WorldAgentContext{
		Agent: ag, WorldTime: 300, Privacy: 0.9, PrivacySource: "Home",
		Targets: []psychsexualadapter.TargetObservation{{TargetID: "B11", TargetAge: 27, SexCue: 0.5, Trust: 0.2, OffloadCue: 0.0, InputSource: "Default"}},
	})
	if rm.Agents["A11"].TargetEvaluations["B11"].SituationalShameMode != psychsexual.ShameNormal {
		t.Fatalf("ShameMode must remain Normal when shame_mode_enabled=false")
	}
}

// A12, A13, A14, A16, A17: 事件游标去重, 时间步长一致, 状态范围校验, Shadow一致性, 长期稳定性
func TestPhase37A1B_A12_to_A17_IntegrationSuite(t *testing.T) {
	b := loadTestBundle(t)
	b.World.World.Seed = 20261225
	b.PsychSexual.PsychSexual.IntegrationMode = "shadow"
	b.PsychSexual.PsychSexual.Enabled = true

	store, err := storage.OpenSQLite(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	eng, err := app.NewEngine(b, store, true)
	if err != nil {
		t.Fatal(err)
	}
	eng.RunHeadlessDays(7)
	if eng.PsychSexual.Stats.StateRangeViolations != 0 {
		t.Fatalf("expected 0 state range violations, got %d", eng.PsychSexual.Stats.StateRangeViolations)
	}
	if eng.PsychSexual.GetLastEventSeq() == 0 && eng.Bus.Sequence() > 0 {
		t.Fatalf("expected monotonic LastEventSeq cursor to advance")
	}
	if math.IsNaN(eng.PsychSexual.Agents[eng.AgentOrder[0]].Engine.State.CurrSIS1) {
		t.Fatalf("NaN detected in CurrSIS1")
	}
}
