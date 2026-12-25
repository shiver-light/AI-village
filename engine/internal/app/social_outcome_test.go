package app

import (
	"testing"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/courtship"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/relcognition"
)

func socialWorld(t *testing.T) (*Engine, string, string) {
	t.Helper()
	cfg, err := config.LoadAll("../../..")
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEngine(cfg, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	return e, e.AgentOrder[0], e.AgentOrder[1]
}

func TestContactOutcomes(t *testing.T) {
	for _, tone := range []interaction.Tone{interaction.ToneCritical, interaction.ToneImpatient, interaction.ToneDistant, interaction.ToneAwkward, interaction.ToneNeutral, interaction.ToneFriendly} {
		t.Run(string(tone), func(t *testing.T) {
			e, a, b := socialWorld(t)
			e.Agents[a].Needs.Solitude = 1
			e.Agents[b].Needs.Solitude = 0.1
			e.Agents[b].SocialFatigue = 0.7
			in := &interaction.Interaction{ID: "conversation", InitiatorID: a, Participants: []string{a, b}, Type: interaction.TypeSmallTalk, Tone: tone, StartTime: 100, EndTime: 500}
			if tone == interaction.ToneCritical {
				in.Turns = []interaction.ConversationTurn{{Tone: tone}, {Tone: interaction.ToneFriendly}}
				in.Tone = interaction.ToneFriendly
			}
			e.settleInteractionLocked(in, 500)
			f, _ := e.RelMgr.Get(a, b)
			r, _ := e.RelMgr.Get(b, a)
			if tone == interaction.ToneFriendly {
				if f.Affection <= 0 || r.Affection >= 0 {
					t.Fatalf("expected different evaluations: %v %v", f.Affection, r.Affection)
				}
			} else if f.Affection > 0 || r.Affection > 0 || f.Trust > 0 {
				t.Fatal("unpleasant or neutral contact rewarded")
			}
			if tone == interaction.ToneCritical && (f.Affection >= 0 || e.TodayNegativeEvents != 1) {
				t.Fatal("lost earlier conflict")
			}
			e.settleInteractionLocked(in, 500)
			again, _ := e.RelMgr.Get(a, b)
			if again.Affection != f.Affection {
				t.Fatal("duplicate settlement")
			}
		})
	}
}

func TestDateRequiresCompletedMeetingsAndMutualResponse(t *testing.T) {
	e, a, b := socialWorld(t)
	for _, ids := range [][2]string{{a, b}, {b, a}} {
		p, _ := e.Courtship.GetProfile(ids[0])
		p.RelationshipReadiness = 0.9
		p.CommitmentReadiness = 0.9
		e.Courtship.SetProfile(p)
		for i := 0; i < 30; i++ {
			e.Courtship.UpdateMotivation(ids[0], ids[1], 0.9, 0, 0.8, int64(i))
		}
	}
	for i := 1; i <= 2; i++ {
		now := int64(i * 86400)
		if e.dateInterest(a, b, now) == 0 {
			t.Fatal("interest unavailable")
		}
		inv, err := e.Courtship.CreateInvitation(courtship.InvExplicitDate, a, []string{b}, "chat", "date", "date", "park", now, 0.5, now)
		if err != nil {
			t.Fatal(err)
		}
		in := &interaction.Interaction{ID: inv.InvitationID, InvitationID: inv.InvitationID, Participants: []string{a, b}, InitiatorID: a, Tone: interaction.ToneFriendly}
		e.finishDate(in, now)
		if e.Courtship.Stats().ConfirmedRelationships != 0 {
			t.Fatal("unaccepted invitation confirmed")
		}
		if !e.answerDate(in, now+1, true) {
			t.Fatal("unexpected rejection")
		}
		e.finishDate(in, now+600)
		e.finishDate(in, now+601)
		if e.Courtship.Stats().ConfirmedRelationships != int64(i-1) {
			t.Fatal("confirmation did not follow reciprocal disclosure and second meeting")
		}
	}
	dir, ok := e.RelCog.GetDirection(a, b)
	if !ok || !dir.Identity.HasRomantic(relcognition.RomanticPartner) || e.dateInterest(a, b, 4*86400) > 0 {
		t.Fatal("missing agreement or repeated proposal")
	}
}

func TestDateRejectionAndBoundaries(t *testing.T) {
	e, a, b := socialWorld(t)
	for i := 0; i < 30; i++ {
		e.Courtship.UpdateMotivation(a, b, 1, 0, 0.9, int64(i))
	}
	inv, err := e.Courtship.CreateInvitation(courtship.InvExplicitDate, a, []string{b}, "chat", "date", "date", "park", 100, 0.5, 100)
	if err != nil {
		t.Fatal(err)
	}
	in := &interaction.Interaction{InvitationID: inv.InvitationID, Participants: []string{a, b}, InitiatorID: a}
	if e.answerDate(in, 101, true) || e.dateInterest(a, b, 102) > 0 {
		t.Fatal("one-sided interest or cooldown ignored")
	}
	d := e.Courtship.SendDisclosure(a, b, courtship.DiscRomanticInterest, "", "", 1, 1, 1, 200)
	if err := e.Courtship.RespondToDisclosure(d.DisclosureID, courtship.RespExplicitRejection, e.RelCog, "", 201); err != nil {
		t.Fatal(err)
	}
	if e.dateInterest(a, b, 365*86400) > 0 {
		t.Fatal("explicit rejection expired")
	}
}

// Seed the preconditions only. The ordinary social selector, invitation,
// positioning, conversation and settlement run through their production paths.
func TestWorldDatePipeline(t *testing.T) {
	e, a, b := socialWorld(t)
	x, y := e.Agents[a], e.Agents[b]
	x.X, x.Y = y.X, y.Y
	p := e.Perceptions[a]
	p.VisibleAgents = []string{b}
	e.Perceptions[a] = p
	for _, ids := range [][2]string{{a, b}, {b, a}} {
		ag := e.Agents[ids[0]]
		ag.Personality.Agreeableness = 0.9
		ag.Personality.Extraversion = 0.9
		ag.Needs.Solitude = 1
		ag.Needs.Hunger = 1
		ag.Needs.Energy = 1
		profile, _ := e.Courtship.GetProfile(ids[0])
		profile.RelationshipReadiness = 0.9
		profile.CommitmentReadiness = 0.9
		e.Courtship.SetProfile(profile)
		e.RelMgr.MarkContact(ids[0], ids[1], 10, true, false, "met")
		for _, dim := range []string{"familiarity", "affection", "trust"} {
			e.applyAndEmitDelta("prior", ids[0], ids[1], dim, 55, false, "prior contact", 100)
		}
		for i := 0; i < 30; i++ {
			e.Courtship.UpdateMotivation(ids[0], ids[1], 0.9, 0, 0.8, int64(100+i))
		}
	}
	for i := 1; i <= 2; i++ {
		now := int64(i * 100000)
		x.Needs.Social = 0
		x.SocialFatigue = 0
		y.SocialFatigue = 0
		var in *interaction.Interaction
		for attempt := 0; attempt < 100; attempt++ {
			if !e.trySocialDecisionLocked(x, now, nil) {
				continue
			}
			in, _ = e.IntMgr.ActiveForAgent(a)
			if in != nil && in.InvitationID != "" {
				break
			}
			if in != nil {
				e.finishAndClearInteractionLocked(in, interaction.StateCancelled, now, "test unrelated action")
			}
		}
		if in == nil || in.InvitationID == "" {
			t.Fatal("no date from the ordinary decision provider")
		}
		e.stepInteractionsLocked(now + 1)
		for id, pos := range in.Positions {
			e.Agents[id].X = pos.X
			e.Agents[id].Y = pos.Y
		}
		for j := 0; j < 8; j++ {
			e.stepInteractionsLocked(now + 2 + int64(j*120))
		}
		if in.State != interaction.StateCompleted || e.Courtship.Stats().ConfirmedRelationships != int64(i-1) {
			t.Fatalf("date %d ended %v, stats %+v", i, in.State, e.Courtship.Stats())
		}
	}
}
