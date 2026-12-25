package tests

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/audit"
	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/emotion"
	"between-mountains/engine/internal/needs"
	"between-mountains/engine/internal/perception"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/population"
	"between-mountains/engine/internal/relationship"
	"between-mountains/engine/internal/social"
	"between-mountains/engine/internal/storage"
)

func loadTenStrangersBaselineBundle(t *testing.T) *config.Bundle {
	t.Helper()
	b, err := config.LoadAll(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("LoadAll: %v", err)
	}
	raw, err := os.ReadFile(filepath.Join("..", "..", "configs", "ten_strangers_baseline.yaml"))
	if err != nil {
		t.Fatalf("read ten_strangers_baseline.yaml: %v", err)
	}
	var cf config.CharactersFile
	if err := yaml.Unmarshal(raw, &cf); err != nil {
		t.Fatalf("unmarshal ten_strangers_baseline.yaml: %v", err)
	}
	if len(cf.Characters) != 10 {
		t.Fatalf("expected 10 characters, got %d", len(cf.Characters))
	}
	if err := population.ValidatePopulation(cf.Characters, b.Map); err != nil {
		t.Fatalf("ValidatePopulation: %v", err)
	}
	b.Characters = cf.Characters
	b.World.World.Population = len(cf.Characters)
	b.World.World.Seed = 35104
	return b
}

func TestTwoWorldIndistinguishability(t *testing.T) {
	b := loadTenStrangersBaselineBundle(t)
	prov := &social.RuleBasedSocialDecisionProvider{}
	inA := social.SocialDecisionInput{
		ObserverID:     "P01",
		ObserverName:   "林澈",
		ObserverTraits: personality.Traits{Extraversion: 0.7, Curiosity: 0.8},
		ObserverNeeds:  needs.State{Hunger: 0.9, Energy: 0.9, Social: 0.2, Solitude: 0.8},
		ObserverEmo:    emotion.State{Loneliness: 0.6},
		ObserverLikes:  []string{"摄影", "徒步", "电影"},
		Pos:            config.Point{X: 20, Y: 20},
		Hour:           14,
		WorldTime:      1000,
		Perception:     perception.Perception{VisibleAgents: []string{"P02"}},
		Candidates: []social.CandidateAgent{
			{
				ID: "P02", Name: "陈屿", IsVisible: true, X: 22, Y: 20,
				Likes:    []string{"摄影", "徒步", "电影"}, // World A: matching likes (hidden from stranger!)
				Relation: relationship.Relationship{SourceID: "P01", TargetID: "P02", FirstMetAt: 0},
			},
		},
		SocialCfg: b.Social,
		RNG:       rand.New(rand.NewSource(35104)),
	}
	inB := inA
	inB.RNG = rand.New(rand.NewSource(35104))
	inB.Candidates = []social.CandidateAgent{
		{
			ID: "P02", Name: "陈屿", IsVisible: true, X: 22, Y: 20,
			Likes:    []string{"完全不相关1", "完全不相关2"}, // World B: disjoint likes (hidden from stranger!)
			Relation: relationship.Relationship{SourceID: "P01", TargetID: "P02", FirstMetAt: 0},
		},
	}

	outA, err := prov.Decide(context.Background(), inA)
	if err != nil {
		t.Fatal(err)
	}
	outB, err := prov.Decide(context.Background(), inB)
	if err != nil {
		t.Fatal(err)
	}
	if outA.ShouldSocialize != outB.ShouldSocialize || math.Abs(outA.Score-outB.Score) > 1e-12 || outA.TargetID != outB.TargetID {
		t.Fatalf("Two-world indistinguishability violated for stranger Likes: outA=%+v outB=%+v", outA, outB)
	}

	// Engine-level Two-World test: B privately likes vs dislikes A while A->B is identical stranger
	engA, _ := app.NewEngine(loadTenStrangersBaselineBundle(t), nil, true)
	engB, _ := app.NewEngine(loadTenStrangersBaselineBundle(t), nil, true)
	engB.RelMgr.ApplyDelta("ev_hidden", "P02", "P01", "affection", 85, false, "hidden_private", 0)
	if st := engB.AttrGraph.GetOrCreateAttraction("P02", "P01", "", true, true, 0); st != nil {
		if dim, ok := st.Dimensions["romantic"]; ok {
			dim.Current = 0.9
		}
	}
	for i := 0; i < 12; i++ {
		engA.StepSim(300)
		engB.StepSim(300)
	}
	agA, agB := engA.Agents["P01"], engB.Agents["P01"]
	if math.Abs(agA.X-agB.X) > 1e-9 || math.Abs(agA.Y-agB.Y) > 1e-9 || math.Abs(agA.Needs.Social-agB.Needs.Social) > 1e-9 {
		t.Fatalf("Two-world indistinguishability violated: P01 diverged due to hidden B->P01 state")
	}
}

