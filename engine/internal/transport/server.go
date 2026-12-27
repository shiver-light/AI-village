package transport

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/event"
	"between-mountains/engine/internal/interaction"
	"between-mountains/engine/internal/motivation"
	"between-mountains/engine/internal/psychology"
	"between-mountains/engine/internal/psychsexualadapter"
	"between-mountains/engine/internal/relcognition"
)

type Server struct {
	engine   *app.Engine
	upgrader websocket.Upgrader

	mu      sync.Mutex
	clients map[*wsClient]struct{}
}

type wsClient struct {
	conn *websocket.Conn
	send chan []byte
}

func NewServer(eng *app.Engine) *Server {
	s := &Server{
		engine: eng,
		upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool { return true },
		},
		clients: make(map[*wsClient]struct{}),
	}
	eng.SetBroadcaster(s.Broadcast)
	return s
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/world", s.handleWorld)
	mux.HandleFunc("/agents", s.handleAgents)
	mux.HandleFunc("/agents/", s.handleAgentByID)
	mux.HandleFunc("/events", s.handleEvents)
	mux.HandleFunc("/metrics", s.handleMetrics)

	mux.HandleFunc("/control/pause", s.handlePause)
	mux.HandleFunc("/control/resume", s.handleResume)
	mux.HandleFunc("/control/speed", s.handleSpeed)
	mux.HandleFunc("/control/step", s.handleStep)
	mux.HandleFunc("/control/snapshot", s.handleSnapshot)

	// Phase 3 Social HTTP APIs
	mux.HandleFunc("/relationships", s.handleRelationships)
	mux.HandleFunc("/relationships/", s.handleRelationshipDetail)
	mux.HandleFunc("/interactions", s.handleInteractions)
	mux.HandleFunc("/interactions/", s.handleInteractionByID)
	mux.HandleFunc("/commitments", s.handleCommitments)
	mux.HandleFunc("/social/statistics", s.handleSocialStatistics)
	mux.HandleFunc("/social/graph", s.handleSocialGraph)
	mux.HandleFunc("/social/events", s.handleSocialEvents)

	// Phase 3.5A Psychology HTTP APIs
	mux.HandleFunc("/psychology/traces/", s.handlePsychTrace)
	mux.HandleFunc("/psychology/statistics", s.handlePsychStats)

	// Phase 3.5B-2 Attraction HTTP APIs
	// Phase 3.7A-1 Psychosexual & Phase 3.8 Motivation Registry HTTP APIs
	mux.HandleFunc("/motivation/registry", s.handleMotivationRegistry)
	mux.HandleFunc("/private-spaces", s.handlePrivateSpaces)
	mux.HandleFunc("/attractions/", s.handleAttractionPair)

	// Phase 3.5C-1 Relationship Cognition HTTP APIs
	mux.HandleFunc("/relationship-pairs/", s.handleRelationshipPairCognition)

	// Phase 3.5C-2 Courtship HTTP APIs
	mux.HandleFunc("/courtship/statistics", s.handleCourtshipStats)

	// Phase 3.5C-3A Intimacy Psychology HTTP APIs
	mux.HandleFunc("/intimacy/pairs/", s.handleIntimacyPair)

	// Phase 3.5C-3B Autonomy & Consent HTTP APIs
	mux.HandleFunc("/consent/statistics", s.handleConsentStats)

	// Phase 3.5C-3C Intimate Relationship Forms HTTP APIs
	mux.HandleFunc("/relforms/pairs/", s.handleRelFormsPair)
	mux.HandleFunc("/relforms/statistics", s.handleRelFormsStats)

	// Phase 3.5C-3D Multi-Partner Network & Structure HTTP APIs
	mux.HandleFunc("/relstructures/statistics", s.handleRelStructuresStats)

	// Phase 3.5C-3E Post-Intimacy Psychology HTTP APIs
	mux.HandleFunc("/post-intimacy/statistics", s.handlePostIntimacyStats)

	// Phase 3.5C-3F Social Information, Secrets & Reputation HTTP APIs
	mux.HandleFunc("/social-info/statistics", s.handleSocialInfoStats)

	// Phase 3.5C-4A Long-Term Relationship Maintenance HTTP APIs
	mux.HandleFunc("/long-term/statistics", s.handleLongTermStats)

	// Phase 3.5C-4B Relationship Conflict & Repair HTTP APIs
	mux.HandleFunc("/conflicts/statistics", s.handleConflictStats)

	// Phase 3.5Z Mind Inspector HTTP APIs
	mux.HandleFunc("/mind/group-overview", s.handleMindGroupOverview)

	// Phase 3.6A Life Goals & Artifacts HTTP APIs
	mux.HandleFunc("/goals/statistics", s.handleGoalsStats)

	// Phase 3.6B-3 Planning & Schedule HTTP APIs
	mux.HandleFunc("/planning/statistics", s.handlePlanningStats)

	// Phase 3.6B-4 Social Network & Group Dynamics HTTP APIs
	mux.HandleFunc("/network/groups", s.handleNetworkGroups)

	mux.HandleFunc("/ws", s.handleWS)
	return mux
}

func (s *Server) Broadcast(msg app.OutboundMsg) {
	raw, err := json.Marshal(msg)
	if err != nil {
		return
	}
	s.mu.Lock()
	for c := range s.clients {
		select {
		case c.send <- raw:
		default:
			// Drop slow client message rather than blocking world loop
		}
	}
	s.mu.Unlock()
}

