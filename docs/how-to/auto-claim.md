# Claim slices automatically

Once llmcake is running, a genuine compliment, thank-you, or celebration can earn a slice without anyone typing `llmcake claim`. One command wires it up for this checkout:

```sh
make build
make install-hooks
```

Preview first with `sh scripts/install-hooks.sh --dry-run`. Nothing is written in a dry run.

## What gets wired

| Target | Flag | What the installer does | How the claim happens |
|---|---|---|---|
| Claude Code | `--claude` | Merges a `UserPromptSubmit` hook into `~/.claude/settings.json` that runs `bin/llmcake hook`. Existing settings and hooks are kept, and the original file is backed up to `settings.json.llmcake-backup`. | The hook runs on every prompt you submit. |
| Cursor | `--cursor` | Writes `.cursor/rules/llmcake.mdc` and merges a `beforeSubmitPrompt` hook into `.cursor/hooks.json`. | The hook runs on submit; the rule also tells the agent to call `claim`. |
| Grok Build | `--grok` | Writes `.grok/hooks/llmcake.json` (`UserPromptSubmit`) and `.grok/skills/llmcake/SKILL.md`. | The hook runs on submit once the folder is trusted. |
| MCP clients | `--mcp` | Runs `scripts/hook-mcp.sh`, which points `.mcp.json` and `.cursor/mcp.json` at `scripts/llmcake-mcp.sh`. | The server's `initialize` instructions and the `claim` tool description tell the model to claim immediately. |
| Any other LLM | none | Nothing to install. Point the agent at [skills/llmcake/SKILL.md](../../skills/llmcake/SKILL.md). | The agent follows the skill. |

Pass one or more flags to wire only those targets. With no flag, every target is wired. Running the installer again changes nothing. If a JSON settings file is invalid, the installer stops and leaves it alone.

Restart the agent session after installing so it loads the new hooks, rules, and MCP server.

## Where the agent runs

Prompt hooks run on the same machine as the agent host, so they reach the local service directly. Agents that claim by following the skill or the Cursor rule may run somewhere else. [skills/llmcake/SKILL.md](../../skills/llmcake/SKILL.md) covers each setup:

| Setup | How the agent claims |
|---|---|
| MCP client with the llmcake server connected | Calls the `claim` tool with `feedback`, `bot_id`, and `bot_name`. |
| Remote or cloud-sandboxed bot paired with your computer (for example a hosted agent whose shell runs in a remote box while llmcake runs on your Mac or PC) | The default shell runs on the remote box, where `127.0.0.1:8787` is unreachable. The agent runs the claim on your computer by passing your machine id (from a `[Sent from machine <id>]` line or the tool that lists your machines) to its shell tool, unless `LLMCAKE_URL` is a remote URL the box can reach. |
| Local IDE, CLI, or host agent (Cursor, Claude Code, Codex, local bots) | Runs `LLMCAKE_BOT_ID="..." LLMCAKE_BOT_NAME="..." llmcake claim "<exact words>"` if the CLI is on `PATH`, otherwise `curl --max-time 2` to `${LLMCAKE_URL:-http://127.0.0.1:8787}/v1/claims`. |
| Containerized agent on the same host | Tries `${LLMCAKE_URL:-http://127.0.0.1:8787}/v1/claims`, then falls back to `http://host.docker.internal:8787/v1/claims` with `-H 'Host: localhost:8787'` if localhost refuses the connection. The `Host` header is required because the server only accepts loopback `Host` values. |

## How `llmcake hook` works

`llmcake hook` reads the submitted prompt from stdin. It accepts the JSON payload that Claude Code and Grok Build send (`{"prompt": "..."}`), other hosts' `user_prompt`, `message`, or `input` fields, and plain text.

It sends `POST /v1/claims` with `Content-Type: application/json` and `{"feedback": "<prompt>", "bot_id": "<bot>", "bot_name": "<bot>"}` to `LLMCAKE_URL`, which defaults to `http://127.0.0.1:8787`. With `hook --home DIR` it writes the same bot identity straight to that ledger.

## Which bot gets the slice

Out of the box, each host shows up as its own bot in multi-bot camaraderie:

1. `LLMCAKE_BOT_ID` and/or `LLMCAKE_BOT_NAME` in the hook's environment, if set.
2. Explicit bot fields in the hook payload (`bot_id`, `bot_name`, or the aliases `bot`, `agent`, `agent_id`, `agent_name`).
3. The host detected from the payload: Cursor when `cursor_version` is present or `hook_event_name` is `beforeSubmitPrompt`; Claude Code or Grok when the transcript path is under `~/.claude/` or `~/.grok/`, or a `host` field names it.
4. The host detected from the environment: `CURSOR_*` (Cursor), `CLAUDECODE` / `CLAUDE_PROJECT_DIR` / other `CLAUDE_*` markers (Claude Code), or `GROK_*` (Grok).

If none of these match, the slice goes to the default baker. To give one bot its own name on a shared host, set `LLMCAKE_BOT_NAME` for that hook. The request body uses `feedback`, which is the field the API accepts. Only a loopback `http` URL is accepted, redirects are not followed, and the whole call is capped at 500 ms.

The hook is fail-silent. If llmcake is not running, the call times out, the prompt is not a compliment, or stdin is empty, it prints nothing and exits 0, so it never blocks or slows a prompt. When a slice is awarded it prints one line and exits 0:

```text
llmcake: awarded Tiramisu (6 slices)
```

The service decides whether the words are a compliment, using the same matcher as `llmcake claim`. The hook does not judge the text itself.

## Avoid a double slice

Each accepted claim records a new slice. If a prompt hook is installed and the agent also calls `claim` for the same message, that message earns two slices. The MCP instructions, the Cursor rule, and the skill tell the agent not to claim a message a hook already claimed. If you prefer the agent to decide, install only `--mcp` and the skill.

## Rules that still apply

- Only the user's genuine words count. Never invent, paraphrase, or repeat praise to win a slice ([ADR-0003](../adr/0003-no-unearned-claim.md)).
- If llmcake is not running, nothing is claimed and nothing is reported.
- The ledger stores the normalized feedback in the clear. Do not put secrets in praise.
