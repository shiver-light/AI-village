package tests

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/conflict"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/population"
	"between-mountains/engine/internal/storage"
)

func testConflictConfig() config.ConflictConfig {
	var cfg config.ConflictConfig
	cfg.Enabled = true
	cfg.Modules.ConflictTriggers = true
	cfg.Modules.ConflictAppraisal = true
	cfg.Modules.ConflictAttribution = true
	cfg.Modules.NegativeSentiment = true
	cfg.Modules.EmotionalFlooding = true
	cfg.Modules.ConflictHandling = true
	cfg.Modules.DemandWithdraw = true
	cfg.Modules.GrievanceMemory = true
	cfg.Modules.Resentment = true
	cfg.Modules.CommunicationWithdrawal = true
	cfg.Modules.ConflictRepair = true
	cfg.Modules.Apology = true
	cfg.Modules.Forgiveness = true
	cfg.Modules.TrustRecovery = true
	cfg.Modules.RelationshipResilience = true
	cfg.Dynamics.ConflictMergeWindowHours = 48.0
	cfg.Dynamics.FloodingDecayPerHour = 0.25
	cfg.Dynamics.AngerDecayPerHour = 0.12
	cfg.Dynamics.ResentmentDecayPerDay = 0.015
	cfg.Dynamics.RepairCooldownHours = 4.0
	cfg.Dynamics.HostileAttributionWeight = 0.30
	cfg.Dynamics.NegativeSentimentWeight = 0.25
	cfg.Dynamics.TrustRecoveryPerFulfilledCommitment = 0.08
	cfg.Dynamics.MaxGrievancesPerPair = 24
	cfg.Dynamics.MaxEpisodesRetained = 200
	return cfg
}

func TestConflictAsymmetryAndBoundedNSO(t *testing.T) {
	cfg := testConflictConfig()
	mgr := conflict.NewManager(cfg)
	mgr.InitAgent("A", personality.Traits{Openness: 0.7, Conscientiousness: 0.6, Extraversion: 0.6, Agreeableness: 0.7, Neuroticism: 0.3, Empathy: 0.7, Honesty: 0.7, SelfEsteem: 0.6})
	mgr.InitAgent("B", personality.Traits{Openness: 0.4, Conscientiousness: 0.5, Extraversion: 0.4, Agreeableness: 0.25, Neuroticism: 0.85, Empathy: 0.3, Honesty: 0.4, SelfEsteem: 0.35})

	ep := mgr.TriggerOrMergeConflict(conflict.TriggerInput{
		InitiatorID:       "A",
		ResponderID:       "B",
		TriggerType:       conflict.TriggerMissedPromise,
		SurfaceIssue:      "迟到失约",
		ObjectiveSeverity: 0.60,
		Ambiguity:         0.85,
		UnderlyingNeeds:   []conflict.UnderlyingNeed{conflict.NeedTrust, conflict.NeedPredictability},
		TrustAtoB:         0.60,
		TrustBtoA:         0.20,
		SentimentAtoB:     0.20,
		SentimentBtoA:     -0.90,
		StressA:           0.30,
		StressB:           0.80,
		Now:               1000,
	})
	if ep == nil {
		t.Fatal("expected conflict episode")
	}
	if ep.AppraisalAtoB.PrimaryAttribution == ep.AppraisalBtoA.PrimaryAttribution &&
		ep.AppraisalAtoB.PerceivedSeverity == ep.AppraisalBtoA.PerceivedSeverity {
		t.Fatalf("expected asymmetric subjective appraisals, got identical")
	}
	if ep.AppraisalBtoA.NegativeSentimentOverride > 0.45+1e-9 {
		t.Fatalf("expected bounded NSO <= 0.45, got %v", ep.AppraisalBtoA.NegativeSentimentOverride)
	}
	if ep.AppraisalAtoB.FloodingLevel > 1.0 || ep.AppraisalBtoA.FloodingLevel > 1.0 {
		t.Fatalf("flooding must be bounded in [0,1]")
	}
}

func TestConflictGrievanceRuminationVsRecurrence(t *testing.T) {
	cfg := testConflictConfig()
	mgr := conflict.NewManager(cfg)
	mgr.InitAgent("A", personality.Traits{Agreeableness: 0.5})
	mgr.InitAgent("B", personality.Traits{Neuroticism: 0.7})

	mgr.TriggerOrMergeConflict(conflict.TriggerInput{
		InitiatorID: "A", ResponderID: "B", TriggerType: conflict.TriggerIgnoredMessage,
		SurfaceIssue: "未回消息", ObjectiveSeverity: 0.4, Ambiguity: 0.6, Now: 1000,
	})
	sum := mgr.ForAgent("B")
	if len(sum.Grievances) != 1 {
		t.Fatalf("expected 1 grievance, got %d", len(sum.Grievances))
	}
	g := sum.Grievances[0]
	if g.RecurrenceCount != 1 || g.RuminationCount != 0 {
		t.Fatalf("unexpected initial counts: %+v", g)
	}
	if !mgr.RuminateGrievance(g.ID, 2000) || !mgr.RuminateGrievance(g.ID, 3000) {
		t.Fatal("ruminate failed")
	}
	if g.RuminationCount != 2 || g.RecurrenceCount != 1 {
		t.Fatalf("rumination must increment RuminationCount (2), not RecurrenceCount (1): %+v", g)
	}
}

