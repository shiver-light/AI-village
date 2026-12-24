package drives

import (
	"math"
	"sort"

	"between-mountains/engine/internal/config"
)

var AllDriveNames = []string{
	"Libido",
	"RomanceNeed",
	"IntimacyNeed",
	"TouchNeed",
	"AttachmentNeed",
	"LoveReceptionNeed",
	"DesirabilityNeed",
	"ValidationNeed",
	"CompanionshipNeed",
	"NoveltySeeking",
	"SensationSeeking",
	"ExclusivityNeed",
	"AutonomyNeed",
	"ControlNeed",
	"SecurityNeed",
	"ExplorationNeed",
}

type Contribution struct {
	Source string  `json:"source"`
	Delta  float64 `json:"delta"`
}

type Drive struct {
	Name            string         `json:"name"`
	Baseline        float64        `json:"baseline"`
	Current         float64        `json:"current"`
	Satisfaction    float64        `json:"satisfaction"`
	Frustration     float64        `json:"frustration"`
	Importance      float64        `json:"importance"`
	RecoveryRate    float64        `json:"recovery_rate"`
	DecayRate       float64        `json:"decay_rate"`
	Sensitivity     float64        `json:"sensitivity"`
	AdaptationRate  float64        `json:"adaptation_rate"`
	LastUpdatedAt   int64          `json:"last_updated_at"`
	LastSatisfiedAt int64          `json:"last_satisfied_at"`
	Contributions   []Contribution `json:"contributions,omitempty"`
}

type DriveProfile struct {
	AgentID string            `json:"agent_id"`
	IsAdult bool              `json:"is_adult"`
	Drives  map[string]*Drive `json:"drives"`
}

// PsychContext provides read-only psychological/physical state from Phase 3.5A without circular imports.
type PsychContext struct {
	Age                  int
	SelfEsteem           float64
	SelfAcceptance       float64
	RejectionSensitivity float64
	ShameSensitivity     float64
	PerceivedControl     float64
	EmotionalAwareness   float64
	MoodValence          float64
	MoodArousal          float64
	Loneliness           float64
	Anxiety              float64
	Shame                float64
	Safety               float64
	Fatigue              float64
	Boredom              float64
	EmotionalSafety      float64
	HasRejectionRecent   bool
}

func Clamp01(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0.5
	}
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func (p *DriveProfile) Get(name string) (*Drive, bool) {
	if p == nil || p.Drives == nil {
		return nil, false
	}
	d, ok := p.Drives[name]
	return d, ok
}

// Satisfy applies full or partial satisfaction to a drive, reducing Current and easing Frustration.
func (p *DriveProfile) Satisfy(name string, amount float64, now int64) {
	d, ok := p.Get(name)
	if !ok || amount <= 0 {
		return
	}
	if !p.IsAdult && name == "Libido" {
		return
	}
	amount = Clamp01(amount)
	d.Satisfaction = Clamp01(d.Satisfaction + (1.0-d.Satisfaction)*amount)
	d.Current = Clamp01(d.Current * (1.0 - 0.65*amount))
	d.Frustration = Clamp01(d.Frustration * (1.0 - 0.45*amount))
	d.LastSatisfiedAt = now
	d.LastUpdatedAt = now
}

// Stimulate applies an external stimulus to Current modulated by Sensitivity.
func (p *DriveProfile) Stimulate(name string, stimulus float64, source string, now int64) {
	d, ok := p.Get(name)
	if !ok || stimulus == 0 {
		return
	}
	if !p.IsAdult && name == "Libido" {
		return
	}
	delta := stimulus * (0.5 + d.Sensitivity)
	before := d.Current
	d.Current = Clamp01(d.Current + delta)
	d.LastUpdatedAt = now
	if source != "" {
		d.Contributions = append(d.Contributions, Contribution{
			Source: source,
			Delta:  math.Round((d.Current-before)*1000) / 1000,
		})
		if len(d.Contributions) > 6 {
			d.Contributions = d.Contributions[len(d.Contributions)-6:]
		}
	}
}

// StepDrives advances all 16 drives over simSeconds using continuous exponential recovery/decay
// and independent satisfaction/frustration dynamics.
func (p *DriveProfile) StepDrives(
	simSeconds float64,
	now int64,
	ctx PsychContext,
	cfg config.DrivesConfig,
	interactionOffsets map[string]float64,
	interactionContribs map[string][]Contribution,
) {
	if p == nil || simSeconds <= 0 || !cfg.Drives.EnableDriveSystem {
		return
	}
	hours := simSeconds / 3600.0
	def := cfg.Drives.Defaults

	for _, name := range AllDriveNames {
		d, ok := p.Drives[name]
		if !ok {
			continue
		}
		// Non-adult or unknown age: Libido remains 0 and inactive
		if !p.IsAdult && name == "Libido" {
			d.Baseline = 0
			d.Current = 0
			d.Satisfaction = 0
			d.Frustration = 0
			d.LastUpdatedAt = now
			continue
		}

		// 1. Natural satisfaction decay over time
		satDecay := def.SatisfactionDecayPerHour * hours
		d.Satisfaction = Clamp01(d.Satisfaction - satDecay)

		// 2. Compute Target for Current using snapshot-based baseline, unmet need, and interaction offsets
		unmetFactor := (1.0 - d.Satisfaction) * 0.35
		offset := 0.0
		if interactionOffsets != nil {
			offset = interactionOffsets[name]
		}
		target := Clamp01(d.Baseline + unmetFactor + offset)

		k := d.RecoveryRate
		if d.Current > target {
			k = d.DecayRate
		}
		if k <= 0 {
			k = 0.08
		}
		// Continuous exponential step: D(t+dt) = Target + (D(t) - Target) * exp(-k * dt_hours)
		expFactor := math.Exp(-k * hours)
		d.Current = Clamp01(target + (d.Current-target)*expFactor)

		// 3. Independent Frustration accumulation / relief
		// High Current + low Satisfaction + high Importance accumulates frustration;
		// high Satisfaction gradually relieves frustration.
		tolerance := 0.35 + 0.40*ctx.SelfAcceptance
		if d.Current > 0.55 && d.Satisfaction < 0.45 {
			accum := def.FrustrationAccumPerHour * d.Current * (1.0 - d.Satisfaction) * (0.4 + 0.6*d.Importance) * (1.2 - 0.5*tolerance) * hours
			d.Frustration = Clamp01(d.Frustration + accum)
		} else if d.Satisfaction > 0.60 {
			relief := def.FrustrationReliefPerHour * d.Satisfaction * hours
			d.Frustration = Clamp01(d.Frustration - relief)
		}

		// 4. Explainability contributions (from real computed sources)
		if interactionContribs != nil && len(interactionContribs[name]) > 0 {
			d.Contributions = interactionContribs[name]
		}
		d.LastUpdatedAt = now
	}
}

func (p *DriveProfile) TopDrives(n int) []*Drive {
	list := make([]*Drive, 0, len(p.Drives))
	for _, d := range p.Drives {
		list = append(list, d)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Current > list[j].Current })
	if n > 0 && len(list) > n {
		list = list[:n]
	}
	return list
}

func (p *DriveProfile) AverageFrustration() float64 {
	if p == nil || len(p.Drives) == 0 {
		return 0
	}
	sum := 0.0
	cnt := 0
	for name, d := range p.Drives {
		if !p.IsAdult && name == "Libido" {
			continue
		}
		sum += d.Frustration
		cnt++
	}
	if cnt == 0 {
		return 0
	}
	return sum / float64(cnt)
}
