package mobile

import (
	"encoding/json"
	"errors"
	"fmt"

	"between-mountains/engine/internal/motivation"
	"between-mountains/engine/internal/psychsexualadapter"
	"between-mountains/engine/internal/relationship"
)

type DirectedRelationView struct {
	TargetID           string  `json:"target_id"`
	TargetName         string  `json:"target_name"`
	Familiarity        float64 `json:"familiarity"`
	Trust              float64 `json:"trust"`
	Affection          float64 `json:"affection"`
	Intimacy           float64 `json:"intimacy"`
	RomanticAttraction float64 `json:"romantic_attraction"`
	SexualAttraction   float64 `json:"sexual_attraction"`
	Attachment         float64 `json:"attachment"`
	Conflict           float64 `json:"conflict"`
	Satisfaction       float64 `json:"satisfaction"`
}

type MotivationModuleView struct {
	Module string  `json:"module"`
	Mode   string  `json:"mode"`
	Weight float64 `json:"weight"`
}

func (s *Session) GetAgentInspectorJSON(agentID string) (string, error) {
	s.mu.Lock()
	rt := s.rt
	s.mu.Unlock()
	if rt == nil || rt.Engine() == nil {
		return "", errors.New("world is not open")
	}
	eng := rt.Engine()
	base, ok := eng.MindInspectorForAgent(agentID)
	if !ok {
		return "", fmt.Errorf("agent %q not found", agentID)
	}

	// Enrich with Motivation Registry modules
	var modViews []MotivationModuleView
	if eng.Motivation != nil {
		for _, mod := range []motivation.ModuleID{
			motivation.ModPhysiology, motivation.ModWork, motivation.ModRest,
			motivation.ModSocial, motivation.ModRomance, motivation.ModPsychsexual,
			motivation.ModGoals, motivation.ModEntertainment,
		} {
			mode, weight, _ := eng.Motivation.Resolve(agentID, mod)
			modViews = append(modViews, MotivationModuleView{
				Module: string(mod),
				Mode:   string(mode),
				Weight: weight,
			})
		}
	}
	base["motivation_modules"] = modViews

	// Enrich with PsychSexual runtime state & per-target evaluations (observer-isolated)
	if eng.PsychSexual != nil && eng.PsychSexual.Enabled {
		if ar, exists := eng.PsychSexual.Agents[agentID]; exists && ar != nil {
			st := ar.Engine.ExportState()
			var evals []*psychsexualadapter.TargetEval
			for _, ev := range ar.TargetEvaluations {
				if ev != nil {
					evals = append(evals, ev)
				}
			}
			base["psychsexual"] = map[string]any{
				"enabled":            true,
				"mode":               eng.PsychSexual.IntegrationMode,
				"traits":             st.Traits,
				"state":              st.State,
				"last_result":        ar.LastResult,
				"last_a_free":        ar.LastAFree,
				"target_evaluations": evals,
				"stats":              eng.PsychSexual.Stats,
			}
		}
	}

	// Enrich with full directed relationships (A -> target)
	var dirRels []DirectedRelationView
	for _, oid := range eng.AgentOrder {
		if oid == agentID {
			continue
		}
		r, ok := eng.RelMgr.Get(agentID, oid)
		if !ok || r.FirstMetAt == 0 {
			continue
		}
		other, _ := eng.GetAgent(oid)
		otherName := oid
		if other != nil {
			otherName = other.Name
		}
		var romAttr, sexAttr, intim, attach, confl, sat float64
		if eng.AttrGraph != nil {
			if ast, ok := eng.AttrGraph.GetAttraction(agentID, oid); ok && ast != nil {
				if d := ast.Dimensions["Romantic"]; d != nil {
					romAttr = d.Current
				}
				if d := ast.Dimensions["Sexual"]; d != nil {
					sexAttr = d.Current
				}
			}
		}
		intim = r.Affection
		if eng.RelCog != nil {
			if rc, ok := eng.RelCog.GetDirection(agentID, oid); ok && rc != nil {
				attach = rc.Dimensions.Attachment
				sat = rc.Dimensions.EmotionalSafety
			}
		}
		dirRels = append(dirRels, DirectedRelationView{
			TargetID:           oid,
			TargetName:         otherName,
			Familiarity:        r.Familiarity,
			Trust:              r.Trust,
			Affection:          r.Affection,
			Intimacy:           intim,
			RomanticAttraction: romAttr,
			SexualAttraction:   sexAttr,
			Attachment:         attach,
			Conflict:           confl,
			Satisfaction:       sat,
		})
	}
	base["directed_relationships"] = dirRels

	if eng.Goals != nil {
		base["goals"] = eng.Goals.ForAgent(agentID)
	}
	if eng.Conflict != nil {
		base["conflict_summary"] = eng.Conflict.ForAgent(agentID)
	}
	if eng.IntMgr != nil {
		base["commitments"] = eng.IntMgr.PendingCommitmentsFor(agentID)
	}

	raw, err := json.Marshal(base)
	return string(raw), err
}

type NetworkNodeView struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Occupation string `json:"occupation"`
	GroupCount int    `json:"group_count"`
}

type NetworkEdgeView struct {
	Source             string  `json:"source"`
	Target             string  `json:"target"`
	Weight             float64 `json:"weight"`
	Familiarity        float64 `json:"familiarity"`
	Trust              float64 `json:"trust"`
	Affection          float64 `json:"affection"`
	RomanticAttraction float64 `json:"romantic_attraction"`
	SexualAttraction   float64 `json:"sexual_attraction"`
	Conflict           float64 `json:"conflict"`
}

