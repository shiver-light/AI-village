package attraction

import (
	"sort"
	"sync"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/drives"
)

var SevenDimensions = []string{
	"Aesthetic",
	"Sexual",
	"Romantic",
	"Emotional",
	"Intellectual",
	"Sensual",
	"Social",
}

type Contribution struct {
	Mechanism string  `json:"mechanism"`
	Delta     float64 `json:"delta"`
}

type AttractionDimState struct {
	Baseline         float64        `json:"baseline"`
	Current          float64        `json:"current"`
	Target           float64        `json:"target"`
	Confidence       float64        `json:"confidence"`
	PositiveEvidence float64        `json:"positive_evidence"`
	NegativeEvidence float64        `json:"negative_evidence"`
	GrowthRate       float64        `json:"growth_rate"`
	DecayRate        float64        `json:"decay_rate"`
	LastUpdatedAt    int64          `json:"last_updated_at"`
	Contributions    []Contribution `json:"contributions,omitempty"`
}

type TargetDesireState struct {
	DesireToMeet                float64 `json:"desire_to_meet"`
	DesireToTalk                float64 `json:"desire_to_talk"`
	DesireToUnderstand          float64 `json:"desire_to_understand"`
	DesireToShare               float64 `json:"desire_to_share"`
	DesireToImpress             float64 `json:"desire_to_impress"`
	DesireToBeLiked             float64 `json:"desire_to_be_liked"`
	DesireToBeClose             float64 `json:"desire_to_be_close"`
	DesireForRomance            float64 `json:"desire_for_romance"`
	SexualDesire                float64 `json:"sexual_desire"`
	DesireForExclusiveAttention float64 `json:"desire_for_exclusive_attention"`
	DesireForValidation         float64 `json:"desire_for_validation"`
	DesireToAvoid               float64 `json:"desire_to_avoid"`
}

type AttractionSnapshotPoint struct {
	WorldTime    int64   `json:"world_time"`
	Aesthetic    float64 `json:"aesthetic"`
	Sexual       float64 `json:"sexual"`
	Romantic     float64 `json:"romantic"`
	Emotional    float64 `json:"emotional"`
	Intellectual float64 `json:"intellectual"`
	Sensual      float64 `json:"sensual"`
	Social       float64 `json:"social"`
	Familiarity  float64 `json:"familiarity"`
	Novelty      float64 `json:"novelty"`
	Idealization float64 `json:"idealization"`
}

type AttractionState struct {
	ObserverID string `json:"observer_id"`
	TargetID   string `json:"target_id"`

	Dimensions map[string]*AttractionDimState `json:"dimensions"`

	Familiarity              float64 `json:"familiarity"`
	Novelty                  float64 `json:"novelty"`
	Habituation              float64 `json:"habituation"`
	PerceivedSimilarity      float64 `json:"perceived_similarity"`
	PerceivedComplementarity float64 `json:"perceived_complementarity"`
	PerceivedReciprocity     float64 `json:"perceived_reciprocity"`
	ReciprocityConfidence    float64 `json:"reciprocity_confidence"`
	Admiration               float64 `json:"admiration"`
	Idealization             float64 `json:"idealization"`
	Uncertainty              float64 `json:"uncertainty"`
	Salience                 float64 `json:"salience"`
	Rumination               float64 `json:"rumination"`
	EmotionalAssociation     float64 `json:"emotional_association"`
	PerceivedUniqueness      float64 `json:"perceived_uniqueness"`
	SelfExpansion            float64 `json:"self_expansion"`
	Avoidance                float64 `json:"avoidance"`
	Aversion                 float64 `json:"aversion"`
	ApproachMotivation       float64 `json:"approach_motivation"`
	AvoidanceMotivation      float64 `json:"avoidance_motivation"`
	ApproachAvoidConflict    float64 `json:"approach_avoid_conflict"`

	ExpectedOutcome float64 `json:"expected_outcome"`
	PredictionError float64 `json:"prediction_error"`

	Desires   TargetDesireState         `json:"desires"`
	Perceived *PerceivedAgentProfile    `json:"perceived"`
	History   []AttractionSnapshotPoint `json:"history,omitempty"`

	FirstEncounterAt           int64 `json:"first_encounter_at"`
	LastEncounterAt            int64 `json:"last_encounter_at"`
	LastUpdatedAt              int64 `json:"last_updated_at"`
	EncounterCount             int   `json:"encounter_count"`
	MeaningfulInteractionCount int   `json:"meaningful_interaction_count"`
	ImportantMemoryStrength    float64 `json:"important_memory_strength"`
}

func newAttractionState(observerID, targetID string, gender drives.GenderIdentity, ageKnown, isAdult bool, now int64, cfg config.AttractionConfig) *AttractionState {
	rc := cfg.Attraction.Rates
	dims := map[string]*AttractionDimState{
		"Aesthetic":    {GrowthRate: rc.AestheticGrowthPerHour, DecayRate: rc.AestheticDecayPerDay, LastUpdatedAt: now},
		"Sexual":       {GrowthRate: rc.SexualGrowthPerHour, DecayRate: rc.SexualDecayPerDay, LastUpdatedAt: now},
		"Romantic":     {GrowthRate: rc.RomanticGrowthPerHour, DecayRate: rc.RomanticDecayPerDay, LastUpdatedAt: now},
		"Emotional":    {GrowthRate: rc.EmotionalGrowthPerHour, DecayRate: rc.EmotionalDecayPerDay, LastUpdatedAt: now},
		"Intellectual": {GrowthRate: rc.IntellectualGrowthPerHour, DecayRate: rc.IntellectualDecayPerDay, LastUpdatedAt: now},
		"Sensual":      {GrowthRate: rc.SensualGrowthPerHour, DecayRate: rc.SensualDecayPerDay, LastUpdatedAt: now},
		"Social":       {GrowthRate: rc.SocialGrowthPerHour, DecayRate: rc.SocialDecayPerDay, LastUpdatedAt: now},
	}
	return &AttractionState{
		ObserverID:       observerID,
		TargetID:         targetID,
		Dimensions:       dims,
		Novelty:          0.75,
		Uncertainty:      0.85,
		ExpectedOutcome:  0.50,
		Perceived:        NewPerceivedAgentProfile(observerID, targetID, gender, ageKnown, isAdult),
		FirstEncounterAt: now,
		LastEncounterAt:  now,
		LastUpdatedAt:    now,
	}
}

