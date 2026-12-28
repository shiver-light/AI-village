package scheduler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"between-mountains/engine/internal/runtime"
	"between-mountains/engine/internal/storage"
)

type ExecutionMode string

const (
	ModeManual         ExecutionMode = "Manual"
	ModeRealtime       ExecutionMode = "Realtime"
	ModeCatchUp        ExecutionMode = "CatchUp"
	ModeBackgroundTask ExecutionMode = "BackgroundTask"
	ModeRemote         ExecutionMode = "Remote" // reserved for M2+
)

type JobStatus string

const (
	JobPending   JobStatus = "Pending"
	JobRunning   JobStatus = "Running"
	JobPaused    JobStatus = "Paused"
	JobCompleted JobStatus = "Completed"
	JobCancelled JobStatus = "Cancelled"
	JobFailed    JobStatus = "Failed"
)

var (
	ErrJobAlreadyRunning = errors.New("a simulation job is already running for this world")
	ErrJobNotFound       = errors.New("simulation job not found")
	ErrBudgetThrottled   = errors.New("simulation throttled by device resource budget")
)

type ResourceBudget struct {
	MaxBatchRealMs             int64   `json:"max_batch_real_ms"`
	MaxCatchUpSimSeconds       int64   `json:"max_catchup_sim_seconds"`
	MaxContinuousRealMs        int64   `json:"max_continuous_real_ms"`
	CheckpointIntervalSimSec   int64   `json:"checkpoint_interval_sim_seconds"`
	LowBatteryThreshold        float64 `json:"low_battery_threshold"`
	PauseOnLowPower            bool    `json:"pause_on_low_power"`
	PauseOnCriticalThermal     bool    `json:"pause_on_critical_thermal"`
	PauseOnCriticalMemory      bool    `json:"pause_on_critical_memory"`
	MaxDBBytes                 int64   `json:"max_db_bytes"`
}

func DefaultResourceBudget() ResourceBudget {
	return ResourceBudget{
		MaxBatchRealMs:           500,
		MaxCatchUpSimSeconds:     7 * 86400, // 7 simulated days max per catch-up session
		MaxContinuousRealMs:      30000,
		CheckpointIntervalSimSec: 3600,
		LowBatteryThreshold:      0.15,
		PauseOnLowPower:          true,
		PauseOnCriticalThermal:   true,
		PauseOnCriticalMemory:    true,
		MaxDBBytes:               128 * 1024 * 1024,
	}
}

type DeviceConstraints struct {
	BatteryLevel   float64 `json:"battery_level"`   // 0..1, <0 if unknown
	LowPowerMode   bool    `json:"low_power_mode"`
	ThermalState   string  `json:"thermal_state"`   // nominal | fair | serious | critical
	MemoryPressure string  `json:"memory_pressure"` // normal | warning | critical
}

type CatchUpState struct {
	LastProcessedRealTime  int64   `json:"last_processed_real_time"`
	LastCommittedWorldTime int64   `json:"last_committed_world_time"`
	TimeScale              float64 `json:"time_scale"`
	PendingSimulationTime  int64   `json:"pending_simulation_time"`
	RuntimeState           string  `json:"runtime_state"`
}

type SimulationJob struct {
	JobID             string        `json:"job_id"`
	WorldID           string        `json:"world_id"`
	Mode              ExecutionMode `json:"mode"`
	Status            JobStatus     `json:"status"`
	StartWorldTime    int64         `json:"start_world_time"`
	CurrentWorldTime  int64         `json:"current_world_time"`
	TargetWorldTime   int64         `json:"target_world_time"`
	TargetSimSeconds  int64         `json:"target_sim_seconds"`
	CompletedSimSec   int64         `json:"completed_sim_seconds"`
	StepSeconds       float64       `json:"step_seconds"`
	ProgressFraction  float64       `json:"progress_fraction"`
	ElapsedMs         float64       `json:"elapsed_ms"`
	LastCheckpointSec int64         `json:"last_checkpoint_sec"`
	ThrottleReason    string        `json:"throttle_reason,omitempty"`
	Error             string        `json:"error,omitempty"`
}

const catchUpMetaKey = "scheduler_catchup_state"

