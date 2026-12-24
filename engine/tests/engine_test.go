package tests

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/behavior"
	"between-mountains/engine/internal/clock"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/emotion"
	"between-mountains/engine/internal/needs"
	"between-mountains/engine/internal/pathfinding"
	"between-mountains/engine/internal/personality"
	"between-mountains/engine/internal/storage"
	"between-mountains/engine/internal/transport"
	"between-mountains/engine/internal/world"
)

func loadTestBundle(t *testing.T) *config.Bundle {
	t.Helper()
	root := filepath.Join("..", "..")
	b, err := config.LoadAll(root)
	if err != nil {
		t.Fatalf("LoadAll failed: %v", err)
	}
	return b
}

func TestWorldClockAndScale(t *testing.T) {
	c, err := clock.NewWorldClock("06:00", 1, 60, 10, false)
	if err != nil {
		t.Fatal(err)
	}
	if c.FormattedTime() != "06:00" || c.Day() != 1 {
		t.Fatalf("unexpected initial clock: day=%d time=%s", c.Day(), c.FormattedTime())
	}

	// Pause stops advancement
	c.SetPaused(true)
	dt, _ := c.Advance(1.0)
	if dt != 0 || c.FormattedTime() != "06:00" {
		t.Fatalf("paused clock advanced: dt=%v", dt)
	}

	// Resume and change scale without time jump
	c.SetPaused(false)
	prev := c.WorldSeconds
	c.SetTimeScale(120)
	if c.WorldSeconds != prev {
		t.Fatalf("time jumped on SetTimeScale: %d -> %d", prev, c.WorldSeconds)
	}

	// Advance 18 hours + 1 second -> cross day
	_, dayChanged := c.AdvanceSim(18*3600 + 5)
	if !dayChanged || c.Day() != 2 || c.Hour() != 0 {
		t.Fatalf("expected day 2 hour 0, got day=%d hour=%d", c.Day(), c.Hour())
	}
}

func TestNeedsAndEmotion(t *testing.T) {
	b := loadTestBundle(t)
	n := needs.DefaultState()
	p := personality.Traits{Extraversion: 0.7, Independence: 0.4, Neuroticism: 0.3}
	initialHunger := n.Hunger
	initialEnergy := n.Energy

	// Decay over 4 hours awake
	n.UpdatePassive(4*3600, b.Behaviors, p, false, false, 0, false, false)
	if n.Hunger >= initialHunger || n.Energy >= initialEnergy {
		t.Fatalf("expected hunger & energy decay, got hunger=%v energy=%v", n.Hunger, n.Energy)
	}

	// Eat restores hunger
	e := emotion.BaselineFromPersonality(p)
	beforeEat := n.Hunger
	behavior.ApplyCompletionEffects(behavior.ActionEat, &n, &e, p)
	if n.Hunger <= beforeEat {
		t.Fatalf("eat did not restore hunger: %v -> %v", beforeEat, n.Hunger)
	}

	// Sleep restores energy
	beforeSleep := n.Energy
	n.UpdatePassive(3*3600, b.Behaviors, p, true, false, 0, false, true)
	if n.Energy <= beforeSleep {
		t.Fatalf("sleep did not restore energy: %v -> %v", beforeSleep, n.Energy)
	}
}

func TestPersonalityAffectsBehavior(t *testing.T) {
	b := loadTestBundle(t)
	m, err := world.NewMap(b.Map)
	if err != nil {
		t.Fatal(err)
	}
	baseNeeds := needs.DefaultState()
	baseNeeds.Social = 0.25
	baseNeeds.Solitude = 0.25

	extrovert := personality.Traits{Extraversion: 0.95, Independence: 0.10, Curiosity: 0.5}
	introvert := personality.Traits{Extraversion: 0.10, Independence: 0.95, Curiosity: 0.5}

	scoreFor := func(p personality.Traits, typ behavior.ActionType) float64 {
		cands := behavior.EvaluateCandidates(behavior.EvalContext{
			AgentID:      "test",
			HomeID:       "house_01",
			WorkplaceID:  "tea_house",
			Schedule:     config.CharacterSchedule{WakeHour: 6, SleepHour: 22, WorkStart: 8, WorkEnd: 17},
			Personality:  p,
			Needs:        baseNeeds,
			Emotions:     emotion.BaselineFromPersonality(p),
			Pos:          config.Point{X: 30, Y: 28},
			Hour:         19,
			Weather:      world.WeatherClear,
			WorldTime:    19 * 3600,
			Map:          m,
			BehaviorsCfg: b.Behaviors,
		})
		for _, c := range cands {
			if c.Type == typ {
				return c.Score
			}
		}
		return -999
	}

	if scoreFor(extrovert, behavior.ActionVisitTeaHouse) <= scoreFor(introvert, behavior.ActionVisitTeaHouse) {
		t.Fatalf("expected extrovert to score VisitTeaHouse higher than introvert")
	}
	if scoreFor(introvert, behavior.ActionRelaxByRiver) <= scoreFor(extrovert, behavior.ActionRelaxByRiver) {
		t.Fatalf("expected introvert to score RelaxByRiver higher than extrovert")
	}
}

