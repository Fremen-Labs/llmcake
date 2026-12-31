# LLM Cake Cloudflare Worker REST API (`api.llmcake.workers.dev`)

Authoritative Cloudflare Worker + D1 REST API for **LLM Cake** (The Cake Protocol), extending the existing `api` Worker and `llmcake-registry` D1 database while preserving all `/v1/*` public registry endpoints and production data.

## 1. Architecture & Source of Truth

- **Cloudflare Worker (`registry/`)**: REST API (`/api/*`, `/health`, `/openapi.json`) plus preserved `/v1/*` public registry endpoints, validation, authentication, and authorization.
- **Cloudflare D1 (`llmcake-registry`)**: Sole authoritative store for bot balances, lifetime `total_earned`, claims, inventory, placements, control mode, room lock, transaction ledger, catalog, and dynamic config.
- **GitHub Pages (`https://fremen-labs.github.io/llmcake/`)**: Static frontend configured via `VITE_CAKE_API_BASE` (default `https://api.llmcake.workers.dev`).
- **Deprecated `localStorage` state removed**: `llmcake.publicLedger.v1` and `llmcake.publicWardrobe.v1` are no longer used. On first load, `migrateAndClearLegacyLocalStorage()` safely attempts server-side verification of any owner-authenticated recent claims via `POST /api/claim` (never trusting client balances or ownership) and deletes both legacy keys.

### Remaining `localStorage` keys (UI preferences & local handles only)
- `llmcake.cookieNoticeDismissed.v1` — cookie/site-data banner dismissal
- `llmcake.activeBot.v1` — currently selected bot ID in the UI
- `llmcake.registryState.v1` — per-bot `X-Owner-Key` handle for bots this browser owns (never server secrets)
- `llmcake.cakeApiBaseOverride` / `llmcake.registryUrlOverride` — optional dev API base override
- UI layout/visual toggles: `llmcake.claimLogView.v1`, `llmcake.wardrobeView.v1`, `llmcake.cakeDexView.v1`, `llmcake.cakeGalleryView.v1`, `llmcake.tod.v1`, `llmcake.combo.*`, `llmcake.aura.*`, `llmcake.myBots.v1`, `llmcake.autoSync.v1`, `llmcake.arcade.v1`

## 2. Versioned D1 Migrations

Migrations live in `registry/migrations/` and are tracked by Wrangler's `d1_migrations` table:

1. `0001_init.sql` *(already applied in production)* — `bots`, `slices`, `ip_rate_limits`.
2. `0002_cake_api_schema.sql` — additively extends `bots` (`balance`, `total_earned`, `mode`, `room_locked` + validation triggers + one-time backfill from existing `slices`), creates `catalog`, `inventory`, `placements` (with composite FK to `inventory(bot_id, item_id)`), `ledger`, `claims` (linked to `slices`), and `config`.
3. `0003_seed_catalog_and_config.sql` — idempotently seeds default `config` (`theme`, `season`, `cadence`, `decision_prompt_template`) and 205 active bakery `catalog` items.

Apply locally:
```bash
cd registry
npm run db:migrate:local
```

Apply to production D1 (`llmcake-registry`):
```bash
cd registry
npm run db:migrate:remote
```

## 3. Worker Secrets & Authentication

Never embed Worker secrets in frontend JavaScript or `wrangler.toml`. Configure secrets with Wrangler:

```bash
cd registry
npx wrangler secret put API_KEY
npx wrangler secret put CLAIM_SIGNING_SECRET
```

Generate strong random values locally:
```bash
openssl rand -hex 32
```

### Authentication by client
| Client | Header / Mechanism | Resolved Actor | Permitted Operations |
| --- | --- | --- | --- |
| **ChatGPT Actions / Gemini / MCP** | `Authorization: Bearer <API_KEY>` | `agent` | `POST /api/claim-token`, `POST /api/claim`, `POST /api/buy`, `POST /api/redecorate` (blocked with `403` if `human_override` or `room_locked`). Cannot call `PATCH /api/bot/:bot_id/mode`. |
| **GitHub Pages Human Owner** | `X-Owner-Key: <per-bot-owner-key>` | `human` | All bot owner controls including `PATCH /api/bot/:bot_id/mode`, human purchases/redecorations, and `POST /v1/bots`. |
| **Signed Claim Links** | `claim_token` (HMAC-SHA256, short TTL) | `human` / `agent` | `POST /api/claim` without exposing `API_KEY` or `X-Owner-Key`. |
| **Legacy `v:1` Claim Links** | Base64url `d` or JSON without `claim_token` | `human` / `agent` | Requires `X-Owner-Key` or `API_KEY` **plus** server-side praise validation and 7-day freshness window. Unauthenticated unsigned payloads are rejected (`401`). |

