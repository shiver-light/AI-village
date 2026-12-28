package template

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/runtime"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	return filepath.Clean(filepath.Join("..", "..", ".."))
}

func TestTemplate_BuiltInsValidationExportImportAndIsolation(t *testing.T) {
	cfgRoot := repoRoot(t)
	tm, err := NewTemplateManager(t.TempDir())
	if err != nil {
		t.Fatalf("NewTemplateManager: %v", err)
	}

	list := tm.ListTemplates()
	if len(list) != 4 {
		t.Fatalf("expected 4 built-in templates, got %d", len(list))
	}
	for _, tmpl := range list {
		if err := tm.ValidateTemplate(tmpl); err != nil {
			t.Fatalf("built-in template %q invalid: %v", tmpl.Metadata.ID, err)
		}
		if !tmpl.Metadata.BuiltIn {
			t.Fatalf("expected built_in=true for %q", tmpl.Metadata.ID)
		}
		// Built-in templates must be read-only
		if err := tm.UpdateTemplate(tmpl); err == nil {
			t.Fatalf("expected UpdateTemplate on built-in %q to fail", tmpl.Metadata.ID)
		}
		if err := tm.DeleteTemplate(tmpl.Metadata.ID); err == nil {
			t.Fatalf("expected DeleteTemplate on built-in %q to fail", tmpl.Metadata.ID)
		}
	}

	// Reject underage & capacity overflow
	bad := list[0]
	bad.Metadata.ID = "bad_underage"
	bad.Population.MinAge = 16
	if err := tm.CreateTemplate(bad); err == nil {
		t.Fatal("expected underage template to be rejected")
	}
	badCap := list[0]
	badCap.Metadata.ID = "bad_cap"
	badCap.Population.Count = 12
	badCap.Environment.Locations = []LocationSpec{{ID: "tiny", Name: "Tiny", Type: "residential", Capacity: 4, Privacy: 0.5, Accessible: true}}
	if err := tm.CreateTemplate(badCap); err == nil {
		t.Fatal("expected capacity overflow template to be rejected")
	}

	// Clone, export YAML/JSON, import, and verify template edits do not affect existing world
	cloned, err := tm.CloneTemplate("coliving", "coliving_custom", "Custom Co-living")
	if err != nil {
		t.Fatalf("CloneTemplate: %v", err)
	}
	yamlBytes, err := tm.ExportTemplate("coliving_custom", "yaml")
	if err != nil {
		t.Fatalf("ExportTemplate YAML: %v", err)
	}
	jsonBytes, err := tm.ExportTemplate("coliving_custom", "json")
	if err != nil {
		t.Fatalf("ExportTemplate JSON: %v", err)
	}
	if _, err := ImportTemplateJSON(jsonBytes); err != nil {
		t.Fatalf("ImportTemplateJSON: %v", err)
	}
	if err := tm.DeleteTemplate("coliving_custom"); err != nil {
		t.Fatalf("DeleteTemplate: %v", err)
	}
	if _, err := tm.ImportTemplate(yamlBytes, "yaml"); err != nil {
		t.Fatalf("ImportTemplate YAML: %v", err)
	}

	wm, err := runtime.NewWorldManager(t.TempDir())
	if err != nil {
		t.Fatalf("NewWorldManager: %v", err)
	}
	defer func() { _ = wm.CloseAll() }()

	sess, err := tm.InstantiateWorld(wm, InstantiateWorldRequest{
		TemplateID: "coliving_custom", WorldID: "w_coliving", ConfigRoot: cfgRoot, Seed: 20261224,
	})
	if err != nil {
		t.Fatalf("InstantiateWorld: %v", err)
	}
	popBefore := sess.GetWorldState().Population

	// Update template population count; existing world must remain unaffected
	cloned.Population.Count = 4
	if err := tm.UpdateTemplate(cloned); err != nil {
		t.Fatalf("UpdateTemplate: %v", err)
	}
	if sess.GetWorldState().Population != popBefore {
		t.Fatalf("existing world population changed after template update")
	}
}

