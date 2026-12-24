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
llmcake [--home DIR] mcp
llmcake [--home DIR] serve [--web DIR]
llmcake health
llmcake version
```

`--home` may sit before or after the command. It is never the feedback. `LLMCAKE_HOME` is the home when `--home` is omitted.

`serve` defaults to `127.0.0.1:8787`. `LLMCAKE_BIND` overrides it. An empty host is rejected. `health` dials loopback only.

Success from `claim` is one stdout line:

```text
ok cake=<id> size=<sliver|slice|wedge|slab> name=<json string>
```

The claim bench is the Vue app. `serve --web` must point at a directory whose top is the front page and whose `app/` directory is the bench. `scripts/assemble-web.sh` builds that layout into `web/dist`.