func (s *Session) GetSocialNetworkJSON(layer string, minThreshold float64) (string, error) {
	s.mu.Lock()
	rt := s.rt
	s.mu.Unlock()
	if rt == nil || rt.Engine() == nil {
		return "", errors.New("world is not open")
	}
	eng := rt.Engine()
	ws := rt.GetWorldState()

	nodes := make([]NetworkNodeView, 0, len(ws.Agents))
	for _, ag := range ws.Agents {
		gc := 0
		if eng.Groups != nil {
			gc = len(eng.Groups.ForAgent(ag.ID).Groups)
		}
		nodes = append(nodes, NetworkNodeView{
			ID:         ag.ID,
			Name:       ag.Name,
			Occupation: ag.Occupation,
			GroupCount: gc,
		})
	}

	var edges []NetworkEdgeView
	for _, r := range eng.RelMgr.All() {
		if r.FirstMetAt == 0 {
			continue
		}
		var romAttr, sexAttr, confl float64
		if eng.AttrGraph != nil {
			if ast, ok := eng.AttrGraph.GetAttraction(r.SourceID, r.TargetID); ok && ast != nil {
				if d := ast.Dimensions["Romantic"]; d != nil {
					romAttr = d.Current
				}
				if d := ast.Dimensions["Sexual"]; d != nil {
					sexAttr = d.Current
				}
			}
		}
		if eng.Conflict != nil {
			if cs := eng.Conflict.ForAgent(r.SourceID); len(cs.Episodes) > 0 {
				confl = float64(len(cs.Episodes))
			}
		}
		var w float64
		switch layer {
		case "trust":
			w = r.Trust
		case "friendship", "intimacy":
			w = r.Affection
		case "romantic":
			w = romAttr
		case "sexual":
			w = sexAttr
		case "conflict":
			w = confl
		default: // familiarity
			w = r.Familiarity
		}
		if w < minThreshold {
			continue
		}
		edges = append(edges, NetworkEdgeView{
			Source:             r.SourceID,
			Target:             r.TargetID,
			Weight:             w,
			Familiarity:        r.Familiarity,
			Trust:              r.Trust,
			Affection:          r.Affection,
			RomanticAttraction: romAttr,
			SexualAttraction:   sexAttr,
			Conflict:           confl,
		})
	}

	out := map[string]any{
		"layer": layer,
		"nodes": nodes,
		"edges": edges,
	}
	raw, err := json.Marshal(out)
	return string(raw), err
}

func (s *Session) GetDyadicComparisonJSON(agentA string, agentB string) (string, error) {
	s.mu.Lock()
	rt := s.rt
	s.mu.Unlock()
	if rt == nil || rt.Engine() == nil {
		return "", errors.New("world is not open")
	}
	eng := rt.Engine()

	relAB, _ := eng.RelMgr.Get(agentA, agentB)
	relBA, _ := eng.RelMgr.Get(agentB, agentA)
	var attrAB, attrBA any
	if eng.AttrGraph != nil {
		attrAB, _ = eng.AttrGraph.GetAttraction(agentA, agentB)
		attrBA, _ = eng.AttrGraph.GetAttraction(agentB, agentA)
	}
	var rcAB, rcBA any
	if eng.RelCog != nil {
		rcAB, _ = eng.RelCog.GetDirection(agentA, agentB)
		rcBA, _ = eng.RelCog.GetDirection(agentB, agentA)
	}
	var psAB, psBA any
	if eng.PsychSexual != nil && eng.PsychSexual.Enabled {
		if arA, ok := eng.PsychSexual.Agents[agentA]; ok && arA != nil {
			psAB = arA.TargetEvaluations[agentB]
		}
		if arB, ok := eng.PsychSexual.Agents[agentB]; ok && arB != nil {
			psBA = arB.TargetEvaluations[agentA]
		}
	}

	out := map[string]any{
		"agent_a":        agentA,
		"agent_b":        agentB,
		"rel_ab":         relAB,
		"rel_ba":         relBA,
		"attr_ab":        attrAB,
		"attr_ba":        attrBA,
		"cognition_ab":   rcAB,
		"cognition_ba":   rcBA,
		"psychsexual_ab": psAB,
		"psychsexual_ba": psBA,
		"trust_asymmetry": relAB.Trust - relBA.Trust,
		"affection_asymmetry": relAB.Affection - relBA.Affection,
	}
	raw, err := json.Marshal(out)
	return string(raw), err
}

func (s *Session) GetPsychologicalTimelineJSON(agentID string) (string, error) {
	s.mu.Lock()
	rt := s.rt
	s.mu.Unlock()
	if rt == nil || rt.Engine() == nil {
		return "", errors.New("world is not open")
	}
	eng := rt.Engine()
	ag, ok := eng.GetAgent(agentID)
	if !ok {
		return "", fmt.Errorf("agent %q not found", agentID)
	}
	var traces any
	if eng.Causal != nil {
		traces = eng.Causal.QueryByAgent(agentID, 30)
	}
	var rels []relationship.Relationship
	for _, oid := range eng.AgentOrder {
		if oid == agentID {
			continue
		}
		if r, ok := eng.RelMgr.Get(agentID, oid); ok && r.FirstMetAt > 0 {
			rels = append(rels, r)
		}
	}
	out := map[string]any{
		"agent_id":      agentID,
		"world_seconds": rt.GetWorldState().WorldSeconds,
		"needs":         ag.Needs,
		"emotions":      ag.Emotions,
		"relations":     rels,
		"causal_traces": traces,
		"memories":      eng.MemStore.ForAgent(agentID, 20),
	}
	raw, err := json.Marshal(out)
	return string(raw), err
}
