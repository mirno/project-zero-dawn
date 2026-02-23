# ADR 0001: Implementation Language Selection

- Status: Accepted
- Date: 2026-02-21
- Decision Owner: GAIA

## Context
Project Zero Dawn needs one default implementation language for runtime components while still allowing targeted exceptions.

Candidate languages:
- Go
- Python
- TypeScript

## Decision
Default to Go for new runtime and service components.

Go is the default unless a specific exception criterion below is met.

## Exception Criteria
Use Python only when all are true:
- The task is primarily data/ML scripting, notebook-like exploration, or quick automation.
- There is no long-lived service boundary required.
- Rewriting in Go would add clear schedule risk without reliability gain.

Use TypeScript only when all are true:
- The target is Node/Bun-native integration where JS ecosystem fit is dominant.
- Existing code or toolchain integration would be materially simpler in TypeScript.
- The component is not latency/footprint critical in a way Go would materially improve.

## Required Process Check
Before implementing any new component, include a short language selection note:
- Which language is chosen.
- Why default Go does or does not apply.
- Which exception criterion is invoked if not Go.

This check is enforced by project process in `AGENTS.md` and validated via `make adr-check`.

## Consequences
- Improves consistency and operational simplicity by converging on Go.
- Keeps Python/TypeScript available for constrained, explicit cases.
- Reduces implicit language drift in the repository.
