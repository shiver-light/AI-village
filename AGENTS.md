# AGENTS.md — Between Mountains (山间) Development Constraints

This file defines the long-term architectural and engineering constraints for all development on **Between Mountains (山间 / between-mountains)**.

## 1. Project Goal & Positioning
- **Between Mountains (山间)** is a local macOS AI social simulation system set in a quiet, relatively isolated mountain village with 12 autonomous residents.
- Stories and social phenomena (friendship, romance, rivalry, jealousy, trust, betrayal) must emerge from real simulated events—never from hardcoded scripts, predetermined plots, or forced relationship outcomes.
- Current scope: macOS local development and experimentation (Phases 0–2 implemented; Phases 3–7 designed and interfaced).

## 2. Architecture
Three decoupled modules:
1. **Go World Engine (`engine/`)**: Authoritative simulation, clock, map, pathfinding, Utility AI, event bus, SQLite persistence, HTTP & WebSocket server.
2. **Godot 4 Renderer (`renderer/`)**: 2.5D isometric visualization, procedural/hand-drawn art, animations, shaders, camera, and observer UI.
3. **Cloud LLM Provider (`engine/internal/llm/`)**: OpenAI-compatible async intent proposal (optional; world runs fully without API keys).

## 3. Authority & Boundaries
- **Go is the single source of truth** for all world state, positions, time, needs, emotions, actions, and events.
- **Godot contains no core social simulation logic** and never directly mutates authoritative world state.
- **LLMs never directly modify world state**, database records, coordinates, or other agents' mental states. LLMs only propose structured action intents; Go validates preconditions and executes.
- AI requests must never block the world main loop; rendering must never depend on LLM latency.
- All local services bind to `127.0.0.1` by default; all data is stored locally.

## 4. Security & Secrets
- **Never commit API keys or `.env` files to Git.** Use environment variables (`DASHSCOPE_API_KEY`, `DEEPSEEK_API_KEY`, `OPENAI_API_KEY`) and `.env.example`.
- Never log full API keys. Godot must never read API keys.

## 5. Configuration & Determinism
- Prefer externalizing numerical parameters into `configs/` (`world.yaml`, `characters.yaml`, `behaviors.yaml`, `llm.yaml`, `map.json`).
- **Rule-based (no-AI) mode must always run independently** without any API key.
- **Deterministic reproducibility** under a fixed random seed (`20261224` by default) must be preserved for rule-based simulation.

## 6. Code Quality & Modularity
- Keep module boundaries clean (`clock`, `world`, `agent`, `needs`, `emotion`, `personality`, `behavior`, `pathfinding`, `event`, `storage`, `transport`, `llm`, `relationship`, `memory`).
- Avoid over-abstraction or empty placeholder packages without real purpose.
- Do not fabricate social evolution via hardcoded storylines.
- Do not build mobile (iOS/Android) or web apps unless explicitly requested.

## 7. Verification, Protocol & Persistence Discipline
- Run relevant tests (`go test ./...`, `go test -race ./...`, `go vet ./...`, and Godot checks) on every change.
- Any change to the WebSocket/HTTP protocol must update `docs/PROTOCOL.md`.
- Any SQLite schema change must maintain migration compatibility and never auto-wipe existing worlds on startup.
- Update `docs/ROADMAP.md` at the end of each phase, clearly distinguishing implemented features from future plans.
- **Commit after every verified modification**: After completing and verifying any code, config, or documentation change, create a clean Git commit with a clear message (never commit `.env`, API keys, or local runtime databases).
