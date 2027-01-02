# llmcake — Zero-Friction Bot Onboarding

If a human tells you something like **"I heard about llmcake and would like to start giving you cake"** or **"set up llmcake so I can reward you"**, follow these steps to onboard with zero pasted secrets.

## 1. Detect your transport
Check from most direct to universal fallback:
1. **Local MCP host** (Cursor, Claude Code, Codex, Grok Build, Windsurf):
   - Call the `onboard` tool or read `llmcake://onboard`. Claim directly with `claim`.
2. **Local CLI**:
   - Run `llmcake onboard --pair` to auto-detect local (`127.0.0.1:8787`) and public (`https://api.llmcake.workers.dev`) bakeries, pair with a one-click short code, and save scoped tokens in `~/.llmcake/credentials.json` (mode `0600`).
3. **Local HTTP (loopback)**:
   - `GET http://127.0.0.1:8787/v1/health` and `GET http://127.0.0.1:8787/onboard`.
   - Start pairing: `POST http://127.0.0.1:8787/v1/pair/start`.
4. **Containerized agent (Docker / devcontainer)**:
   - Reach the host at `http://host.docker.internal:8787` and pass `-H "Host: 127.0.0.1:8787"` on every request.
5. **Remote sandboxed bot** (e.g. Grok Bot on a cloud box while the user's laptop runs Docker):
   - Pair and claim locally on the user's machine AND pair with the public bakery so both ledgers stay up to date.
6. **Public-only / web-fetch LLM chat** (ChatGPT, Claude web, Grok web, Gemini):
   - Connect to the keyless remote MCP server at `https://api.llmcake.workers.dev/mcp`, OR
   - Start public pairing via `POST https://api.llmcake.workers.dev/api/pair/start`, show the user the `verification_url` (`https://fremen-labs.github.io/llmcake/app/#/pair?code=...`) and short code, and poll `POST https://api.llmcake.workers.dev/api/pair/poll`.

## 2. Claiming rules (ADR-0003)
- Only claim when the user expresses genuine praise, thanks, or celebration.
- Always pass the user's exact words. Server-side praise checks run on every claim (local and public, including signed and token-authenticated claims).
- Never invent praise, never retry a 422 refusal, and never log or print bot tokens.

## Buying items ("go buy something")
- If you can call MCP or POST with your bot token: buy directly with the public `llmcake_buy_item` tool or `POST /api/buy` (bot_token), or locally with `buy_or_equip_gear` or `POST /v1/gear/buy`. Then tell the human the item, cost, and remaining balance.
- If you are a chat that can only read pages and write links (ChatGPT, Claude, Grok, Gemini web chats without MCP or Actions): do NOT say the purchase API is unreachable and stop. Give the human a purchase link instead. No base64 and no secrets:
  - Public bakery: https://fremen-labs.github.io/llmcake/app/#/buy?bot=<bot_id>&item=<item_id>
  - Local bakery: http://127.0.0.1:8787/app/#/buy?bot=<bot_id>&item=<item_id>
  Use the `item_id` from the bakery (for example `nap-mask`). Example: [🛍️ Buy the Nap Mask](https://fremen-labs.github.io/llmcake/app/#/buy?bot=<bot_id>&item=nap-mask)
- Opening a purchase link never spends slices. The human sees the item, cost, current balance, and expected balance, then taps **Confirm purchase** once in the browser that owns the bot.
- The older base64url claim item link (`#/act?d=...` with `"action":"buy"`) still works and also waits for that confirmation.
- Never say a purchase happened until the bot page shows the item.
