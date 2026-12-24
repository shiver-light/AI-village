package intimacy

import (
	"math"
	"sort"
	"sync"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/personality"
)

type PersistedState struct {
	Profiles map[string]IntimacyPsychologyProfile `json:"profiles,omitempty"`
	States   []*TargetIntimacyState               `json:"states,omitempty"`
}

type Manager struct {
	mu       sync.RWMutex
	cfg      config.IntimacyConfig
	profiles map[string]IntimacyPsychologyProfile
	states   map[string]*TargetIntimacyState
}

func NewManager(cfg config.IntimacyConfig) *Manager {
	return &Manager{
		cfg:      cfg,
		profiles: make(map[string]IntimacyPsychologyProfile),
		states:   make(map[string]*TargetIntimacyState),
	}
}

func (m *Manager) InitAgent(agentID string, age int, traits personality.Traits) IntimacyPsychologyProfile {
	m.mu.Lock()
	defer m.mu.Unlock()
	if p, ok := m.profiles[agentID]; ok {
		return p
	}
	p := DeriveProfile(agentID, age, m.cfg.Performance.MinAdultAge, traits, m.cfg)
	m.profiles[agentID] = p
	return p
}

func (m *Manager) SetProfile(p IntimacyPsychologyProfile) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.profiles[p.AgentID] = p
}

func (m *Manager) GetProfile(agentID string) (IntimacyPsychologyProfile, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.profiles[agentID]
	return p, ok
}

func (m *Manager) getOrCreateStateLocked(actorID, targetID string, now int64) *TargetIntimacyState {
	k := DirKey(actorID, targetID)
	if st, ok := m.states[k]; ok {
		return st
	}
	prof := m.profiles[actorID]
	st := &TargetIntimacyState{
		ActorID:         actorID,
		TargetID:        targetID,
		Trust:           0.50,
		EmotionalSafety: 0.50,
		Novelty:         0.60,
		Attachment: AttachmentDynamics{
			AttachmentSecurity:  0.50,
			TrustInAvailability: 0.50,
			DerivedStyleLabel:   "Secure",
		},
		Conflict: ApproachAvoidanceState{
			AutonomyNeed:  prof.PersonalSpaceNeed,
			CurrentMode:   "Balanced",
			ModeChangedAt: now,
		},
		Meanings: map[string]float64{
			"SharedExperience":    0.50,
			"EmotionalConnection": 0.45,
			"ExpressionOfLove":    0.35,
		},
		LastUpdatedAt: now,
	}
	m.states[k] = st
	return st
}

func (m *Manager) GetState(actorID, targetID string) (*TargetIntimacyState, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	st, ok := m.states[DirKey(actorID, targetID)]
	return st, ok
}

func (m *Manager) ForActor(actorID string) []*TargetIntimacyState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []*TargetIntimacyState
	for _, st := range m.states {
		if st.ActorID == actorID {
			out = append(out, st)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].TargetID < out[j].TargetID })
	return out
}