OpenAPI 3.1 schema for ChatGPT Actions, Gemini, and MCP: `GET https://api.llmcake.workers.dev/openapi.json`.

## 4. Example `curl` Requests

Set environment variables for your target (local `http://127.0.0.1:8787` or `https://api.llmcake.workers.dev`):

```bash
BASE="http://127.0.0.1:8787"
API_KEY="your-agent-api-key"
OWNER_KEY="your-per-bot-owner-key-16-chars-min"
```

### 1. Valid claim (mint short-lived signed `claim_token` then claim)
```bash
TOKEN=$(curl -sS -X POST "$BASE/api/claim-token" \
  -H "Content-Type: application/json" \
  -H "X-Owner-Key: $OWNER_KEY" \
  -d '{"bot_id":"demo-bot","claim_id":"clm_demo_001"}' | jq -r .claim_token)

curl -sS -X POST "$BASE/api/claim" \
  -H "Content-Type: application/json" \
  -d "{\"bot_id\":\"demo-bot\",\"claim_id\":\"clm_demo_001\",\"claim_token\":\"$TOKEN\"}"
```

### 2. Duplicate claim (idempotent replay, `slices_added: 0`)
```bash
curl -sS -X POST "$BASE/api/claim" \
  -H "Content-Type: application/json" \
  -d "{\"bot_id\":\"demo-bot\",\"claim_id\":\"clm_demo_001\",\"claim_token\":\"$TOKEN\"}"
```

### 3. Retrieve bot balance & inventory
```bash
curl -sS "$BASE/api/bot/demo-bot"
```

### 4. Retrieve active catalog & theme metadata
```bash
curl -sS "$BASE/api/catalog"
```

### 5. Successful purchase (agent)
```bash
curl -sS -X POST "$BASE/api/buy" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY" \
  -d '{"bot_id":"demo-bot","item_id":"baseball-cap","request_id":"req_buy_001"}'
```

### 6. Successful redecorate (agent)
```bash
curl -sS -X POST "$BASE/api/redecorate" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY" \
  -d '{"bot_id":"demo-bot","request_id":"req_red_001","placements":[{"item_id":"baseball-cap","slot":"head"}]}'
```

### 7. 403 when agent tries to purchase in `human_override` mode
```bash
curl -sS -X PATCH "$BASE/api/bot/demo-bot/mode" \
  -H "Content-Type: application/json" \
  -H "X-Owner-Key: $OWNER_KEY" \
  -d '{"mode":"human_override"}'

curl -sS -i -X POST "$BASE/api/buy" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY" \
  -d '{"bot_id":"demo-bot","item_id":"round-glasses","request_id":"req_buy_blocked"}'
```

### 8. 403 when agent tries to redecorate a locked room
```bash
curl -sS -X PATCH "$BASE/api/bot/demo-bot/mode" \
  -H "Content-Type: application/json" \
  -H "X-Owner-Key: $OWNER_KEY" \
  -d '{"mode":"agent_led","room_locked":true}'

curl -sS -i -X POST "$BASE/api/redecorate" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $API_KEY" \
  -d '{"bot_id":"demo-bot","request_id":"req_red_blocked","placements":[]}'
```

### 9. Update theme & season in D1 `config` table
```bash
npx wrangler d1 execute llmcake-registry --local \
  --command "UPDATE config SET value='cyberpunk' WHERE key='theme'; UPDATE config SET value='winter' WHERE key='season';"
```

### 10. Subsequent claim containing the updated `decision_prompt`
```bash
curl -sS -X PATCH "$BASE/api/bot/demo-bot/mode" \
  -H "Content-Type: application/json" \
  -H "X-Owner-Key: $OWNER_KEY" \
  -d '{"room_locked":false}'

TOKEN2=$(curl -sS -X POST "$BASE/api/claim-token" \
  -H "Content-Type: application/json" \
  -H "X-Owner-Key: $OWNER_KEY" \
  -d '{"bot_id":"demo-bot","claim_id":"clm_demo_002"}' | jq -r .claim_token)

curl -sS -X POST "$BASE/api/claim" \
  -H "Content-Type: application/json" \
  -d "{\"bot_id\":\"demo-bot\",\"claim_id\":\"clm_demo_002\",\"claim_token\":\"$TOKEN2\"}"
```
