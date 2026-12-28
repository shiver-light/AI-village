package runtime

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/event"
	"between-mountains/engine/internal/relationship"
	"between-mountains/engine/internal/storage"
)

// WorldSession encapsulates a single isolated authoritative world instance,
// its SQLite store, configuration snapshot, and lifecycle state machine.
type WorldSession struct {
	mu         sync.RWMutex
	execMu     sync.Mutex // guards exclusive simulation stepping
	worldID    string
	engine     *app.Engine
	store      *storage.SQLiteStore
	cfg        *config.Bundle
	cfgSnap    *ConfigSnapshot
	state      RuntimeState
	progress   Progress
	stepsRun   int64
	cancelFunc context.CancelFunc
	runDone    chan struct{}
}

// NewWorldSession wraps an initialized Engine and SQLiteStore in a managed WorldSession.
func NewWorldSession(worldID string, eng *app.Engine, store *storage.SQLiteStore, cfg *config.Bundle, cfgSnap *ConfigSnapshot) *WorldSession {
	return &WorldSession{
		worldID: worldID,
		engine:  eng,
		store:   store,
		cfg:     cfg,
		cfgSnap: cfgSnap,
		state:   StateReady,
		progress: Progress{
			State: StateReady,
		},
	}
}

func (s *WorldSession) WorldID() string {
	return s.worldID
}

func (s *WorldSession) Engine() *app.Engine {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.engine
}

func (s *WorldSession) Store() *storage.SQLiteStore {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.store
}

func (s *WorldSession) StepsRun() int64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.stepsRun
}

func (s *WorldSession) State() RuntimeState {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state
}

func (s *WorldSession) setStateLocked(next RuntimeState) {
	s.state = next
	s.progress.State = next
	s.progress.Running = (next == StateRunning)
}

func (s *WorldSession) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state == StateClosed {
		return ErrWorldClosed
	}
	if s.state != StateReady && s.state != StatePaused && s.state != StateCompleted && s.state != StateCreated {
		return fmt.Errorf("%w: cannot Start from %s", ErrInvalidStateTransition, s.state)
	}
	if s.engine != nil {
		s.engine.SetPaused(false)
	}
	s.setStateLocked(StateReady)
	return nil
}

func (s *WorldSession) Pause() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state == StateClosed {
		return ErrWorldClosed
	}
	if s.state == StateSaving || s.state == StateRestoring {
		return fmt.Errorf("%w: cannot Pause while %s", ErrInvalidStateTransition, s.state)
	}
	if s.cancelFunc != nil {
		s.cancelFunc()
	}
	if s.engine != nil {
		s.engine.SetPaused(true)
	}
	s.setStateLocked(StatePaused)
	return nil
}

func (s *WorldSession) Resume() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state == StateClosed {
		return ErrWorldClosed
	}
	if s.state != StatePaused && s.state != StateReady && s.state != StateCompleted {
		return fmt.Errorf("%w: cannot Resume from %s", ErrInvalidStateTransition, s.state)
	}
	if s.engine != nil {
		s.engine.SetPaused(false)
	}
	s.setStateLocked(StateReady)
	return nil
}

