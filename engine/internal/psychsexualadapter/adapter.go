package psychsexualadapter

import (
	"fmt"
	"math"
	"math/rand"

	"between-mountains/engine/internal/agent"
	"between-mountains/engine/internal/consent"
	"psychsexual"
)

func clamp01(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// DeriveTraitsFromAgent maps a main-world resident's personality traits into psychsexual.Traits,
// including Preferences and HardLimits, without mutating the resident.
func DeriveTraitsFromAgent(ag *agent.Agent) psychsexual.Traits {
	p := ag.Personality
	ses := clamp01(0.40 + 0.35*p.Extraversion + 0.25*p.Openness)
	sis1 := clamp01(0.15 + 0.50*p.Neuroticism + 0.25*(1.0-p.SelfEsteem))
	sis2 := clamp01(0.20 + 0.45*p.Conscientiousness + 0.25*(1.0-p.Openness))
	wet := clamp01(0.20 + 0.35*p.Neuroticism + 0.25*p.Openness)
	gamma := clamp01(0.15 * p.Openness * (1.0 - p.Conscientiousness))
	alphaGap := clamp01(0.10 + 0.50*p.Neuroticism*(1.0-p.Extraversion))

	prefs := map[psychsexual.PrefType]float64{
		psychsexual.PrefVanilla:       clamp01(0.65 + 0.25*p.Agreeableness),
		psychsexual.PrefSMSub:         clamp01(0.15 + 0.35*(1.0-p.Independence) + 0.15*p.Openness),
		psychsexual.PrefSMDom:         clamp01(0.15 + 0.35*p.Independence + 0.15*p.Ambition),
		psychsexual.PrefExhibitionism: clamp01(0.05 + 0.45*p.Extraversion*p.Openness*(1.0-p.Conscientiousness)),
		psychsexual.PrefNTR:           clamp01(0.05 + 0.30*p.Jealousy*p.Openness),
		psychsexual.PrefRoleplayAGP:   clamp01(0.10 + 0.40*p.Openness*p.Curiosity),
	}

	hardLimits := map[psychsexual.PrefType]bool{}
	if p.Conscientiousness > 0.65 || p.Openness < 0.45 {
		hardLimits[psychsexual.PrefExhibitionism] = true
	}
	if p.Jealousy < 0.60 {
		hardLimits[psychsexual.PrefNTR] = true
	}

	return psychsexual.Traits{
		SES:         ses,
		SIS1:        sis1,
		SIS2:        sis2,
		Wet:         wet,
		Gamma:       gamma,
		AlphaGap:    alphaGap,
		LambdaP:     0.15,
		LambdaC:     0.60,
		Tau:         0.15,
		Preferences: prefs,
		HardLimits:  hardLimits,
	}
}

// BuildContextSignal translates main-world agent state (location privacy, emotions, fatigue)
// into a psychsexual.ContextSignal.
func BuildContextSignal(
	actor, target *agent.Agent,
	dtMinutes float64,
	sexCue, perceivedConsent, offloadCue float64,
) psychsexual.ContextSignal {
	privacy := 0.25
	if actor.Indoors {
		privacy = 0.70
		if actor.BuildingID == actor.HomeID || (target != nil && actor.BuildingID == target.HomeID) {
			privacy = 0.90
		}
	}

	negEvent := clamp01(0.5*actor.Emotions.Anger + 0.3*actor.Emotions.Sadness + 0.2*actor.Emotions.Fear)
	perfAnxiety := clamp01(0.4*actor.Emotions.Fear + 0.6*actor.Emotions.Anxiety)
	disinhibition := clamp01(0.5*actor.SocialFatigue + 0.3*(1.0-actor.Needs.Energy))
	if disinhibition > 0.8 {
		disinhibition = 0.8
	}

	return psychsexual.ContextSignal{
		Dt:               dtMinutes,
		NegEvent:         negEvent,
		SexCue:           clamp01(sexCue),
		Privacy:          privacy,
		PerceivedConsent: clamp01(perceivedConsent),
		Disinhibition:    disinhibition,
		PerfAnxiety:      perfAnxiety,
		OffloadCue:       clamp01(offloadCue),
	}
}

// Proposal represents a non-mutating intent proposal produced by the adapter for the main world.
type Proposal struct {
	ActorID        string                      `json:"actor_id"`
	TargetID       string                      `json:"target_id"`
	MacroResult    psychsexual.ActionResult    `json:"macro_result"`
	ConcreteAction *psychsexual.ConcreteAction `json:"concrete_action,omitempty"`
	Allowed        bool                        `json:"allowed"`
	GateReason     string                      `json:"gate_reason,omitempty"`
}

// Adapter bridges a main-world resident pair with an isolated psychsexual.Engine,
// enforcing adult-only and main-world consent/boundary gates before emitting proposals.
type Adapter struct {
	Engine         *psychsexual.Engine
	Catalog        []psychsexual.ConcreteAction
	ConsentManager *consent.Manager
	RNG            *rand.Rand
}

func NewAdapter(actor *agent.Agent, consentMgr *consent.Manager, seed int64) *Adapter {
	traits := DeriveTraitsFromAgent(actor)
	return &Adapter{
		Engine:         psychsexual.NewEngine(traits, seed),
		Catalog:        psychsexual.DefaultActionCatalog(),
		ConsentManager: consentMgr,
		RNG:            rand.New(rand.NewSource(seed + 101)),
	}
}

// EvaluateStep runs Stage 1 (Engine.Step) + Stage 2 (ResolveAction) + main-world safety gates
// (adult >= 18 + consent/HardLimits) and returns an immutable Proposal.
func (a *Adapter) EvaluateStep(
	actor, target *agent.Agent,
	dtMinutes, intimacy, trust, sexCue, perceivedConsent, offloadCue float64,
) Proposal {
	sig := BuildContextSignal(actor, target, dtMinutes, sexCue, perceivedConsent, offloadCue)
	res := a.Engine.Step(sig)
	conc := psychsexual.ResolveAction(a.RNG, a.Engine.Traits, res, sig, intimacy, trust, a.Catalog)

	prop := Proposal{
		ActorID:        actor.ID,
		TargetID:       target.ID,
		MacroResult:    res,
		ConcreteAction: conc,
		Allowed:        true,
	}

	if res.Action == psychsexual.ActionProbe || res.Action == psychsexual.ActionInitiate {
		if actor.Age < 18 || target.Age < 18 {
			prop.Allowed = false
			prop.GateReason = "age_requirement_failed"
			a.Engine.ApplyFeedback(false)
			return prop
		}
		if conc != nil {
			targetTraits := DeriveTraitsFromAgent(target)
			if targetTraits.HardLimits[conc.Type] {
				prop.Allowed = false
				prop.GateReason = fmt.Sprintf("target_hard_limit_%s", conc.Type)
				a.Engine.ApplyFeedback(false)
				return prop
			}
		}
		if a.ConsentManager != nil {
			profA, okA := a.ConsentManager.GetProfile(actor.ID)
			profB, okB := a.ConsentManager.GetProfile(target.ID)
			if (okA && !profA.IsAdult) || (okB && !profB.IsAdult) {
				prop.Allowed = false
				prop.GateReason = "consent_manager_age_failed"
				a.Engine.ApplyFeedback(false)
				return prop
			}
		}
	}

	return prop
}
