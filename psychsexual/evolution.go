package psychsexual

import (
	"fmt"
	"math"
	"math/rand"
)

// EvalStage 根据当前动态抑制与暴露偏好判定所处演化阶段：
// 0=Offload, 1=Sensory, 2=Covert, 3=Public
func EvalStage(currSIS1, currSIS2, currExhPref float64) int {
	if currSIS1 > 0.45 {
		return 0
	}
	if currSIS2 <= 0.25 && currExhPref >= 0.65 {
		return 3
	}
	if currSIS2 <= 0.40 {
		return 2
	}
	return 1
}

// EvalNTRStage 根据当前动态 AlphaGap 判定 NTR 演化阶段 (0~3)。
func EvalNTRStage(currAlphaGap float64) int {
	switch {
	case currAlphaGap >= 0.80:
		return 0
	case currAlphaGap >= 0.45:
		return 1
	case currAlphaGap >= 0.20:
		return 2
	default:
		return 3
	}
}

// EvalGroupStage 根据当前动态 SIS2 与 Group 偏好判定伴侣授权演化阶段 (0~3)。
func EvalGroupStage(currSIS2, currGroupPref float64) int {
	if currGroupPref < 0.25 {
		return 0
	}
	if currGroupPref >= 0.65 && currSIS2 <= 0.30 {
		return 3
	}
	if currGroupPref >= 0.45 && currSIS2 <= 0.45 {
		return 2
	}
	return 1
}

// CoupledEvoSignal 为双人耦合演化所需的伴侣信号与生理状态跃迁信息。
type CoupledEvoSignal struct {
	PartnerPermission     bool
	PartnerConc           *ConcreteAction
	PartnerGroupStage     int
	PartnerTraits         *Traits
	PartnerState          *State
	JustEnteredRefractory bool
	TrustDelta            float64
}

