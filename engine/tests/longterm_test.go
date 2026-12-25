package tests

import (
	"fmt"
	"math"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/longterm"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/storage"
)

func TestLongTermPassionCompanionateBoredomAndSatisfaction(t *testing.T) {
	b := loadTestBundle(t)
	mgr := longterm.NewManager(b.LongTerm)

	highNov := personality.Traits{Openness: 0.90, Curiosity: 0.90, Conscientiousness: 0.4, Agreeableness: 0.7, Empathy: 0.7}
	lowNov := personality.Traits{Openness: 0.25, Curiosity: 0.20, Conscientiousness: 0.85, Agreeableness: 0.7, Empathy: 0.7}
	mgr.InitAgent("A_highNov", highNov)
	mgr.InitAgent("B_lowNov", lowNov)

	// Repetitive routine interactions: high-novelty agent gets bored; low-novelty agent stays comfortable
	for d := 1; d <= 10; d++ {
		now := int64(d * 86400)
		mgr.RecordMaintenanceInteraction("A_highNov", "B_lowNov", longterm.StyleSharedTime, 0.5, 1.0, false, false, "", 0.05, now)
		mgr.RecordMaintenanceInteraction("B_lowNov", "A_highNov", longterm.StyleSharedTime, 0.5, 1.0, false, false, "", 0.05, now)
		mgr.RecordRoutineActivity("A_highNov", "B_lowNov", "tea", now)
		mgr.StepDaily(d, 1.0, now)
	}

	stA, _ := mgr.GetState("A_highNov", "B_lowNov")
	stB, _ := mgr.GetState("B_lowNov", "A_highNov")
	if stA.RelationshipBoredom <= stB.RelationshipBoredom {
		t.Fatalf("expected high-novelty agent to experience more boredom under repetition (%v vs %v)", stA.RelationshipBoredom, stB.RelationshipBoredom)
	}
	if stB.Comfort <= 0.4 {
		t.Fatalf("expected low-novelty agent to gain comfort from routine, got %v", stB.Comfort)
	}

	// Partner rediscovery & shared growth renew passion
	prevPassion := stA.Passion
	mgr.RecordPartnerRediscovery("A_highNov", "B_lowNov", 0.45, 11*86400)
	mgr.RecordMaintenanceInteraction("A_highNov", "B_lowNov", longterm.StyleIntellectualConv, 0.85, 2.0, true, true, longterm.CapActiveConstructive, 0.0, 11*86400)
	mgr.StepDaily(11, 1.0, 11*86400)
	if stA.Passion <= prevPassion {
		t.Fatalf("expected passion renewal after rediscovery & shared growth, got %v -> %v", prevPassion, stA.Passion)
	}

	// Single negative interaction must not wipe out LongTermSatisfaction
	ltBefore := stB.LongTermSatisfaction
	mgr.RecordMaintenanceInteraction("B_lowNov", "A_highNov", longterm.StyleEmotionalListening, -0.8, 0.5, false, false, longterm.CapActiveDestructive, 0.4, 12*86400)
	mgr.StepDaily(12, 1.0, 12*86400)
	if stB.LongTermSatisfaction < ltBefore-0.15 {
		t.Fatalf("single negative event wiped out long-term satisfaction: %v -> %v", ltBefore, stB.LongTermSatisfaction)
	}
	if math.IsNaN(stA.LongTermSatisfaction) || math.IsNaN(stB.CompanionateLove) {
		t.Fatalf("NaN detected in long-term dynamics")
	}
}

