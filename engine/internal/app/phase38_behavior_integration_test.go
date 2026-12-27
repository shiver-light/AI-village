package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/psychsexualadapter"
	"psychsexual"
)

func loadTest12World(t *testing.T, enabled, shadow bool) *Engine {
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
	return eng
}

func TestPhase38_AttractionProfileBehaviorDifferentiation(t *testing.T) {
	eng := loadTest12World(t, true, false)
	now := eng.Clock.WorldSeconds + 36000 // daytime

	// Inject arousal/evaluation for 3 distinct profiles:
	// - npc_10 (PureFantasyHighInhibition: high SIS1=0.85, high AlphaGap=0.95)
	// - npc_08 (HighArousalTransfer: high SES=0.85, low SIS1=0.25, PrefExhibitionism=0.85)
	// - npc_09 (Voyeurism=0.85, Fetish=0.80, AlphaGap=0.80)
	for _, id := range []string{"npc_10", "npc_08", "npc_09"} {
		ag := eng.Agents[id]
		eng.PsychSexual.StepAgent(psychsexualadapter.WorldAgentContext{
			Agent:     ag,
			WorldTime: now,
			Privacy:   0.85,
			Targets: []psychsexualadapter.TargetObservation{
				{TargetID: "npc_02", TargetAge: 28, SexCue: 0.90, PerceivedReciprocity: 0.80, Trust: 0.80, SourceEventID: "ev_" + id},
			},
		})
	}

	lookup := func(tid string) psychsexualadapter.TargetWorldView {
		return psychsexualadapter.TargetWorldView{LocID: "tea_house", DistTiles: 4, Age: 28, BoundaryOK: true}
	}

	cands10 := eng.PsychSexual.MapBehaviorCandidates("npc_10", now, false, nil, lookup)
	cands08 := eng.PsychSexual.MapBehaviorCandidates("npc_08", now, false, nil, lookup)
	cands09 := eng.PsychSexual.MapBehaviorCandidates("npc_09", now, false, nil, lookup)

	hasAction := func(list []psychsexualadapter.MappedBehaviorCandidate, at behavior.ActionType) (bool, psychsexualadapter.MappedBehaviorCandidate) {
		for _, c := range list {
			if c.ActionType == at {
				return true, c
			}
		}
		return false, psychsexualadapter.MappedBehaviorCandidate{}
	}

	// npc_10 (high inhibition + high AlphaGap) should emit PrivateMoment and NOT IntimateInvite
	if ok, _ := hasAction(cands10, behavior.ActionPsychPrivateMoment); !ok {
		t.Fatalf("expected npc_10 (high inhibition/AlphaGap) to emit ActionPsychPrivateMoment, got %+v", cands10)
	}
	if ok, _ := hasAction(cands10, behavior.ActionPsychIntimateInvite); ok {
		t.Fatalf("expected npc_10 (high inhibition) NOT to emit ActionPsychIntimateInvite")
	}

	// npc_08 (disinhibited + exhibitionism) should emit IntimateInvite and VoyeurObserve (exhibition_display)
	if ok, c := hasAction(cands08, behavior.ActionPsychIntimateInvite); !ok || c.Score <= 0 {
		t.Fatalf("expected npc_08 (disinhibited) to emit ActionPsychIntimateInvite, got %+v", cands08)
	}
	if ok, c := hasAction(cands08, behavior.ActionPsychVoyeurObserve); !ok || c.SubType != "exhibition_display" {
		t.Fatalf("expected npc_08 to emit exhibition_display VoyeurObserve, got %+v", cands08)
	}

	// npc_09 (voyeurism=0.85) should emit voyeur_observe
	if ok, c := hasAction(cands09, behavior.ActionPsychVoyeurObserve); !ok || c.SubType != "voyeur_observe" {
		t.Fatalf("expected npc_09 to emit voyeur_observe, got %+v", cands09)
	}
}

