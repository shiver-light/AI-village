package mobile

import (
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"between-mountains/engine/internal/agent"
	"between-mountains/engine/internal/agentlib"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/storage"
)

func TestM25A_AgentLibraryPersistenceAcrossRestart(t *testing.T) {
	dir := t.TempDir()
	cfgRoot := filepath.Join("..", "..", "configs")

	mgr1, err := NewMicrocosmManager(cfgRoot, dir)
	if err != nil {
		t.Fatalf("NewMicrocosmManager 1: %v", err)
	}

	ses := 0.88
	sis1 := 0.22
	alpha := 0.15
	profile := agentlib.AgentProfile{
		CharacterConfig: config.CharacterConfig{
			ID:         "custom_sylvia",
			Name:       "林栖",
			Gender:     "Female",
			Age:        27,
			Occupation: "建筑师",
			Schedule: config.CharacterSchedule{
				WakeHour: 6, SleepHour: 22, WorkStart: 9, WorkEnd: 18,
			},
			Personality: config.CharacterPersonality{
				Openness: 0.82, Conscientiousness: 0.74, Extraversion: 0.45,
				Agreeableness: 0.68, Neuroticism: 0.31, Empathy: 0.79,
				Jealousy: 0.24, Honesty: 0.86, Ambition: 0.71,
				SelfEsteem: 0.77, Curiosity: 0.84, Independence: 0.81,
			},
			Likes:    []string{"手冲咖啡", "山间散步"},
			Dislikes: []string{"喧闹"},
			Appearance: config.CharacterAppearance{
				ClothingColor: "#4A6B5D", HairColor: "#1F1D1B", HairStyle: "long_wavy", Height: 1.68, WalkSpeed: 1.92,
			},
			PsychSexual: &config.PsychSexualTraitsConfig{
				Preset:   "Custom",
				SES:      &ses,
				SIS1:     &sis1,
				AlphaGap: &alpha,
			},
		},
		Bio:   "喜欢在山间写生的独立建筑师",
		Goals: []string{"完成木屋设计"},
	}

	rawIn, err := json.Marshal(profile)
	if err != nil {
		t.Fatalf("marshal profile: %v", err)
	}
	// Verify snake_case JSON tags are emitted properly
	if !strings.Contains(string(rawIn), `"self_esteem":0.77`) || !strings.Contains(string(rawIn), `"wake_hour":6`) {
		t.Fatalf("expected snake_case JSON fields, got: %s", string(rawIn))
	}

	savedJSON, err := mgr1.SaveAgentProfileJSON(string(rawIn))
	if err != nil {
		t.Fatalf("SaveAgentProfileJSON: %v", err)
	}
	var saved agentlib.AgentProfile
	if err := json.Unmarshal([]byte(savedJSON), &saved); err != nil {
		t.Fatalf("unmarshal saved: %v", err)
	}
	if saved.ProfileVersion != 1 {
		t.Fatalf("expected ProfileVersion=1, got %d", saved.ProfileVersion)
	}
	_ = mgr1.CloseAll()

	// Restart MicrocosmManager on same dataRoot
	mgr2, err := NewMicrocosmManager(cfgRoot, dir)
	if err != nil {
		t.Fatalf("NewMicrocosmManager 2: %v", err)
	}
	defer mgr2.CloseAll()

	listJSON, err := mgr2.ListAgentLibraryJSON("林栖")
	if err != nil {
		t.Fatalf("ListAgentLibraryJSON: %v", err)
	}
	var list []agentlib.AgentProfile
	if err := json.Unmarshal([]byte(listJSON), &list); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 matching profile after restart, got %d", len(list))
	}
	got := list[0]
	if got.Personality.SelfEsteem != 0.77 || got.Schedule.WakeHour != 6 || got.Appearance.ClothingColor != "#4A6B5D" {
		t.Fatalf("profile fields lost after restart: %+v", got)
	}
	if got.PsychSexual == nil || got.PsychSexual.SES == nil || *got.PsychSexual.SES != 0.88 {
		t.Fatalf("psychsexual traits lost after restart: %+v", got.PsychSexual)
	}
	if got.Bio != "喜欢在山间写生的独立建筑师" {
		t.Fatalf("bio lost after restart: %q", got.Bio)
	}
}

