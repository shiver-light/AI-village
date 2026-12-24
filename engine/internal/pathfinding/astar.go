package pathfinding

import (
	"container/heap"
	"math"
	"sync"

	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/world"
)

type cacheKey struct {
	sx, sy, gx, gy int
}

type node struct {
	x, y int
	g, f float64
	idx  int
}

type minHeap []*node

func (h minHeap) Len() int           { return len(h) }
func (h minHeap) Less(i, j int) bool { return h[i].f < h[j].f }
func (h minHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i]; h[i].idx = i; h[j].idx = j }
func (h *minHeap) Push(x any)        { n := x.(*node); n.idx = len(*h); *h = append(*h, n) }
func (h *minHeap) Pop() any {
	old := *h
	n := len(old)
	item := old[n-1]
	item.idx = -1
	*h = old[:n-1]
	return item
}

type Pathfinder struct {
	m     *world.Map
	mu    sync.RWMutex
	cache map[cacheKey][]config.Point
	reqs  int64
}

func NewPathfinder(m *world.Map) *Pathfinder {
	return &Pathfinder{
		m:     m,
		cache: make(map[cacheKey][]config.Point, 256),
	}
}

func (p *Pathfinder) RequestCount() int64 {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.reqs
}

func (p *Pathfinder) ClearCache() {
	p.mu.Lock()
	p.cache = make(map[cacheKey][]config.Point, 256)
	p.mu.Unlock()
}

// FindPath computes an 8-directional A* path from start to goal.
// Dynamic occupied tiles are soft-avoided unless they are the goal itself.
func (p *Pathfinder) FindPath(start, goal config.Point, occupied map[config.Point]bool) ([]config.Point, bool) {
	p.mu.Lock()
	p.reqs++
	p.mu.Unlock()

	if !p.m.IsWalkable(start.X, start.Y) {
		if alt, ok := p.NearestWalkable(start); ok {
			start = alt
		} else {
			return nil, false
		}
	}
	if !p.m.IsWalkable(goal.X, goal.Y) {
		return nil, false
	}
	if start == goal {
		return []config.Point{start}, true
	}

	useCache := len(occupied) == 0
	if useCache {
		p.mu.RLock()
		if cached, ok := p.cache[cacheKey{start.X, start.Y, goal.X, goal.Y}]; ok {
			cp := make([]config.Point, len(cached))
			copy(cp, cached)
			p.mu.RUnlock()
			return cp, true
		}
		p.mu.RUnlock()
	}

	w, h := p.m.Width, p.m.Height
	gScore := make([]float64, w*h)
	for i := range gScore {
		gScore[i] = math.Inf(1)
	}
	cameFrom := make([]int, w*h)
	for i := range cameFrom {
		cameFrom[i] = -1
	}
	closed := make([]bool, w*h)

	startIdx := start.Y*w + start.X
	goalIdx := goal.Y*w + goal.X
	gScore[startIdx] = 0

	pq := &minHeap{}
	heap.Init(pq)
	heap.Push(pq, &node{
		x: start.X,
		y: start.Y,
		g: 0,
		f: heuristic(start.X, start.Y, goal.X, goal.Y),
	})

	dirs := [8][2]int{
		{1, 0}, {-1, 0}, {0, 1}, {0, -1},
		{1, 1}, {1, -1}, {-1, 1}, {-1, -1},
	}

	for pq.Len() > 0 {
		cur := heap.Pop(pq).(*node)
		curIdx := cur.y*w + cur.x
		if curIdx == goalIdx {
			path := reconstruct(cameFrom, w, startIdx, goalIdx)
			if useCache {
				p.mu.Lock()
				if len(p.cache) > 1024 {
					p.cache = make(map[cacheKey][]config.Point, 256)
				}
				cp := make([]config.Point, len(path))
				copy(cp, path)
				p.cache[cacheKey{start.X, start.Y, goal.X, goal.Y}] = cp
				p.mu.Unlock()
			}
			return path, true
		}
		if closed[curIdx] {
			continue
		}
		closed[curIdx] = true

		for _, d := range dirs {
			nx, ny := cur.x+d[0], cur.y+d[1]
			if !p.m.IsWalkable(nx, ny) {
				continue
			}
			// Prevent diagonal corner cutting through adjacent blocked tiles
			if d[0] != 0 && d[1] != 0 {
				if !p.m.IsWalkable(cur.x+d[0], cur.y) || !p.m.IsWalkable(cur.x, cur.y+d[1]) {
					continue
				}
			}

			nIdx := ny*w + nx
			if closed[nIdx] {
				continue
			}

			stepLen := 1.0
			if d[0] != 0 && d[1] != 0 {
				stepLen = math.Sqrt2
			}
			tileWeight := p.m.TileCost(nx, ny)
			if occupied != nil && occupied[config.Point{X: nx, Y: ny}] && nIdx != goalIdx {
				tileWeight += 3.0 // Soft dynamic avoidance
			}

			tentativeG := gScore[curIdx] + stepLen*tileWeight
			if tentativeG < gScore[nIdx] {
				cameFrom[nIdx] = curIdx
				gScore[nIdx] = tentativeG
				heap.Push(pq, &node{
					x: nx,
					y: ny,
					g: tentativeG,
					f: tentativeG + heuristic(nx, ny, goal.X, goal.Y)*0.72,
				})
			}
		}
	}

	return nil, false
}

func (p *Pathfinder) NearestWalkable(pt config.Point) (config.Point, bool) {
	if p.m.IsWalkable(pt.X, pt.Y) {
		return pt, true
	}
	for r := 1; r <= 6; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				nx, ny := pt.X+dx, pt.Y+dy
				if p.m.IsWalkable(nx, ny) {
					return config.Point{X: nx, Y: ny}, true
				}
			}
		}
	}
	return config.Point{}, false
}

func heuristic(x1, y1, x2, y2 int) float64 {
	dx := math.Abs(float64(x1 - x2))
	dy := math.Abs(float64(y1 - y2))
	if dx > dy {
		return (dx - dy) + math.Sqrt2*dy
	}
	return (dy - dx) + math.Sqrt2*dx
}

func reconstruct(cameFrom []int, w, startIdx, goalIdx int) []config.Point {
	var rev []config.Point
	cur := goalIdx
	for cur != -1 {
		rev = append(rev, config.Point{X: cur % w, Y: cur / w})
		if cur == startIdx {
			break
		}
		cur = cameFrom[cur]
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev
}
