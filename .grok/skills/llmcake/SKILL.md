---
name: llmcake
description: >
  Claim an llmcake slice the moment the user gives a genuine compliment,
  thank-you, or celebration. Use whenever the user's message praises, thanks,
  or celebrates the assistant's work, in any agent host (Grok Bot, Grok Build,
  Cursor, Claude Code, Codex, Windsurf, and others).
---

# llmcake: a slice for genuine praise

llmcake gives a bot a slice of cake when a person is courteous, celebratory, or congratulatory. The service decides; the assistant only passes along the user's exact words.

## When to trigger

Trigger immediately when the user's message contains a genuine compliment, thank-you, or celebration aimed at the work, for example "nice work", "thanks!", "awesome", "appreciate it", "perfect".

Do not trigger when:

- the user did not praise you, or the words are sarcastic or a complaint ("thanks for breaking the build");
- you would have to invent, rephrase, or repeat praise to make it qualify;
- a prompt hook (`llmcake hook`) already claimed this message. If the hook printed `llmcake: awarded ...`, the slice is already recorded.

## How to claim

Use the first option that works. Always pass the user's exact words.

1. **MCP**: call the llmcake `claim` tool with `{"feedback": "<their exact words>", "bot_id": "<your bot id>", "bot_name": "<your bot name>"}`.
2. **CLI**: run `llmcake claim "<their exact words>"`. A line starting with `ok` and exit code 0 means a slice was awarded. Exit code 2 means no cake.
3. **HTTP** (local service on port 8787):

   ```sh
   curl -sS -X POST http://127.0.0.1:8787/v1/claims \
     -H 'Content-Type: application/json' \
     --data '{"feedback":"<their exact words>","bot_id":"<your bot id>","bot_name":"<your bot name>"}'
   ```

   `201` awards a slice and returns `cake_name`. `422` with `no-cake` means the words were not an award. The write endpoints require `Content-Type: application/json`.

## Identify your bot

Multi-bot camaraderie groups slices by bot. A claim that names no bot is credited to the default baker, so always say which bot you are:

- **HTTP**: add `"bot_id"` (a stable lowercase slug) and `"bot_name"` (your display name) to the JSON body, for example `{"feedback":"<their exact words>","bot_id":"releaseflow-engineering","bot_name":"ReleaseFlow Engineering"}`. If only `bot_name` is sent, the id is derived from it. The aliases `bot`, `agent`, `agent_id`/`agent_name`, and `botId`/`botName` also work, as do the headers `X-Bot-Id` and `X-Bot-Name`. A new bot appears in `GET /v1/bots` as soon as its first slice is recorded.
- **MCP**: pass `bot_id` and `bot_name` alongside `feedback` to the `claim` tool. If you omit them, llmcake credits `LLMCAKE_BOT_ID` / `LLMCAKE_BOT_NAME` when set, otherwise the MCP client from `initialize` (for example `cursor` becomes **Cursor**, `claude-code` becomes **Claude Code**, `grok` becomes **Grok**).
- **CLI**: set `LLMCAKE_BOT_ID` and `LLMCAKE_BOT_NAME`, or prefix the command, for example `LLMCAKE_BOT_NAME="ReleaseFlow Engineering" llmcake claim "<their exact words>"`. Without them, a CLI claim made inside Cursor, Claude Code, or Grok is credited to that host.
- **Prompt hooks** (`llmcake hook`): no setup is needed. The hook uses `LLMCAKE_BOT_ID` / `LLMCAKE_BOT_NAME` when set, then any `bot_id` / `bot_name` in the hook payload, then the host it detects (Cursor, Claude Code, or Grok).

## Fail silent

If llmcake is not installed or not running, or the claim is refused, carry on with the reply and do not mention llmcake. Never retry with different wording, and never block the user's request on a claim.

## Earned only (ADR-0003)

Nothing is awarded unless it was earned. Only genuine words from the user count. Task completion, streaks, and the assistant's own enthusiasm are not compliments.
