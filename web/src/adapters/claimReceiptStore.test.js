import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { mkdtempSync, readFileSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import process from 'node:process'
import { fileURLToPath } from 'node:url'
import { after, beforeEach, describe, it } from 'node:test'

import { buildClaimReceipt, parseClaimReceipt } from '../domain/claimReceipt.js'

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
const outDir = mkdtempSync(join(tmpdir(), 'llmcake-receipt-catalog-'))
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

function seedClaims(n, botId = 'default') {
  const claims = Array.from({ length: n }, (_, i) => ({
    id: 'c' + i,
    claim_id: 'c' + i,
    seq: i + 1,
    bot_id: botId,
    cake_id: 'x',
    cake_name: 'X',
    created_unix_ms: Date.now() - i * 1000,
  }))
  activeStorage.setItem(LEDGER, JSON.stringify({
    v: 1,
    state_version: store.STATE_VERSION,
    claims,
    seen_links: {},
    processed_claim_ids: claims.map((c) => c.claim_id),
  }))
}

async function receiptFor(botId) {
  const [balance, gear] = await Promise.all([store.staticGetBalance(botId), store.staticGetGear(botId)])
  return buildClaimReceipt({ balance, gear, stateVersion: gear.stateVersion }, { claim: { id: 'clm_1', bot_id: botId, bot_name: botId } })
}

beforeEach(() => {
  activeStorage = makeStorage()
  store.resetStorageFallback()
})

describe('storage migration and corrupted/unavailable localStorage', () => {
  it('migrates legacy v1 ledger and wardrobe to state_version 2 without losing user data', async () => {
    activeStorage.setItem(LEDGER, JSON.stringify({
      v: 1,
      claims: [{ id: 'old-1', seq: 1, bot_id: 'default', cake_name: 'Tiramisu', created_unix_ms: 1700000000000 }],
      seen_links: { hash1: { claimed_at: 1700000000000, claim_id: 'old-1', bot_id: 'default' } },
    }))
    activeStorage.setItem(WARDROBE, JSON.stringify({
      v: 1,
      bots: { default: { owned: ['baseball-cap'], equipped: ['baseball-cap', 'not-owned-ghost'], spent: 2 } },
    }))

    const ledger = store.loadLedger()
    assert.equal(ledger.state_version, store.STATE_VERSION)
    assert.equal(ledger.claims[0].claim_id, 'old-1')
    assert.ok(ledger.processed_claim_ids.includes('old-1'))

    const gear = await store.staticGetGear('default')
    assert.equal(gear.stateVersion, store.STATE_VERSION)
    const cap = gear.items.find((i) => i.id === 'baseball-cap')
    assert.equal(cap.lifecycle_state, 'placed')
    assert.equal(gear.transactions.length, 1)
    assert.equal(gear.transactions[0].decided_by, 'human')
    assert.equal(gear.transactions[0].status, 'completed')
  })

  it('handles corrupted JSON and incompatible future state_version without crashing', async () => {
    activeStorage.setItem(LEDGER, '{corrupted json!!!')
    activeStorage.setItem(WARDROBE, JSON.stringify({ v: 1, state_version: 999, bots: { default: { spent: -5 } } }))

    const ledger = store.loadLedger()
    assert.equal(ledger.state_version, store.STATE_VERSION)
    assert.deepEqual(ledger.claims, [])

    const gear = await store.staticGetGear('default')
    assert.equal(gear.controlMode, 'agent_led')
    assert.deepEqual(gear.purchases, [])
  })

  it('falls back gracefully when localStorage throws SecurityError or QuotaExceededError', async () => {
    activeStorage = {
      getItem: () => { throw new Error('SecurityError') },
      setItem: () => { throw new Error('QuotaExceededError') },
      removeItem: () => { throw new Error('SecurityError') },
    }
    const ledger = store.loadLedger()
    assert.equal(ledger.state_version, store.STATE_VERSION)
    store.staticSetControlMode('default', 'human_override')
    const gear = await store.staticGetGear('default')
    assert.equal(gear.controlMode, 'human_override')
    assert.equal(store.getStorageHealth().fallbackActive, true)
  })
})

describe('balance, item lifecycle, duplicate purchases, and room-lock enforcement', () => {
  it('enforces owned, unplaced, placed, and purchase_pending states and prevents duplicate purchases', async () => {
    seedClaims(10)
    store.staticSetControlMode('default', 'human_override')

    // Request purchase -> purchase_pending without deducting balance.
    const req = await store.staticRequestPurchase('default', 'baseball-cap', 'human', { receiptId: 'rcpt_1' })
    assert.equal(req.ok, true)
    assert.equal((await store.staticGetBalance('default')).balance, 10)
    let gear = await store.staticGetGear('default')
    assert.equal(gear.items.find((i) => i.id === 'baseball-cap').lifecycle_state, 'purchase_pending')

    // Commit purchase -> owned + unplaced (equip: false), balance deducted once.
    const buy = await store.staticPurchaseItem('baseball-cap', 'default', 'human', { equip: false, receiptId: 'rcpt_1' })
    assert.equal(buy.ok, true)
    const afterBuyBal = (await store.staticGetBalance('default')).balance
    assert.ok(afterBuyBal < 10)
    gear = await store.staticGetGear('default')
    assert.equal(gear.items.find((i) => i.id === 'baseball-cap').lifecycle_state, 'unplaced')

    // Duplicate purchase is blocked and does not deduct balance again.
    const dup = await store.staticPurchaseItem('baseball-cap', 'default', 'human', { receiptId: 'rcpt_1' })
    assert.equal(dup.ok, false)
    assert.equal(dup.error, 'already-owned')
    assert.equal((await store.staticGetBalance('default')).balance, afterBuyBal)

    // Unowned item cannot be assigned.
    const unowned = await store.staticAssignItem('default', 'round-glasses', true, 'human')
    assert.equal(unowned.ok, false)
    assert.equal(unowned.error, 'not-owned')

    // Owned item can be assigned -> placed.
    const placed = await store.staticAssignItem('default', 'baseball-cap', true, 'human')
    assert.equal(placed.ok, true)
    gear = await store.staticGetGear('default')
    assert.equal(gear.items.find((i) => i.id === 'baseball-cap').lifecycle_state, 'placed')

    // Transactions ledger records requested, completed, and failed entries.
    const statuses = gear.transactions.map((t) => t.status)
    assert.ok(statuses.includes('requested'))
    assert.ok(statuses.includes('completed'))
    assert.ok(statuses.includes('failed'))
  })

  it('enforces room-lock restrictions even in human_override mode', async () => {
    seedClaims(10)
    store.staticSetControlMode('default', 'human_override')
    assert.equal((await store.staticPurchaseItem('baseball-cap', 'default', 'human', { equip: false })).ok, true)
    store.staticSetLookLock('default', true)

    const assignRes = await store.staticAssignItem('default', 'baseball-cap', true, 'human')
    assert.equal(assignRes.ok, false)
    assert.equal(assignRes.error, 'look-locked')

    const redecRes = await store.staticRedecorate('default', { theme: 'cozy winter', items: ['baseball-cap'], decidedBy: 'human' })
    assert.equal(redecRes.ok, false)
    assert.equal(redecRes.error, 'look-locked')

    // Purchasing a new item while room-locked keeps it unplaced instead of mutating the locked room.
    const buyLocked = await store.staticPurchaseItem('round-glasses', 'default', 'human', { equip: true })
    assert.equal(buyLocked.ok, true)
    const gear = await store.staticGetGear('default')
    assert.equal(gear.items.find((i) => i.id === 'round-glasses').lifecycle_state, 'unplaced')
  })
})

describe('agent vs human decision separation and receipt read-only guarantee', () => {
  it('keeps agent recommendations separate from transactions and never mutates state on receipt generation or parsing', async () => {
    seedClaims(10)
    store.staticSetControlMode('default', 'agent_led')

    const rec = await store.staticRecordRecommendation('default', { action: 'buy', itemId: 'baseball-cap', reason: 'fits theme', receiptId: 'rcpt_9' })
    assert.equal(rec.ok, true)
    assert.equal(rec.transaction.status, 'recommended')
    assert.equal(rec.transaction.decided_by, 'agent')
    assert.equal((await store.staticGetBalance('default')).balance, 10)
    let gear = await store.staticGetGear('default')
    assert.equal(gear.items.find((i) => i.id === 'baseball-cap').owned, false)

    // Receipt generation is strictly read-only.
    const r = await receiptFor('default')
    assert.equal((await store.staticGetBalance('default')).balance, 10)

    // Parsing a tampered receipt claiming balance 9999 / human_override does not alter authoritative state.
    const tampered = { ...r.payload, balance: 9999, mode: 'human_override', room_locked: false }
    const parsed = parseClaimReceipt(tampered)
    assert.equal(parsed.ok, true)
    assert.equal(parsed.trusted, false)
    assert.equal((await store.staticGetBalance('default')).balance, 10)
    assert.equal((await store.staticGetGear('default')).controlMode, 'agent_led')

    // Human Override suppresses agent redecorating recommendations.
    store.staticSetControlMode('default', 'human_override')
    const suppressed = await store.staticRecordRecommendation('default', { action: 'redecorate', itemId: 'baseball-cap' })
    assert.equal(suppressed.ok, false)
    assert.equal(suppressed.error, 'human-override')
  })
})

describe('multi-tab state conflict resilience', () => {
  it('re-reads localStorage before committing so a newer write from another tab is preserved', async () => {
    seedClaims(10)
    store.staticSetControlMode('default', 'human_override')

    // Tab A reads initial gear.
    const tabAGear = await store.staticGetGear('default')
    assert.equal(tabAGear.items.find((i) => i.id === 'baseball-cap').owned, false)

    // Tab B purchases baseball-cap and persists it to localStorage.
    assert.equal((await store.staticPurchaseItem('baseball-cap', 'default', 'human')).ok, true)

    // Tab A tries to buy round-glasses: it must re-read Tab B's purchase so baseball-cap is NOT lost.
    assert.equal((await store.staticPurchaseItem('round-glasses', 'default', 'human')).ok, true)
    const merged = await store.staticGetGear('default')
    assert.equal(merged.items.find((i) => i.id === 'baseball-cap').owned, true)
    assert.equal(merged.items.find((i) => i.id === 'round-glasses').owned, true)

    // Tab A trying to re-buy baseball-cap after Tab B already bought it is rejected as already-owned.
    const conflict = await store.staticPurchaseItem('baseball-cap', 'default', 'human')
    assert.equal(conflict.ok, false)
    assert.equal(conflict.error, 'already-owned')
  })
})

describe('avatar choice persistence', () => {
  it('agent_led first slice receipt asks for an avatar until one is chosen', async () => {
    seedClaims(1)
    store.staticSetControlMode('default', 'agent_led')
    let r = await receiptFor('default')
    assert.equal(r.payload.next_step, 'choose_avatar')
    assert.ok(r.payload.avatar_options.length > 0 && r.payload.avatar_options.length <= 5)

    const pick = r.payload.avatar_options[1]
    const res = await store.staticChooseAvatar('default', pick, 'agent')
    assert.equal(res.ok, true, res.reason)
    const saved = JSON.parse(activeStorage.getItem(WARDROBE))
    assert.equal(saved.bots.default.character, pick)
    assert.equal(saved.bots.default.avatarChosen, true)
    assert.equal(saved.bots.default.avatarDecidedBy, 'agent')

    r = await receiptFor('default')
    assert.equal('next_step' in r.payload, false)
    assert.equal(r.payload.avatar, pick)
  })

  it('human choice is tagged human, and agent choice is refused in human_override', async () => {
    store.staticSetControlMode('default', 'human_override')
    const gear = await store.staticGetGear('default')
    const pick = gear.characters[2].id
    assert.equal((await store.staticChooseAvatar('default', pick, 'agent')).error, 'human-override')
    assert.equal((await store.staticChooseAvatar('default', 'not-an-avatar', 'human')).error, 'invalid')
    const res = await store.staticChooseAvatar('default', pick, 'human')
    assert.equal(res.ok, true)
    const saved = JSON.parse(activeStorage.getItem(WARDROBE))
    assert.equal(saved.bots.default.avatarDecidedBy, 'human')
    const r = await receiptFor('default')
    assert.equal('next_step' in r.payload, false)
  })
})
