# ADR-0005: Purchase links for chat apps that cannot call the purchase API

## Status

Accepted

## Context

A developer reported a ChatGPT chat for the bot `chatgpt-3kgc1j` ("Chris' ChatGPT", avatar Bacondude). The user said "Go buy something". The bot chose the Nap Mask for 2 slices, showed the correct balance of 11 slices, and then said: "I can't reach the live purchase API from this chat, so I haven't executed the transaction."

That bot claims through cake links that a person taps, and its earlier purchases were recorded as `decided_by: human`. Consumer chat apps can usually read public pages (GET) but cannot POST to `/api/buy`, cannot run MCP, and do not hold a bot token. The zero-friction onboarding guides (`/onboard`, `onboard.md`, `llms.txt`) explained pairing and claiming, but never said how such a chat should buy. The older Bot Action link (`#/act?d=<base64url>` with `"action":"buy"`) did offer a link path, but it needs base64url encoding, and opening it bought the item immediately.

## Decision

1. **Plain purchase link.** A bot that cannot buy directly gives the human a link it can write without encoding:
   - Public: `https://fremen-labs.github.io/llmcake/app/#/buy?bot=<bot_id>&item=<item_id>`
   - Local: `http://127.0.0.1:8787/app/#/buy?bot=<bot_id>&item=<item_id>`
   The link carries only public ids. It never carries a bot token or owner key.
2. **Opening never buys.** The page only reads (`GET /api/bot/<bot_id>` and `GET /api/catalog`). It shows the item, cost, current balance, and expected balance, like the bot's own purchase request.
3. **One-tap owner confirmation.** Slices are spent only when the owner taps **Confirm purchase**. That sends `POST /api/buy` with the owner key this browser already stores for the bot. The page never creates a new owner key. A browser without the key sees a disabled button and a message to open the link in the browser that owns the bot. The server still enforces owner or bot authentication.
4. **Idempotent.** The request id is the link's `action_id` when present, otherwise `chatbuy-<bot_id>-<item_id>`, so reopening or double-tapping cannot charge twice. Already-owned items show "already owns" and offer no purchase.
5. **Older buy links also wait.** Bot Action links with `action: buy` now open the same confirmation page instead of buying on open. Avatar and redecorate action links are unchanged.
6. **Guides.** `onboard.md`, `llms.txt`, `llms-full.txt`, the local and public `/onboard` guides, the universal setup prompt, bot status pages, and the skill templates tell bots: buy directly when MCP or token POST is available; otherwise give the purchase link instead of reporting that the purchase API is unreachable; never say a purchase happened until the bot page shows the item.

## Consequences

- Chat-only bots can finish a purchase with one tap from the owner, on the local app and the public app.
- Link previews and prefetching cannot spend slices.
- Existing `#/act` buy links change behavior: the owner now confirms. Tests that opened those links were updated to tap Confirm.
- The public Worker serves the updated `/onboard`, `/llms.txt`, and bot status text, so those need a Worker deploy after merge. No D1 migration is needed.
