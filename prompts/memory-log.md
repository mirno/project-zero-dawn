# Memory Log

Use this file to preserve critical context across editor/chat sessions.

## 2026-02-21
- Initialized GAIA/HEPHAESTUS/HADES repo charter and skill routing.
- Added durable-memory rule: important context must be written under `prompts/`.
- Added a runnable Codex-oriented 3-agent workflow script and runbook docs.

## 2026-02-21 18:24:02Z
- Task: Demo the three-agent Codex workflow with durable prompts memory
- Decision: Ship
- Run Artifacts: prompts/runs/20260221-182402Z
- Next Action: Review follow-ups in `40-gaia-decision.md` and schedule owner assignments.

## 2026-02-21 18:24:08Z
- Task: Demo the three-agent Codex workflow with durable prompts memory
- Decision: Ship
- Run Artifacts: prompts/runs/20260221-182408Z
- Next Action: Review follow-ups in `40-gaia-decision.md` and schedule owner assignments.

## 2026-02-21 18:24:37Z
- Task: Create and demo GAIA/HEPHAESTUS/HADES workflow modeled after PAI v3.0 using Codex
- Decision: Ship
- Run Artifacts: prompts/runs/20260221-182437Z
- Next Action: Review follow-ups in `40-gaia-decision.md` and schedule owner assignments.

## 2026-02-21 18:30:00Z
- Added durable backlog file `TASKS.md` for active TODO tracking.
- Updated `AGENTS.md` to require task tracking in `TASKS.md` and memory in `prompts/memory-log.md`.
- Seeded initial TODOs: Nix flakes (25.11), Makefile recipes, TODO workflow definition, and API key injection strategy.

## 2026-02-21 18:45:00Z
- Added Codex port strategy mapping doc (`docs/codex-port-strategy.md`) from Claude runtime topics to Codex structures.
- Added language ADR (`docs/adr/0001-language-selection.md`) with Go as default and explicit exception criteria.
- Added Nix bootstrap (`flake.nix` on `nixos-25.11`, `.envrc`, `.env.example`) and a recipe-based `Makefile`.
- Updated `AGENTS.md` with ADR compliance checks and updated `TASKS.md` status.
- Added task-governance definition (`docs/task-workflow.md`) and moved completed backlog items to `Done`.

## 2026-02-21 18:58:50Z
- Task: Codex port verification run
- Decision: Ship
- Run Artifacts: prompts/runs/20260221-185850Z
- Next Action: Review follow-ups in `40-gaia-decision.md` and schedule owner assignments.

## 2026-02-21 19:12:00Z
- Added `codex-cli` runner mode to `scripts/run_three_agents.py`.
- Added pluggable local adapter `scripts/codex_cli_adapter.py` to decouple runner auth from `OPENAI_API_KEY`.
- Added `make run-codex-cli` and documentation for local CLI-hosted auth flow.

## 2026-02-21 19:17:36Z
- Task: Demo the three-agent Codex workflow
- Decision: Ship
- Run Artifacts: prompts/runs/20260221-191736Z
- Next Action: Review follow-ups in `40-gaia-decision.md` and schedule owner assignments.

## 2026-02-21 19:24:50Z
- Task: codex-cli mode e2e check
- Decision: Ship
- Run Artifacts: prompts/runs/20260221-192450Z
- Next Action: Review follow-ups in `40-gaia-decision.md` and schedule owner assignments.

## 2026-02-21 19:26:00Z
- Verified `codex-cli` mode end-to-end with a local stub command.
- Updated `make check` to compile both runner and adapter scripts.
- Updated `TASKS.md` to mark codex-cli runner capability done.

## 2026-02-21 19:33:02Z
- Task: Go runner rebuild verification
- Decision: Ship
- Run Artifacts: prompts/runs/20260221-193302Z
- Next Action: Review follow-ups in `40-gaia-decision.md` and schedule owner assignments.

## 2026-02-21 19:33:14Z
- Task: Go runner rebuild verification
- Decision: Ship
- Run Artifacts: prompts/runs/20260221-193314Z
- Next Action: Review follow-ups in `40-gaia-decision.md` and schedule owner assignments.

## 2026-02-21 19:33:14Z
- Task: Go codex-cli mode verification
- Decision: Ship
- Run Artifacts: prompts/runs/20260221-193314Z
- Next Action: Review follow-ups in `40-gaia-decision.md` and schedule owner assignments.

## 2026-02-21 19:33:53Z
- Task: collision check A
- Decision: Ship
- Run Artifacts: prompts/runs/20260221-193353Z
- Next Action: Review follow-ups in `40-gaia-decision.md` and schedule owner assignments.

## 2026-02-21 19:33:53Z
- Task: collision check B
- Decision: Ship
- Run Artifacts: prompts/runs/20260221-193353Z-01
- Next Action: Review follow-ups in `40-gaia-decision.md` and schedule owner assignments.

## 2026-02-21 19:33:57Z
- Task: Go codex-cli mode verification
- Decision: Ship
- Run Artifacts: prompts/runs/20260221-193357Z
- Next Action: Review follow-ups in `40-gaia-decision.md` and schedule owner assignments.

## 2026-02-21 19:34:29Z
- Added strategic framing doc `docs/three-golden-circles.md` (Why/What/How).
- Rebuilt orchestration runner in Go (`cmd/pzd-runner/main.go`) and switched Make/docs/config to Go runtime paths.
- Removed legacy Python runner/adapter files and fixed same-second run directory collision handling.

## 2026-02-22 11:51:20Z
- Implemented Go `runtime/events` hook bus skeleton (bus, command hooks, JSON config loader) with tests.
- Wired `cmd/pzd-runner/main.go` to emit lifecycle events and accept `PZD_EVENT_HOOK_CMD` / `PZD_EVENT_HOOKS_FILE`.
- Added `make events-smoke`, runtime event docs, and example hook config.
- Expanded agent model with APOLLO (docs/specs/TODO) and AETHER (conventional commit stewardship) in `AGENTS.md`.

## 2026-02-22 11:51:27Z
- Task: runtime event bus smoke
- Decision: Ship
- Run Artifacts: prompts/runs/20260222-115126Z
- Next Action: Review follow-ups in `40-gaia-decision.md` and schedule owner assignments.

## 2026-02-22 11:51:27Z
- Task: post-event-bus codex-cli verification
- Decision: Ship
- Run Artifacts: prompts/runs/20260222-115126Z-01
- Next Action: Review follow-ups in `40-gaia-decision.md` and schedule owner assignments.

## 2026-02-22 11:51:43Z
- Task: hook config smoke
- Decision: Ship
- Run Artifacts: prompts/runs/20260222-115143Z
- Next Action: Review follow-ups in `40-gaia-decision.md` and schedule owner assignments.

## 2026-02-22 11:52:15Z
- Task: final event bus verification
- Decision: Ship
- Run Artifacts: prompts/runs/20260222-115215Z
- Next Action: Review follow-ups in `40-gaia-decision.md` and schedule owner assignments.

## 2026-02-28 13:59:00Z
- Reviewed repo goal and aligned README with the implemented local-first Codex workflow.
- Fixed `.codex/rules/default.rules` for `codex-cli 0.102.0` by switching to `pattern` plus `allow`/`prompt`/`forbidden`.
- Documented repo-local skill wiring in `README.md`, `docs/codex-three-agent-runbook.md`, and `.codex/AGENTS.md`.
