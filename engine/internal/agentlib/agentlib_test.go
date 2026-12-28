package agentlib

import (
	"os"
	"path/filepath"
	"testing"

	"between-mountains/engine/internal/config"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	return filepath.Clean(filepath.Join("..", "..", ".."))
}

func TestAgentLib_SchemaPresetsValidationAndYAMLRoundtrip(t *testing.T) {
	schema := GetParameterSchema()
	if len(schema) < 20 {
		t.Fatalf("expected >= 20 schema entries, got %d", len(schema))
	}
	// Verify Wet is Trait, AFree/UFan/UAct/SexualAttraction are Derived, SexCue is Context
	byID := make(map[string]ParameterMetadata, len(schema))
	for _, s := range schema {
		byID[s.FieldID] = s
	}
	if byID["psychsexual.wet"].Category != CatTrait || !byID["psychsexual.wet"].Editable {
		t.Fatalf("psychsexual.wet must be editable Trait")
	}
	for _, ro := range []string{"psychsexual.a_free", "psychsexual.u_fan", "psychsexual.u_act", "attraction.sexual"} {
		if byID[ro].Category != CatDerived || byID[ro].Editable {
			t.Fatalf("%s must be read-only Derived", ro)
		}
	}
	if byID["psychsexual.sex_cue"].Category != CatContext || byID["psychsexual.sex_cue"].Editable {
		t.Fatalf("psychsexual.sex_cue must be read-only Context")
	}

	if len(BuiltInPresets()) != 7 {
		t.Fatalf("expected 7 presets, got %d", len(BuiltInPresets()))
	}

	// Explicit 0.0 must be preserved & valid; underage must fail
	zero := 0.0
	p := AgentProfile{
		CharacterConfig: config.CharacterConfig{
			ID: "test_01", Name: "Test One", Age: 25, Occupation: "研究员",
			Personality: BuiltInPresets()[0].Personality,
			PsychSexual: &config.PsychSexualTraitsConfig{SES: &zero, SIS1: &zero},
		},
	}
	if err := ValidateAgentProfile(p); err != nil {
		t.Fatalf("valid profile with explicit 0.0 rejected: %v", err)
	}
	pBad := p
	pBad.Age = 17
	if err := ValidateAgentProfile(pBad); err == nil {
		t.Fatal("expected underage agent (<18) to be rejected")
	}

	// Import existing configs/characters.yaml & export/re-import roundtrip
	rawChars, err := os.ReadFile(filepath.Join(repoRoot(t), "configs", "characters.yaml"))
	if err != nil {
		t.Fatalf("read characters.yaml: %v", err)
	}
	imported, err := ImportAgentsYAML(rawChars)
	if err != nil || len(imported) != 12 {
		t.Fatalf("ImportAgentsYAML failed: len=%d err=%v", len(imported), err)
	}
	yamlOut, err := ExportAgentYAML(p)
	if err != nil {
		t.Fatalf("ExportAgentYAML: %v", err)
	}
	reimported, err := ImportAgentsYAML(yamlOut)
	if err != nil || len(reimported) != 1 || reimported[0].PsychSexual == nil || reimported[0].PsychSexual.SES == nil || *reimported[0].PsychSexual.SES != 0.0 {
		t.Fatalf("explicit 0.0 lost in YAML roundtrip: %+v err=%v", reimported, err)
	}
}

func TestAgentLib_LibraryCRUDAndDeterministicBatch(t *testing.T) {
	lib, err := NewAgentLibrary(t.TempDir(), repoRoot(t))
	if err != nil {
		t.Fatalf("NewAgentLibrary: %v", err)
	}
	if len(lib.List("")) != 12 {
		t.Fatalf("expected 12 seeded agents, got %d", len(lib.List("")))
	}
	if _, err := lib.Clone("lin_chuan", "lin_copy", "林川二号"); err != nil {
		t.Fatalf("Clone: %v", err)
	}
	if len(lib.List("二号")) != 1 {
		t.Fatalf("search failed")
	}
	if err := lib.Delete("lin_copy"); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	// Deterministic batch generation for 6 & 12 agents
	b1, err := GenerateBatch(BatchGenerateRequest{Count: 6, MinAge: 22, MaxAge: 35, PresetID: "empathetic", Diversity: 0.20, Seed: 777})
	if err != nil || len(b1) != 6 {
		t.Fatalf("GenerateBatch(6): %v", err)
	}
	b2, err := GenerateBatch(BatchGenerateRequest{Count: 6, MinAge: 22, MaxAge: 35, PresetID: "empathetic", Diversity: 0.20, Seed: 777})
	if err != nil {
		t.Fatalf("GenerateBatch(6) #2: %v", err)
	}
	for i := range b1 {
		if b1[i].Name != b2[i].Name || b1[i].Age != b2[i].Age || b1[i].Personality.Empathy != b2[i].Personality.Empathy {
			t.Fatalf("batch generation not deterministic at %d", i)
		}
	}
	b12, err := GenerateBatch(BatchGenerateRequest{Count: 12, MinAge: 20, MaxAge: 45, PresetID: "balanced", Diversity: 0.22, Seed: 888})
	if err != nil || len(b12) != 12 {
		t.Fatalf("GenerateBatch(12): %v", err)
	}
}
