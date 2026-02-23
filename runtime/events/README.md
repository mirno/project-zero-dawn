# Runtime Events Hook Bus (Go Skeleton)

This package provides a local hook bus used to replace Claude-specific hook lifecycles.

## Components
- `Bus`: in-process publish/subscribe event dispatch.
- `CommandHook`: execute shell commands for events (event JSON on stdin).
- `HookConfig`: load JSON hook specs and register them.

## Emitted by runner
`cmd/pzd-runner/main.go` emits:
- `run.started`
- `packet.plan.written`
- `packet.build.written`
- `packet.risk.written`
- `packet.decision.written`
- `run.completed`

## Runtime controls
- `PZD_EVENT_HOOK_CMD`: one command hook subscribed to all events.
- `PZD_EVENT_HOOKS_FILE`: JSON hook config path (relative to repo root or absolute).

## Example
```bash
export PZD_EVENT_HOOK_CMD='cat > /tmp/pzd-event.json'
make demo TASK="event bus smoke"
```
