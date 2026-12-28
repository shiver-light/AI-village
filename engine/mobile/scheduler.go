package mobile

import (
	"context"
	"encoding/json"
	"errors"

	"between-mountains/engine/internal/scheduler"
)

func (s *Session) ensureSchedulerLocked() (*scheduler.Scheduler, error) {
	if s.rt == nil {
		return nil, errors.New("world is not open")
	}
	if s.sc == nil {
		s.sc = scheduler.NewScheduler(s.rt, scheduler.DefaultResourceBudget())
	}
	return s.sc, nil
}

// SubmitJob creates a simulation job (Manual | Realtime | CatchUp | BackgroundTask) and returns its JobID.
func (s *Session) SubmitJob(mode string, targetSimSeconds int64) (string, error) {
	s.mu.Lock()
	sc, err := s.ensureSchedulerLocked()
	s.mu.Unlock()
	if err != nil {
		return "", err
	}
	job, err := sc.SubmitJob(scheduler.ExecutionMode(mode), targetSimSeconds, 10.0)
	if err != nil {
		return "", err
	}
	return job.JobID, nil
}

// RunJob executes a submitted job under the provided device constraints and returns job JSON.
func (s *Session) RunJob(jobID string, batteryLevel float64, lowPower bool, thermalState string, memoryPressure string) (string, error) {
	s.mu.Lock()
	sc, err := s.ensureSchedulerLocked()
	s.mu.Unlock()
	if err != nil {
		return "", err
	}
	c := scheduler.DeviceConstraints{
		BatteryLevel:   batteryLevel,
		LowPowerMode:   lowPower,
		ThermalState:   thermalState,
		MemoryPressure: memoryPressure,
	}
	job, err := sc.RunJob(context.Background(), jobID, c)
	if job != nil {
		raw, _ := json.Marshal(job)
		return string(raw), err
	}
	return "", err
}

// GetJobProgress returns the JSON status of the given jobID.
func (s *Session) GetJobProgress(jobID string) (string, error) {
	s.mu.Lock()
	sc, err := s.ensureSchedulerLocked()
	s.mu.Unlock()
	if err != nil {
		return "", err
	}
	job, err := sc.GetJobProgress(jobID)
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(job)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// PauseJob pauses a running simulation job and world session.
func (s *Session) PauseJob(jobID string) error {
	s.mu.Lock()
	sc, err := s.ensureSchedulerLocked()
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return sc.PauseJob(jobID)
}

// ResumeJob resumes a paused simulation job and world session.
func (s *Session) ResumeJob(jobID string) error {
	s.mu.Lock()
	sc, err := s.ensureSchedulerLocked()
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return sc.ResumeJob(jobID)
}

// CancelJob cancels a simulation job safely.
func (s *Session) CancelJob(jobID string) error {
	s.mu.Lock()
	sc, err := s.ensureSchedulerLocked()
	s.mu.Unlock()
	if err != nil {
		return err
	}
	return sc.CancelJob(jobID)
}

// CalculatePendingTime computes bounded offline catch-up simulation seconds for nowRealUnix.
func (s *Session) CalculatePendingTime(nowRealUnix int64) (int64, error) {
	s.mu.Lock()
	sc, err := s.ensureSchedulerLocked()
	s.mu.Unlock()
	if err != nil {
		return 0, err
	}
	return sc.CalculatePendingTime(nowRealUnix), nil
}

// RunCatchUp runs bounded offline catch-up under device constraints and returns job JSON (or "{}" if none pending).
func (s *Session) RunCatchUp(nowRealUnix int64, batteryLevel float64, lowPower bool, thermalState string, memoryPressure string) (string, error) {
	s.mu.Lock()
	sc, err := s.ensureSchedulerLocked()
	s.mu.Unlock()
	if err != nil {
		return "", err
	}
	c := scheduler.DeviceConstraints{
		BatteryLevel:   batteryLevel,
		LowPowerMode:   lowPower,
		ThermalState:   thermalState,
		MemoryPressure: memoryPressure,
	}
	job, err := sc.RunCatchUp(context.Background(), nowRealUnix, c)
	if job == nil {
		return "{}", err
	}
	raw, _ := json.Marshal(job)
	return string(raw), err
}

// GetRuntimeStatus returns the unified runtime & scheduler status as JSON.
func (s *Session) GetRuntimeStatus() (string, error) {
	s.mu.Lock()
	sc, err := s.ensureSchedulerLocked()
	s.mu.Unlock()
	if err != nil {
		return "", err
	}
	raw, err := json.Marshal(sc.GetRuntimeStatus())
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// SetSchedulerBudgetJSON updates the resource budget from a JSON string.
func (s *Session) SetSchedulerBudgetJSON(budgetJSON string) error {
	s.mu.Lock()
	sc, err := s.ensureSchedulerLocked()
	s.mu.Unlock()
	if err != nil {
		return err
	}
	var b scheduler.ResourceBudget
	if err := json.Unmarshal([]byte(budgetJSON), &b); err != nil {
		return err
	}
	sc.SetBudget(b)
	return nil
}