func (s *Server) BroadcastTimeAndAgents() {
	view := s.engine.SnapshotView()
	seq := s.engine.Bus.Sequence()
	s.Broadcast(app.OutboundMsg{
		Version:   1,
		Type:      "WORLD_TIME_SYNC",
		Sequence:  seq,
		WorldID:   view.WorldID,
		WorldTime: view.WorldSeconds,
		Payload: map[string]any{
			"day":        view.Day,
			"date":       view.Date,
			"time":       view.Time,
			"season":     view.Season,
			"phase":      view.Phase,
			"weather":    view.Weather,
			"time_scale": view.TimeScale,
			"paused":     view.Paused,
		},
	})
	s.Broadcast(app.OutboundMsg{
		Version:   1,
		Type:      "AGENT_STATE",
		Sequence:  seq,
		WorldID:   view.WorldID,
		WorldTime: view.WorldSeconds,
		Payload:   view.Agents,
	})
}

func (s *Server) handleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	client := &wsClient{
		conn: conn,
		send: make(chan []byte, 128),
	}
	s.mu.Lock()
	s.clients[client] = struct{}{}
	s.mu.Unlock()

	// Send initial full WORLD_SNAPSHOT immediately
	snap := s.engine.SnapshotView()
	initMsg := app.OutboundMsg{
		Version:   1,
		Type:      "WORLD_SNAPSHOT",
		Sequence:  s.engine.Bus.Sequence(),
		WorldID:   snap.WorldID,
		WorldTime: snap.WorldSeconds,
		Payload:   snap,
	}
	if raw, err := json.Marshal(initMsg); err == nil {
		client.send <- raw
	}

	var closeOnce sync.Once
	closeClient := func() {
		closeOnce.Do(func() {
			s.mu.Lock()
			delete(s.clients, client)
			close(client.send)
			s.mu.Unlock()
			_ = conn.Close()
		})
	}

	// Writer goroutine
	go func() {
		defer closeClient()
		for data := range client.send {
			_ = conn.SetWriteDeadline(time.Now().Add(5 * time.Second))
			if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}
		}
	}()

	// Reader loop
	defer closeClient()
	for {
		_, msgBytes, err := conn.ReadMessage()
		if err != nil {
			return
		}
		var req struct {
			Type     string `json:"type"`
			Sequence int64  `json:"sequence"`
		}
		if err := json.Unmarshal(msgBytes, &req); err != nil {
			continue
		}
		switch req.Type {
		case "PING":
			view := s.engine.SnapshotView()
			pong, _ := json.Marshal(app.OutboundMsg{
				Version:   1,
				Type:      "PONG",
				Sequence:  s.engine.Bus.Sequence(),
				WorldID:   view.WorldID,
				WorldTime: view.WorldSeconds,
				Payload:   map[string]any{"ts": time.Now().UnixMilli()},
			})
			select {
			case client.send <- pong:
			default:
			}
		case "REQUEST_SNAPSHOT":
			view := s.engine.SnapshotView()
			msg, _ := json.Marshal(app.OutboundMsg{
				Version:   1,
				Type:      "WORLD_SNAPSHOT",
				Sequence:  s.engine.Bus.Sequence(),
				WorldID:   view.WorldID,
				WorldTime: view.WorldSeconds,
				Payload:   view,
			})
			select {
			case client.send <- msg:
			default:
			}
		}
	}
}

func writeJSON(w http.ResponseWriter, code int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(data)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	view := s.engine.SnapshotView()
	meta := s.engine.RunMeta
	writeJSON(w, http.StatusOK, map[string]any{
		"status":            "ok",
		"world_id":          view.WorldID,
		"day":               view.Day,
		"time":              view.Time,
		"population":        view.Population,
		"last_sequence":     s.engine.Bus.Sequence(),
		"run_id":            meta.RunID,
		"git_commit":        meta.GitCommit,
		"characters_config": meta.CharactersConfig,
		"psychsexual_mode":  meta.PsychSexualMode,
		"seed":              meta.Seed,
		"snapshot_source":   meta.SnapshotSource,
		"log_dir":           meta.LogDir,
		"run_meta":          meta,
	})
}

func (s *Server) handleWorld(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	writeJSON(w, http.StatusOK, s.engine.SnapshotView())
}

func (s *Server) handleAgents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	writeJSON(w, http.StatusOK, s.engine.SnapshotView().Agents)
}