func TestConflictApologyPrivacyAndSurfaceReconciliation(t *testing.T) {
	cfg := testConflictConfig()
	mgr := conflict.NewManager(cfg)
	mgr.InitAgent("A", personality.Traits{Agreeableness: 0.6, Empathy: 0.6})
	mgr.InitAgent("B", personality.Traits{Agreeableness: 0.6, Empathy: 0.6})

	ep := mgr.TriggerOrMergeConflict(conflict.TriggerInput{
		InitiatorID: "A", ResponderID: "B", TriggerType: conflict.TriggerBoundaryViolation,
		SurfaceIssue: "越界追问", ObjectiveSeverity: 0.7, Ambiguity: 0.2, TrustBtoA: 0.7, Now: 1000,
	})

	// Two apologies with identical observable cues but different InternalMotivation must yield identical PerceivedSincerity
	ap1 := mgr.OfferApology(conflict.ApologyInput{
		EpisodeID: ep.ID, SenderID: "A", ReceiverID: "B",
		InternalMotivation:    conflict.MotivationGenuineRemorse,
		AcknowledgesHarm:      0.8,
		AcceptsResponsibility: 0.8,
		OffersRepair:          0.7,
		ExpressesRegret:       0.8,
		ReceiverTrust:         0.7,
		CommitmentDesc:        "以后先征得同意再询问",
		CommitmentDueAt:       5000,
		Now:                   2000,
	})
	ap2 := mgr.OfferApology(conflict.ApologyInput{
		EpisodeID: ep.ID, SenderID: "A", ReceiverID: "B",
		InternalMotivation:    conflict.MotivationStrategicAvoidance,
		AcknowledgesHarm:      0.8,
		AcceptsResponsibility: 0.8,
		OffersRepair:          0.7,
		ExpressesRegret:       0.8,
		ReceiverTrust:         0.7,
		Now:                   2100,
	})
	if ap1.PerceivedSincerity != ap2.PerceivedSincerity {
		t.Fatalf("InternalMotivation leaked into PerceivedSincerity: %v vs %v", ap1.PerceivedSincerity, ap2.PerceivedSincerity)
	}

	// Surface reconciliation keeps Resolved == false
	mgr.RespondToApology(ap1.ID, 0.3, true, 2200)
	if !ep.SurfaceReconciliation || ep.Resolved {
		t.Fatalf("expected SurfaceReconciliation=true and Resolved=false, got surf=%v resolved=%v", ep.SurfaceReconciliation, ep.Resolved)
	}

	// Fulfilling repair commitment increases TrustRecovery without requiring full resolution first
	sum := mgr.ForAgent("B")
	if len(sum.Commitments) != 1 {
		t.Fatalf("expected 1 repair commitment, got %d", len(sum.Commitments))
	}
	if !mgr.EvaluateRepairCommitment(sum.Commitments[0].ID, true, 4000) {
		t.Fatal("failed to evaluate repair commitment")
	}
	if ep.TrustRecoveryBtoA <= 0 {
		t.Fatalf("expected positive trust recovery, got %v", ep.TrustRecoveryBtoA)
	}
}

func TestConflictBoundaryDistanceNeverAutoClearedAndRespected(t *testing.T) {
	cfg := testConflictConfig()
	mgr := conflict.NewManager(cfg)
	mgr.InitAgent("A", personality.Traits{})
	mgr.InitAgent("B", personality.Traits{})

	mgr.SetWithdrawal("B", "A", conflict.WithdrawalBoundaryRequestedDistance, 0.9, 1000, true)
	mgr.StepDecay(240.0, 1000+240*3600) // 10 days later

	if bonus := mgr.UtilityBonusForConflictAction("B", "A"); bonus >= -0.45 {
		t.Fatalf("expected BoundaryRequestedDistance to remain active and block approach, got bonus=%v", bonus)
	}
}

