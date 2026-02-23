# API Key and Secret Injection Strategy

## Decision
Use environment variables as the default local mechanism.

Note:
- `api` mode requires `OPENAI_API_KEY`.
- `codex-cli` mode can avoid direct API key handling in this runner and defer auth to the local Codex CLI host.

Primary variable:
- `OPENAI_API_KEY`

Secondary runtime variables:
- `PZD_MODEL`
- `OPENAI_RESPONSES_URL` (optional override)

## Local Development (Default)
1. Copy `.env.example` to `.env`.
2. Set `OPENAI_API_KEY` in `.env`.
3. Use `direnv allow` so `.envrc` loads the flake and environment.

This keeps secrets out of tracked files and works with shell-native tooling.

For local codex-cli mode:
- Set `PZD_CODEX_CLI_COMMAND` to your one-shot Codex command.
- Optionally set `PZD_CODEX_ADAPTER_CMD` to a custom adapter.

## Team/Shared Environments (Escalation Path)
Use `sops` + `age` for encrypted secret files and controlled decryption.

Recommended pattern:
- Store encrypted secrets in repo (for example: `secrets/dev.enc.env`).
- Decrypt only in trusted environments.
- Export runtime env vars before running `make run-api`.

## Guardrails
- Never commit `.env`.
- Prefer least-privilege API keys.
- Rotate keys immediately after accidental exposure.
