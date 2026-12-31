import assert from 'node:assert/strict';
import { execFileSync, spawn } from 'node:child_process';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';
import { fileURLToPath } from 'node:url';
import { signClaimToken } from '../src/auth.js';

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const registryDir = path.resolve(__dirname, '..');
const PORT = 8798;
const BASE = `http://127.0.0.1:${PORT}`;
const ORIGIN_OK = 'https://fremen-labs.github.io';
const ORIGIN_BAD = 'https://evil.example.com';

const TEST_API_KEY = 'test-agent-api-key-9f8e7d6c5b4a3210';
const TEST_CLAIM_SECRET = 'test-claim-signing-secret-1234567890abcdef';
const OWNER_KEY = 'owner-secret-key-for-testing-12345678';
const WRONG_OWNER_KEY = 'wrong-owner-secret-key-testing-87654321';

const persistDir = fs.mkdtempSync(path.join(os.tmpdir(), 'llmcake-api-test-'));

function runWrangler(args) {
  return execFileSync('npx', ['wrangler', ...args], {
    cwd: registryDir,
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'pipe'],
  });
}

function d1Exec(sql) {
  return runWrangler(['d1', 'execute', 'llmcake-registry', '--local', '--persist-to', persistDir, '--command', sql]);
}

async function waitForHealth(timeoutMs = 20000) {
  const deadline = Date.now() + timeoutMs;
  while (Date.now() < deadline) {
    try {
      const res = await fetch(`${BASE}/health`);
      if (res.ok) return;
    } catch {
      // retry
    }
    await new Promise((r) => setTimeout(r, 250));
  }
  throw new Error('wrangler dev did not become healthy in time');
}

async function api(method, urlPath, { body, origin = ORIGIN_OK, ownerKey, bearer, ip = '198.51.100.10' } = {}) {
  const headers = {};
  if (origin !== null) headers['Origin'] = origin;
  if (ownerKey) headers['X-Owner-Key'] = ownerKey;
  if (bearer) headers['Authorization'] = `Bearer ${bearer}`;
  if (ip) headers['CF-Connecting-IP'] = ip;
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  const res = await fetch(`${BASE}${urlPath}`, {
    method,
    headers,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });
  const text = await res.text();
  let json = null;
  try {
    json = text ? JSON.parse(text) : null;
  } catch {
    json = { raw: text };
  }
  return { status: res.status, headers: res.headers, json };
}

console.log('1. Applying 0001_init.sql and seeding production-like rows...');
const sql0001 = fs.readFileSync(path.join(registryDir, 'migrations', '0001_init.sql'), 'utf8');
const tmpInitFile = path.join(persistDir, 'init_0001.sql');
fs.writeFileSync(tmpInitFile, sql0001);
runWrangler(['d1', 'execute', 'llmcake-registry', '--local', '--persist-to', persistDir, '--file', tmpInitFile]);

// Record 0001_init.sql in d1_migrations just like production D1 has it.
d1Exec(`
  CREATE TABLE IF NOT EXISTS d1_migrations (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT UNIQUE,
    applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP NOT NULL
  );
  INSERT OR IGNORE INTO d1_migrations (name) VALUES ('0001_init.sql');
  INSERT INTO bots (bot_id, display_name, assistant_kind, avatar_config, created_at, updated_at, public, owner_key_hash)
  VALUES
    ('grok-bot', 'Grok Bot', 'grok', '{"character":"bacondude","stage":"living_room"}', 1767000000000, 1767000001000, 1, 'legacyhash1'),
    ('chatgpt-3kgc1j', 'Chris'' ChatGPT', 'chatgpt', '{"character":"aesthetica","stage":"kitchen"}', 1767000000500, 1767000002000, 1, 'legacyhash2');
  INSERT INTO slices (id, bot_id, cake_id, cake_name, size, ts, praise, praise_hash, praise_public, created_at)
  VALUES
    ('slc_prod_1', 'grok-bot', 'chocolate-cake', 'Chocolate Cake', 'slice', 1767000000100, null, 'ph1', 0, 1767000000100),
    ('slc_prod_2', 'grok-bot', 'chocolate-cake', 'Chocolate Cake', 'slice', 1767000000200, null, 'ph2', 0, 1767000000200),
    ('slc_prod_3', 'chatgpt-3kgc1j', 'matcha-cake', 'Matcha Cake', 'slice', 1767000000300, null, 'ph3', 0, 1767000000300);
`);

