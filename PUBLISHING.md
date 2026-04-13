# Publishing Notes

This directory is the curated GitHub-ready subset of the working tree.

Included:

- application source under `cmd/`, `internal/`, and `scripts/`
- build and operator files: `Makefile`, `README.md`, `.env.example`, `.mcp.json.example`
- Claude guidance in `CLAUDE.md`

Intentionally excluded:

- local binaries
- research notes
- cloned reference repositories
- machine-specific config and runtime token files

Before pushing:

1. Copy `.mcp.json.example` to `.mcp.json` only for local use, not for commit
2. Set your own `SLACK_CLIENT_ID` in `.env` or your shell
3. Run `make ci`
