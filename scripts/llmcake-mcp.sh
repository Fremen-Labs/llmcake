#!/bin/sh
# stdio MCP entry. Finds this checkout, builds bin/llmcake if needed, then runs mcp.
set -eu
root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
bin="$root/bin/llmcake"
if [ ! -x "$bin" ]; then
  mkdir -p "$root/bin"
  (
    cd "$root"
    GOTOOLCHAIN=go1.27.5 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/llmcake ./cmd/llmcake
  )
fi
exec "$bin" mcp "$@"
