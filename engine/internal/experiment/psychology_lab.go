package experiment

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/needs"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/psychology"
)

type MetricStats struct {
	Mean   float64 `json:"mean"`
	Median float64 `json:"median"`
	StdDev float64 `json:"std_dev"`
	Min    float64 `json:"min"`
	Max    float64 `json:"max"`
}

type GroupResult struct {
	GroupName string                 `json:"group_name"`
	Samples   int                    `json:"samples"`
	Metrics   map[string]MetricStats `json:"metrics"`
}

type ScenarioReport struct {
	Scenario    string        `json:"scenario"`
	Hypothesis  string        `json:"hypothesis"`
	Samples     int           `json:"samples"`
	Seed        int64         `json:"seed"`
	Groups      []GroupResult `json:"groups"`
	Limitations string        `json:"limitations"`
}

func computeStats(vals []float64) MetricStats {
	if len(vals) == 0 {
		return MetricStats{}
	}
	cp := make([]float64, len(vals))
	copy(cp, vals)
	sort.Float64s(cp)
	sum := 0.0
	for _, v := range cp {
		sum += v
	}
	mean := sum / float64(len(cp))
	var sq float64
	for _, v := range cp {
		d := v - mean
		sq += d * d
	}
	std := math.Sqrt(sq / float64(len(cp)))
	med := cp[len(cp)/2]
	if len(cp)%2 == 0 {
		med = (cp[len(cp)/2-1] + cp[len(cp)/2]) * 0.5
	}
	return MetricStats{
		Mean:   round4(mean),
		Median: round4(med),
		StdDev: round4(std),
		Min:    round4(cp[0]),
		Max:    round4(cp[len(cp)-1]),
	}
}

func round4(v float64) float64 {
	return math.Round(v*10000) / 10000
}

func sampleTraits(rng *rand.Rand, base personality.Traits) personality.Traits {
	jitter := func(v float64) float64 {
		return psychology.Clamp01(v + (rng.Float64()*2-1)*0.12)
	}
	return personality.Traits{
		Openness:          jitter(base.Openness),
		Conscientiousness: jitter(base.Conscientiousness),
		Extraversion:      jitter(base.Extraversion),
		Agreeableness:     jitter(base.Agreeableness),
		Neuroticism:       jitter(base.Neuroticism),
		Empathy:           jitter(base.Empathy),
		Jealousy:          jitter(base.Jealousy),
		Honesty:           jitter(base.Honesty),
		Ambition:          jitter(base.Ambition),
		SelfEsteem:        jitter(base.SelfEsteem),
		Curiosity:         jitter(base.Curiosity),
		Independence:      jitter(base.Independence),
	}
}

func epIntensity(st *psychology.AgentPsychState, emo string) float64 {
	maxV := 0.0
	for _, ep := range st.Episodes {
		if ep.Active && ep.EmotionType == emo && ep.Intensity > maxV {
			maxV = ep.Intensity
		}
	}
	return maxV
}

func tendencyStrength(st *psychology.AgentPsychState, typ string) float64 {
	maxV := 0.0
	for _, t := range st.Tendencies {
		if t.Type == typ && t.Strength > maxV {
			maxV = t.Strength
		}
	}
	return maxV
}