func (a *AttractionState) Dim(name string) float64 {
	if a == nil || a.Dimensions == nil {
		return 0
	}
	if d, ok := a.Dimensions[name]; ok {
		return d.Current
	}
	return 0
}

// SparseGraph maintains directed AttractionStates ONLY for encountered/salient pairs: O(E_active).
type SparseGraph struct {
	mu    sync.RWMutex
	byObs map[string]map[string]*AttractionState
	cfg   config.AttractionConfig
}

func NewSparseGraph(cfg config.AttractionConfig) *SparseGraph {
	return &SparseGraph{
		byObs: make(map[string]map[string]*AttractionState, 16),
		cfg:   cfg,
	}
}

func (g *SparseGraph) GetAttraction(observerID, targetID string) (*AttractionState, bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	m, ok := g.byObs[observerID]
	if !ok {
		return nil, false
	}
	st, ok := m[targetID]
	return st, ok
}

func (g *SparseGraph) GetOrCreateAttraction(observerID, targetID string, gender drives.GenderIdentity, ageKnown, isAdult bool, now int64) *AttractionState {
	if observerID == targetID || observerID == "" || targetID == "" {
		return nil
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	m, ok := g.byObs[observerID]
	if !ok {
		m = make(map[string]*AttractionState, 8)
		g.byObs[observerID] = m
	}
	if st, exists := m[targetID]; exists {
		return st
	}
	st := newAttractionState(observerID, targetID, gender, ageKnown, isAdult, now, g.cfg)
	m[targetID] = st
	return st
}

func (g *SparseGraph) ForObserver(observerID string) []*AttractionState {
	g.mu.RLock()
	defer g.mu.RUnlock()
	m := g.byObs[observerID]
	out := make([]*AttractionState, 0, len(m))
	for _, st := range m {
		out = append(out, st)
	}
	return out
}

func (g *SparseGraph) GetTopAttractions(observerID, dimension string, limit int) []*AttractionState {
	list := g.ForObserver(observerID)
	sort.Slice(list, func(i, j int) bool {
		if dimension == "Salience" {
			return list[i].Salience > list[j].Salience
		}
		if dimension == "Familiarity" {
			return list[i].Familiarity > list[j].Familiarity
		}
		return list[i].Dim(dimension) > list[j].Dim(dimension)
	})
	if limit > 0 && len(list) > limit {
		list = list[:limit]
	}
	return list
}

func (g *SparseGraph) GetSalientTargets(observerID string) []*AttractionState {
	budget := g.cfg.Attraction.AttentionBudget
	if budget <= 0 {
		budget = 5
	}
	return g.GetTopAttractions(observerID, "Salience", budget)
}

func (g *SparseGraph) AllStates() []*AttractionState {
	g.mu.RLock()
	defer g.mu.RUnlock()
	obsIDs := make([]string, 0, len(g.byObs))
	for obsID := range g.byObs {
		obsIDs = append(obsIDs, obsID)
	}
	sort.Strings(obsIDs)
	var out []*AttractionState
	for _, obsID := range obsIDs {
		m := g.byObs[obsID]
		tgtIDs := make([]string, 0, len(m))
		for tgtID := range m {
			tgtIDs = append(tgtIDs, tgtID)
		}
		sort.Strings(tgtIDs)
		for _, tgtID := range tgtIDs {
			out = append(out, m[tgtID])
		}
	}
	return out
}

func (g *SparseGraph) RestoreStates(list []*AttractionState) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.byObs = make(map[string]map[string]*AttractionState, 16)
	for _, st := range list {
		m, ok := g.byObs[st.ObserverID]
		if !ok {
			m = make(map[string]*AttractionState, 8)
			g.byObs[st.ObserverID] = m
		}
		m[st.TargetID] = st
	}
}

func (g *SparseGraph) RemoveExpiredAttraction(now int64) int {
	g.mu.Lock()
	defer g.mu.Unlock()
	expSec := int64(g.cfg.Attraction.ExpirationDays) * 86400
	if expSec <= 0 {
		expSec = 60 * 86400
	}
	removed := 0
	for obs, m := range g.byObs {
		for tgt, st := range m {
			if now-st.LastEncounterAt > expSec && st.ImportantMemoryStrength < 0.35 && st.Salience < 0.15 {
				delete(m, tgt)
				removed++
			}
		}
		if len(m) == 0 {
			delete(g.byObs, obs)
		}
	}
	return removed
}

func (g *SparseGraph) EdgeCount() int {
	g.mu.RLock()
	defer g.mu.RUnlock()
	cnt := 0
	for _, m := range g.byObs {
		cnt += len(m)
	}
	return cnt
}
