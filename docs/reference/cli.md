# CLI

The binary is `llmcake`. Exit codes:

| Code | Meaning |
|---|---|
| 0 | Cake awarded, or `version` / `health` succeeded. |
| 1 | Usage. |
| 2 | No cake. The reason is on stderr as `no-cake: <token>`. |
| 3 | Infrastructure. Nothing was awarded. |
| 4 | Catalog or lexicon failed to load. |

## Commands

```text
llmcake [--home DIR] claim "their words"
llmcake [--home DIR] mcp [--profile full|core]
llmcake hook
llmcake [--home DIR] serve [--web DIR]
llmcake health
llmcake version
```

`--home` may sit before or after the command. It is never the feedback. `LLMCAKE_HOME` is the home when `--home` is omitted.

`hook` reads one prompt from stdin, as plain text or as a JSON hook payload, and claims it through the local HTTP service. When `--home DIR` is given explicitly, `hook` claims directly in that directory and never contacts the HTTP service, so an isolated home cannot write to the live ledger. It always exits 0 and prints one line only when a slice is awarded. See [Claim slices automatically](../how-to/auto-claim.md).

`serve` defaults to `127.0.0.1:8787`. `LLMCAKE_BIND` overrides it. An empty host is rejected. `health` dials loopback only.

Local developers can award 1000 slices with `LLMCAKE_DEV=1 llmcake [--home DIR] dev-grant`. The command refuses to run unless `LLMCAKE_DEV=1`. It is omitted from the default usage line.

Success from `claim` is one stdout line:

```text
ok cake=<id> size=<sliver|slice|wedge|slab> name=<json string>
```

The claim bench is the Vue app. `serve --web` must point at a directory whose top is the front page and whose `app/` directory is the bench. `scripts/assemble-web.sh` builds that layout into `web/dist`.
