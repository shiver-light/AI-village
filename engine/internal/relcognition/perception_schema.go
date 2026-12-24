package relcognition

import (
	"math"

	"between-mountains/engine/internal/config"
)

// RelationshipEvidence records one deduplicated observation or interaction signal.
type RelationshipEvidence struct {
	EventID       string  `json:"event_id"`
	Source        string  `json:"source"`
	Valence       float64 `json:"valence"`       // [-1, 1]
	Diagnosticity float64 `json:"diagnosticity"` // [0, 1]
	Reliability   float64 `json:"reliability"`   // [0, 1]
	SignalHint    string  `json:"signal_hint"`   // e.g. "friend", "romance", "trust", "avoidance", "boundary"
	Timestamp     int64   `json:"timestamp"`
}

// RelationshipSchemaProfile defines an agent's individualized cognitive thresholds and bias tendencies.
type RelationshipSchemaProfile struct {
	AgentID                 string  `json:"agent_id"`
	ExclusivityThreshold    float64 `json:"exclusivity_threshold"`
	CommitmentThreshold     float64 `json:"commitment_threshold"`
	IntimacyThreshold       float64 `json:"intimacy_threshold"`
	TrustThreshold          float64 `json:"trust_threshold"`
	FriendThreshold         float64 `json:"friend_threshold"`
	CloseFriendThreshold    float64 `json:"close_friend_threshold"`
	RomanceThreshold        float64 `json:"romance_threshold"`
	AmbiguityTolerance      float64 `json:"ambiguity_tolerance"`
	UncertaintyThreshold    float64 `json:"uncertainty_threshold"`
	ProjectionTendency      float64 `json:"projection_tendency"`
	FalseConsensusTendency  float64 `json:"false_consensus_tendency"`
	WishfulThinkingTendency float64 `json:"wishful_thinking_tendency"`
	RejectionSensitivity    float64 `json:"rejection_sensitivity"`
}

func DefaultSchemaProfile(agentID string, cfg config.RelCognitionConfig) RelationshipSchemaProfile {
	d := cfg.SchemaDefaults
	if d.FriendThreshold == 0 {
		d.FriendThreshold = 0.50
		d.CloseFriendThreshold = 0.72
		d.RomanceThreshold = 0.58
		d.TrustThreshold = 0.50
		d.ExclusivityThreshold = 0.65
		d.CommitmentThreshold = 0.60
		d.IntimacyThreshold = 0.55
		d.AmbiguityTolerance = 0.50
		d.UncertaintyThreshold = 0.35
	}
	return RelationshipSchemaProfile{
		AgentID:                 agentID,
		ExclusivityThreshold:    d.ExclusivityThreshold,
		CommitmentThreshold:     d.CommitmentThreshold,
		IntimacyThreshold:       d.IntimacyThreshold,
		TrustThreshold:          d.TrustThreshold,
		FriendThreshold:         d.FriendThreshold,
		CloseFriendThreshold:    d.CloseFriendThreshold,
		RomanceThreshold:        d.RomanceThreshold,
		AmbiguityTolerance:      d.AmbiguityTolerance,
		UncertaintyThreshold:    d.UncertaintyThreshold,
		ProjectionTendency:      0.35,
		FalseConsensusTendency:  0.35,
		WishfulThinkingTendency: 0.30,
		RejectionSensitivity:    0.30,
	}
}

// RelationshipBelief holds an agent's subjective belief about what the relationship is.
// Non-mutually-exclusive labels hold independent confidence scores in [0,1];
// Unknown / Undetermined remain valid when evidence is sparse.
type RelationshipBelief struct {
	ObserverID         string             `json:"observer_id"`
	TargetID           string             `json:"target_id"`
	Hypotheses         map[string]float64 `json:"hypotheses"`
	PrimaryLabel       string             `json:"primary_label"`
	Confidence         float64            `json:"confidence"`
	Uncertainty        float64            `json:"uncertainty"`
	InterpretationBias string             `json:"interpretation_bias,omitempty"`
	LastUpdatedAt      int64              `json:"last_updated_at"`
}