func (s *Server) handleAgentByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/agents/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid agent id"})
		return
	}
	id := parts[0]
	ag, ok := s.engine.GetAgent(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "agent not found"})
		return
	}
	if len(parts) == 1 {
		writeJSON(w, http.StatusOK, ag)
		return
	}
	switch parts[1] {
	case "relationships":
		writeJSON(w, http.StatusOK, s.engine.RelMgr.ForAgent(id))
	case "social-memories":
		writeJSON(w, http.StatusOK, s.engine.MemStore.ForAgent(id, 50))
	case "perception":
		writeJSON(w, http.StatusOK, s.engine.Perceptions[id])
	case "social-decisions":
		writeJSON(w, http.StatusOK, map[string]any{
			"agent_id":       id,
			"social_goal":    ag.SocialGoal,
			"social_fatigue": ag.SocialFatigue,
			"interaction_id": ag.InteractionID,
		})
	case "psychology":
		pst, ok := s.engine.Psych.GetState(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "psychology state not found"})
			return
		}
		writeJSON(w, http.StatusOK, pst)
	case "psychsexual":
		out := map[string]any{
			"id":      id,
			"enabled": s.engine.EnablePsychsexual,
		}
		if s.engine.VillagePsych != nil {
			if sum, ok := s.engine.VillagePsych.GetAgentSummary(id); ok {
				for k, v := range sum {
					out[k] = v
				}
			}
		}
		if s.engine.PsychSexual != nil {
			if rtSnap, ok := s.engine.PsychSexual.GetAgentSnapshot(id); ok {
				out["runtime"] = rtSnap
			}
		}
		writeJSON(w, http.StatusOK, out)
	case "observer":
		s.handleAgentObserver(w, id)
	case "self-concept":
		pst, ok := s.engine.Psych.GetState(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		writeJSON(w, http.StatusOK, pst.SelfConcept)
	case "self-discrepancies":
		pst, ok := s.engine.Psych.GetState(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		writeJSON(w, http.StatusOK, pst.LastDiscrepancy)
	case "reflected-self":
		pst, ok := s.engine.Psych.GetState(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		writeJSON(w, http.StatusOK, pst.SelfConcept.Reflected)
	case "emotions":
		pst, ok := s.engine.Psych.GetState(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		writeJSON(w, http.StatusOK, psychology.ActiveEmotionsSorted(pst.Episodes))
	case "mood":
		pst, ok := s.engine.Psych.GetState(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		writeJSON(w, http.StatusOK, pst.Mood)
	case "conflicts":
		pst, ok := s.engine.Psych.GetState(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		writeJSON(w, http.StatusOK, pst.Conflicts)
	case "action-tendencies":
		pst, ok := s.engine.Psych.GetState(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		writeJSON(w, http.StatusOK, pst.Tendencies)
	case "psychological-history":
		pst, ok := s.engine.Psych.GetState(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		writeJSON(w, http.StatusOK, pst.RecentTraces)
	case "drives":
		pst, ok := s.engine.Psych.GetState(id)
		if !ok || pst.Drives == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "drives not found"})
			return
		}
		writeJSON(w, http.StatusOK, pst.Drives.Drives)
	case "sexual-psychology":
		pst, ok := s.engine.Psych.GetState(id)
		if !ok || pst.Drives == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "sexual psychology not found"})
			return
		}
		writeJSON(w, http.StatusOK, pst.Drives.Sexual)
	case "identity":
		pst, ok := s.engine.Psych.GetState(id)
		if !ok || pst.Drives == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "identity not found"})
			return
		}
		writeJSON(w, http.StatusOK, pst.Drives.Identity)
	case "preferences":
		pst, ok := s.engine.Psych.GetState(id)
		if !ok || pst.Drives == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "preferences not found"})
			return
		}
		writeJSON(w, http.StatusOK, pst.Drives.Preferences)
	case "attractions":
		if s.engine.AttrGraph == nil {
			writeJSON(w, http.StatusOK, []any{})
			return
		}
		dim := r.URL.Query().Get("sort")
		if dim == "" {
			dim = "Romantic"
		}
		writeJSON(w, http.StatusOK, s.engine.AttrGraph.GetTopAttractions(id, dim, 0))
	case "metacognition":
		if s.engine.MetaMgr == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "metacognition disabled"})
			return
		}
		mst, ok := s.engine.MetaMgr.GetState(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		writeJSON(w, http.StatusOK, mst)
	case "development":
		if s.engine.ExpMgr == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "experience learning disabled"})
			return
		}
		dst, ok := s.engine.ExpMgr.GetState(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		writeJSON(w, http.StatusOK, dst)
	case "relationship-cognition":
		if s.engine.RelCog == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "relationship cognition disabled"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"agent_id":   id,
			"pairs":      s.engine.RelCog.AllPairsForAgent(id),
			"boundaries": s.engine.RelCog.GetBoundaries(id),
		})
	case "courtship":
		if s.engine.Courtship == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "courtship disabled"})
			return
		}
		prof, _ := s.engine.Courtship.GetProfile(id)
		writeJSON(w, http.StatusOK, map[string]any{
			"agent_id":        id,
			"profile":         prof,
			"states":          s.engine.Courtship.ForActor(id),
			"invitations":     s.engine.Courtship.InvitationsForAgent(id),
			"signals":         s.engine.Courtship.RecentSignalsForAgent(id),
			"action_stats":    s.engine.Courtship.ActionStats(),
			"decision_traces": s.engine.Courtship.DecisionTraces(id, "", 12),
		})
	case "intimacy":
		if s.engine.Intimacy == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "intimacy psychology disabled"})
			return
		}
		prof, _ := s.engine.Intimacy.GetProfile(id)
		writeJSON(w, http.StatusOK, map[string]any{
			"agent_id": id,
			"profile":  prof,
			"states":   s.engine.Intimacy.ForActor(id),
		})
	case "autonomy":
		if s.engine.Consent == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "consent system disabled"})
			return
		}
		prof, _ := s.engine.Consent.GetProfile(id)
		writeJSON(w, http.StatusOK, map[string]any{
			"agent_id":    id,
			"profile":     prof,
			"willingness": s.engine.Consent.WillingnessForAgent(id),
			"boundaries":  s.engine.Consent.BoundariesForAgent(id),
			"contexts":    s.engine.Consent.ContextsForAgent(id),
		})
	case "network":
		if s.engine.RelStructs == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "relstructures disabled"})
			return
		}
		writeJSON(w, http.StatusOK, s.engine.RelStructs.AgentNetworkSummary(id))
	case "post-intimacy":
		if s.engine.PostIntimacy == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "post-intimacy disabled"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"agent_id": id,
			"states":   s.engine.PostIntimacy.ForAgent(id),
		})
	case "knowledge":
		if s.engine.SocialInfo == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "socialinfo disabled"})
			return
		}
		writeJSON(w, http.StatusOK, s.engine.SocialInfo.AgentKnowledgeSummary(id))
	case "long-term":
		if s.engine.LongTerm == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "long-term relationship disabled"})
			return
		}
		pref, _ := s.engine.LongTerm.GetPreference(id)
		writeJSON(w, http.StatusOK, map[string]any{
			"agent_id":   id,
			"preference": pref,
			"relations":  s.engine.LongTerm.ForActor(id),
		})
	case "relationship-conflicts":
		if s.engine.Conflict == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "conflict system disabled"})
			return
		}
		writeJSON(w, http.StatusOK, s.engine.Conflict.ForAgent(id))
	case "mind-inspector":
		res, ok := s.engine.MindInspectorForAgent(id)
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "agent not found"})
			return
		}
		writeJSON(w, http.StatusOK, res)
	case "goals":
		if s.engine.Goals == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "goals system disabled"})
			return
		}
		writeJSON(w, http.StatusOK, s.engine.Goals.ForAgent(id))
	case "schedule":
		if s.engine.Planning == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "planning system disabled"})
			return
		}
		writeJSON(w, http.StatusOK, s.engine.Planning.ForAgent(id))
	case "groups":
		if s.engine.Groups == nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "groups system disabled"})
			return
		}
		writeJSON(w, http.StatusOK, s.engine.Groups.ForAgent(id))
	default:
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "unknown agent subresource"})
	}
}

