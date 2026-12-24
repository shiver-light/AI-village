package postintimacy

import (
	"math"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/intimacy"
)

type CurveKind string

const (
	CurveShortTermImpulse CurveKind = "ShortTermImpulse"
	CurveDelayedResponse  CurveKind = "DelayedResponse"
)

// EmotionalAftereffect models an analytical time curve with delta-contribution tracking
// so repeated evaluations or variable time steps NEVER double-apply historical rewards.
type EmotionalAftereffect struct {
	SourceExperienceID          string    `json:"source_experience_id"`
	ParticipantID               string    `json:"participant_id"`
	EffectType                  string    `json:"effect_type"` // Warmth, Attachment, Distance, Dysphoria, Reassurance, Nostalgia
	Kind                        CurveKind `json:"kind"`
	Amplitude                   float64   `json:"amplitude"`
	RiseRatePerHour             float64   `json:"rise_rate_per_hour"`
	DecayRatePerHour            float64   `json:"decay_rate_per_hour"`
	StartedAt                   int64     `json:"started_at"`
	PreviousAppliedContribution float64   `json:"previous_applied_contribution"`
	CurrentContribution         float64   `json:"current_contribution"`
}

// EvaluateCurve computes the analytical effect at elapsedHours >= 0.
func (e *EmotionalAftereffect) EvaluateCurve(elapsedHours float64) float64 {
	if elapsedHours < 0 {
		elapsedHours = 0
	}
	var val float64
	if e.Kind == CurveShortTermImpulse {
		val = e.Amplitude * math.Exp(-e.DecayRatePerHour*elapsedHours)
	} else {
		val = e.Amplitude * (1.0 - math.Exp(-e.RiseRatePerHour*elapsedHours)) * math.Exp(-e.DecayRatePerHour*elapsedHours)
	}
	if math.IsNaN(val) || math.IsInf(val, 0) {
		return 0
	}
	return Clamp01(val)
}

// StepDelta updates CurrentContribution and returns the incremental delta since PreviousAppliedContribution.
func (e *EmotionalAftereffect) StepDelta(now int64) float64 {
	elapsedHours := float64(now-e.StartedAt) / 3600.0
	cur := e.EvaluateCurve(elapsedHours)
	e.PreviousAppliedContribution = e.CurrentContribution
	e.CurrentContribution = cur
	return cur - e.PreviousAppliedContribution
}