// RunAllPsychologyExperiments runs all 10 controlled paired experiments (N=100 samples each)
// plus the 8-mechanism ablation study and writes CSV/JSON/Markdown reports.
func RunAllPsychologyExperiments(bundle *config.Bundle, outDir string, scenarioFilter string, samples int, seed int64) (map[string]ScenarioReport, error) {
	if samples <= 0 {
		samples = 100
	}
	if seed == 0 {
		seed = bundle.Psychology.Psychology.Experiment.Seed
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}

	allScenarios := []string{
		"public_failure",
		"ideal_self_gap",
		"responsibility_attribution",
		"global_specific_attribution",
		"feedback_source",
		"shame_repairability",
		"repeated_failure",
		"emotional_reactivation",
		"individual_difference",
		"meta_emotion",
	}

	reports := make(map[string]ScenarioReport)
	for _, name := range allScenarios {
		if scenarioFilter != "" && scenarioFilter != name {
			continue
		}
		rep := runScenario(name, bundle, samples, seed)
		reports[name] = rep
		writeScenarioCSV(filepath.Join(outDir, name+".csv"), rep)
	}

	ablation := runAblationStudy(bundle, samples, seed)
	writeScenarioCSV(filepath.Join(outDir, "ablation.csv"), ablation)
	reports["ablation"] = ablation

	rawSum, _ := json.MarshalIndent(reports, "", "  ")
	_ = os.WriteFile(filepath.Join(outDir, "summary.json"), rawSum, 0o644)

	md := "# Phase 3.5A 心理学实验与消融报告 (人工社会模拟)\n\n"
	md += fmt.Sprintf("- 随机种子: `%d` | 配对样本数: `%d` | 模型版本: `%s`\n\n", seed, samples, bundle.Psychology.Psychology.ModelVersion)
	for _, name := range append(allScenarios, "ablation") {
		rep, ok := reports[name]
		if !ok {
			continue
		}
		md += fmt.Sprintf("## %s\n- 假设: %s\n", rep.Scenario, rep.Hypothesis)
		for _, g := range rep.Groups {
			md += fmt.Sprintf("  - **%s** (n=%d): ", g.GroupName, g.Samples)
			first := true
			var keys []string
			for k := range g.Metrics {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				if !first {
					md += ", "
				}
				first = false
				md += fmt.Sprintf("%s=%.3f±%.3f", k, g.Metrics[k].Mean, g.Metrics[k].StdDev)
			}
			md += "\n"
		}
		md += "\n"
	}
	_ = os.WriteFile(filepath.Join(outDir, "overview.md"), []byte(md), 0o644)

	return reports, nil
}

