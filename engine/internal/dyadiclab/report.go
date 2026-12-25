package dyadiclab

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

// Manifest records metadata about a simulation run.
type Manifest struct {
	Scenario    string `json:"scenario"`
	Mode        string `json:"mode"`
	Seed        int64  `json:"seed"`
	Days        int    `json:"days"`
	StepsPerDay int    `json:"steps_per_day"`
	TotalSteps  int    `json:"total_steps"`
	GeneratedAt string `json:"generated_at"`
}

// SummaryReport summarizes the final state of both agents and key metrics.
type SummaryReport struct {
	Scenario       string             `json:"scenario"`
	Seed           int64              `json:"seed"`
	Days           int                `json:"days"`
	StepsPerDay    int                `json:"steps_per_day"`
	AgentA         AgentSummary       `json:"agent_a"`
	AgentB         AgentSummary       `json:"agent_b"`
	Metrics        *Metrics           `json:"metrics"`
	FinalStatus    RelationshipStatus `json:"final_status"`
}

type AgentSummary struct {
	ID                 string             `json:"id"`
	Status             RelationshipStatus `json:"status"`
	RomanticAttraction float64            `json:"romantic_attraction"`
	SexualAttraction   float64            `json:"sexual_attraction"`
	Intimacy           float64            `json:"intimacy"`
	Trust              float64            `json:"trust"`
	Attachment         float64            `json:"attachment"`
	Commitment         float64            `json:"commitment"`
	ExpectedPositive   float64            `json:"expected_positive_response"`
	PerceivedRisk      float64            `json:"perceived_rejection_risk"`
}

// WriteReports writes manifest.json, decisions.jsonl, events.jsonl, states.csv,
// metrics.json, and summary.json to <baseDir>/<scenario>/<seed>/.
func WriteReports(eng *Engine, baseDir string) (string, error) {
	outDir := filepath.Join(baseDir, eng.Config.Name, fmt.Sprintf("%d", eng.Config.Seed))
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", fmt.Errorf("create report dir %s: %w", outDir, err)
	}

	manifest := Manifest{
		Scenario:    eng.Config.Name,
		Mode:        eng.Config.Mode,
		Seed:        eng.Config.Seed,
		Days:        eng.Config.Days,
		StepsPerDay: eng.Config.StepsPerDay,
		TotalSteps:  eng.StepNum,
		GeneratedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if err := writeJSONFile(filepath.Join(outDir, "manifest.json"), manifest); err != nil {
		return "", err
	}

	if err := writeJSONLFile(filepath.Join(outDir, "decisions.jsonl"), eng.DecisionLogs); err != nil {
		return "", err
	}

	if err := writeJSONLFile(filepath.Join(outDir, "events.jsonl"), eng.Events); err != nil {
		return "", err
	}

	if err := writeStatesCSV(filepath.Join(outDir, "states.csv"), eng.StateRows); err != nil {
		return "", err
	}

	if err := writeJSONFile(filepath.Join(outDir, "metrics.json"), eng.Metrics); err != nil {
		return "", err
	}

	summary := BuildSummaryReport(eng)
	if err := writeJSONFile(filepath.Join(outDir, "summary.json"), summary); err != nil {
		return "", err
	}

	return outDir, nil
}

func BuildSummaryReport(eng *Engine) SummaryReport {
	a := eng.Agents[0]
	b := eng.Agents[1]
	return SummaryReport{
		Scenario:    eng.Config.Name,
		Seed:        eng.Config.Seed,
		Days:        eng.Config.Days,
		StepsPerDay: eng.Config.StepsPerDay,
		AgentA: AgentSummary{
			ID:                 a.ID,
			Status:             a.Status,
			RomanticAttraction: a.Psych.Relation.RomanticAttraction,
			SexualAttraction:   a.Psych.Relation.SexualAttraction,
			Intimacy:           a.Psych.Relation.Intimacy,
			Trust:              a.Psych.Relation.Trust,
			Attachment:         a.Psych.Relation.Attachment,
			Commitment:         a.Psych.Relation.Commitment,
			ExpectedPositive:   a.Psych.Predictions.ExpectedPositiveResponse,
			PerceivedRisk:      a.Psych.Predictions.PerceivedRejectionRisk,
		},
		AgentB: AgentSummary{
			ID:                 b.ID,
			Status:             b.Status,
			RomanticAttraction: b.Psych.Relation.RomanticAttraction,
			SexualAttraction:   b.Psych.Relation.SexualAttraction,
			Intimacy:           b.Psych.Relation.Intimacy,
			Trust:              b.Psych.Relation.Trust,
			Attachment:         b.Psych.Relation.Attachment,
			Commitment:         b.Psych.Relation.Commitment,
			ExpectedPositive:   b.Psych.Predictions.ExpectedPositiveResponse,
			PerceivedRisk:      b.Psych.Predictions.PerceivedRejectionRisk,
		},
		Metrics:     eng.Metrics,
		FinalStatus: a.Status,
	}
}

func writeJSONFile(path string, v interface{}) error {
	raw, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, raw, 0o644)
}

func writeJSONLFile[T any](path string, items []T) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	enc := json.NewEncoder(f)
	for _, item := range items {
		if err := enc.Encode(item); err != nil {
			return err
		}
	}
	return nil
}

func writeStatesCSV(path string, rows []StateSnapshotRow) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	w := csv.NewWriter(f)
	defer w.Flush()

	header := []string{
		"step", "day", "slot", "agent_id", "status",
		"romantic_attraction", "sexual_attraction", "intimacy", "trust", "attachment", "commitment",
		"romantic_need", "sexual_need", "intimacy_need", "security_need", "autonomy_need",
		"expected_positive_response", "perceived_rejection_risk",
	}
	if err := w.Write(header); err != nil {
		return err
	}
	fmtF := func(v float64) string { return strconv.FormatFloat(v, 'f', 6, 64) }
	for _, r := range rows {
		rec := []string{
			strconv.Itoa(r.Step),
			strconv.Itoa(r.Day),
			strconv.Itoa(r.Slot),
			r.AgentID,
			string(r.Status),
			fmtF(r.RomanticAttraction),
			fmtF(r.SexualAttraction),
			fmtF(r.Intimacy),
			fmtF(r.Trust),
			fmtF(r.Attachment),
			fmtF(r.Commitment),
			fmtF(r.RomanticNeed),
			fmtF(r.SexualNeed),
			fmtF(r.IntimacyNeed),
			fmtF(r.SecurityNeed),
			fmtF(r.AutonomyNeed),
			fmtF(r.ExpectedPositiveResponse),
			fmtF(r.PerceivedRejectionRisk),
		}
		if err := w.Write(rec); err != nil {
			return err
		}
	}
	return nil
}
