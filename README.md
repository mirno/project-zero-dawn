# Project Zero Dawn
Project Zero Dawn is a local-first Codex workflow for durable software delivery.
It uses a small named cast inspired by Horizon Zero Dawn, but the implemented goal is concrete:
- Run a repeatable `GAIA -> HEPHAESTUS -> HADES -> GAIA` delivery loop.
- Preserve plans, build evidence, risk reviews, and decisions on disk.
- Keep the core path repo-owned and runnable without a hosted orchestrator.

## What this repo is
- This is primarily a repo/editor-driven workflow.
- The core loop runs locally via the Go runner and prompt files in this repo.
- Optional external services are only needed for things like voice, async jobs, or other integrations.

## Agent Specializations
- Core cycle: `GAIA -> HEPHAESTUS -> HADES -> GAIA`
- Extended cycle: `GAIA -> HEPHAESTUS -> HADES -> APOLLO -> AETHER -> GAIA`
- HADES: auditing + testing
- APOLLO: specs/docs/TODO/memory curation
- AETHER: conventional commit stewardship

## Skill Wiring
- The authoritative repo charter is `AGENTS.md`.
- Repo-local skills are documented under `.agents/skills/`.
- Implemented skills today: `gaia-orchestrator`, `hephaestus-builder`, `hades-guardian`.
- APOLLO and AETHER are part of the workflow contract, but they are currently packet/prompt responsibilities rather than separate local skills.

## Codex Port Strategy
- Claude-specific runtime concepts are mapped to Codex-specific structures in:
  - `docs/codex-port-strategy.md`
- Strategic framing in Why/What/How format:
  - `docs/three-golden-circles.md`
- API key injection and secret handling strategy is documented in:
  - `docs/secrets-strategy.md`
- Runtime hook bus skeleton and usage:
  - `docs/runtime-events-hook-bus.md`
- Language-selection policy (Go default) is governed by:
  - `docs/adr/0001-language-selection.md`

## Development Environment (Nix + direnv)
This repo includes a Nix flake pinned to channel `nixos-25.11`.

1. Install `nix` and `direnv`.
2. Run `direnv allow`.
3. Copy `.env.example` to `.env` and set `OPENAI_API_KEY` for API runs.

## Make Recipes
Run `make help` to list all recipes.

Common commands:
- `make demo` (offline mock run)
- `make run-api` (real API run; requires `OPENAI_API_KEY`)
- `make run-codex-cli` (local codex-cli adapter mode; no API key required by runner)
- `make events-smoke` (event hook bus smoke run)
- `make strategy` (print Claude->Codex strategy)
- `make secrets` (print secret-injection guidance)
- `make check` (script + ADR checks)
- `make nix-check` (flake readability check if nix is installed)

## Three-Agent Codex Demo
This repo now includes a runnable GAIA -> HEPHAESTUS -> HADES -> GAIA cycle with durable run artifacts.

### 1) Offline demo (no API key)
```bash
go run ./cmd/pzd-runner --task "Demo the three-agent Codex workflow" --mode mock
```

### 2) Real API run (Codex/OpenAI model)
```bash
export OPENAI_API_KEY="your_key"
export PZD_MODEL="gpt-5"   # or another Codex-capable model available to your account
go run ./cmd/pzd-runner --task "Plan and review a secure auth refactor" --mode api
```

### 3) Local Codex CLI adapter mode (no OPENAI_API_KEY in runner)
```bash
export PZD_CODEX_CLI_COMMAND='your_codex_cli_command_here'
make run-codex-cli TASK="Plan and review a secure auth refactor"
```

Adapter contract:
- Runner executes `PZD_CODEX_CLI_COMMAND` with prompt on stdin by default.
- Optional: set `PZD_CODEX_ADAPTER_CMD` to use a JSON adapter command.

### Codex CLI note
- `.codex/rules/default.rules` is validated against `codex-cli 0.102.0`.
- Current rule syntax uses `prefix_rule(pattern = [...], decision = "...")`.
- Valid decisions used in this repo are `allow`, `prompt`, and `forbidden`.

### Output locations
- Prompt templates: `prompts/*-system.md`
- Durable memory: `prompts/memory-log.md`
- Run packets: `prompts/runs/<timestamp>/`

Because Zed chat history is not durable, important context should always be written into `prompts/`.

# References

Inspired by [PAI](https://github.com/danielmiessler/Personal_AI_Infrastructure/tree/main/Releases/v3.0).
[PAI youtube](https://www.youtube.com/watch?v=Le0DLrn7ta0)
[AI Assistant youtube](https://www.youtube.com/watch?v=iKwRWwabkEc)
[PAIv3](https://github.com/danielmiessler/Personal_AI_Infrastructure/tree/main/Releases/v3.0)
