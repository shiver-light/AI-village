package metacognition

import (
	"fmt"
	"math"
	"sort"
	"sync"

	"between-mountains/engine/internal/attraction"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/drives"
	"between-mountains/engine/internal/personality"
)

type AgentMetaState struct {
	AgentID         string                                  `json:"agent_id"`
	Profile         MetacognitiveProfile                    `json:"profile"`
	Representations map[string]*PsychologicalRepresentation `json:"representations"` // targetID -> 4-layer rep
	Dissonances     []DissonanceRecord                      `json:"dissonances,omitempty"`
	SelfDeceptions  map[string]*SelfDeceptionRecord         `json:"self_deceptions,omitempty"`
	Suppressions    map[string]*ThoughtSuppressionRecord    `json:"suppressions,omitempty"`
	Ruminations     map[string]*RuminationRecord            `json:"ruminations,omitempty"`
	Ambivalences    map[string]AmbivalenceState             `json:"ambivalences,omitempty"`
	Psychodynamic   PsychodynamicSnapshot                   `json:"psychodynamic"`
	InnerThoughts   []string                                `json:"inner_thoughts,omitempty"`
	CognitiveLoad   float64                                 `json:"cognitive_load"`
	LastUpdatedAt   int64                                   `json:"last_updated_at"`
}

type Manager struct {
	mu     sync.RWMutex
	cfg    config.MetacognitionConfig
	seed   int64
	states map[string]*AgentMetaState
}

func NewManager(cfg config.MetacognitionConfig, seed int64) *Manager {
	return &Manager{
		cfg:    cfg,
		seed:   seed,
		states: make(map[string]*AgentMetaState, 16),
	}
}

func (m *Manager) InitAgent(agentID string, t personality.Traits, coreSelfAccept, coreEmoAware, coreShameSens float64) *AgentMetaState {
	m.mu.Lock()
	defer m.mu.Unlock()
	if st, ok := m.states[agentID]; ok {
		return st
	}
	st := &AgentMetaState{
		AgentID:         agentID,
		Profile:         NewMetacognitiveProfile(agentID, t, m.seed, coreSelfAccept, coreEmoAware, coreShameSens),
		Representations: make(map[string]*PsychologicalRepresentation),
		SelfDeceptions:  make(map[string]*SelfDeceptionRecord),
		Suppressions:    make(map[string]*ThoughtSuppressionRecord),
		Ruminations:     make(map[string]*RuminationRecord),
		Ambivalences:    make(map[string]AmbivalenceState),
	}
	m.states[agentID] = st
	return st
}

func (m *Manager) GetState(agentID string) (*AgentMetaState, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	st, ok := m.states[agentID]
	return st, ok
}

func (m *Manager) AllStates() []*AgentMetaState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	ids := make([]string, 0, len(m.states))
	for id := range m.states {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := make([]*AgentMetaState, 0, len(ids))
	for _, id := range ids {
		out = append(out, m.states[id])
	}
	return out
}

func (m *Manager) RestoreStates(list []*AgentMetaState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.states = make(map[string]*AgentMetaState, len(list))
	for _, st := range list {
		if st.Representations == nil {
			st.Representations = make(map[string]*PsychologicalRepresentation)
		}
		if st.SelfDeceptions == nil {
			st.SelfDeceptions = make(map[string]*SelfDeceptionRecord)
		}
		if st.Suppressions == nil {
			st.Suppressions = make(map[string]*ThoughtSuppressionRecord)
		}
		if st.Ruminations == nil {
			st.Ruminations = make(map[string]*RuminationRecord)
		}
		if st.Ambivalences == nil {
			st.Ambivalences = make(map[string]AmbivalenceState)
		}
		m.states[st.AgentID] = st
	}
}