func runScenario(name string, bundle *config.Bundle, samples int, seed int64) ScenarioReport {
	rng := rand.New(rand.NewSource(seed + int64(len(name)*97)))
	baseT := personality.Traits{
		Openness: 0.6, Conscientiousness: 0.65, Extraversion: 0.55, Agreeableness: 0.65,
		Neuroticism: 0.45, Empathy: 0.65, Jealousy: 0.45, Honesty: 0.70,
		Ambition: 0.55, SelfEsteem: 0.55, Curiosity: 0.60, Independence: 0.50,
	}

	switch name {
	case "public_failure":
		groups := []struct {
			label string
			wit   int
			pub   bool
			impW  bool
		}{
			{"A_Alone", 0, false, false},
			{"B_Strangers", 2, true, false},
			{"C_CloseFriends", 2, true, true},
			{"D_ImportantEvaluators", 4, true, true},
		}
		var res []GroupResult
		for _, g := range groups {
			shame, emb, guilt, avoid, repM := make([]float64, samples), make([]float64, samples), make([]float64, samples), make([]float64, samples), make([]float64, samples)
			for i := 0; i < samples; i++ {
				tr := sampleTraits(rng, baseT)
				peEngine := psychology.NewEngine(bundle.Psychology)
				st := peEngine.InitAgent("subj", tr)
				peEngine.ProcessPerceivedEvent(psychology.PerceivedEvent{
					EventID: fmt.Sprintf("ev_%d", i), EventType: "PublicMistake", AgentID: "subj",
					WitnessCount: g.wit, IsPublic: g.pub, ImportantWitness: g.impW,
					HasExplanation: true, ExplanationKind: "self_mistake", Repairability: 0.40,
					ExpectedOutcome: 0.75, ActualOutcome: 0.15, Importance: 0.75, WorldTime: 36000,
				}, tr, needs.DefaultState(), nil, 1)
				shame[i] = epIntensity(st, "Shame")
				emb[i] = epIntensity(st, "Embarrassment")
				guilt[i] = epIntensity(st, "Guilt")
				avoid[i] = tendencyStrength(st, "Avoid")
				repM[i] = tendencyStrength(st, "Repair")
			}
			res = append(res, GroupResult{GroupName: g.label, Samples: samples, Metrics: map[string]psychologyStatsAlias{
				"shame": computeStats(shame), "embarrassment": computeStats(emb), "guilt": computeStats(guilt),
				"avoid_tendency": computeStats(avoid), "repair_tendency": computeStats(repM),
			}})
		}
		return ScenarioReport{Scenario: name, Hypothesis: "公开程度与重要评价者在场增强羞耻与尴尬反应", Samples: samples, Seed: seed, Groups: res}

	case "ideal_self_gap":
		ideals := []float64{0.50, 0.70, 0.90, 1.00}
		var res []GroupResult
		for _, idVal := range ideals {
			dis, inf, se := make([]float64, samples), make([]float64, samples), make([]float64, samples)
			for i := 0; i < samples; i++ {
				tr := sampleTraits(rng, baseT)
				peEngine := psychology.NewEngine(bundle.Psychology)
				st := peEngine.InitAgent("subj", tr)
				st.SelfConcept.Dimensions["WorkCompetence"].Actual = 0.45
				st.SelfConcept.Dimensions["WorkCompetence"].Ideal = idVal
				st.SelfConcept.Dimensions["WorkCompetence"].Importance = 0.85
				peEngine.ProcessPerceivedEvent(psychology.PerceivedEvent{
					EventID: fmt.Sprintf("ev_%d", i), EventType: "WorkFailed", AgentID: "subj",
					HasExplanation: true, ExplanationKind: "self_mistake", ExpectedOutcome: 0.70, ActualOutcome: 0.20, Importance: 0.65, WorldTime: 36000,
				}, tr, needs.DefaultState(), nil, 1)
				dis[i] = epIntensity(st, "Disappointment")
				inf[i] = epIntensity(st, "Inferiority")
				se[i] = st.SelfConcept.Core.SelfEsteem
			}
			res = append(res, GroupResult{GroupName: fmt.Sprintf("Ideal_%.2f", idVal), Samples: samples, Metrics: map[string]MetricStats{
				"disappointment": computeStats(dis), "inferiority": computeStats(inf), "self_esteem": computeStats(se),
			}})
		}
		return ScenarioReport{Scenario: name, Hypothesis: "理想自我差距越大，激活后的失望与自卑感越高", Samples: samples, Seed: seed, Groups: res}

	case "responsibility_attribution":
		kinds := []string{"self_mistake", "other_mistake", "env", "unknown"}
		var res []GroupResult
		for _, k := range kinds {
			sr, guilt, shame, anger := make([]float64, samples), make([]float64, samples), make([]float64, samples), make([]float64, samples)
			for i := 0; i < samples; i++ {
				tr := sampleTraits(rng, baseT)
				peEngine := psychology.NewEngine(bundle.Psychology)
				st := peEngine.InitAgent("subj", tr)
				trace, _ := peEngine.ProcessPerceivedEvent(psychology.PerceivedEvent{
					EventID: fmt.Sprintf("ev_%d", i), EventType: "WorkFailed", AgentID: "subj", OtherAgentID: "other",
					HasExplanation: k != "unknown", ExplanationKind: k, ExpectedOutcome: 0.75, ActualOutcome: 0.20, Importance: 0.70, WorldTime: 36000,
				}, tr, needs.DefaultState(), nil, 1)
				sr[i] = trace.Appraisal.SelfResponsibility
				guilt[i] = epIntensity(st, "Guilt")
				shame[i] = epIntensity(st, "Shame")
				anger[i] = epIntensity(st, "Resentment")
			}
			res = append(res, GroupResult{GroupName: k, Samples: samples, Metrics: map[string]MetricStats{
				"self_resp": computeStats(sr), "guilt": computeStats(guilt), "shame": computeStats(shame), "resentment": computeStats(anger),
			}})
		}
		return ScenarioReport{Scenario: name, Hypothesis: "自身失误引发愧疚/羞耻，他人失误引发怨恨，环境归因责备较低", Samples: samples, Seed: seed, Groups: res}

	case "global_specific_attribution":
		groups := []struct{ label, expKind string; se float64 }{
			{"Global_Stable_LowSE", "self_mistake", 0.25},
			{"Specific_Effort", "effort", 0.55},
			{"Specific_Strategy", "strategy", 0.55},
		}
		var res []GroupResult
		for _, g := range groups {
			shame, guilt, hope, help := make([]float64, samples), make([]float64, samples), make([]float64, samples), make([]float64, samples)
			for i := 0; i < samples; i++ {
				tr := sampleTraits(rng, baseT)
				tr.SelfEsteem = g.se
				peEngine := psychology.NewEngine(bundle.Psychology)
				st := peEngine.InitAgent("subj", tr)
				st.Mood.Valence = -0.30
				peEngine.ProcessPerceivedEvent(psychology.PerceivedEvent{
					EventID: fmt.Sprintf("ev_%d", i), EventType: "WorkFailed", AgentID: "subj",
					HasExplanation: true, ExplanationKind: g.expKind, Repairability: 0.65,
					ExpectedOutcome: 0.70, ActualOutcome: 0.20, Importance: 0.70, WorldTime: 36000,
				}, tr, needs.DefaultState(), nil, 1)
				shame[i] = epIntensity(st, "Shame")
				guilt[i] = epIntensity(st, "Guilt")
				hope[i] = epIntensity(st, "Hope")
				help[i] = epIntensity(st, "Helplessness")
			}
			res = append(res, GroupResult{GroupName: g.label, Samples: samples, Metrics: map[string]MetricStats{
				"shame": computeStats(shame), "guilt": computeStats(guilt), "hope": computeStats(hope), "helplessness": computeStats(help),
			}})
		}
		return ScenarioReport{Scenario: name, Hypothesis: "整体稳定负面归因产生较高羞耻与无助感，可控努力/策略归因保留希望", Samples: samples, Seed: seed, Groups: res}

	case "feedback_source":
		sources := []struct{ label string; relImp, relTrust float64 }{
			{"Stranger", 0.15, 0.0},
			{"Acquaintance", 0.40, 0.2},
			{"CloseFriend", 0.90, 0.8},
			{"Distrusted", 0.50, -0.7},
		}
		var res []GroupResult
		for _, s := range sources {
			hum, moodV := make([]float64, samples), make([]float64, samples)
			for i := 0; i < samples; i++ {
				tr := sampleTraits(rng, baseT)
				peEngine := psychology.NewEngine(bundle.Psychology)
				st := peEngine.InitAgent("subj", tr)
				peEngine.ProcessPerceivedEvent(psychology.PerceivedEvent{
					EventID: fmt.Sprintf("ev_%d", i), EventType: "CriticismReceived", AgentID: "subj", OtherAgentID: "src",
					IsPublic: true, WitnessCount: 1, HasExplanation: true, RelImportance: s.relImp, RelTrust: s.relTrust,
					ExpectedOutcome: 0.6, ActualOutcome: 0.2, Importance: 0.4 + 0.5*s.relImp, WorldTime: 36000,
				}, tr, needs.DefaultState(), map[string]float64{"src": s.relImp}, 1)
				peEngine.StepDynamics(600, 36600)
				hum[i] = epIntensity(st, "Humiliation")
				moodV[i] = st.Mood.Valence
			}
			res = append(res, GroupResult{GroupName: s.label, Samples: samples, Metrics: map[string]MetricStats{
				"humiliation": computeStats(hum), "mood_valence": computeStats(moodV),
			}})
		}
		return ScenarioReport{Scenario: name, Hypothesis: "密友与重要人物的负面评价产生更强心理影响", Samples: samples, Seed: seed, Groups: res}

	case "shame_repairability":
		reps := []struct{ label string; rep float64 }{
			{"A_ImmediateRepair", 0.90},
			{"B_EffortfulRepair", 0.60},
			{"C_Unrepairable", 0.10},
		}
		var res []GroupResult
		for _, r := range reps {
			shame, avoid, repair := make([]float64, samples), make([]float64, samples), make([]float64, samples)
			for i := 0; i < samples; i++ {
				tr := sampleTraits(rng, baseT)
				peEngine := psychology.NewEngine(bundle.Psychology)
				st := peEngine.InitAgent("subj", tr)
				peEngine.ProcessPerceivedEvent(psychology.PerceivedEvent{
					EventID: fmt.Sprintf("ev_%d", i), EventType: "PublicMistake", AgentID: "subj",
					IsPublic: true, WitnessCount: 2, HasExplanation: true, ExplanationKind: "self_mistake",
					Repairability: r.rep, ExpectedOutcome: 0.75, ActualOutcome: 0.20, Importance: 0.75, WorldTime: 36000,
				}, tr, needs.DefaultState(), nil, 1)
				shame[i] = epIntensity(st, "Shame")
				avoid[i] = tendencyStrength(st, "Avoid")
				repair[i] = tendencyStrength(st, "Repair")
			}
			res = append(res, GroupResult{GroupName: r.label, Samples: samples, Metrics: map[string]MetricStats{
				"shame": computeStats(shame), "avoid_tendency": computeStats(avoid), "repair_tendency": computeStats(repair),
			}})
		}
		return ScenarioReport{Scenario: name, Hypothesis: "高可修复性使羞耻转向修复与改进，低可修复性转向回避", Samples: samples, Seed: seed, Groups: res}

	case "repeated_failure":
		var res []GroupResult
		eff, ctrl, help := make([]float64, samples), make([]float64, samples), make([]float64, samples)
		effRec, ctrlRec, helpRec := make([]float64, samples), make([]float64, samples), make([]float64, samples)
		for i := 0; i < samples; i++ {
			tr := sampleTraits(rng, baseT)
			peEngine := psychology.NewEngine(bundle.Psychology)
			st := peEngine.InitAgent("subj", tr)
			for k := 0; k < 5; k++ {
				peEngine.ProcessPerceivedEvent(psychology.PerceivedEvent{
					EventID: fmt.Sprintf("fail_%d_%d", i, k), EventType: "WorkFailed", AgentID: "subj",
					HasExplanation: true, ExplanationKind: "env", Repairability: 0.25, ExpectedOutcome: 0.70, ActualOutcome: 0.15, Importance: 0.70, WorldTime: int64(36000 + k*3600),
				}, tr, needs.DefaultState(), nil, 1)
			}
			eff[i] = st.SelfConcept.Core.SelfEfficacy
			ctrl[i] = st.SelfConcept.Core.PerceivedControl
			help[i] = epIntensity(st, "Helplessness")

			// Recovery via success feedback
			for k := 0; k < 3; k++ {
				peEngine.ProcessPerceivedEvent(psychology.PerceivedEvent{
					EventID: fmt.Sprintf("succ_%d_%d", i, k), EventType: "WorkSucceeded", AgentID: "subj",
					HasExplanation: true, ExplanationKind: "effort", Repairability: 0.80, ExpectedOutcome: 0.50, ActualOutcome: 0.90, Importance: 0.75, WorldTime: int64(60000 + k*3600),
				}, tr, needs.DefaultState(), nil, 1)
			}
			peEngine.StepDynamics(14400, 75000)
			effRec[i] = st.SelfConcept.Core.SelfEfficacy
			ctrlRec[i] = st.SelfConcept.Core.PerceivedControl
			helpRec[i] = epIntensity(st, "Helplessness")
		}
		res = append(res,
			GroupResult{GroupName: "After_5_Failures", Samples: samples, Metrics: map[string]MetricStats{"self_efficacy": computeStats(eff), "perceived_control": computeStats(ctrl), "helplessness": computeStats(help)}},
			GroupResult{GroupName: "After_Recovery", Samples: samples, Metrics: map[string]MetricStats{"self_efficacy": computeStats(effRec), "perceived_control": computeStats(ctrlRec), "helplessness": computeStats(helpRec)}},
		)
		return ScenarioReport{Scenario: name, Hypothesis: "连续不可控失败降低控制感并产生无助感，后续成功体验可逐步恢复", Samples: samples, Seed: seed, Groups: res}

	case "emotional_reactivation":
		var res []GroupResult
		react, blocked := make([]float64, samples), make([]float64, samples)
		for i := 0; i < samples; i++ {
			tr := sampleTraits(rng, baseT)
			peEngine := psychology.NewEngine(bundle.Psychology)
			st := peEngine.InitAgent("subj", tr)
			peEngine.ProcessPerceivedEvent(psychology.PerceivedEvent{
				EventID: fmt.Sprintf("ev_%d", i), EventType: "PublicMistake", AgentID: "subj",
				IsPublic: true, WitnessCount: 2, HasExplanation: true, ExplanationKind: "self_mistake",
				ExpectedOutcome: 0.75, ActualOutcome: 0.15, Importance: 0.80, WorldTime: 1000,
			}, tr, needs.DefaultState(), nil, 1)
			peEngine.StepDynamics(28800, 29800) // decay 8h
			peEngine.TriggerCueReactivation("subj", "tea_house", "Shame", "self", "回到茶馆想起先前失误", 0.85, 30000)
			react[i] = epIntensity(st, "Shame")
			// Immediate second trigger within cooldown must be blocked
			ok2 := peEngine.TriggerCueReactivation("subj", "tea_house", "Shame", "self", "重复触发", 0.85, 30100)
			if ok2 {
				blocked[i] = 1
			}
		}
		res = append(res, GroupResult{GroupName: "Cue_Reactivation", Samples: samples, Metrics: map[string]MetricStats{
			"shame_after_cue": computeStats(react), "cooldown_violation_rate": computeStats(blocked),
		}})
		return ScenarioReport{Scenario: name, Hypothesis: "线索触发可重新激活已衰减的羞耻情绪，且冷却机制阻止无限重复触发", Samples: samples, Seed: seed, Groups: res}

	case "individual_difference":
		var res []GroupResult
		for _, ch := range bundle.Characters {
			tr := personality.Traits{
				Openness: ch.Personality.Openness, Conscientiousness: ch.Personality.Conscientiousness,
				Extraversion: ch.Personality.Extraversion, Agreeableness: ch.Personality.Agreeableness,
				Neuroticism: ch.Personality.Neuroticism, Empathy: ch.Personality.Empathy,
				Jealousy: ch.Personality.Jealousy, Honesty: ch.Personality.Honesty,
				Ambition: ch.Personality.Ambition, SelfEsteem: ch.Personality.SelfEsteem,
				Curiosity: ch.Personality.Curiosity, Independence: ch.Personality.Independence,
			}
			peEngine := psychology.NewEngine(bundle.Psychology)
			st := peEngine.InitAgent(ch.ID, tr)
			peEngine.ProcessPerceivedEvent(psychology.PerceivedEvent{
				EventID: "shared_rej", EventType: "InvitationRejected", AgentID: ch.ID, OtherAgentID: "other",
				HasExplanation: false, ExpectedOutcome: 0.65, ActualOutcome: 0.20, Importance: 0.60, RelImportance: 0.50, WorldTime: 36000,
			}, tr, needs.DefaultState(), nil, 1)
			res = append(res, GroupResult{GroupName: ch.Name, Samples: 1, Metrics: map[string]MetricStats{
				"shame":         computeStats([]float64{epIntensity(st, "Shame")}),
				"embarrassment": computeStats([]float64{epIntensity(st, "Embarrassment")}),
				"avoid":         computeStats([]float64{tendencyStrength(st, "Avoid")}),
			}})
		}
		return ScenarioReport{Scenario: name, Hypothesis: "同一客观事件在 12 名居民间产生差异化心理反应", Samples: 12, Seed: seed, Groups: res}

	case "meta_emotion":
		var res []GroupResult
		schad, metaGuilt, coexist := make([]float64, samples), make([]float64, samples), make([]float64, samples)
		for i := 0; i < samples; i++ {
			tr := sampleTraits(rng, baseT)
			tr.Jealousy = 0.70
			tr.Empathy = 0.60
			tr.Openness = 0.80
			tr.Honesty = 0.75
			peEngine := psychology.NewEngine(bundle.Psychology)
			st := peEngine.InitAgent("subj", tr)
			peEngine.ProcessPerceivedEvent(psychology.PerceivedEvent{
				EventID: fmt.Sprintf("ev_%d", i), EventType: "CompetitorFailed", AgentID: "subj", OtherAgentID: "rival",
				RelRivalry: 0.80, Importance: 0.70, WorldTime: 36000,
			}, tr, needs.DefaultState(), nil, 1)
			sVal := epIntensity(st, "Schadenfreude")
			gVal := epIntensity(st, "Guilt")
			schad[i] = sVal
			metaGuilt[i] = gVal
			if sVal > 0.05 && gVal > 0.05 {
				coexist[i] = 1
			}
		}
		res = append(res, GroupResult{GroupName: "Rival_Failed_MetaEmotion", Samples: samples, Metrics: map[string]MetricStats{
			"schadenfreude": computeStats(schad), "meta_guilt": computeStats(metaGuilt), "coexistence_rate": computeStats(coexist),
		}})
		return ScenarioReport{Scenario: name, Hypothesis: "竞争者失败可同时引发幸灾乐祸与二阶道德愧疚", Samples: samples, Seed: seed, Groups: res}
	}
	return ScenarioReport{Scenario: name}
}

