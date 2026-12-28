package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/storage"
)

type runResult struct {
	Label             string  `json:"label"`
	Mode              string  `json:"mode"`
	Population        int     `json:"population"`
	Days              int     `json:"days"`
	Seed              int64   `json:"seed"`
	StepSeconds       float64 `json:"step_seconds"`
	StepsExecuted     int64   `json:"steps_executed"`
	SimulatedSeconds  int64   `json:"simulated_seconds"`
	ElapsedMs         float64 `json:"elapsed_ms"`
	StepsPerSec       float64 `json:"steps_per_sec"`
	RealtimeFactor    float64 `json:"realtime_factor"`
	CPUTimeMs         float64 `json:"cpu_time_ms"`
	CPUPercent        float64 `json:"cpu_percent"`
	HeapAllocBytes    uint64  `json:"heap_alloc_bytes"`
	HeapSysBytes      uint64  `json:"heap_sys_bytes"`
	PeakRSSBytes      int64   `json:"peak_rss_bytes"`
	NumGC             uint32  `json:"num_gc"`
	GCPauseTotalMs    float64 `json:"gc_pause_total_ms"`
	Goroutines        int     `json:"goroutines"`
	DBSizeBytes       int64   `json:"db_size_bytes"`
	SnapshotWriteMs   float64 `json:"snapshot_write_ms"`
	RestoreMs         float64 `json:"restore_ms"`
	TotalEvents       int64   `json:"total_events"`
	InvariantViolations int   `json:"invariant_violations"`
}

func resolveRepoRoot() string {
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	for _, cand := range []string{wd, filepath.Dir(wd)} {
		if _, err := os.Stat(filepath.Join(cand, "configs", "world.yaml")); err == nil {
			return cand
		}
	}
	return wd
}

func getRusageCPUMsAndPeakRSS() (float64, int64) {
	var ru syscall.Rusage
	if err := syscall.Getrusage(syscall.RUSAGE_SELF, &ru); err != nil {
		return 0, 0
	}
	userMs := float64(ru.Utime.Sec)*1000.0 + float64(ru.Utime.Usec)/1000.0
	sysMs := float64(ru.Stime.Sec)*1000.0 + float64(ru.Stime.Usec)/1000.0
	// On macOS/Darwin, ru.Maxrss is in bytes.
	return userMs + sysMs, ru.Maxrss
}

func runCase(rootDir, mode string, population, days int, seed int64, stepSec float64) (runResult, error) {
	cfg, err := config.LoadAll(rootDir)
	if err != nil {
		return runResult{}, err
	}
	cfg.LLM.LLM.Enabled = false
	cfg.LLM.LLM.Provider = "mock"
	if population > 0 && population < len(cfg.Characters) {
		cfg.Characters = cfg.Characters[:population]
	}
	cfg.World.World.Seed = seed

	var store *storage.SQLiteStore
	var tmpDir string
	if mode != "no_persistence" {
		tmpDir, err = os.MkdirTemp("", "mobilecheck_*")
		if err != nil {
			return runResult{}, err
		}
		defer os.RemoveAll(tmpDir)
		store, err = storage.OpenSQLite(filepath.Join(tmpDir, "sim.db"))
		if err != nil {
			return runResult{}, err
		}
		defer store.Close()
	}

	eng, err := app.NewEngine(cfg, store, true)
	if err != nil {
		return runResult{}, err
	}
	eng.SetPaused(false)

	var msBefore runtime.MemStats
	runtime.ReadMemStats(&msBefore)
	cpuBefore, _ := getRusageCPUMsAndPeakRSS()
	start := time.Now()

	totalSimSec := int64(days) * 86400
	steps := int64(float64(totalSimSec) / stepSec)
	snapIntervalSteps := int64(3600.0 / stepSec) // every 1 simulated hour if periodic_snapshot
	if snapIntervalSteps < 1 {
		snapIntervalSteps = 1
	}

	var snapMsTotal float64
	for i := int64(1); i <= steps; i++ {
		eng.StepSim(stepSec)
		if mode == "periodic_snapshot" && i%snapIntervalSteps == 0 {
			s0 := time.Now()
			_ = eng.SaveSnapshot()
			snapMsTotal += float64(time.Since(s0).Microseconds()) / 1000.0
		}
	}

	if mode == "full_events" && store != nil {
		s0 := time.Now()
		_ = eng.SaveSnapshot()
		snapMsTotal += float64(time.Since(s0).Microseconds()) / 1000.0
	}

	elapsed := time.Since(start)
	cpuAfter, peakRSS := getRusageCPUMsAndPeakRSS()
	var msAfter runtime.MemStats
	runtime.ReadMemStats(&msAfter)

	var dbSize int64
	var restoreMs float64
	if store != nil {
		dbSize = store.DBSizeBytes()
		r0 := time.Now()
		eng2, err2 := app.NewEngine(cfg, store, false)
		restoreMs = float64(time.Since(r0).Microseconds()) / 1000.0
		if err2 == nil && eng2 != nil {
			_ = eng2.SnapshotView()
		}
	}

	elapsedSec := elapsed.Seconds()
	if elapsedSec <= 0 {
		elapsedSec = 1e-6
	}
	cpuDeltaMs := cpuAfter - cpuBefore
	elapsedMs := float64(elapsed.Microseconds()) / 1000.0
	cpuPct := (cpuDeltaMs / elapsedMs) * 100.0

	invViol := 0
	if eng.Invariants != nil {
		invViol = len(eng.Invariants.Violations)
	}

	return runResult{
		Label:               fmt.Sprintf("p%d_d%d_%s", population, days, mode),
		Mode:                mode,
		Population:          population,
		Days:                days,
		Seed:                seed,
		StepSeconds:         stepSec,
		StepsExecuted:       steps,
		SimulatedSeconds:    totalSimSec,
		ElapsedMs:           elapsedMs,
		StepsPerSec:         float64(steps) / elapsedSec,
		RealtimeFactor:      float64(totalSimSec) / elapsedSec,
		CPUTimeMs:           cpuDeltaMs,
		CPUPercent:          cpuPct,
		HeapAllocBytes:      msAfter.HeapAlloc,
		HeapSysBytes:        msAfter.HeapSys,
		PeakRSSBytes:        peakRSS,
		NumGC:               msAfter.NumGC - msBefore.NumGC,
		GCPauseTotalMs:      float64(msAfter.PauseTotalNs-msBefore.PauseTotalNs) / 1e6,
		Goroutines:          runtime.NumGoroutine(),
		DBSizeBytes:         dbSize,
		SnapshotWriteMs:     snapMsTotal,
		RestoreMs:           restoreMs,
		TotalEvents:         eng.Bus.Sequence(),
		InvariantViolations: invViol,
	}, nil
}

