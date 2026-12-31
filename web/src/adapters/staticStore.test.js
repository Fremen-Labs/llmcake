import { buildClaimReceipt } from '../domain/claimReceipt.js'
import assert from 'node:assert/strict'
import { describe, it, beforeEach } from 'node:test'
import {
  getApiHealth,
  resetApiStoreCache,
  staticExecuteBotAction,
  claimFromCakeLink,
  staticGetClaimDisplay,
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

  it('claim and action displays use fresh D1 values, including balance after each action', async () => {
    const originalFetch = globalThis.fetch
    serverState.balance = 15
    serverState.total_earned = 16
    serverState.rank = 3
    serverState.rank_title = 'Pastry Pro'
    serverState.leaderboard_position = 2
    serverState.avatar_config = {}
    globalThis.fetch = async (url, init = {}) => {
      const u = new URL(url)
      if ((init.method || 'GET').toUpperCase() === 'POST' && u.pathname === '/v1/bots') {
        const body = JSON.parse(init.body)
        serverState.avatar_config = body.avatar_config
        return { ok: true, status: 200, json: async () => ({ ok: true, bot_id: 'grok-bot' }) }
      }
      const res = await originalFetch(url, init)
      return res
    }

    const link = Buffer.from(JSON.stringify({
      v: 1, bot_id: 'grok-bot', bot_name: 'Grok Bot', praise: 'Thank you for the help!', ts: Date.now(),
    })).toString('base64url')
    const claimed = await claimFromCakeLink(link)
    assert.equal(claimed.awarded, true)
    assert.equal(claimed.claim.receipt_id, 'rcpt_test_1')
    assert.equal(claimed.claim.feedback, 'Thank you for the help!')
    assert.equal(claimed.claim.size_label, '+1 slice')

    let display = await staticGetClaimDisplay('grok-bot')
    assert.equal(display.balance.balance, 16)
    assert.equal(display.balance.total_earned, 17)
    assert.equal(display.balance.full_cakes, 2)
    assert.equal(display.balance.baker_rank, 3)
    assert.equal(display.balance.baker_rank_title, 'Pastry Pro')
    assert.equal(display.leaderboardPosition, 2)
    assert.equal(display.gear.avatarChosen, false)

    const act = (payload) => staticExecuteBotAction(encodeBotActionLink({ v: 1, bot_id: 'grok-bot', ...payload }))
    let res = await act({ action: 'choose_avatar', avatar: 'bacondude', action_id: 'a1' })
    assert.equal(res.ok, true)
    assert.equal(res.bot_name, 'Grok Bot')
    assert.equal(res.balance, 16)
    assert.equal(res.balance_available, true)

    res = await act({ action: 'buy', item_id: 'baseball-cap', action_id: 'a2' })
    assert.equal(res.ok, true)
    assert.equal(res.balance, 14)
    assert.equal(res.item_name, 'Baseball Cap')
    assert.equal(res.price, 2)
    assert.equal(res.placed, false)

    serverState.mode = 'human_override'
    serverState.room_locked = true
    display = await staticGetClaimDisplay('grok-bot')
    assert.equal(display.gear.controlMode, 'human_override')
    assert.equal(display.gear.lookLocked, true)
    assert.equal(display.gear.avatarChosen, true)
    assert.deepEqual(display.gear.unplacedIds, ['baseball-cap'])
    const built = buildClaimReceipt(
      { balance: display.balance, gear: display.gear, leaderboardPosition: display.leaderboardPosition },
      { claim: claimed.claim, slicesAdded: 1, receiptId: claimed.claim.receipt_id },
    )
    assert.equal(built.payload.receipt_id, 'rcpt_test_1')
    assert.equal(built.payload.balance, 14)
    assert.equal(built.payload.rank, 3)
    assert.equal(built.payload.pos, 2)
    assert.equal(built.payload.mode, 'human_override')
    assert.equal(built.payload.room_locked, true)
    assert.deepEqual(built.payload.unplaced_items, ['baseball-cap'])

    serverState.mode = 'agent_led'
    serverState.room_locked = false
    res = await act({ action: 'redecorate', items: ['baseball-cap'], action_id: 'a3' })
    assert.equal(res.ok, true)
    assert.equal(res.balance, 14)

    // If the post-action read fails, don't report the old cached balance or zero.
    const onlineFetch = globalThis.fetch
    let changed = false
    globalThis.fetch = async (url, init = {}) => {
      const u = new URL(url)
      if ((init.method || 'GET').toUpperCase() === 'POST' && u.pathname === '/api/redecorate') changed = true
      if (changed && u.pathname === '/api/bot/grok-bot') throw new Error('network down')
      return onlineFetch(url, init)
    }
    res = await act({ action: 'redecorate', items: ['baseball-cap'], action_id: 'a4' })
    assert.equal(res.ok, true)
    assert.equal(res.balance, null)
    assert.equal(res.balance_available, false)
    assert.equal(await staticGetClaimDisplay('grok-bot'), null)

    assert.equal(globalThis.localStorage.getItem('llmcake.publicLedger.v1'), null)
    assert.equal(globalThis.localStorage.getItem('llmcake.publicWardrobe.v1'), null)
    globalThis.fetch = originalFetch
  })

})
