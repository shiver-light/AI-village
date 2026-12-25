# Known Limitations & Deferred Scope

1. **Occupation-Specific Goal Actions**: `configs/ten_strangers_baseline.yaml` preserves occupation and goal metadata (`摄影师`, `软件工程师`, etc.), while `Work`/`Farm`/`Fish` currently map to shared workplace routines; specialized skill/goal planning is deferred to Phase 3.6 & Phase 3.8.
2. **AST Zero-Reference Fields**: 473 struct fields in `property_registry.json` had 0 direct AST selector references (primarily config/DTO subfields or fine-grained sub-indices in Phase 3.5B/C modules not yet consumed by top-level `behavior.EvaluateCandidates`).
3. **10-Year Multi-Year Run**: A 365-day 10-agent run at `900s`/step takes `79.4s` (`4.60 sim-days/s`); a 10-year run at the same step size is estimated at `~13.2` minutes and was not executed in full during this session.
4. **Godot Interactive UI**: Verified headless startup (`Godot Engine v4.8.stable.official.6b1d9928d`, exit code 0); interactive visual inspection of the `"心理观察"` tab requires launching the live server + Godot window.