// UpdateTargetPsychology updates DualControl, Spontaneous/Responsive Desire, Approach-Avoidance
// with hysteresis, 4-layer Motivations, and Expectations.
// Strictly disables sexual desire calculations for non-adult or unknown-age agents.
func (m *Manager) UpdateTargetPsychology(
	actorID, targetID string,
	libido, sexualAttr, romanticAttr, emotionalAttr, sensualAttr float64,
	novelty, familiarity, habituation float64,
	stress, fatigue, loneliness, selfAwareness float64,
	now int64,
) *TargetIntimacyState {
	m.mu.Lock()
	defer m.mu.Unlock()

	prof, ok := m.profiles[actorID]
	if !ok {
		prof = DeriveProfile(actorID, 25, m.cfg.Performance.MinAdultAge, personality.Traits{Openness: 0.5, Extraversion: 0.5, Agreeableness: 0.5, Conscientiousness: 0.5, SelfEsteem: 0.5}, m.cfg)
		m.profiles[actorID] = prof
	}
	st := m.getOrCreateStateLocked(actorID, targetID, now)

	st.RomanticInterest = Clamp01(0.6*st.RomanticInterest + 0.4*romanticAttr)
	st.PhysicalAffectionDesire = Clamp01(0.5*sensualAttr + 0.5*st.EmotionalIntimacy*prof.PhysicalAffectionSens)
	st.Novelty = Clamp01(novelty)
	st.Familiarity = Clamp01(familiarity)
	st.Habituation = Clamp01(habituation)
	st.Validation = Clamp01(0.5*st.EmotionalSafety + 0.5*st.Trust)

	// Dual Control + Spontaneous/Responsive Desire (Adults only for sexual desire)
	if !prof.IsAdult {
		st.TargetSexualDesire = 0
		st.DualControl = DualControlExtended{}
		st.Desire = DesireActivation{}
	} else {
		spont := Clamp01(libido * prof.SpontaneousDesireSens * (0.5 + 0.5*sexualAttr))
		resp := Clamp01(prof.ResponsiveDesireSens * (0.45*st.EmotionalIntimacy + 0.35*st.EmotionalSafety + 0.20*romanticAttr))
		wSpont := m.cfg.DesireActivation.SpontaneousWeight
		wResp := m.cfg.DesireActivation.ResponsiveWeight
		if wSpont+wResp <= 0 {
			wSpont, wResp = 0.45, 0.55
		}
		baseExc := Clamp01(wSpont*spont + wResp*resp)
		ctxExc := Clamp01(0.5*st.Novelty*(1.0-st.Habituation) + 0.5*st.EmotionalSafety)
		tgtExc := Clamp01(0.6*sexualAttr + 0.4*st.RomanticInterest*prof.EmotionalSexCoupling)

		baseInh := Clamp01(prof.SexualShame*0.6 + prof.IntimacyAnxiety*0.4)
		ctxInh := Clamp01(m.cfg.DesireActivation.StressInhibitionWeight*stress + m.cfg.DesireActivation.FatigueInhibitionWeight*fatigue)
		emoInh := Clamp01(prof.RejectionSens * (1.0 - st.EmotionalSafety))
		socInh := Clamp01(prof.PrivacyReq * 0.4)

		totalExc := Clamp01(0.45*baseExc + 0.25*ctxExc + 0.30*tgtExc)
		totalInh := Clamp01(0.30*baseInh + 0.30*ctxInh + 0.25*emoInh + 0.15*socInh)
		eff := Clamp01(totalExc * (1.0 - 0.75*totalInh))
		tension := Clamp01(math.Min(totalExc, totalInh) * 2.0)

		st.DualControl = DualControlExtended{
			BaselineExcitation:   baseExc,
			ContextualExcitation: ctxExc,
			TargetExcitation:     tgtExc,
			BaselineInhibition:   baseInh,
			ContextualInhibition: ctxInh,
			EmotionalInhibition:  emoInh,
			SocialInhibition:     socInh,
			EffectiveDesire:      eff,
			InternalTension:      tension,
		}
		st.Desire = DesireActivation{
			SpontaneousDesire:    spont,
			ResponsiveDesire:     resp,
			ContextualDesire:     Clamp01(eff * ctxExc),
			TargetSpecificDesire: eff,
		}
		st.TargetSexualDesire = eff
		st.HiddenPleasure = Clamp01(eff * (0.4 + 0.6*prof.SexualSelfAcceptance))
		st.Shame = Clamp01(eff * prof.SexualShame * (1.0 - prof.SexualSelfAcceptance))
	}

	// Approach-Avoidance Conflict with Hysteresis & MinimumStateDuration
	autThreat := Clamp01(st.EmotionalIntimacy * prof.FearOfEngulfment * (0.5 + 0.5*prof.PersonalSpaceNeed))
	avoidMot := Clamp01(0.6*autThreat + 0.4*prof.IntimacyAvoidance)
	intimDesire := Clamp01(0.5*st.RomanticInterest + 0.5*st.EmotionalIntimacy)
	st.Conflict.IntimacyDesire = intimDesire
	st.Conflict.AutonomyNeed = prof.PersonalSpaceNeed
	st.Conflict.PerceivedAutonomyThreat = autThreat
	st.Conflict.AvoidanceMotivation = avoidMot

	minDur := int64(m.cfg.IntimacyAvoidance.MinStateDurationHours * 3600.0)
	hyst := m.cfg.IntimacyAvoidance.HysteresisMargin
	if now-st.Conflict.ModeChangedAt >= minDur {
		if avoidMot > intimDesire+hyst && st.Conflict.CurrentMode != "Avoid" {
			st.Conflict.CurrentMode = "Avoid"
			st.Conflict.ModeChangedAt = now
			st.Timeline = append(st.Timeline, TimelineEntry{Timestamp: now, Category: "Avoidance", Summary: "自主需求受威胁，回避动机上升"})
		} else if intimDesire > avoidMot+hyst && st.Conflict.CurrentMode != "Approach" {
			st.Conflict.CurrentMode = "Approach"
			st.Conflict.ModeChangedAt = now
		} else if math.Abs(intimDesire-avoidMot) <= hyst {
			st.Conflict.CurrentMode = "Balanced"
		}
	}

	// Attachment dynamics
	st.Attachment.ProximitySeeking = Clamp01(0.5*intimDesire + 0.5*st.Attachment.AttachmentAnxiety)
	st.Attachment.SeparationDistress = Clamp01(st.Attachment.AttachmentAnxiety * prof.SeparationSens)
	st.Attachment.ReassuranceNeed = Clamp01(st.Attachment.AttachmentAnxiety * prof.ValidationSens)
	st.Attachment.EmotionalDependency = Clamp01(0.5*st.Attachment.AttachmentAnxiety + 0.5*st.EmotionalIntimacy*(1.0-prof.RelationshipAutonomy))
	st.Attachment.UpdateStyleLabel()

	// 4-Layer Motivations
	ComputeFourLayerMotivations(st, prof, loneliness, stress, selfAwareness)

	// Expectations (subjective only; never creates mutual agreement)
	st.Expectations = IntimacyExpectation{
		ExpectedPleasure:         Clamp01(0.5*st.TargetSexualDesire + 0.5*st.EmotionalIntimacy),
		ExpectedCloseness:        Clamp01(st.EmotionalIntimacy),
		ExpectedAttachment:       Clamp01(st.Attachment.AttachmentSecurity),
		ExpectedEmotionalSafety:  Clamp01(st.EmotionalSafety),
		ExpectedValidation:       Clamp01(st.Motivations.Latent["ValidationSeeking"]),
		ExpectedRelationshipProg: Clamp01(0.6*st.RomanticInterest + 0.4*prof.CommitmentPref),
		ExpectedCommitment:       Clamp01(st.CommitmentDesire),
		ExpectedExclusivity:      Clamp01(st.ExclusivityNeed),
		ExpectedPrivacy:          Clamp01(prof.PrivacyReq),
		ExpectedRegret:           Clamp01(st.Shame*0.5 + (1.0-st.EmotionalSafety)*0.5),
		ExpectedEmotionalCost:    Clamp01(0.5*st.DualControl.InternalTension + 0.5*st.Attachment.AttachmentAnxiety),
	}
	st.LastUpdatedAt = now
	return st
}

