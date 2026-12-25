package psychsexualadapter

import (
	"testing"

	"between-mountains/engine/internal/agent"
	"between-mountains/engine/internal/consent"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/config"
	"psychsexual"
)

func makeTestAgent(id string, age int, indoors bool, homeID string, traits personality.Traits) *agent.Agent {
	ag := &agent.Agent{
		ID:          id,
		Name:        id,
		Age:         age,
		HomeID:      homeID,
		Indoors:     indoors,
		BuildingID:  homeID,
		Personality: traits,
	}
	ag.Needs.Energy = 0.9
	return ag
}

func TestAdapter_AdultGateBlocksUnderage(t *testing.T) {
	traits := personality.Traits{Extraversion: 0.9, Openness: 0.9, Agreeableness: 0.8}
	minor := makeTestAgent("Minor", 16, true, "house_1", traits)
	adult := makeTestAgent("Adult", 25, true, "house_1", traits)

	cm := consent.NewManager(config.ConsentConfig{})
	cm.InitAgent(minor.ID, minor.Age, true, minor.Personality)
	cm.InitAgent(adult.ID, adult.Age, true, adult.Personality)

	ad := NewAdapter(minor, cm, 2026)
	ad.Engine.Traits.SES = 0.95
	ad.Engine.Traits.SIS1 = 0.01
	ad.Engine.Traits.SIS2 = 0.01
	ad.Engine.Traits.Tau = 0.01

	prop := ad.EvaluateStep(minor, adult, 1.0, 0.8, 0.8, 0.95, 0.95, 0.0)
	if (prop.MacroResult.Action == psychsexual.ActionProbe || prop.MacroResult.Action == psychsexual.ActionInitiate) && prop.Allowed {
		t.Fatalf("expected underage actor to be blocked by adult gate")
	}
}

func TestAdapter_IndoorsVsOutdoorsPrivacy(t *testing.T) {
	traits := personality.Traits{Extraversion: 0.85, Openness: 0.85, Conscientiousness: 0.2, Agreeableness: 0.7}
	aHome := makeTestAgent("Alice", 26, true, "house_1", traits)
	aOut := makeTestAgent("Alice", 26, false, "house_1", traits)
	b := makeTestAgent("Bob", 28, true, "house_2", traits)

	sigHome := BuildContextSignal(aHome, b, 1.0, 0.8, 0.8, 0.0)
	sigOut := BuildContextSignal(aOut, b, 1.0, 0.8, 0.8, 0.0)

	if sigHome.Privacy < 0.85 {
		t.Fatalf("expected high privacy at home, got %.2f", sigHome.Privacy)
	}
	if sigOut.Privacy > 0.30 {
		t.Fatalf("expected low privacy outdoors, got %.2f", sigOut.Privacy)
	}
}

func TestAdapter_HardLimitBlocksExhibitionism(t *testing.T) {
	openTraits := personality.Traits{Extraversion: 0.95, Openness: 0.95, Conscientiousness: 0.1, Agreeableness: 0.6}
	strictTraits := personality.Traits{Extraversion: 0.4, Openness: 0.3, Conscientiousness: 0.9, Agreeableness: 0.8}

	actor := makeTestAgent("Actor", 26, false, "house_1", openTraits) // outdoors -> low privacy -> Exhibitionism
	target := makeTestAgent("Target", 27, false, "house_2", strictTraits)

	ad := NewAdapter(actor, nil, 2026)
	ad.Engine.Traits.SES = 0.95
	ad.Engine.Traits.SIS1 = 0.01
	ad.Engine.Traits.SIS2 = 0.01
	ad.Engine.Traits.Tau = 0.01

	blockedHardLimit := false
	for i := 0; i < 20; i++ {
		prop := ad.EvaluateStep(actor, target, 1.0, 0.8, 0.8, 0.95, 0.95, 0.0)
		if !prop.Allowed && prop.GateReason == "target_hard_limit_Exhibitionism" {
			blockedHardLimit = true
			break
		}
	}
	if !blockedHardLimit {
		t.Fatalf("expected strict target HardLimits[Exhibitionism] to block outdoor Exhibitionism proposal")
	}
}