func (s *Server) handleLongTermStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if s.engine.LongTerm == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "long-term relationship disabled"})
		return
	}
	writeJSON(w, http.StatusOK, s.engine.LongTerm.Stats())
}

func (s *Server) handleConflictStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if s.engine.Conflict == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "conflict system disabled"})
		return
	}
	writeJSON(w, http.StatusOK, s.engine.Conflict.Stats())
}

func (s *Server) handleMindGroupOverview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	writeJSON(w, http.StatusOK, s.engine.MindGroupOverview())
}

func (s *Server) handleGoalsStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if s.engine.Goals == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "goals system disabled"})
		return
	}
	writeJSON(w, http.StatusOK, s.engine.Goals.WorldStats())
}

func (s *Server) handlePlanningStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if s.engine.Planning == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "planning system disabled"})
		return
	}
	writeJSON(w, http.StatusOK, s.engine.Planning.Stats())
}

func (s *Server) handleNetworkGroups(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if s.engine.Groups == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "groups system disabled"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"metrics": s.engine.Groups.NetworkMetrics(),
		"stats":   s.engine.Groups.Stats(),
	})
}

func (s *Server) handleSocialInfoStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if s.engine.SocialInfo == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "socialinfo disabled"})
		return
	}
	writeJSON(w, http.StatusOK, s.engine.SocialInfo.Stats())
}

func (s *Server) handlePostIntimacyStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if s.engine.PostIntimacy == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "post-intimacy disabled"})
		return
	}
	writeJSON(w, http.StatusOK, s.engine.PostIntimacy.Stats())
}

func (s *Server) handleRelStructuresStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if s.engine.RelStructs == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "relstructures disabled"})
		return
	}
	writeJSON(w, http.StatusOK, s.engine.RelStructs.Stats())
}

func (s *Server) handleConsentStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if s.engine.Consent == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "consent system disabled"})
		return
	}
	writeJSON(w, http.StatusOK, s.engine.Consent.Stats())
}

func (s *Server) handleRelFormsPair(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if s.engine.RelForms == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "relforms disabled"})
		return
	}
	trimmed := strings.TrimPrefix(r.URL.Path, "/relforms/pairs/")
	parts := strings.Split(strings.Trim(trimmed, "/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "expected /relforms/pairs/{a}/{b}"})
		return
	}
	st, ok := s.engine.RelForms.GetStructure(parts[0], parts[1])
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "structure not found"})
		return
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) handleRelFormsStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if s.engine.RelForms == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "relforms disabled"})
		return
	}
	writeJSON(w, http.StatusOK, s.engine.RelForms.Stats())
}

func (s *Server) handleIntimacyPair(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if s.engine.Intimacy == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "intimacy psychology disabled"})
		return
	}
	trimmed := strings.TrimPrefix(r.URL.Path, "/intimacy/pairs/")
	parts := strings.Split(strings.Trim(trimmed, "/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "expected /intimacy/pairs/{a}/{b}"})
		return
	}
	aToB, _ := s.engine.Intimacy.GetState(parts[0], parts[1])
	bToA, _ := s.engine.Intimacy.GetState(parts[1], parts[0])
	writeJSON(w, http.StatusOK, map[string]any{
		"a_to_b": aToB,
		"b_to_a": bToA,
	})
}

func (s *Server) handleCourtshipStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if s.engine.Courtship == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "courtship disabled"})
		return
	}
	writeJSON(w, http.StatusOK, s.engine.Courtship.Stats())
}

func (s *Server) handleRelationshipPairCognition(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if s.engine.RelCog == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "relationship cognition disabled"})
		return
	}
	trimmed := strings.TrimPrefix(r.URL.Path, "/relationship-pairs/")
	parts := strings.Split(strings.Trim(trimmed, "/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "expected /relationship-pairs/{a}/{b}"})
		return
	}
	pair, ok := s.engine.RelCog.GetPair(parts[0], parts[1])
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "pair not found"})
		return
	}
	rep := s.engine.RelCog.GetRepresentation(parts[0], parts[1])
	writeJSON(w, http.StatusOK, map[string]any{
		"pair":           pair,
		"representation": rep,
	})
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	q := r.URL.Query()
	if sinceStr := q.Get("since"); sinceStr != "" && q.Get("paged") == "" && q.Get("agent_id") == "" && q.Get("category") == "" {
		since, err := strconv.ParseInt(sinceStr, 10, 64)
		if err != nil || since < 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid since parameter"})
			return
		}
		writeJSON(w, http.StatusOK, s.engine.Bus.Since(since))
		return
	}

	limit := 50
	if lStr := q.Get("limit"); lStr != "" {
		l, err := strconv.Atoi(lStr)
		if err != nil || l <= 0 || l > 500 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid limit parameter"})
			return
		}
		limit = l
	}
	offset := 0
	if oStr := q.Get("offset"); oStr != "" {
		o, err := strconv.Atoi(oStr)
		if err != nil || o < 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid offset parameter"})
			return
		}
		offset = o
	}
	agentFilter := strings.TrimSpace(q.Get("agent_id"))
	catFilter := strings.TrimSpace(q.Get("category"))
	var sinceTime, untilTime int64
	if st := q.Get("since_time"); st != "" {
		sinceTime, _ = strconv.ParseInt(st, 10, 64)
	}
	if ut := q.Get("until_time"); ut != "" {
		untilTime, _ = strconv.ParseInt(ut, 10, 64)
	}

	var base []event.Event
	if sinceStr := q.Get("since"); sinceStr != "" {
		if since, err := strconv.ParseInt(sinceStr, 10, 64); err == nil && since >= 0 {
			base = s.engine.Bus.Since(since)
		}
	} else {
		base = s.engine.Bus.Recent(2000)
	}

	if agentFilter == "" && catFilter == "" && sinceTime == 0 && untilTime == 0 && offset == 0 && q.Get("paged") == "" {
		if len(base) > limit {
			base = base[len(base)-limit:]
		}
		writeJSON(w, http.StatusOK, base)
		return
	}

	filtered := make([]event.Event, 0, len(base))
	for i := len(base) - 1; i >= 0; i-- {
		ev := base[i]
		if sinceTime > 0 && ev.WorldTime < sinceTime {
			continue
		}
		if untilTime > 0 && ev.WorldTime > untilTime {
			continue
		}
		if catFilter != "" && catFilter != "all" && eventCategory(ev) != catFilter {
			continue
		}
		if agentFilter != "" {
			matched := false
			for _, pid := range ev.ActorIDs {
				if pid == agentFilter {
					matched = true
					break
				}
			}
			if !matched {
				continue
			}
		}
		filtered = append(filtered, ev)
	}

	total := len(filtered)
	start := offset
	if start > total {
		start = total
	}
	end := start + limit
	if end > total {
		end = total
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"events":        filtered[start:end],
		"total":         total,
		"offset":        offset,
		"limit":         limit,
		"last_sequence": s.engine.Bus.Sequence(),
	})
}

