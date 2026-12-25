package psychsexualadapter

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
)

// WriteReports writes all 9 required psychsexual experiment report files into <baseOutDir>/psychsexual/.
func (m *RuntimeManager) WriteReports(baseOutDir string) (string, error) {
	outDir := filepath.Join(baseOutDir, "psychsexual")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", fmt.Errorf("mkdir %s: %w", outDir, err)
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	// 1. profiles.json
	type profileEntry struct {
		AgentID     string `json:"agent_id"`
		TraitSource string `json:"trait_source"`
		Traits      any    `json:"traits"`
	}
	ids := make([]string, 0, len(m.Agents))
	for id := range m.Agents {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	profiles := make([]profileEntry, 0, len(ids))
	for _, id := range ids {
		ar := m.Agents[id]
		profiles = append(profiles, profileEntry{
			AgentID:     id,
			TraitSource: ar.TraitSource,
			Traits:      ar.Traits,
		})
	}
	if err := writeJSON(filepath.Join(outDir, "profiles.json"), profiles); err != nil {
		return "", err
	}

	// 2. daily_states.csv
	if err := writeDailyStatesCSV(filepath.Join(outDir, "daily_states.csv"), m.DailyRows); err != nil {
		return "", err
	}

	// 3. state_transitions.jsonl
	if err := writeJSONL(filepath.Join(outDir, "state_transitions.jsonl"), m.Telemetry.StateTransitions()); err != nil {
		return "", err
	}

	// 4. causal_trace.jsonl
	if err := writeJSONL(filepath.Join(outDir, "causal_trace.jsonl"), m.Telemetry.Recent()); err != nil {
		return "", err
	}

	// 5. drive_statistics.csv
	if err := writeKVCSV(filepath.Join(outDir, "drive_statistics.csv"), "metric", "count", map[string]int64{
		"drive_evaluation_count":   m.Stats.DriveEvaluationCount,
		"drive_activation_count":   m.Stats.DriveActivationCount,
		"threshold_crossing_count": m.Stats.ThresholdCrossingCount,
		"state_update_count":       m.Stats.StateUpdateCount,
		"stimulus_event_count":     m.Stats.StimulusEventCount,
		"duplicate_stimulus_count": m.Stats.DuplicateStimulusCount,
	}); err != nil {
		return "", err
	}

	// 6. block_statistics.csv
	if err := writeKVCSV(filepath.Join(outDir, "block_statistics.csv"), "block_reason", "count", m.Stats.BlockReasonDistribution); err != nil {
		return "", err
	}

	// 7. intent_statistics.csv
	if err := writeKVCSV(filepath.Join(outDir, "intent_statistics.csv"), "intent", "count", m.Stats.IntentDistribution); err != nil {
		return "", err
	}

	// 8. input_source_statistics.csv
	if err := writeKVCSV(filepath.Join(outDir, "input_source_statistics.csv"), "input_source", "count", m.Stats.InputSourceDistribution); err != nil {
		return "", err
	}

	// 9. summary.json
	if err := writeJSON(filepath.Join(outDir, "summary.json"), m.Stats); err != nil {
		return "", err
	}

	return outDir, nil
}

func writeJSON(path string, v any) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}

func writeJSONL(path string, items []CausalLogEntry) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	for _, it := range items {
		if err := enc.Encode(it); err != nil {
			return err
		}
	}
	return nil
}

func writeDailyStatesCSV(path string, rows []DailyStateRow) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()
	_ = w.Write([]string{"day", "world_time", "agent_id", "a_phys", "c1", "e_ctrl", "a_free", "refractory_sec", "cooldown_sec", "last_intent", "active_targets"})
	for _, r := range rows {
		_ = w.Write([]string{
			strconv.Itoa(r.Day),
			strconv.FormatInt(r.WorldTime, 10),
			r.AgentID,
			fmt.Sprintf("%.4f", r.APhys),
			fmt.Sprintf("%.4f", r.C1),
			fmt.Sprintf("%.4f", r.ECtrl),
			fmt.Sprintf("%.4f", r.AFree),
			fmt.Sprintf("%.1f", r.Refractory),
			fmt.Sprintf("%.1f", r.Cooldown),
			r.LastIntent,
			strconv.Itoa(r.ActiveTargets),
		})
	}
	return nil
}

func writeKVCSV(path, kCol, vCol string, m map[string]int64) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()
	_ = w.Write([]string{kCol, vCol})
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		_ = w.Write([]string{k, strconv.FormatInt(m[k], 10)})
	}
	return nil
}
