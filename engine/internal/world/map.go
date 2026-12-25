package world

import (
	"fmt"
	"math"

	"between-mountains/engine/internal/config"
)

type Weather string

const (
	WeatherClear    Weather = "clear"
	WeatherCloudy   Weather = "cloudy"
	WeatherRain     Weather = "rain"
	WeatherFog      Weather = "fog"
)

type LocationTarget struct {
	ID                string
	Name              string
	Kind              string // "building" | "landmark" | "bench"
	Position          config.Point
	Entrance          config.Point
	InteractionPoints []config.Point
	Capacity          int
}

type Map struct {
	Version     int
	Name        string
	Width       int
	Height      int
	Tiles       [][]string
	Buildings   map[string]config.BuildingConfig
	Landmarks   map[string]config.LandmarkConfig
	Benches     map[string]config.BenchConfig
	Decorations []config.DecorationConfig

	walkable [][]bool
	costGrid [][]float64
}

func NewMap(cfg config.MapConfig) (*Map, error) {
	if cfg.Width <= 0 || cfg.Height <= 0 || len(cfg.Tiles) != cfg.Height {
		return nil, fmt.Errorf("invalid map dimensions %dx%d", cfg.Width, cfg.Height)
	}
	m := &Map{
		Version:     cfg.Version,
		Name:        cfg.Name,
		Width:       cfg.Width,
		Height:      cfg.Height,
		Tiles:       cfg.Tiles,
		Buildings:   make(map[string]config.BuildingConfig, len(cfg.Buildings)),
		Landmarks:   make(map[string]config.LandmarkConfig, len(cfg.Landmarks)),
		Benches:     make(map[string]config.BenchConfig, len(cfg.Benches)),
		Decorations: cfg.Decorations,
		walkable:    make([][]bool, cfg.Height),
		costGrid:    make([][]float64, cfg.Height),
	}

	for y := 0; y < cfg.Height; y++ {
		if len(cfg.Tiles[y]) != cfg.Width {
			return nil, fmt.Errorf("row %d width mismatch", y)
		}
		m.walkable[y] = make([]bool, cfg.Width)
		m.costGrid[y] = make([]float64, cfg.Width)
		for x := 0; x < cfg.Width; x++ {
			t := cfg.Tiles[y][x]
			switch t {
			case "water":
				m.walkable[y][x] = false
				m.costGrid[y][x] = math.Inf(1)
			case "road", "plaza", "bridge":
				m.walkable[y][x] = true
				m.costGrid[y][x] = 0.72
			case "forest_floor", "farmland":
				m.walkable[y][x] = true
				m.costGrid[y][x] = 1.15
			default: // grass, dirt
				m.walkable[y][x] = true
				m.costGrid[y][x] = 1.0
			}
		}
	}

	for _, b := range cfg.Buildings {
		m.Buildings[b.ID] = b
		for dy := 0; dy < b.Footprint.H; dy++ {
			for dx := 0; dx < b.Footprint.W; dx++ {
				bx, by := b.Position.X+dx, b.Position.Y+dy
				if m.InBounds(bx, by) {
					m.walkable[by][bx] = false
					m.costGrid[by][bx] = math.Inf(1)
				}
			}
		}
	}

	for _, d := range cfg.Decorations {
		if m.InBounds(d.X, d.Y) {
			m.walkable[d.Y][d.X] = false
			m.costGrid[d.Y][d.X] = math.Inf(1)
		}
	}

	for _, lm := range cfg.Landmarks {
		m.Landmarks[lm.ID] = lm
	}
	for _, bn := range cfg.Benches {
		m.Benches[bn.ID] = bn
	}

	if err := m.VerifyConnectivity(); err != nil {
		return nil, err
	}
	return m, nil
}

func (m *Map) InBounds(x, y int) bool {
	return x >= 0 && x < m.Width && y >= 0 && y < m.Height
}

func (m *Map) IsWalkable(x, y int) bool {
	if !m.InBounds(x, y) {
		return false
	}
	return m.walkable[y][x]
}

func (m *Map) TileCost(x, y int) float64 {
	if !m.InBounds(x, y) {
		return math.Inf(1)
	}
	return m.costGrid[y][x]
}

func (m *Map) TileType(x, y int) string {
	if !m.InBounds(x, y) {
		return ""
	}
	return m.Tiles[y][x]
}

func (m *Map) RenameBuilding(id, name string) {
	if b, ok := m.Buildings[id]; ok {
		b.Name = name
		m.Buildings[id] = b
	}
}

func (m *Map) GetTarget(id string) (LocationTarget, bool) {
	if b, ok := m.Buildings[id]; ok {
		return LocationTarget{
			ID:                b.ID,
			Name:              b.Name,
			Kind:              "building",
			Position:          b.Position,
			Entrance:          b.Entrance,
			InteractionPoints: b.InteractionPoints,
			Capacity:          b.Capacity,
		}, true
	}
	if lm, ok := m.Landmarks[id]; ok {
		ent := lm.Position
		if len(lm.InteractionPoints) > 0 {
			ent = lm.InteractionPoints[0]
		}
		return LocationTarget{
			ID:                lm.ID,
			Name:              lm.Name,
			Kind:              "landmark",
			Position:          lm.Position,
			Entrance:          ent,
			InteractionPoints: lm.InteractionPoints,
			Capacity:          12,
		}, true
	}
	if bn, ok := m.Benches[id]; ok {
		return LocationTarget{
			ID:                bn.ID,
			Name:              bn.Name,
			Kind:              "bench",
			Position:          bn.Position,
			Entrance:          bn.Position,
			InteractionPoints: []config.Point{bn.Position},
			Capacity:          2,
		}, true
	}
	return LocationTarget{}, false
}

// VerifyConnectivity runs BFS from the first house entrance and ensures all buildings
// and landmarks are mutually reachable.
func (m *Map) VerifyConnectivity() error {
	var start *config.Point
	for _, b := range m.Buildings {
		if !m.IsWalkable(b.Entrance.X, b.Entrance.Y) {
			return fmt.Errorf("building %s entrance (%d,%d) is not walkable", b.ID, b.Entrance.X, b.Entrance.Y)
		}
		if start == nil {
			p := b.Entrance
			start = &p
		}
	}
	if start == nil {
		return fmt.Errorf("no buildings found in map")
	}

	visited := make([][]bool, m.Height)
	for y := range visited {
		visited[y] = make([]bool, m.Width)
	}
	queue := []config.Point{*start}
	visited[start.Y][start.X] = true

	dirs := [4]config.Point{{X: 1, Y: 0}, {X: -1, Y: 0}, {X: 0, Y: 1}, {X: 0, Y: -1}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, d := range dirs {
			nx, ny := cur.X+d.X, cur.Y+d.Y
			if m.IsWalkable(nx, ny) && !visited[ny][nx] {
				visited[ny][nx] = true
				queue = append(queue, config.Point{X: nx, Y: ny})
			}
		}
	}

	for _, b := range m.Buildings {
		if !visited[b.Entrance.Y][b.Entrance.X] {
			return fmt.Errorf("building %s entrance (%d,%d) is unreachable", b.ID, b.Entrance.X, b.Entrance.Y)
		}
	}
	for _, lm := range m.Landmarks {
		reachable := false
		for _, p := range lm.InteractionPoints {
			if m.InBounds(p.X, p.Y) && visited[p.Y][p.X] {
				reachable = true
				break
			}
		}
		if !reachable {
			return fmt.Errorf("landmark %s has no reachable interaction point", lm.ID)
		}
	}
	return nil
}
