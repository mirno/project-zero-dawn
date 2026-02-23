# Three Golden Circles

## Why We Build This
- To run a durable, local-first AI delivery system that survives editor/chat resets.
- To preserve PAI-style operating rigor (plan, build, audit, decision) without Claude-specific lock-in.
- To standardize how work is executed, verified, and remembered across sessions.

## What We Built
- A Codex-native 3-agent workflow: `GAIA -> HEPHAESTUS -> HADES -> GAIA`.
- Extended specialist cycle when needed: `GAIA -> HEPHAESTUS -> HADES -> APOLLO -> AETHER -> GAIA`.
- Durable artifacts:
  - Role prompts in `prompts/*-system.md`
  - Run packets in `prompts/runs/<timestamp>/`
  - Memory trail in `prompts/memory-log.md`
  - Backlog in `TASKS.md`
- A Go runner (`cmd/pzd-runner/main.go`) with three modes:
  - `mock` (offline deterministic demo)
  - `api` (OpenAI Responses API)
  - `codex-cli` (local CLI-hosted auth boundary)
- Reproducible developer environment:
  - `flake.nix` (`nixos-25.11`)
  - `.envrc`
  - `Makefile` recipes

## How To Use This
1. Enter environment:
   - `direnv allow`
2. Run offline demo:
   - `make demo`
3. Run with API mode:
   - set `OPENAI_API_KEY`
   - `make run-api TASK="your task"`
4. Run with local CLI-hosted auth:
   - set `PZD_CODEX_CLI_COMMAND`
   - `make run-codex-cli TASK="your task"`
5. Validate guardrails:
   - `make check`
6. Track continuity:
   - Update `TASKS.md`
   - Append decisions/evidence in `prompts/memory-log.md`
