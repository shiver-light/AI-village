package psychsexualadapter

import (
	"fmt"
	"hash/fnv"
	"math"

	"between-mountains/engine/internal/agent"
	"between-mountains/engine/internal/config"
	"psychsexual"
)

// DeriveAgentSeed deterministically derives a per-agent RNG seed from worldSeed and agentID.
func DeriveAgentSeed(worldSeed int64, agentID string) int64 {
	h := fnv.New64a()
	_, _ = fmt.Fprintf(h, "%d|%s", worldSeed, agentID)
	return int64(h.Sum64())
}

// ResolveTraits resolves psychsexual.Traits using the strict 3-tier priority order:
// 1. Explicit character config (*float64 fields, preserving explicit 0.0)
// 2. Personality-based heuristic derivation (if traitDerivationEnabled)
// 3. Module default_traits
// Note: New preference types (Group, Fetish, Voyeurism, Humiliation) are NEVER auto-derived.
func ResolveTraits(
	ag *agent.Agent,
	explicit *config.PsychSexualTraitsConfig,
	modCfg config.PsychSexualModuleConfig,
) (psychsexual.Traits, string) {
	def := modCfg.PsychSexual.DefaultTraits
	base := psychsexual.Traits{
		SES:          def.SES,
		SIS1:         def.SIS1,
		SIS2:         def.SIS2,
		Wet:          def.Wet,
		Gamma:        def.Gamma,
		AlphaGap:     def.AlphaGap,
		LambdaP:      def.LambdaP,
		LambdaC:      def.LambdaC,
		Tau:          def.Tau,
		MinSIS1:      def.MinSIS1,
		MinSIS2:      def.MinSIS2,
		MinAlphaGap:  def.MinAlphaGap,
		MinGroupSIS2: def.MinGroupSIS2,
		Plasticity:   def.Plasticity,
		Preferences:  map[psychsexual.PrefType]float64{psychsexual.PrefVanilla: 0.7},
		HardLimits:   map[psychsexual.PrefType]bool{},
	}
	if base.LambdaP <= 0 {
		base.LambdaP = 0.15
	}
	if base.LambdaC <= 0 {
		base.LambdaC = 0.60
	}
	if base.Tau <= 0 {
		base.Tau = 0.15
	}
	if base.Plasticity <= 0 {
		base.Plasticity = 0.50
	}

	source := "default"
	if modCfg.PsychSexual.TraitDerivationEnabled && ag != nil {
		derived := DeriveTraitsFromAgent(ag)
		// Preserve default evolution bounds unless explicitly configured
		derived.MinSIS1 = math.Min(base.MinSIS1, derived.SIS1)
		derived.MinSIS2 = math.Min(base.MinSIS2, derived.SIS2)
		derived.MinAlphaGap = math.Min(base.MinAlphaGap, derived.AlphaGap)
		derived.MinGroupSIS2 = math.Min(base.MinGroupSIS2, derived.SIS2)
		derived.Plasticity = base.Plasticity
		base = derived
		source = "derived"
	}

	if explicit == nil {
		return base, source
	}

	hasExplicit := false
	allExplicit := true
	applyPtr := func(dst *float64, ptr *float64) {
		if ptr != nil {
			*dst = *ptr
			hasExplicit = true
		} else {
			allExplicit = false
		}
	}

	applyPtr(&base.SES, explicit.SES)
	applyPtr(&base.SIS1, explicit.SIS1)
	applyPtr(&base.SIS2, explicit.SIS2)
	applyPtr(&base.Wet, explicit.Wet)
	applyPtr(&base.Gamma, explicit.Gamma)
	applyPtr(&base.AlphaGap, explicit.AlphaGap)
	applyPtr(&base.LambdaP, explicit.LambdaP)
	applyPtr(&base.LambdaC, explicit.LambdaC)
	applyPtr(&base.Tau, explicit.Tau)
	applyPtr(&base.MinSIS1, explicit.MinSIS1)
	applyPtr(&base.MinSIS2, explicit.MinSIS2)
	applyPtr(&base.MinAlphaGap, explicit.MinAlphaGap)
	applyPtr(&base.MinGroupSIS2, explicit.MinGroupSIS2)
	applyPtr(&base.Plasticity, explicit.Plasticity)

	// Ensure valid floor relationships even when only base trait or only floor was explicit
	if explicit.MinSIS1 == nil && base.MinSIS1 > base.SIS1 {
		base.MinSIS1 = base.SIS1
	}
	if explicit.MinSIS2 == nil && base.MinSIS2 > base.SIS2 {
		base.MinSIS2 = base.SIS2
	}
	if explicit.MinGroupSIS2 == nil && base.MinGroupSIS2 > base.SIS2 {
		base.MinGroupSIS2 = base.SIS2
	}
	if explicit.MinAlphaGap == nil && base.MinAlphaGap > base.AlphaGap {
		base.MinAlphaGap = base.AlphaGap
	}

	if len(explicit.Preferences) > 0 {
		hasExplicit = true
		if base.Preferences == nil {
			base.Preferences = make(map[psychsexual.PrefType]float64, len(explicit.Preferences))
		}
		for k, v := range explicit.Preferences {
			base.Preferences[psychsexual.PrefType(k)] = v
		}
	}
	if explicit.HardLimits != nil {
		hasExplicit = true
		base.HardLimits = make(map[psychsexual.PrefType]bool, len(explicit.HardLimits))
		for k, v := range explicit.HardLimits {
			base.HardLimits[psychsexual.PrefType(k)] = v
		}
	}

	if hasExplicit {
		if allExplicit {
			source = "explicit"
		} else {
			source = "explicit+" + source
		}
	}
	return base, source
}
