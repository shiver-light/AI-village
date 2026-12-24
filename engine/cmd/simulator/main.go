package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/experiment"
	"between-mountains/engine/internal/storage"
	"between-mountains/engine/internal/transport"
)

func main() {
	rootFlag := flag.String("root", "", "Project root directory (auto-detected if empty)")
	headless := flag.Bool("headless", false, "Run fast headless simulation without HTTP/WS server")
	days := flag.Int("days", 1, "Number of world days to simulate in headless mode")
	stats := flag.Bool("stats", true, "Print simulation statistics in headless mode")
	newWorld := flag.Bool("new-world", false, "Initialize a fresh world instead of restoring from SQLite")
	seedFlag := flag.Int64("seed", 0, "Override random seed (0 = use world.yaml seed)")
	reportDir := flag.String("report-dir", "", "Directory to write CSV/JSON social experiment reports")
	psychExp := flag.Bool("psych-experiment", false, "Run Phase 3.5A Psychology Lab controlled experiments")
	scenario := flag.String("scenario", "", "Specific psychology experiment scenario (empty = all)")
	samples := flag.Int("samples", 100, "Paired sample count per group in psychology experiments")
	psychFlag := flag.Bool("psychology", true, "Enable Phase 3.5A psychology engine")
	flag.Parse()

	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	rootDir := *rootFlag
	if rootDir == "" {
		rootDir = detectRootDir()
	}

	cfg, err := config.LoadAll(rootDir)
	if err != nil {
		slog.Error("failed to load config", "err", err)
		os.Exit(1)
	}
	if *seedFlag != 0 {
		cfg.World.World.Seed = *seedFlag
	}
	if !*psychFlag {
		cfg.Psychology.Psychology.Enabled = false
	}

	if *psychExp {
		outDir := *reportDir
		if outDir == "" {
			outDir = filepath.Join(rootDir, "reports", "psychology", fmt.Sprintf("run-%d", time.Now().Unix()))
		}
		reps, err := experiment.RunAllPsychologyExperiments(cfg, outDir, *scenario, *samples, *seedFlag)
		if err != nil {
			slog.Error("psychology experiment failed", "err", err)
			os.Exit(1)
		}
		slog.Info("psychology experiments completed", "scenarios", len(reps), "samples", *samples, "out_dir", outDir)
		return
	}

	var store *storage.SQLiteStore
	if !*headless {
		dbPath := cfg.World.Storage.Path
		if !filepath.IsAbs(dbPath) {
			dbPath = filepath.Join(rootDir, dbPath)
		}
		store, err = storage.OpenSQLite(dbPath)
		if err != nil {
			slog.Error("failed to open sqlite", "err", err)
			os.Exit(1)
		}
		defer store.Close()
	}

	eng, err := app.NewEngine(cfg, store, *newWorld)
	if err != nil {
		slog.Error("failed to initialize engine", "err", err)
		os.Exit(1)
	}

	if *headless {
		start := time.Now()
		if *reportDir != "" {
			rep, err := eng.RunSocialExperiment(*days, *reportDir)
			if err != nil {
				slog.Error("experiment failed", "err", err)
				os.Exit(1)
			}
			elapsed := time.Since(start)
			if *stats {
				out, _ := json.MarshalIndent(rep, "", "  ")
				fmt.Println(string(out))
			}
			slog.Info("social experiment completed", "days", *days, "seed", eng.Seed, "elapsed", elapsed.String(), "report_dir", *reportDir)
			return
		}
		rep := eng.RunHeadlessDays(*days)
		elapsed := time.Since(start)
		if *stats {
			out, _ := json.MarshalIndent(rep, "", "  ")
			fmt.Println(string(out))
		}
		slog.Info("headless simulation completed",
			"days", *days,
			"elapsed", elapsed.String(),
			"total_events", rep.TotalEvents,
			"path_failures", rep.PathFailures,
			"out_of_bounds", rep.OutOfBounds,
			"on_water_or_wall", rep.OnWaterOrWall,
		)
		return
	}

	srv := transport.NewServer(eng)
	addr := fmt.Sprintf("%s:%d", cfg.World.Server.Host, cfg.World.Server.Port)
	httpSrv := &http.Server{
		Addr:    addr,
		Handler: srv.Handler(),
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Simulation tick loop (10 Hz default)
	tickDur := time.Second / time.Duration(cfg.World.Clock.TickRate)
	go func() {
		ticker := time.NewTicker(tickDur)
		defer ticker.Stop()
		last := time.Now()
		syncCounter := 0
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				dt := now.Sub(last).Seconds()
				last = now
				eng.StepReal(dt)
				syncCounter++
				if syncCounter >= 5 { // ~2 Hz state sync
					srv.BroadcastTimeAndAgents()
					syncCounter = 0
				}
			}
		}
	}()

	go func() {
		slog.Info("Between Mountains Go Engine listening", "addr", addr, "world", cfg.World.World.Name, "population", len(eng.Agents))
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("http server error", "err", err)
			stop()
		}
	}()

	<-ctx.Done()
	slog.Info("shutting down engine, saving world snapshot...")
	if err := eng.SaveSnapshot(); err != nil {
		slog.Error("failed to save final snapshot", "err", err)
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)
	slog.Info("engine stopped cleanly")
}

func detectRootDir() string {
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	cur := wd
	for i := 0; i < 4; i++ {
		if _, err := os.Stat(filepath.Join(cur, "configs", "world.yaml")); err == nil {
			return cur
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	return wd
}
