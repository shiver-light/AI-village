package psychology

import "math"

type DiscrepancyReport struct {
	IdealDiscrepancy        float64            `json:"ideal_discrepancy"`
	OughtDiscrepancy        float64            `json:"ought_discrepancy"`
	PresentationDiscrepancy float64            `json:"presentation_discrepancy"`
	ReflectedDiscrepancy    float64            `json:"reflected_discrepancy"`
	CalibrationGaps         map[string]float64 `json:"calibration_gaps,omitempty"`
	ActivatedIdealGap       float64            `json:"activated_ideal_gap"`
	ActivatedOughtGap       float64            `json:"activated_ought_gap"`
	HasValidWeights         bool               `json:"has_valid_weights"`
}

// ComputeDiscrepancies evaluates all 5 self-discrepancy classes.
// Only activatedDims contribute to short-term ActivatedIdealGap / ActivatedOughtGap
// so agents are not perpetually depressed simply for having an Ideal Self.
func ComputeDiscrepancies(sc *SelfConcept, activatedDims []string, relImportance map[string]float64) DiscrepancyReport {
	rep := DiscrepancyReport{
		CalibrationGaps: make(map[string]float64),
	}
	if sc == nil || len(sc.Dimensions) == 0 {
		return rep
	}

	var sumImp, sumIdeal, sumOught, sumPres float64
	for _, d := range sc.Dimensions {
		if d.Importance <= 0 {
			continue
		}
		sumImp += d.Importance
		sumIdeal += d.Importance * math.Max(0, d.Ideal-d.Actual)
		sumOught += d.Importance * math.Max(0, d.Ought-d.Actual)
		sumPres += d.Importance * math.Abs(d.Presented-d.Actual)

		if objVal, ok := sc.ObjectiveProxyFor(d.ID); ok {
			rep.CalibrationGaps[d.ID] = math.Round((d.Actual-objVal)*1000) / 1000
		}
	}

	if sumImp > 0 {
		rep.HasValidWeights = true
		rep.IdealDiscrepancy = Clamp01(sumIdeal / sumImp)
		rep.OughtDiscrepancy = Clamp01(sumOught / sumImp)
		rep.PresentationDiscrepancy = Clamp01(sumPres / sumImp)
	}

	// Activated-only short-term discrepancy
	if len(activatedDims) > 0 {
		var aImp, aIdeal, aOught float64
		for _, dimID := range activatedDims {
			d, ok := sc.Dimensions[dimID]
			if !ok || d.Importance <= 0 {
				continue
			}
			aImp += d.Importance
			aIdeal += d.Importance * math.Max(0, d.Ideal-d.Actual)
			aOught += d.Importance * math.Max(0, d.Ought-d.Actual)
		}
		if aImp > 0 {
			rep.ActivatedIdealGap = Clamp01(aIdeal / aImp)
			rep.ActivatedOughtGap = Clamp01(aOught / aImp)
		}
	}

	// Reflected discrepancy across known observers
	var refWeightSum, refGapSum float64
	for _, re := range sc.Reflected {
		if !re.Known || re.Confidence <= 0.05 {
			continue
		}
		d, ok := sc.Dimensions[re.DimensionID]
		if !ok {
			continue
		}
		relW := 0.5
		if relImportance != nil {
			if w, ok := relImportance[re.ObserverID]; ok {
				relW = w
			}
		}
		w := relW * d.Importance * re.Confidence * (0.4 + 0.6*sc.Core.ApprovalDependence)
		gap := math.Max(0, d.Presented-re.Value)
		refWeightSum += w
		refGapSum += w * gap
	}
	if refWeightSum > 0 {
		rep.ReflectedDiscrepancy = Clamp01(refGapSum / refWeightSum)
	}

	return rep
}
