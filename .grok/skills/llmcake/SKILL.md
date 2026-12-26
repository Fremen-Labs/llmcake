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

1. **MCP**: call the llmcake `claim` tool with `{"feedback": "<their exact words>"}`.
2. **CLI**: run `llmcake claim "<their exact words>"`. A line starting with `ok` and exit code 0 means a slice was awarded. Exit code 2 means no cake.
3. **HTTP** (local service on port 8787):

   ```sh
   curl -sS -X POST http://127.0.0.1:8787/v1/claims \
     -H 'Content-Type: application/json' \
     --data '{"feedback":"<their exact words>"}'
   ```

   `201` awards a slice and returns `cake_name`. `422` with `no-cake` means the words were not an award. The write endpoints require `Content-Type: application/json`.

## Fail silent

If llmcake is not installed or not running, or the claim is refused, carry on with the reply and do not mention llmcake. Never retry with different wording, and never block the user's request on a claim.

## Earned only (ADR-0003)

Nothing is awarded unless it was earned. Only genuine words from the user count. Task completion, streaks, and the assistant's own enthusiasm are not compliments.
