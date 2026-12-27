package app

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/motivation"
	"between-mountains/engine/internal/relcognition"
	"gopkg.in/yaml.v3"
)

type AgentValidationStats struct {
	ID                  string             `json:"id"`
	Name                string             `json:"name"`
	TotalActions        int                `json:"total_actions"`
	ActionCounts        map[string]int     `json:"action_counts"`
	ModuleTimeSharePct  map[string]float64 `json:"module_time_share_pct"`
	MaxSameActionStreak int                `json:"max_same_action_streak"`
	FinalHunger         float64            `json:"final_hunger"`
	FinalEnergy         float64            `json:"final_energy"`
	FinalSocial         float64            `json:"final_social"`
	PsychSnapshot       map[string]any     `json:"psych_snapshot,omitempty"`
	ConfirmedPartner    string             `json:"confirmed_partner"`
	LivingModes         []string           `json:"living_modes,omitempty"`
	FriendCount         int                `json:"friend_count"`
}

type ValidationSummary struct {
	Scenario          string                 `json:"scenario"`
	Days              int                    `json:"days"`
	Seed              int64                  `json:"seed"`
	Preset            string                 `json:"preset"`
	TotalEvents       int64                  `json:"total_events"`
	TotalActions      int                    `json:"total_actions"`
	TotalInteractions int                    `json:"total_interactions"`
	PsychInteractions int                    `json:"psych_interactions"`
	HomeVisits        int                    `json:"home_visits"`
	VisitAccepts      int                    `json:"visit_accepts"`
	VisitRejects      int                    `json:"visit_rejects"`
	VisitAbsent       int                    `json:"visit_absent"`
	PrivateSessions   int                    `json:"private_sessions"`
	LivingTransitions int                    `json:"living_transitions"`
	Anomalies         []string               `json:"anomalies"`
	ModuleSnapshot    map[string]any         `json:"module_snapshot"`
	Agents            []AgentValidationStats `json:"agents"`
}

func BuildEngineForScenario(rootDir string, agentLimit int, seed int64, preset string) (*Engine, error) {
	cfg, err := config.LoadAll(rootDir)
	if err != nil {
		return nil, err
	}
	rawChars, err := os.ReadFile(filepath.Join(rootDir, "configs", "characters_evo_12.yaml"))
	if err != nil {
		return nil, err
	}
	var cf config.CharactersFile
	if err := yaml.Unmarshal(rawChars, &cf); err != nil {
		return nil, err
	}
	if agentLimit > 0 && agentLimit < len(cf.Characters) {
		cf.Characters = cf.Characters[:agentLimit]
	}
	cfg.Characters = cf.Characters
	cfg.World.World.Population = len(cf.Characters)
	cfg.World.World.Seed = seed
	cfg.PsychSexual.PsychSexual.Enabled = true
	cfg.PsychSexual.PsychSexual.ShadowMode = false
	cfg.PsychSexual.PsychSexual.IntegrationMode = "active"

	eng, err := NewEngine(cfg, nil, true)
	if err != nil {
		return nil, err
	}
	if preset != "" {
		if err := eng.Motivation.ApplyPreset(preset); err != nil {
			return nil, err
		}
		switch preset {
		case "psychsexual_off":
			eng.PsychSexual.Enabled = false
			eng.PsychSexual.ShadowMode = false
		case "psychsexual_shadow":
			eng.PsychSexual.Enabled = true
			eng.PsychSexual.ShadowMode = true
			eng.PsychSexual.IntegrationMode = "shadow"
		}
	}
	return eng, nil
}

