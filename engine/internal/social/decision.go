package social

import (
	"context"
	"math"
	"math/rand"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/emotion"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/memory"
	"between-mountains/engine/internal/needs"
	"between-mountains/engine/internal/perception"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/relationship"
)

type CandidateAgent struct {
	ID          string
	Name        string
	HomeID      string
	WorkplaceID string
	Likes       []string
	IsVisible   bool
	X           float64
	Y           float64
	IsBusy      bool
	IsSleeping  bool
	Relation    relationship.Relationship
}

type PsychProposal struct {
	TargetID        string
	TargetName      string
	Intent          string // "Probe", "Initiate", "Fantasy", "Withdraw"
	DriveScore      float64
	RestBonus       float64
	CausalID        string
	AdultOK         bool
	BoundaryOK      bool
	TargetBusy      bool
	TargetSleeping  bool
	InteractionType interaction.InteractionType
}

type CompetitionRecord struct {
	NormalBestAction string  `json:"normal_best_action"`
	NormalBestTarget string  `json:"normal_best_target,omitempty"`
	NormalBestScore  float64 `json:"normal_best_score"`
	PsychBestIntent  string  `json:"psych_best_intent,omitempty"`
	PsychBestTarget  string  `json:"psych_best_target,omitempty"`
	PsychBestScore   float64 `json:"psych_best_score"`
	WinnerSource     string  `json:"winner_source"` // "normal" | "psychsexual" | "combined" | "none"
	WinnerAction     string  `json:"winner_action"`
	WinnerTarget     string  `json:"winner_target,omitempty"`
	WinnerScore      float64 `json:"winner_score"`
	BlockedReason    string  `json:"blocked_reason,omitempty"`
}

type SocialDecisionInput struct {
	ObserverID     string
	ObserverName   string
	ObserverTraits personality.Traits
	ObserverNeeds  needs.State
	ObserverEmo    emotion.State
	ObserverLikes  []string
	SocialFatigue  float64
	Pos            config.Point
	Hour           int
	IsNight        bool
	WorldTime      int64
	Perception     perception.Perception
	Candidates     []CandidateAgent
	PsychProposals []PsychProposal
	Memories       *memory.SocialStore
	SocialCfg      config.SocialConfig
	RNG            *rand.Rand
}

type SocialDecisionOutput struct {
	ShouldSocialize      bool
	TargetID             string
	TargetName           string
	InteractionType      interaction.InteractionType
	Score                float64
	Reason               string
	UseKnownLocID        string // if target not visible, go to known home/workplace
	WinningPsychIntent   string
	WinningPsychCausalID string
	Competition          *CompetitionRecord
}

type SocialDecisionProvider interface {
	Decide(ctx context.Context, input SocialDecisionInput) (SocialDecisionOutput, error)
}

type MockSocialDecisionProvider struct{}

func (m *MockSocialDecisionProvider) Decide(_ context.Context, _ SocialDecisionInput) (SocialDecisionOutput, error) {
	return SocialDecisionOutput{ShouldSocialize: false, Reason: "mock"}, nil
}

type RuleBasedSocialDecisionProvider struct{}