// UpdateCoupledEvolution 处理 NTR AlphaGap 下沉、伴侣授权 Group 下沉、贤者期反噬与被冷落回溯。
func UpdateCoupledEvolution(
	rng *rand.Rand,
	traits Traits,
	st *State,
	act Action,
	conc *ConcreteAction,
	accepted bool,
	hardLimitHit bool,
	privacy float64,
	trust *float64,
	sig CoupledEvoSignal,
) (event string) {
	_ = privacy
	if st == nil || rng == nil || trust == nil {
		return ""
	}

	minSIS1 := traits.MinSIS1
	if minSIS1 <= 0 {
		minSIS1 = math.Min(0.15, traits.SIS1)
	}
	minSIS2 := traits.MinSIS2
	if minSIS2 <= 0 {
		minSIS2 = 0.15
	}
	minGroupSIS2 := traits.MinGroupSIS2
	if minGroupSIS2 <= 0 {
		minGroupSIS2 = minSIS2
	}
	minAlphaGap := traits.MinAlphaGap
	if minAlphaGap <= 0 && traits.AlphaGap > 0 {
		minAlphaGap = traits.AlphaGap
	}
	plasticity := traits.Plasticity
	if plasticity <= 0 {
		plasticity = 0.50
	}

	oldNTRStage := st.NTRStage
	oldGroupStage := st.GroupStage

	// 0. 羞辱破防（RealShameBreak）
	if (act == ActionProbe || act == ActionInitiate) && conc != nil && conc.Type == PrefHumiliation && (*trust < 0.65 || !accepted) {
		*trust = clamp(*trust-0.10, 0, 1)
		st.CurrSIS1 = math.Min(0.95, st.CurrSIS1+0.20)
		st.Cooldown = 3
		st.CooldownSec = 180.0
		st.ShameMode = ShameBroken
		st.Stage = EvalStage(st.CurrSIS1, st.CurrSIS2, st.CurrExhPref)
		return "RealShameBreak"
	}

	// 0b. 奴化依附累积与主导失职冲击（CareFailureShock）
	if st.Dependence >= 0.60 && (((act == ActionProbe || act == ActionInitiate) && !accepted) || sig.TrustDelta < -0.06) {
		st.CurrSIS1 = math.Min(0.95, st.CurrSIS1+0.25)
		st.Dependence = math.Max(0.0, st.Dependence-0.15)
		st.Cooldown = 5
		st.CooldownSec = 300.0
		st.Stage = EvalStage(st.CurrSIS1, st.CurrSIS2, st.CurrExhPref)
		return "CareFailureShock"
	}
	if traits.Preferences[PrefSMSub] >= 0.75 && *trust >= 0.85 && st.Stage >= 1 && accepted && conc != nil && conc.Type == PrefSMSub {
		st.Dependence = math.Min(1.0, st.Dependence+0.03)
	}

	// 1. AGP 双重反噬（SubjectSnapback，优先于普通 NTRBacklash）
	if traits.Preferences[PrefRoleplayAGP] >= 0.75 && st.NTRStage >= 2 && sig.JustEnteredRefractory &&
		conc != nil && (conc.Type == PrefRoleplayAGP || conc.Type == PrefNTR) && conc.Intensity >= 0.65 {
		pSnap := (0.20 + 0.45*(1.0-*trust)) * conc.Intensity
		if rng.Float64() < pSnap {
			st.CurrAlphaGap = math.Min(traits.AlphaGap, st.CurrAlphaGap+0.55+rng.Float64()*0.25)
			st.CurrSIS1 = math.Min(0.90, st.CurrSIS1+0.20+rng.Float64()*0.15)
			*trust = clamp(*trust-0.08, 0, 1)
			st.Cooldown = 3
			st.CooldownSec = 180.0
			st.NTRStage = EvalNTRStage(st.CurrAlphaGap)
			st.Stage = EvalStage(st.CurrSIS1, st.CurrSIS2, st.CurrExhPref)
			return "SubjectSnapback"
		}
	}

	// 1b. A 的贤者期反噬（NTRBacklash）
	if st.NTRStage >= 2 && sig.JustEnteredRefractory && conc != nil && conc.Type == PrefNTR && conc.Intensity >= 0.65 {
		pBacklash := (0.15 + 0.45*(1.0-*trust)) * conc.Intensity
		if rng.Float64() < pBacklash {
			rebound := 0.50 + rng.Float64()*0.25
			st.CurrAlphaGap = math.Min(traits.AlphaGap, st.CurrAlphaGap+rebound)
			*trust = clamp(*trust-0.08, 0, 1)
			st.Cooldown = 3
			st.CooldownSec = 180.0
			st.NTRStage = EvalNTRStage(st.CurrAlphaGap)
			return "NTRBacklash"
		}
	}

	// 2. EX-Change 失衡回溯（AsymmetryRollback：严格限定双方均为对称交换型）
	isSymPair := traits.Preferences[PrefGroup] >= 0.40 && traits.Preferences[PrefNTR] < 0.50 &&
		sig.PartnerTraits != nil && sig.PartnerTraits.Preferences[PrefGroup] >= 0.40 && sig.PartnerTraits.Preferences[PrefNTR] < 0.50
	stageDiff := st.GroupStage - sig.PartnerGroupStage
	if stageDiff < 0 {
		stageDiff = -stageDiff
	}
	if isSymPair && st.GroupStage >= 2 && ((conc != nil && conc.RequireSymmetry && !accepted) || stageDiff > 1) {
		if rng.Float64() < 0.50 {
			*trust = clamp(*trust-0.10, 0, 1)
			st.CurrSIS2 = math.Min(traits.SIS2, st.CurrSIS2+0.18)
			st.GroupStage = EvalGroupStage(st.CurrSIS2, st.CurrGroupPref)
			if sig.PartnerState != nil && sig.PartnerTraits != nil {
				sig.PartnerState.CurrSIS2 = math.Min(sig.PartnerTraits.SIS2, sig.PartnerState.CurrSIS2+0.18)
				sig.PartnerState.GroupStage = EvalGroupStage(sig.PartnerState.CurrSIS2, sig.PartnerState.CurrGroupPref)
			}
			return "AsymmetryRollback"
		}
	}

	// 2b. B 的被冷落回溯（ExclusionRollback）
	if st.GroupStage >= 2 && (act == ActionProbe || act == ActionInitiate) && conc != nil && conc.Type == PrefGroup && !accepted {
		if rng.Float64() < 0.35 {
			st.CurrSIS2 = math.Min(traits.SIS2, st.CurrSIS2+0.15)
			*trust = clamp(*trust-0.06, 0, 1)
			st.GroupStage = EvalGroupStage(st.CurrSIS2, st.CurrGroupPref)
			return "ExclusionRollback"
		}
	}

	// 2c. EX-Change 对称推进（双边 PrefGroup >= 0.40 且无 NTR 主导，支持 probe_group_talk 破冰）
	if isSymPair && accepted && conc != nil && (conc.ID == "probe_group_talk" || conc.Type == PrefGroup) && *trust >= 0.70 && st.Habituation >= 0.20 {
		deltaSIS2 := plasticity * 0.045
		deltaGroup := plasticity * 0.045
		if st.CurrSIS2 > minGroupSIS2 {
			st.CurrSIS2 = math.Max(minGroupSIS2, st.CurrSIS2-deltaSIS2)
		}
		st.CurrGroupPref = math.Min(0.95, st.CurrGroupPref+deltaGroup)
		if traits.Preferences != nil {
			traits.Preferences[PrefGroup] = st.CurrGroupPref
		}
		if sig.PartnerState != nil && sig.PartnerTraits != nil {
			pMinSIS2 := sig.PartnerTraits.MinGroupSIS2
			if pMinSIS2 <= 0 {
				pMinSIS2 = sig.PartnerTraits.MinSIS2
			}
			if sig.PartnerState.CurrSIS2 > pMinSIS2 {
				sig.PartnerState.CurrSIS2 = math.Max(pMinSIS2, sig.PartnerState.CurrSIS2-deltaSIS2)
			}
			sig.PartnerState.CurrGroupPref = math.Min(0.95, sig.PartnerState.CurrGroupPref+deltaGroup)
			if sig.PartnerTraits.Preferences != nil {
				sig.PartnerTraits.Preferences[PrefGroup] = sig.PartnerState.CurrGroupPref
			}
			sig.PartnerState.GroupStage = EvalGroupStage(sig.PartnerState.CurrSIS2, sig.PartnerState.CurrGroupPref)
		}
	}

	// 3. 男 A 的 CurrAlphaGap 下沉（S0 -> S3，含 AGPProjectionMale 破冰）
	isAGPProj := traits.Preferences[PrefRoleplayAGP] >= 0.75 && conc != nil &&
		(conc.ID == "probe_taboo_talk" || conc.ID == "init_safe_roleplay" || conc.ID == "init_proxy_group")
	if accepted && conc != nil && *trust >= 0.65 &&
		((st.Habituation >= 0.25 && (conc.Type == PrefNTR || conc.ID == "probe_taboo_talk" || conc.ID == "init_safe_roleplay")) ||
			(isAGPProj && st.Habituation >= 0.20)) {
		if rng.Float64() < 0.65 {
			deltaGap := plasticity * (0.04 + rng.Float64()*0.06)
			if st.CurrAlphaGap > minAlphaGap {
				st.CurrAlphaGap = math.Max(minAlphaGap, st.CurrAlphaGap-deltaGap)
			}
			if isAGPProj && st.CurrSIS1 > minSIS1 {
				st.CurrSIS1 = math.Max(minSIS1, st.CurrSIS1-plasticity*0.02)
			}
			st.CurrNTRPref = math.Min(0.95, st.CurrNTRPref+plasticity*0.03)
			if traits.Preferences != nil {
				traits.Preferences[PrefNTR] = st.CurrNTRPref
			}
		}
	}

	// 4. 女 B 的伴侣授权下沉（PermissionCue 驱动）
	if sig.PartnerPermission && !hardLimitHit {
		if rng.Float64() < 0.60 {
			deltaSIS2 := plasticity * (0.025 + rng.Float64()*0.035)
			if st.CurrSIS2 > minGroupSIS2 {
				st.CurrSIS2 = math.Max(minGroupSIS2, st.CurrSIS2-deltaSIS2)
			}
			deltaSIS1 := plasticity * 0.015
			if st.CurrSIS1 > minSIS1 {
				st.CurrSIS1 = math.Max(minSIS1, st.CurrSIS1-deltaSIS1)
			}
			st.CurrGroupPref = math.Min(0.95, st.CurrGroupPref+plasticity*(0.03+rng.Float64()*0.04))
			if traits.Preferences != nil {
				traits.Preferences[PrefGroup] = st.CurrGroupPref
			}
			if st.CurrGroupPref >= 0.30 && st.CurrSIS2 <= 0.45 && minGroupSIS2 <= 0.35 && traits.HardLimits != nil && traits.HardLimits[PrefGroup] {
				delete(traits.HardLimits, PrefGroup)
			}
		}
	}

	st.NTRStage = EvalNTRStage(st.CurrAlphaGap)
	st.GroupStage = EvalGroupStage(st.CurrSIS2, st.CurrGroupPref)

	if st.NTRStage != oldNTRStage {
		return fmt.Sprintf("NTRStage%dTo%d", oldNTRStage, st.NTRStage)
	}
	if st.GroupStage != oldGroupStage {
		return fmt.Sprintf("GroupStage%dTo%d", oldGroupStage, st.GroupStage)
	}
	return ""
}

