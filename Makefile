SHELL := /usr/bin/env bash
.DEFAULT_GOAL := help

TASK ?= Demo the three-agent Codex workflow
GO_ENV := GOCACHE=/tmp/pzd-go-cache GOMODCACHE=/tmp/pzd-go-modcache
RUNNER := $(GO_ENV) go run ./cmd/pzd-runner
ADR_FILE := docs/adr/0001-language-selection.md

.PHONY: help demo run-api run-codex-cli events-smoke strategy secrets tasks memory-tail check adr-check nix-check

help: ## Show available recipes
	@awk 'BEGIN {FS = ":.*## "}; /^[a-zA-Z0-9_.-]+:.*## / {printf "%-14s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

demo: ## Run GAIA->HEPHAESTUS->HADES demo in mock mode
	@$(RUNNER) --task "$(TASK)" --mode mock

run-api: ## Run GAIA->HEPHAESTUS->HADES using OpenAI API mode
	@: "$${OPENAI_API_KEY:?Set OPENAI_API_KEY first (see docs/secrets-strategy.md)}"
	@$(RUNNER) --task "$(TASK)" --mode api

run-codex-cli: ## Run using local codex-cli adapter (no OPENAI_API_KEY requirement in runner)
	@$(RUNNER) --task "$(TASK)" --mode codex-cli

events-smoke: ## Run demo with event hook bus enabled (writes last event JSON to /tmp)
	@out="/tmp/pzd-last-event-$$(date +%s).json"; \
	PZD_EVENT_HOOK_CMD="$${PZD_EVENT_HOOK_CMD:-cat > $$out}" $(RUNNER) --task "$(TASK)" --mode mock >/tmp/pzd-events-smoke.out; \
	echo "Event smoke complete. Last event file: $$out"; \
	echo "Summary:"; sed -n '1,8p' /tmp/pzd-events-smoke.out

strategy: ## Print Claude->Codex rebuild strategy
	@sed -n '1,240p' docs/codex-port-strategy.md

secrets: ## Print secret injection strategy
	@sed -n '1,220p' docs/secrets-strategy.md

tasks: ## Print durable TODO backlog
	@sed -n '1,220p' TASKS.md

memory-tail: ## Show latest memory log entries
	@tail -n 40 prompts/memory-log.md

adr-check: ## Validate ADR and AGENTS policy linkage
	@test -f "$(ADR_FILE)"
	@rg -q "ADR Compliance" AGENTS.md
	@rg -q "0001-language-selection.md" AGENTS.md
	@echo "ADR checks passed."

check: ## Run local checks
	@$(GO_ENV) go test ./...
	@$(MAKE) adr-check
	@echo "All checks passed."

nix-check: ## Verify flake is readable (requires nix)
	@command -v nix >/dev/null 2>&1 || (echo "nix is not installed"; exit 1)
	@nix flake show --no-write-lock-file "path:$$(pwd)"