func AuditSimulation(eng *Engine, scenario string, days int, preset string) ValidationSummary {
	rep := eng.RunHeadlessDays(days)
	sum := ValidationSummary{
		Scenario:       scenario,
		Days:           days,
		Seed:           eng.Seed,
		Preset:         preset,
		TotalEvents:    rep.TotalEvents,
		ModuleSnapshot: eng.Motivation.Snapshot(),
	}

	if rep.OutOfBounds > 0 {
		sum.Anomalies = append(sum.Anomalies, fmt.Sprintf("OutOfBounds=%d", rep.OutOfBounds))
	}
	if rep.OnWaterOrWall > 0 {
		sum.Anomalies = append(sum.Anomalies, fmt.Sprintf("OnWaterOrWall=%d", rep.OnWaterOrWall))
	}
	if eng.PsychSexual != nil && eng.PsychSexual.Stats.StateRangeViolations > 0 {
		sum.Anomalies = append(sum.Anomalies, fmt.Sprintf("PsychStateRangeViolations=%d", eng.PsychSexual.Stats.StateRangeViolations))
	}

	allInts := append(eng.IntMgr.RecentHistory(500), eng.IntMgr.ActiveList()...)
	sum.TotalInteractions = len(allInts)
	for _, in := range allInts {
		if in.Type == interaction.TypePsychProbe || in.Type == interaction.TypePsychIntimacy {
			sum.PsychInteractions++
			// Verify adult age gate invariant on all executed psychsexual interactions
			for _, pid := range in.Participants {
				if ag := eng.Agents[pid]; ag != nil && eng.PsychSexual != nil && ag.Age < eng.PsychSexual.MinAdultAge {
					sum.Anomalies = append(sum.Anomalies, fmt.Sprintf("MinorInPsychInteraction:%s", pid))
				}
			}
		}
	}

	if eng.PrivateSpace != nil {
		logs := eng.PrivateSpace.RecentLogs(500)
		sum.HomeVisits = len(logs)
		for _, lg := range logs {
			switch lg.Outcome {
			case "accepted":
				sum.VisitAccepts++
			case "rejected", "revoked":
				sum.VisitRejects++
			case "owner_absent":
				sum.VisitAbsent++
			}
		}
		sum.PrivateSessions = len(eng.PrivateSpace.RecentSessions(500))
	}

	for _, id := range eng.AgentOrder {
		ag := eng.Agents[id]
		if ag == nil {
			continue
		}
		if math.IsNaN(ag.Needs.Hunger) || ag.Needs.Hunger < 0 || ag.Needs.Hunger > 1 ||
			math.IsNaN(ag.Needs.Energy) || ag.Needs.Energy < 0 || ag.Needs.Energy > 1 {
			sum.Anomalies = append(sum.Anomalies, fmt.Sprintf("NeedRangeViolation:%s", id))
		}

		actCounts := make(map[string]int)
		modCounts := make(map[string]int)
		streak, maxStreak := 0, 0
		var prevAct behavior.ActionType
		for _, h := range ag.History {
			actCounts[string(h.Action)]++
			mod := string(motivation.ClassifyAction(h.Action))
			modCounts[mod]++
			if h.Action == prevAct {
				streak++
			} else {
				streak = 1
				prevAct = h.Action
			}
			if streak > maxStreak {
				maxStreak = streak
			}
		}
		totalHist := len(ag.History)
		modPct := make(map[string]float64, len(modCounts))
		if totalHist > 0 {
			for m, cnt := range modCounts {
				modPct[m] = math.Round(float64(cnt)*10000.0/float64(totalHist)) / 100.0
			}
		}
		if maxStreak > 60 {
			sum.Anomalies = append(sum.Anomalies, fmt.Sprintf("ActionLoop(%s:%s=%d)", id, prevAct, maxStreak))
		}

		partnerName := "无伴侣"
		if eng.RelCog != nil {
			for _, pair := range eng.RelCog.AllPairsForAgent(id) {
				otherID := pair.AgentB
				if otherID == id {
					otherID = pair.AgentA
				}
				if dir, ok := eng.RelCog.GetDirection(id, otherID); ok && dir != nil && dir.Identity.HasRomantic(relcognition.RomanticPartner) {
					partnerName = eng.agentName(otherID)
					break
				}
			}
		}

		var livingModes []string
		if eng.Living != nil {
			for _, arr := range eng.Living.ForAgent(id) {
				sum.LivingTransitions += len(arr.History)
				livingModes = append(livingModes, fmt.Sprintf("%s:%s", arr.PairKey, arr.Mode))
			}
		}

		friends := 0
		if eng.RelMgr != nil {
			for _, r := range eng.RelMgr.ForAgent(id) {
				if r.Familiarity >= 45 && r.Affection >= 20 {
					friends++
				}
			}
		}

		var psSnap map[string]any
		if eng.PsychSexual != nil {
			if s, ok := eng.PsychSexual.GetAgentSnapshot(id); ok {
				psSnap = s
			}
		}

		sum.TotalActions += int(ag.Stats.ActionCount)
		sum.Agents = append(sum.Agents, AgentValidationStats{
			ID:                  id,
			Name:                ag.Name,
			TotalActions:        int(ag.Stats.ActionCount),
			ActionCounts:        actCounts,
			ModuleTimeSharePct:  modPct,
			MaxSameActionStreak: maxStreak,
			FinalHunger:         ag.Needs.Hunger,
			FinalEnergy:         ag.Needs.Energy,
			FinalSocial:         ag.Needs.Social,
			PsychSnapshot:       psSnap,
			ConfirmedPartner:    partnerName,
			LivingModes:         livingModes,
			FriendCount:         friends,
		})
	}
	sum.LivingTransitions /= 2
	return sum
}

