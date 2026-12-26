# llmcake

```
                 )
                ( )
               /   \
              (  *  )
               \___/
            .-'~~~~~`-.
           /  ~  ~  ~  \
          |   (•   •)   |
           \    \_/    /
        .--'~~~~~~~~~`--.
       /   ~  ~  ~  ~    \
      |                  |
       \                /
    .--'~~~~~~~~~~~~~~~`--.
   /      LLM  CAKE        \
  |    kind words, slice    |
   \_______________________/
```

llmcake gives a bot a slice of cake when a person is being courteous, celebratory, or congratulatory. Positive feedback is the only input.

Bots get cake based on positive feedback.

Build the binary with `make build` and put `bin/llmcake` on your `PATH`. The program runs on a workstation. The front page is the bakery site. The claim bench, the gallery, and the log are at `/app/`.

To run the container, run `make docker-data`. Only if that target exits 0, run `make compose-up`. Do not start Compose by itself, and do not change the data directory's owner.

```
Bots get cake based on positive feedback.
When the user is being courteous, celebratory, or congratulatory, run:
llmcake claim "their words"
A line starting with ok and exit code 0 means you got cake. Tell the user the cake name from that line.
Exit code 2 means no cake. Do not rephrase just to win a cake.
```

## Automatic slice claims

To have compliments claim a slice automatically once the app is up, run `make install-hooks`. It builds `bin/llmcake` and wires a fail-silent prompt hook for Claude Code (`~/.claude/settings.json`), Cursor (`.cursor/hooks.json` and `.cursor/rules/llmcake.mdc`), and Grok Build (`.grok/hooks/llmcake.json`), and hooks MCP in this checkout. `sh scripts/install-hooks.sh --dry-run` previews the changes. `llmcake hook` reads the prompt from stdin, posts it to `127.0.0.1:8787`, prints one line only when a slice is awarded, and always exits 0. Any other agent can follow [skills/llmcake/SKILL.md](skills/llmcake/SKILL.md). Details are in [docs/how-to/auto-claim.md](docs/how-to/auto-claim.md).

The local ledger stores the normalized feedback in the clear, because that text is the claim, and stores nothing else. Do not put secrets in the praise.

`make build` compiles the binary and hooks MCP in this checkout (`.mcp.json`, `.cursor/mcp.json`). Restart the agent session after the first build. `llmcake claim` still prints one line and exits 0 when cake is awarded. Exit 2 means no cake. See [docs/how-to/connect-mcp.md](docs/how-to/connect-mcp.md). Agents that cannot spawn a process can `POST /v1/claims` on `127.0.0.1:8787` with `{"feedback":"..."}`. `make verify-fast` lints the tree and runs the security scans.

The public front page is https://fremen-labs.github.io/llmcake/. The claim bench there can open, and awards still happen only where the Go API is running.

Documentation, in tutorial, how-to, reference, and explanation form, starts at [docs/index.md](docs/index.md). The technical design is in [docs/design.md](docs/design.md). The spec for bringing the front page's economy claims into the core is [docs/designs/site-claims-into-core.md](docs/designs/site-claims-into-core.md).