// ProcessDisclosure routes an emotional self-disclosure event through EmotionalIntimacyProcess.
func (m *Manager) ProcessDisclosure(actorID, targetID string, depth, responseQuality float64, now int64) *TargetIntimacyState {
	m.mu.Lock()
	defer m.mu.Unlock()
	prof := m.profiles[actorID]
	st := m.getOrCreateStateLocked(actorID, targetID, now)
	ProcessEmotionalDisclosure(st, prof, depth, responseQuality, now)
	return st
}

// StepAll advances EmotionalCoupling and Attachment decay across all active states in O(E_active * C_active).
func (m *Manager) StepAll(dtHours float64, now int64) {
	if dtHours <= 0 {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	anxDecay := m.cfg.AttachmentDynamics.AnxietyDecayPerHour * dtHours
	avdDecay := m.cfg.AttachmentDynamics.AvoidanceDecayPerHour * dtHours

	for _, st := range m.states {
		prof := m.profiles[st.ActorID]
		StepCoupling(st, prof, dtHours, m.cfg)
		st.Attachment.AttachmentAnxiety = Clamp01(st.Attachment.AttachmentAnxiety - anxDecay)
		st.Attachment.AttachmentAvoidance = Clamp01(st.Attachment.AttachmentAvoidance - avdDecay)
		st.Attachment.UpdateStyleLabel()
		st.LastUpdatedAt = now
	}
}

func (m *Manager) ActiveStateCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.states)
}

func (m *Manager) SnapshotState() PersistedState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ps := PersistedState{
		Profiles: make(map[string]IntimacyPsychologyProfile, len(m.profiles)),
	}
	for k, v := range m.profiles {
		ps.Profiles[k] = v
	}
	for _, st := range m.states {
		ps.States = append(ps.States, st)
	}
	sort.Slice(ps.States, func(i, j int) bool {
		return DirKey(ps.States[i].ActorID, ps.States[i].TargetID) < DirKey(ps.States[j].ActorID, ps.States[j].TargetID)
	})
	return ps
}

func (m *Manager) RestoreState(ps PersistedState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.profiles = make(map[string]IntimacyPsychologyProfile, len(ps.Profiles))
	m.states = make(map[string]*TargetIntimacyState, len(ps.States))
	for k, v := range ps.Profiles {
		m.profiles[k] = v
	}
	for _, st := range ps.States {
		m.states[DirKey(st.ActorID, st.TargetID)] = st
	}
}
