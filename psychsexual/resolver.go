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
	_ = trust
	if res.Action == ActionIgnore || res.Action == ActionWithdraw {
		return nil
	}

	privacy := clamp(sig.Privacy, 0, 1)
	uActClamped := clamp(res.Metrics.UAct, 0, 1)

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

		prefWeight := traits.Preferences[act.Type]
		contextBonus := 0.0
		if act.Type == PrefSMSub && sig.OffloadCue > 0.3 {
			contextBonus += 0.25
		}
		if act.Type == PrefExhibitionism && privacy < 0.45 {
			contextBonus += 0.25
		}
		score := prefWeight + 0.3*(1.0-math.Abs(act.Intensity-uActClamped)) + contextBonus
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

// CompatScore 计算响应方对发起方具体偏好类型的兼容度（支持 SM_Sub <-> SM_Dom 互补）。
func CompatScore(responderTraits Traits, actType PrefType) float64 {
	if responderTraits.Preferences == nil {
		return 0.5
	}
	switch actType {
	case PrefSMSub:
		return math.Max(responderTraits.Preferences[PrefSMDom], responderTraits.Preferences[PrefSMSub])
	case PrefSMDom:
		return math.Max(responderTraits.Preferences[PrefSMSub], responderTraits.Preferences[PrefSMDom])
	default:
		return responderTraits.Preferences[actType]
	}
}
