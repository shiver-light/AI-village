package app

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"between-mountains/engine/internal/relationship"
)

type ExperimentSummary struct {
	Seed               int64                     `json:"seed"`
	Days               int                       `json:"days"`
	TotalEvents        int64                     `json:"total_events"`
	TotalInteractions  int                       `json:"total_interactions"`
	FirstMeetings      int                       `json:"first_meetings"`
	PositiveEvents     int                       `json:"positive_events"`
	NegativeEvents     int                       `json:"negative_events"`
	Rejections         int                       `json:"rejections"`
	BrokenPromises     int                       `json:"broken_promises"`
	RelationshipDeltas int                       `json:"relationship_deltas"`
	NetworkStats       relationship.NetworkStats `json:"network_stats"`
	PathFailures       int64                     `json:"path_failures"`
	OutOfBounds        int                       `json:"out_of_bounds"`
	OnWaterOrWall      int                       `json:"on_water_or_wall"`
	ValueOutOfRange    int                       `json:"value_out_of_range"`
	AgentSummaries     []map[string]any          `json:"agent_summaries"`
}

func (e *Engine) RunSocialExperiment(days int, outDir string) (ExperimentSummary, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return ExperimentSummary{}, err
	}

	stepSec := 10.0
	totalSteps := int(float64(days*86400) / stepSec)
	oob, wall, valErr := 0, 0, 0

	var dailyRows [][]string
	dailyRows = append(dailyRows, []string{"day", "known_pairs", "friend_edges", "mutual_friend_pairs", "one_sided_affection", "conflict_edges", "avg_familiarity", "avg_trust", "network_density", "total_events"})

	lastDay := e.Clock.Day()
	for i := 0; i < totalSteps; i++ {
		e.StepSim(stepSec)
		if i%60 == 0 {
			e.mu.RLock()
			for _, ag := range e.Agents {
				gp := ag.GridPos()
				if !e.Map.InBounds(gp.X, gp.Y) {
					oob++
				} else if !ag.Indoors && !e.Map.IsWalkable(gp.X, gp.Y) {
					wall++
				}
				if ag.Needs.Hunger < 0 || ag.Needs.Hunger > 1 || ag.Needs.Energy < 0 || ag.Needs.Energy > 1 {
					valErr++
				}
			}
			e.mu.RUnlock()
		}
		if e.Clock.Day() != lastDay {
			ns := e.RelMgr.ComputeNetworkStats(e.AgentOrder)
			dailyRows = append(dailyRows, []string{
				fmt.Sprintf("%d", lastDay),
				fmt.Sprintf("%d", ns.KnownPairs),
				fmt.Sprintf("%d", ns.FriendEdges),
				fmt.Sprintf("%d", ns.MutualFriendPairs),
				fmt.Sprintf("%d", ns.OneSidedAffection),
				fmt.Sprintf("%d", ns.ConflictEdges),
				fmt.Sprintf("%.2f", ns.AvgFamiliarity),
				fmt.Sprintf("%.2f", ns.AvgTrust),
				fmt.Sprintf("%.3f", ns.NetworkDensity),
				fmt.Sprintf("%d", e.Bus.Sequence()),
			})
			lastDay = e.Clock.Day()
		}
	}

	e.mu.RLock()
	defer e.mu.RUnlock()

	ns := e.RelMgr.ComputeNetworkStats(e.AgentOrder)
	histInts := e.IntMgr.RecentHistory(500)
	allEvs := e.Bus.Recent(1000)

	firstMeetings, posEvs, negEvs, rejs, broken := 0, 0, 0, 0, 0
	for _, ev := range allEvs {
		switch ev.EventType {
		case "FirstMeeting":
			firstMeetings++
		case "InvitationRejected":
			rejs++
		case "PromiseBroken":
			broken++
		case "ConflictStarted":
			negEvs++
		case "ConversationEnded", "HelpOffered", "SharedActivity", "ApologyAccepted", "PromiseFulfilled":
			posEvs++
		}
	}

	var agSummaries []map[string]any
	var agentRows [][]string
	agentRows = append(agentRows, []string{"id", "name", "occupation", "known_count", "initiated_count", "invited_count", "rejected_count", "helped_count", "help_received_count", "social_hours", "avg_loneliness", "best_friend", "most_trusted"})
	for _, id := range e.AgentOrder {
		ag := e.Agents[id]
		rels := e.RelMgr.ForAgent(id)
		known := 0
		bestID, bestAff := "", -999.0
		trustID, bestTrust := "", -999.0
		for _, r := range rels {
			if r.FirstMetAt > 0 {
				known++
			}
			if r.FirstMetAt > 0 && r.Affection > bestAff {
				bestAff = r.Affection
				bestID = r.TargetID
			}
			if r.FirstMetAt > 0 && r.Trust > bestTrust {
				bestTrust = r.Trust
				trustID = r.TargetID
			}
		}
		avgLon := 0.0
		if ag.Stats.LonelinessSamples > 0 {
			avgLon = math.Round((ag.Stats.LonelinessSum/float64(ag.Stats.LonelinessSamples))*1000) / 1000
		}
		socHours := math.Round((float64(ag.Stats.SocialSeconds)/3600.0)*100) / 100
		agSummaries = append(agSummaries, map[string]any{
			"id":                  ag.ID,
			"name":                ag.Name,
			"known_count":         known,
			"initiated_count":     ag.Stats.InitiatedCount,
			"invited_count":       ag.Stats.InvitedCount,
			"rejected_count":      ag.Stats.RejectedCount,
			"helped_count":        ag.Stats.HelpedCount,
			"help_received_count": ag.Stats.HelpReceivedCount,
			"social_hours":        socHours,
			"avg_loneliness":      avgLon,
			"best_friend":         bestID,
			"most_trusted":        trustID,
		})
		agentRows = append(agentRows, []string{
			ag.ID, ag.Name, ag.Occupation,
			fmt.Sprintf("%d", known),
			fmt.Sprintf("%d", ag.Stats.InitiatedCount),
			fmt.Sprintf("%d", ag.Stats.InvitedCount),
			fmt.Sprintf("%d", ag.Stats.RejectedCount),
			fmt.Sprintf("%d", ag.Stats.HelpedCount),
			fmt.Sprintf("%d", ag.Stats.HelpReceivedCount),
			fmt.Sprintf("%.2f", socHours),
			fmt.Sprintf("%.3f", avgLon),
			bestID, trustID,
		})
	}

	sum := ExperimentSummary{
		Seed:               e.Seed,
		Days:               days,
		TotalEvents:        e.Bus.Sequence(),
		TotalInteractions:  len(histInts),
		FirstMeetings:      firstMeetings,
		PositiveEvents:     posEvs,
		NegativeEvents:     negEvs,
		Rejections:         rejs,
		BrokenPromises:     broken,
		RelationshipDeltas: e.RelMgr.TotalChangesCount(),
		NetworkStats:       ns,
		PathFailures:       e.PathFails,
		OutOfBounds:        oob,
		OnWaterOrWall:      wall,
		ValueOutOfRange:    valErr,
		AgentSummaries:     agSummaries,
	}

	// Write summary.json
	rawJSON, _ := json.MarshalIndent(sum, "", "  ")
	if err := os.WriteFile(filepath.Join(outDir, "summary.json"), rawJSON, 0o644); err != nil {
		return sum, err
	}

	// Write summary.md
	md := fmt.Sprintf("# Social Simulation Report (Seed=%d, Days=%d)\n\n- Total Events: %d\n- Total Interactions: %d\n- Known Pairs: %d / 66\n- Friend Edges: %d (Mutual: %d)\n- One-Sided Affection: %d\n- Conflict Edges: %d\n- Network Density: %.3f\n- Avg Familiarity: %.2f\n- Avg Trust: %.2f\n- Clusters: %v\n- Integrity: path_failures=%d, oob=%d, wall=%d, range_err=%d\n",
		sum.Seed, sum.Days, sum.TotalEvents, sum.TotalInteractions, ns.KnownPairs, ns.FriendEdges, ns.MutualFriendPairs, ns.OneSidedAffection, ns.ConflictEdges, ns.NetworkDensity, ns.AvgFamiliarity, ns.AvgTrust, ns.Clusters, sum.PathFailures, sum.OutOfBounds, sum.OnWaterOrWall, sum.ValueOutOfRange)
	_ = os.WriteFile(filepath.Join(outDir, "summary.md"), []byte(md), 0o644)

	// Write CSVs
	writeCSV(filepath.Join(outDir, "agents.csv"), agentRows)
	writeCSV(filepath.Join(outDir, "daily_statistics.csv"), dailyRows)

	relRows := [][]string{{"source_id", "target_id", "affection", "trust", "respect", "attraction", "dependence", "jealousy", "fear", "guilt", "familiarity", "interest", "interactions", "labels"}}
	for _, r := range e.RelMgr.All() {
		if r.FirstMetAt == 0 {
			continue
		}
		relRows = append(relRows, []string{
			r.SourceID, r.TargetID,
			fmt.Sprintf("%.2f", r.Affection), fmt.Sprintf("%.2f", r.Trust), fmt.Sprintf("%.2f", r.Respect),
			fmt.Sprintf("%.2f", r.Attraction), fmt.Sprintf("%.2f", r.Dependence), fmt.Sprintf("%.2f", r.Jealousy),
			fmt.Sprintf("%.2f", r.Fear), fmt.Sprintf("%.2f", r.Guilt), fmt.Sprintf("%.2f", r.Familiarity),
			fmt.Sprintf("%.2f", r.Interest), fmt.Sprintf("%d", r.InteractionCount), strings.Join(r.Labels, "|"),
		})
	}
	writeCSV(filepath.Join(outDir, "relationships.csv"), relRows)

	histRows := [][]string{{"world_time", "event_id", "source_id", "target_id", "dimension", "old_value", "new_value", "delta", "reason"}}
	for _, d := range e.RelMgr.AllHistory() {
		histRows = append(histRows, []string{
			fmt.Sprintf("%d", d.WorldTime), d.EventID, d.SourceID, d.TargetID, d.Dimension,
			fmt.Sprintf("%.2f", d.OldValue), fmt.Sprintf("%.2f", d.NewValue), fmt.Sprintf("%.2f", d.Delta), d.Reason,
		})
	}
	writeCSV(filepath.Join(outDir, "relationship_history.csv"), histRows)

	intRows := [][]string{{"id", "type", "initiator_id", "participants", "location", "state", "turns", "start_time", "end_time"}}
	sort.Slice(histInts, func(i, j int) bool { return histInts[i].CreatedAt < histInts[j].CreatedAt })
	for _, in := range histInts {
		intRows = append(intRows, []string{
			in.ID, string(in.Type), in.InitiatorID, strings.Join(in.Participants, "|"),
			in.LocationID, string(in.State), fmt.Sprintf("%d", in.CurrentTurn),
			fmt.Sprintf("%d", in.StartTime), fmt.Sprintf("%d", in.EndTime),
		})
	}
	writeCSV(filepath.Join(outDir, "interactions.csv"), intRows)

	evRows := [][]string{{"event_id", "world_time", "type", "level", "actors", "summary"}}
	for _, ev := range allEvs {
		if ev.Level >= 2 {
			evRows = append(evRows, []string{
				ev.EventID, fmt.Sprintf("%d", ev.WorldTime), string(ev.EventType),
				fmt.Sprintf("%d", ev.Level), strings.Join(ev.ActorIDs, "|"), ev.Summary,
			})
		}
	}
	writeCSV(filepath.Join(outDir, "social_events.csv"), evRows)

	if e.PsychSexual != nil && e.PsychSexual.Enabled {
		if _, err := e.PsychSexual.WriteReports(outDir); err != nil {
			return sum, fmt.Errorf("write psychsexual reports: %w", err)
		}
	}

	return sum, nil
}

func writeCSV(path string, rows [][]string) {
	f, err := os.Create(path)
	if err != nil {
		return
	}
	defer f.Close()
	w := csv.NewWriter(f)
	_ = w.WriteAll(rows)
	w.Flush()
}
