# MCP

`llmcake mcp` speaks JSON-RPC 2.0 on stdio, one object per line. Logs go to stderr. stdout is only protocol.

## Tools

The server exposes **6 tools**.

| Name | Input | What it does |
|---|---|---|
| `claim` | `{"feedback":"their words"}`, optional `bot_id`, `bot_name` | Award a slice for genuine positive feedback. Result text is `ok cake=<id> size=<token> name=<json>` or `no-cake: <reason>`. |
| `get_status` | none | Lifetime cake slices, milestone count, and today's UTC daily challenge date. |
| `get_awards` | none | Arcade Trophy Case progress and unlocked achievement count. |
| `get_daily_challenge` | none | Today's UTC Daily Seeded Challenge codes for Sugar Crypt and Crumb Zero. |
| `record_milestone` | `kind` (`release_cake` or `bug_squash_tart`), `repo`, `commit_sha` (required); optional `pr_ref`, `bot_id` | Award a verified milestone cake for shipped dev work. |
| `list_bots` | none | Per-bot earned slice counts from the shared bakery ledger. |

A refusal sets `isError` true. It is not stored. Anti-gaming rejections include a clear `message` and, when it applies, `retry_after_seconds`: `cooldown`, `duplicate`, `low-effort-repeat`, `rate-limited`, `duplicate-milestone`, and the milestone daily cap.

`--home` and `LLMCAKE_HOME` pick the ledger. They mean the same as for `llmcake claim`.

See [Cartridge Arcade](../CARTRIDGE_ARCADE.md) for Daily Runs, awards, and milestones.

## Handshake

The client sends `initialize`, then `notifications/initialized`, then `tools/list` and `tools/call`. `ping` returns `{}`.
