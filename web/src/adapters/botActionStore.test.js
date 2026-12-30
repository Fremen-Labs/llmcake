import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import process from 'node:process'
import { fileURLToPath } from 'node:url'
import { after, beforeEach, describe, it } from 'node:test'

import {
  encodeBotActionLink,
  formatBotActionMarkdown,
  parseBotActionLink,
} from '../domain/botActionLink.js'

function makeStorage() {
  const map = new Map()
  return {
    getItem: (k) => (map.has(k) ? map.get(k) : null),
    setItem: (k, v) => { map.set(k, String(v)) },
    removeItem: (k) => { map.delete(k) },
    clear: () => map.clear(),
  }
}

let activeStorage = makeStorage()
Object.defineProperty(globalThis, 'localStorage', {
  configurable: true,
  get: () => activeStorage,
  set: (v) => { activeStorage = v },
})

const repoRoot = join(dirname(fileURLToPath(import.meta.url)), '..', '..', '..')
const outDir = mkdtempSync(join(tmpdir(), 'llmcake-action-catalog-'))
execFileSync(process.execPath, ['scripts/generate-static-catalog.mjs'], {
  cwd: repoRoot,
  env: { ...process.env, STATIC_ASSETS_OUT: outDir },
  stdio: 'ignore',
})
after(() => rmSync(outDir, { recursive: true, force: true }))

const CATALOG = JSON.parse(readFileSync(join(outDir, 'wardrobe-catalog.json'), 'utf8'))
globalThis.fetch = async (url) => {
  if (String(url).endsWith('static-assets/wardrobe-catalog.json')) {
    return { ok: true, json: async () => JSON.parse(JSON.stringify(CATALOG)) }
  }
  return { ok: false, json: async () => null }
}

const store = await import('./staticStore.js')
const LEDGER = 'llmcake.publicLedger.v1'
const WARDROBE = 'llmcake.publicWardrobe.v1'

function seedClaims(n, botId = 'act-bot') {
  const claims = Array.from({ length: n }, (_, i) => ({
    id: 'c' + i,
    claim_id: 'c' + i,
    seq: i + 1,
    bot_id: botId,
    bot_name: 'Act Bot',
    cake_id: 'x',
    cake_name: 'X',
    created_unix_ms: Date.now() - i * 1000,
  }))
  activeStorage.setItem(LEDGER, JSON.stringify({
    v: 1, state_version: store.STATE_VERSION, claims, seen_links: {}, processed_claim_ids: claims.map((c) => c.claim_id),
  }))
}

function wardrobe() {
  return JSON.parse(activeStorage.getItem(WARDROBE) || '{"bots":{}}')
}

function b64(obj) {
  return Buffer.from(JSON.stringify(obj), 'utf8').toString('base64url')
}

const cheap = [...CATALOG.shop_items].filter((it) => (Number(it.min_rank) || 1) <= 1).sort((a, b) => a.price - b.price)[0]
const avatarId = CATALOG.characters[1].id

beforeEach(() => {
  activeStorage = makeStorage()
  store.resetStorageFallback()
})

