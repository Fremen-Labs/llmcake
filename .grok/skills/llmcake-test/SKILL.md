---
name: llmcake-test
description: >
  Write and run llmcake Playwright checks for the Vue page and the claim path.
  Use when adding browser tests, proving a claim showed up, or when the user
  runs /llmcake-test.
---

# llmcake test

Read the "Playwright" cases and the "Vue page" selectors in `docs/design.md`. Those cases are the minimum. Do not loosen them.

## Owns

`web/e2e/**` and `web/playwright.config.js`. You may add the Playwright step to the `verify` target in the Makefile. Do not rewrite `web/src` or the Go engine. If a selector or sentence is missing, report that gap. The Vue skill owns the page and the API skill owns the server.

## Guardrails

- Assert behavior, including the refusal path. Use the exact sentence in the design. Do not accept a looser "No cake".
- One behavioral purpose per test. No fixed sleeps. Wait on a selector or a response.
- Each test gets a fresh temporary home. Never read or write the operator's real ledger.
- Chromium only. Do not download extra browsers.
- A missing cake, a log that did not refresh, or drifted refusal copy must fail the test. Do not skip, `fixme`, or weaken an assertion to go green.
- Drive setup with `llmcake claim "thank you" --home <dir>` as the design states. The flag may sit before or after `claim`.
- Open `/?cake=<cake_id>` and assert `cake-card` for that id and the cake name in the claim log.
- Type a non-positive sentence, submit, and assert `claim-result` contains "That does not read as thanks, celebration, or congratulations." Assert the log did not gain a row.
- Add a case for the empty field keeping **Give cake** disabled, and for an unrecognized `?base=` saying the filter is not recognized, only if the page already exposes those states.

## Run

Start `llmcake serve` with a temporary `--home` and `--web` pointing at the built page, then run Playwright. If `serve` or the page contract is not in the tree yet, leave the specs correct and say they were not executed. Do not stub the server inside the test to force a pass.
