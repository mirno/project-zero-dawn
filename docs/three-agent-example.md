# Three-Agent Example (GAIA, HEPHAESTUS, HADES)

## Scenario
Goal: Add a new CLI command `status` that reports current git branch and clean/dirty state.

## 1) GAIA Plan Packet
- Objective: Add `status` command for quick repo health checks.
- Scope In: CLI parser update, command handler, output tests.
- Scope Out: Remote status, network calls, CI integration.
- Constraints: Must work offline; no destructive git actions.
- Acceptance Tests:
  - `project status` prints branch name.
  - `project status` prints clean/dirty state.
- Risk Watchlist:
  - Shell command error handling.
  - Cross-platform git availability.

## 2) HEPHAESTUS Build Packet
- Files Changed:
  - `src/cli.ts`
  - `src/commands/status.ts`
  - `tests/status.test.ts`
- Implementation Notes:
  - Added parser route and status handler.
  - Gracefully handles missing git binary.
- Verification Commands:
  - `npm test -- status`
- Verification Results:
  - 4 passed, 0 failed.
- Limitations:
  - Detached HEAD message is generic.

## 3) HADES Risk Packet
- Gate: `PASS-WITH-CONDITIONS`
- High Findings:
  - Missing timeout for spawned git process could hang in edge cases.
- Medium Findings:
  - Detached HEAD behavior not explicitly tested.
- Required Mitigations:
  - Add process timeout and error-path test.

## 4) GAIA Decision Packet
- Decision: `Revise`
- Reasoning: One high-severity reliability issue remains.
- Follow-ups:
  - Add timeout guard and dedicated tests.
- Owners/Deadlines:
  - HEPHAESTUS, same iteration.