type Scheduler struct {
	mu          sync.Mutex
	session     *runtime.WorldSession
	budget      ResourceBudget
	catchUp     CatchUpState
	jobs        map[string]*SimulationJob
	activeJobID string
	jobSeq      int64
	cancelFn    context.CancelFunc
}

func NewScheduler(sess *runtime.WorldSession, budget ResourceBudget) *Scheduler {
	if budget.MaxBatchRealMs <= 0 {
		budget = DefaultResourceBudget()
	}
	sc := &Scheduler{
		session: sess,
		budget:  budget,
		jobs:    make(map[string]*SimulationJob),
	}
	sc.loadCatchUpState()
	return sc
}

func (s *Scheduler) SetBudget(b ResourceBudget) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if b.MaxBatchRealMs > 0 {
		s.budget = b
	}
}

func (s *Scheduler) Budget() ResourceBudget {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.budget
}

func (s *Scheduler) loadCatchUpState() {
	if s.session == nil || s.session.Store() == nil {
		return
	}
	raw, err := s.session.Store().GetMetadata(catchUpMetaKey)
	if err == nil && raw != "" {
		var st CatchUpState
		if json.Unmarshal([]byte(raw), &st) == nil {
			s.catchUp = st
			return
		}
	}
	ws := s.session.GetWorldState()
	s.catchUp = CatchUpState{
		LastCommittedWorldTime: ws.WorldSeconds,
		TimeScale:              ws.TimeScale,
		RuntimeState:           string(s.session.State()),
	}
	if s.catchUp.TimeScale <= 0 {
		s.catchUp.TimeScale = 60.0
	}
}

func (s *Scheduler) saveCatchUpStateLocked() {
	if s.session == nil || s.session.Store() == nil {
		return
	}
	s.catchUp.RuntimeState = string(s.session.State())
	raw, err := json.Marshal(s.catchUp)
	if err == nil {
		_ = s.session.Store().SetMetadata(catchUpMetaKey, string(raw))
	}
}

func (s *Scheduler) CheckConstraints(c DeviceConstraints) (bool, string) {
	s.mu.Lock()
	b := s.budget
	s.mu.Unlock()

	if b.PauseOnCriticalThermal && c.ThermalState == "critical" {
		return false, "thermal_critical"
	}
	if b.PauseOnCriticalMemory && c.MemoryPressure == "critical" {
		return false, "memory_critical"
	}
	if b.PauseOnLowPower && c.LowPowerMode {
		return false, "low_power_mode"
	}
	if c.BatteryLevel >= 0 && b.LowBatteryThreshold > 0 && c.BatteryLevel < b.LowBatteryThreshold {
		return false, "low_battery"
	}
	if s.session != nil && s.session.Store() != nil && b.MaxDBBytes > 0 {
		if s.session.Store().DBSizeBytes() > b.MaxDBBytes {
			return false, "storage_budget_exceeded"
		}
	}
	return true, ""
}

// CalculatePendingTime computes bounded offline catch-up simulation seconds without
// mutating world clock or allowing negative advancement on clock rollback.
func (s *Scheduler) CalculatePendingTime(nowRealUnix int64) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.session == nil || s.session.State() == runtime.StatePaused || s.session.State() == runtime.StateClosed {
		return 0
	}
	if s.catchUp.TimeScale <= 0 {
		s.catchUp.TimeScale = 60.0
	}
	if s.catchUp.LastProcessedRealTime <= 0 {
		s.catchUp.LastProcessedRealTime = nowRealUnix
		s.saveCatchUpStateLocked()
		return s.catchUp.PendingSimulationTime
	}
	if nowRealUnix <= s.catchUp.LastProcessedRealTime {
		// Clock rollback or zero delta: never advance negatively; reset anchor safely.
		s.catchUp.LastProcessedRealTime = nowRealUnix
		s.saveCatchUpStateLocked()
		return s.catchUp.PendingSimulationTime
	}

	deltaReal := nowRealUnix - s.catchUp.LastProcessedRealTime
	s.catchUp.LastProcessedRealTime = nowRealUnix
	s.catchUp.PendingSimulationTime += int64(float64(deltaReal) * s.catchUp.TimeScale)
	s.saveCatchUpStateLocked()
	return s.catchUp.PendingSimulationTime
}

