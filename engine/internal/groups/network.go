package groups

import (
	"fmt"
	"math"
	"sort"

	"between-mountains/engine/internal/relationship"
)

// ComputeObjectiveNetworkMetrics computes observer-only global network analytics.
// Never exposed directly to ordinary agent decisions.
func ComputeObjectiveNetworkMetrics(agentIDs []string, rels []relationship.Relationship, now int64) NetworkMetricsSnapshot {
	n := len(agentIDs)
	snap := NetworkMetricsSnapshot{
		UpdatedAt:             now,
		DegreeCentrality:      make(map[string]float64, n),
		WeightedDegree:        make(map[string]float64, n),
		BetweennessCentrality: make(map[string]float64, n),
		ClusteringCoefficient: make(map[string]float64, n),
	}
	if n == 0 {
		return snap
	}

	dirAdj := make(map[string]map[string]bool, n)
	undirAdj := make(map[string]map[string]bool, n)
	for _, id := range agentIDs {
		dirAdj[id] = make(map[string]bool)
		undirAdj[id] = make(map[string]bool)
	}

	dirEdges := 0
	for _, r := range rels {
		if r.FirstMetAt == 0 || r.Terminated {
			continue
		}
		if r.Familiarity >= 10 || r.Affection >= 10 {
			dirAdj[r.SourceID][r.TargetID] = true
			undirAdj[r.SourceID][r.TargetID] = true
			undirAdj[r.TargetID][r.SourceID] = true
			dirEdges++
			w := math.Max(0, r.Affection)/100.0 + math.Max(0, r.Trust)/100.0 + r.Familiarity/100.0
			snap.WeightedDegree[r.SourceID] += w
		}
	}

	// Reciprocity & Density
	mutualDir := 0
	for _, u := range agentIDs {
		for v := range dirAdj[u] {
			if dirAdj[v][u] {
				mutualDir++
			}
		}
	}
	if dirEdges > 0 {
		snap.Reciprocity = float64(mutualDir) / float64(dirEdges)
	}
	if n > 1 {
		snap.Density = float64(dirEdges) / float64(n*(n-1))
	}

	// Degree Centrality, Clustering Coefficient, Isolates
	sumCluster := 0.0
	for _, u := range agentIDs {
		deg := len(undirAdj[u])
		if n > 1 {
			snap.DegreeCentrality[u] = float64(deg) / float64(n-1)
		}
		if deg == 0 {
			snap.Isolates = append(snap.Isolates, u)
		}
		if deg >= 2 {
			nbrs := make([]string, 0, deg)
			for v := range undirAdj[u] {
				nbrs = append(nbrs, v)
			}
			links := 0
			for i := 0; i < len(nbrs); i++ {
				for j := i + 1; j < len(nbrs); j++ {
					if undirAdj[nbrs[i]][nbrs[j]] {
						links++
					}
				}
			}
			cc := float64(2*links) / float64(deg*(deg-1))
			snap.ClusteringCoefficient[u] = cc
			sumCluster += cc
		}
	}
	snap.AvgClustering = sumCluster / float64(n)

	// Brandes unweighted betweenness centrality
	for _, s := range agentIDs {
		var stack []string
		pred := make(map[string][]string, n)
		sigma := make(map[string]float64, n)
		dist := make(map[string]int, n)
		for _, w := range agentIDs {
			dist[w] = -1
		}
		sigma[s] = 1
		dist[s] = 0
		queue := []string{s}
		for len(queue) > 0 {
			v := queue[0]
			queue = queue[1:]
			stack = append(stack, v)
			nbrs := make([]string, 0, len(undirAdj[v]))
			for w := range undirAdj[v] {
				nbrs = append(nbrs, w)
			}
			sort.Strings(nbrs)
			for _, w := range nbrs {
				if dist[w] < 0 {
					queue = append(queue, w)
					dist[w] = dist[v] + 1
				}
				if dist[w] == dist[v]+1 {
					sigma[w] += sigma[v]
					pred[w] = append(pred[w], v)
				}
			}
		}
		delta := make(map[string]float64, n)
		for len(stack) > 0 {
			w := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			for _, v := range pred[w] {
				if sigma[w] > 0 {
					delta[v] += (sigma[v] / sigma[w]) * (1.0 + delta[w])
				}
			}
			if w != s {
				snap.BetweennessCentrality[w] += delta[w]
			}
		}
	}
	if n > 2 {
		norm := float64((n - 1) * (n - 2))
		for _, u := range agentIDs {
			snap.BetweennessCentrality[u] /= norm
			if snap.BetweennessCentrality[u] >= 0.15 {
				snap.Connectors = append(snap.Connectors, u)
			}
		}
	}

	// Emergent Circles (implicit strong-tie connected components; >= 3 members)
	strongAdj := make(map[string]map[string]bool, n)
	for _, id := range agentIDs {
		strongAdj[id] = make(map[string]bool)
	}
	for _, r := range rels {
		if r.FirstMetAt > 0 && !r.Terminated && r.Familiarity >= 20 && r.Affection >= 15 {
			strongAdj[r.SourceID][r.TargetID] = true
			strongAdj[r.TargetID][r.SourceID] = true
		}
	}
	visited := make(map[string]bool, n)
	cSeq := 0
	for _, id := range agentIDs {
		if visited[id] {
			continue
		}
		comp := []string{}
		q := []string{id}
		visited[id] = true
		for len(q) > 0 {
			cur := q[0]
			q = q[1:]
			comp = append(comp, cur)
			for nxt := range strongAdj[cur] {
				if !visited[nxt] {
					visited[nxt] = true
					q = append(q, nxt)
				}
			}
		}
		if len(comp) >= 3 {
			cSeq++
			sort.Strings(comp)
			snap.EmergentCircles = append(snap.EmergentCircles, EmergentCircle{
				CircleID:  fmt.Sprintf("ec_%03d", cSeq),
				MemberIDs: comp,
				Cohesion:  0.65,
			})
		}
	}
	return snap
}
