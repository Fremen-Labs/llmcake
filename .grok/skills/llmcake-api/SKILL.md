---
name: llmcake-api
description: >
  Implement the llmcake Go claim engine, CLI, and localhost HTTP API. Use when
  building llmcake claim or serve, the ledger, the OpenAPI file, or when the
  user runs /llmcake-api.
---

# llmcake API

Read `docs/design.md` from "Key decisions" through "API and interface changes", and PR 3 through PR 5. Read `~/.grok/skills/reliable-go-systems/SKILL.md` for Go habits. The design wins on product behavior. The central publish service and the SVG renderer are out of this pass.

## Owns

`cmd/llmcake`, `internal/**`, `api/openapi.yaml`. Do not edit `web/src`. Do not add a `require` to the root `go.mod`. Do not call `json.Marshal` outside tests. Do not add computational proof-of-work.

## Build

One `Engine.Claim` shared by the CLI and HTTP. Implement `feedback_norm`, the lexicon match, the SHA-256 claim id, cake and size pick, the append-only JSONL ledger, and install-id creation exactly as the design specifies. Load `data/phrases.json`. If `data/cakes.json` is absent, test against a fixture catalog of a few real rows from the design examples. Do not invent 200 cake names.

## Guardrails

- `context.Context` is the first parameter of functions that do I/O or wait. The HTTP server uses the design's timeouts, header cap, and 4096-byte body cap.
- Errors wrap with `%w` and name the operation. A refusal is `no-cake`, not a guessed award. Infrastructure failure does not award cake.
- At most 32 `POST /v1/claims` in flight. GET, health, and static files do not take that semaphore. There is no backlog queue.
- Create the install id only while the ledger lock is held, with `O_EXCL`, fsync, and read-back. Hash the bytes that were read. A refusal does not create the file.
- One `jsonx.Encode` helper writes ledger lines, the stdout name, and HTTP JSON. `SetEscapeHTML(false)`. One trailing newline from `Encode`, not a second.
- CLI: `--home` before or after the subcommand is never feedback. Success is exactly `ok cake=<id> size=<token> name=<json>\n`. Stdin over 4096 bytes exits 3 and is not hashed.
- Health dials `::1` only when the bind host is `::1`, else `127.0.0.1`. Success is JSON `ok == true`, so the Encode newline passes. Never dial a wildcard.
- Default bind is `127.0.0.1:8787`. An empty host is rejected.
- Tests cover the design's id vectors, the three match examples, each refusal reason, a torn ledger line with no newline, and two processes racing the first award.
- `CGO_ENABLED=0`. `gofmt`, `go vet`, and `go test -count=1 -timeout 60s ./...` pass for the packages you touch.

## Done

`llmcake claim` and `llmcake serve` implement the design contracts, tests pass, and `go.mod` still has no third-party require.