func TestPhase35ZDeterminismSuite(t *testing.T) {
	// Test A: 30 days twice with seed 35104
	runDays := func(days int, causalOn bool) *app.Engine {
		eng, err := app.NewEngine(loadTenStrangersBaselineBundle(t), nil, true)
		if err != nil {
			t.Fatal(err)
		}
		eng.Causal.SetEnabled(causalOn)
		for d := 0; d < days; d++ {
			for step := 0; step < 24*4; step++ { // 15-min steps
				eng.StepSim(900)
			}
		}
		return eng
	}

	e1 := runDays(30, true)
	e2 := runDays(30, true)
	eOff := runDays(30, false) // Test E: Causal recording on vs off

	for _, id := range e1.AgentOrder {
		a1, a2, a3 := e1.Agents[id], e2.Agents[id], eOff.Agents[id]
		if math.Abs(a1.X-a2.X) > 1e-9 || math.Abs(a1.Y-a2.Y) > 1e-9 || math.Abs(a1.Needs.Social-a2.Needs.Social) > 1e-9 {
			t.Fatalf("Test A determinism mismatch for %s", id)
		}
		if math.Abs(a1.X-a3.X) > 1e-9 || math.Abs(a1.Y-a3.Y) > 1e-9 || math.Abs(a1.Needs.Social-a3.Needs.Social) > 1e-9 {
			t.Fatalf("Test E causal-off mismatch for %s", id)
		}
	}

	// Test B: 15 days -> SQLite save -> reload -> 15 days
	dbPath := filepath.Join(t.TempDir(), "det_b.db")
	st1, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	eb1, err := app.NewEngine(loadTenStrangersBaselineBundle(t), st1, true)
	if err != nil {
		t.Fatal(err)
	}
	for d := 0; d < 15; d++ {
		for step := 0; step < 24*4; step++ {
			eb1.StepSim(900)
		}
	}
	if err := eb1.SaveSnapshot(); err != nil {
		t.Fatal(err)
	}
	st1.Close()

	st2, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer st2.Close()
	eb2, err := app.NewEngine(loadTenStrangersBaselineBundle(t), st2, false)
	if err != nil {
		t.Fatal(err)
	}
	if eb2.Clock.Day() != 16 {
		t.Fatalf("expected restored day 16, got %d", eb2.Clock.Day())
	}
	for d := 0; d < 15; d++ {
		for step := 0; step < 24*4; step++ {
			eb2.StepSim(900)
		}
	}
	if eb2.Clock.Day() != 31 {
		t.Fatalf("expected final day 31, got %d", eb2.Clock.Day())
	}
}

