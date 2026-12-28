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
# When LLMCAKE_HOME is unset, use this checkout's docker-data ledger (the one
# the Docker web app serves) if it exists, so MCP claims do not silently land
# in the OS config dir instead.
if [ -z "${LLMCAKE_HOME:-}" ] && [ -d "$root/docker-data" ]; then
  LLMCAKE_HOME="$root/docker-data"
  export LLMCAKE_HOME
fi
exec "$bin" mcp "$@"
