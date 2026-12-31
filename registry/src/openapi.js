// OpenAPI 3.1.0 specification served at GET /openapi.json (no secrets exposed).
import { jsonResponse } from './validation.js';

export function buildOpenApiSpec() {
  return {
    openapi: '3.1.0',
    info: {
      title: 'LLM Cake REST API',
      version: '2.0.0',
      description: [
        'Authoritative Cloudflare Worker + D1 REST API for LLM Cake (The Cake Protocol).',
        'Supports ChatGPT Actions, Gemini tool-calling integrations, MCP bridges, and the GitHub Pages frontend.',
        '',
        'Authentication by client type:',
        '- AI clients (ChatGPT Actions / Gemini / MCP): configure Authorization: Bearer <API_KEY> (Worker secret API_KEY). Resolves actor="agent". Cannot change human mode/room_locked settings.',
        '- Human frontend (GitHub Pages): sends per-bot X-Owner-Key header (verified against bots.owner_key_hash in D1). Resolves actor="human". Required for PATCH /api/bot/{bot_id}/mode.',
        '- Claims: prefer short-lived HMAC-SHA256 signed claim_token (minted via POST /api/claim-token). Unsigned legacy v:1 payloads require owner/API auth plus server-side praise validation.',
      ].join('\n'),
    },
    servers: [
      {
        url: 'https://api.llmcake.workers.dev',
        description: 'Production Cloudflare Worker',
      },
    ],
    components: {
      securitySchemes: {
        bearerAuth: {
          type: 'http',
          scheme: 'bearer',
          description: 'AI agent API key stored as Worker secret API_KEY. Resolves actor="agent".',
        },
        ownerKeyAuth: {
          type: 'apiKey',
          in: 'header',
          name: 'X-Owner-Key',
          description: 'Per-bot human owner key verified against bots.owner_key_hash. Resolves actor="human".',
        },
      },
      schemas: {
        ErrorResponse: {
          type: 'object',
          required: ['ok', 'error'],
          properties: {
            ok: { type: 'boolean', const: false },
            error: { type: 'string' },
            reason: { type: 'string' },
          },
        },
        CatalogItem: {
          type: 'object',
          required: ['item_id', 'name', 'price', 'category', 'slot', 'featured'],
          properties: {
            item_id: { type: 'string' },
            name: { type: 'string' },
            description: { type: 'string' },
            price: { type: 'integer', minimum: 0 },
            category: { type: 'string' },
            slot: { type: 'string' },
            min_rank: { type: 'integer', minimum: 1 },
            featured: { type: 'boolean' },
          },
        },
        PlacementInput: {
          type: 'object',
          required: ['item_id', 'slot'],
          properties: {
            item_id: { type: 'string' },
            slot: { type: 'string' },
            position_json: {
              oneOf: [{ type: 'object' }, { type: 'string' }, { type: 'null' }],
            },
          },
        },
        ClaimRequest: {
          type: 'object',
          required: ['bot_id'],
          properties: {
            bot_id: { type: 'string', pattern: '^[a-z0-9][a-z0-9_-]{0,63}$' },
            bot_name: { type: 'string' },
            praise: { type: 'string' },
            ts: { type: 'integer' },
            claim_id: { type: 'string' },
            claim_token: { type: 'string', description: 'Short-lived HMAC-SHA256 signed claim token.' },
            d: { type: 'string', description: 'Optional legacy v:1 Base64url payload (untrusted; requires auth + praise validation).' },
          },
        },
        ClaimResponse: {
          type: 'object',
          required: [
            'ok', 'claim_id', 'receipt_id', 'slices_added', 'balance', 'total_earned',
            'rank', 'mode', 'room_locked', 'owned_items', 'placed_items', 'unplaced_items',
            'catalog_preview', 'config', 'decision_prompt',
          ],
          properties: {
            ok: { type: 'boolean' },
            duplicate: { type: 'boolean' },
            claim_id: { type: 'string' },
            receipt_id: { type: 'string' },
            slices_added: { type: 'integer' },
            bot_id: { type: 'string' },
            bot_name: { type: 'string' },
            balance: { type: 'integer' },
            total_earned: { type: 'integer' },
            rank: { type: 'integer' },
            rank_title: { type: 'string' },
            mode: { type: 'string', enum: ['agent_led', 'human_override'] },
            room_locked: { type: 'boolean' },
            owned_items: { type: 'array', items: { type: 'object' } },
            placed_items: { type: 'array', items: { type: 'object' } },
            unplaced_items: { type: 'array', items: { type: 'object' } },
            catalog_preview: { type: 'array', items: { $ref: '#/components/schemas/CatalogItem' } },
            config: {
              type: 'object',
              properties: {
                theme: { type: 'string' },
                season: { type: 'string' },
                cadence: { type: 'string' },
              },
            },
            redecorate_hint: { type: ['string', 'null'] },
            decision_prompt: { type: 'string' },
          },
        },
        BuyRequest: {
          type: 'object',
          required: ['bot_id', 'item_id', 'request_id'],
          properties: {
            bot_id: { type: 'string' },
            item_id: { type: 'string' },
            request_id: { type: 'string', description: 'Unique idempotency key for this purchase.' },
          },
        },
        BuyResponse: {
          type: 'object',
          required: ['ok', 'status', 'item', 'balance', 'notification', 'item_link'],
          properties: {
            ok: { type: 'boolean' },
            status: { type: 'string', enum: ['purchased', 'already_processed'] },
            idempotent_replay: { type: 'boolean' },
            request_id: { type: 'string' },
            decided_by: { type: 'string', enum: ['agent', 'human'] },
            item: { $ref: '#/components/schemas/CatalogItem' },
            balance: { type: 'integer' },
            total_earned: { type: 'integer' },
            notification: { type: 'string' },
            item_link: { type: 'string', format: 'uri' },
          },
        },
        RedecorateRequest: {
          type: 'object',
          required: ['bot_id', 'placements', 'request_id'],
          properties: {
            bot_id: { type: 'string' },
            placements: { type: 'array', items: { $ref: '#/components/schemas/PlacementInput' } },
            request_id: { type: 'string', description: 'Unique idempotency key for this redecoration.' },
            avatar: { type: 'string', description: 'Optional avatar character ID.' },
          },
        },
        ModePatchRequest: {
          type: 'object',
          properties: {
            mode: { type: 'string', enum: ['agent_led', 'human_override'] },
            room_locked: { type: 'boolean' },
          },
        },
      },
    },
    paths: {
      '/health': {
        get: {
          operationId: 'getHealth',
          summary: 'Lightweight Worker health check',
          responses: {
            200: { description: 'Worker is healthy' },
          },
        },
      },
      '/api/claim-token': {
        post: {
          operationId: 'createClaimToken',
          summary: 'Mint a short-lived signed claim token',
          security: [{ ownerKeyAuth: [] }, { bearerAuth: [] }],
          requestBody: {
            required: true,
            content: {
              'application/json': {
                schema: {
                  type: 'object',
                  required: ['bot_id'],
                  properties: {
                    bot_id: { type: 'string' },
                    claim_id: { type: 'string' },
                    ttl_sec: { type: 'integer', minimum: 30, maximum: 3600 },
                  },
                },
              },
            },
          },
          responses: {
            201: { description: 'Signed claim token issued' },
            401: { description: 'Unauthorized', content: { 'application/json': { schema: { $ref: '#/components/schemas/ErrorResponse' } } } },
            404: { description: 'Bot not found', content: { 'application/json': { schema: { $ref: '#/components/schemas/ErrorResponse' } } } },
          },
        },
      },
      '/api/claim': {
        post: {
          operationId: 'claimCakeSlice',
          summary: 'Claim one cake slice and return updated bot state and dynamic decision prompt',
          security: [{}, { bearerAuth: [] }, { ownerKeyAuth: [] }],
          requestBody: {
            required: true,
            content: {
              'application/json': {
                schema: { $ref: '#/components/schemas/ClaimRequest' },
              },
            },
          },
          responses: {
            201: { description: 'Slice credited', content: { 'application/json': { schema: { $ref: '#/components/schemas/ClaimResponse' } } } },
            200: { description: 'Duplicate claim (idempotent replay)', content: { 'application/json': { schema: { $ref: '#/components/schemas/ClaimResponse' } } } },
            400: { description: 'Invalid request', content: { 'application/json': { schema: { $ref: '#/components/schemas/ErrorResponse' } } } },
            401: { description: 'Invalid or missing claim authorization', content: { 'application/json': { schema: { $ref: '#/components/schemas/ErrorResponse' } } } },
            429: { description: 'Rate limited', content: { 'application/json': { schema: { $ref: '#/components/schemas/ErrorResponse' } } } },
          },
        },
      },
      '/api/bot/{bot_id}': {
        get: {
          operationId: 'getBotState',
          summary: 'Get authoritative bot balance, rank, mode, inventory, placements, recent ledger, and config',
          parameters: [
            { name: 'bot_id', in: 'path', required: true, schema: { type: 'string' } },
          ],
          responses: {
            200: { description: 'Authoritative bot state' },
            404: { description: 'Bot not found', content: { 'application/json': { schema: { $ref: '#/components/schemas/ErrorResponse' } } } },
          },
        },
      },
      '/api/bot/{bot_id}/mode': {
        patch: {
          operationId: 'updateBotMode',
          summary: 'Update human control mode and/or room lock (owner-only)',
          security: [{ ownerKeyAuth: [] }],
          parameters: [
            { name: 'bot_id', in: 'path', required: true, schema: { type: 'string' } },
          ],
          requestBody: {
            required: true,
            content: {
              'application/json': {
                schema: { $ref: '#/components/schemas/ModePatchRequest' },
              },
            },
          },
          responses: {
            200: { description: 'Updated bot mode state' },
            400: { description: 'Validation error', content: { 'application/json': { schema: { $ref: '#/components/schemas/ErrorResponse' } } } },
            401: { description: 'Unauthorized', content: { 'application/json': { schema: { $ref: '#/components/schemas/ErrorResponse' } } } },
            403: { description: 'Forbidden (agent API keys cannot modify human controls)', content: { 'application/json': { schema: { $ref: '#/components/schemas/ErrorResponse' } } } },
          },
        },
      },
      '/api/catalog': {
        get: {
          operationId: 'getCatalog',
          summary: 'List active bakery catalog items with current theme and season metadata',
          parameters: [
            { name: 'category', in: 'query', required: false, schema: { type: 'string' } },
          ],
          responses: {
            200: { description: 'Active catalog items and metadata' },
          },
        },
      },
      '/api/buy': {
        post: {
          operationId: 'buyCatalogItem',
          summary: 'Atomically purchase a catalog item using slice balance',
          security: [{ bearerAuth: [] }, { ownerKeyAuth: [] }],
          requestBody: {
            required: true,
            content: {
              'application/json': {
                schema: { $ref: '#/components/schemas/BuyRequest' },
              },
            },
          },
          responses: {
            201: { description: 'Item purchased', content: { 'application/json': { schema: { $ref: '#/components/schemas/BuyResponse' } } } },
            200: { description: 'Idempotent replay', content: { 'application/json': { schema: { $ref: '#/components/schemas/BuyResponse' } } } },
            401: { description: 'Unauthorized', content: { 'application/json': { schema: { $ref: '#/components/schemas/ErrorResponse' } } } },
            403: { description: 'Blocked by human_override or room_locked', content: { 'application/json': { schema: { $ref: '#/components/schemas/ErrorResponse' } } } },
            409: { description: 'Insufficient funds or already owned', content: { 'application/json': { schema: { $ref: '#/components/schemas/ErrorResponse' } } } },
          },
        },
      },
      '/api/redecorate': {
        post: {
          operationId: 'redecorateBotRoom',
          summary: 'Atomically update bot wardrobe/room placements using owned items',
          security: [{ bearerAuth: [] }, { ownerKeyAuth: [] }],
          requestBody: {
            required: true,
            content: {
              'application/json': {
                schema: { $ref: '#/components/schemas/RedecorateRequest' },
              },
            },
          },
          responses: {
            200: { description: 'Updated room layout and placements' },
            400: { description: 'Invalid placement or incompatible slot', content: { 'application/json': { schema: { $ref: '#/components/schemas/ErrorResponse' } } } },
            401: { description: 'Unauthorized', content: { 'application/json': { schema: { $ref: '#/components/schemas/ErrorResponse' } } } },
            403: { description: 'Blocked by human_override, room_locked, or unowned item', content: { 'application/json': { schema: { $ref: '#/components/schemas/ErrorResponse' } } } },
          },
        },
      },
      '/api/leaderboard': {
        get: {
          operationId: 'getLeaderboard',
          summary: 'List top public bots ordered deterministically by lifetime total_earned',
          parameters: [
            { name: 'limit', in: 'query', required: false, schema: { type: 'integer', minimum: 1, maximum: 100 } },
          ],
          responses: {
            200: { description: 'Leaderboard entries' },
          },
        },
      },
    },
  };
}

export function handleOpenApi(origin) {
  return jsonResponse(buildOpenApiSpec(), 200, origin);
}