func eventCategory(ev event.Event) string {
	switch ev.EventType {
	case event.ActionStarted, event.ActionCompleted, event.ActionCancelled,
		event.AgentEnteredBuilding, event.AgentExitedBuilding, event.AgentMoved:
		return "action"
	case event.InvitationSent, event.InvitationAccepted, event.InvitationRejected,
		event.InteractionStarted, event.InteractionEnded,
		event.ConversationStarted, event.ConversationEnded,
		event.FirstMeeting, event.Greeting, event.SharedActivity,
		event.HelpOffered, event.HelpReceived,
		event.ConflictStarted, event.ConflictEnded,
		event.ApologyOffered, event.ApologyAccepted, event.ApologyRejected:
		return "social"
	case event.PsychSexualEvent, event.EmotionChanged, event.NeedChanged, event.BeliefChanged, event.MemoryCreated:
		return "psych"
	case event.RelationshipChanged, event.RelationshipMilestone,
		event.FriendshipFormed, event.FriendshipLost, event.AttractionDeveloped:
		return "relationship"
	default:
		return "world"
	}
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	m := s.engine.Metrics()
	s.mu.Lock()
	m["ws_clients"] = len(s.clients)
	s.mu.Unlock()
	writeJSON(w, http.StatusOK, m)
}

func (s *Server) handlePause(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	s.engine.SetPaused(true)
	writeJSON(w, http.StatusOK, map[string]any{"paused": true})
}

func (s *Server) handleResume(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	s.engine.SetPaused(false)
	writeJSON(w, http.StatusOK, map[string]any{"paused": false})
}

func (s *Server) handleSpeed(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var req struct {
		TimeScale float64 `json:"time_scale"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if req.TimeScale < 0 || req.TimeScale > 1440 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "time_scale must be between 0 and 1440"})
		return
	}
	s.engine.SetTimeScale(req.TimeScale)
	writeJSON(w, http.StatusOK, map[string]any{"time_scale": req.TimeScale})
}

func (s *Server) handleStep(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var req struct {
		Seconds float64 `json:"seconds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		req.Seconds = 10
	}
	if req.Seconds <= 0 || req.Seconds > 86400 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "seconds must be in (0, 86400]"})
		return
	}
	s.engine.StepSim(req.Seconds)
	s.BroadcastTimeAndAgents()
	writeJSON(w, http.StatusOK, map[string]any{"stepped_seconds": req.Seconds})
}

func (s *Server) handleSnapshot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if err := s.engine.SaveSnapshot(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"saved": true})
}