func main() {
	pop := flag.Int("population", 12, "number of agents (up to 12)")
	days := flag.Int("days", 1, "simulated days")
	seed := flag.Int64("seed", 20261224, "world random seed")
	stepSec := flag.Float64("step", 10.0, "simulation step in seconds")
	mode := flag.String("mode", "periodic_snapshot", "persistence mode: no_persistence | periodic_snapshot | full_events")
	matrix := flag.Bool("matrix", false, "run full M0.4 benchmark matrix")
	outJSON := flag.String("out", "", "optional path to write JSON results")
	flag.Parse()

	rootDir := resolveRepoRoot()
	var results []runResult

	if *matrix {
		pops := []int{2, 6, 12}
		dayList := []int{1, 7, 30}
		for _, p := range pops {
			for _, d := range dayList {
				res, err := runCase(rootDir, "no_persistence", p, d, *seed, *stepSec)
				if err != nil {
					fmt.Fprintf(os.Stderr, "error p=%d d=%d: %v\n", p, d, err)
					os.Exit(1)
				}
				results = append(results, res)
				fmt.Printf("[%-22s] pop=%2d days=%2d elapsed=%8.1fms rtf=%7.1fx steps/s=%8.0f heap=%.2fMB rss=%.2fMB gc=%d events=%d inv=%d\n",
					res.Mode, res.Population, res.Days, res.ElapsedMs, res.RealtimeFactor, res.StepsPerSec,
					float64(res.HeapAllocBytes)/1048576.0, float64(res.PeakRSSBytes)/1048576.0, res.NumGC, res.TotalEvents, res.InvariantViolations)
			}
		}
		// Compare persistence modes on 12 agents, 7 days
		for _, m := range []string{"periodic_snapshot", "full_events"} {
			res, err := runCase(rootDir, m, 12, 7, *seed, *stepSec)
			if err != nil {
				fmt.Fprintf(os.Stderr, "error mode=%s: %v\n", m, err)
				os.Exit(1)
			}
			results = append(results, res)
			fmt.Printf("[%-22s] pop=%2d days=%2d elapsed=%8.1fms rtf=%7.1fx db=%.2fMB snap=%.1fms restore=%.1fms events=%d inv=%d\n",
				res.Mode, res.Population, res.Days, res.ElapsedMs, res.RealtimeFactor,
				float64(res.DBSizeBytes)/1048576.0, res.SnapshotWriteMs, res.RestoreMs, res.TotalEvents, res.InvariantViolations)
		}
	} else {
		res, err := runCase(rootDir, *mode, *pop, *days, *seed, *stepSec)
		if err != nil {
			fmt.Fprintf(os.Stderr, "mobilecheck failed: %v\n", err)
			os.Exit(1)
		}
		results = append(results, res)
		raw, _ := json.MarshalIndent(res, "", "  ")
		fmt.Println(string(raw))
	}

	if *outJSON != "" {
		if err := os.MkdirAll(filepath.Dir(*outJSON), 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "mkdir out: %v\n", err)
			os.Exit(1)
		}
		raw, _ := json.MarshalIndent(results, "", "  ")
		if err := os.WriteFile(*outJSON, raw, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "write out: %v\n", err)
			os.Exit(1)
		}
	}
}