func runAblationStudy(bundle *config.Bundle, samples int, seed int64) ScenarioReport {
	toggles := []string{"Full", "No_SelfDiscrepancy", "No_Attribution", "No_ComplexEmotion", "No_MetaEmotion", "No_Mood", "No_Conflict", "No_SelfLearning"}
	var res []GroupResult
	for _, tog := range toggles {
		cfg := bundle.Psychology
		switch tog {
		case "No_SelfDiscrepancy":
			cfg.Psychology.SelfConcept.DiscrepancyEnabled = false
		case "No_Attribution":
			cfg.Psychology.Attribution.Enabled = false
		case "No_ComplexEmotion":
			cfg.Psychology.Emotion.ComplexEmotionsEnabled = false
		case "No_MetaEmotion":
			cfg.Psychology.Emotion.MetaEmotionsEnabled = false
		case "No_Mood":
			cfg.Psychology.Mood.Enabled = false
		case "No_Conflict":
			cfg.Psychology.Conflict.Enabled = false
		case "No_SelfLearning":
			cfg.Psychology.SelfLearning.Enabled = false
		}
		rng := rand.New(rand.NewSource(seed))
		shame, guilt, confCnt, selfDelta := make([]float64, samples), make([]float64, samples), make([]float64, samples), make([]float64, samples)
		for i := 0; i < samples; i++ {
			tr := sampleTraits(rng, personality.Traits{Openness: 0.7, Conscientiousness: 0.65, Extraversion: 0.55, Agreeableness: 0.65, Neuroticism: 0.50, Empathy: 0.70, Jealousy: 0.65, Honesty: 0.75, SelfEsteem: 0.55})
			peEngine := psychology.NewEngine(cfg)
			st := peEngine.InitAgent("subj", tr)
			before := st.SelfConcept.Dimensions["WorkCompetence"].Actual
			peEngine.ProcessPerceivedEvent(psychology.PerceivedEvent{
				EventID: fmt.Sprintf("ab_%d", i), EventType: "PublicMistake", AgentID: "subj", OtherAgentID: "rival",
				IsPublic: true, WitnessCount: 2, HasExplanation: true, ExplanationKind: "self_mistake",
				Repairability: 0.35, ExpectedOutcome: 0.75, ActualOutcome: 0.15, Importance: 0.75, RelRivalry: 0.70, WorldTime: 36000,
			}, tr, needs.DefaultState(), nil, 1)
			peEngine.ProcessPerceivedEvent(psychology.PerceivedEvent{
				EventID: fmt.Sprintf("ab2_%d", i), EventType: "CompetitorFailed", AgentID: "subj", OtherAgentID: "rival",
				RelRivalry: 0.75, Importance: 0.70, WorldTime: 37000,
			}, tr, needs.DefaultState(), nil, 1)
			shame[i] = epIntensity(st, "Shame")
			guilt[i] = epIntensity(st, "Guilt")
			confCnt[i] = float64(len(st.Conflicts))
			selfDelta[i] = math.Abs(st.SelfConcept.Dimensions["WorkCompetence"].Actual - before)
		}
		res = append(res, GroupResult{GroupName: tog, Samples: samples, Metrics: map[string]MetricStats{
			"shame": computeStats(shame), "guilt": computeStats(guilt), "conflicts": computeStats(confCnt), "self_change": computeStats(selfDelta),
		}})
	}
	return ScenarioReport{Scenario: "ablation", Hypothesis: "逐项关闭各心理机制以验证其对情绪、冲突与自我学习的独立贡献", Samples: samples, Seed: seed, Groups: res}
}

type psychologyStatsAlias = MetricStats

func writeScenarioCSV(path string, rep ScenarioReport) {
	f, err := os.Create(path)
	if err != nil {
		return
	}
	defer f.Close()
	w := csv.NewWriter(f)
	_ = w.Write([]string{"group", "metric", "samples", "mean", "median", "std_dev", "min", "max"})
	for _, g := range rep.Groups {
		var keys []string
		for k := range g.Metrics {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			m := g.Metrics[k]
			_ = w.Write([]string{
				g.GroupName, k, fmt.Sprintf("%d", g.Samples),
				fmt.Sprintf("%.4f", m.Mean), fmt.Sprintf("%.4f", m.Median),
				fmt.Sprintf("%.4f", m.StdDev), fmt.Sprintf("%.4f", m.Min), fmt.Sprintf("%.4f", m.Max),
			})
		}
	}
	w.Flush()
}