func (p *RuleBasedSocialDecisionProvider) Decide(_ context.Context, in SocialDecisionInput) (SocialDecisionOutput, error) {
	// Respect solitude need & fatigue & night rest
	if in.ObserverNeeds.Hunger < 0.22 || in.ObserverNeeds.Energy < 0.22 {
		return SocialDecisionOutput{ShouldSocialize: false, Reason: "优先满足基本生理需求"}, nil
	}
	if in.SocialFatigue > 0.78 || in.ObserverNeeds.Solitude < 0.22 {
		return SocialDecisionOutput{ShouldSocialize: false, Reason: "社交疲惫或需要独处"}, nil
	}

	needScore := (1.0-in.ObserverNeeds.Social)*0.85 + in.ObserverEmo.Loneliness*0.55 + in.ObserverTraits.Extraversion*0.35 - in.SocialFatigue*0.65
	if needScore < 0.12 && in.ObserverTraits.Extraversion < 0.65 {
		return SocialDecisionOutput{ShouldSocialize: false, Reason: "暂无强烈社交需求"}, nil
	}

	cc := in.SocialCfg.Social.Cooldown
	rejWindow := int64(cc.RejectionMinutes) * 60
	if rejWindow <= 0 {
		rejWindow = 14400
	}
	confWindow := int64(cc.ConflictAvoidanceMinutes) * 60
	if confWindow <= 0 {
		confWindow = 21600
	}
	convWindow := int64(cc.ConversationMinutes) * 60
	if convWindow <= 0 {
		convWindow = 3600
	}

	best := SocialDecisionOutput{Score: 0.28} // Minimum threshold to initiate social interaction
	for _, c := range in.Candidates {
		if c.ID == in.ObserverID || c.IsBusy || c.IsSleeping {
			continue
		}
		// Never track unseen agents' exact coordinates
		if !c.IsVisible && c.Relation.FirstMetAt == 0 {
			continue
		}
		// Avoid repeatedly walking to a home/workplace where the target was just not found
		if !c.IsVisible && in.Memories != nil && in.Memories.HasRecentType(in.ObserverID, c.ID, "search_miss", in.WorldTime, 1800) {
			continue
		}

		dist := 14.0
		knownLoc := ""
		if c.IsVisible {
			dx := c.X - float64(in.Pos.X)
			dy := c.Y - float64(in.Pos.Y)
			dist = math.Sqrt(dx*dx + dy*dy)
		} else {
			// Only head to known workplace during day or home in evening
			if in.Hour >= 8 && in.Hour <= 17 && c.WorkplaceID != "" {
				knownLoc = c.WorkplaceID
			} else if c.HomeID != "" {
				knownLoc = c.HomeID
			} else {
				continue
			}
		}

		shared := 0
		if c.Relation.FirstMetAt > 0 || c.Relation.Familiarity >= 5.0 {
			shared = countShared(in.ObserverLikes, c.Likes)
		}
		affScore := c.Relation.Affection / 100.0 * 0.45
		trustScore := c.Relation.Trust / 100.0 * 0.25
		attrScore := c.Relation.Attraction / 100.0 * 0.35
		curiosityScore := 0.0
		if c.Relation.FirstMetAt == 0 {
			curiosityScore = in.ObserverTraits.Curiosity * 0.35
		}
		sharedScore := float64(shared) * 0.14

		unfinishedScore := 0.0
		hasRecentRej := false
		hasRecentConf := false
		if in.Memories != nil {
			hasRecentRej = in.Memories.HasRecentType(in.ObserverID, c.ID, "rejected_invite", in.WorldTime, rejWindow)
			hasRecentConf = in.Memories.HasRecentType(in.ObserverID, c.ID, "conflict", in.WorldTime, confWindow)
			if in.Memories.CountTypeWith(in.ObserverID, c.ID, "helped_by") > 0 {
				unfinishedScore += 0.22
			}
		}

		recentPenalty := 0.0
		if c.Relation.LastContactAt > 0 && in.WorldTime-c.Relation.LastContactAt < convWindow {
			recentPenalty = 0.45
		}
		rejPenalty := 0.0
		if hasRecentRej {
			rejPenalty = 0.65
		}
		confAvoid := 0.0
		if hasRecentConf || c.Relation.Affection < -25 {
			confAvoid = 0.45 * (0.5 + in.ObserverTraits.Agreeableness)
		}
		// Phase 3.6B-2: Resentment, Disappointment, Avoidance & EmotionalSafety affect candidate score
		ltPenalty := c.Relation.Resentment*0.55 + c.Relation.Disappointment*0.35 + c.Relation.Avoidance*0.45 - (c.Relation.EmotionalSafety-0.5)*0.25
		if c.Relation.Terminated {
			ltPenalty += 1.40
		}
		distCost := math.Min(0.45, dist/35.0)
		noise := 0.0
		if in.RNG != nil {
			noise = (in.RNG.Float64()*2 - 1) * 0.06
		}

		total := needScore + affScore + trustScore + attrScore + curiosityScore + sharedScore + unfinishedScore - distCost - recentPenalty - rejPenalty - confAvoid - ltPenalty + noise
		if total > best.Score {
			typ, reason := pickInteractionType(in, c, hasRecentConf, shared)
			best = SocialDecisionOutput{
				ShouldSocialize: true,
				TargetID:        c.ID,
				TargetName:      c.Name,
				InteractionType: typ,
				Score:           total,
				Reason:          reason,
				UseKnownLocID:   knownLoc,
			}
		}
	}

	if len(in.PsychProposals) > 0 {
		bestNormal := best
		comp := &CompetitionRecord{
			NormalBestAction: "None",
			NormalBestScore:  bestNormal.Score,
			WinnerSource:     "normal",
			WinnerAction:     "None",
			WinnerScore:      bestNormal.Score,
		}
		if bestNormal.ShouldSocialize {
			comp.NormalBestAction = string(bestNormal.InteractionType)
			comp.NormalBestTarget = bestNormal.TargetID
			comp.WinnerAction = comp.NormalBestAction
			comp.WinnerTarget = comp.NormalBestTarget
		}

		for _, pp := range in.PsychProposals {
			switch pp.Intent {
			case "Withdraw":
				comp.PsychBestIntent = "Withdraw"
				comp.PsychBestTarget = pp.TargetID
				comp.PsychBestScore = pp.RestBonus
				if bestNormal.ShouldSocialize && pp.RestBonus > 0.15 && pp.RestBonus >= bestNormal.Score*0.40 {
					best.ShouldSocialize = false
					best.TargetID = ""
					best.TargetName = ""
					best.Score = pp.RestBonus
					best.Reason = "保持个人空间，暂不社交"
					best.WinningPsychIntent = "Withdraw"
					best.WinningPsychCausalID = pp.CausalID
					comp.WinnerSource = "psychsexual"
					comp.WinnerAction = "Withdraw"
					comp.WinnerTarget = ""
					comp.WinnerScore = pp.RestBonus
				}
			case "Fantasy":
				comp.PsychBestIntent = "Fantasy"
				comp.PsychBestTarget = pp.TargetID
				comp.PsychBestScore = pp.DriveScore
				if !bestNormal.ShouldSocialize && pp.DriveScore > 0 {
					best.WinningPsychIntent = "Fantasy"
					best.WinningPsychCausalID = pp.CausalID
					comp.WinnerSource = "psychsexual"
					comp.WinnerAction = "Fantasy"
					comp.WinnerTarget = pp.TargetID
					comp.WinnerScore = pp.DriveScore
				}
			case "Probe", "Initiate":
				comp.PsychBestIntent = pp.Intent
				comp.PsychBestTarget = pp.TargetID
				comp.PsychBestScore = pp.DriveScore
				if !pp.AdultOK || !pp.BoundaryOK {
					comp.BlockedReason = "boundary_or_age_gate"
					continue
				}
				if pp.TargetBusy || pp.TargetSleeping {
					comp.BlockedReason = "target_unavailable"
					continue
				}
				candScore := pp.DriveScore + needScore*0.35
				winnerSource := "psychsexual"
				if bestNormal.ShouldSocialize && bestNormal.TargetID == pp.TargetID {
					candScore = bestNormal.Score + pp.DriveScore
					winnerSource = "combined"
				}
				if candScore >= 0.28 && candScore > best.Score {
					best.ShouldSocialize = true
					best.TargetID = pp.TargetID
					best.TargetName = pp.TargetName
					best.InteractionType = pp.InteractionType
					best.Score = candScore
					best.Reason = "受内在亲密/试探动机驱动，主动接近" + pp.TargetName
					best.WinningPsychIntent = pp.Intent
					best.WinningPsychCausalID = pp.CausalID
					comp.WinnerSource = winnerSource
					comp.WinnerAction = string(pp.InteractionType)
					comp.WinnerTarget = pp.TargetID
					comp.WinnerScore = candScore
				}
			}
		}
		best.Competition = comp
	}

	return best, nil
}