func TestM25A_MixedWorldCreation2CustomPlus10RandomAndIsolation(t *testing.T) {
	dir := t.TempDir()
	cfgRoot := filepath.Join("..", "..", "configs")
	mgr, err := NewMicrocosmManager(cfgRoot, dir)
	if err != nil {
		t.Fatalf("NewMicrocosmManager: %v", err)
	}
	defer mgr.CloseAll()

	sesA, sesB := 0.91, 0.37
	pA := agentlib.AgentProfile{
		CharacterConfig: config.CharacterConfig{
			ID: "custom_a", Name: "沈知微", Gender: "Female", Age: 26, Occupation: "心理咨询师",
			Schedule:   config.CharacterSchedule{WakeHour: 7, SleepHour: 23, WorkStart: 9, WorkEnd: 17},
			Personality: config.CharacterPersonality{Openness: 0.88, Conscientiousness: 0.72, Extraversion: 0.54, Agreeableness: 0.76, Neuroticism: 0.28, Empathy: 0.90, Jealousy: 0.20, Honesty: 0.85, Ambition: 0.60, SelfEsteem: 0.80, Curiosity: 0.82, Independence: 0.75},
			Appearance: config.CharacterAppearance{ClothingColor: "#6B8E7A", HairColor: "#222222", HairStyle: "bob", Height: 1.65, WalkSpeed: 1.85},
			PsychSexual: &config.PsychSexualTraitsConfig{Preset: "Custom", SES: &sesA},
		},
	}
	pB := agentlib.AgentProfile{
		CharacterConfig: config.CharacterConfig{
			ID: "custom_b", Name: "顾言", Gender: "Male", Age: 30, Occupation: "摄影师",
			Schedule:   config.CharacterSchedule{WakeHour: 8, SleepHour: 23, WorkStart: 10, WorkEnd: 18},
			Personality: config.CharacterPersonality{Openness: 0.75, Conscientiousness: 0.58, Extraversion: 0.66, Agreeableness: 0.62, Neuroticism: 0.44, Empathy: 0.64, Jealousy: 0.35, Honesty: 0.70, Ambition: 0.68, SelfEsteem: 0.65, Curiosity: 0.79, Independence: 0.72},
			Appearance: config.CharacterAppearance{ClothingColor: "#4A5A70", HairColor: "#1E1E1E", HairStyle: "short", Height: 1.79, WalkSpeed: 1.90},
			PsychSexual: &config.PsychSexualTraitsConfig{Preset: "Custom", SES: &sesB},
		},
	}
	for _, p := range []agentlib.AgentProfile{pA, pB} {
		b, _ := json.Marshal(p)
		if _, err := mgr.SaveAgentProfileJSON(string(b)); err != nil {
			t.Fatalf("SaveAgentProfileJSON(%s): %v", p.ID, err)
		}
	}

	req := CreateWorldRequest{
		TemplateID:         "village",
		WorldID:            "w_mixed_12",
		WorldName:          "Mixed 12",
		Population:         12,
		Seed:               20261224,
		GenerationMode:     "hybrid",
		SelectedProfileIDs: []string{"custom_a", "custom_b"},
	}
	reqBytes, _ := json.Marshal(req)
	if _, err := mgr.CreateWorldJSON(string(reqBytes)); err != nil {
		t.Fatalf("CreateWorldJSON: %v", err)
	}

	sess, err := mgr.wm.OpenWorld("w_mixed_12")
	if err != nil {
		t.Fatalf("OpenWorld: %v", err)
	}
	state := sess.GetWorldState()
	if len(state.Agents) != 12 {
		t.Fatalf("expected 12 agents in mixed world, got %d", len(state.Agents))
	}
	var foundA, foundB *agent.Agent
	for i := range state.Agents {
		if state.Agents[i].ID == "custom_a" {
			foundA = state.Agents[i]
		}
		if state.Agents[i].ID == "custom_b" {
			foundB = state.Agents[i]
		}
	}
	if foundA == nil || foundB == nil {
		t.Fatalf("custom agents missing from world")
	}
	if foundA.Name != "沈知微" || foundA.Personality.Empathy < 0.85 {
		t.Fatalf("custom_a traits overwritten: %+v", foundA.Personality)
	}
	if foundA.SourceProfileID != "custom_a" || foundA.ProfileVersion != 1 {
		t.Fatalf("expected provenance custom_a v1, got %q v%d", foundA.SourceProfileID, foundA.ProfileVersion)
	}

	// Create a second world with custom_a, then edit & delete custom_a in AgentLibrary
	req2 := CreateWorldRequest{
		TemplateID:         "coliving",
		WorldID:            "w_isolated_2",
		WorldName:          "Isolated 2",
		Population:         2,
		Seed:               20261225,
		GenerationMode:     "hybrid",
		SelectedProfileIDs: []string{"custom_a"},
	}
	req2Bytes, _ := json.Marshal(req2)
	if _, err := mgr.CreateWorldJSON(string(req2Bytes)); err != nil {
		t.Fatalf("CreateWorldJSON 2: %v", err)
	}

	// Modify and delete custom_a from AgentLibrary
	pA.Name = "被修改后的名字"
	pA.Personality.Empathy = 0.11
	modBytes, _ := json.Marshal(pA)
	if _, err := mgr.SaveAgentProfileJSON(string(modBytes)); err != nil {
		t.Fatalf("Save modified profile: %v", err)
	}
	if err := mgr.DeleteAgentProfile("custom_a"); err != nil {
		t.Fatalf("DeleteAgentProfile: %v", err)
	}

	// Both worlds must retain original custom_a name & traits
	for _, wid := range []string{"w_mixed_12", "w_isolated_2"} {
		s, err := mgr.wm.OpenWorld(wid)
		if err != nil {
			t.Fatalf("OpenWorld %s: %v", wid, err)
		}
		st := s.GetWorldState()
		var ag *agent.Agent
		for i := range st.Agents {
			if st.Agents[i].ID == "custom_a" {
				ag = st.Agents[i]
			}
		}
		if ag == nil || ag.Name != "沈知微" || ag.Personality.Empathy < 0.85 {
			t.Fatalf("world %s mutated after library edit/delete: %+v", wid, ag)
		}
	}
}