func (s *Scheduler) SubmitJob(mode ExecutionMode, targetSimSeconds int64, stepSeconds float64) (*SimulationJob, error) {
	if mode == ModeRemote {
		return nil, errors.New("ModeRemote is reserved and not implemented in M1.4")
	}
	if targetSimSeconds < 0 {
		return nil, errors.New("targetSimSeconds must be non-negative")
	}
	if stepSeconds <= 0 {
		stepSeconds = 10.0
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.activeJobID != "" {
		if j := s.jobs[s.activeJobID]; j != nil && (j.Status == JobRunning || j.Status == JobPending) {
			return nil, ErrJobAlreadyRunning
		}
	}

	ws := s.session.GetWorldState()
	s.jobSeq++
	id := fmt.Sprintf("job_%d_%d", s.jobSeq, time.Now().UnixNano()%100000)
	job := &SimulationJob{
		JobID:            id,
		WorldID:          s.session.WorldID(),
		Mode:             mode,
		Status:           JobPending,
		StartWorldTime:   ws.WorldSeconds,
		CurrentWorldTime: ws.WorldSeconds,
		TargetWorldTime:  ws.WorldSeconds + targetSimSeconds,
		TargetSimSeconds: targetSimSeconds,
		StepSeconds:      stepSeconds,
	}
	s.jobs[id] = job
	s.activeJobID = id
	return cloneJob(job), nil
}

func (s *Scheduler) RunJob(ctx context.Context, jobID string, constraints DeviceConstraints) (*SimulationJob, error) {
	s.mu.Lock()
	job, ok := s.jobs[jobID]
	if !ok {
		s.mu.Unlock()
		return nil, ErrJobNotFound
	}
	if job.Status == JobCancelled || job.Status == JobCompleted {
		cp := cloneJob(job)
		s.mu.Unlock()
		return cp, nil
	}
	if s.session.State() == runtime.StatePaused {
		job.Status = JobPaused
		cp := cloneJob(job)
		s.mu.Unlock()
		return cp, runtime.ErrWorldPaused
	}
	if okC, reason := s.CheckConstraintsLocked(constraints); !okC {
		job.Status = JobPaused
		job.ThrottleReason = reason
		cp := cloneJob(job)
		s.mu.Unlock()
		return cp, fmt.Errorf("%w: %s", ErrBudgetThrottled, reason)
	}

	if ctx == nil {
		ctx = context.Background()
	}
	runCtx, cancel := context.WithCancel(ctx)
	s.cancelFn = cancel
	job.Status = JobRunning
	job.ThrottleReason = ""
	budget := s.budget
	s.mu.Unlock()

	defer func() {
		cancel()
		s.mu.Lock()
		s.cancelFn = nil
		s.mu.Unlock()
	}()

	start := time.Now()
	chunkSec := budget.CheckpointIntervalSimSec
	if chunkSec <= 0 {
		chunkSec = 3600
	}

	for {
		s.mu.Lock()
		if job.Status == JobPaused || job.Status == JobCancelled {
			cp := cloneJob(job)
			s.mu.Unlock()
			return cp, nil
		}
		rem := job.TargetSimSeconds - job.CompletedSimSec
		s.mu.Unlock()

		if rem <= 0 {
			break
		}
		if budget.MaxContinuousRealMs > 0 && time.Since(start).Milliseconds() >= budget.MaxContinuousRealMs {
			s.mu.Lock()
			job.Status = JobPaused
			job.ThrottleReason = "max_continuous_real_ms"
			s.saveCatchUpStateLocked()
			cp := cloneJob(job)
			s.mu.Unlock()
			return cp, nil
		}

		step := chunkSec
		if rem < step {
			step = rem
		}
		if err := s.session.AdvanceBy(runCtx, step, job.StepSeconds); err != nil {
			s.mu.Lock()
			if errors.Is(err, context.Canceled) {
				job.Status = JobCancelled
			} else if errors.Is(err, runtime.ErrWorldPaused) {
				job.Status = JobPaused
			} else {
				job.Status = JobFailed
				job.Error = err.Error()
			}
			s.saveCatchUpStateLocked()
			cp := cloneJob(job)
			s.mu.Unlock()
			return cp, err
		}

		ws := s.session.GetWorldState()
		_ = s.session.SaveCheckpoint(storage.SnapshotRuntimeCheckpoint)

		s.mu.Lock()
		job.CompletedSimSec += step
		job.CurrentWorldTime = ws.WorldSeconds
		if job.TargetSimSeconds > 0 {
			job.ProgressFraction = float64(job.CompletedSimSec) / float64(job.TargetSimSeconds)
		}
		job.ElapsedMs = float64(time.Since(start).Microseconds()) / 1000.0
		job.LastCheckpointSec = ws.WorldSeconds
		s.catchUp.LastCommittedWorldTime = ws.WorldSeconds
		if job.Mode == ModeCatchUp || job.Mode == ModeBackgroundTask {
			if s.catchUp.PendingSimulationTime >= step {
				s.catchUp.PendingSimulationTime -= step
			} else {
				s.catchUp.PendingSimulationTime = 0
			}
		}
		s.saveCatchUpStateLocked()
		s.mu.Unlock()
	}

	s.mu.Lock()
	job.Status = JobCompleted
	job.ProgressFraction = 1.0
	job.ElapsedMs = float64(time.Since(start).Microseconds()) / 1000.0
	s.activeJobID = ""
	s.saveCatchUpStateLocked()
	cp := cloneJob(job)
	s.mu.Unlock()
	return cp, nil
}

func (s *Scheduler) CheckConstraintsLocked(c DeviceConstraints) (bool, string) {
	b := s.budget
	if b.PauseOnCriticalThermal && c.ThermalState == "critical" {
		return false, "thermal_critical"
	}
	if b.PauseOnCriticalMemory && c.MemoryPressure == "critical" {
		return false, "memory_critical"
	}
	if b.PauseOnLowPower && c.LowPowerMode {
		return false, "low_power_mode"
	}
	if c.BatteryLevel >= 0 && b.LowBatteryThreshold > 0 && c.BatteryLevel < b.LowBatteryThreshold {
		return false, "low_battery"
	}
	return true, ""
}

func (s *Scheduler) RunCatchUp(ctx context.Context, nowRealUnix int64, constraints DeviceConstraints) (*SimulationJob, error) {
	pending := s.CalculatePendingTime(nowRealUnix)
	if pending <= 0 {
		return nil, nil
	}
	s.mu.Lock()
	capSec := s.budget.MaxCatchUpSimSeconds
	s.mu.Unlock()
	runSec := pending
	if capSec > 0 && runSec > capSec {
		runSec = capSec
	}
	job, err := s.SubmitJob(ModeCatchUp, runSec, 10.0)
	if err != nil {
		return nil, err
	}
	return s.RunJob(ctx, job.JobID, constraints)
}

func (s *Scheduler) PauseJob(jobID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	j, ok := s.jobs[jobID]
	if !ok {
		return ErrJobNotFound
	}
	j.Status = JobPaused
	if s.cancelFn != nil {
		s.cancelFn()
	}
	return s.session.Pause()
}

func (s *Scheduler) ResumeJob(jobID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	j, ok := s.jobs[jobID]
	if !ok {
		return ErrJobNotFound
	}
	if j.Status == JobPaused {
		j.Status = JobPending
	}
	return s.session.Resume()
}

func (s *Scheduler) CancelJob(jobID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	j, ok := s.jobs[jobID]
	if !ok {
		return ErrJobNotFound
	}
	j.Status = JobCancelled
	if s.cancelFn != nil {
		s.cancelFn()
	}
	if s.activeJobID == jobID {
		s.activeJobID = ""
	}
	return nil
}

func (s *Scheduler) GetJobProgress(jobID string) (*SimulationJob, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	j, ok := s.jobs[jobID]
	if !ok {
		return nil, ErrJobNotFound
	}
	return cloneJob(j), nil
}

func (s *Scheduler) GetRuntimeStatus() map[string]any {
	s.mu.Lock()
	defer s.mu.Unlock()
	var active *SimulationJob
	if s.activeJobID != "" {
		if j := s.jobs[s.activeJobID]; j != nil {
			active = cloneJob(j)
		}
	}
	return map[string]any{
		"world_id":       s.session.WorldID(),
		"runtime_state":  s.session.State(),
		"catchup_state":  s.catchUp,
		"budget":         s.budget,
		"active_job":     active,
		"world_seconds":  s.session.GetWorldState().WorldSeconds,
	}
}

func cloneJob(j *SimulationJob) *SimulationJob {
	cp := *j
	return &cp
}