func pickInteractionType(in SocialDecisionInput, c CandidateAgent, hasRecentConf bool, shared int) (interaction.InteractionType, string) {
	if c.Relation.FirstMetAt == 0 {
		return interaction.TypeGreeting, "注意到尚未熟识的居民，主动上前打招呼"
	}
	if (hasRecentConf || c.Relation.Resentment > 0.30) && (in.ObserverTraits.Agreeableness > 0.55 || c.Relation.Guilt > 1.5) {
		return interaction.TypeApologize, "想起先前的分歧或伤痕，想尝试道歉修复关系"
	}
	if (c.Relation.Affection < -25 || c.Relation.Disappointment > 0.35) && (in.ObserverEmo.Anger > 0.35 || in.ObserverTraits.Agreeableness < 0.50) {
		return interaction.TypeArgue, "心怀不满或失望，忍不住上前理论"
	}
	if c.Relation.Attraction >= 25 && c.Relation.Familiarity >= 20 && in.RNG != nil && in.RNG.Float64() < 0.28 {
		return interaction.TypeWalkTogether, "对对方颇有好感，想一起走走聊聊天"
	}
	if in.Memories != nil && in.Memories.CountTypeWith(in.ObserverID, c.ID, "helped_by") > 0 && in.RNG != nil && in.RNG.Float64() < 0.35 {
		return interaction.TypeHelp, "记起曾受对方照应，主动前去帮忙"
	}
	if c.Relation.Familiarity >= 25 && in.Hour >= 11 && in.Hour <= 19 && in.RNG != nil && in.RNG.Float64() < 0.32 {
		return interaction.TypeDrinkTeaTogether, "想邀请熟悉的人一起喝茶聊天"
	}
	if c.Relation.Familiarity >= 20 && !in.IsNight && in.RNG != nil && in.RNG.Float64() < 0.28 {
		return interaction.TypeWalkTogether, "想邀约对方一起在村中散步"
	}
	if shared > 0 || c.Relation.Familiarity >= 10 {
		return interaction.TypeSmallTalk, "想和熟识的邻里聊聊天"
	}
	return interaction.TypeGreeting, "上前友善问候"
}

