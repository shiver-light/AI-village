package app

import (
	"fmt"

	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/interaction"
)

type PsychsexualFunnelReport struct {
	Preset            string           `json:"preset"`
	Days              int              `json:"days"`
	Seed              int64            `json:"seed"`
	IntentEvaluations int64            `json:"intent_evaluations"`
	CompetitionCount  int64            `json:"competition_count"`
	CompetitionWins   int64            `json:"competition_wins"`
	ExecutedProbes    int64            `json:"executed_probes"`
	ExecutedInitiates int64            `json:"executed_initiates"`
	ExecutedFantasies int64            `json:"executed_fantasies"`
	ExecutedWithdraws int64            `json:"executed_withdraws"`
	ActiveBlocked     int64            `json:"active_blocked"`
	ActiveRejected    int64            `json:"active_rejected"`
	FeedbackApplied   int64            `json:"feedback_applied"`
	PsychInteractions int              `json:"psych_interactions"`
	CompletedPsychInt int              `json:"completed_psych_interactions"`
	HomeVisits        int              `json:"home_visits"`
	WinRate           float64          `json:"win_rate"`
	ProbeToInitRate   float64          `json:"probe_to_init_rate"`
	FeedbackConvRate  float64          `json:"feedback_conv_rate"`
	BlockReasons      map[string]int64 `json:"block_reasons"`
}

func BuildPsychsexualFunnelReport(eng *Engine, preset string, days int) PsychsexualFunnelReport {
	st := eng.PsychSexual.Stats
	rep := PsychsexualFunnelReport{
		Preset:            preset,
		Days:              days,
		Seed:              eng.Seed,
		IntentEvaluations: st.IntentEvaluationCount,
		CompetitionCount:  st.CompetitionCount,
		CompetitionWins:   st.CompetitionWins,
		ExecutedProbes:    st.ExecutedProbeCount,
		ExecutedInitiates: st.ExecutedInitiateCount,
		ExecutedFantasies: st.ExecutedFantasyCount,
		ExecutedWithdraws: st.ExecutedWithdrawCount,
		ActiveBlocked:     st.ActiveBlockedCount,
		ActiveRejected:    st.ActiveRejectedCount,
		FeedbackApplied:   st.FeedbackAppliedCount,
		BlockReasons:      make(map[string]int64),
	}
	for k, v := range st.BlockReasonDistribution {
		rep.BlockReasons[k] = v
	}
	if st.CompetitionCount > st.CompetitionWins {
		rep.BlockReasons["CompetitionLost"] = st.CompetitionCount - st.CompetitionWins
	}
	if st.ActiveBlockedCount > 0 {
		rep.BlockReasons["EnvBlocked"] = st.ActiveBlockedCount
	}
	if st.ActiveRejectedCount > 0 {
		rep.BlockReasons["TargetRejected"] = st.ActiveRejectedCount
	}
	if st.CompetitionCount > 0 {
		rep.WinRate = float64(st.CompetitionWins) / float64(st.CompetitionCount)
	}
	if st.ExecutedProbeCount > 0 {
		rep.ProbeToInitRate = float64(st.ExecutedInitiateCount) / float64(st.ExecutedProbeCount)
	}
	if st.CompetitionWins > 0 {
		rep.FeedbackConvRate = float64(st.FeedbackAppliedCount) / float64(st.CompetitionWins)
	}
	for _, in := range eng.IntMgr.RecentHistory(500) {
		if in.Type == interaction.TypePsychProbe || in.Type == interaction.TypePsychIntimacy {
			rep.PsychInteractions++
			if in.State == interaction.StateCompleted {
				rep.CompletedPsychInt++
			}
		}
	}
	for _, id := range eng.AgentOrder {
		for _, h := range eng.Agents[id].History {
			if h.Action == behavior.ActionVisitHome {
				rep.HomeVisits++
			}
		}
	}
	return rep
}

func (r PsychsexualFunnelReport) SummaryLine() string {
	return fmt.Sprintf("[%s | %dd] Comp=%d Wins=%d(%.1f%%) Probe=%d Init=%d Fan=%d Withd=%d PsychInts=%d(Done=%d) Visits=%d Blk=%d Rej=%d Fb=%d | Reasons=%v",
		r.Preset, r.Days, r.CompetitionCount, r.CompetitionWins, r.WinRate*100,
		r.ExecutedProbes, r.ExecutedInitiates, r.ExecutedFantasies, r.ExecutedWithdraws,
		r.PsychInteractions, r.CompletedPsychInt, r.HomeVisits,
		r.ActiveBlocked, r.ActiveRejected, r.FeedbackApplied, r.BlockReasons)
}
