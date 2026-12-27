# Connect a bot with MCP

`make build` compiles `bin/llmcake` and writes the project MCP entries in `.mcp.json` and `.cursor/mcp.json`. Restart the agent session after the first build so the client loads the `claim` tool.

The wrapper is `scripts/llmcake-mcp.sh`. If the binary is missing when the client starts, the wrapper builds it.

A Grok checkout in this repo also reads `.grok/config.toml`. After `make build`, restart the session. The tool name is `llmcake__claim`.

To point at this machine's Docker ledger instead of the default home:

```json
{
  "mcpServers": {
    "llmcake": {
      "command": "sh",
      "args": ["scripts/llmcake-mcp.sh"],
      "env": {
        "LLMCAKE_HOME": "/absolute/path/to/llmcake/docker-data"
      }
    }
  }
}
```

Use your own `docker-data` path. `LLMCAKE_HOME` is the same setting as for `llmcake claim`.

The server exposes 6 tools: `claim`, `get_status`, `get_awards`, `get_daily_challenge`, `record_milestone`, and `list_bots` (see the [MCP reference](../reference/mcp.md)). For `claim`, pass the human's exact words. Tell them the cake name from the result. Do not rephrase to win a cake.

Bots that cannot use MCP still run `llmcake claim "their words"`.

The `initialize` result includes instructions, and the `claim` tool description says the same: call `claim` immediately whenever the user gives a genuine compliment, thank-you, or celebration, and pass their exact words. For prompt hooks that claim without relying on the model, see [Claim slices automatically](auto-claim.md).
