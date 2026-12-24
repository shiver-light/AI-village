package courtship

import (
	"math"

	"between-mountains/engine/internal/config"
)

type SignalVisibility string

const (
	VisPrivate          SignalVisibility = "Private"
	VisParticipantsOnly SignalVisibility = "ParticipantsOnly"
	VisLocalObservers   SignalVisibility = "LocalObservers"
	VisPublic           SignalVisibility = "Public"
)

// SocialSignal separates observable properties from simulator-only ActualIntent.
// Receivers may NEVER read ActualIntent or UnderlyingMotivation.
type SocialSignal struct {
	SignalID            string           `json:"signal_id"`
	ActorID             string           `json:"actor_id"`
	RecipientID         string           `json:"recipient_id"`
	SignalType          string           `json:"signal_type"`
	SourceActionID      string           `json:"source_action_id"`
	Context             string           `json:"context"`
	ObservableContent   string           `json:"observable_content"`
	Intensity           float64          `json:"intensity"`
	Clarity             float64          `json:"clarity"`
	Ambiguity           float64          `json:"ambiguity"`
	Cost                float64          `json:"cost"`
	PersonalSpecificity float64          `json:"personal_specificity"`
	Exclusivity         float64          `json:"exclusivity"`
	ExposureRisk        float64          `json:"exposure_risk"`
	Visibility          SignalVisibility `json:"visibility"`
	Timestamp           int64            `json:"timestamp"`
	ExpiresAt           int64            `json:"expires_at"`

	// Illusion of Transparency (sender's subjective belief; NOT synced to receiver)
	PerceivedSignalClarity float64 `json:"perceived_signal_clarity"`

	// Simulator-only fields (strictly isolated from receiver interpretation)
	ActualIntent         string `json:"actual_intent,omitempty"`
	UnderlyingMotivation string `json:"underlying_motivation,omitempty"`
}

// SignalHypothesis names candidate interpretations of an observed social signal.
var SignalHypotheses = []string{
	"OrdinaryFriendliness",
	"Politeness",
	"Friendship",
	"RomanticInterest",
	"SexualInterest",
	"Gratitude",
	"EmotionalSupport",
	"Cooperation",
	"ValidationSeeking",
	"SocialObligation",
	"Unknown",
}

// SignalInterpretation records a receiver's independent Bayesian/heuristic interpretation.
type SignalInterpretation struct {
	SignalID              string             `json:"signal_id"`
	ReceiverID            string             `json:"receiver_id"`
	ActorID               string             `json:"actor_id"`
	Posterior             map[string]float64 `json:"posterior"`
	TopInterpretation     string             `json:"top_interpretation"`
	RomanticLikelihood    float64            `json:"romantic_likelihood"`
	Confidence            float64            `json:"confidence"`
	Timestamp             int64              `json:"timestamp"`
}

// InterpretSignal computes receiver's independent interpretation using ONLY observable signal fields
// and receiver's own prior/biases — NEVER reading signal.ActualIntent.
func InterpretSignal(
	sig SocialSignal,
	receiverID string,
	existingRomanticBelief float64,
	actorFriendlinessBaseline float64,
	desiredRomanticOutcome float64,
	cfg config.CourtshipConfig,
) SignalInterpretation {
	// Specificity discount: if actor is friendly to everyone, ordinary warmth is discounted
	specificityFactor := Clamp01(sig.PersonalSpecificity - 0.35*actorFriendlinessBaseline + 0.25)
	clarity := sig.Clarity
	ambiguity := sig.Ambiguity

	priors := map[string]float64{
		"OrdinaryFriendliness": 0.25,
		"Politeness":           0.20,
		"Friendship":           0.20 + 0.10*actorFriendlinessBaseline,
		"RomanticInterest":     0.08 + 0.25*existingRomanticBelief + 0.12*desiredRomanticOutcome,
		"SexualInterest":       0.04 + 0.10*existingRomanticBelief,
		"Gratitude":            0.10,
		"EmotionalSupport":     0.12,
		"Cooperation":          0.12,
		"ValidationSeeking":    0.08,
		"SocialObligation":     0.08,
		"Unknown":              math.Max(0.10, cfg.SignalInterpretation.UnknownPrior),
	}

	likelihoods := map[string]float64{
		"OrdinaryFriendliness": 0.4 + 0.5*(1.0-clarity)*(1.0-sig.Exclusivity),
		"Politeness":           0.35 + 0.5*(1.0-sig.Cost),
		"Friendship":           0.4 + 0.4*sig.Intensity*(1.0-sig.Exclusivity*0.5),
		"RomanticInterest":     0.15 + 0.85*clarity*specificityFactor + 0.35*sig.Cost + 0.30*sig.Exclusivity,
		"SexualInterest":       0.10 + 0.55*clarity*sig.Exclusivity,
		"Gratitude":            0.25,
		"EmotionalSupport":     0.30,
		"Cooperation":          0.30,
		"ValidationSeeking":    0.25 + 0.2*ambiguity,
		"SocialObligation":     0.25 * (1.0 - sig.Cost),
		"Unknown":              0.25 + 0.65*ambiguity,
	}

	switch sig.SignalType {
	case string(ActExpressRomanticInterest), string(ActExpressAttraction), string(ActAskForDate), string(ActProposeRomanticRelationship):
		likelihoods["RomanticInterest"] += 0.95 * clarity
		likelihoods["OrdinaryFriendliness"] *= 0.20
		likelihoods["Politeness"] *= 0.15
	case string(ActExpressSpecialInterest), string(ActExpressEnjoymentOfCompany), string(ActAskRelationshipPreference):
		likelihoods["RomanticInterest"] += 0.45 * specificityFactor
		likelihoods["Friendship"] += 0.35
	case string(ActOfferHelp), string(ActStartConversation):
		likelihoods["OrdinaryFriendliness"] += 0.45
		likelihoods["Cooperation"] += 0.40
		likelihoods["RomanticInterest"] *= 0.45
	}

	rawPost := make(map[string]float64, len(SignalHypotheses))
	var sum float64
	for _, h := range SignalHypotheses {
		v := math.Max(0.001, priors[h]*likelihoods[h])
		rawPost[h] = v
		sum += v
	}
	post := make(map[string]float64, len(SignalHypotheses))
	topH := "Unknown"
	topV := -1.0
	for _, h := range SignalHypotheses {
		p := rawPost[h] / sum
		post[h] = p
		if p > topV {
			topV = p
			topH = h
		}
	}

	// Preserve Unknown when clarity is low and ambiguity is high
	if ambiguity > 0.65 && clarity < 0.30 && post["Unknown"] >= 0.15 {
		topH = "Unknown"
	}

	return SignalInterpretation{
		SignalID:           sig.SignalID,
		ReceiverID:         receiverID,
		ActorID:            sig.ActorID,
		Posterior:          post,
		TopInterpretation:  topH,
		RomanticLikelihood: Clamp01(post["RomanticInterest"] + 0.5*post["SexualInterest"]),
		Confidence:         Clamp01(clarity * (1.0 - 0.5*ambiguity)),
		Timestamp:          sig.Timestamp,
	}
}
