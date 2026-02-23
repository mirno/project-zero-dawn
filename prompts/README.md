# Prompts and Durable Memory

Zed does not retain full chat history reliably. Treat this folder as durable project memory.

## What belongs here
- Role prompts for the active agents (`GAIA`, `HEPHAESTUS`, `HADES`).
- Role prompts for specialist agents (`APOLLO`, `AETHER`) when extended cycle is used.
- Important decisions, constraints, and follow-ups in `memory-log.md`.
- Timestamped run artifacts in `runs/`.

## Operating rule
After each meaningful iteration, append a short entry to `memory-log.md` with:
- Date/time
- What changed
- Open risks
- Next action