// BuildInitialStateAndCurves creates the ImmediateEvaluation and individualized time curves
// from each participant's own IntimacyPsychologyProfile and TargetIntimacyState.
func BuildInitialStateAndCurves(
	expID, agentID, targetID string,
	prof intimacy.IntimacyPsychologyProfile,
	imSt *intimacy.TargetIntimacyState,
	immediatePleasure float64,
	now int64,
	cfg config.PostIntimacyConfig,
) *PostIntimacyState {
	var safety, rom, closeness, shame, anxiety, spaceNeed float64 = 0.5, 0.3, 0.4, 0.0, 0.2, prof.PersonalSpaceNeed
	if imSt != nil {
		safety = imSt.EmotionalSafety
		rom = imSt.RomanticInterest
		closeness = imSt.EmotionalIntimacy
		shame = imSt.Shame
		anxiety = imSt.Attachment.AttachmentAnxiety
	}

	intimToAtt := prof.CouplingWeights["IntimacyToAttachment"]
	if intimToAtt == 0 {
		intimToAtt = 0.35
	}
	maxAmp := cfg.Aftereffects.MaxEffectImpact
	if maxAmp <= 0 {
		maxAmp = 0.45
	}
	stDecay := cfg.Aftereffects.ShortTermDecayPerHour
	if stDecay <= 0 {
		stDecay = 0.20
	}
	dRise := cfg.Aftereffects.DelayedRisePerHour
	if dRise <= 0 {
		dRise = 0.15
	}
	dDecay := cfg.Aftereffects.DelayedDecayPerHour
	if dDecay <= 0 {
		dDecay = 0.015
	}

	// Distinguish immediate pleasure from temporary attachment activation & persistent attachment change
	pleasure := Clamp01(immediatePleasure)
	satisfaction := Clamp01(0.5*pleasure + 0.5*safety)
	tempAtt := Clamp01(0.35 * intimToAtt * (0.5 + 0.5*safety))
	persistAtt := Clamp01(0.10 * intimToAtt * safety * prof.AttachmentSens)
	vuln := Clamp01(prof.VulnerabilitySens * (0.4 + 0.6*(1.0-safety)))
	reassure := Clamp01(anxiety*prof.ValidationSens + 0.3*vuln)
	distDesire := Clamp01(0.5*spaceNeed + 0.5*prof.IntimacyAvoidance)
	dysphoria := Clamp01(0.4*(1.0-safety)*prof.RejectionSens + 0.3*shame + 0.3*vuln*(1.0-prof.EmotionalRegulation))
	regret := Clamp01(0.45*shame + 0.35*(1.0-safety) + 0.20*(1.0-prof.IntimacySelfAcceptance))

	imm := EvaluationSnapshot{
		Stage:                   "Immediate",
		Version:                 1,
		EvaluatedAt:             now,
		Pleasure:                pleasure,
		Satisfaction:            satisfaction,
		Relief:                  Clamp01(0.5 * safety),
		EmotionalWarmth:         Clamp01(0.5*pleasure + 0.5*closeness),
		EmotionalCloseness:      Clamp01(closeness + 0.15*safety*prof.EmotionalIntimacySens),
		EmotionalSafety:         safety,
		TemporaryAttachmentAct:  tempAtt,
		PersistentAttachment:    persistAtt,
		Vulnerability:           vuln,
		DesireForCloseness:      Clamp01(0.5*rom + 0.5*tempAtt),
		DesireForDistance:       distDesire,
		DesireForReassurance:    reassure,
		RelationshipUncertainty: Clamp01(1.0 - safety),
		Shame:                   shame,
		Regret:                  regret,
		Sadness:                 dysphoria * 0.7,
		Emptiness:               dysphoria * 0.6,
		SelfWorth:               Clamp01(0.5 + 0.3*safety - 0.3*shame),
		SelfAcceptance:          prof.IntimacySelfAcceptance,
		DesireToRepeat:          Clamp01(0.5*pleasure + 0.3*safety - 0.3*regret),
		RelationshipMeaning:     "共同经历",
	}

	effects := []EmotionalAftereffect{
		{
			SourceExperienceID: expID, ParticipantID: agentID, EffectType: "Warmth",
			Kind: CurveShortTermImpulse, Amplitude: math.Min(maxAmp, imm.EmotionalWarmth*0.5),
			DecayRatePerHour: stDecay, StartedAt: now,
		},
		{
			SourceExperienceID: expID, ParticipantID: agentID, EffectType: "Attachment",
			Kind: CurveDelayedResponse, Amplitude: math.Min(maxAmp, tempAtt),
			RiseRatePerHour: dRise, DecayRatePerHour: dDecay, StartedAt: now,
		},
		{
			SourceExperienceID: expID, ParticipantID: agentID, EffectType: "Distance",
			Kind: CurveDelayedResponse, Amplitude: math.Min(maxAmp, distDesire*0.6),
			RiseRatePerHour: dRise * 1.2, DecayRatePerHour: stDecay * 0.5, StartedAt: now,
		},
		{
			SourceExperienceID: expID, ParticipantID: agentID, EffectType: "Dysphoria",
			Kind: CurveDelayedResponse, Amplitude: math.Min(maxAmp, dysphoria*0.7),
			RiseRatePerHour: dRise, DecayRatePerHour: dDecay * 2.0, StartedAt: now,
		},
		{
			SourceExperienceID: expID, ParticipantID: agentID, EffectType: "Nostalgia",
			Kind: CurveDelayedResponse, Amplitude: math.Min(maxAmp, 0.35*pleasure),
			RiseRatePerHour: dRise * 0.2, DecayRatePerHour: dDecay * 0.3, StartedAt: now,
		},
	}

	expContact := Clamp01(0.4*rom + 0.4*reassure + 0.2*closeness)
	longing := LongingProfile{
		LongingForPerson:       Clamp01(0.6*rom + 0.4*persistAtt),
		LongingForExperience:   Clamp01(0.7*pleasure + 0.3*prof.NoveltySens),
		LongingForEmotion:      Clamp01(0.6*imm.EmotionalWarmth + 0.4*satisfaction),
		LongingForValidation:   Clamp01(prof.ValidationSens * (0.5 + 0.5*reassure)),
		LongingForPastSelf:     Clamp01(0.3 * prof.ValidationSens),
		LongingForRelationship: Clamp01(rom * prof.CommitmentPref),
		LongingForSecurity:     Clamp01(reassure),
	}

	reeval := "MaintainCurrentRelationship"
	if distDesire > 0.65 {
		reeval = "RequestMorePersonalSpace"
	} else if imm.RelationshipUncertainty > 0.60 && reassure > 0.55 {
		reeval = "SeekClarification"
	}

	return &PostIntimacyState{
		ExperienceID:          expID,
		AgentID:               agentID,
		TargetID:              targetID,
		OccurredAt:            now,
		LastEvaluatedAt:       now,
		EvaluationStage:       "Immediate",
		CurrentVersion:        1,
		EmotionalImportance:   Clamp01(0.4*pleasure + 0.3*rom + 0.3*vuln),
		MemoryStrength:        Clamp01(0.5 + 0.5*pleasure),
		ConsolidationStatus:   "ShortTerm",
		ImmediateEvaluation:   imm,
		CurrentEvaluation:     imm,
		EvaluationHistory:     []EvaluationSnapshot{imm},
		CurrentInterpretation: "刚完成的共同经历",
		Longing:               longing,
		RegretDetail: RegretBreakdown{
			ExpectationRegret: Clamp01(regret * 0.6),
			ActionRegret:      Clamp01(regret * 0.4),
		},
		Expectation: PostExperienceExpectation{
			ExpectedContact:  expContact,
			ExpectedProgress: Clamp01(rom * prof.CommitmentPref),
			Status:           ExpStatusAmbiguous,
		},
		ReevaluationIntent: reeval,
		Aftereffects:       effects,
	}
}
