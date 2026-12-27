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
	"between-mountains/engine/internal/psychology"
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
	writeJSON(w, http.StatusOK, map[string]any{
		"status":     "ok",
		"world_id":   view.WorldID,
		"day":        view.Day,
		"time":       view.Time,
		"population": view.Population,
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
		if s.engine.VillagePsych != nil {
			if sum, ok := s.engine.VillagePsych.GetAgentSummary(id); ok {
				sum["enabled"] = s.engine.EnablePsychsexual
				writeJSON(w, http.StatusOK, sum)
				return
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"id":      id,
			"enabled": s.engine.EnablePsychsexual,
		})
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
	if sinceStr := q.Get("since"); sinceStr != "" {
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
	writeJSON(w, http.StatusOK, s.engine.Bus.Recent(limit))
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
	writeJSON(w, http.StatusOK, s.engine.RelMgr.All())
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
	writeJSON(w, http.StatusOK, map[string]any{
		"forward": ab,
		"reverse": ba,
	})
}

func (s *Server) handleInteractions(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"active":  s.engine.IntMgr.ActiveList(),
		"history": s.engine.IntMgr.RecentHistory(30),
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
