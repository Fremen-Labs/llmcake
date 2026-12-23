---
name: llmcake-security
description: >
  Security-review llmcake after the Vue, API, and test passes have landed.
  Use when auditing llmcake before merge, or when the user runs /llmcake-security.
---

# llmcake security

Start only after this pass has both a real claim path (`llmcake claim` or `POST /v1/claims`) and a Vue page beyond the version shell. If either is missing, stop and name the gap. Do not review a skeleton and call it done.

Read `docs/design.md`, section "Security and privacy", then review the current tree.

## Checks

- The root `go.mod` has no `require`. Production Go imports are the standard library only.
- `json.Marshal` does not appear outside tests.
- The default bind is loopback. An empty host is rejected. `0.0.0.0` and `::` are exact opt-in hosts. Health never dials a wildcard.
- Awarded feedback is stored only in the ledger. Request logs and `no-cake` stderr do not echo it. Refusals are not appended.
- The claim id contains no MAC address, username, hostname, or filesystem path. The install id is random and is not shown on the page.
- `install_id` is mode `0600`, the home directory `0700`, the ledger `0600`.
- Header size, body size, POST concurrency, and lock wait are the caps in the design. GET and health are outside the POST semaphore.
- The page has no second lexicon and no length check that would refuse text the server would award.
- If SVG exists, it has no user or cake-name strings, no script, no `foreignObject`, and the response sets `nosniff` and `Content-Security-Policy: default-src 'none'`.
- No `.env`, cookies, session, CORS, telemetry, or outbound calls. No secrets in the tree.
- `make verify-fast` runs `gosec`, `govulncheck`, and `npm audit`. Quote the result. A missing scanner is a failure, not a skip.

## Fix

Fix exploitable defects in the tree. Do not drop a control or a test to go green. Report what you checked, what you fixed, and any accepted residual risk from the design. Do not add a new markdown report file.
