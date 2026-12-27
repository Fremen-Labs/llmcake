# HTTP

The server binds loopback unless `LLMCAKE_BIND` names an exact opt-in host. Requests are served only when `Host` is `127.0.0.1`, `::1`, or `localhost`. The field list is the OpenAPI file [api/openapi.yaml](../../api/openapi.yaml).

| Method and path | Result |
|---|---|
| `POST /v1/claims` | Body `{"feedback":"..."}`. 201 awards a slice. 422 `no-cake` refuses. |
| `GET /v1/claims` | Local awards, newest first when `order=desc`. |
| `GET /v1/cakes` | Shipped catalog plus cakes added on this install. |
| `POST /v1/cakes` | Add one cake type. See [Add a cake type](../how-to/add-a-cake-type.md). |
| `GET /v1/cakes/{id}` | One cake. |
| `GET /v1/cakes/{id}/svg` | Local SVG. No cake name in the markup. |
| `GET /v1/balance` | Awarded slices, spend, balance, weekly Full Cake rollup (`slices_per_cake`, `full_cakes`, `cake_progress`), Baker Rank progression (`baker_rank`, `baker_rank_title`, `next_rank_slices`), and forgiving daily bake streaks (`streak_days`, `best_streak_days`). |
| `GET /v1/gear` | Categorized wardrobe catalog (`category`, `rarity`, `min_rank`, `price`/`cost`, `owned`, `equipped`, optional overlay `url`), including overlay-library SKUs that are not in the original shop list, `wishlist_id`, and optional timed `treats` (Bakery Sinks). One item may be equipped per category. |
| `GET /v1/gear/catalog` | Shop metadata, avatar slots, slot item ids, and allowlisted palette. No ownership state. |
| `GET /v1/gear/manifest` | Sanitized local overlay catalog (`sku`, `label`, `slot`, `url`, `scale`, `offset_x`, `offset_y`, `rotation_deg`). |
| `GET /v1/gear/{slot}/{filename}` | Embedded overlay PNG. `slot` is `head`, `eyewear`, `neck`, `hand`, or `feet`. Same PNG headers as portraits. 400 for a bad slot, traversal, or non-`.png` name. 404 for an unknown SKU. |
| `GET /v1/avatar/options` | Slots, owned unlocked item ids, palette, vendored character ids with optional sprite metadata, `anchor_offsets` (`dx`, `dy`, `scale`), idle-median `bounds`, `bounds_source`, and the current avatar. |
| `GET /v1/avatar/state` | Live stage snapshot: current character, animation metadata, resolved `anchor_offsets`, `bounds`, `bounds_source`, slice ledger (`lifetime_slices`, `balance_slices`, `full_cakes`, `baker_rank`, `last_seq`), active treats, equipped chips (including overlay `url`, `anchor`, `scale`, `offset_x`, `offset_y`, `rotation_deg` when a PNG mapping exists), and `state_hash`. No install id, feedback, or cake names. |
| `GET /v1/avatar/events` | Server-Sent Events for the live avatar stage. Same `event: update` feed and 25s keepalive as `GET /v1/events`. |
| `GET /v1/avatar.svg` | Current avatar as `image/svg+xml` with CSP `default-src 'none'`. |
| `GET /v1/avatar.png` | Current vendored portrait as `image/png` with CSP `default-src 'none'`. Missing portrait bytes fall back to the SVG compositor with the same CSP, `nosniff`, and `no-store` headers. |
| `GET /v1/avatar/sprite.png` | Current character sprite sheet. Query `action=idle|wave|celebrate|floss|shuffle|victory` (default `idle`). Same PNG headers. 400 if the clip is unknown. Missing emote bytes fall back to `celebrate`, then `idle`. |
| `GET /v1/avatar/portraits/{id}` | One vendored portrait by manifest id (`aesthetica` or `aesthetica.png`). Same PNG headers. Does not change the current avatar. 404 for an unknown id. |
| `GET /v1/avatar/sprites/{id}/{clip}` | One offline-baked sprite sheet (`idle`, `wave`, `celebrate`, `floss`, `shuffle`, or `victory`, with or without `.png`). Same PNG headers. 400 for an unknown clip. 404 for an unknown id. Missing emote bytes fall back to `celebrate`, then `idle`. |
| `PATCH /v1/avatar` | Partial avatar body. Omitted fields keep the current value. `""` in an equipped slot clears it. 200 returns the saved state. 400 for unknown keys or unknown `character`. 422 `invalid` for unowned items, bad slots, or off-palette colors. 409 `rank-locked` if Baker Rank is too low. Default `character` is SHA-256(`llmcake-avatar:` \|\| raw install id), first 8 bytes as big-endian uint64, modulo the lexicographically sorted manifest ids. |
| `POST /v1/gear/{id}` | Body `{"equip":true|false}`. 201 on purchase or toggle. 409 `rank-locked` if Baker Rank is below `min_rank`. 422 `insufficient` if the install cannot pay. |
| `POST /v1/gear/buy` | Body `{"item_id":"..."}`. Purchases and equips an item (same status codes and CSRF checks as `POST /v1/gear/{id}`). |
| `POST /v1/gear/wishlist` | Body `{"item_id":"..."}` (empty string clears pin). 200 returns `{"wishlist_id":"..."}`. |
| `POST /v1/gear/treat` | Body `{"treat_id":"frosting-refill"|"studio-tab"|"hobby-club"}`. 201 activates or extends a timed Bakery Treat (Cake Sink) using an atomic slice balance check. 402 `insufficient-slices` if balance is too low. |
| `GET /v1/bowl` | Current verified-work Mixing Bowl: `ingredients`, `counts` (`flour`, `sugar_eggs`, `frosting`), `points`, `bake_threshold` (`3`), `ready_to_bake`, `golden_candle`, and predicted `slice_quality` (`light`, `solid`, `gold-frosted`). |
| `POST /v1/bowl/ingredients` | Body `{"tier":"light"|"medium"|"complex","gate":"tests-green","verified":true,"efficient":false,"looped":false,"note":"..."}`. 201 adds verified ingredients (capped at 32 entries). 422 `unverified` if `verified` is false; 422 `runaway-loop` if `looped` is true. |
| `POST /v1/bowl/bake` | Bakes the Mixing Bowl once `points >= 3`: atomically awards 1 real cake slice into the ledger, resets the bowl, and returns 201 with `claim`, `slice_quality`, `points`, `golden_candle`, `balance`, and `bowl`. 409 `bowl-not-ready` if under threshold. |
| `GET /v1/feed` | The local claim log. Same body as `GET /v1/claims`. |
| `GET /v1/events` | Server-Sent Events (`text/event-stream`) live feed. Emits `event: update` with `{"kind":"claim"|"bowl"|"gear"|"treat","cake_name":...}` on mutations and `: ping` keepalives every 25s (capped at 32 subscribers). |
| `GET /v1/health` | `{"ok":true}`. |
| `GET /` | Front page. |
| `GET /avatars` | Avatar library page. |
| `GET /app/` | Claim bench and living cake wardrobe. |
| `GET /app/avatars` | Avatar library on the claim bench. |
| `GET /app/avatar` | Live animated avatar stage. |

Refusal tokens include `empty`, `too-long`, `no-positive-phrase`, `negated`, `nullified`, `invalid-characters`, and `not-kind`. The bench maps those tokens to sentences. Unknown failures use "The cake did not go through. Try again."

All write `POST` and `PATCH` endpoints enforce `Content-Type: application/json`, `Sec-Fetch-Site` (rejecting `cross-site` with 403), and loopback `Origin` checks.

The front page and `/app/` read balance, gear, and feed from these routes. A failed fetch does not invent a balance.
