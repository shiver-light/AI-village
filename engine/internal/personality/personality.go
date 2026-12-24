package personality

// Traits represents the 12 personality dimensions, all in [0.0, 1.0].
type Traits struct {
	Openness          float64 `json:"openness"`
	Conscientiousness float64 `json:"conscientiousness"`
	Extraversion      float64 `json:"extraversion"`
	Agreeableness     float64 `json:"agreeableness"`
	Neuroticism       float64 `json:"neuroticism"`
	Empathy           float64 `json:"empathy"`
	Jealousy          float64 `json:"jealousy"`
	Honesty           float64 `json:"honesty"`
	Ambition          float64 `json:"ambition"`
	SelfEsteem        float64 `json:"self_esteem"`
	Curiosity         float64 `json:"curiosity"`
	Independence      float64 `json:"independence"`
}

func Clamp(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func (t *Traits) Normalize() {
	t.Openness = Clamp(t.Openness)
	t.Conscientiousness = Clamp(t.Conscientiousness)
	t.Extraversion = Clamp(t.Extraversion)
	t.Agreeableness = Clamp(t.Agreeableness)
	t.Neuroticism = Clamp(t.Neuroticism)
	t.Empathy = Clamp(t.Empathy)
	t.Jealousy = Clamp(t.Jealousy)
	t.Honesty = Clamp(t.Honesty)
	t.Ambition = Clamp(t.Ambition)
	t.SelfEsteem = Clamp(t.SelfEsteem)
	t.Curiosity = Clamp(t.Curiosity)
	t.Independence = Clamp(t.Independence)
}