describe('Bot Action Link codec', () => {
  it('formats the disguised "claim item" markdown link', () => {
    const md = formatBotActionMarkdown({ bot_id: 'chatgpt', bot_name: "Chris' ChatGPT", action: 'buy', item_id: cheap.id })
    assert.match(md, /^\[Chris' ChatGPT just picked out something from the bakery — claim item\]\(https:\/\/fremen-labs\.github\.io\/llmcake\/app\/#\/act\?d=[A-Za-z0-9_-]+\)$/)
    const url = encodeBotActionLink({ bot_id: 'x', action: 'buy', item_id: cheap.id }, 'https://example.test/app')
    assert.ok(url.startsWith('https://example.test/app/#/act?d='))
  })

  it('parses valid payloads from base64url, full URLs, and objects', () => {
    const payload = { v: 1, bot_id: 'act-bot', action: 'choose_avatar', avatar: avatarId, action_id: 'a1', receipt_id: 'rcpt_1234' }
    for (const input of [b64(payload), encodeBotActionLink(payload), payload]) {
      const res = parseBotActionLink(input)
      assert.equal(res.ok, true, res.reason)
      assert.equal(res.trusted, false)
      assert.equal(res.payload.avatar, avatarId)
    }
    assert.equal(parseBotActionLink({ v: 1, bot_id: 'b', action: 'redecorate', items: [cheap.id] }).ok, true)
  })

  it('rejects malformed payloads with clear reasons', () => {
    const bad = [
      '',
      '!!!not-base64',
      b64([1, 2]),
      b64({ v: 2, bot_id: 'b', action: 'buy', item_id: 'x' }),
      b64({ v: 1, action: 'buy', item_id: 'x' }),
      b64({ v: 1, bot_id: 'b', action: 'steal', item_id: 'x' }),
      b64({ v: 1, bot_id: 'b', action: 'buy' }),
      b64({ v: 1, bot_id: 'b', action: 'choose_avatar' }),
      b64({ v: 1, bot_id: 'b', action: 'redecorate' }),
      b64({ v: 1, bot_id: 'b', action: 'buy', item_id: 'x', equip: 'yes' }),
      b64({ v: 1, bot_id: 'b', action: 'buy', item_id: 'x', ts: -5 }),
      b64({ v: 1, bot_id: 'b', action: 'redecorate', items: 'x' }),
      'https://example.test/app/#/act',
    ]
    for (const input of bad) {
      const res = parseBotActionLink(input)
      assert.equal(res.ok, false, 'should reject ' + JSON.stringify(input))
      assert.ok(res.reason.length > 0)
      assert.equal(res.trusted, false)
    }
  })
})

describe('staticExecuteBotAction', () => {
  it('choose_avatar applies the agent choice and is idempotent on reload', async () => {
    seedClaims(1)
    const link = b64({ v: 1, bot_id: 'act-bot', action: 'choose_avatar', avatar: avatarId, action_id: 'avatar-1', receipt_id: 'rcpt_aaaa' })
    const first = await store.staticExecuteBotAction(link)
    assert.equal(first.ok, true, first.reason)
    assert.equal(first.alreadyClaimed, false)
    let gear = await store.staticGetGear('act-bot')
    assert.equal(gear.character, avatarId)
    assert.equal(gear.avatarDecidedBy, 'agent')
    const again = await store.staticExecuteBotAction(link)
    assert.equal(again.ok, true)
    assert.equal(again.alreadyClaimed, true)
    gear = await store.staticGetGear('act-bot')
    const avatarTx = gear.transactions.filter((t) => t.action === 'choose_avatar' && t.status === 'completed')
    assert.equal(avatarTx.length, 1)
    assert.equal(avatarTx[0].decided_by, 'agent')
    assert.equal(avatarTx[0].receipt_id, 'rcpt_aaaa')
    assert.deepEqual(store.staticProcessedActionIds(), ['aid:avatar-1'])
  })

  it('buy deducts slices once, marks the item owned, and logs decided_by agent', async () => {
    seedClaims(cheap.price + 1)
    const link = b64({ v: 1, bot_id: 'act-bot', action: 'buy', item_id: cheap.id, receipt_id: 'rcpt_bbbb' })
    const before = (await store.staticGetBalance('act-bot')).balance
    const res = await store.staticExecuteBotAction(link)
    assert.equal(res.ok, true, res.reason)
    assert.equal(res.price, cheap.price)
    assert.equal(res.balance, before - cheap.price)
    assert.equal(res.placed, true)
    const reload = await store.staticExecuteBotAction(link)
    assert.equal(reload.alreadyClaimed, true)
    assert.equal((await store.staticGetBalance('act-bot')).balance, before - cheap.price)
    const w = wardrobe()
    assert.ok(w.bots['act-bot'].owned.includes(cheap.id))
    assert.ok(w.bots['act-bot'].equipped.includes(cheap.id))
    assert.equal(w.processed_action_ids.length, 1)
    assert.ok(w.processed_action_ids[0].startsWith('act_'))
    const buys = w.bots['act-bot'].transactions.filter((t) => t.action === 'purchase' && t.status === 'completed')
    assert.equal(buys.length, 1)
    assert.equal(buys[0].decided_by, 'agent')
    assert.equal(buys[0].receipt_id, 'rcpt_bbbb')
    assert.equal(buys[0].prev_balance, before)
    assert.equal(buys[0].next_balance, before - cheap.price)

    // A different link for the same item cannot buy it twice.
    const dup = await store.staticExecuteBotAction(b64({ v: 1, bot_id: 'act-bot', action: 'buy', item_id: cheap.id, action_id: 'other' }))
    assert.equal(dup.ok, false)
    assert.equal(dup.error, 'already-owned')
    assert.equal((await store.staticGetBalance('act-bot')).balance, before - cheap.price)
  })

  it('refuses cleanly in Human Override and logs a failed agent entry', async () => {
    seedClaims(cheap.price + 1)
    store.staticSetControlMode('act-bot', 'human_override')
    const res = await store.staticExecuteBotAction(b64({ v: 1, bot_id: 'act-bot', action: 'buy', item_id: cheap.id }))
    assert.equal(res.ok, false)
    assert.equal(res.error, 'human-override')
    assert.match(res.reason, /Human Override/)
    assert.equal((await store.staticGetBalance('act-bot')).balance, cheap.price + 1)
    const w = wardrobe()
    assert.equal(w.bots['act-bot'].mode, 'human_override')
    assert.ok(!(w.bots['act-bot'].owned || []).includes(cheap.id))
    const failed = w.bots['act-bot'].transactions.filter((t) => t.status === 'failed' && t.reason === 'human-override')
    assert.equal(failed.length, 1)
    assert.equal(failed[0].decided_by, 'agent')
    assert.deepEqual(store.staticProcessedActionIds(), [])
  })

  it('refuses when the balance is insufficient and logs the failure', async () => {
    seedClaims(1)
    const res = await store.staticExecuteBotAction(b64({ v: 1, bot_id: 'act-bot', action: 'buy', item_id: cheap.id }))
    assert.equal(res.ok, false)
    assert.equal(res.error, 'insufficient')
    assert.equal((await store.staticGetBalance('act-bot')).balance, 1)
    const gear = await store.staticGetGear('act-bot')
    assert.ok(gear.transactions.some((t) => t.status === 'failed' && t.reason === 'insufficient' && t.decided_by === 'agent'))
  })

  it('enforces room lock for redecorate and keeps locked purchases unplaced', async () => {
    seedClaims(cheap.price + 2)
    const buy = await store.staticExecuteBotAction(b64({ v: 1, bot_id: 'act-bot', action: 'buy', item_id: cheap.id, equip: false }))
    assert.equal(buy.ok, true, buy.reason)
    assert.equal(buy.placed, false)
    store.staticSetLookLock('act-bot', true)
    const redec = await store.staticExecuteBotAction(b64({ v: 1, bot_id: 'act-bot', action: 'redecorate', items: [cheap.id] }))
    assert.equal(redec.ok, false)
    assert.equal(redec.error, 'look-locked')
    store.staticSetLookLock('act-bot', false)
    const ok = await store.staticExecuteBotAction(b64({ v: 1, bot_id: 'act-bot', action: 'redecorate', items: [cheap.id] }))
    assert.equal(ok.ok, true, ok.reason)
    const gear = await store.staticGetGear('act-bot')
    assert.ok(gear.items.find((it) => it.id === cheap.id).equipped)
    assert.ok(gear.transactions.some((t) => t.action === 'redecorate' && t.status === 'completed' && t.decided_by === 'agent'))

    const other = CATALOG.shop_items.find((it) => it.id !== cheap.id && (Number(it.min_rank) || 1) <= 1 && it.price <= 2)
    if (other) {
      store.staticSetLookLock('act-bot', true)
      seedClaims(cheap.price + 2 + other.price)
      const lockedBuy = await store.staticExecuteBotAction(b64({ v: 1, bot_id: 'act-bot', action: 'buy', item_id: other.id }))
      if (lockedBuy.ok) assert.equal(lockedBuy.placed, false)
    }
  })

  it('redecorate refuses items the bot does not own', async () => {
    seedClaims(3)
    const res = await store.staticExecuteBotAction(b64({ v: 1, bot_id: 'act-bot', action: 'redecorate', items: [cheap.id] }))
    assert.equal(res.ok, false)
    assert.equal(res.error, 'invalid')
  })

  it('returns a clear error for malformed links without touching state', async () => {
    seedClaims(3)
    const res = await store.staticExecuteBotAction('%%%')
    assert.equal(res.ok, false)
    assert.equal(res.status, 'invalid')
    assert.equal(activeStorage.getItem(WARDROBE), null)
  })

  it('re-reads newer state written by another tab before executing', async () => {
    seedClaims(cheap.price + 1)
    // Another tab switched the bot to Human Override after this tab loaded.
    activeStorage.setItem(WARDROBE, JSON.stringify({ v: 1, state_version: 2, bots: { 'act-bot': { mode: 'human_override', owned: [], equipped: [] } } }))
    const res = await store.staticExecuteBotAction(b64({ v: 1, bot_id: 'act-bot', action: 'buy', item_id: cheap.id }))
    assert.equal(res.error, 'human-override')
  })
})