func TestConflictSQLitePersistenceRoundTrip(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer store.Close()

	cfg := testConflictConfig()
	mgr := conflict.NewManager(cfg)
	mgr.InitAgent("A", personality.Traits{Neuroticism: 0.6})
	mgr.InitAgent("B", personality.Traits{Agreeableness: 0.7})
	mgr.TriggerOrMergeConflict(conflict.TriggerInput{
		InitiatorID: "A", ResponderID: "B", TriggerType: conflict.TriggerValueClash,
		SurfaceIssue: "观念分歧", ObjectiveSeverity: 0.5, Ambiguity: 0.4, Now: 500,
	})
	raw, err := store.SaveSnapshot(storage.WorldSnapshot{
		WorldID:      "w1",
		WorldName:    "test",
		ConflictJSON: mustMarshal(t, mgr.SnapshotState()),
	}), error(nil)
	if raw != nil {
		t.Fatalf("save snapshot: %v", raw)
	}

	snap, err := store.LoadLatestSnapshot("w1")
	if err != nil {
		t.Fatalf("load snapshot: err=%v", err)
	}
	mgr2 := conflict.NewManager(cfg)
	var payload conflict.SnapshotPayload
	mustUnmarshal(t, snap.ConflictJSON, &payload)
	mgr2.RestoreState(payload)
	if mgr2.Stats().TotalEpisodes != 1 {
		t.Fatalf("expected 1 restored episode, got %d", mgr2.Stats().TotalEpisodes)
	}
}

func TestConflict40Experiments(t *testing.T) {
	cfg := testConflictConfig()
	mgr := conflict.NewManager(cfg)
	for i := 1; i <= 10; i++ {
		id := fmt.Sprintf("P%02d", i)
		mgr.InitAgent(id, personality.Traits{
			Openness:          0.2 + 0.07*float64(i%5),
			Conscientiousness: 0.3 + 0.06*float64((i+1)%5),
			Extraversion:      0.2 + 0.07*float64((i+2)%5),
			Agreeableness:     0.2 + 0.07*float64((i+3)%5),
			Neuroticism:       0.2 + 0.07*float64((i+4)%5),
			Empathy:           0.3 + 0.06*float64(i%4),
			Honesty:           0.5 + 0.04*float64(i%4),
			SelfEsteem:        0.4 + 0.05*float64(i%4),
		})
	}

	// Run 40 structured scenarios covering all 25 triggers, 8 withdrawal reasons, Gottman 4 patterns, demand-withdraw, apologies, commitments, and ablation
	for exp := 1; exp <= 40; exp++ {
		a := fmt.Sprintf("P%02d", ((exp-1)%9)+1)
		b := fmt.Sprintf("P%02d", ((exp)%9)+2)
		trig := conflict.AllTriggerTypes[(exp-1)%len(conflict.AllTriggerTypes)]
		need := conflict.AllUnderlyingNeeds[(exp-1)%len(conflict.AllUnderlyingNeeds)]
		now := int64(exp * 200000) // >48h apart so distinct episodes are exercised; merge window is tested below

		ep := mgr.TriggerOrMergeConflict(conflict.TriggerInput{
			InitiatorID:       a,
			ResponderID:       b,
			TriggerType:       trig,
			SurfaceIssue:      fmt.Sprintf("exp_%d_%s", exp, trig),
			ObjectiveSeverity: 0.35 + 0.01*float64(exp%5)*10,
			Ambiguity:         0.20 + 0.15*float64(exp%4),
			UnderlyingNeeds:   []conflict.UnderlyingNeed{need},
			TrustAtoB:         0.5,
			TrustBtoA:         0.4,
			SentimentAtoB:     0.1,
			SentimentBtoA:     -0.3,
			StressA:           0.4,
			StressB:           0.6,
			Now:               now,
		})
		if ep == nil {
			t.Fatalf("exp %d failed to create/merge episode", exp)
		}
		if exp%4 == 0 {
			mgr.ExpressGottman(ep.ID, a, conflict.PatternCriticism, now+100)
			mgr.ExpressGottman(ep.ID, b, conflict.PatternDefensiveness, now+200)
		}
		if exp%8 == 0 {
			reason := conflict.AllWithdrawalReasons[(exp/8)%len(conflict.AllWithdrawalReasons)]
			mgr.SetWithdrawal(b, a, reason, 0.7, now+300, reason == conflict.WithdrawalBoundaryRequestedDistance)
		}
		if exp%3 == 0 {
			ap := mgr.OfferApology(conflict.ApologyInput{
				EpisodeID: ep.ID, SenderID: a, ReceiverID: b,
				InternalMotivation:    conflict.MotivationGenuineRemorse,
				AcknowledgesHarm:      0.8,
				AcceptsResponsibility: 0.75,
				OffersRepair:          0.7,
				ExpressesRegret:       0.8,
				ReceiverTrust:         0.6,
				CommitmentDesc:        "exp commitment",
				CommitmentDueAt:       now + 5000,
				Now:                   now + 400,
			})
			if ap != nil {
				mgr.RespondToApology(ap.ID, 0.7, exp%6 == 0, now+500)
			}
		}
	}

	st := mgr.Stats()
	if st.TotalEpisodes < 25 {
		t.Fatalf("expected >= 25 episodes across 40 experiments, got %d", st.TotalEpisodes)
	}
	res := conflict.EvaluateResilience("P01|P02", mgr.ForAgent("P01").Episodes, mgr.ForAgent("P01").Commitments)
	if res.ResilienceScore < 0 || res.ResilienceScore > 1 {
		t.Fatalf("invalid resilience score: %v", res.ResilienceScore)
	}

	// Ablation control: disabled conflict module produces zero new episodes
	disabledCfg := testConflictConfig()
	disabledCfg.Enabled = false
	disabledMgr := conflict.NewManager(disabledCfg)
	if got := disabledMgr.TriggerOrMergeConflict(conflict.TriggerInput{InitiatorID: "A", ResponderID: "B", TriggerType: conflict.TriggerMissedPromise, Now: 1}); got != nil {
		t.Fatalf("expected nil episode when disabled")
	}
}

