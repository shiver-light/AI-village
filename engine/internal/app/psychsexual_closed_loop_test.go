package app

import (
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/interaction"
)

func runControlledMode(t *testing.T, enabled, shadow bool, days int) (*Engine, map[interaction.InteractionType]int) {
	t.Helper()
	root := filepath.Join("..", "..", "..")
	cfg, err := config.LoadAll(root)
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	rawChars, err := os.ReadFile(filepath.Join(root, "configs", "characters_evo_12.yaml"))
	if err != nil {
		t.Fatalf("ReadFile characters_evo_12.yaml failed: %v", err)
	}
	var cf config.CharactersFile
	if err := yaml.Unmarshal(rawChars, &cf); err != nil {
		t.Fatalf("Unmarshal characters_evo_12.yaml failed: %v", err)
	}
	cfg.Characters = cf.Characters
	cfg.World.World.Population = len(cf.Characters)
	cfg.World.World.Seed = 20261224
	cfg.PsychSexual.PsychSexual.Enabled = enabled
	cfg.PsychSexual.PsychSexual.ShadowMode = shadow
	if enabled && !shadow {
		cfg.PsychSexual.PsychSexual.IntegrationMode = "active"
	} else {
		cfg.PsychSexual.PsychSexual.IntegrationMode = "shadow"
	}

	eng, err := NewEngine(cfg, nil, true)
	if err != nil {
		t.Fatalf("NewEngine failed: %v", err)
	}
	_ = eng.InitRunLogger(t.TempDir(), "test", "configs/characters_evo_12.yaml")
	defer eng.CloseRunLogger()

	eng.RunHeadlessDays(days)

	counts := make(map[interaction.InteractionType]int)
	for _, in := range eng.IntMgr.RecentHistory(500) {
		counts[in.Type]++
	}
	for _, in := range eng.IntMgr.ActiveList() {
		counts[in.Type]++
	}
	return eng, counts
}

func TestPsychsexualOffShadowActiveComparison(t *testing.T) {
	engOff, countsOff := runControlledMode(t, false, false, 2)
	engShadow, countsShadow := runControlledMode(t, true, true, 2)
	engActive, countsActive := runControlledMode(t, true, false, 2)

	if engOff.PsychSexual != nil && engOff.PsychSexual.Enabled {
		t.Fatalf("expected OFF mode PsychSexual.Enabled=false")
	}

	// 1. OFF vs Shadow must produce identical world interactions
	if len(countsOff) != len(countsShadow) {
		t.Fatalf("OFF vs Shadow interaction type sets differ: off=%v shadow=%v", countsOff, countsShadow)
	}
	for k, v := range countsOff {
		if countsShadow[k] != v {
			t.Fatalf("OFF vs Shadow mismatch for %s: off=%d shadow=%d", k, v, countsShadow[k])
		}
	}
	if engShadow.PsychSexual.Stats.StateUpdateCount == 0 {
		t.Fatalf("expected Shadow mode to update internal psychsexual states, got StateUpdateCount=0")
	}
	if engShadow.PsychSexual.Stats.CompetitionCount != 0 {
		t.Fatalf("expected Shadow mode CompetitionCount=0, got %d", engShadow.PsychSexual.Stats.CompetitionCount)
	}

	// 2. Active mode must enter unified motivation competition & produce real behavioral differences
	st := engActive.PsychSexual.Stats
	if st.CompetitionCount == 0 {
		t.Fatalf("expected Active mode CompetitionCount > 0")
	}
	if st.StateRangeViolations != 0 {
		t.Fatalf("expected StateRangeViolations=0, got %d", st.StateRangeViolations)
	}

	psychCountActive := countsActive[interaction.TypePsychProbe] + countsActive[interaction.TypePsychIntimacy]
	t.Logf("OFF counts=%v", countsOff)
	t.Logf("SHADOW counts=%v (StateUpdates=%d)", countsShadow, engShadow.PsychSexual.Stats.StateUpdateCount)
	t.Logf("ACTIVE counts=%v (Comp=%d Wins=%d PsychInts=%d Fantasies=%d Withdraws=%d Feedback=%d)",
		countsActive, st.CompetitionCount, st.CompetitionWins, psychCountActive,
		st.ExecutedFantasyCount, st.ExecutedWithdrawCount, st.FeedbackAppliedCount)

	// Verify behavior actually changed between Shadow and Active
	differs := psychCountActive > 0 || st.CounterfactualActionChg > 0 || st.CounterfactualTargetChg > 0 ||
		st.ExecutedFantasyCount > 0 || st.ExecutedWithdrawCount > 0
	if !differs {
		t.Fatalf("expected Active mode to change world or internal behavior vs Shadow, but saw no difference")
	}

	// 3. Normal greetings/smalltalk in Shadow must NOT trigger PsychSexual execution feedback
	if engShadow.PsychSexual.Stats.FeedbackAppliedCount != 0 {
		t.Fatalf("expected Shadow FeedbackAppliedCount=0 on normal social interactions, got %d", engShadow.PsychSexual.Stats.FeedbackAppliedCount)
	}

	// 4. Verify Manager <-> VillageAdapter state consistency for an active adult
	if rtState, ok := engActive.PsychSexual.GetAgentStateCopy("npc_01"); ok {
		engActive.syncRuntimeToVillagePsychLocked("npc_01")
		if vpState, ok2 := engActive.VillagePsych.GetAgentState("npc_01"); ok2 {
			if rtState.CurrSIS1 != vpState.CurrSIS1 || rtState.Stage != vpState.Stage {
				t.Fatalf("Manager and VillageAdapter state mismatch: rt=%+v vp=%+v", rtState, vpState)
			}
		}
	}
}
