# MCP

`llmcake mcp` speaks JSON-RPC 2.0 on stdio, one object per line. Logs go to stderr. stdout is only protocol.

## Tool

| Name | Input | Result text |
|---|---|---|
| `claim` | `{"feedback":"their words"}` | `ok cake=<id> size=<token> name=<json>` or `no-cake: <reason>` |

A refusal sets `isError` true. It is not stored.

`--home` and `LLMCAKE_HOME` pick the ledger. They mean the same as for `llmcake claim`.

## Handshake

The client sends `initialize`, then `notifications/initialized`, then `tools/list` and `tools/call`. `ping` returns `{}`.
