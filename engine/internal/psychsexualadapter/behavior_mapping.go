package psychsexualadapter

import (
	"fmt"
	"math"
	"sort"

	"between-mountains/engine/internal/behavior"
	"psychsexual"
)

// MappedBehaviorCandidate represents a world-level Utility AI behavior candidate
// derived from an agent's psychsexual state, preferences, and target evaluations.
// Romantic courtship (ActionExpressInterest) is intentionally decoupled and never produced here.
type MappedBehaviorCandidate struct {
	ActionType       behavior.ActionType `json:"action_type"`
	TargetAgentID    string              `json:"target_agent_id,omitempty"`
	TargetLocID      string              `json:"target_loc_id,omitempty"`
	SubType          string              `json:"sub_type"`
	Intent           psychsexual.Action  `json:"intent"`
	CausalID         string              `json:"causal_id"`
	Score            float64             `json:"score"`
	DurationSec      int64               `json:"duration_sec"`
	Reason           string              `json:"reason"`
	UtilityBreakdown map[string]float64  `json:"utility_breakdown"`
}

// TargetWorldView provides read-only world availability & boundary status for a target agent.
type TargetWorldView struct {
	LocID            string
	DistTiles        float64
	Busy             bool
	Sleeping         bool
	Age              int
	BoundaryOK       bool
	Disappointment   float64
	AttractionSexual float64
}

