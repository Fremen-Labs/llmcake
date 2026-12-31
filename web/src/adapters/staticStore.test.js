import assert from 'node:assert/strict'
import { describe, it, beforeEach } from 'node:test'
import {
  getApiHealth,
  resetApiStoreCache,
  staticExecuteBotAction,
  staticGetBalance,
  staticGetGear,
  staticPostClaim,
  staticPurchaseItem,
  staticRedecorate,
  staticSetControlMode,
  staticSetLookLock,
} from './staticStore.js'
import { encodeBotActionLink } from '../domain/botActionLink.js'

function makeStorage() {
  const map = new Map()
  return {
    getItem: (k) => (map.has(k) ? map.get(k) : null),
    setItem: (k, v) => map.set(k, String(v)),
    removeItem: (k) => map.delete(k),
    clear: () => map.clear(),
    _map: map,
  }
}

describe('D1-authoritative staticStore adapter (zero localStorage authoritative state)', () => {
  let serverState
  let offlineMode

  beforeEach(() => {
    Object.defineProperty(globalThis, 'localStorage', {
      value: makeStorage(),
      configurable: true,
      writable: true,
    })
    resetApiStoreCache()
    offlineMode = false
    serverState = {
      bot_id: 'grok-bot',
      bot_name: 'Grok Bot',
      display_name: 'Grok Bot',
      assistant_kind: 'grok',
      avatar_config: { character: 'bacondude', stage: 'none', equipped_items: {} },
      balance: 4,
      total_earned: 4,
      rank: 1,
      rank_title: 'Crumb Rookie',
      mode: 'agent_led',
      room_locked: false,
      owned_items: [],
      placed_items: [],
      unplaced_items: [],
      recent_ledger: [],
      config: { theme: 'classic-bakery', season: 'winter', cadence: 'seasonal' },
    }

    globalThis.fetch = async (url, init = {}) => {
      if (offlineMode) throw new Error('network down')
      const method = (init.method || 'GET').toUpperCase()
      const body = init.body ? JSON.parse(init.body) : null
      const u = new URL(url)

      if (method === 'GET' && u.pathname === '/api/catalog') {
        return {
          ok: true,
          status: 200,
          json: async () => ({
            ok: true,
            items: [
              { item_id: 'baseball-cap', name: 'Baseball Cap', price: 2, category: 'outfits_hats', slot: 'head', featured: true },
            ],
            metadata: serverState.config,
          }),
        }
      }
      if (method === 'GET' && u.pathname === '/api/bot/grok-bot') {
        return { ok: true, status: 200, json: async () => ({ ok: true, ...serverState }) }
      }
      if (method === 'POST' && u.pathname === '/api/claim') {
        serverState.balance += 1
        serverState.total_earned += 1
        return {
          ok: true,
          status: 201,
          json: async () => ({
            ok: true,
            duplicate: false,
            claim_id: body.claim_id,
            receipt_id: 'rcpt_test_1',
            slices_added: 1,
            ...serverState,
            decision_prompt: 'You have 5 slices.',
          }),
        }
      }
      if (method === 'POST' && u.pathname === '/api/buy') {
        serverState.balance -= 2
        const item = { item_id: body.item_id, name: 'Baseball Cap', price: 2, category: 'outfits_hats', slot: 'head' }
        serverState.owned_items.push(item)
        serverState.unplaced_items.push(item)
        return { ok: true, status: 201, json: async () => ({ ok: true, status: 'purchased', item, balance: serverState.balance, total_earned: serverState.total_earned }) }
      }
      if (method === 'POST' && u.pathname === '/api/redecorate') {
        serverState.placed_items = body.placements
        serverState.unplaced_items = []
        return { ok: true, status: 200, json: async () => ({ ok: true, status: 'redecorated', placements: body.placements, placed_items: body.placements, unplaced_items: [] }) }
      }
      if (method === 'PATCH' && u.pathname === '/api/bot/grok-bot/mode') {
        if (body.mode) serverState.mode = body.mode
        if (typeof body.room_locked === 'boolean') serverState.room_locked = body.room_locked
        return { ok: true, status: 200, json: async () => ({ ok: true, mode: serverState.mode, room_locked: serverState.room_locked }) }
      }
      return { ok: false, status: 404, json: async () => ({ ok: false, error: 'Not found' }) }
    }
  })

  it('fetches authoritative balance, claims, purchases, redecorates, and toggles mode via API without writing legacy localStorage keys', async () => {
    const b0 = await staticGetBalance('grok-bot')
    assert.equal(b0.balance, 4)
    assert.equal(b0.offline, false)

    const clm = await staticPostClaim('Thank you for the help!', 'grok-bot', 'Grok Bot')
    assert.equal(clm.awarded, true)
    assert.equal(clm.claim.balance, 5)

    const buy = await staticPurchaseItem('baseball-cap', 'grok-bot')
    assert.equal(buy.ok, true)
    assert.equal(buy.balance, 3)

    const red = await staticRedecorate('grok-bot', { items: ['baseball-cap'] })
    assert.equal(red.ok, true)
    assert.equal(red.placed_items.length, 1)

    const modeRes = await staticSetControlMode('grok-bot', 'human_override')
    assert.equal(modeRes.ok, true)
    assert.equal(modeRes.mode, 'human_override')

    const lockRes = await staticSetLookLock('grok-bot', true)
    assert.equal(lockRes.ok, true)
    assert.equal(lockRes.room_locked, true)

    // Verify legacy authoritative localStorage keys are NEVER written
    assert.equal(globalThis.localStorage.getItem('llmcake.publicLedger.v1'), null)
    assert.equal(globalThis.localStorage.getItem('llmcake.publicWardrobe.v1'), null)
  })

  it('enforces human_override on Bot Action Link reveals using authoritative D1 state', async () => {
    serverState.mode = 'human_override'
    const link = encodeBotActionLink({
      v: 1,
      bot_id: 'grok-bot',
      action: 'buy',
      action_id: 'act_buy_01',
      item_id: 'baseball-cap',
    })
    const res = await staticExecuteBotAction(link)
    assert.equal(res.ok, false)
    assert.equal(res.status, 'blocked')
    assert.equal(res.reason, 'human_override')
  })

  it('returns stale read-only cached view when API is unreachable and refuses mutations', async () => {
    const g1 = await staticGetGear('grok-bot')
    assert.equal(g1.balance, 4)
    assert.equal(g1.stale, false)

    offlineMode = true
    const gOffline = await staticGetGear('grok-bot')
    assert.equal(gOffline.stale, true)
    assert.equal(gOffline.offline, true)
    assert.equal(gOffline.balance, 4)
    assert.equal(getApiHealth().offline, true)

    const buyOffline = await staticPurchaseItem('baseball-cap', 'grok-bot')
    assert.equal(buyOffline.ok, false)
    assert.equal(buyOffline.offline, true)
    assert.equal(serverState.balance, 4)
  })
})
