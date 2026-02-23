# Codex Port Strategy (PAI v3.0 Concepts -> Codex Runtime)

## Objective
Rebuild the PAI-style operating model around Codex/OpenAI instead of Claude Code while preserving:
- Algorithm rigor (plan, constraints, execution, verification).
- Skill routing and reusable workflows.
- Durable memory and artifact-first operations.
- Security guardrails for command execution.

## Target Runtime Mode
- Primary mode: repo/editor local runtime.
- Optional mode: long-running service for notifications/voice/events.
- Control plane: `make` recipes + prompt contracts in-repo.

## Claude -> Codex Mapping
| Claude-Centric Concept | Codex-Centric Equivalent | Implementation in This Repo |
|---|---|---|
| Claude Code hooks | Local hook/event layer (shell wrapper, git hooks, file watchers) | Implemented skeleton in `runtime/events/`; runner emits lifecycle events |
| Slash commands | `make` recipes + task-specific prompts | `Makefile` targets (`demo`, `run-api`, `check`, `adr-check`) |
| Claude context files | Codex system prompt files and run-scoped packet artifacts | `prompts/*-system.md`, `prompts/runs/<timestamp>/` |
| Skills/workflows | Skill docs + routing policy in `AGENTS.md` | `.agents/skills/*`, `AGENTS.md` |
| Persistent memory folders/PRDs | Durable markdown logs + ADRs + task backlog | `prompts/memory-log.md`, `TASKS.md`, `docs/adr/` |
| Security validator hooks | Command policy rules + explicit run checks | `.codex/rules/default.rules`, `make check` |
| Installer/config wizard | Reproducible dev shell + env bootstrap | `flake.nix`, `.envrc`, `.env.example` |
| Voice/notification peripherals | Optional adapters behind config flags | Future work in `TASKS.md` |
| Claude-hosted auth context | Local codex-cli host auth boundary | `--mode codex-cli` + `PZD_CODEX_CLI_COMMAND` (optional adapter command) |

## Folder-Level Mapping (from provided `.claude` tree)
| Source (Claude) | Target (Codex Port) | Notes |
|---|---|---|
| `.claude/agents/*.md` | `prompts/*-system.md` + `docs/workflows/` | Keep role intent; reframe around packet contracts and repo tasks. |
| `.claude/hooks/*.hook.ts` | `runtime/events/` + `runtime/policy/` + `Makefile` recipes | Replace Claude hook lifecycle with local event bus and explicit recipes. |
| `.claude/MEMORY/` | `prompts/memory-log.md` + `prompts/runs/` | Preserve durable cross-session context and run artifacts. |
| `.claude/skills/` | `.agents/skills/` + domain docs under `docs/skills/` | Keep skills as reusable playbooks; route via `AGENTS.md`. |
| `.claude/settings.json` | `config/codex-runtime.example.yaml` + env vars | Use env-first model/API settings with optional YAML overlays. |
| `.claude/PAI-Install/` | `flake.nix` + `.envrc` + `Makefile` bootstrap | Prefer deterministic Nix shell over host-mutating installer scripts. |
| `.claude/VoiceServer/` | `services/voice/` (optional, future) | Keep out of core path until base runtime is stable. |
| `.claude/CLAUDE.md` | `AGENTS.md` | Keep governance in one repo-local charter file. |

## Codex-Conform Structures
### 1) Packet Contracts (authoritative interface)
- GAIA plan packet
- HEPHAESTUS build packet
- HADES risk packet
- GAIA decision packet

These are enforced by role prompts under `prompts/` and serialized per run.

### 2) Prompt Topology
- System prompts define role invariants.
- User payload carries task + upstream packets.
- Output is artifact-first (saved before further routing).

### 3) Execution Strategy
- Single-threaded deterministic cycle for baseline reliability.
- Optional future parallelism for subtasks after guardrails are proven.
- Verify each stage with explicit command evidence.

### 4) State Strategy
- Durable memory: `prompts/memory-log.md`.
- Durable backlog: `TASKS.md`.
- Durable decisions/packets: `prompts/runs/`.

### 5) Security Strategy
- Default deny for destructive commands unless explicitly approved.
- Environment-based API key injection by default.
- Team secret sharing through `sops` + `age` as escalation path.
- Allow local CLI-hosted auth path (`codex-cli` mode) when API key injection should be avoided in orchestrator code.

## Rebuild Phases
1. Foundation
- Prompt contracts, backlog, memory, basic runner.

2. Portability
- Nix flake dev shell, `.envrc`, Make recipes.

3. Guardrails
- ADR-gated language policy, command policy checks, smoke tests.

4. Expansion
- Event bus, optional voice/notification adapters, richer skill routing.

## Acceptance Criteria for This Strategy
- A contributor can run `make demo` without external services.
- A contributor can run `make run-api` with `OPENAI_API_KEY`.
- Language choices are governed by ADR and checked through process.
- Core artifacts persist independent of editor chat history.