// UpdateEvolution 执行非确定性慢变量演化：私密习惯化、SIS1脱敏、边界松动与风险翻车回退。
func UpdateEvolution(
	rng *rand.Rand,
	traits Traits,
	st *State,
	act Action,
	conc *ConcreteAction,
	accepted bool,
	hardLimitHit bool,
	privacy, trust float64,
) (event string) {
	if st == nil || rng == nil {
		return ""
	}

	minSIS1 := traits.MinSIS1
	if minSIS1 <= 0 {
		minSIS1 = math.Min(0.15, traits.SIS1)
	}
	minSIS2 := traits.MinSIS2
	if minSIS2 <= 0 {
		minSIS2 = 0.15
	}
	plasticity := traits.Plasticity
	if plasticity <= 0 {
		plasticity = 0.50
	}

	oldStage := st.Stage

	// 1. 私密习惯化与自然恢复（仅在静息无互动/退缩且非不应期时缓慢恢复，避免被不应期与正常试探完全抵消）
	if act == ActionInitiate && accepted && privacy >= 0.65 {
		st.Habituation = math.Min(0.85, st.Habituation+0.04+rng.Float64()*0.05)
	} else if st.Refractory == 0 && (act == ActionIgnore || act == ActionWithdraw) {
		st.Habituation = math.Max(0.0, st.Habituation-0.015)
	}

	// 2. 非确定性翻车与创伤回退（低/半公开执行偷感或公开展示时存在撞见风险，或触发硬边界拒绝）
	caught := false
	if act == ActionInitiate && conc != nil && privacy < 0.60 &&
		(conc.ID == "init_covert_task" || conc.ID == "init_public_display") {
		pCaught := (0.60 - privacy) * 0.35
		if rng.Float64() < pCaught {
			caught = true
		}
	}
	if caught || hardLimitHit {
		rebound := 0.15 + rng.Float64()*0.10
		st.CurrSIS2 = math.Min(traits.SIS2, st.CurrSIS2+rebound)
		st.CurrExhPref = math.Max(0.0, st.CurrExhPref-0.15)
		if traits.Preferences != nil {
			traits.Preferences[PrefExhibitionism] = st.CurrExhPref
		}
		st.Cooldown = 3
		st.CooldownSec = 180.0
		st.Stage = EvalStage(st.CurrSIS1, st.CurrSIS2, st.CurrExhPref)
		return "TraumaRollback"
	}

	// 3. 阶段 0 -> 1：SM_Sub 被接受且高信任时触发 SIS1 随机脱敏漂移
	if accepted && conc != nil && conc.Type == PrefSMSub && trust >= 0.55 {
		if rng.Float64() < 0.70 {
			delta := plasticity * (0.02 + rng.Float64()*0.04)
			if st.CurrSIS1 > minSIS1 {
				st.CurrSIS1 = math.Max(minSIS1, st.CurrSIS1-delta)
			}
		}
	}

	// 4. 阶段 1 -> 2 -> 3：习惯化驱动的边界松动与暴露偏好增长
	if (act == ActionProbe || act == ActionInitiate) && accepted &&
		st.CurrSIS1 <= 0.40 && trust >= 0.65 && st.Habituation >= 0.25 {
		if rng.Float64() < 0.35+0.4*st.Habituation {
			deltaSIS2 := plasticity * (0.015 + rng.Float64()*0.035)
			if st.CurrSIS2 > minSIS2 {
				st.CurrSIS2 = math.Max(minSIS2, st.CurrSIS2-deltaSIS2)
			}
			deltaExh := plasticity * (0.02 + rng.Float64()*0.04)
			st.CurrExhPref = math.Min(0.95, st.CurrExhPref+deltaExh)
			if traits.Preferences != nil {
				traits.Preferences[PrefExhibitionism] = st.CurrExhPref
			}
			if st.CurrExhPref >= 0.30 && minSIS2 <= 0.35 && traits.HardLimits != nil && traits.HardLimits[PrefExhibitionism] {
				delete(traits.HardLimits, PrefExhibitionism)
			}
		}
	}

	newStage := EvalStage(st.CurrSIS1, st.CurrSIS2, st.CurrExhPref)
	st.Stage = newStage
	if newStage != oldStage {
		return fmt.Sprintf("Stage%dTo%d", oldStage, newStage)
	}
	return ""
}
