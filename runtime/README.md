# Runtime Scaffold

This folder hosts Codex runtime components that replace Claude-specific hooks.

Implemented:
- `runtime/events/` for local hook/event bus, command hooks, and config-based hook registration.

Planned next subcomponents:
- `runtime/policy/` for command validation and confirmations.
- `runtime/adapters/` for optional integrations (voice/notifications).

Track implementation tasks in `TASKS.md`.
