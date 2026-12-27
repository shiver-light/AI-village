package psychsexual

import (
	"math"
	"math/rand"
)

// ResolveAction 为两阶段分层决策的第二阶段：根据宏观意图、情境、亲密度与角色偏好，
// 从具体动作目录中硬过滤并按 Softmax 抽样解析出具体动作。
func ResolveAction(
	rng *rand.Rand,
	traits Traits,
	res ActionResult,
	sig ContextSignal,
	intimacy, trust float64,
	catalog []ConcreteAction,
) *ConcreteAction {
	return ResolveActionWithHabituation(rng, traits, res, sig, intimacy, trust, 0, catalog)
}

// ResolveActionWithHabituation 在 ResolveAction 基础上纳入私密习惯化对高私密常规/服从动作效用的反作用。
func ResolveActionWithHabituation(
	rng *rand.Rand,
	traits Traits,
	res ActionResult,
	sig ContextSignal,
	intimacy, trust, habituation float64,
	catalog []ConcreteAction,
) *ConcreteAction {
	return resolveActionInternal(rng, traits, State{Habituation: habituation}, Traits{}, State{}, false, res, sig, intimacy, trust, catalog)
}

// ResolveActionWithState 在开启演化时优先读取动态偏好权重与解锁状态。
func ResolveActionWithState(
	rng *rand.Rand,
	traits Traits,
	st State,
	enableEvo bool,
	res ActionResult,
	sig ContextSignal,
	intimacy, trust float64,
	catalog []ConcreteAction,
) *ConcreteAction {
	return resolveActionInternal(rng, traits, st, Traits{}, State{GroupStage: st.GroupStage}, enableEvo, res, sig, intimacy, trust, catalog)
}

// ResolveActionCoupled 在双人耦合场景中额外校验双方阶段对称性门控。
func ResolveActionCoupled(
	rng *rand.Rand,
	traits Traits,
	st State,
	partnerGroupStage int,
	enableEvo bool,
	res ActionResult,
	sig ContextSignal,
	intimacy, trust float64,
	catalog []ConcreteAction,
) *ConcreteAction {
	return resolveActionInternal(rng, traits, st, Traits{}, State{GroupStage: partnerGroupStage}, enableEvo, res, sig, intimacy, trust, catalog)
}

// ResolveActionWithPartner 在双人协商场景中结合伴侣的完整特质与演化状态过滤候选动作。
func ResolveActionWithPartner(
	rng *rand.Rand,
	traits Traits,
	st State,
	partnerTraits Traits,
	partnerState State,
	enableEvo bool,
	res ActionResult,
	sig ContextSignal,
	intimacy, trust float64,
	catalog []ConcreteAction,
) *ConcreteAction {
	return resolveActionInternal(rng, traits, st, partnerTraits, partnerState, enableEvo, res, sig, intimacy, trust, catalog)
}