func FormatValidationMarkdown(results []ValidationSummary) string {
	var b strings.Builder
	b.WriteString("# Phase 3.9 — World Simulation Validation Report\n\n")
	b.WriteString("| Scenario | Days | Preset | Events | Actions | Ints | PsychInts | HomeVisits (Acc/Rej/Abs) | Anomalies |\n")
	b.WriteString("| --- | ---: | --- | ---: | ---: | ---: | ---: | --- | --- |\n")
	for _, r := range results {
		anom := "None"
		if len(r.Anomalies) > 0 {
			anom = strings.Join(r.Anomalies, "; ")
		}
		b.WriteString(fmt.Sprintf("| %s | %d | %s | %d | %d | %d | %d | %d (%d/%d/%d) | %s |\n",
			r.Scenario, r.Days, r.Preset, r.TotalEvents, r.TotalActions, r.TotalInteractions, r.PsychInteractions,
			r.HomeVisits, r.VisitAccepts, r.VisitRejects, r.VisitAbsent, anom))
	}

	if len(results) > 0 {
		// Detailed per-agent breakdown for the longest full-world run
		last := results[0]
		for _, r := range results {
			if len(r.Agents) >= len(last.Agents) && r.Days >= last.Days && r.Preset == "all_active" {
				last = r
			}
		}
		b.WriteString(fmt.Sprintf("\n## Per-Agent Life Distribution & State (%s, %dd, %s)\n\n", last.Scenario, last.Days, last.Preset))
		for _, ag := range last.Agents {
			mods := make([]string, 0, len(ag.ModuleTimeSharePct))
			for k := range ag.ModuleTimeSharePct {
				mods = append(mods, k)
			}
			sort.Strings(mods)
			distParts := make([]string, 0, len(mods))
			for _, k := range mods {
				distParts = append(distParts, fmt.Sprintf("%s=%.1f%%", k, ag.ModuleTimeSharePct[k]))
			}
			sis1, sis2, stage := 0.0, 0.0, 0
			if ag.PsychSnapshot != nil {
				sis1, _ = ag.PsychSnapshot["sis1"].(float64)
				sis2, _ = ag.PsychSnapshot["sis2"].(float64)
				stage, _ = ag.PsychSnapshot["stage"].(int)
			}
			b.WriteString(fmt.Sprintf("- **%s (%s)**: Actions=%d, MaxStreak=%d, Partner=%s, Friends=%d, Stage=S%d (SIS1=%.2f, SIS2=%.2f) | %s\n",
				ag.Name, ag.ID, ag.TotalActions, ag.MaxSameActionStreak, ag.ConfirmedPartner, ag.FriendCount,
				stage, sis1, sis2, strings.Join(distParts, ", ")))
		}
	}
	return b.String()
}

func WriteValidationArtifacts(outDir string, results []ValidationSummary) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	md := FormatValidationMarkdown(results)
	if err := os.WriteFile(filepath.Join(outDir, "validation_report.md"), []byte(md), 0o644); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(results, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(outDir, "validation_metrics.json"), raw, 0o644)
}