// EvaluateInvitation determines whether target accepts or rejects an incoming interaction proposal.
func EvaluateInvitation(
	targetTraits personality.Traits,
	targetNeeds needs.State,
	targetEmo emotion.State,
	targetFatigue float64,
	targetIsSleeping bool,
	relToInitiator relationship.Relationship,
	intType interaction.InteractionType,
	hasRecentConflict bool,
	rng *rand.Rand,
) (accepted bool, reason string) {
	if targetIsSleeping || targetNeeds.Energy < 0.18 || targetNeeds.Hunger < 0.18 {
		return false, "精力或饥饿处于紧急状态，婉拒邀请"
	}
	if targetFatigue > 0.85 || targetNeeds.Solitude < 0.15 {
		return false, "需要独处休息，暂时婉拒"
	}
	if intType == interaction.TypeGreeting {
		// Greetings are nearly always acknowledged unless deep hostility
		if relToInitiator.Affection < -60 {
			return false, "因过往敌意选择回避"
		}
		return true, "回应问候"
	}

	score := 0.35 + targetTraits.Agreeableness*0.30 + targetTraits.Extraversion*0.25 - targetTraits.Independence*0.15
	score += relToInitiator.Affection / 100.0 * 0.40
	score += relToInitiator.Trust / 100.0 * 0.25
	score -= targetFatigue * 0.45
	if hasRecentConflict && intType != interaction.TypeApologize {
		score -= 0.45
	}
	if intType == interaction.TypeApologize {
		score += targetTraits.Empathy*0.25 - (1.0-targetTraits.Agreeableness)*0.25
	}
	if rng != nil {
		score += (rng.Float64()*2 - 1) * 0.10
	}

	if score >= 0.42 {
		return true, "愿意接受交流邀请"
	}
	return false, "当前意愿不足或正忙，礼貌拒绝"
}

func countShared(a, b []string) int {
	cnt := 0
	for _, x := range a {
		for _, y := range b {
			if x == y {
				cnt++
				break
			}
		}
	}
	return cnt
}
