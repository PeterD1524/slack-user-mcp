#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BINARY="$ROOT_DIR/bin/slack-mcp"

if [[ -x "$BINARY" ]]; then
  exec "$BINARY"
fi

exec go run "$ROOT_DIR/cmd/slack-mcp"
