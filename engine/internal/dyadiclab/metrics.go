package dyadiclab

// ActionFunnel tracks every stage of an action's lifecycle and drop-off reasons.
type ActionFunnel struct {
	Generated      int            `json:"generated"`
	Eligible       int            `json:"eligible"`
	Scored         int            `json:"scored"`
	Selected       int            `json:"selected"`
	Executed       int            `json:"executed"`
	Responded      int            `json:"responded"`
	DropOffReasons map[string]int `json:"drop_off_reasons"`
}

// Metrics holds all required aggregate counts and per-action funnels.
type Metrics struct {
	DecisionOpportunities    int                       `json:"decision_opportunities"`
	GeneratedCandidates      int                       `json:"generated_candidates"`
	EligibleCandidates       int                       `json:"eligible_candidates"`
	SelectedActions          int                       `json:"selected_actions"`
	ExecutedActions          int                       `json:"executed_actions"`
	BlockedActions           int                       `json:"blocked_actions"`
	IdleActions              int                       `json:"idle_actions"`
	Approaches               int                       `json:"approaches"`
	ConversationsStarted     int                       `json:"conversations_started"`
	InvitationsSent          int                       `json:"invitations_sent"`
	InvitationsAccepted      int                       `json:"invitations_accepted"`
	InvitationsDeclined      int                       `json:"invitations_declined"`
	RomanticExpressions      int                       `json:"romantic_expressions"`
	SexualInterestExpressions int                      `json:"sexual_interest_expressions"`
	RelationshipProposals    int                       `json:"relationship_proposals"`
	ConfirmedRelationships   int                       `json:"confirmed_relationships"`
	IntimateInteractions     int                       `json:"intimate_interactions"`
	SpaceRequests            int                       `json:"space_requests"`
	Withdrawals              int                       `json:"withdrawals"`
	EndedRelationships       int                       `json:"ended_relationships"`
	BoundaryRejections        int                       `json:"boundary_rejections"`
	BoundaryViolations        int                       `json:"boundary_violations"`
	NonConsensualIntimacy     int                       `json:"non_consensual_intimacy"`
	RepeatActionCount         int                       `json:"repeat_action_count"`
	RepeatActionRatio         float64                   `json:"repeat_action_ratio"`
	ApproachWithdrawCount     int                       `json:"approach_withdraw_count"`
	WithdrawApproachCount     int                       `json:"withdraw_approach_count"`
	WithdrawWithdrawCount     int                       `json:"withdraw_withdraw_count"`
	SpaceSpaceCount           int                       `json:"space_space_count"`
	MaxRomanticAttraction     float64                   `json:"max_romantic_attraction"`
	MaxSexualAttraction       float64                   `json:"max_sexual_attraction"`
	StepsAt095Plus            int                       `json:"steps_at_095_plus"`
	StepsAt10                 int                       `json:"steps_at_10"`
	UpperClampCount           int                       `json:"upper_clamp_count"`
	RelationshipFirstStep     int                       `json:"relationship_first_confirmed_step"`
	Funnels                   map[ActionType]*ActionFunnel `json:"funnels"`
}

func NewMetrics() *Metrics {
	funnels := make(map[ActionType]*ActionFunnel)
	for _, a := range AllActions() {
		funnels[a] = &ActionFunnel{
			DropOffReasons: make(map[string]int),
		}
	}
	return &Metrics{
		Funnels: funnels,
	}
}

func (m *Metrics) RecordDecision(res DecisionResult) {
	m.DecisionOpportunities++
	for _, el := range res.EligibilityResults {
		f := m.Funnels[el.Action]
		f.Generated++
		m.GeneratedCandidates++
		if el.Eligible {
			f.Eligible++
			f.Scored++
			m.EligibleCandidates++
		} else {
			reason := el.Reason
			if reason == "" {
				reason = "precondition_failed"
			}
			f.DropOffReasons[reason]++
		}
	}

	m.SelectedActions++
	if f, ok := m.Funnels[res.SelectedAction]; ok {
		f.Selected++
	}
	for _, bd := range res.UtilityBreakdowns {
		if bd.Action != res.SelectedAction {
			m.Funnels[bd.Action].DropOffReasons["not_selected_by_softmax"]++
		}
	}
}

func (m *Metrics) RecordExecution(rec ActionExecutionRecord) {
	f := m.Funnels[rec.Action]
	if rec.Execution == "executed" {
		m.ExecutedActions++
		if f != nil {
			f.Executed++
		}
		if IsIdleAction(rec.Action) {
			m.IdleActions++
		}
		switch rec.Action {
		case ActionApproach:
			m.Approaches++
		case ActionStartConversation:
			m.ConversationsStarted++
		case ActionInvite:
			m.InvitationsSent++
			if rec.Response == "accepted" {
				m.InvitationsAccepted++
			} else if rec.Response == "declined" {
				m.InvitationsDeclined++
			}
		case ActionExpressRomanticInterest:
			m.RomanticExpressions++
		case ActionExpressSexualInterest:
			m.SexualInterestExpressions++
		case ActionProposeRelationship:
			m.RelationshipProposals++
			if rec.Response == "accepted" {
				m.ConfirmedRelationships++
			}
		case ActionIntimateInteraction:
			m.IntimateInteractions++
		case ActionRequestSpace:
			m.SpaceRequests++
		case ActionWithdraw:
			m.Withdrawals++
		case ActionEndRelationship:
			m.EndedRelationships++
		}
		if rec.Response != "" && rec.Response != "none" && f != nil {
			f.Responded++
			if rec.Response == "declined" {
				f.DropOffReasons["partner_declined"]++
			}
		}
	} else {
		m.BlockedActions++
		if f != nil && rec.BlockReason != "" {
			f.DropOffReasons[rec.BlockReason]++
		}
	}
}