func (s *WorldSession) Stop() error {
	s.Cancel()
	s.mu.Lock()
	done := s.runDone
	s.mu.Unlock()
	if done != nil {
		<-done
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state == StateClosed {
		return nil
	}
	if s.engine != nil {
		s.engine.SetPaused(true)
	}
	s.setStateLocked(StatePaused)
	return nil
}

func (s *WorldSession) Cancel() {
	s.mu.Lock()
	cancel := s.cancelFunc
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

func (s *WorldSession) GetProgress() Progress {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.progress
}

func (s *WorldSession) StepOnce(simDt float64) error {
	if simDt <= 0 {
		return errors.New("simDt must be positive")
	}
	if !s.execMu.TryLock() {
		return ErrSimulationAlreadyRunning
	}
	defer s.execMu.Unlock()

	s.mu.Lock()
	if s.state == StateClosed {
		s.mu.Unlock()
		return ErrWorldClosed
	}
	if s.state == StatePaused {
		s.mu.Unlock()
		return ErrWorldPaused
	}
	if s.state == StateSaving || s.state == StateRestoring {
		st := s.state
		s.mu.Unlock()
		return fmt.Errorf("%w: cannot StepOnce while %s", ErrInvalidStateTransition, st)
	}
	eng := s.engine
	s.setStateLocked(StateRunning)
	s.mu.Unlock()

	eng.StepSim(simDt)

	s.mu.Lock()
	s.stepsRun++
	if s.state == StateRunning {
		s.setStateLocked(StateReady)
	}
	s.mu.Unlock()
	return nil
}

func (s *WorldSession) AdvanceBy(ctx context.Context, seconds int64, tickSec float64) error {
	if seconds < 0 {
		return errors.New("seconds must be non-negative")
	}
	if tickSec <= 0 {
		tickSec = 10.0
	}
	if !s.execMu.TryLock() {
		return ErrSimulationAlreadyRunning
	}
	defer s.execMu.Unlock()

	s.mu.Lock()
	if s.state == StateClosed {
		s.mu.Unlock()
		return ErrWorldClosed
	}
	if s.state == StatePaused {
		s.mu.Unlock()
		return ErrWorldPaused
	}
	if s.state != StateReady && s.state != StateCompleted {
		st := s.state
		s.mu.Unlock()
		return fmt.Errorf("%w: cannot AdvanceBy from %s", ErrInvalidStateTransition, st)
	}
	if ctx == nil {
		ctx = context.Background()
	}
	runCtx, cancel := context.WithCancel(ctx)
	doneCh := make(chan struct{})
	s.cancelFunc = cancel
	s.runDone = doneCh
	s.progress = Progress{
		State:         StateRunning,
		TargetSeconds: seconds,
		Running:       true,
	}
	s.setStateLocked(StateRunning)
	eng := s.engine
	s.mu.Unlock()

	defer func() {
		cancel()
		close(doneCh)
		s.mu.Lock()
		s.cancelFunc = nil
		s.runDone = nil
		s.mu.Unlock()
	}()

	start := time.Now()
	remaining := float64(seconds)
	var completed float64

	for remaining > 1e-9 {
		select {
		case <-runCtx.Done():
			s.mu.Lock()
			s.progress.CompletedSeconds = int64(completed)
			if seconds > 0 {
				s.progress.Fraction = completed / float64(seconds)
			}
			s.progress.ElapsedMs = float64(time.Since(start).Microseconds()) / 1000.0
			if s.state == StateRunning {
				s.setStateLocked(StateReady)
			}
			s.mu.Unlock()
			return runCtx.Err()
		default:
		}

		dt := tickSec
		if remaining < dt {
			dt = remaining
		}
		eng.StepSim(dt)
		remaining -= dt
		completed += dt

		s.mu.Lock()
		s.stepsRun++
		s.progress.CompletedSeconds = int64(completed)
		if seconds > 0 {
			s.progress.Fraction = completed / float64(seconds)
		}
		s.progress.ElapsedMs = float64(time.Since(start).Microseconds()) / 1000.0
		s.mu.Unlock()
	}

	s.mu.Lock()
	s.progress.CompletedSeconds = seconds
	s.progress.Fraction = 1.0
	s.progress.ElapsedMs = float64(time.Since(start).Microseconds()) / 1000.0
	if s.state == StateRunning {
		s.setStateLocked(StateCompleted)
	}
	s.mu.Unlock()
	return nil
}

func (s *WorldSession) RunUntilWorldTime(ctx context.Context, targetWorldSec int64, tickSec float64) error {
	s.mu.RLock()
	eng := s.engine
	s.mu.RUnlock()
	if eng == nil {
		return ErrWorldClosed
	}
	cur := eng.SnapshotView().WorldSeconds
	if targetWorldSec <= cur {
		return nil
	}
	return s.AdvanceBy(ctx, targetWorldSec-cur, tickSec)
}

func (s *WorldSession) SaveCheckpoint(snapType storage.SnapshotType) error {
	if !s.execMu.TryLock() {
		return ErrSimulationAlreadyRunning
	}
	defer s.execMu.Unlock()

	s.mu.Lock()
	if s.state == StateClosed {
		s.mu.Unlock()
		return ErrWorldClosed
	}
	prev := s.state
	s.setStateLocked(StateSaving)
	eng := s.engine
	store := s.store
	s.mu.Unlock()

	err := eng.SaveSnapshot()
	if err == nil && store != nil && snapType != "" && snapType != storage.SnapshotAutomatic {
		// Tag the latest snapshot with the requested SnapshotType if non-default.
		_ = store.UpdateLatestSnapshotType(s.worldID, snapType)
	}

	s.mu.Lock()
	if err != nil {
		s.setStateLocked(StateFailed)
	} else {
		s.setStateLocked(prev)
	}
	s.mu.Unlock()
	return err
}

func (s *WorldSession) RestoreLatest() error {
	if !s.execMu.TryLock() {
		return ErrSimulationAlreadyRunning
	}
	defer s.execMu.Unlock()

	s.mu.Lock()
	if s.state == StateClosed {
		s.mu.Unlock()
		return ErrWorldClosed
	}
	s.setStateLocked(StateRestoring)
	cfg := s.cfg
	store := s.store
	s.mu.Unlock()

	eng, err := app.NewEngine(cfg, store, false)
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		s.setStateLocked(StateFailed)
		return err
	}
	s.engine = eng
	s.setStateLocked(StateReady)
	return nil
}

func (s *WorldSession) GetWorldState() app.WorldStateView {
	s.mu.RLock()
	eng := s.engine
	s.mu.RUnlock()
	if eng == nil {
		return app.WorldStateView{}
	}
	return eng.SnapshotView()
}

func (s *WorldSession) GetRelationships() []relationship.Relationship {
	return s.GetWorldState().Relationships
}

func (s *WorldSession) GetEvents(limit int) []event.Event {
	s.mu.RLock()
	eng := s.engine
	s.mu.RUnlock()
	if eng == nil || eng.Bus == nil {
		return nil
	}
	return eng.Bus.Recent(limit)
}

func (s *WorldSession) GetMetrics() map[string]any {
	s.mu.RLock()
	eng := s.engine
	s.mu.RUnlock()
	if eng == nil {
		return map[string]any{}
	}
	return eng.Metrics()
}

// AddAgent safely adds a new adult agent to the world at a simulation step boundary.
func (s *WorldSession) AddAgent(ch config.CharacterConfig, meta app.AgentInstanceMeta) error {
	if !s.execMu.TryLock() {
		return ErrSimulationAlreadyRunning
	}
	defer s.execMu.Unlock()

	s.mu.Lock()
	if s.state == StateClosed {
		s.mu.Unlock()
		return ErrWorldClosed
	}
	eng := s.engine
	s.mu.Unlock()

	if eng == nil {
		return ErrWorldClosed
	}
	if err := eng.AddAgent(ch, meta); err != nil {
		return err
	}
	s.mu.Lock()
	if s.cfg != nil {
		s.cfg.Characters = append(s.cfg.Characters, ch)
	}
	s.mu.Unlock()
	return nil
}

// RemoveAgent safely removes an agent from the world at a simulation step boundary.
func (s *WorldSession) RemoveAgent(agentID string) error {
	if !s.execMu.TryLock() {
		return ErrSimulationAlreadyRunning
	}
	defer s.execMu.Unlock()

	s.mu.Lock()
	if s.state == StateClosed {
		s.mu.Unlock()
		return ErrWorldClosed
	}
	eng := s.engine
	s.mu.Unlock()

	if eng == nil {
		return ErrWorldClosed
	}
	if err := eng.RemoveAgent(agentID); err != nil {
		return err
	}
	s.mu.Lock()
	if s.cfg != nil {
		filtered := make([]config.CharacterConfig, 0, len(s.cfg.Characters))
		for _, ch := range s.cfg.Characters {
			if ch.ID != agentID {
				filtered = append(filtered, ch)
			}
		}
		s.cfg.Characters = filtered
	}
	s.mu.Unlock()
	return nil
}

// SetAgentProvenance records the AgentLibrary provenance on an instantiated world agent.
func (s *WorldSession) SetAgentProvenance(agentID, sourceProfileID string, profileVersion int, overrides map[string]config.MotivationModuleEntry) {
	s.mu.RLock()
	eng := s.engine
	s.mu.RUnlock()
	if eng == nil {
		return
	}
	eng.SetAgentProvenance(agentID, sourceProfileID, profileVersion, overrides)
}

func (s *WorldSession) Close() error {
	s.Cancel()
	s.mu.Lock()
	done := s.runDone
	s.mu.Unlock()
	if done != nil {
		<-done
	}

	s.execMu.Lock()
	defer s.execMu.Unlock()

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state == StateClosed {
		return nil
	}
	var err error
	if s.store != nil {
		err = s.store.Close()
		s.store = nil
	}
	s.engine = nil
	s.setStateLocked(StateClosed)
	return err
}
