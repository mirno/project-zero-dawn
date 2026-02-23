# Runtime Events Hook Bus

## Purpose
Provide a local event/hook backbone (Go) that can replace Claude-specific hook plumbing.

## Event Source
`cmd/pzd-runner/main.go` publishes lifecycle events during packet generation.

## Event Types
- `run.started`
- `packet.plan.written`
- `packet.build.written`
- `packet.risk.written`
- `packet.decision.written`
- `run.completed`

## Hook Registration Options
1. Single command hook:
```bash
export PZD_EVENT_HOOK_CMD='cat > /tmp/pzd-last-event.json'
make demo TASK="event hook test"
```

2. Config file with multiple hooks:
```bash
export PZD_EVENT_HOOKS_FILE=runtime/events/hooks.example.json
make demo TASK="event config test"
```

## Notes
- Hook failures are reported as warnings and do not fail the main run.
- This is an initial skeleton; richer event sources (git/fs/shell) remain open backlog items.