func TestM25A_DynamicAddRemoveCapacityAnd30DaySim(t *testing.T) {
	dir := t.TempDir()
	cfgRoot := filepath.Join("..", "..", "configs")
	mgr, err := NewMicrocosmManager(cfgRoot, dir)
	if err != nil {
		t.Fatalf("NewMicrocosmManager: %v", err)
	}
	defer mgr.CloseAll()

	// Create 4-person village world (village map has 12 houses, so 8 free slots)
	req := CreateWorldRequest{
		TemplateID:     "village",
		WorldID:        "w_dyn",
		WorldName:      "Dynamic Village",
		Population:     4,
		Seed:           20261224,
		GenerationMode: "random",
	}
	reqBytes, _ := json.Marshal(req)
	if _, err := mgr.CreateWorldJSON(string(reqBytes)); err != nil {
		t.Fatalf("CreateWorldJSON: %v", err)
	}

	// Save a library profile and add it dynamically to w_dyn
	prof := agentlib.AgentProfile{
		CharacterConfig: config.CharacterConfig{
			ID: "newcomer_1", Name: "陆星河", Gender: "Male", Age: 25, Occupation: "木匠",
			Schedule:   config.CharacterSchedule{WakeHour: 7, SleepHour: 23, WorkStart: 9, WorkEnd: 17},
			Personality: config.CharacterPersonality{Openness: 0.7, Conscientiousness: 0.7, Extraversion: 0.6, Agreeableness: 0.7, Neuroticism: 0.3, Empathy: 0.7, Jealousy: 0.25, Honesty: 0.75, Ambition: 0.6, SelfEsteem: 0.7, Curiosity: 0.75, Independence: 0.65},
			Appearance: config.CharacterAppearance{ClothingColor: "#5C6B73", HairColor: "#222222", HairStyle: "short", Height: 1.78, WalkSpeed: 1.85},
		},
	}
	pb, _ := json.Marshal(prof)
	if _, err := mgr.SaveAgentProfileJSON(string(pb)); err != nil {
		t.Fatalf("SaveAgentProfileJSON: %v", err)
	}
	if _, err := mgr.AddAgentToWorldJSON("w_dyn", `{"profile_id":"newcomer_1"}`); err != nil {
		t.Fatalf("AddAgentToWorldJSON: %v", err)
	}
	// Also generate and add a random resident
	if _, err := mgr.GenerateAndAddAgentToWorldJSON("w_dyn", `{"seed":999}`); err != nil {
		t.Fatalf("GenerateAndAddAgentToWorldJSON: %v", err)
	}

	sess, err := mgr.wm.OpenWorld("w_dyn")
	if err != nil {
		t.Fatalf("OpenWorld: %v", err)
	}
	st := sess.GetWorldState()
	if len(st.Agents) != 6 {
		t.Fatalf("expected 6 agents after 2 additions, got %d", len(st.Agents))
	}
	// Verify newcomer_1 starts as Unknown stranger to existing agents
	rels := sess.GetRelationships()
	checkedNewcomerRel := false
	for _, r := range rels {
		if r.SourceID == "newcomer_1" {
			checkedNewcomerRel = true
			if len(r.Labels) == 0 || r.Labels[0] != "Unknown" {
				t.Fatalf("expected newcomer_1 to start as Unknown stranger, got %+v", r.Labels)
			}
		}
	}
	if !checkedNewcomerRel {
		t.Fatalf("expected directed relationships for newcomer_1")
	}

	// Simulate 30 days (2,592,000 sim seconds at 1800s/step = 1440 steps)
	if err := sess.AdvanceBy(context.Background(), 30*86400, 1800); err != nil {
		t.Fatalf("AdvanceBy 30 days: %v", err)
	}
	if err := sess.SaveCheckpoint(storage.SnapshotManual); err != nil {
		t.Fatalf("SaveCheckpoint: %v", err)
	}

	// Save checkpoint, close world, reopen, and verify newcomer_1 persists
	if err := mgr.wm.CloseWorld("w_dyn"); err != nil {
		t.Fatalf("CloseWorld: %v", err)
	}
	sess2, err := mgr.wm.OpenWorld("w_dyn")
	if err != nil {
		t.Fatalf("reopen w_dyn: %v", err)
	}
	st2 := sess2.GetWorldState()
	if len(st2.Agents) != 6 {
		t.Fatalf("expected 6 agents after reopen, got %d", len(st2.Agents))
	}

	// Remove newcomer_1 from w_dyn; verify removed from world AND preserved in AgentLibrary
	if _, err := mgr.RemoveAgentFromWorld("w_dyn", "newcomer_1"); err != nil {
		t.Fatalf("RemoveAgentFromWorld: %v", err)
	}
	st3 := sess2.GetWorldState()
	if len(st3.Agents) != 5 {
		t.Fatalf("expected 5 agents after removal, got %d", len(st3.Agents))
	}
	libJSON, err := mgr.ListAgentLibraryJSON("陆星河")
	if err != nil || !strings.Contains(libJSON, "newcomer_1") {
		t.Fatalf("removing agent from world must NOT delete AgentLibrary profile, got: %s (err=%v)", libJSON, err)
	}

	// Also verify residential capacity enforcement when targeting a full home (house_01 capacity = 3)
	for i := 1; i <= 3; i++ {
		p := prof
		p.ID = "h1_occ_" + string(rune('0'+i))
		p.Home = "house_01"
		pb, _ := json.Marshal(struct {
			Profile agentlib.AgentProfile `json:"profile"`
		}{Profile: p})
		_, _ = mgr.AddAgentToWorldJSON("w_dyn", string(pb))
	}
	pOver := prof
	pOver.ID = "h1_over"
	pOver.Home = "house_01"
	pbOver, _ := json.Marshal(struct {
		Profile agentlib.AgentProfile `json:"profile"`
	}{Profile: pOver})
	if _, err := mgr.AddAgentToWorldJSON("w_dyn", string(pbOver)); err == nil || !strings.Contains(err.Error(), "capacity") {
		t.Fatalf("expected residential capacity error when house_01 is full, got: %v", err)
	}
}
