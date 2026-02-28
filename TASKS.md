# Project Task Backlog

Use this file as the durable TODO list for Project Zero Dawn.

## Open
- [ ] Add automated smoke checks for `make demo` in CI.
- [ ] Expand event sources beyond runner lifecycle packets (git/file/shell watchers).
- [ ] Wire APOLLO and AETHER packet generation into automated handoff flow.

## Done
- [x] 2026-02-28: Fix `.codex/rules/default.rules` for `codex-cli 0.102.0` and clarify repo skill wiring in docs.
- [x] 2026-02-22: Implement Go runtime/events hook bus skeleton with command hooks and config loader.
- [x] 2026-02-22: Expand agent governance with APOLLO (docs/specs/TODO) and AETHER (conventional commit stewardship).
- [x] 2026-02-21: Document strategic framing with three golden circles (`docs/three-golden-circles.md`).
- [x] 2026-02-21: Rebuild orchestrator in Go (`cmd/pzd-runner/main.go`) and keep `mock`/`api`/`codex-cli` modes.
- [x] 2026-02-21: Add `codex-cli` runner mode with local command/auth boundary (`PZD_CODEX_CLI_COMMAND`, `make run-codex-cli`).
- [x] 2026-02-21: Define TODO maintenance workflow (`docs/task-workflow.md`).
- [x] 2026-02-21: Adopt Nix Flakes using channel `nixos-25.11` (`flake.nix`, `.envrc`).
- [x] 2026-02-21: Add `Makefile` recipes for demo, API run, checks, strategy, and ADR validation.
- [x] 2026-02-21: Define API key injection strategy with default env vars and `sops`+`age` escalation path (`docs/secrets-strategy.md`).
- [x] 2026-02-21: Add language ADR with Go default and explicit exception criteria (`docs/adr/0001-language-selection.md`).

## Notes
- Keep this list concise and action-oriented.
- Move completed items to a `Done` section with date stamps.