func TestPhase38_UnifiedUtilityAICompetitionAndConstraints(t *testing.T) {
	eng := loadTest12World(t, true, false)
	now := eng.Clock.WorldSeconds + 36000
	ag := eng.Agents["npc_08"]
	tgt := eng.Agents["npc_02"]

	// Satisfy basic needs first so Psychosexual can compete in Utility AI
	ag.Needs.Hunger = 0.90
	ag.Needs.Energy = 0.90
	ag.Needs.Social = 0.80
	eng.PsychSexual.StepAgent(psychsexualadapter.WorldAgentContext{
		Agent:     ag,
		WorldTime: now,
		Privacy:   0.90,
		Targets: []psychsexualadapter.TargetObservation{
			{TargetID: tgt.ID, TargetAge: tgt.Age, SexCue: 0.95, PerceivedReciprocity: 0.85, Trust: 0.85, SourceEventID: "stim_1"},
		},
	})

	eng.decideNextActionLocked(ag, now, nil)
	bds := eng.LastBreakdowns[ag.ID]
	sawPsych := false
	sawNonPsych := false
	for _, bd := range bds {
		if behavior.IsPsychsexualAction(bd.ActionType) {
			sawPsych = true
		} else {
			sawNonPsych = true
		}
	}
	if !sawPsych || !sawNonPsych {
		t.Fatalf("expected unified Utility AI breakdown to contain both psychsexual and normal actions, got %+v", bds)
	}

	// Urgent hunger must beat psychsexual candidates
	ag.Needs.Hunger = 0.05
	ag.CurrentAction = nil
	eng.decideNextActionLocked(ag, now+60, nil)
	if ag.CurrentAction == nil || ag.CurrentAction.Type != behavior.ActionEat {
		t.Fatalf("expected urgent hunger to choose ActionEat over psychsexual, got %+v", ag.CurrentAction)
	}

	// Minor target must be blocked by age gate
	tgt.Age = 16
	ag.Needs.Hunger = 0.90
	candsMinor := eng.PsychSexual.MapBehaviorCandidates(ag.ID, now+120, false, nil, func(tid string) psychsexualadapter.TargetWorldView {
		return psychsexualadapter.TargetWorldView{LocID: "tea_house", DistTiles: 2, Age: eng.Agents[tid].Age, BoundaryOK: true}
	})
	for _, c := range candsMinor {
		if c.TargetAgentID == tgt.ID {
			t.Fatalf("expected minor target (age=16) to be excluded by age gate, got %+v", c)
		}
	}
	_ = psychsexual.ActionIgnore
}

func TestPhase38_OffShadowActiveClosedLoop(t *testing.T) {
	engOff := loadTest12World(t, false, false)
	engShadow := loadTest12World(t, true, true)
	engActive := loadTest12World(t, true, false)

	logDir := t.TempDir()
	_ = engActive.InitRunLogger(logDir, "phase38", "configs/characters_evo_12.yaml")
	defer engActive.CloseRunLogger()

	engOff.RunHeadlessDays(2)
	engShadow.RunHeadlessDays(2)
	engActive.RunHeadlessDays(2)

	// OFF vs Shadow must have identical action counts
	for _, id := range engOff.AgentOrder {
		if engOff.Agents[id].Stats.ActionCount != engShadow.Agents[id].Stats.ActionCount {
			t.Fatalf("OFF vs Shadow ActionCount mismatch for %s: off=%d shadow=%d",
				id, engOff.Agents[id].Stats.ActionCount, engShadow.Agents[id].Stats.ActionCount)
		}
	}

	// Active must execute Psychsexual actions through Utility AI and log full chain
	psychActions := 0
	for _, id := range engActive.AgentOrder {
		for _, h := range engActive.Agents[id].History {
			if behavior.IsPsychsexualAction(h.Action) {
				psychActions++
			}
		}
	}
	psychInts := 0
	for _, in := range engActive.IntMgr.RecentHistory(500) {
		if in.Type == interaction.TypePsychProbe || in.Type == interaction.TypePsychIntimacy {
			psychInts++
		}
	}

	st := engActive.PsychSexual.Stats
	t.Logf("Active UtilityAI PsychActions=%d PsychInteractions=%d Comp=%d Wins=%d Feedback=%d",
		psychActions, psychInts, st.CompetitionCount, st.CompetitionWins, st.FeedbackAppliedCount)

	if st.CompetitionCount == 0 || (psychActions == 0 && psychInts == 0) {
		t.Fatalf("expected Active mode to produce Utility AI psychsexual competition and actions")
	}
	if st.StateRangeViolations != 0 {
		t.Fatalf("expected StateRangeViolations=0, got %d", st.StateRangeViolations)
	}

	// Verify RunLogger wrote psych.jsonl & events.jsonl
	psychLogBytes, err := os.ReadFile(filepath.Join(engActive.RunMeta.LogDir, "psych.jsonl"))
	if err != nil || !strings.Contains(string(psychLogBytes), `"utility_ai"`) {
		t.Fatalf("expected psych.jsonl to contain utility_ai competition records, err=%v", err)
	}
	evLogBytes, err := os.ReadFile(filepath.Join(engActive.RunMeta.LogDir, "events.jsonl"))
	if err != nil || !strings.Contains(string(evLogBytes), `"PsychSexualEvent"`) {
		t.Fatalf("expected events.jsonl to contain PsychSexualEvent records, err=%v", err)
	}
}
