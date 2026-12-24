# Site claims into the core - delta spec

> Target: under 250 lines. Link standards; do not restate them.

| | |
|---|---|
| Status | Draft |
| Owner | |
| Repo and base | `llmcake` @ `main` `15b3056` (working tree has the uncommitted front page) |
| Standards applied | reliable-go-systems, [llmcake-api](../../.grok/skills/llmcake-api/SKILL.md), [llmcake-vue](../../.grok/skills/llmcake-vue/SKILL.md) |
| ADRs | [0001](../adr/0001-coins-are-awarded-slices.md), [0002](../adr/0002-gear-is-cosmetic.md), [0003](../adr/0003-no-unearned-claim.md) |

## 1. Problem and measured baseline

The front page in `site/` describes three ranks: slices for finished tasks, banked cake coins, and an agent shop. The core in `internal/engine` awards one ledger row for kind feedback and nothing else.

What the page says today:

| Place | Claim |
|---|---|
| `HeroSection` | "Task-based payment system." Slices for completed work, then outfits and hobbies. |
| `EconomySection` | Bug fixes, summaries, and API calls earn slices. A crumb meter shows 7/10. Streaks become coins, multipliers, quests, and a payout ledger. |
| `ShopSection` | Eight items, bought and equipped on Bot-07 Muffin. |
| `CakeContext` | Balance starts at 1,250. **Complete Sample Task** adds 50 and a fake feed row. Reload clears it. |
| `FeedSection` | Five invented agents. The sample button is the only way to add a row. |
| `DocsApiSection` | Matches the core: kind words, `/app/`, `POST /v1/claims`. Shop coins are labeled as a preview. |

`make verify-fast` on this tree exited 0: Go tests passed, gosec reported 0 issues, `govulncheck -mode=binary` reported no vulnerabilities, Vue ESLint was clean, and `npm audit` for `web/` found 0 vulnerabilities. `npm audit` for `site/` reports the Vite 5 dev-server advisory. The published files do not run that dev server.

## 2. Deltas from the golden standard

| Area | Standard says | This feature does | Why |
|---|---|---|---|
| Award | Kind feedback only. One `Engine.Claim`. | No task-payout route. | [ADR-0003](../adr/0003-no-unearned-claim.md) |
| Balance | Not in the API skill. | `GET /v1/balance` counts award rows minus gear purchases. | [ADR-0001](../adr/0001-coins-are-awarded-slices.md) |
| Gear | Not in the Vue skill. | Eight shop ids, cosmetic equip, no refund. | [ADR-0002](../adr/0002-gear-is-cosmetic.md) |
| Feed | Claim log on `/app/`. | Front page reads that log. Fake agents go away. | The scoreboard should be the ledger. |
| Copy | Docs card already tells the truth. | Hero, economy, and feed stop promising tasks, streaks, multipliers, and quests. | Those awards do not exist. |

Out of this delta: a public multi-install feed, streak multipliers, daily quests, and changing which cake `claim` returns.

## 3. Contract changes

Backward compatible. `POST /v1/claims` and `ok cake=...` stay as they are. OpenAPI gains:

| Method and path | Body | Success |
|---|---|---|
| `GET /v1/balance` | | `{"slices":N,"spent":M,"balance":N-M}` |
| `GET /v1/gear` | | The eight items: id, name, price, rarity, category. |
| `POST /v1/gear/{id}` | `{"equip":true\|false}` | 201 when the purchase fits the balance. 422 when it does not. Unequip does not refund. |
| `GET /v1/feed` | | The local claim log. Same rows as `GET /v1/claims`. |

No route accepts `{"agent","cake":50}`.

## 4. Decisions needed

[ADR-0001](../adr/0001-coins-are-awarded-slices.md), [ADR-0002](../adr/0002-gear-is-cosmetic.md), and [ADR-0003](../adr/0003-no-unearned-claim.md) are Proposed. Implementation waits until they are Accepted.

## 5. Plan

1. **Copy.** Edit `HeroSection`, `EconomySection`, and `FeedSection` so they describe kind feedback. Remove the +50 mint, or disable it and say the preview is not saved. Files: `site/src/components/*`, `site/src/context/CakeContext.tsx`.
2. **Balance.** Derive slices from the ledger in the Go API. Files: `internal/httpapi`, `api/openapi.yaml`, `internal/httpapi/*_test.go`.
3. **Gear.** Move the eight items into a Go catalog. Purchases append under the install home. Files: `internal/gear`, `site/src/data/shop.ts`, `site/src/context/CakeContext.tsx`.
4. **Front page reads the API.** Balance, equip, and feed use `/v1`. A failed fetch shows an error and does not invent a balance. Files: `site/src/context/CakeContext.tsx`, `FeedSection.tsx`, `AgentPreview.tsx`.

## 6. Acceptance

- `make verify-fast` exits 0.
- `make verify` Playwright checks on `/app/` still pass.
- New tests: balance equals award count; a sample click does not mint; an unkind claim does not change the balance; equip spends coins and does not change `ok cake=`.
- The strings "Task-based payment system" and "Complete Sample Task (+50 Cake)" are gone from `site/src`, or the button is visibly a preview and does not change `/v1/balance`.
