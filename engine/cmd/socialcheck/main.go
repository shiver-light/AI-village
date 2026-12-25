// Run from engine. One cumulative JSON record per seed and checkpoint.
package main

import (
	"encoding/json"
	"flag"
	"os"

	"between-mountains/engine/internal/app"
	"between-mountains/engine/internal/config"
	"between-mountains/engine/internal/event"
)

func main() {
	seed := flag.Int64("seed", 35104, "first seed")
	count := flag.Int("count", 1, "consecutive seeds")
	days := flag.Int("days", 365, "simulation days")
	step := flag.Int("step", 300, "seconds per tick, divisor of 86400")
	flag.Parse()
	if *step <= 0 || *step >= 600 || 86400%*step != 0 || *days <= 0 || *count <= 0 {
		panic("invalid simulation parameters")
	}
	for i := 0; i < *count; i++ {
		cfg, err := config.LoadAll("..")
		if err != nil {
			panic(err)
		}
		cfg.World.World.Seed = *seed + int64(i)
		e, err := app.NewEngine(cfg, nil, true)
		if err != nil {
			panic(err)
		}
		counts := map[string]int{}
		e.Bus.Subscribe(func(ev event.Event) {
			switch ev.EventType {
			case event.ConflictStarted, event.PromiseBroken, event.ConversationEnded, event.InvitationRejected:
				counts[string(ev.EventType)]++
			}
			if stage, ok := ev.Payload["courtship_stage"].(string); ok {
				counts[stage]++
			}
		})
		for day := 1; day <= *days; day++ {
			for t := 0; t < 86400; t += *step {
				e.StepSim(float64(*step))
			}
			if day != 30 && day != 90 && day != *days {
				continue
			}
			var neg, sat, n int
			var aff, rom, interest float64
			for _, a := range e.AgentOrder {
				for _, b := range e.AgentOrder {
					if a == b {
						continue
					}
					r, _ := e.RelMgr.Get(a, b)
					n++
					aff += r.Affection
					if r.Affection < 0 {
						neg++
					}
					if r.Affection >= 90 {
						sat++
					}
					if s, ok := e.AttrGraph.GetAttraction(a, b); ok && s.Dimensions["Romantic"] != nil {
						rom = max(rom, s.Dimensions["Romantic"].Current)
					}
					if s, ok := e.Courtship.GetState(a, b); ok {
						interest = max(interest, s.Motivation.RomanticInterest)
					}
				}
			}
			if err := json.NewEncoder(os.Stdout).Encode(map[string]any{"seed": e.Seed, "day": day, "step": *step, "pairs": n, "mean": aff / float64(n), "negative": neg, "saturated": sat, "max_romantic": rom, "max_interest": interest, "events": counts, "courtship": e.Courtship.Stats()}); err != nil {
				panic(err)
			}
		}
	}
}
