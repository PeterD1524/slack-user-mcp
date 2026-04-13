# slack-user-mcp

`slack-user-mcp` is a Go-based Slack MCP server and CLI built for user-parity Slack workflows:

- permalink-first reads and writes
- Slack Connect read/write
- private file and image download
- huddle, canvas, and transcript support
- MCP tools for Claude Code plus a matching operator CLI

## Status

This repository is ready to publish.

Current module path:

`github.com/PeterD1524/slack-user-mcp`

## Components

- `slack-mcp`: the MCP server entrypoint
- `slackctl`: the CLI for auth, health checks, and direct Slack operations

## Production baseline

1. Build binaries instead of relying on `go run`
2. Use PKCE with `https://localhost:8787/oauth/callback`
3. Keep writes gated with `SLACK_MCP_ENABLE_WRITE=false` by default
4. Prefer `SLACK_MCP_WRITE_MODE=confirm` or channel allow/deny rules
5. Prefer keychain token storage over plain file storage

## Build

```bash
make build
```

Binaries are written to `./bin/slack-mcp` and `./bin/slackctl`.

To install locally:

```bash
make install-local
```

For CI-style verification:

```bash
make ci
```

## Configure

Start from [.env.example](./.env.example).

Minimum environment for the current PKCE login flow:

```bash
export SLACK_CLIENT_ID='your-slack-client-id'
export SLACK_OAUTH_USE_PKCE=true
export SLACK_REDIRECT_URL='https://localhost:8787/oauth/callback'
export SLACK_MCP_ENABLE_WRITE=false
```

Optional hardening:

```bash
export SLACK_MCP_WRITE_MODE=confirm
export SLACK_MCP_WRITE_ALLOWLIST='C01234567,C08999999'
export SLACK_MCP_LOG_FORMAT=json
```

## Authenticate

Run:

```bash
./bin/slackctl login
```

Then verify:

```bash
./bin/slackctl doctor
./bin/slackctl ready
```

`doctor` prints full status and warnings. `ready` exits non-zero if the server does not currently have a working Slack token.

## Claude Code

This repo already includes project MCP wiring in [.mcp.json](./.mcp.json). For a production-like local setup, build first and let the wrapper script use the binary:

```bash
make build
cp .mcp.json.example .mcp.json
claude --mcp-config .mcp.json --strict-mcp-config
```

The launcher at [scripts/run-slack-mcp.sh](./scripts/run-slack-mcp.sh) prefers `./bin/slack-mcp` and falls back to `go run` only if the binary is missing.

## Repository Layout

- `cmd/slack-mcp`: MCP server entrypoint
- `cmd/slackctl`: operator CLI
- `internal/auth`: OAuth, PKCE, and token storage
- `internal/service`: Slack domain logic
- `internal/mcp`: MCP tool and resource registration
- `scripts/run-slack-mcp.sh`: binary-first local launcher

## Writes

Global controls:

- `SLACK_MCP_ENABLE_WRITE=false|true`
- `SLACK_MCP_WRITE_MODE=off|confirm|on`
- `SLACK_MCP_WRITE_ALLOWLIST=...`
- `SLACK_MCP_WRITE_DENYLIST=...`

Recommended production default:

```bash
export SLACK_MCP_ENABLE_WRITE=true
export SLACK_MCP_WRITE_MODE=confirm
```

## Logging

Supported settings:

- `SLACK_MCP_LOG_LEVEL=debug|info|warn|error`
- `SLACK_MCP_LOG_FORMAT=text|json`

## Token storage

Preferred backend:

- OS keychain via `SLACK_MCP_TOKEN_STORE=keychain`

Fallback backend:

- file storage under `~/.config/slack-user-mcp/token.json`

If the current desktop session does not expose a working keychain provider, `slack-user-mcp` falls back to the file store and reports that in `slackctl doctor`.

## Verification

Current repository checks:

```bash
make fmt
make test
make build
```

## Publishing

See [PUBLISHING.md](./PUBLISHING.md) for the GitHub push checklist and owner-only decisions.