func TestParameterSensitivity(t *testing.T) {
	params := []string{"Extraversion", "Neuroticism", "Agreeableness", "Curiosity", "Conscientiousness"}
	outDir := filepath.Join("..", "..", "reports", "psychology")
	_ = os.MkdirAll(outDir, 0o755)
	f, err := os.Create(filepath.Join(outDir, "parameter_sensitivity.csv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := csv.NewWriter(f)
	_ = w.Write([]string{"Parameter", "LowSocial", "HighSocial", "LowAnxiety", "HighAnxiety", "LowWorkSec", "HighWorkSec"})

	for _, pname := range params {
		runBranch := func(val float64) (avgSocial, avgAnxiety, avgWork float64) {
			b := loadTenStrangersBaselineBundle(t)
			for i := range b.Characters {
				switch pname {
				case "Extraversion":
					b.Characters[i].Personality.Extraversion = val
				case "Neuroticism":
					b.Characters[i].Personality.Neuroticism = val
				case "Agreeableness":
					b.Characters[i].Personality.Agreeableness = val
				case "Curiosity":
					b.Characters[i].Personality.Curiosity = val
				case "Conscientiousness":
					b.Characters[i].Personality.Conscientiousness = val
				}
			}
			eng, _ := app.NewEngine(b, nil, true)
			for d := 0; d < 7; d++ {
				for s := 0; s < 24*6; s++ {
					eng.StepSim(600)
				}
			}
			for _, id := range eng.AgentOrder {
				ag := eng.Agents[id]
				avgSocial += ag.Needs.Social
				avgAnxiety += ag.Emotions.Anxiety
				avgWork += float64(ag.Stats.WorkSeconds)
			}
			n := float64(len(eng.AgentOrder))
			return avgSocial / n, avgAnxiety / n, avgWork / n
		}
		ls, la, lw := runBranch(0.10)
		hs, ha, hw := runBranch(0.90)
		_ = w.Write([]string{
			pname,
			fmt.Sprintf("%.4f", ls), fmt.Sprintf("%.4f", hs),
			fmt.Sprintf("%.4f", la), fmt.Sprintf("%.4f", ha),
			fmt.Sprintf("%.1f", lw), fmt.Sprintf("%.1f", hw),
		})
	}
	w.Flush()
}

func TestPsychologyAblation(t *testing.T) {
	type groupSpec struct {
		ID   string
		Name string
		Cfg  func(*config.Bundle)
	}
	groups := []groupSpec{
		{"A00", "FullSystem", func(b *config.Bundle) {}},
		{"A01", "BasicOnly", func(b *config.Bundle) {
			b.Psychology.Psychology.Enabled = false
			b.Drives.Drives.EnableDriveSystem = false
			b.Attraction.Attraction.Enabled = false
			b.Experience.Experience.EnableExperienceLearning = false
			b.Conflict.Enabled = false
			b.LongTerm.Enabled = false
		}},
		{"A02", "WithoutPersonalityDifferences", func(b *config.Bundle) {
			for i := range b.Characters {
				b.Characters[i].Personality = config.CharacterPersonality{
					Openness: 0.5, Conscientiousness: 0.5, Extraversion: 0.5, Agreeableness: 0.5, Neuroticism: 0.5,
					Empathy: 0.5, Jealousy: 0.5, Honesty: 0.5, Ambition: 0.5, SelfEsteem: 0.5, Curiosity: 0.5, Independence: 0.5,
				}
			}
		}},
		{"A05", "WithoutExperienceLearning", func(b *config.Bundle) { b.Experience.Experience.EnableExperienceLearning = false }},
		{"A06", "WithoutCognitiveBias", func(b *config.Bundle) { b.Conflict.Modules.NegativeSentiment = false }},
		{"A08", "WithoutAttractionInfluence", func(b *config.Bundle) { b.Attraction.Attraction.Enabled = false }},
		{"A10", "WithoutRelationshipMaintenance", func(b *config.Bundle) { b.LongTerm.Enabled = false }},
		{"A11", "WithoutRumorTransmission", func(b *config.Bundle) { b.SocialInfo.Enabled = false }},
	}

	outDir := filepath.Join("..", "..", "reports", "psychology")
	_ = os.MkdirAll(outDir, 0o755)
	f, err := os.Create(filepath.Join(outDir, "ablation_summary.csv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	w := csv.NewWriter(f)
	_ = w.Write([]string{"GroupID", "GroupName", "Days", "KnownPairs", "AvgAffection", "AvgTrust", "AvgLoneliness", "AvgWorkHours"})

	for _, g := range groups {
		b := loadTenStrangersBaselineBundle(t)
		g.Cfg(b)
		eng, _ := app.NewEngine(b, nil, true)
		for d := 0; d < 30; d++ {
			for s := 0; s < 24*6; s++ {
				eng.StepSim(600)
			}
		}
		knownPairs := 0
		sumAff, sumTrust := 0.0, 0.0
		for i := 0; i < len(eng.AgentOrder); i++ {
			for j := i + 1; j < len(eng.AgentOrder); j++ {
				r, _ := eng.RelMgr.Get(eng.AgentOrder[i], eng.AgentOrder[j])
				if r.FirstMetAt > 0 {
					knownPairs++
					sumAff += r.Affection
					sumTrust += r.Trust
				}
			}
		}
		avgAff, avgTrust := 0.0, 0.0
		if knownPairs > 0 {
			avgAff = sumAff / float64(knownPairs)
			avgTrust = sumTrust / float64(knownPairs)
		}
		avgLone, avgWork := 0.0, 0.0
		for _, id := range eng.AgentOrder {
			avgLone += eng.Agents[id].Emotions.Loneliness
			avgWork += float64(eng.Agents[id].Stats.WorkSeconds) / 3600.0
		}
		n := float64(len(eng.AgentOrder))
		_ = w.Write([]string{
			g.ID, g.Name, "30",
			fmt.Sprintf("%d", knownPairs),
			fmt.Sprintf("%.2f", avgAff),
			fmt.Sprintf("%.2f", avgTrust),
			fmt.Sprintf("%.4f", avgLone/n),
			fmt.Sprintf("%.2f", avgWork/n),
		})
	}
	w.Flush()
}

func TestTenStrangersBaseline365DaysAndReports(t *testing.T) {
	b := loadTenStrangersBaselineBundle(t)
	eng, err := app.NewEngine(b, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	eng.Invariants = audit.NewInvariantChecker(audit.InvariantFailFastForTests, 35104)

	expDir := filepath.Join("..", "..", "reports", "experiments", "ten_strangers_baseline")
	_ = os.MkdirAll(expDir, 0o755)

	// Export initial_world_snapshot.json before first tick
	initSnap := map[string]any{
		"agent_count":                          len(eng.AgentOrder),
		"known_relationship_count":             0,
		"initialized_friendships":              0,
		"initialized_partners":                 0,
		"initialized_target_attractions":       0,
		"shared_historical_events":             0,
		"initialized_conflicts":                0,
		"initialized_personal_beliefs_others":  0,
	}
	for i := 0; i < len(eng.AgentOrder); i++ {
		for j := i + 1; j < len(eng.AgentOrder); j++ {
			r, _ := eng.RelMgr.Get(eng.AgentOrder[i], eng.AgentOrder[j])
			if r.FirstMetAt != 0 || r.Familiarity != 0 || r.Affection != 0 {
				t.Fatalf("stranger pair (%s,%s) not empty initially", eng.AgentOrder[i], eng.AgentOrder[j])
			}
		}
	}
	rawInit, _ := json.MarshalIndent(initSnap, "", "  ")
	_ = os.WriteFile(filepath.Join(expDir, "initial_world_snapshot.json"), rawInit, 0o644)

	start := time.Now()
	const days = 365
	const stepsPerDay = 24 * 4 // 15-min steps (900s) -> 35,040 steps
	for d := 0; d < days; d++ {
		for s := 0; s < stepsPerDay; s++ {
			eng.StepSim(900)
		}
	}
	elapsed := time.Since(start)

	if eng.Invariants.Count() != 0 {
		t.Fatalf("expected 0 invariant violations, got %d", eng.Invariants.Count())
	}

	// Write manifest & simulation_summary & final_world_snapshot
	simDaysPerSec := float64(days) / elapsed.Seconds()
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	manifest := map[string]any{
		"scenario":      "ten_strangers_baseline",
		"seed":          35104,
		"days":          days,
		"step_seconds":  900,
		"elapsed_sec":   elapsed.Seconds(),
		"days_per_sec":  simDaysPerSec,
		"heap_alloc_mb": float64(memStats.HeapAlloc) / (1024 * 1024),
	}
	rawMan, _ := json.MarshalIndent(manifest, "", "  ")
	_ = os.WriteFile(filepath.Join(expDir, "manifest.json"), rawMan, 0o644)

	overview := eng.MindGroupOverview()
	rawSum, _ := json.MarshalIndent(overview, "", "  ")
	_ = os.WriteFile(filepath.Join(expDir, "simulation_summary.json"), rawSum, 0o644)
	_ = os.WriteFile(filepath.Join(expDir, "final_world_snapshot.json"), rawSum, 0o644)

	// agent_statistics.csv & emotion_statistics.csv & action_statistics.csv
	af, _ := os.Create(filepath.Join(expDir, "agent_statistics.csv"))
	aw := csv.NewWriter(af)
	_ = aw.Write([]string{"AgentID", "Name", "WorkHours", "SleepHours", "EatCount", "SocialFatigue", "VisitedLocations"})
	ef, _ := os.Create(filepath.Join(expDir, "emotion_statistics.csv"))
	ew := csv.NewWriter(ef)
	_ = ew.Write([]string{"AgentID", "Joy", "Calm", "Anxiety", "Loneliness", "Curiosity"})
	acf, _ := os.Create(filepath.Join(expDir, "action_statistics.csv"))
	acw := csv.NewWriter(acf)
	_ = acw.Write([]string{"AgentID", "ActionType", "Count"})

	for _, id := range eng.AgentOrder {
		ag := eng.Agents[id]
		_ = aw.Write([]string{
			ag.ID, ag.Name,
			fmt.Sprintf("%.2f", float64(ag.Stats.WorkSeconds)/3600.0),
			fmt.Sprintf("%.2f", float64(ag.Stats.SleepSeconds)/3600.0),
			fmt.Sprintf("%d", ag.Stats.EatCount),
			fmt.Sprintf("%.3f", ag.SocialFatigue),
			fmt.Sprintf("%d", len(ag.Stats.VisitedLocations)),
		})
		_ = ew.Write([]string{
			ag.ID,
			fmt.Sprintf("%.4f", ag.Emotions.Joy),
			fmt.Sprintf("%.4f", ag.Emotions.Calm),
			fmt.Sprintf("%.4f", ag.Emotions.Anxiety),
			fmt.Sprintf("%.4f", ag.Emotions.Loneliness),
			fmt.Sprintf("%.4f", ag.Emotions.Curiosity),
		})
		actCounts := make(map[behavior.ActionType]int)
		for _, h := range ag.History {
			actCounts[h.Action]++
		}
		for at, cnt := range actCounts {
			_ = acw.Write([]string{ag.ID, string(at), fmt.Sprintf("%d", cnt)})
		}
	}
	aw.Flush()
	af.Close()
	ew.Flush()
	ef.Close()
	acw.Flush()
	acf.Close()

	// relationship_statistics.csv
	rf, _ := os.Create(filepath.Join(expDir, "relationship_statistics.csv"))
	rw := csv.NewWriter(rf)
	_ = rw.Write([]string{"SourceID", "TargetID", "FirstMetAt", "Familiarity", "Affection", "Trust", "Respect"})
	for _, a := range eng.AgentOrder {
		for _, c := range eng.AgentOrder {
			if a == c {
				continue
			}
			r, _ := eng.RelMgr.Get(a, c)
			if r.FirstMetAt > 0 {
				_ = rw.Write([]string{
					a, c, fmt.Sprintf("%d", r.FirstMetAt),
					fmt.Sprintf("%.2f", r.Familiarity),
					fmt.Sprintf("%.2f", r.Affection),
					fmt.Sprintf("%.2f", r.Trust),
					fmt.Sprintf("%.2f", r.Respect),
				})
			}
		}
	}
	rw.Flush()
	rf.Close()

	// performance_summary.csv
	perfDir := filepath.Join("..", "..", "reports", "psychology")
	_ = os.MkdirAll(perfDir, 0o755)
	pf, _ := os.Create(filepath.Join(perfDir, "performance_summary.csv"))
	pw := csv.NewWriter(pf)
	_ = pw.Write([]string{"Scenario", "Agents", "SimulatedDays", "StepSec", "ElapsedSec", "DaysPerSec", "HeapAllocMB", "NumGC", "InvariantViolations"})
	_ = pw.Write([]string{
		"ten_strangers_baseline", "10", "365", "900",
		fmt.Sprintf("%.3f", elapsed.Seconds()),
		fmt.Sprintf("%.2f", simDaysPerSec),
		fmt.Sprintf("%.2f", float64(memStats.HeapAlloc)/(1024*1024)),
		fmt.Sprintf("%d", memStats.NumGC),
		fmt.Sprintf("%d", eng.Invariants.Count()),
	})
	pw.Flush()
	pf.Close()

	t.Logf("365-day baseline complete in %s (%.2f sim-days/s), met_pairs=%v", elapsed, simDaysPerSec, overview["met_pairs"])
}