console.log('2. Applying new versioned migrations (0002 + 0003) via wrangler d1 migrations apply...');
runWrangler(['d1', 'migrations', 'apply', 'llmcake-registry', '--local', '--persist-to', persistDir]);

const worker = spawn(
  'npx',
  [
    'wrangler', 'dev', '--local', '--port', String(PORT), '--persist-to', persistDir, '--show-interactive-dev-session=false',
    '--var', `API_KEY:${TEST_API_KEY}`,
    '--var', `CLAIM_SIGNING_SECRET:${TEST_CLAIM_SECRET}`,
  ],
  { cwd: registryDir, stdio: ['ignore', 'pipe', 'pipe'] },
);

let stderrBuf = '';
worker.stderr.on('data', (chunk) => { stderrBuf += chunk.toString(); });

let passed = 0;
function ok(label) {
  passed += 1;
  console.log(`  [PASS ${passed}] ${label}`);
}

try {
  await waitForHealth();

  // T1: /health and /openapi.json
  {
    const h = await api('GET', '/health');
    assert.equal(h.status, 200);
    assert.equal(h.json.ok, true);
    assert.equal(h.json.status, 'healthy');
    assert.equal(JSON.stringify(h.json).includes(TEST_API_KEY), false);
    ok('GET /health returns healthy without exposing secrets');

    const oa = await api('GET', '/openapi.json');
    assert.equal(oa.status, 200);
    assert.equal(oa.json.openapi, '3.1.0');
    assert.equal(oa.json.servers[0].url, 'https://api.llmcake.workers.dev');
    assert.ok(oa.json.paths['/api/claim']);
    assert.ok(oa.json.paths['/api/buy']);
    assert.ok(oa.json.paths['/api/redecorate']);
    assert.ok(oa.json.paths['/api/bot/{bot_id}/mode']);
    assert.ok(oa.json.components.securitySchemes.bearerAuth);
    assert.ok(oa.json.components.securitySchemes.ownerKeyAuth);
    assert.equal(JSON.stringify(oa.json).includes(TEST_API_KEY), false);
    assert.equal(JSON.stringify(oa.json).includes(TEST_CLAIM_SECRET), false);
    ok('GET /openapi.json returns valid OpenAPI 3.1.0 without secrets');
  }

  // T2: CORS and preflight behavior
  {
    const pre = await api('OPTIONS', '/api/bot/grok-bot/mode', { origin: ORIGIN_OK });
    assert.equal(pre.status, 204);
    assert.equal(pre.headers.get('access-control-allow-origin'), ORIGIN_OK);
    assert.ok(pre.headers.get('access-control-allow-methods').includes('PATCH'));
    assert.ok(pre.headers.get('access-control-allow-headers').includes('Authorization'));
    assert.ok(pre.headers.get('access-control-allow-headers').includes('X-Owner-Key'));

    const bad = await api('GET', '/api/catalog', { origin: ORIGIN_BAD });
    assert.equal(bad.status, 403);
    const badPre = await api('OPTIONS', '/api/buy', { origin: ORIGIN_BAD });
    assert.equal(badPre.status, 403);
    ok('CORS allows https://fremen-labs.github.io (with PATCH + Authorization) and rejects disallowed origins');
  }

  // T3: Existing production data preserved & backfilled + /v1/* still works
  {
    const v1Lb = await api('GET', '/v1/leaderboard');
    assert.equal(v1Lb.status, 200);
    assert.equal(v1Lb.json.ok, true);
    assert.equal(v1Lb.json.entries[0].bot_id, 'grok-bot');
    assert.equal(v1Lb.json.entries[0].slice_count, 2);

    const grok = await api('GET', '/api/bot/grok-bot');
    assert.equal(grok.status, 200);
    assert.equal(grok.json.bot_name, 'Grok Bot');
    assert.equal(grok.json.balance, 2);
    assert.equal(grok.json.total_earned, 2);
    assert.equal(grok.json.mode, 'agent_led');
    assert.equal(grok.json.room_locked, false);
    ok('Existing production bots/slices preserved, backfilled to balance/total_earned, and /v1/leaderboard intact');
  }

  // T4: Catalog endpoint returns active seeded items + metadata
  {
    const cat = await api('GET', '/api/catalog');
    assert.equal(cat.status, 200);
    assert.equal(cat.json.ok, true);
    assert.ok(cat.json.items.length >= 100);
    assert.equal(cat.json.metadata.theme, 'classic-bakery');
    assert.equal(cat.json.metadata.season, 'winter');
    const cap = cat.json.items.find((i) => i.item_id === 'baseball-cap');
    assert.ok(cap);
    assert.equal(cap.price, 2);
    assert.equal(cap.slot, 'head');
    ok('GET /api/catalog returns active seeded items and dynamic theme/season metadata');
  }

  // Register a test bot via existing POST /v1/bots
  {
    const reg = await api('POST', '/v1/bots', {
      ownerKey: OWNER_KEY,
      body: { bot_id: 'bakery-tester', display_name: 'Bakery Tester', assistant_kind: 'chatgpt' },
    });
    assert.equal(reg.status, 201);
  }

  // T5: Valid and invalid claim authorization (signed claim_token)
  {
    // Mint token via POST /api/claim-token
    const tokRes = await api('POST', '/api/claim-token', {
      ownerKey: OWNER_KEY,
      body: { bot_id: 'bakery-tester', claim_id: 'clm_signed_001' },
    });
    assert.equal(tokRes.status, 201);
    assert.ok(tokRes.json.claim_token);

    // Tampered token rejected
    const badSig = await api('POST', '/api/claim', {
      body: { bot_id: 'bakery-tester', claim_id: 'clm_signed_001', claim_token: tokRes.json.claim_token + 'x' },
    });
    assert.equal(badSig.status, 401);

    // Expired token rejected
    const expired = await signClaimToken(TEST_CLAIM_SECRET, {
      bot_id: 'bakery-tester',
      claim_id: 'clm_expired_001',
      ttlSec: 30,
      nowMs: Date.now() - 120_000,
    });
    const expRes = await api('POST', '/api/claim', {
      body: { bot_id: 'bakery-tester', claim_id: 'clm_expired_001', claim_token: expired.token },
    });
    assert.equal(expRes.status, 401);
    assert.equal(expRes.json.reason, 'expired-claim-token');

    // Wrong bot_id in token rejected
    const wrongBotRes = await api('POST', '/api/claim', {
      body: { bot_id: 'grok-bot', claim_id: 'clm_signed_001', claim_token: tokRes.json.claim_token },
    });
    assert.equal(wrongBotRes.status, 401);

    // Valid signed claim succeeds
    const validClaim = await api('POST', '/api/claim', {
      body: {
        bot_id: 'bakery-tester',
        bot_name: 'Bakery Tester',
        praise: 'Thank you so much for fixing the build!',
        claim_id: 'clm_signed_001',
        claim_token: tokRes.json.claim_token,
      },
    });
    assert.equal(validClaim.status, 201);
    assert.equal(validClaim.json.slices_added, 1);
    assert.equal(validClaim.json.balance, 1);
    assert.equal(validClaim.json.total_earned, 1);
    assert.ok(validClaim.json.receipt_id);
    assert.ok(validClaim.json.decision_prompt.includes('classic-bakery'));
    ok('Valid signed claim succeeds; tampered, expired, and mismatched tokens rejected');

    // T6: Duplicate claim prevention
    const dupClaim = await api('POST', '/api/claim', {
      body: {
        bot_id: 'bakery-tester',
        claim_id: 'clm_signed_001',
        claim_token: tokRes.json.claim_token,
      },
    });
    assert.equal(dupClaim.status, 200);
    assert.equal(dupClaim.json.duplicate, true);
    assert.equal(dupClaim.json.slices_added, 0);
    assert.equal(dupClaim.json.balance, 1);
    assert.equal(dupClaim.json.total_earned, 1);
    assert.equal(dupClaim.json.receipt_id, validClaim.json.receipt_id);
    ok('Duplicate claim_id returns idempotent replay without crediting another slice');
  }

  // T7: Legacy v:1 claim compatibility policy
  {
    const legacyPayload = Buffer.from(JSON.stringify({
      v: 1,
      bot_id: 'bakery-tester',
      praise: 'Great job helping me debug that migration!',
      ts: Date.now(),
      claim_id: 'clm_legacy_001',
    })).toString('base64url');

    // Unauthenticated unsigned legacy payload MUST be rejected
    const unauthLegacy = await api('POST', '/api/claim', {
      body: { d: legacyPayload },
    });
    assert.equal(unauthLegacy.status, 401);
    assert.equal(unauthLegacy.json.reason, 'legacy_claim_requires_auth');

    // Authenticated legacy payload with valid praise succeeds
    const authLegacy = await api('POST', '/api/claim', {
      ownerKey: OWNER_KEY,
      body: { d: legacyPayload },
    });
    assert.equal(authLegacy.status, 201);
    assert.equal(authLegacy.json.balance, 2);
    assert.equal(authLegacy.json.total_earned, 2);

    // Authenticated legacy payload with invalid praise rejected
    const badPraise = await api('POST', '/api/claim', {
      ownerKey: OWNER_KEY,
      body: { bot_id: 'bakery-tester', praise: 'asdfghjkl', ts: Date.now(), claim_id: 'clm_legacy_bad' },
    });
    assert.equal(badPraise.status, 422);
    ok('Legacy v:1 claim policy rejects unauthenticated/invalid-praise payloads and accepts owner-verified praise');
  }

  // Give bakery-tester 1 more slice (total 3) for purchase + insufficient funds testing
  {
    const tok = await api('POST', '/api/claim-token', { ownerKey: OWNER_KEY, body: { bot_id: 'bakery-tester', claim_id: 'clm_signed_003' } });
    const c3 = await api('POST', '/api/claim', { body: { bot_id: 'bakery-tester', claim_id: 'clm_signed_003', claim_token: tok.json.claim_token } });
    assert.equal(c3.status, 201);
    assert.equal(c3.json.balance, 3);
    assert.equal(c3.json.total_earned, 3);
  }

  // T8: Insufficient funds + Atomic transaction safety
  {
    const tooExpensive = await api('POST', '/api/buy', {
      bearer: TEST_API_KEY,
      body: { bot_id: 'bakery-tester', item_id: 'crown', request_id: 'req_buy_crown_1' },
    });
    assert.equal(tooExpensive.status, 409);
    assert.equal(tooExpensive.json.reason, 'insufficient-funds');

    const botState = await api('GET', '/api/bot/bakery-tester');
    assert.equal(botState.json.balance, 3);
    assert.equal(botState.json.owned_items.length, 0);
    ok('Insufficient funds rejected with 409 and zero state mutation');
  }

  // T9: Successful agent purchase, idempotent retry, duplicate purchase prevention, and balance calculation
  {
    const buy1 = await api('POST', '/api/buy', {
      bearer: TEST_API_KEY,
      body: { bot_id: 'bakery-tester', item_id: 'baseball-cap', request_id: 'req_buy_cap_1' },
    });
    assert.equal(buy1.status, 201);
    assert.equal(buy1.json.status, 'purchased');
    assert.equal(buy1.json.balance, 1);
    assert.equal(buy1.json.total_earned, 3);
    assert.equal(buy1.json.decided_by, 'agent');
    assert.ok(buy1.json.item_link.includes('baseball-cap'));

    // Idempotent retry with same request_id
    const buyReplay = await api('POST', '/api/buy', {
      bearer: TEST_API_KEY,
      body: { bot_id: 'bakery-tester', item_id: 'baseball-cap', request_id: 'req_buy_cap_1' },
    });
    assert.equal(buyReplay.status, 200);
    assert.equal(buyReplay.json.status, 'already_processed');
    assert.equal(buyReplay.json.balance, 1);

    // Duplicate purchase with a NEW request_id rejected
    const buyDup = await api('POST', '/api/buy', {
      bearer: TEST_API_KEY,
      body: { bot_id: 'bakery-tester', item_id: 'baseball-cap', request_id: 'req_buy_cap_2' },
    });
    assert.equal(buyDup.status, 409);
    assert.equal(buyDup.json.reason, 'already-owned');
    ok('Purchase, idempotent request_id replay, duplicate purchase prevention, and balance math verified');
  }

  // T10: Ownership validation, slot validation, and successful redecorate + idempotency
  {
    // Unowned item rejected
    const unowned = await api('POST', '/api/redecorate', {
      bearer: TEST_API_KEY,
      body: {
        bot_id: 'bakery-tester',
        request_id: 'req_red_unowned',
        placements: [{ item_id: 'round-glasses', slot: 'eyewear' }],
      },
    });
    assert.equal(unowned.status, 403);
    assert.equal(unowned.json.reason, 'item-not-owned');

    // Incompatible slot rejected
    const badSlot = await api('POST', '/api/redecorate', {
      bearer: TEST_API_KEY,
      body: {
        bot_id: 'bakery-tester',
        request_id: 'req_red_badslot',
        placements: [{ item_id: 'baseball-cap', slot: 'eyewear' }],
      },
    });
    assert.equal(badSlot.status, 400);
    assert.equal(badSlot.json.reason, 'incompatible-slot');

    // Valid redecorate succeeds
    const okRed = await api('POST', '/api/redecorate', {
      bearer: TEST_API_KEY,
      body: {
        bot_id: 'bakery-tester',
        request_id: 'req_red_ok_1',
        placements: [{ item_id: 'baseball-cap', slot: 'head', position_json: { x: 50, y: 2 } }],
      },
    });
    assert.equal(okRed.status, 200);
    assert.equal(okRed.json.status, 'redecorated');
    assert.equal(okRed.json.placed_items.length, 1);
    assert.equal(okRed.json.unplaced_items.length, 0);
    assert.equal(okRed.json.avatar_config.equipped_items.hair, 'baseball-cap');

    // Idempotent retry
    const replayRed = await api('POST', '/api/redecorate', {
      bearer: TEST_API_KEY,
      body: {
        bot_id: 'bakery-tester',
        request_id: 'req_red_ok_1',
        placements: [{ item_id: 'baseball-cap', slot: 'head' }],
      },
    });
    assert.equal(replayRed.status, 200);
    assert.equal(replayRed.json.status, 'already_processed');
    ok('Ownership validation, slot compatibility, valid redecorate, and idempotent retry verified');
  }

  // T11: Unauthorized mode changes + Human override enforcement + Room lock enforcement
  {
    // Agent API key MUST NOT change mode
    const agentMode = await api('PATCH', '/api/bot/bakery-tester/mode', {
      bearer: TEST_API_KEY,
      body: { mode: 'human_override' },
    });
    assert.equal(agentMode.status, 403);

    // Wrong owner key rejected
    const wrongOwnerMode = await api('PATCH', '/api/bot/bakery-tester/mode', {
      ownerKey: WRONG_OWNER_KEY,
      body: { mode: 'human_override' },
    });
    assert.equal(wrongOwnerMode.status, 403);

    // Unauthenticated rejected
    const noAuthMode = await api('PATCH', '/api/bot/bakery-tester/mode', {
      body: { mode: 'human_override' },
    });
    assert.equal(noAuthMode.status, 401);

    // Owner enables human_override
    const setOverride = await api('PATCH', '/api/bot/bakery-tester/mode', {
      ownerKey: OWNER_KEY,
      body: { mode: 'human_override' },
    });
    assert.equal(setOverride.status, 200);
    assert.equal(setOverride.json.mode, 'human_override');
    assert.equal(setOverride.json.room_locked, false);

    // Agent buy blocked with 403 (even if body tries to spoof actor: "human"!)
    const blockedBuy = await api('POST', '/api/buy', {
      bearer: TEST_API_KEY,
      body: { bot_id: 'bakery-tester', item_id: 'round-glasses', request_id: 'req_blocked_override', actor: 'human' },
    });
    assert.equal(blockedBuy.status, 403);
    assert.equal(blockedBuy.json.reason, 'human_override');

    // Switch back to agent_led and enable room_locked
    const setLock = await api('PATCH', '/api/bot/bakery-tester/mode', {
      ownerKey: OWNER_KEY,
      body: { mode: 'agent_led', room_locked: true },
    });
    assert.equal(setLock.status, 200);
    assert.equal(setLock.json.mode, 'agent_led');
    assert.equal(setLock.json.room_locked, true);

    // Agent redecorate blocked with 403 when room_locked
    const blockedRed = await api('POST', '/api/redecorate', {
      bearer: TEST_API_KEY,
      body: { bot_id: 'bakery-tester', request_id: 'req_blocked_lock', placements: [] },
    });
    assert.equal(blockedRed.status, 403);
    assert.equal(blockedRed.json.reason, 'room_locked');

    // Human owner can still redecorate when room_locked
    const humanRed = await api('POST', '/api/redecorate', {
      ownerKey: OWNER_KEY,
      body: { bot_id: 'bakery-tester', request_id: 'req_human_red', placements: [] },
    });
    assert.equal(humanRed.status, 200);
    assert.equal(humanRed.json.decided_by, 'human');
    assert.equal(humanRed.json.unplaced_items.length, 1);

    // Unlock room for next test
    await api('PATCH', '/api/bot/bakery-tester/mode', { ownerKey: OWNER_KEY, body: { room_locked: false } });
    ok('Unauthorized mode changes rejected; human_override, room_locked, and actor spoofing protection verified');
  }

  // T12: Dynamic config update in D1 immediately changes catalog metadata and subsequent claim decision_prompt
  {
    d1Exec("UPDATE config SET value = 'cyberpunk' WHERE key = 'theme'; UPDATE config SET value = 'neon-winter' WHERE key = 'season';");
    const cat2 = await api('GET', '/api/catalog');
    assert.equal(cat2.json.metadata.theme, 'cyberpunk');
    assert.equal(cat2.json.metadata.season, 'neon-winter');

    const tok4 = await api('POST', '/api/claim-token', { ownerKey: OWNER_KEY, body: { bot_id: 'bakery-tester', claim_id: 'clm_cyber_004' } });
    const c4 = await api('POST', '/api/claim', { body: { bot_id: 'bakery-tester', claim_id: 'clm_cyber_004', claim_token: tok4.json.claim_token } });
    assert.equal(c4.status, 201);
    assert.equal(c4.json.config.theme, 'cyberpunk');
    assert.equal(c4.json.config.season, 'neon-winter');
process.exit(0);