func TestTemplate_PopulationGeneratorHybridAndCustomSizes(t *testing.T) {
	cfgRoot := repoRoot(t)
	base, err := config.LoadAll(cfgRoot)
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	tm, _ := NewTemplateManager("")
	tmpl, _ := tm.GetTemplate("village")
	tmpl.Population.Count = 16
	tmpl.Population.GenerationMode = "hybrid"
	tmpl.Population.PartialAgents = []config.CharacterConfig{
		{ID: "custom_1", Name: "自定义一号", Age: 29, Occupation: "研究员",
			Schedule: config.CharacterSchedule{WakeHour: 7, SleepHour: 23, WorkStart: 9, WorkEnd: 17}},
	}

	pop1, err := GenerateTemplatePopulation(base, tmpl, 12345)
	if err != nil {
		t.Fatalf("GenerateTemplatePopulation(16): %v", err)
	}
	pop2, err := GenerateTemplatePopulation(base, tmpl, 12345)
	if err != nil {
		t.Fatalf("GenerateTemplatePopulation(16) #2: %v", err)
	}
	if len(pop1) != 16 {
		t.Fatalf("expected 16 agents, got %d", len(pop1))
	}
	for i := range pop1 {
		if pop1[i].ID != pop2[i].ID || pop1[i].Age != pop2[i].Age || pop1[i].Personality.Openness != pop2[i].Personality.Openness {
			t.Fatalf("population generation not deterministic at index %d", i)
		}
		if pop1[i].Age < 18 {
			t.Fatalf("underage agent generated: %+v", pop1[i])
		}
	}
}

func TestTemplate_SimulateAllFourBuiltIns7And30Days(t *testing.T) {
	cfgRoot := repoRoot(t)
	tm, err := NewTemplateManager("")
	if err != nil {
		t.Fatalf("NewTemplateManager: %v", err)
	}
	wm, err := runtime.NewWorldManager(t.TempDir())
	if err != nil {
		t.Fatalf("NewWorldManager: %v", err)
	}
	defer func() { _ = wm.CloseAll() }()

	runs := []struct {
		templateID string
		days       int
		wantPop    int
	}{
		{"psych_lab", 30, 2},
		{"coliving", 30, 6},
		{"island", 7, 12},
		{"village", 7, 12},
	}

	for _, r := range runs {
		t.Run(r.templateID, func(t *testing.T) {
			sess, err := tm.InstantiateWorld(wm, InstantiateWorldRequest{
				TemplateID: r.templateID,
				WorldID:    "sim_" + r.templateID,
				ConfigRoot: cfgRoot,
				Seed:       20261224,
			})
			if err != nil {
				t.Fatalf("InstantiateWorld(%s): %v", r.templateID, err)
			}
			t0 := time.Now()
			if err := sess.AdvanceBy(context.Background(), int64(r.days)*86400, 10.0); err != nil {
				t.Fatalf("AdvanceBy(%s, %dd): %v", r.templateID, r.days, err)
			}
			st := sess.GetWorldState()
			if st.Population != r.wantPop {
				t.Fatalf("%s expected pop=%d, got %d", r.templateID, r.wantPop, st.Population)
			}
			inv := 0
			if sess.Engine().Invariants != nil {
				inv = len(sess.Engine().Invariants.Violations)
			}
			if inv != 0 {
				t.Fatalf("%s had %d invariant violations", r.templateID, inv)
			}
			t.Logf("template=%-10s pop=%2d days=%2d elapsed=%7.1fms events=%d inv=%d",
				r.templateID, st.Population, r.days, float64(time.Since(t0).Microseconds())/1000.0, sess.Engine().Bus.Sequence(), inv)
			_ = wm.CloseWorld("sim_" + r.templateID)
		})
	}
}

func TestTemplate_DetailedValidationAndTrialRun(t *testing.T) {
	cfgRoot := repoRoot(t)
	tm, err := NewTemplateManager("")
	if err != nil {
		t.Fatalf("NewTemplateManager: %v", err)
	}
	island, ok := tm.GetTemplate("island")
	if !ok {
		t.Fatal("missing island template")
	}
	island.Metadata.ID = "island_trial_custom"
	island.Metadata.BuiltIn = false
	island.Population.Count = 6

	rep := ValidateTemplateDetailed(island)
	if !rep.Valid || len(rep.Errors) != 0 {
		t.Fatalf("expected valid report, got %+v", rep)
	}

	res := TrialRunTemplate(island, cfgRoot, 20261224)
	if !res.Valid || !res.Initialized || res.Population != 6 || res.AgentsActive == 0 || res.EventCount == 0 || res.InvariantViolations != 0 {
		t.Fatalf("unexpected trial run result: %+v", res)
	}
	t.Logf("TrialRun island_6: elapsed=%.1fms events=%d active=%d locs=%v inv=%d",
		res.ElapsedMs, res.EventCount, res.AgentsActive, res.LocationsVisited, res.InvariantViolations)
}
