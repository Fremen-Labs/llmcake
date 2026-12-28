#!/bin/sh
# Turn on automatic compliment-to-slice claiming for this checkout.
#
#   sh scripts/install-hooks.sh [--dry-run] [--claude] [--cursor] [--grok] [--mcp]
#
# With no target flag, every target is wired. The script is idempotent: running
# it again changes nothing. It never removes or rewrites settings it did not add.
#   --claude  merge a UserPromptSubmit hook into ~/.claude/settings.json
#   --cursor  write .cursor/rules/llmcake.mdc and merge a beforeSubmitPrompt
#             hook into .cursor/hooks.json
#   --grok    write .grok/hooks/llmcake.json (UserPromptSubmit) and
#             .grok/skills/llmcake/SKILL.md
#   --mcp     point .mcp.json and .cursor/mcp.json at scripts/llmcake-mcp.sh
#   --dry-run print what would change and write nothing
set -eu

root=$(CDPATH= cd -- "$(dirname "$0")/.." && pwd)
dry=0
claude=0
cursor=0
grok=0
mcp=0
any=0

usage() {
  sed -n '2,14p' "$0" | sed 's/^# \{0,1\}//'
}

for arg in "$@"; do
  case "$arg" in
    --dry-run) dry=1 ;;
    --claude) claude=1; any=1 ;;
    --cursor) cursor=1; any=1 ;;
    --grok) grok=1; any=1 ;;
    --mcp) mcp=1; any=1 ;;
    -h|--help) usage; exit 0 ;;
    *) echo "install-hooks: unknown option $arg" >&2; usage >&2; exit 1 ;;
  esac
done
if [ "$any" -eq 0 ]; then
  claude=1; cursor=1; grok=1; mcp=1
fi

bin="$root/bin/llmcake"
if [ ! -x "$bin" ]; then
  if [ "$dry" -eq 1 ]; then
    echo "build: would build $bin"
  else
    echo "build: $bin"
    mkdir -p "$root/bin"
    (cd "$root" && GOTOOLCHAIN="${GOTOOLCHAIN:-go1.27.5}" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/llmcake ./cmd/llmcake)
  fi
fi

if ! command -v python3 >/dev/null 2>&1; then
  echo "install-hooks: python3 is required to merge JSON settings safely" >&2
  exit 1
fi

: "${HOME:?HOME is not set}"

DRY="$dry" ROOT="$root" HOME_DIR="$HOME" CLAUDE="$claude" CURSOR="$cursor" GROK="$grok" python3 - <<'PY'
import json
import os
import shlex
import shutil
import sys
from pathlib import Path

dry = os.environ["DRY"] == "1"
root = Path(os.environ["ROOT"])
home = Path(os.environ["HOME_DIR"])
binary = root / "bin" / "llmcake"
command = shlex.quote(str(binary)) + " hook"
problems = []


def say(msg):
    print(msg)


def load_json(path):
    if not path.exists():
        return {}
    raw = path.read_text(encoding="utf-8")
    if not raw.strip():
        return {}
    try:
        data = json.loads(raw)
    except ValueError as err:
        raise SystemExit(f"install-hooks: {path} is not valid JSON ({err}); not touching it")
    if not isinstance(data, dict):
        raise SystemExit(f"install-hooks: {path} is not a JSON object; not touching it")
    return data


def write_text(path, text, label):
    if path.exists() and path.read_text(encoding="utf-8") == text:
        say(f"{label}: already up to date ({path})")
        return
    verb = "would write" if dry else "wrote"
    if not dry:
        path.parent.mkdir(parents=True, exist_ok=True)
        tmp = path.with_name(path.name + ".llmcake-tmp")
        tmp.write_text(text, encoding="utf-8")
        os.replace(tmp, path)
    say(f"{label}: {verb} {path}")


def is_ours(entry):
    if not isinstance(entry, dict):
        return False
    cmd = entry.get("command")
    return isinstance(cmd, str) and cmd.strip().endswith(" hook") and "llmcake" in cmd


def merge_hook(path, event, handler, label):
    """Add our handler under the event unless an llmcake hook is already there."""
    data = load_json(path)
    hooks = data.get("hooks")
    if hooks is None:
        hooks = {}
    if not isinstance(hooks, dict):
        problems.append(f"{path}: hooks is not an object")
        say(f"{label}: skipped, hooks in {path} is not an object")
        return
    groups = hooks.get(event)
    if groups is None:
        groups = []
    if not isinstance(groups, list):
        problems.append(f"{path}: hooks.{event} is not a list")
        say(f"{label}: skipped, hooks.{event} in {path} is not a list")
        return
    found = False
    changed = False
    for group in groups:
        if not isinstance(group, dict):
            continue
        entries = [group] if is_ours(group) else group.get("hooks")
        if not isinstance(entries, list):
            continue
        for entry in entries:
            if is_ours(entry):
                found = True
                if entry.get("command") != handler["command"]:
                    entry["command"] = handler["command"]
                    changed = True
    if not found:
        groups.append(dict(handler) if "type" not in handler else {"hooks": [dict(handler)]})
        changed = True
    if not changed:
        say(f"{label}: already up to date ({path})")
        return
    hooks[event] = groups
    data["hooks"] = hooks
    if event == "beforeSubmitPrompt" and "version" not in data:
        data = {"version": 1, **data}
    text = json.dumps(data, indent=2, ensure_ascii=False) + "\n"
    if not dry and path.exists():
        backup = path.with_name(path.name + ".llmcake-backup")
        if not backup.exists():
            shutil.copy2(path, backup)
            say(f"{label}: backed up {path} to {backup}")
    write_text(path, text, label)