func TestLongTerm40ExperimentsAndAblations(t *testing.T) {
	b := loadTestBundle(t)
	tr := personality.Traits{Openness: 0.7, SelfEsteem: 0.7, Empathy: 0.75, Conscientiousness: 0.65, Agreeableness: 0.7}

	// 40 experiments
	for expID := 1; expID <= 40; expID++ {
		mgr := longterm.NewManager(b.LongTerm)
		mgr.InitAgent("A", tr)
		mgr.InitAgent("B", tr)
		isNovel := expID%3 == 0
		isShared := expID%5 == 0
		stress := 0.05
		if expID == 21 {
			stress = 0.75
		}
		for d := 1; d <= 30; d++ {
			now := int64(d * 86400)
			mgr.RecordMaintenanceInteraction("A", "B", longterm.StyleEmotionalListening, 0.6, 1.0, isNovel, isShared, longterm.CapActiveConstructive, stress, now)
			mgr.StepDaily(d, 1.0, now)
		}
		st, _ := mgr.GetState("A", "B")
		if st.CompanionateLove < 0 || st.CompanionateLove > 1 {
			t.Fatalf("Exp %02d invalid CompanionateLove: %v", expID, st.CompanionateLove)
		}
	}

	// Ablation: Habituation OFF vs ON
	cfgOff := b.LongTerm
	cfgOff.Modules.RelationshipHabituation = false
	mgrOff := longterm.NewManager(cfgOff)
	mgrOn := longterm.NewManager(b.LongTerm)
	mgrOff.InitAgent("A", tr)
	mgrOn.InitAgent("A", tr)
	for d := 1; d <= 30; d++ {
		now := int64(d * 86400)
		mgrOff.RecordMaintenanceInteraction("A", "B", longterm.StyleSharedTime, 0.5, 1.0, false, false, "", 0, now)
		mgrOn.RecordMaintenanceInteraction("A", "B", longterm.StyleSharedTime, 0.5, 1.0, false, false, "", 0, now)
		mgrOff.StepDaily(d, 1.0, now)
		mgrOn.StepDaily(d, 1.0, now)
	}
	stOff, _ := mgrOff.GetState("A", "B")
	stOn, _ := mgrOn.GetState("A", "B")
	if stOff.Habituation != 0 || stOn.Habituation <= 0 {
		t.Fatalf("ablation failed: off=%v on=%v", stOff.Habituation, stOn.Habituation)
	}
	t.Log("All 40 long-term relationship experiments and ablation controls passed")
}

func TestLongTermSQLiteSaveAndRestore(t *testing.T) {
	b := loadTestBundle(t)
	dbPath := filepath.Join(t.TempDir(), "longterm_test.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer store.Close()

	eng, err := app.NewEngine(b, store, true)
	if err != nil {
		t.Fatalf("NewEngine: %v", err)
	}
	eng.LongTerm.RecordMaintenanceInteraction("lin_chuan", "chen_yu", longterm.StyleEmotionalListening, 0.8, 1.5, true, true, longterm.CapActiveConstructive, 0.0, 500)
	eng.LongTerm.StepDaily(1, 1.0, 86900)
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatalf("SaveSnapshot: %v", err)
	}

	eng2, err := app.NewEngine(b, store, false)
	if err != nil {
		t.Fatalf("NewEngine restore: %v", err)
	}
	st, ok := eng2.LongTerm.GetState("lin_chuan", "chen_yu")
	if !ok || st.MaintenanceCount != 1 {
		t.Fatalf("expected restored long-term state, got %+v", st)
	}
}

func TestLongTermMultiYearScale(t *testing.T) {
	b := loadTestBundle(t)
	tr := personality.Traits{Openness: 0.65, SelfEsteem: 0.65, Empathy: 0.7, Conscientiousness: 0.65, Agreeableness: 0.7}

	cases := []struct {
		agents int
		days   int
		label  string
	}{
		{100, 365, "100a_1y"},
		{100, 1825, "100a_5y"},
		{100, 3650, "100a_10y"},
		{500, 365, "500a_1y"},
		{500, 1095, "500a_3y"},
		{1000, 30, "1000a_30d"},
		{1000, 180, "1000a_180d"},
		{1000, 365, "1000a_1y"},
	}

	for _, tc := range cases {
		mgr := longterm.NewManager(b.LongTerm)
		for i := 0; i < tc.agents; i++ {
			id := fmt.Sprintf("ag_%04d", i)
			mgr.InitAgent(id, tr)
		}
		for i := 0; i < tc.agents; i++ {
			a := fmt.Sprintf("ag_%04d", i)
			bID := fmt.Sprintf("ag_%04d", (i+1)%tc.agents)
			mgr.RecordMaintenanceInteraction(a, bID, longterm.StyleSharedTime, 0.6, 1.0, i%4 == 0, i%5 == 0, longterm.CapActiveConstructive, 0.1, 1000)
		}

		start := time.Now()
		for d := 1; d <= tc.days; d++ {
			mgr.StepDaily(d, 1.0, int64(1000+d*86400))
		}
		elapsed := time.Since(start)
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		st := mgr.Stats()
		t.Logf("%-10s elapsed=%v mean_passion=%.3f mean_comp=%.3f mean_sat=%.3f heap_alloc_mb=%.2f",
			tc.label, elapsed, st.MeanPassion, st.MeanCompanionateLove, st.MeanSatisfaction, float64(ms.HeapAlloc)/(1024*1024))
	}
}