func NewInitialBelief(observerID, targetID string) RelationshipBelief {
	return RelationshipBelief{
		ObserverID: observerID,
		TargetID:   targetID,
		Hypotheses: map[string]float64{
			"Unknown":      0.85,
			"Undetermined": 0.60,
			"Acquaintance": 0.15,
		},
		PrimaryLabel: "Unknown",
		Confidence:   0.20,
		Uncertainty:  0.80,
	}
}

// ExpectationVector represents expectations along key relationship facets.
type ExpectationVector struct {
	Exclusivity      float64 `json:"exclusivity"`
	ContactFrequency float64 `json:"contact_frequency"`
	EmotionalSupport float64 `json:"emotional_support"`
	Commitment       float64 `json:"commitment"`
	PrivacyRespect   float64 `json:"privacy_respect"`
}

func (e *ExpectationVector) ClampAll() {
	e.Exclusivity = Clamp01(e.Exclusivity)
	e.ContactFrequency = Clamp01(e.ContactFrequency)
	e.EmotionalSupport = Clamp01(e.EmotionalSupport)
	e.Commitment = Clamp01(e.Commitment)
	e.PrivacyRespect = Clamp01(e.PrivacyRespect)
}

// RelationshipExpectation separates Desired, Expected, BelievedTargetExpects, and MutuallyAgreed.
type RelationshipExpectation struct {
	Desired               ExpectationVector `json:"desired"`
	Expected              ExpectationVector `json:"expected"`
	BelievedTargetExpects ExpectationVector `json:"believed_target_expects"`
	MutuallyAgreed        ExpectationVector `json:"mutually_agreed"`
}

// MetaRelationshipPerception models 2nd-order perception ("What I think B thinks of me/us").
// Strictly capped at 2nd order and NEVER reads B's hidden state.
type MetaRelationshipPerception struct {
	BelievedTargetAffection       float64 `json:"believed_target_affection"`
	BelievedTargetRomantic        float64 `json:"believed_target_romantic"`
	BelievedTargetTrust           float64 `json:"believed_target_trust"`
	BelievedTargetCommitment      float64 `json:"believed_target_commitment"`
	BelievedTargetSatisfaction    float64 `json:"believed_target_satisfaction"`
	Confidence                    float64 `json:"confidence"`
	BiasApplied                   string  `json:"bias_applied,omitempty"`
	LastUpdatedAt                 int64   `json:"last_updated_at"`
}