func (s *Server) handleRelationships(w http.ResponseWriter, r *http.Request) {
	rels := s.engine.RelMgr.All()
	out := make([]map[string]any, 0, len(rels))
	for _, rel := range rels {
		raw, err := json.Marshal(rel)
		if err != nil {
			continue
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			continue
		}
		var sexAttr, romAttr, intScore, psUAct float64
		if s.engine.AttrGraph != nil {
			if att, ok := s.engine.AttrGraph.GetAttraction(rel.SourceID, rel.TargetID); ok && att != nil {
				sexAttr = att.Dim("Sexual")
				romAttr = att.Dim("Romantic")
			}
		}
		if s.engine.Intimacy != nil {
			if imSt, ok := s.engine.Intimacy.GetState(rel.SourceID, rel.TargetID); ok {
				intScore = imSt.TargetSexualDesire*0.5 + imSt.Trust*0.5
			}
		}
		if s.engine.PsychSexual != nil {
			if snap, ok := s.engine.PsychSexual.GetAgentSnapshot(rel.SourceID); ok {
				if tes, ok2 := snap["target_evaluations"].([]*psychsexualadapter.TargetEval); ok2 {
					for _, te := range tes {
						if te != nil && te.TargetID == rel.TargetID {
							psUAct = te.UAct
							break
						}
					}
				}
			}
		}
		m["sexual_attr"] = sexAttr
		m["romantic_attr"] = romAttr
		m["intimacy_score"] = intScore
		m["psychsexual_uact"] = psUAct
		out = append(out, m)
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleRelationshipDetail(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/relationships/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 2 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "expected /relationships/{source}/{target}"})
		return
	}
	src, dst := parts[0], parts[1]
	if len(parts) == 3 && parts[2] == "history" {
		writeJSON(w, http.StatusOK, map[string]any{
			"deltas":          s.engine.RelMgr.HistoryForPair(src, dst),
			"daily_snapshots": s.engine.RelMgr.DailySnapshotsForPair(src, dst),
		})
		return
	}
	ab, ok1 := s.engine.RelMgr.Get(src, dst)
	ba, ok2 := s.engine.RelMgr.Get(dst, src)
	if !ok1 && !ok2 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "relationship not found"})
		return
	}

	var attrAB, attrBA any
	if s.engine.AttrGraph != nil {
		if a1, ok := s.engine.AttrGraph.GetAttraction(src, dst); ok {
			attrAB = a1
		}
		if a2, ok := s.engine.AttrGraph.GetAttraction(dst, src); ok {
			attrBA = a2
		}
	}
	var rcAB, rcBA any
	partnerConfirmed := false
	if s.engine.RelCog != nil {
		if d1, ok := s.engine.RelCog.GetDirection(src, dst); ok && d1 != nil {
			rcAB = d1
			partnerConfirmed = d1.Identity.HasRomantic(relcognition.RomanticPartner) ||
				d1.Identity.HasRomantic(relcognition.RomanticLongTermPartner) ||
				d1.Identity.HasRomantic(relcognition.RomanticMarried)
		}
		if d2, ok := s.engine.RelCog.GetDirection(dst, src); ok && d2 != nil {
			rcBA = d2
		}
	}
	var imAB, imBA any
	if s.engine.Intimacy != nil {
		if i1, ok := s.engine.Intimacy.GetState(src, dst); ok {
			imAB = i1
		}
		if i2, ok := s.engine.Intimacy.GetState(dst, src); ok {
			imBA = i2
		}
	}
	var psA, psB any
	if s.engine.PsychSexual != nil {
		if s1, ok := s.engine.PsychSexual.GetAgentSnapshot(src); ok {
			psA = s1
		}
		if s2, ok := s.engine.PsychSexual.GetAgentSnapshot(dst); ok {
			psB = s2
		}
	}
	var livingArr any
	if s.engine.Living != nil {
		for _, arr := range s.engine.Living.ForAgent(src) {
			if arr != nil && (arr.AgentA == dst || arr.AgentB == dst) {
				livingArr = arr
				break
			}
		}
	}
	pairInts := make([]*interaction.Interaction, 0)
	hist := s.engine.IntMgr.RecentHistory(200)
	for i := len(hist) - 1; i >= 0 && len(pairInts) < 12; i-- {
		in := hist[i]
		if in == nil {
			continue
		}
		hasS, hasD := false, false
		for _, pid := range in.Participants {
			if pid == src {
				hasS = true
			} else if pid == dst {
				hasD = true
			}
		}
		if hasS && hasD {
			pairInts = append(pairInts, in)
		}
	}

	causalEvents := make([]event.Event, 0)
	for _, ev := range s.engine.Bus.Recent(500) {
		if ev.EventType != event.PsychSexualEvent && ev.EventType != event.RelationshipChanged && ev.EventType != event.RelationshipMilestone {
			continue
		}
		hasS, hasD := false, false
		for _, aid := range ev.ActorIDs {
			if aid == src {
				hasS = true
			} else if aid == dst {
				hasD = true
			}
		}
		if hasS && hasD {
			causalEvents = append(causalEvents, ev)
		}
	}
	if len(causalEvents) > 15 {
		causalEvents = causalEvents[len(causalEvents)-15:]
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"forward":           ab,
		"reverse":           ba,
		"partner_confirmed": partnerConfirmed,
		"deltas":            s.engine.RelMgr.HistoryForPair(src, dst),
		"causal_events":     causalEvents,
		"attraction":        map[string]any{"forward": attrAB, "reverse": attrBA},
		"rel_cognition":     map[string]any{"forward": rcAB, "reverse": rcBA},
		"intimacy":          map[string]any{"forward": imAB, "reverse": imBA},
		"psychsexual":       map[string]any{"source": psA, "target": psB},
		"living":            livingArr,
		"interactions":      pairInts,
	})
}

func (s *Server) handleInteractions(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	agentFilter := strings.TrimSpace(q.Get("agent_id"))
	stateFilter := strings.TrimSpace(q.Get("state"))
	limit := 100
	if lStr := q.Get("limit"); lStr != "" {
		if l, err := strconv.Atoi(lStr); err == nil && l > 0 && l <= 500 {
			limit = l
		}
	}
	offset := 0
	if oStr := q.Get("offset"); oStr != "" {
		if o, err := strconv.Atoi(oStr); err == nil && o >= 0 {
			offset = o
		}
	}

	activeAll := s.engine.IntMgr.ActiveList()
	historyAll := s.engine.IntMgr.RecentHistory(500)

	filterList := func(src []*interaction.Interaction) []*interaction.Interaction {
		out := make([]*interaction.Interaction, 0, len(src))
		for _, in := range src {
			if in == nil {
				continue
			}
			if stateFilter != "" && stateFilter != "all" && string(in.State) != stateFilter {
				continue
			}
			if agentFilter != "" {
				found := in.InitiatorID == agentFilter
				if !found {
					for _, pid := range in.Participants {
						if pid == agentFilter {
							found = true
							break
						}
					}
				}
				if !found {
					continue
				}
			}
			out = append(out, in)
		}
		return out
	}

	active := filterList(activeAll)
	historyFiltered := filterList(historyAll)
	// Reverse history so newest is first
	for i, j := 0, len(historyFiltered)-1; i < j; i, j = i+1, j-1 {
		historyFiltered[i], historyFiltered[j] = historyFiltered[j], historyFiltered[i]
	}
	totalHistory := len(historyFiltered)
	start := offset
	if start > totalHistory {
		start = totalHistory
	}
	end := start + limit
	if end > totalHistory {
		end = totalHistory
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"active":        active,
		"history":       historyFiltered[start:end],
		"total_history": totalHistory,
	})
}