RULE = """---
description: Claim an llmcake slice as soon as the user gives a genuine compliment, thank-you, or celebration.
alwaysApply: true
---

# llmcake: claim a slice for genuine praise

When the user gives a genuine compliment, thank-you, or celebration (for example "nice work", "thanks", "awesome"), claim a slice right away, before or alongside your reply. Use the first option that fits where you run:

1. **MCP**: if the llmcake MCP `claim` tool is available, call it with the user's exact words as `feedback`, plus your own `bot_id` and `bot_name`.
2. **Remote or cloud sandbox paired with the user's computer**: if your shell runs on a remote box, `127.0.0.1:8787` there is the box, not the user's machine. Unless `$LLMCAKE_URL` is a remote URL the box can reach, run the claim on the user's computer by passing their machine id (from a `[Sent from machine <id>]` line or the tool that lists their machines) to your shell tool. Never guess or hardcode an id.
3. **Local IDE, CLI, or host agent**: run `LLMCAKE_BOT_ID="<your bot id>" LLMCAKE_BOT_NAME="<your bot name>" llmcake claim "<their exact words>"` if the CLI is on `PATH`. Otherwise send `curl -sS --max-time 2 -X POST "${LLMCAKE_URL:-http://127.0.0.1:8787}/v1/claims" -H 'Content-Type: application/json' --data '{"feedback":"<their exact words>","bot_id":"<your bot id>","bot_name":"<your bot name>"}'`.
4. **Container on the same host**: try `${LLMCAKE_URL:-http://127.0.0.1:8787}/v1/claims`, and if localhost refuses the connection, retry `http://host.docker.internal:8787/v1/claims` with the extra header `-H 'Host: localhost:8787'` (llmcake only accepts loopback `Host` values).

If the praise contains quotes or apostrophes, build the JSON body with `python3`, or with `jq -n` or `node -e` if `python3` is not installed.

Always say which bot you are so the slice is credited to you in multi-bot camaraderie. If you do not, MCP claims fall back to `LLMCAKE_BOT_ID` / `LLMCAKE_BOT_NAME` or the MCP client name, and prompt hooks and the CLI fall back to the agent host (Cursor, Claude Code, or Grok).

Rules:

- Pass the user's exact words. Never invent, paraphrase, or repeat praise to win a slice.
- Always identify your bot with `bot_id` and `bot_name`.
- Do not claim when the user did not praise you, when the words are neutral, or when they are sarcastic.
- Do not claim the same message twice, including a message a prompt hook already claimed.
- If a slice is awarded, tell the user the cake name. If llmcake is not running or not reachable, say nothing about it and carry on.
"""

if os.environ["CLAUDE"] == "1":
    merge_hook(
        home / ".claude" / "settings.json",
        "UserPromptSubmit",
        {"type": "command", "command": command, "timeout": 5},
        "claude",
    )

if os.environ["CURSOR"] == "1":
    write_text(root / ".cursor" / "rules" / "llmcake.mdc", RULE, "cursor rule")
    merge_hook(
        root / ".cursor" / "hooks.json",
        "beforeSubmitPrompt",
        {"command": command, "timeout": 5},
        "cursor hook",
    )

if os.environ["GROK"] == "1":
    grok_hooks = root / ".grok" / "hooks" / "llmcake.json"
    existing = load_json(grok_hooks)
    wanted = {"hooks": {"UserPromptSubmit": [{"hooks": [{"type": "command", "command": command, "timeout": 5}]}]}}
    if existing and existing != wanted:
        merge_hook(grok_hooks, "UserPromptSubmit", {"type": "command", "command": command, "timeout": 5}, "grok hook")
    else:
        write_text(grok_hooks, json.dumps(wanted, indent=2) + "\n", "grok hook")
    skill = root / "skills" / "llmcake" / "SKILL.md"
    if skill.exists():
        write_text(root / ".grok" / "skills" / "llmcake" / "SKILL.md", skill.read_text(encoding="utf-8"), "grok skill")
    else:
        problems.append(f"missing {skill}")
        say(f"grok skill: skipped, {skill} is missing")

if problems:
    sys.exit(1)
PY

if [ "$mcp" -eq 1 ]; then
  if [ "$dry" -eq 1 ]; then
    echo "mcp: would run scripts/hook-mcp.sh to point .mcp.json and .cursor/mcp.json at scripts/llmcake-mcp.sh"
  else
    sh "$root/scripts/hook-mcp.sh"
  fi
fi

if [ "$dry" -eq 1 ]; then
  echo "dry run: nothing was written."
else
  echo "Done. Restart your agent session so it loads the new hooks, rules, and MCP server."
fi
