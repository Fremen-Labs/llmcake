---
name: llmcake-quality
description: >
  Run the llmcake quality pass after the Vue or API agent has finished: lint,
  tests, and structural cleanup. Use when checking llmcake quality, or when
  the user runs /llmcake-quality.
---

# llmcake quality

Start only after `web/src` or `internal/` contains this pass's feature work, not merely the version shell. If you were started earlier, stop and name what is missing.

## Do

- Run `make verify-fast` and quote it. Fix failures by changing the code. Do not delete a lint, a scan, or a test to pass.
- `gofmt`, `go vet`, ESLint, `gosec`, `govulncheck`, and `npm audit` are inside that target. Read the first failure and fix the cause.
- Each function does one job. Match rules stay out of `main` and out of Vue. HTTP decoding stays out of the matcher.
- Delete dead code this pass made unreachable. Do not delete `docs/design.md` or `data/phrases.json`.
- Names match the design: `feedback_norm`, `Engine.Claim`, size tokens `sliver`, `slice`, `wedge`, `slab`.
- Empty or invalid input is a visible error. Nothing awards cake, or shows every cake, by falling through quietly.

## Do not

Do not restyle the page, add a dependency, change the claim-id byte layout, or add Playwright cases. Threat checks belong to `llmcake-security`. Browser cases belong to `llmcake-test`.

## Done

`make verify-fast` exits 0, and the reply quotes that result plus the files you changed.