func (s *Server) handleInteractionByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/interactions/")
	for _, in := range s.engine.IntMgr.ActiveList() {
		if in.ID == id {
			writeJSON(w, http.StatusOK, in)
			return
		}
	}
	for _, in := range s.engine.IntMgr.RecentHistory(100) {
		if in.ID == id {
			writeJSON(w, http.StatusOK, in)
			return
		}
	}
	writeJSON(w, http.StatusNotFound, map[string]string{"error": "interaction not found"})
}

func (s *Server) handleCommitments(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.engine.IntMgr.AllCommitments())
}

func (s *Server) handleSocialStatistics(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.engine.RelMgr.ComputeNetworkStats(s.engine.AgentOrder))
}

func (s *Server) handleSocialGraph(w http.ResponseWriter, r *http.Request) {
	view := s.engine.SnapshotView()
	writeJSON(w, http.StatusOK, map[string]any{
		"agents":        view.Agents,
		"relationships": view.Relationships,
		"statistics":    s.engine.RelMgr.ComputeNetworkStats(s.engine.AgentOrder),
	})
}

func (s *Server) handleSocialEvents(w http.ResponseWriter, r *http.Request) {
	evs := s.engine.Bus.Recent(200)
	var out []any
	for _, ev := range evs {
		if ev.Level >= 2 {
			out = append(out, ev)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handlePsychTrace(w http.ResponseWriter, r *http.Request) {
	evID := strings.TrimPrefix(r.URL.Path, "/psychology/traces/")
	tr, ok := s.engine.Psych.GetTraceByEvent(evID)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "trace not found"})
		return
	}
	writeJSON(w, http.StatusOK, tr)
}

func (s *Server) handlePsychStats(w http.ResponseWriter, r *http.Request) {
	states := s.engine.Psych.AllStates()
	var sumValence, sumSE float64
	activeEmos, activeConfs, totalTraces := 0, 0, 0
	for _, st := range states {
		sumValence += st.Mood.Valence
		sumSE += st.SelfConcept.Core.SelfEsteem
		for _, ep := range st.Episodes {
			if ep.Active {
				activeEmos++
			}
		}
		for _, c := range st.Conflicts {
			if c.ResolvedAt == 0 {
				activeConfs++
			}
		}
		totalTraces += len(st.RecentTraces)
	}
	n := float64(len(states))
	if n == 0 {
		n = 1
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"agent_count":         len(states),
		"avg_mood_valence":    sumValence / n,
		"avg_self_esteem":     sumSE / n,
		"active_emotions":     activeEmos,
		"active_conflicts":    activeConfs,
		"buffered_traces":     totalTraces,
		"psychology_enabled":  s.engine.Cfg.Psychology.Psychology.Enabled,
	})
}

func (s *Server) handleAttractionPair(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/attractions/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) < 2 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "expected /attractions/{observer}/{target}"})
		return
	}
	ab, ok1 := s.engine.AttrGraph.GetAttraction(parts[0], parts[1])
	ba, ok2 := s.engine.AttrGraph.GetAttraction(parts[1], parts[0])
	if !ok1 && !ok2 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no attraction record"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"forward": ab,
		"reverse": ba,
	})
}

