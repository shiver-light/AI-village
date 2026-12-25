package app

import (
	"fmt"

	"between-mountains/engine/internal/courtship"
	"between-mountains/engine/internal/event"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/relcognition"
)

// Only use the actor's own motivation, existing commitments and declared boundaries.
func (e *Engine) availableForDate(a, b string, now int64) bool {
	c := e.Cfg.Courtship
	if !c.Enabled || !c.Modules.Invitations || !c.Modules.RomanticMotivation || !e.Cfg.Attraction.Attraction.Enabled {
		return false
	}
	if e.RelCog == nil || e.Courtship == nil || e.Agents[a] == nil || e.Agents[b] == nil || e.Agents[a].Age < 18 || e.Agents[b].Age < 18 {
		return false
	}
	s, ok := e.Courtship.GetState(a, b)
	if !ok || s.NeedTimeUntil > now || s.PursuitState == courtship.PursuitWithdrawn {
		return false
	}
	blocked, _ := courtship.IsActionBlockedByRejectionOrBoundary(e.RelCog.GetBoundaries(b), e.Courtship.RejectionsFor(a, b), a, b, courtship.ActAskForDate, now)
	if blocked {
		return false
	}
	for _, id := range e.AgentOrder {
		if id == a {
			continue
		}
		if p, ok := e.RelCog.GetPair(a, id); ok {
			for _, ag := range p.Agreements {
				if ag.Status == relcognition.AgreementMutuallyConfirmed && ag.Exclusivity {
					return false
				}
			}
		}
	}
	return true
}

func (e *Engine) dateInterest(a, b string, now int64) float64 {
	if e.Courtship == nil {
		return 0
	}
	s, ok := e.Courtship.GetState(a, b)
	if !ok || s.Motivation.RomanticInterest < e.Cfg.Courtship.CourtshipMotivation.MinAttractionForInterest || !e.availableForDate(a, b, now) {
		return 0
	}
	for _, inv := range e.Courtship.InvitationsForAgent(a) {
		if inv.SenderID == a && len(inv.RecipientIDs) == 1 && inv.RecipientIDs[0] == b && now-inv.CreatedAt < 86400 {
			return 0
		}
	}
	return s.Motivation.RomanticInterest
}

func (e *Engine) dateEvent(in *interaction.Interaction, now int64, stage, detail string) {
	loc := event.Location{Target: in.LocationID}
	if ag := e.Agents[in.InitiatorID]; ag != nil {
		loc.X, loc.Y = ag.X, ag.Y
	}
	e.Bus.Emit(now, event.RelationshipMilestone, in.Participants, loc,
		fmt.Sprintf("%s：%s", e.participantNames(in.Participants), detail), map[string]any{"courtship_stage": stage, "interaction_id": in.ID, "invitation_id": in.InvitationID}, nil)
}

func (e *Engine) answerDate(in *interaction.Interaction, now int64, free bool) bool {
	a, b := in.InitiatorID, in.Participants[1]
	s, ok := e.Courtship.GetState(b, a)
	yes := free && ok && e.availableForDate(b, a, now) && e.availableForDate(a, b, now) && s.Motivation.RomanticInterest >= e.Cfg.Courtship.CourtshipMotivation.MinAttractionForInterest
	if err := e.Courtship.RespondInvitation(in.InvitationID, yes, 0, now); err != nil {
		return false
	}
	if yes {
		e.dateEvent(in, now, "date_accepted", "接受了约会邀请")
	} else {
		e.dateEvent(in, now, "date_declined", "婉拒了这次约会")
	}
	return yes
}

func (e *Engine) finishDate(in *interaction.Interaction, now int64) {
	if err := e.Courtship.CompleteInvitation(in.InvitationID); err != nil {
		return
	}
	e.dateEvent(in, now, "date_completed", "完成了一次约会")
	c := e.Cfg.Courtship
	a, b := in.InitiatorID, in.Participants[1]
	if !c.Modules.RomanticDisclosure || !e.availableForDate(a, b, now) || !e.availableForDate(b, a, now) {
		return
	}
	switch outcomeTone(in) {
	case interaction.ToneFriendly, interaction.ToneEnthusiastic, interaction.ToneSupportive:
	default:
		return
	}
	sa, _ := e.Courtship.GetState(a, b)
	sb, _ := e.Courtship.GetState(b, a)
	if sa.Motivation.RomanticInterest < c.RomanticDisclosure.MinInterestForExpression {
		return
	}
	kind := courtship.DiscRomanticInterest
	action := courtship.ActExpressRomanticInterest
	detail := "表达了恋爱好感"
	if sa.ResponseState == courtship.RespPositive {
		if sa.Motivation.RelationshipReadiness < c.RomanticDisclosure.MinReadinessForProposal || sa.Motivation.CommitmentReadiness < 0.5 {
			return
		}
		kind = courtship.DiscProposeRelationship
		action = courtship.ActProposeRomanticRelationship
		detail = "提出建立恋爱关系"
	}
	if blocked, _ := courtship.IsActionBlockedByRejectionOrBoundary(e.RelCog.GetBoundaries(b), e.Courtship.RejectionsFor(a, b), a, b, action, now); blocked {
		return
	}
	d := e.Courtship.SendDisclosure(a, b, kind, detail, detail, 0.9, 0.6, sa.Motivation.RomanticInterest, now)
	e.dateEvent(in, now, "disclosure", detail)
	r, _ := e.RelMgr.Get(b, a)
	profile, _ := e.Courtship.GetProfile(b)
	response := courtship.EvaluateRomanticResponse(*d, sb.Motivation.RomanticInterest, sb.Motivation.RelationshipReadiness, sb.Motivation.CommitmentReadiness, max(0, r.Affection/100), profile.FriendshipPreservation, c.RomanticResponse.ReciprocationThreshold)
	if err := e.Courtship.RespondToDisclosure(d.DisclosureID, response, e.RelCog, "romance_"+d.DisclosureID, now); err != nil {
		return
	}
	switch response {
	case courtship.RespAcceptRelationshipProposal:
		e.dateEvent(in, now, "confirmed", "双方确认了恋爱关系")
	case courtship.RespReciprocateInterest:
		e.dateEvent(in, now, "reciprocated", "双方表达了好感")
	case courtship.RespNeedTime, courtship.RespInterestWithoutCommitment:
		e.dateEvent(in, now, "deferred", "暂未决定是否交往")
	default:
		e.dateEvent(in, now, "declined", "没有接受感情表达")
	}
}
