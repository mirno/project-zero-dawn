# Codex Three-Agent Runbook

## Objective
Run a local delivery loop that mirrors the PAI-style orchestration pattern:
`GAIA -> HEPHAESTUS -> HADES -> GAIA`.

## Architecture
- Repo-owned prompts define each role:
  - `prompts/gaia-plan-system.md`
  - `prompts/hephaestus-build-system.md`
  - `prompts/hades-risk-system.md`
  - `prompts/gaia-decision-system.md`
- `cmd/pzd-runner/main.go` executes the sequence.
- Every run writes packet artifacts to `prompts/runs/<timestamp>/`.
- Durable project memory is appended to `prompts/memory-log.md`.
- Runner emits lifecycle events into `runtime/events` hook bus (optional command/config hooks).

This means the core workflow is repo/editor based. A hosted service is optional, not required.

## Run Commands
Preferred entrypoint is `make`:

```bash
make demo
```

### Offline
```bash
go run ./cmd/pzd-runner --task "Demo the three-agent Codex workflow" --mode mock
```

### API-backed
```bash
export OPENAI_API_KEY="your_key"
export PZD_MODEL="gpt-5"
go run ./cmd/pzd-runner --task "Plan and review a secure auth refactor" --mode api
```

Equivalent make target:
```bash
OPENAI_API_KEY=your_key make run-api TASK="Plan and review a secure auth refactor"
```

### Local codex-cli adapter (no OPENAI_API_KEY in runner)
```bash
export PZD_CODEX_CLI_COMMAND='your_codex_cli_command_here'
make run-codex-cli TASK="Plan and review a secure auth refactor"
```

Adapter files:
- Default path: `PZD_CODEX_CLI_COMMAND` executes directly with prompt stdin
- Optional adapter: `PZD_CODEX_ADAPTER_CMD` or `--adapter-cmd`

## Local Codex Notes
- Repo charter: `AGENTS.md`
- Repo-local skills: `.agents/skills/`
- Command rules: `.codex/rules/default.rules`
- For `codex-cli 0.102.0`, the rules file must use `pattern` and decisions like `allow`, `prompt`, and `forbidden`.

## Demo Checklist
- Command exits successfully.
- Four packet files are created:
  - `10-gaia-plan.md`
  - `20-hephaestus-build.md`
  - `30-hades-risk.md`
  - `40-gaia-decision.md`
- `prompts/memory-log.md` contains a new entry for the run.
- Optional: `make events-smoke` confirms event hook bus wiring.
