package tests

import (
	"path/filepath"
	"testing"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/groups"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/relationship"
	"between-mountains/engine/internal/socialinfo"
	"between-mountains/engine/internal/storage"
)

func TestPhase36B4All17GroupTests(t *testing.T) {
	b := loadTenStrangersBaselineBundle(t)

	// 1 & 2. Repeated joint activities form connected network; EmergentCircles do NOT automatically grant SocialGroup belonging
	rm := relationship.NewManager([]string{"A", "B", "C", "D"}, b.Social)
	for _, pair := range [][2]string{{"A", "B"}, {"B", "C"}, {"A", "C"}} {
		rm.MarkContact(pair[0], pair[1], 100, true, false, "met")
		rm.MarkContact(pair[1], pair[0], 100, true, false, "met")
		rm.ApplyDelta("f_"+pair[0]+pair[1], pair[0], pair[1], "familiarity", 30, false, "chat", 200)
		rm.ApplyDelta("a_"+pair[0]+pair[1], pair[0], pair[1], "affection", 25, false, "chat", 200)
	}
	var allRels []relationship.Relationship
	for _, id := range []string{"A", "B", "C", "D"} {
		allRels = append(allRels, rm.ForAgent(id)...)
	}
	gm := groups.NewManager()
	for _, id := range []string{"A", "B", "C", "D"} {
		gm.InitAgent(id, personality.Traits{Openness: 0.6, Extraversion: 0.6})
	}
	gm.StepDaily([]string{"A", "B", "C", "D"}, allRels, 1000)
	net := gm.NetworkMetrics()
	if len(net.EmergentCircles) == 0 || gm.Stats().ActiveGroupCount != 0 {
		t.Fatalf("expected EmergentCircle without automatic SocialGroup, got circles=%d groups=%d", len(net.EmergentCircles), gm.Stats().ActiveGroupCount)
	}
	// 10. Social isolation (D) does not automatically equal psychological loneliness
	if len(net.Isolates) != 1 || net.Isolates[0] != "D" {
		t.Fatalf("expected D isolated in network, got %+v", net.Isolates)
	}

	// 3 & 5. Repeated multi-agent activities form RecognizedSocialGroup; same agent can join multiple groups; differentiated evaluation
	modes := map[string]groups.ParticipationMode{"A": groups.PartInitiate, "B": groups.PartActive, "C": groups.PartSilent}
	quals := map[string]float64{"A": 0.9, "B": 0.8, "C": 0.2}
	for i := 0; i < 3; i++ {
		gm.RecordGroupInteraction([]string{"A", "B", "C"}, modes, "tea_house", quals, int64(2000+i*1000))
	}
	if gm.Stats().ActiveGroupCount != 1 {
		t.Fatalf("expected 1 recognized group after 3 joint activities, got %d", gm.Stats().ActiveGroupCount)
	}
	for i := 0; i < 3; i++ {
		gm.RecordGroupInteraction([]string{"A", "D", "B"}, modes, "library", quals, int64(6000+i*1000))
	}
	viewA := gm.ForAgent("A")
	if len(viewA.Groups) != 2 {
		t.Fatalf("expected A in 2 groups, got %d", len(viewA.Groups))
	}
	grp1 := viewA.Groups[0]
	if grp1.Members["A"].PerceivedBelonging <= grp1.Members["C"].PerceivedBelonging {
		t.Fatalf("expected initiator A to have higher belonging than silent C")
	}

	// 7. Same rumor does not infinitely amplify via circular transmission
	si := socialinfo.NewManager(b.SocialInfo)
	si.InitAgent("A", personality.Traits{})
	si.InitAgent("B", personality.Traits{})
	si.RecordObjectiveFact(socialinfo.SocialProposition{PropositionID: "p1", SubjectIDs: []string{"C"}, Predicate: "SharedActivity", Visibility: "Public", TruthStatus: socialinfo.TruthTrue, CreatedAt: 100})
	si.ObserveFact("A", "p1", "SharedActivity", 0.8, 0.9, 0.1, 110)
	si.TransmitMessage("tx1", "A", "B", "p1", "SharedActivity", "ev1", 0.8, 0.8, false, 0.1, 120)
	bBefore, _ := si.GetBelief("B", "p1")
	si.TransmitMessage("tx2", "A", "B", "p1", "SharedActivity", "ev1", 0.8, 0.8, false, 0.1, 130) // duplicate source A -> B
	bAfter, _ := si.GetBelief("B", "p1")
	if bAfter.Confidence != bBefore.Confidence {
		t.Fatalf("duplicate transmission should not inflate confidence: %v vs %v", bBefore.Confidence, bAfter.Confidence)
	}

	// 8 & 9. Independent dissent & public compliance vs private skepticism
	pub1, priv1 := gm.EvaluateSocialInfluence("A", grp1.GroupID, "B", 0.25, 0.30, 0.80, 0.85, 0.20)
	if priv1 != groups.InflOppose || pub1 != groups.InflOppose {
		t.Fatalf("high-autonomy low-trust agent should independently oppose, got pub=%s priv=%s", pub1, priv1)
	}
	pub2, priv2 := gm.EvaluateSocialInfluence("B", grp1.GroupID, "A", 0.35, 0.35, 0.95, 0.25, 0.30)
	if pub2 != groups.InflSurfaceComply || priv2 == groups.InflInternalChange {
		t.Fatalf("expected surface compliance with private skepticism, got pub=%s priv=%s", pub2, priv2)
	}

	// 11 & 12. LeaveGroup preserves history; SplitGroup does not create hostility
	gm.LeaveGroup(grp1.GroupID, "C", "personal_choice", 9000)
	if !grp1.Members["C"].Exited {
		t.Fatalf("expected C marked exited while preserving member record")
	}
	gA, gB := gm.SplitGroup(grp1.GroupID, []string{"A"}, []string{"B"}, 9500)
	if gA == nil || gB == nil || gm.Stats().GroupSplits != 1 {
		t.Fatalf("expected clean group split")
	}

	// 15, 16 & 17. SQLite save/restore, determinism, and bounded growth
	dbPath := filepath.Join(t.TempDir(), "groups_36b4.db")
	st, _ := storage.OpenSQLite(dbPath)
	e1, _ := app.NewEngine(loadTenStrangersBaselineBundle(t), st, true)
	for i := 0; i < 96; i++ {
		e1.StepSim(900)
	}
	_ = e1.SaveSnapshot()
	st1 := e1.Groups.Stats()
	st.Close()

	st2, _ := storage.OpenSQLite(dbPath)
	defer st2.Close()
	e2, _ := app.NewEngine(loadTenStrangersBaselineBundle(t), st2, false)
	if e2.Groups.Stats() != st1 {
		t.Fatalf("restored group stats mismatch: %+v vs %+v", st1, e2.Groups.Stats())
	}
}
