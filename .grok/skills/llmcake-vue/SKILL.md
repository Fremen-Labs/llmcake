---
name: llmcake-vue
description: >
  Build or review the llmcake Vue page: one primary action, a claim log, and a
  cake gallery under SpaceX and FAANG UX guardrails. Use when implementing the
  llmcake frontend, the Give cake form, the gallery, or when the user runs
  /llmcake-vue.
---

# llmcake Vue

The product contract is `docs/design.md`, section "Vue page" and PR 6. Read it before editing. Do not copy that contract into a second spec. Also read `~/.grok/skills/vue-netflix-patterns/SKILL.md` for composition and visible failure. When they disagree, `docs/design.md` wins.

This app is one JavaScript page. No router, no Pinia, no TypeScript migration, no new npm dependency.

## Owns

`web/src/**` and `web/index.html`. Do not edit Go, `data/`, the Makefile, or `package.json`.

## Guardrails

- One primary action: **Give cake**. No theme toggle and no settings. The field is a one-shot, not a saved draft, and it is not polled.
- The form group is at most 40rem wide. Gallery cards are 16rem, `repeat(auto-fill, 16rem)`, `justify-content: start`. Cards do not stretch.
- Spacing is an 8px scale, stored as CSS variables. Follow `prefers-color-scheme`. Do not persist a theme.
- Human label first. The cake name is the heading. The claim id and the raw millisecond time are secondary monospace and never appear alone.
- The gallery has search, `base` and `region` chips, and `?cake=`, `?q=`, `?base=`, `?region=`. An unknown chip value is a visible error. Do not quietly show every cake.
- Status uses text plus a border or icon. Color is not the only signal.
- The page does not decide kindness and does not ship a lexicon or a 240-rune check. Disable **Give cake** only when the trimmed field is empty or a POST is in flight. Map `reason` with the table in the design. Unknown reasons, HTTP 429, 500, 503, and a failed fetch use "The cake did not go through. Try again."
- After HTTP 201, reload the log from `GET /v1/claims`. Do not pretend the POST body is already in a list fetched earlier.
- Stable selectors, not classes: `claim-input`, `claim-submit`, `claim-result`, `claim-log`, `search`, `cake-card` with `data-cake-id`.
- The form sits in the first viewport at 1280, 1440, 1920, 2560, and 3840 CSS pixels, at 100% and 150%, in light and dark. No horizontal overflow. The gallery may scroll. A serious or critical axe violation is a defect.
- Every control has a label and a visible `:focus-visible` ring.
- Until the SVG phase, a card picture is a swatch from `colors.crumb` and `colors.frosting`. The cake name is the label, not the raw id alone.

## Done

The page matches the design section, `npm --prefix web run lint` is clean, and no dependency was added.
