// Run from engine. One cumulative JSON record per seed and checkpoint.
package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/courtship"
	"between-mountains/engine/internal/event"
)

func main() {
	seed := flag.Int64("seed", 35104, "first seed")
	count := flag.Int("count", 1, "consecutive seeds")
	days := flag.Int("days", 365, "simulation days")
	step := flag.Int("step", 300, "seconds per tick, divisor of 86400")
	outDir := flag.String("out-dir", "", "optional directory to write Phase 3.6B-1 experiment CSV/JSONL/MD reports")
	flag.Parse()
	if *step <= 0 || *step >= 600 || 86400%*step != 0 || *days <= 0 || *count <= 0 {
		panic("invalid simulation parameters")
	}

	var sumFile, tlFile *os.File
	var pairRows [][]string
	var actRows [][]string
	var utilRows [][]string
	var rejRows [][]string
	var failRows [][]string
	var distRows [][]string

	if *outDir != "" {
		if err := os.MkdirAll(*outDir, 0o755); err != nil {
			panic(err)
		}
		var err error
		sumFile, err = os.Create(filepath.Join(*outDir, "simulation_summary.jsonl"))
		if err != nil {
			panic(err)
		}
		defer sumFile.Close()
		tlFile, err = os.Create(filepath.Join(*outDir, "pair_timeline.jsonl"))
		if err != nil {
			panic(err)
		}
		defer tlFile.Close()
	}

	for i := 0; i < *count; i++ {
		cfg, err := config.LoadAll("..")
		if err != nil {
			panic(err)
		}
		cfg.World.World.Seed = *seed + int64(i)
		e, err := app.NewEngine(cfg, nil, true)
		if err != nil {
			panic(err)
		}
		counts := map[string]int{}
		e.Bus.Subscribe(func(ev event.Event) {
			switch ev.EventType {
			case event.ConflictStarted, event.PromiseBroken, event.ConversationEnded, event.InvitationRejected:
				counts[string(ev.EventType)]++
			}
			if mr, ok := ev.Payload["missed_reason"].(string); ok {
				counts["missed_"+mr]++
			}
			if stage, ok := ev.Payload["courtship_stage"].(string); ok {
				counts[stage]++
			}
		})
		for day := 1; day <= *days; day++ {
			for t := 0; t < 86400; t += *step {
				e.StepSim(float64(*step))
			}
			if day != 30 && day != 90 && day != 180 && day != *days {
				continue
			}
			var neg, negTrust, sat, degraded, terminated, n int
			var aff, rom, interest float64
			var affVals, trustVals []float64
			for _, a := range e.AgentOrder {
				for _, b := range e.AgentOrder {
					if a == b {
						continue
					}
					r, _ := e.RelMgr.Get(a, b)
					n++
					aff += r.Affection
					affVals = append(affVals, r.Affection)
					trustVals = append(trustVals, r.Trust)
					if r.Affection < 0 {
						neg++
					}
					if r.Trust < 0 {
						negTrust++
					}
					if r.Affection >= 90 {
						sat++
					}
					if r.Degraded {
						degraded++
					}
					if r.Terminated {
						terminated++
					}
					if s, ok := e.AttrGraph.GetAttraction(a, b); ok && s.Dimensions["Romantic"] != nil {
						rom = max(rom, s.Dimensions["Romantic"].Current)
					}
					if s, ok := e.Courtship.GetState(a, b); ok {
						interest = max(interest, s.Motivation.RomanticInterest)
					}
				}
			}
			sort.Float64s(affVals)
			sort.Float64s(trustVals)
			p50 := func(s []float64) float64 {
				if len(s) == 0 {
					return 0
				}
				return s[len(s)/2]
			}
			p90 := func(s []float64) float64 {
				if len(s) == 0 {
					return 0
				}
				return s[(len(s)*9)/10]
			}
			rec := map[string]any{
				"seed":         e.Seed,
				"day":          day,
				"step":         *step,
				"pairs":        n,
				"mean":         aff / float64(n),
				"aff_p50":      p50(affVals),
				"aff_p90":      p90(affVals),
				"trust_p50":    p50(trustVals),
				"trust_p90":    p90(trustVals),
				"negative":     neg,
				"neg_trust":    negTrust,
				"saturated":    sat,
				"degraded":     degraded,
				"terminated":   terminated,
				"max_romantic": rom,
				"max_interest": interest,
				"events":       counts,
				"courtship":    e.Courtship.Stats(),
				"conflict":     e.Conflict.Stats(),
				"planning":     e.Planning.Stats(),
				"groups":       e.Groups.Stats(),
				"action_stats": e.Courtship.ActionStats(),
			}
			if err := json.NewEncoder(os.Stdout).Encode(rec); err != nil {
				panic(err)
			}
			if sumFile != nil {
				_ = json.NewEncoder(sumFile).Encode(rec)
			}
		}

		if *outDir != "" {
			for _, a := range e.AgentOrder {
				for _, st := range e.Courtship.ForActor(a) {
					pairRows = append(pairRows, []string{
						fmt.Sprintf("%d", e.Seed), st.ActorID, st.TargetID,
						fmt.Sprintf("%.3f", st.Motivation.RomanticInterest),
						fmt.Sprintf("%.3f", st.Motivation.CourtshipIntent),
						fmt.Sprintf("%.3f", st.Motivation.RelationshipReadiness),
						fmt.Sprintf("%.3f", st.Motivation.CommitmentReadiness),
						fmt.Sprintf("%.3f", st.PerceivedReciprocity),
						string(st.PursuitState), string(st.ExpressionState), string(st.ProposalState),
						st.LastNoActionReason,
					})
					if tlFile != nil && len(st.Timeline) > 0 {
						_ = json.NewEncoder(tlFile).Encode(map[string]any{
							"seed": e.Seed, "actor": st.ActorID, "target": st.TargetID, "timeline": st.Timeline,
						})
					}
				}
			}
			astats := e.Courtship.ActionStats()
			var acts []string
			for k := range astats {
				acts = append(acts, string(k))
			}
			sort.Strings(acts)
			for _, ak := range acts {
				lc := astats[courtship.RomanticActionType(ak)]
				actRows = append(actRows, []string{
					fmt.Sprintf("%d", e.Seed), ak,
					fmt.Sprintf("%d", lc.Evaluated), fmt.Sprintf("%d", lc.Selected),
					fmt.Sprintf("%d", lc.Started), fmt.Sprintf("%d", lc.Completed),
					fmt.Sprintf("%d", lc.Failed), fmt.Sprintf("%d", lc.Cancelled), fmt.Sprintf("%d", lc.Blocked),
				})
			}
			for _, tr := range e.Courtship.DecisionTraces("", "", 200) {
				utilRows = append(utilRows, []string{
					fmt.Sprintf("%d", e.Seed), tr.DecisionID, tr.ActorID, tr.TargetID,
					string(tr.SelectedAction), fmt.Sprintf("%.3f", tr.ExpectedRewards),
					fmt.Sprintf("%.3f", tr.ExpectedCosts), fmt.Sprintf("%.3f", tr.FinalUtility),
					tr.NoActionReason,
				})
				if tr.NoActionReason != "" {
					failRows = append(failRows, []string{fmt.Sprintf("%d", e.Seed), tr.ActorID, tr.TargetID, tr.NoActionReason})
				}
			}
			cs := e.Courtship.Stats()
			rejRows = append(rejRows, []string{
				fmt.Sprintf("%d", e.Seed), fmt.Sprintf("%d", cs.InvitationsDeclined),
				fmt.Sprintf("%d", cs.PostRejectionViolations),
			})
			distRows = append(distRows, []string{
				fmt.Sprintf("%d", e.Seed), fmt.Sprintf("%d", *days),
				fmt.Sprintf("%d", cs.ActiveRomanticInterests),
				fmt.Sprintf("%d", cs.ProactiveApproaches),
				fmt.Sprintf("%d", cs.IndirectExpressions),
				fmt.Sprintf("%d", cs.DirectExpressions),
				fmt.Sprintf("%d", cs.ConfirmedRelationships),
			})
		}
	}

	if *outDir != "" {
		writeCSV(filepath.Join(*outDir, "pair_statistics.csv"), []string{"Seed", "Actor", "Target", "Interest", "Intent", "Readiness", "CommitReadiness", "PerceivedRecip", "Pursuit", "Expression", "Proposal", "NoActionReason"}, pairRows)
		writeCSV(filepath.Join(*outDir, "romantic_action_statistics.csv"), []string{"Seed", "Action", "Evaluated", "Selected", "Started", "Completed", "Failed", "Cancelled", "Blocked"}, actRows)
		writeCSV(filepath.Join(*outDir, "action_utility_statistics.csv"), []string{"Seed", "DecisionID", "Actor", "Target", "Selected", "ExpectedRewards", "ExpectedCosts", "FinalUtility", "NoActionReason"}, utilRows)
		writeCSV(filepath.Join(*outDir, "rejection_statistics.csv"), []string{"Seed", "InvitationsDeclined", "PostRejectionViolations"}, rejRows)
		writeCSV(filepath.Join(*outDir, "transition_failure_statistics.csv"), []string{"Seed", "Actor", "Target", "NoActionReason"}, failRows)
		writeCSV(filepath.Join(*outDir, "relationship_distribution.csv"), []string{"Seed", "Days", "ActiveInterests", "ProactiveApproaches", "IndirectExpressions", "DirectExpressions", "ConfirmedRelationships"}, distRows)
		_ = os.WriteFile(filepath.Join(*outDir, "experiment_report.md"), []byte(fmt.Sprintf(
			"# Phase 3.6B-1 SocialCheck Experiment Report\n\n- Seeds: %d..%d (count=%d)\n- Days: %d, Step: %ds\n- Generated CSV/JSONL files in `%s`.\n",
			*seed, *seed+int64(*count-1), *count, *days, *step, *outDir,
		)), 0o644)
	}
}

func writeCSV(path string, header []string, rows [][]string) {
	f, err := os.Create(path)
	if err != nil {
		return
	}
	defer f.Close()
	w := csv.NewWriter(f)
	_ = w.Write(header)
	for _, r := range rows {
		_ = w.Write(r)
	}
	w.Flush()
}