func TestMapAndPathfinding(t *testing.T) {
	b := loadTestBundle(t)
	m, err := world.NewMap(b.Map)
	if err != nil {
		t.Fatalf("map connectivity failed: %v", err)
	}
	pf := pathfinding.NewPathfinder(m)

	// Normal path from house_01 to tea_house
	h1, _ := m.GetTarget("house_01")
	tea, _ := m.GetTarget("tea_house")
	path, ok := pf.FindPath(h1.Entrance, tea.Entrance, nil)
	if !ok || len(path) < 2 {
		t.Fatalf("failed to find path from house_01 to tea_house")
	}
	for _, pt := range path {
		if !m.IsWalkable(pt.X, pt.Y) {
			t.Fatalf("path stepped on unwalkable tile %+v", pt)
		}
	}

	// River & bridge traversal: house_01 (north) -> house_08 (south of river)
	h8, _ := m.GetTarget("house_08")
	crossPath, ok := pf.FindPath(h1.Entrance, h8.Entrance, nil)
	if !ok || len(crossPath) < 5 {
		t.Fatalf("failed to cross bridge from house_01 to house_08")
	}
	crossedBridge := false
	for _, pt := range crossPath {
		if m.TileType(pt.X, pt.Y) == "water" {
			t.Fatalf("path walked on water at %+v", pt)
		}
		if m.TileType(pt.X, pt.Y) == "bridge" {
			crossedBridge = true
		}
	}
	if !crossedBridge {
		t.Fatalf("expected path across stream to use wooden bridge")
	}

	// Building footprint collision & unreachable goal
	housePos := b.Map.Buildings[0].Position
	if _, ok := pf.FindPath(h1.Entrance, housePos, nil); ok {
		t.Fatalf("expected pathfinding into building footprint to fail")
	}
}

func TestDeterministicReproducibilityAndOneDaySim(t *testing.T) {
	b1 := loadTestBundle(t)
	b2 := loadTestBundle(t)

	e1, err := app.NewEngine(b1, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	e2, err := app.NewEngine(b2, nil, true)
	if err != nil {
		t.Fatal(err)
	}

	rep1 := e1.RunHeadlessDays(1)
	rep2 := e2.RunHeadlessDays(1)

	if rep1.TotalEvents != rep2.TotalEvents {
		t.Fatalf("non-deterministic event count: %d vs %d", rep1.TotalEvents, rep2.TotalEvents)
	}
	if rep1.OutOfBounds != 0 || rep1.OnWaterOrWall != 0 || rep1.ValueOutOfRange != 0 || rep1.PathFailures != 0 {
		t.Fatalf("simulation integrity failure: %+v", rep1)
	}
	if rep1.TotalEvents < 100 {
		t.Fatalf("expected rich 24h events, got %d", rep1.TotalEvents)
	}
}

func TestSQLiteSaveRestoreAndMidPathRecovery(t *testing.T) {
	b := loadTestBundle(t)
	dbPath := filepath.Join(t.TempDir(), "test.db")
	store, err := storage.OpenSQLite(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	eng, err := app.NewEngine(b, store, true)
	if err != nil {
		t.Fatal(err)
	}

	// Advance 3 hours so agents are mid-action / mid-movement
	for i := 0; i < 1080; i++ {
		eng.StepSim(10)
	}
	if err := eng.SaveSnapshot(); err != nil {
		t.Fatal(err)
	}
	before := eng.SnapshotView()

	// Restore into fresh Engine from same SQLite
	eng2, err := app.NewEngine(b, store, false)
	if err != nil {
		t.Fatal(err)
	}
	after := eng2.SnapshotView()

	if before.WorldSeconds != after.WorldSeconds || len(before.Agents) != len(after.Agents) {
		t.Fatalf("snapshot restore mismatch: before=(%d,%d) after=(%d,%d)",
			before.WorldSeconds, len(before.Agents), after.WorldSeconds, len(after.Agents))
	}
	for i := range before.Agents {
		if before.Agents[i].X != after.Agents[i].X || before.Agents[i].Y != after.Agents[i].Y {
			t.Fatalf("agent %s position mismatch after restore", before.Agents[i].ID)
		}
	}
}

func TestWebSocketConnectReconnectAndHTTP(t *testing.T) {
	b := loadTestBundle(t)
	eng, err := app.NewEngine(b, nil, true)
	if err != nil {
		t.Fatal(err)
	}
	srv := transport.NewServer(eng)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// HTTP /health & /metrics
	resp, err := http.Get(ts.URL + "/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("GET /health failed: %v", err)
	}
	_ = resp.Body.Close()

	// WebSocket connect & receive WORLD_SNAPSHOT
	wsURL := "ws" + strings.TrimPrefix(ts.URL, "http") + "/ws"
	conn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("ws dial failed: %v", err)
	}
	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, msgBytes, err := conn.ReadMessage()
	if err != nil {
		t.Fatalf("ws read initial snapshot failed: %v", err)
	}
	var env app.OutboundMsg
	if err := json.Unmarshal(msgBytes, &env); err != nil || env.Type != "WORLD_SNAPSHOT" {
		t.Fatalf("expected WORLD_SNAPSHOT, got %s (%v)", string(msgBytes), err)
	}
	_ = conn.Close()

	// Reconnect & verify full snapshot again
	conn2, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("ws reconnect failed: %v", err)
	}
	defer conn2.Close()
	_ = conn2.SetReadDeadline(time.Now().Add(2 * time.Second))
	_, msgBytes2, err := conn2.ReadMessage()
	if err != nil {
		t.Fatalf("ws reconnect read failed: %v", err)
	}
	var env2 app.OutboundMsg
	if err := json.Unmarshal(msgBytes2, &env2); err != nil || env2.Type != "WORLD_SNAPSHOT" {
		t.Fatalf("expected WORLD_SNAPSHOT on reconnect, got %s", string(msgBytes2))
	}
}
