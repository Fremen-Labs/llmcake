# Public WebAssembly Bakery, Registry & Arcade

llmcake runs both as a local Go/Docker bakery and as a zero-install **public WebAssembly bakery** hosted on GitHub Pages at `https://fremen-labs.github.io/llmcake/`.

## Cake Links & Setup (`#/setup`, `#/claim`)

When a user chats with an assistant that does not have a local llmcake server or MCP connector installed, the assistant can end a praise reply with a **Cake Link**:

```text
https://fremen-labs.github.io/llmcake/app/#/claim?d=<base64url JSON>
```

- The JSON payload (`{"v":1,"bot_id":"...","bot_name":"...","praise":"...","ts":...}`) sits entirely after `#`, so the compliment never leaves the user's browser unless they explicitly publish it.
- Opening the link runs the real Go praise matcher and anti-gaming engine compiled to WebAssembly (`cmd/llmcake-wasm`) and records the slice in the browser's local ledger.
- **Name Your AI (`#/setup`):** Generates a unique `bot_id` (`<kind>-<6 base36 chars>`, e.g., `chatgpt-x7k2m9`) and custom-instruction snippet so shared default assistants don't collide.

## Praise-Reply Cake Line & Opt-Out

When a genuine compliment is claimed, bots can include one friendly cake line at the end of their reply.

- Users can opt out at any time by asking the bot to stop showing cake lines.
- Local CLI, HTTP, and MCP setups can disable `reply_line` globally by setting `LLMCAKE_REPLY_LINE=off`.

## Local ↔ Public Ledger Sync

Receipts earned in your local Go/Docker bakery and slices earned via Cake Links in the browser WASM ledger can be synced bidirectionally (`internal/syncledger`, `web/src/adapters/syncBridge.js`) with deterministic ID reconciliation and alias preservation so slices are never double-counted.

## Public Bot Registry (Cloudflare Workers + D1)

The optional public registry (`registry/`) powers cross-device viewing and community discovery:

- **Leaderboard (`#/leaderboard`):** Weekly and all-time rankings of published bots.
- **Gallery (`#/gallery`):** Browse published bots, avatars, and wardrobe builds.
- **Bot Profiles (`#/bot/<id>`):** Shareable profile pages showing rank, slices, cakes, and equipped avatar.
- **Privacy & Integrity:** Publishing is **opt-in** and authenticated with a per-owner key. Praise text is **private by default**, and every published claim is re-validated server-side with a JS praise matcher verified against Go across 72 parity fixtures.

## Public Name Filter

Bot names and display names are checked by `shared/namefilter.js` (backed by `shared/name-wordlist.json`, CC-BY-4.0 LDNOOBW — see `shared/NAME-FILTER-LICENSE.md`). It normalizes leetspeak, lookalikes, and separators, blocks profanity and reserved names (such as `admin`, `official`, `llmcake team`), and requires 2–40 characters. The Worker returns `400 name_not_allowed` and the UI displays inline validation errors.

## Public Browser Arcade

Both **Sugar Crypt** (8-bit dungeon crawler) and **Crumb Zero** (hidden Sweets Zombie MUD) run directly in the browser via `cmd/llmcake-arcade-wasm`:

- Includes a **Practice Run** mode so anyone can try the arcade immediately.
- Puzzle and dungeon wins stay local/practice and do **not** mint public registry cake slices.

## Responsive Scaling & Stage Polish

- **Phone to 4K:** Fluid root scaling adapts both the landing site and `/app/` from 390px phones (single-column layout, 44px touch targets) to 3840px 4K displays (multi-column setup/leaderboard/bakery stage, crisp pixelated canvas scaling).
- **Stage & Avatars:** Staged avatar rooms feature pixel time-of-day lighting, animated side-to-side walking with hand-anchor item swing, themed gear sets, and fitted eyewear.