// UpdateBeliefAndMeta updates an agent's subjective RelationshipBelief, Identity guesses,
// Expectations, and MetaRelationshipPerception using ONLY observable evidence + own dimensions + schema biases.
func UpdateBeliefAndMeta(
	dir *DirectionalRelationship,
	ownAttraction AttractionSnapshot,
	schema RelationshipSchemaProfile,
	cfg config.RelCognitionConfig,
	now int64,
) {
	if dir.Belief.Hypotheses == nil {
		dir.Belief.Hypotheses = make(map[string]float64)
	}

	// Aggregate weighted evidence from dir.EvidenceLog (no duplicate EventIDs exist).
	var posSupport, negSupport, romanticSignal, trustSignal, friendSignal, totalDiag float64
	halfLifeSec := cfg.Evidence.RecencyHalfLifeHours * 3600.0
	if halfLifeSec <= 0 {
		halfLifeSec = 168.0 * 3600.0
	}
	for _, ev := range dir.EvidenceLog {
		ageSec := float64(now - ev.Timestamp)
		if ageSec < 0 {
			ageSec = 0
		}
		recency := math.Exp(-math.Ln2 * ageSec / halfLifeSec)
		w := ev.Diagnosticity * ev.Reliability * recency
		totalDiag += w
		if ev.Valence >= 0 {
			posSupport += w * ev.Valence
		} else {
			negSupport += w * (-ev.Valence)
		}
		switch ev.SignalHint {
		case "romance", "explicit_expression":
			romanticSignal += w * ev.Valence
		case "trust", "emotional_support", "private_disclosure":
			trustSignal += w * ev.Valence
		case "friend", "shared_activity", "direct_conversation":
			friendSignal += w * ev.Valence
		}
	}

	d := dir.Dimensions
	evidenceCoverage := Clamp01(totalDiag / 3.0)
	closeness := Clamp01(0.45*d.EmotionalCloseness + 0.30*d.SharedHistory + 0.25*d.GeneralTrust)
	romanceScore := Clamp01(0.45*ownAttraction.Romantic + 0.25*ownAttraction.Sexual + 0.30*Clamp01(0.5+romanticSignal))
	friendScore := Clamp01(0.40*closeness + 0.30*ownAttraction.Social + 0.30*Clamp01(0.5+friendSignal))

	// Update hypotheses (non-mutually-exclusive)
	dir.Belief.Hypotheses["Unknown"] = Clamp01(1.0 - evidenceCoverage*1.1)
	dir.Belief.Hypotheses["Undetermined"] = Clamp01(0.75*(1.0-evidenceCoverage) + 0.25*d.Avoidance)
	dir.Belief.Hypotheses["Acquaintance"] = Clamp01(evidenceCoverage * 0.85)

	if friendScore >= schema.FriendThreshold*0.8 {
		dir.Belief.Hypotheses["Friend"] = Clamp01((friendScore - schema.FriendThreshold*0.5) * 1.4)
	} else {
		dir.Belief.Hypotheses["Friend"] = Clamp01(friendScore * 0.4)
	}
	if closeness >= schema.CloseFriendThreshold*0.85 && d.EmotionalTrust >= schema.TrustThreshold {
		dir.Belief.Hypotheses["CloseFriend"] = Clamp01((closeness - 0.35) * 1.3)
	} else {
		dir.Belief.Hypotheses["CloseFriend"] = Clamp01(closeness * 0.3)
	}
	if romanceScore >= schema.RomanceThreshold*0.75 {
		dir.Belief.Hypotheses["AmbiguousRomance"] = Clamp01(romanceScore * 0.9)
	} else {
		dir.Belief.Hypotheses["AmbiguousRomance"] = Clamp01(romanceScore * 0.25)
	}
	if d.Resentment > 0.45 || d.Distrust > 0.50 {
		dir.Belief.Hypotheses["Strained"] = Clamp01(0.5*d.Resentment + 0.5*d.Distrust)
	}

	// Determine PrimaryLabel conservatively: keep Unknown/Undetermined if evidence insufficient.
	primary := "Undetermined"
	bestScore := dir.Belief.Hypotheses["Undetermined"]
	if evidenceCoverage < 0.20 {
		primary = "Unknown"
		bestScore = dir.Belief.Hypotheses["Unknown"]
	} else {
		candidates := []string{"Acquaintance", "Friend", "CloseFriend", "AmbiguousRomance", "RomanticPartner", "Strained"}
		for _, c := range candidates {
			if sc, ok := dir.Belief.Hypotheses[c]; ok && sc > bestScore {
				bestScore = sc
				primary = c
			}
		}
	}
	dir.Belief.PrimaryLabel = primary
	dir.Belief.Confidence = Clamp01(0.25*evidenceCoverage + 0.75*bestScore)
	dir.Belief.Uncertainty = Clamp01(1.0 - dir.Belief.Confidence)
	dir.Belief.LastUpdatedAt = now

	// Sync perceived Social/Romantic identity tags (without touching MutuallyConfirmed partner tags).
	if dir.Belief.Hypotheses["Friend"] >= schema.FriendThreshold {
		dir.Identity.AddSocial(SocialFriend)
	}
	if dir.Belief.Hypotheses["CloseFriend"] >= schema.CloseFriendThreshold {
		dir.Identity.AddSocial(SocialCloseFriend)
	}
	if ownAttraction.Romantic >= schema.RomanceThreshold && !dir.Identity.HasRomantic(RomanticPartner) {
		dir.Identity.AddRomantic(RomanticInterested)
	}

	// 2nd-order MetaPerception: strictly from observer's own evidence + biases (NO target state reading).
	obsSignal := Clamp01(0.5 + 0.35*(posSupport-negSupport)/(1.0+totalDiag))
	projBias := 0.0
	wishBias := 0.0
	rejBias := 0.0
	biasTag := ""
	if cfg.Modules.CognitiveBiases {
		projBias = schema.ProjectionTendency * cfg.Biases.ProjectionWeight * (ownAttraction.Social - 0.5)
		wishBias = schema.WishfulThinkingTendency * cfg.Biases.WishfulThinkingWeight * ownAttraction.Romantic
		rejBias = schema.RejectionSensitivity * cfg.Biases.RejectionSensitivityWeight * (1.0 - d.EmotionalSafety)
		if wishBias > 0.05 {
			biasTag = "wishful_thinking"
		} else if rejBias > 0.05 {
			biasTag = "rejection_sensitivity"
		} else if math.Abs(projBias) > 0.04 {
			biasTag = "projection"
		}
	}
	dir.MetaPerception = MetaRelationshipPerception{
		BelievedTargetAffection:    Clamp01(obsSignal + projBias + wishBias - rejBias),
		BelievedTargetRomantic:     Clamp01(0.5*Clamp01(0.5+romanticSignal) + wishBias + 0.5*projBias - rejBias),
		BelievedTargetTrust:        Clamp01(0.6*d.BenevolenceTrust + 0.4*obsSignal - 0.5*rejBias),
		BelievedTargetCommitment:   Clamp01(0.5*d.Commitment + 0.5*obsSignal - 0.4*rejBias),
		BelievedTargetSatisfaction: Clamp01(obsSignal + 0.3*d.PerceivedResponsiveness - 0.5*d.Resentment),
		Confidence:                 Clamp01(0.2 + 0.7*evidenceCoverage),
		BiasApplied:                biasTag,
		LastUpdatedAt:              now,
	}

	// False consensus influences what observer believes target expects.
	fc := 0.0
	if cfg.Modules.CognitiveBiases {
		fc = schema.FalseConsensusTendency * cfg.Biases.FalseConsensusWeight
	}
	dir.Expectations.BelievedTargetExpects = ExpectationVector{
		Exclusivity:      Clamp01((1-fc)*dir.Expectations.BelievedTargetExpects.Exclusivity + fc*dir.Expectations.Desired.Exclusivity),
		ContactFrequency: Clamp01((1-fc)*dir.Expectations.BelievedTargetExpects.ContactFrequency + fc*dir.Expectations.Desired.ContactFrequency),
		EmotionalSupport: Clamp01((1-fc)*dir.Expectations.BelievedTargetExpects.EmotionalSupport + fc*dir.Expectations.Desired.EmotionalSupport),
		Commitment:       Clamp01((1-fc)*dir.Expectations.BelievedTargetExpects.Commitment + fc*dir.Expectations.Desired.Commitment),
		PrivacyRespect:   Clamp01((1-fc)*dir.Expectations.BelievedTargetExpects.PrivacyRespect + fc*dir.Expectations.Desired.PrivacyRespect),
	}

	// Update Uncertainty
	dir.Uncertainty = RelationshipUncertainty{
		StatusUncertainty:      dir.Belief.Uncertainty,
		ReciprocityUncertainty: Clamp01(1.0 - dir.MetaPerception.Confidence),
		FutureUncertainty:      Clamp01(0.5*(1.0-d.Predictability) + 0.5*(1.0-d.Commitment)),
		BoundaryUncertainty:    Clamp01(1.0 - evidenceCoverage),
	}
	dir.Uncertainty.Overall = Clamp01(0.30*dir.Uncertainty.StatusUncertainty +
		0.30*dir.Uncertainty.ReciprocityUncertainty +
		0.20*dir.Uncertainty.FutureUncertainty +
		0.20*dir.Uncertainty.BoundaryUncertainty)

	// Update Evaluation (Satisfaction & Fairness)
	invest := (d.TimeInvestment + d.EmotionalInvestment + d.ResourceInvestment) / 3.0
	reward := (d.PerceivedResponsiveness + d.EmotionalSafety + d.Gratitude) / 3.0
	dir.Evaluation = RelationshipEvaluation{
		Satisfaction:      Clamp01(reward - 0.5*d.Disappointment - 0.4*d.EmotionalExhaustion),
		PerceivedFairness: Clamp01(1.0 - d.PerceivedUnfairness),
		InvestmentBalance: Clamp01(0.5 + 0.5*(reward-invest)),
		NetReward:         Clamp01(reward - 0.5*d.Resentment),
		LastEvaluatedAt:   now,
	}
	dir.LastUpdatedAt = now
}