func resolveActionInternal(
	rng *rand.Rand,
	traits Traits,
	st State,
	partnerTraits Traits,
	partnerState State,
	enableEvo bool,
	res ActionResult,
	sig ContextSignal,
	intimacy, trust float64,
	catalog []ConcreteAction,
) *ConcreteAction {
	if res.Action == ActionIgnore || res.Action == ActionWithdraw {
		return nil
	}

	privacy := clamp(sig.Privacy, 0, 1)
	uActClamped := clamp(res.Metrics.UAct, 0, 1)
	habituation := st.Habituation
	minGroupSIS2 := traits.MinGroupSIS2
	if minGroupSIS2 <= 0 {
		minGroupSIS2 = traits.MinSIS2
		if minGroupSIS2 <= 0 {
			minGroupSIS2 = 0.15
		}
	}
	groupUnlocked := enableEvo && st.CurrGroupPref >= 0.30 && st.CurrSIS2 <= 0.45 && minGroupSIS2 <= 0.35

	type scored struct {
		act   ConcreteAction
		score float64
	}
	candidates := make([]scored, 0, len(catalog))
	for _, act := range catalog {
		if act.ParentAction != res.Action {
			continue
		}
		if intimacy < act.MinIntimacy {
			continue
		}
		if privacy < act.MinPrivacy || privacy > act.MaxPrivacy {
			continue
		}
		if act.Type == PrefGroup && traits.HardLimits[PrefGroup] && !groupUnlocked {
			continue
		}
		if enableEvo {
			if act.MinNTRStage > 0 && st.NTRStage < act.MinNTRStage {
				continue
			}
			if !act.RequireSymmetry && act.MinGroupStage > 0 && st.GroupStage < act.MinGroupStage {
				continue
			}
		}
		if act.RequireSymmetry {
			if trust < 0.75 {
				continue
			}
			pMinGroupSIS2 := partnerTraits.MinGroupSIS2
			if pMinGroupSIS2 <= 0 {
				pMinGroupSIS2 = partnerTraits.MinSIS2
				if pMinGroupSIS2 <= 0 {
					pMinGroupSIS2 = 0.15
				}
			}
			partnerGroupUnlocked := enableEvo && partnerState.CurrGroupPref >= 0.30 && partnerState.CurrSIS2 <= 0.45 && pMinGroupSIS2 <= 0.35
			if partnerTraits.HardLimits[PrefGroup] && !partnerGroupUnlocked {
				continue
			}
			diff := st.GroupStage - partnerState.GroupStage
			if diff < 0 {
				diff = -diff
			}
			bothGroupReady := st.GroupStage >= 2 && partnerState.GroupStage >= 2 && diff <= 1
			ntrNegotiated := (st.NTRStage >= 2 && partnerState.GroupStage >= 2) || (partnerState.NTRStage >= 2 && st.GroupStage >= 2)
			if !bothGroupReady && !ntrNegotiated {
				continue
			}
		}
		if act.RequireFetishCue && !sig.HasFetishCue {
			continue
		}

		prefWeight := traits.Preferences[act.Type]
		if enableEvo {
			switch act.Type {
			case PrefExhibitionism:
				prefWeight = st.CurrExhPref
			case PrefNTR:
				prefWeight = st.CurrNTRPref
			case PrefGroup:
				prefWeight = st.CurrGroupPref
				if act.RequireSymmetry && st.NTRStage >= 2 && prefWeight < st.CurrNTRPref*0.85 {
					prefWeight = st.CurrNTRPref * 0.85
				}
			}
		}
		contextBonus := 0.0
		if act.Type == PrefSMSub && sig.OffloadCue > 0.3 {
			contextBonus += 0.25
		}
		if act.Type == PrefExhibitionism && privacy < 0.45 {
			contextBonus += 0.25
		}
		score := prefWeight + 0.3*(1.0-math.Abs(act.Intensity-uActClamped)) + contextBonus
		if habituation > 0 && privacy >= 0.65 && (act.Type == PrefVanilla || act.Type == PrefSMSub) {
			score *= 1.0 - 0.35*clamp(habituation, 0, 1)
		}
		candidates = append(candidates, scored{act: act, score: score})
	}

	if len(candidates) == 0 {
		return nil
	}

	// 数值稳定的 Softmax 抽样
	maxS := candidates[0].score
	for i := 1; i < len(candidates); i++ {
		if candidates[i].score > maxS {
			maxS = candidates[i].score
		}
	}
	tau := traits.Tau
	if tau <= 1e-6 {
		tau = 0.15
	}
	exps := make([]float64, len(candidates))
	sumExp := 0.0
	for i, c := range candidates {
		v := math.Exp((c.score - maxS) / tau)
		if math.IsNaN(v) || math.IsInf(v, 0) {
			v = 0
		}
		exps[i] = v
		sumExp += v
	}

	chosenIdx := 0
	if rng != nil && sumExp > 0 {
		r := rng.Float64() * sumExp
		cum := 0.0
		for i, v := range exps {
			cum += v
			if r <= cum {
				chosenIdx = i
				break
			}
		}
	} else {
		for i := 1; i < len(candidates); i++ {
			if candidates[i].score > candidates[chosenIdx].score {
				chosenIdx = i
			}
		}
	}

	picked := candidates[chosenIdx].act
	return &picked
}

// CompatScore 计算响应方对发起方具体偏好类型的兼容度（支持 SM_Sub <-> SM_Dom 与 PrefNTR <-> PrefGroup 互补）。
func CompatScore(responderTraits Traits, actType PrefType) float64 {
	if responderTraits.Preferences == nil {
		return 0.5
	}
	switch actType {
	case PrefSMSub:
		return math.Max(responderTraits.Preferences[PrefSMDom], responderTraits.Preferences[PrefSMSub])
	case PrefSMDom:
		return math.Max(responderTraits.Preferences[PrefSMSub], responderTraits.Preferences[PrefSMDom])
	case PrefNTR:
		return math.Max(responderTraits.Preferences[PrefNTR], responderTraits.Preferences[PrefGroup])
	case PrefGroup:
		return math.Max(responderTraits.Preferences[PrefGroup], responderTraits.Preferences[PrefNTR])
	default:
		return responderTraits.Preferences[actType]
	}
}
