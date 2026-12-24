#!/bin/sh
# Point this checkout's MCP configs at scripts/llmcake-mcp.sh.
# Safe to run on every make build. Does not write machine-local paths.
set -eu
root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
cd "$root"
chmod +x scripts/llmcake-mcp.sh

# .mcp.json is what Grok, Claude, and other clients load from the repo root.
python3 - "$root" <<'PY'
import json
from pathlib import Path
import sys

root = Path(sys.argv[1])
block = {
    "command": "sh",
    "args": ["scripts/llmcake-mcp.sh"],
}

def write_json(path: Path) -> None:
    data = {}
    if path.exists():
        raw = path.read_text()
        if raw.strip():
            data = json.loads(raw)
    servers = data.get("mcpServers")
    if not isinstance(servers, dict):
        servers = {}
    servers["llmcake"] = block
    data["mcpServers"] = servers
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(data, indent=2) + "\n")

write_json(root / ".mcp.json")
write_json(root / ".cursor" / "mcp.json")
print("MCP: llmcake is hooked in .mcp.json and .cursor/mcp.json. Restart the agent session to load claim.")
PY