// MapBehaviorCandidates maps an adult agent's psychsexual parameters and target evaluations
// into semantically distinct world behavior candidates for unified Utility AI competition.
func (m *RuntimeManager) MapBehaviorCandidates(
	agentID string,
	worldTime int64,
	isNight bool,
	cooldowns map[behavior.ActionType]int64,
	lookupTarget func(targetID string) TargetWorldView,
) []MappedBehaviorCandidate {
	if !m.IsActiveMode() {
		return nil
	}
	m.mu.RLock()
	defer m.mu.RUnlock()

	ar, ok := m.Agents[agentID]
	if !ok || ar == nil || ar.Engine == nil {
		return nil
	}

	st := ar.Engine.State
	tr := ar.BaselineTraits
	aPhys := st.APhys
	aFree := ar.LastAFree
	sis1 := st.CurrSIS1
	sis2 := st.CurrSIS2
	alphaGap := st.CurrAlphaGap
	weightScale := 0.75 + clamp01(m.ActiveDriveWeight)*0.45

	onCooldown := func(at behavior.ActionType) bool {
		if cooldowns == nil {
			return false
		}
		return worldTime < cooldowns[at]
	}

	var uFan float64
	if ar.SelfEvaluation != nil {
		uFan = ar.SelfEvaluation.UFan
	}
	for _, ev := range ar.TargetEvaluations {
		if ev != nil && ev.UFan > uFan {
			uFan = ev.UFan
		}
	}

	var out []MappedBehaviorCandidate

	// 1. Private Moment / Fantasy (high AlphaGap, high SIS1, or strong Roleplay_AGP / UFan)
	if !onCooldown(behavior.ActionPsychPrivateMoment) && (uFan >= 0.18 || aPhys >= 0.15) {
		subType := "private_fantasy"
		agpPref := tr.Preferences[psychsexual.PrefRoleplayAGP]
		reason := "独自退回私密空间平复并沉浸于内心幻想"
		if agpPref >= 0.55 {
			subType = "agp_roleplay"
			reason = "独自在私密空间进行自我形象投射与幻想"
		}
		rawScore := 0.18 + uFan*0.42 + alphaGap*0.18 + sis1*0.10 + aPhys*0.12 - sis2*0.05 + agpPref*0.08
		score := clamp01(rawScore) * weightScale
		out = append(out, MappedBehaviorCandidate{
			ActionType:  behavior.ActionPsychPrivateMoment,
			SubType:     subType,
			Intent:      psychsexual.ActionFantasy,
			CausalID:    m.Telemetry.NextCausalID(),
			Score:       score,
			DurationSec: 900,
			Reason:      reason,
			UtilityBreakdown: map[string]float64{
				"u_fan":     uFan,
				"alpha_gap": alphaGap,
				"sis1":      sis1,
				"a_phys":    aPhys,
				"agp_pref":  agpPref,
				"raw_score": rawScore,
			},
		})
	}

	// 2. Boundary Withdraw (ShameBroken, active Cooldown/Refractory, or Withdraw intent)
	if !onCooldown(behavior.ActionPsychBoundaryWithdraw) &&
		(st.ShameMode == psychsexual.ShameBroken || st.CooldownSec > 0 || st.RefractorySec > 0 || ar.LastResult.Action == psychsexual.ActionWithdraw) {
		shameBonus := 0.0
		if st.ShameMode == psychsexual.ShameBroken {
			shameBonus = 0.25
		}
		cdBonus := 0.0
		if st.CooldownSec > 0 || st.RefractorySec > 0 {
			cdBonus = 0.18
		}
		rawScore := 0.15 + sis1*0.30 + sis2*0.20 + shameBonus + cdBonus
		score := clamp01(rawScore) * weightScale
		out = append(out, MappedBehaviorCandidate{
			ActionType:  behavior.ActionPsychBoundaryWithdraw,
			SubType:     "boundary_cooldown",
			Intent:      psychsexual.ActionWithdraw,
			CausalID:    m.Telemetry.NextCausalID(),
			Score:       score,
			DurationSec: 900,
			Reason:      "情绪或边界受挫，主动拉开距离冷静独处",
			UtilityBreakdown: map[string]float64{
				"sis1":        sis1,
				"sis2":        sis2,
				"shame_bonus": shameBonus,
				"cd_bonus":    cdBonus,
				"raw_score":   rawScore,
			},
		})
	}

	// 3. Public/Semi-public Voyeurism or Exhibitionism observation
	voyPref := tr.Preferences[psychsexual.PrefVoyeurism]
	exhPref := math.Max(tr.Preferences[psychsexual.PrefExhibitionism], st.CurrExhPref)
	if !isNight && !onCooldown(behavior.ActionPsychVoyeurObserve) && st.CooldownSec <= 0 && (voyPref >= 0.45 || exhPref >= 0.45) {
		subType := "voyeur_observe"
		prefVal := voyPref
		locID := "square"
		reason := "在公共场所保持距离观察人群与氛围"
		if exhPref > voyPref {
			subType = "exhibition_display"
			prefVal = exhPref
			locID = "tea_house"
			reason = "在半公开环境中寻求被注视的微妙刺激"
		}
		rawScore := 0.12 + prefVal*0.38 + aPhys*0.18 + aFree*0.15 - sis2*0.22
		if rawScore > 0.10 {
			out = append(out, MappedBehaviorCandidate{
				ActionType:  behavior.ActionPsychVoyeurObserve,
				TargetLocID: locID,
				SubType:     subType,
				Intent:      psychsexual.ActionProbe,
				CausalID:    m.Telemetry.NextCausalID(),
				Score:       clamp01(rawScore) * weightScale,
				DurationSec: 900,
				Reason:      reason,
				UtilityBreakdown: map[string]float64{
					"pref":      prefVal,
					"a_phys":    aPhys,
					"a_free":    aFree,
					"sis2_pen":  -sis2 * 0.22,
					"raw_score": rawScore,
				},
			})
		}
	} else if !isNight && !onCooldown(behavior.ActionPsychVoyeurObserve) && st.CooldownSec <= 0 && st.RefractorySec <= 0 &&
		st.ShameMode != psychsexual.ShameBroken && (tr.SES >= 0.60 || aPhys >= 0.12 || uFan >= 0.18 || st.CurrAlphaGap < 0.70) {
		// 3b. Psychsexual-only social encounter seeking: visit public hotspots so agents
		// can physically meet potential partners even when Entertainment/Social are Off.
		hotspots := [3]string{"tea_house", "square", "market"}
		var h uint32
		for i := 0; i < len(agentID); i++ {
			h = h*31 + uint32(agentID[i])
		}
		locID := hotspots[(uint64(worldTime/1800)+uint64(h))%3]
		rawScore := 0.22 + tr.SES*0.22 + aPhys*0.18 + aFree*0.15 - sis1*0.15 - sis2*0.10
		if rawScore > 0.12 {
			out = append(out, MappedBehaviorCandidate{
				ActionType:  behavior.ActionPsychVoyeurObserve,
				TargetLocID: locID,
				SubType:     "psych_seek_encounter",
				Intent:      psychsexual.ActionProbe,
				CausalID:    m.Telemetry.NextCausalID(),
				Score:       clamp01(rawScore) * weightScale,
				DurationSec: 900,
				Reason:      "在茶馆/广场/集市等公共场所走动，寻找可能产生交集的对象",
				UtilityBreakdown: map[string]float64{
					"ses":       tr.SES,
					"a_phys":    aPhys,
					"a_free":    aFree,
					"sis1_pen":  -sis1 * 0.15,
					"sis2_pen":  -sis2 * 0.10,
					"raw_score": rawScore,
				},
			})
		}
	}

	// 4. Dyadic Target Candidates (FlirtProbe & IntimateInvite)
	tids := make([]string, 0, len(ar.TargetEvaluations))
	for tid := range ar.TargetEvaluations {
		tids = append(tids, tid)
	}
	sort.Strings(tids)

	for _, tid := range tids {
		ev := ar.TargetEvaluations[tid]
		if ev == nil || (ev.ExpiresAt > 0 && worldTime > ev.ExpiresAt) {
			continue
		}
		if lookupTarget == nil {
			continue
		}
		tw := lookupTarget(tid)
		if tw.Age < m.MinAdultAge || !tw.BoundaryOK || tw.Busy || tw.Sleeping {
			continue
		}
		if st.CooldownSec > 0 || st.RefractorySec > 0 {
			continue
		}
		distPen := math.Min(0.25, tw.DistTiles/80.0)
		causalID := ev.LastCausalID
		if causalID == "" {
			causalID = m.Telemetry.NextCausalID()
		}

		// 4a. PsychFlirtProbe
		if !onCooldown(behavior.ActionPsychFlirtProbe) && ev.UAct >= 0.12 {
			subType := "gentle_affection_probe"
			if tr.Preferences[psychsexual.PrefSMSub] >= 0.60 || tr.Preferences[psychsexual.PrefSMDom] >= 0.60 {
				subType = "sm_sensory_probe"
			} else if st.CurrNTRPref >= 0.55 || st.CurrGroupPref >= 0.55 {
				subType = "taboo_probe"
			}
			histMod := ev.DirectionalDepend*0.10 + tw.AttractionSexual*0.12 - ev.DirectionalHabit*0.12 - tw.Disappointment*0.28
			if ev.TrustSnapshot < 0.30 {
				histMod -= 0.15
			}
			rawScore := 0.16 + ev.UAct*0.45 + aFree*0.18 + ev.PerceivedReciprocity*0.15 + st.Dependence*0.08 + histMod - sis1*0.14 - distPen
			if rawScore > 0.12 {
				out = append(out, MappedBehaviorCandidate{
					ActionType:    behavior.ActionPsychFlirtProbe,
					TargetAgentID: tid,
					TargetLocID:   tw.LocID,
					SubType:       subType,
					Intent:        psychsexual.ActionProbe,
					CausalID:      causalID,
					Score:         clamp01(rawScore) * weightScale,
					DurationSec:   600,
					Reason:        fmt.Sprintf("向目标进行隐晦试探与情绪试音 (%s)", subType),
					UtilityBreakdown: map[string]float64{
						"u_act":       ev.UAct,
						"a_free":      aFree,
						"reciprocity": ev.PerceivedReciprocity,
						"hist_mod":    histMod,
						"sis1_pen":    -sis1 * 0.14,
						"dist_pen":    -distPen,
						"raw_score":   rawScore,
					},
				})
			}
		}

		// 4b. PsychIntimateInvite
		if !onCooldown(behavior.ActionPsychIntimateInvite) && (ev.Intent == psychsexual.ActionInitiate || ev.UAct >= ev.ActionThreshold*0.85) {
			subType := "intimate_closeness"
			switch {
			case tr.Preferences[psychsexual.PrefSMSub] >= 0.65 || tr.Preferences[psychsexual.PrefSMDom] >= 0.65:
				subType = "sm_power_exchange"
			case tr.Preferences[psychsexual.PrefRoleplayAGP] >= 0.65:
				subType = "agp_projection"
			case tr.Preferences[psychsexual.PrefHumiliation] >= 0.60:
				subType = "humiliation_play"
			case st.CurrGroupPref >= 0.55 || st.CurrNTRPref >= 0.60:
				subType = "group_or_ntr_negotiation"
			}
			shameInvBonus := 0.0
			if st.ShameMode == psychsexual.ShameInverted {
				shameInvBonus = 0.12
			}
			histMod := ev.DirectionalDepend*0.12 + tw.AttractionSexual*0.15 - ev.DirectionalHabit*0.14 - tw.Disappointment*0.32
			rawScore := 0.18 + (ev.UAct-ev.ActionThreshold)*0.40 + aFree*0.22 + tr.SES*0.12 +
				ev.TrustSnapshot*0.14 + shameInvBonus + histMod - sis2*0.18 - alphaGap*0.22 - st.Habituation*0.08 - distPen
			if rawScore > 0.12 {
				out = append(out, MappedBehaviorCandidate{
					ActionType:    behavior.ActionPsychIntimateInvite,
					TargetAgentID: tid,
					TargetLocID:   tw.LocID,
					SubType:       subType,
					Intent:        psychsexual.ActionInitiate,
					CausalID:      causalID,
					Score:         clamp01(rawScore) * weightScale,
					DurationSec:   900,
					Reason:        fmt.Sprintf("受内在亲密驱动发起深度互动邀约 (%s)", subType),
					UtilityBreakdown: map[string]float64{
						"u_act_net":   ev.UAct - ev.ActionThreshold,
						"a_free":      aFree,
						"ses":         tr.SES,
						"trust":       ev.TrustSnapshot,
						"shame_inv":   shameInvBonus,
						"sis2_pen":    -sis2 * 0.18,
						"alpha_pen":   -alphaGap * 0.22,
						"habit_pen":   -st.Habituation * 0.08,
						"dist_pen":    -distPen,
						"raw_score":   rawScore,
					},
				})
			}
		}
	}

	return out
}