func (s *Server) handleMotivationRegistry(w http.ResponseWriter, r *http.Request) {
	if s.engine.Motivation == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "motivation registry disabled"})
		return
	}
	switch r.Method {
	case http.MethodGet:
		snap := s.engine.Motivation.Snapshot()
		snap["recent_competitions"] = s.engine.Motivation.RecentCompetitions(30)
		writeJSON(w, http.StatusOK, snap)
	case http.MethodPost:
		var req struct {
			Preset  string  `json:"preset"`
			AgentID string  `json:"agent_id"`
			Module  string  `json:"module"`
			Mode    string  `json:"mode"`
			Weight  float64 `json:"weight"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
			return
		}
		if req.Preset != "" {
			if err := s.engine.Motivation.ApplyPreset(req.Preset); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, http.StatusOK, s.engine.Motivation.Snapshot())
			return
		}
		if req.Module == "" || req.Mode == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "module and mode are required"})
			return
		}
		if req.AgentID != "" {
			if err := s.engine.Motivation.SetAgentOverride(req.AgentID, motivation.ModuleID(req.Module), motivation.ModuleMode(req.Mode), req.Weight); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
		} else {
			if err := s.engine.Motivation.SetWorldModule(motivation.ModuleID(req.Module), motivation.ModuleMode(req.Mode), req.Weight); err != nil {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
				return
			}
		}
		writeJSON(w, http.StatusOK, s.engine.Motivation.Snapshot())
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}

func (s *Server) handlePrivateSpaces(w http.ResponseWriter, r *http.Request) {
	if s.engine.PrivateSpace == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "private space disabled"})
		return
	}
	writeJSON(w, http.StatusOK, s.engine.PrivateSpace.Snapshot())
}

func (s *Server) handleAgentObserver(w http.ResponseWriter, id string) {
	ag, ok := s.engine.GetAgent(id)
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "agent not found"})
		return
	}

	nameOf := func(aid string) string {
		if target, ok := s.engine.GetAgent(aid); ok && target != nil {
			return target.Name
		}
		return aid
	}

	var psychState any
	var activeEmotions any
	if s.engine.Psych != nil {
		if pst, ok := s.engine.Psych.GetState(id); ok && pst != nil {
			psychState = pst
			activeEmotions = psychology.ActiveEmotionsSorted(pst.Episodes)
		}
	}

	var rtSnap any
	if s.engine.PsychSexual != nil {
		if snap, ok := s.engine.PsychSexual.GetAgentSnapshot(id); ok {
			rtSnap = snap
		}
	}

	villagePsych := map[string]any{"enabled": s.engine.EnablePsychsexual}
	if s.engine.VillagePsych != nil {
		if sum, ok := s.engine.VillagePsych.GetAgentSummary(id); ok {
			for k, v := range sum {
				villagePsych[k] = v
			}
		}
	}

	var recentPsych any
	if s.engine.RunLogger != nil {
		recentPsych = s.engine.RunLogger.RecentPsych(id, 40)
	}

	// Interactions for this agent (active + completed/rejected/cancelled history)
	activeInts := make([]*interaction.Interaction, 0)
	var currentTarget map[string]any
	for _, in := range s.engine.IntMgr.ActiveList() {
		if in == nil {
			continue
		}
		involved := in.InitiatorID == id
		var otherID string
		for _, pid := range in.Participants {
			if pid == id {
				involved = true
			} else if otherID == "" {
				otherID = pid
			}
		}
		if involved {
			activeInts = append(activeInts, in)
			if currentTarget == nil && otherID != "" {
				currentTarget = map[string]any{
					"agent_id":         otherID,
					"agent_name":       nameOf(otherID),
					"interaction_id":   in.ID,
					"interaction_type": in.Type,
					"state":            in.State,
				}
			}
		}
	}

	histAll := s.engine.IntMgr.RecentHistory(300)
	histInts := make([]*interaction.Interaction, 0)
	for i := len(histAll) - 1; i >= 0; i-- {
		in := histAll[i]
		if in == nil {
			continue
		}
		involved := in.InitiatorID == id
		if !involved {
			for _, pid := range in.Participants {
				if pid == id {
					involved = true
					break
				}
			}
		}
		if involved {
			histInts = append(histInts, in)
			if len(histInts) >= 100 {
				break
			}
		}
	}

	// Partner & relationship breakdown (never auto-creates partners)
	var confirmedPartner map[string]any
	confirmedPartnerID := ""
	if s.engine.RelCog != nil {
		for _, pair := range s.engine.RelCog.AllPairsForAgent(id) {
			if pair == nil {
				continue
			}
			otherID := pair.AgentB
			if otherID == id {
				otherID = pair.AgentA
			}
			if dir, ok := s.engine.RelCog.GetDirection(id, otherID); ok && dir != nil {
				if dir.Identity.HasRomantic(relcognition.RomanticPartner) ||
					dir.Identity.HasRomantic(relcognition.RomanticLongTermPartner) ||
					dir.Identity.HasRomantic(relcognition.RomanticEngaged) ||
					dir.Identity.HasRomantic(relcognition.RomanticMarried) {
					confirmedPartnerID = otherID
					confirmedPartner = map[string]any{
						"agent_id":   otherID,
						"agent_name": nameOf(otherID),
						"status":     "RomanticPartner",
						"confirmed":  true,
					}
					break
				}
			}
		}
	}

	friends := make([]map[string]any, 0)
	romanticInterests := make([]map[string]any, 0)
	relsOut := make([]map[string]any, 0)
	if s.engine.RelMgr != nil {
		for _, r := range s.engine.RelMgr.ForAgent(id) {
			relsOut = append(relsOut, map[string]any{
				"target_id":   r.TargetID,
				"target_name": nameOf(r.TargetID),
				"familiarity": r.Familiarity,
				"affection":   r.Affection,
				"trust":       r.Trust,
				"attraction":  r.Attraction,
				"respect":     r.Respect,
			})
			if r.TargetID != confirmedPartnerID && r.Familiarity >= 45 && r.Affection >= 20 {
				friends = append(friends, map[string]any{
					"agent_id":    r.TargetID,
					"agent_name":  nameOf(r.TargetID),
					"familiarity": r.Familiarity,
					"affection":   r.Affection,
					"trust":       r.Trust,
				})
			}
			isRomCog := false
			if s.engine.RelCog != nil {
				if dir, ok := s.engine.RelCog.GetDirection(id, r.TargetID); ok && dir != nil {
					isRomCog = dir.Identity.HasRomantic(relcognition.RomanticInterested) ||
						dir.Identity.HasRomantic(relcognition.RomanticCrush) ||
						dir.Identity.HasRomantic(relcognition.RomanticMutualInterestBelief) ||
						dir.Identity.HasRomantic(relcognition.RomanticDating)
				}
			}
			if r.TargetID != confirmedPartnerID && (r.Attraction >= 20 || isRomCog) {
				romanticInterests = append(romanticInterests, map[string]any{
					"agent_id":   r.TargetID,
					"agent_name": nameOf(r.TargetID),
					"attraction": r.Attraction,
					"affection":  r.Affection,
				})
			}
		}
	}

	sexualAttractions := make([]map[string]any, 0)
	if s.engine.AttrGraph != nil {
		for _, st := range s.engine.AttrGraph.GetTopAttractions(id, "Sexual", 5) {
			if st == nil || st.Dim("Sexual") <= 0.15 {
				continue
			}
			sexualAttractions = append(sexualAttractions, map[string]any{
				"agent_id":   st.TargetID,
				"agent_name": nameOf(st.TargetID),
				"sexual":     st.Dim("Sexual"),
				"romantic":   st.Dim("Romantic"),
				"salience":   st.Salience,
			})
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"agent":               ag,
		"run_meta":            s.engine.RunMeta,
		"psychology":          psychState,
		"active_emotions":     activeEmotions,
		"decision_breakdowns": s.engine.LastBreakdowns[id],
		"psychsexual_runtime": rtSnap,
		"village_psych":       villagePsych,
		"recent_psych_logs":   recentPsych,
		"interactions": map[string]any{
			"active":  activeInts,
			"history": histInts,
		},
		"partner_status": map[string]any{
			"confirmed_partner":          confirmedPartner,
			"friends":                    friends,
			"romantic_interests":         romanticInterests,
			"sexual_attractions":         sexualAttractions,
			"current_interaction_target": currentTarget,
			"relationships":              relsOut,
			"living_arrangements":        s.engine.Living.ForAgent(id),
		},
	})
}