// StepAgent processes salient targets from the sparse attraction graph into the 4-layer
// psychological representation, dissonance, self-deception, suppression, rumination,
// ambivalence, and psychodynamic snapshot without reading target hidden state.
func (m *Manager) StepAgent(
	agentID string,
	traits personality.Traits,
	salientTargets []*attraction.AttractionState,
	driveAvg, oughtGap, shame, guilt, loneliness, valNeed, stress, cogLoad float64,
	dtSec float64,
	now int64,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	st, ok := m.states[agentID]
	if !ok {
		return
	}
	st.CognitiveLoad = drives.Clamp01(cogLoad)
	st.LastUpdatedAt = now

	var maxApproach float64
	for _, ast := range salientTargets {
		if ast.ApproachMotivation > maxApproach {
			maxApproach = ast.ApproachMotivation
		}

		// Determine true latent source label (simulator-only, hidden from Layer 2/3)
		trueType := "CompanionshipNeed"
		rawInt := ast.Dim("Social")
		if ast.Dim("Romantic") >= rawInt && ast.Dim("Romantic") >= 0.20 {
			trueType = "RomanticAttraction"
			rawInt = ast.Dim("Romantic")
		}
		if ast.Dim("Sexual") > rawInt && ast.Dim("Sexual") >= 0.25 {
			trueType = "SexualAttraction"
			rawInt = ast.Dim("Sexual")
		}
		if ast.Dim("Intellectual") > rawInt && ast.Dim("Intellectual") >= 0.25 {
			trueType = "IntellectualAdmiration"
			rawInt = ast.Dim("Intellectual")
		}

		latent := &LatentSignal{
			SignalID:         fmt.Sprintf("sig_%s_%s", agentID, ast.TargetID),
			TrueSourceType:   trueType,
			TargetID:         ast.TargetID,
			RawIntensity:     rawInt,
			EmotionalValence: (ast.EmotionalAssociation - 0.5) * 2.0,
			Arousal:          drives.Clamp01(0.35 + 0.5*ast.Novelty),
			Salience:         ast.Salience,
			Ambiguity:        ast.Uncertainty,
		}

		rep, exists := st.Representations[ast.TargetID]
		if !exists {
			rep = &PsychologicalRepresentation{
				Key:       ast.TargetID,
				Expressed: make(map[string]ExpressionOutput),
			}
			st.Representations[ast.TargetID] = rep
		}
		rep.Latent = latent

		// Layer 2: Awareness & Signal Detection
		perceived, detected := DetectSignal(*latent, st.Profile, cogLoad, stress, ast.Avoidance, m.cfg, now)
		if !detected {
			continue
		}
		rep.Perceived = perceived

		// Layer 3: Subjective Attribution (never reads LatentSignal.TrueSourceType)
		var priorHyps []AttributionHypothesis
		if rep.Interpreted != nil {
			priorHyps = rep.Interpreted.Hypotheses
		}
		evScore := math.Max(-1, math.Min(1, ast.PerceivedReciprocity-ast.Aversion))
		interp := AttributeSignal(perceived, st.Profile, AttributionContext{
			AgentID:             agentID,
			ObservedFamiliarity: ast.Familiarity,
			ObservedValueSim:    ast.PerceivedSimilarity,
			Loneliness:          loneliness,
			ValidationNeed:      valNeed,
			IndependenceSelfImg: traits.Independence,
			MoralSelfImg:        traits.Honesty,
			PriorHypotheses:     priorHyps,
			EvidenceScore:       evScore,
		}, m.cfg, now)
		rep.Interpreted = interp

		// Layer 4: Default audience expressions (self, target, public)
		rep.Expressed["self"] = EvaluateExpression(rep, st.Profile, traits.Honesty, 0.5, ExpressionContext{
			SpeakerID: agentID, AudienceID: agentID, AudienceGroup: "self", Timestamp: now,
		}, m.cfg)
		rep.Expressed["target"] = EvaluateExpression(rep, st.Profile, traits.Honesty, 0.5, ExpressionContext{
			SpeakerID: agentID, AudienceID: ast.TargetID, AudienceGroup: "target", Trust: ast.Familiarity * 0.6, EmotionalSafety: 0.5, SocialRisk: 0.55, Timestamp: now,
		}, m.cfg)
		rep.Expressed["public"] = EvaluateExpression(rep, st.Profile, traits.Honesty, 0.6, ExpressionContext{
			SpeakerID: agentID, AudienceID: "public", AudienceGroup: "public", SocialRisk: 0.75, Timestamp: now,
		}, m.cfg)

		// Ambivalence
		if m.cfg.Metacognition.EnableAmbivalence {
			st.Ambivalences[ast.TargetID] = ComputeAmbivalence(ast.TargetID, rawInt, ast.Aversion+ast.Avoidance*0.5, st.Profile.EmotionalAwareness)
		}

		// Self-Deception diagnostic (simulator-only)
		threat := 0.0
		if trueType == "SexualAttraction" && traits.Honesty > 0.7 {
			threat = 0.55
		} else if traits.Independence > 0.75 && rawInt > 0.4 {
			threat = 0.50
		}
		if sd := EvaluateEpistemicState(rep, st.Profile, threat, math.Max(0, ast.Familiarity-0.3), m.cfg, now); sd != nil {
			st.SelfDeceptions[ast.TargetID] = sd
		} else {
			delete(st.SelfDeceptions, ast.TargetID)
		}

		// Cognitive Dissonance
		if m.cfg.Metacognition.EnableCognitiveDissonance && threat > 0.40 && perceived.DetectionConfidence > 0.4 {
			if dis, ok := EvaluateDissonance("Desire", "SelfImage", ast.TargetID, threat, 0.7, perceived.DetectionConfidence, st.Profile, stress, now); ok {
				maxD := m.cfg.Metacognition.MaxDissonanceRecords
				if maxD <= 0 {
					maxD = 10
				}
				if len(st.Dissonances) >= maxD {
					st.Dissonances = st.Dissonances[1:]
				}
				st.Dissonances = append(st.Dissonances, *dis)
			}
		}

		// Rumination on high-uncertainty targets
		if m.cfg.Metacognition.EnableRumination && ast.Uncertainty > 0.55 && st.Profile.RuminationTendency > 0.45 {
			rum, ok := st.Ruminations[ast.TargetID]
			if !ok {
				rum = &RuminationRecord{
					TargetID:         ast.TargetID,
					Topic:            "关系不确定性",
					RecalledEventIDs: make(map[string]bool),
				}
				st.Ruminations[ast.TargetID] = rum
			}
			rum.Intensity = drives.Clamp01(ast.Uncertainty * st.Profile.RuminationTendency)
			rum.RepetitionCount++
			rum.Uncertainty = ast.Uncertainty
			rum.LastRecalledAt = now
		}

		// Thought suppression update if active
		if sup, ok := st.Suppressions[ast.TargetID]; ok {
			StepSuppression(sup, cogLoad, ast.Salience > 0.5, st.Profile, dtSec, m.cfg, now)
		}
	}

	if m.cfg.Metacognition.EnablePsychodynamicSnap {
		st.Psychodynamic = ComputePsychodynamicSnapshot(driveAvg, maxApproach, oughtGap, shame, guilt, st.Profile.RealityTesting, st.Profile.CognitiveFlexibility)
	}

	// Structured inner thought trace (template-based from real state, no LLM)
	var thoughts []string
	for _, ast := range salientTargets {
		if rep, ok := st.Representations[ast.TargetID]; ok && rep.Interpreted != nil {
			thoughts = append(thoughts, fmt.Sprintf("注意到对 %s 的关注（%s，置信度%.0f%%）。", ast.TargetID, rep.Interpreted.PrimaryHypothesis, rep.Perceived.DetectionConfidence*100))
			if len(thoughts) >= 3 {
				break
			}
		}
	}
	st.InnerThoughts = thoughts
}

// MotivationBonus returns combined Implicit + Explicit motivation bonus for social targeting,
// strictly capped and never overriding explicit rejections.
func (m *Manager) MotivationBonus(agentID, targetID string) float64 {
	m.mu.RLock()
	defer m.mu.RUnlock()
	st, ok := m.states[agentID]
	if !ok {
		return 0
	}
	rep, ok := st.Representations[targetID]
	if !ok {
		return 0
	}
	imp := 0.0
	if m.cfg.Metacognition.EnableImplicitMotivation {
		imp = EvaluateImplicitMotivation(rep, m.cfg.Metacognition.Motivation.MaxImplicitBonus)
	}
	exp := EvaluateExplicitMotivation(rep, m.cfg.Metacognition.Motivation.MaxTotalMotivationBonus)
	return CombineMotivation(imp, exp, m.cfg.Metacognition.Motivation.MaxTotalMotivationBonus)
}