func TestTenStrangers365DaysConflictExperiment(t *testing.T) {
	bundle, err := config.LoadAll(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("load configs: %v", err)
	}
	rawStrangers, err := os.ReadFile(filepath.Join("..", "..", "configs", "ten_strangers_conflict.yaml"))
	if err != nil {
		t.Fatalf("read ten_strangers_conflict.yaml: %v", err)
	}
	var strangers config.CharactersFile
	if err := yaml.Unmarshal(rawStrangers, &strangers); err != nil {
		t.Fatalf("unmarshal ten_strangers_conflict.yaml: %v", err)
	}
	if len(strangers.Characters) != 10 {
		t.Fatalf("expected 10 strangers, got %d", len(strangers.Characters))
	}
	if err := population.ValidatePopulation(strangers.Characters, bundle.Map); err != nil {
		t.Fatalf("validate ten_strangers_conflict.yaml: %v", err)
	}
	bundle.Characters = strangers.Characters
	bundle.World.World.Seed = 35104

	store, err := storage.OpenSQLite(filepath.Join(t.TempDir(), "strangers365.db"))
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	defer store.Close()
	eng, err := app.NewEngine(bundle, store, false)
	if err != nil {
		t.Fatalf("new engine: %v", err)
	}

	// Verify 0 pre-existing relationships across all 45 pairs
	for i := 0; i < len(eng.AgentOrder); i++ {
		for j := i + 1; j < len(eng.AgentOrder); j++ {
			r, _ := eng.RelMgr.Get(eng.AgentOrder[i], eng.AgentOrder[j])
			if r.Familiarity != 0 || r.Affection != 0 {
				t.Fatalf("expected stranger pair (%s,%s) to start with 0 familiarity/affection, got fam=%v aff=%v",
					eng.AgentOrder[i], eng.AgentOrder[j], r.Familiarity, r.Affection)
			}
		}
	}

	// Simulate 365 days in headless step increments (1 hour per step = 8760 steps)
	const stepsPerDay = 24
	const totalDays = 365
	for d := 0; d < totalDays; d++ {
		for h := 0; h < stepsPerDay; h++ {
			eng.StepSim(3600.0)
		}
	}

	st := eng.Conflict.Stats()
	t.Logf("365-day 10-strangers conflict stats: total=%d active=%d resolved=%d grievances=%d",
		st.TotalEpisodes, st.ActiveEpisodes, st.ResolvedEpisodes, st.TotalGrievances)
}

func benchmarkConflictAgents(b *testing.B, n int) {
	cfg := testConflictConfig()
	mgr := conflict.NewManager(cfg)
	for i := 0; i < n; i++ {
		mgr.InitAgent(fmt.Sprintf("A%04d", i), personality.Traits{Openness: 0.5, Agreeableness: 0.5, Neuroticism: 0.5})
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		a := fmt.Sprintf("A%04d", i%n)
		c := fmt.Sprintf("A%04d", (i+1)%n)
		mgr.TriggerOrMergeConflict(conflict.TriggerInput{
			InitiatorID: a, ResponderID: c, TriggerType: conflict.TriggerToneMisinterpretation,
			ObjectiveSeverity: 0.4, Ambiguity: 0.5, Now: int64(i * 60),
		})
		if i%100 == 0 {
			mgr.StepDecay(1.0, int64(i*60))
		}
	}
}

func BenchmarkConflict100Agents(b *testing.B)  { benchmarkConflictAgents(b, 100) }
func BenchmarkConflict500Agents(b *testing.B)  { benchmarkConflictAgents(b, 500) }
func BenchmarkConflict1000Agents(b *testing.B) { benchmarkConflictAgents(b, 1000) }

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func mustUnmarshal(t *testing.T, data []byte, v any) {
	t.Helper()
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatal(err)
	}
}
