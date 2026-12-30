import assert from 'node:assert/strict'
import { beforeEach, describe, it } from 'node:test'

// Minimal localStorage for node.
function makeStorage() {
  const map = new Map()
  return {
    getItem: (k) => (map.has(k) ? map.get(k) : null),
    setItem: (k, v) => { map.set(k, String(v)) },
    removeItem: (k) => { map.delete(k) },
    clear: () => map.clear(),
  }
}
globalThis.localStorage = makeStorage()

const identity = await import('./botIdentity.js')
const myBots = await import('./myBots.js')
const registry = await import('./registry.js')
const { checkPublicName } = await import('../../../shared/namefilter.js')
const { CAKE_NAMES } = await import('./cakeNames.js')

const LEDGER = 'llmcake.publicLedger.v1'
const STATE = 'llmcake.registryState.v1'
const BOTS = 'llmcake.myBots.v1'

function read(key) {
  return JSON.parse(globalThis.localStorage.getItem(key) || 'null')
}
function write(key, value) {
  globalThis.localStorage.setItem(key, JSON.stringify(value))
}
function addNamedBot(bot_id, bot_name, kind) {
  myBots.saveMyBots([...myBots.loadMyBots(), { bot_id, bot_name, kind, nickname: '', created_at: 1 }])
}
function seedLedger(claims, seen = {}) {
  write(LEDGER, { install_id: 'test', claims, seen_links: seen })
}

beforeEach(() => {
  globalThis.localStorage.clear()
})

describe('botIdentity remap rules', () => {
  it('recognises shared default ids and their families', () => {
    assert.equal(identity.sharedKindFor('grok-bot'), 'grok')
    assert.equal(identity.sharedKindFor('Grok'), 'grok')
    assert.equal(identity.sharedKindFor('chatgpt'), 'chatgpt')
    assert.equal(identity.sharedKindFor('claude'), 'claude')
    assert.equal(identity.sharedKindFor('gemini'), 'gemini')
    assert.equal(identity.sharedKindFor('copilot'), 'copilot')
    assert.equal(identity.sharedKindFor('meta-ai'), 'meta-ai')
    assert.equal(identity.sharedKindFor('grok-abc123'), '')
    assert.equal(identity.sharedKindFor('llmcake'), '')
    assert.equal(identity.defaultFamilyFor('default'), 'baker')
    assert.equal(identity.defaultFamilyFor('primary-baker'), 'baker')
    assert.equal(identity.defaultFamilyFor('llmcake'), '')
  })

  it('leaves custom, non-shared ids alone', () => {
    addNamedBot('grok-abc123', "Jo's Grok", 'grok')
    assert.deepEqual(identity.resolveClaimIdentity('llmcake', 'llmcake'), { bot_id: 'llmcake', bot_name: 'llmcake', remappedFrom: '', autoNamed: false })
    assert.equal(myBots.loadMyBots().length, 1)
  })

  it('gives a shared id a cake-named bot of that family when this browser has none', () => {
    addNamedBot('claude-abc123', "Jo's Claude", 'claude')
    const res = identity.resolveClaimIdentity('grok-bot', 'Grok Bot')
    assert.equal(res.remappedFrom, 'grok-bot')
    assert.equal(res.autoNamed, true)
    assert.match(res.bot_id, /^grok-[a-z0-9-]+-[0-9a-z]{3}$/)
    assert.match(res.bot_name, / Grok$/)
    assert.notEqual(res.bot_name, 'Grok Bot')
  })

  it('remaps a shared id to this browser\'s named bot of the same family', () => {
    addNamedBot('grok-abc123', "Jo's Grok", 'grok')
    assert.deepEqual(identity.resolveClaimIdentity('grok-bot', 'Grok Bot'), { bot_id: 'grok-abc123', bot_name: "Jo's Grok", remappedFrom: 'grok-bot', autoNamed: false })
    assert.equal(identity.resolveClaimIdentity('grok', 'Grok').bot_id, 'grok-abc123')
    assert.equal(identity.resolveClaimIdentity('xai', 'xAI').bot_id, 'grok-abc123')
  })

  it('prefers the active named bot when several share the family', () => {
    addNamedBot('grok-abc123', "Jo's Grok", 'grok')
    addNamedBot('grok-def456', "Sam's Grok", 'grok')
    myBots.saveActiveBotId('grok-def456')
    assert.equal(identity.resolveClaimIdentity('grok-bot', 'Grok Bot').bot_id, 'grok-def456')
  })

  it('infers the family from the generated id when kind is missing', () => {
    myBots.saveMyBots([{ bot_id: 'chatgpt-zz9yy8', bot_name: "Jo's ChatGPT" }])
    assert.equal(identity.resolveClaimIdentity('chatgpt', 'ChatGPT').bot_id, 'chatgpt-zz9yy8')
  })

  it('gives the unnamed default bot (Primary Baker) its own cake-named bot', () => {
    const res = identity.resolveClaimIdentity('default', 'Primary Baker')
    assert.equal(res.remappedFrom, 'default')
    assert.match(res.bot_id, /^baker-/)
    assert.match(res.bot_name, / Baker$/)
  })
})

describe('cake-themed name generation', () => {
  it('builds "<Cake> <Family>" names and "<family>-<cake>-<suffix>" ids from the cake catalog', () => {
    assert.ok(CAKE_NAMES.includes('Tiramisu'))
    assert.ok(CAKE_NAMES.includes('Red velvet cake'))
    assert.equal(identity.cakeShortName('Red velvet cake'), 'Red Velvet')
    assert.equal(identity.cakeShortName('Tiramisu'), 'Tiramisu')
    const tiramisu = CAKE_NAMES.indexOf('Tiramisu')
    const gen = identity.generateCakeIdentity('chatgpt', [], () => tiramisu)
    assert.equal(gen.bot_name, 'Tiramisu ChatGPT')
    assert.match(gen.bot_id, /^chatgpt-tiramisu-[0-9a-z]{3}$/)
    const redVelvet = CAKE_NAMES.indexOf('Red velvet cake')
    const grok = identity.generateCakeIdentity('grok', [], () => redVelvet)
    assert.equal(grok.bot_name, 'Red Velvet Grok')
    assert.match(grok.bot_id, /^grok-red-velvet-[0-9a-z]{3}$/)
  })

  it('every catalog cake gives a name and id that pass the shared name filter, for every family', () => {
    for (const kind of ['chatgpt', 'claude', 'gemini', 'grok', 'meta-ai', 'copilot', 'baker']) {
      let skipped = 0
      for (let i = 0; i < CAKE_NAMES.length; i += 1) {
        const gen = identity.generateCakeIdentity(kind, [], () => i)
        // A cake or random suffix the name filter rejects is skipped for the next allowed cake.
        if (gen.cake !== CAKE_NAMES[i]) skipped += 1
        assert.ok(CAKE_NAMES.includes(gen.cake), gen.bot_name)
        assert.equal(checkPublicName(gen.bot_name, { kind: 'display_name' }).ok, true, gen.bot_name)
        assert.equal(checkPublicName(gen.bot_id, { kind: 'bot_id' }).ok, true, gen.bot_id)
        assert.match(gen.bot_id, /^[a-z0-9-]+$/)
      }
      assert.ok(skipped <= 12, 'skipped ' + skipped)
    }
  })

  it('generated ids are unique across many draws and avoid ids already taken', () => {
    const ids = new Set()
    for (let i = 0; i < 500; i += 1) {
      const gen = identity.generateCakeIdentity('grok', [...ids])
      assert.equal(ids.has(gen.bot_id), false)
      ids.add(gen.bot_id)
    }
    const first = identity.generateCakeIdentity('grok', [], () => 0)
    const second = identity.generateCakeIdentity('grok', [first.bot_id], () => 0)
    assert.notEqual(second.bot_id, first.bot_id)
  })

  it('is generated once and persisted in this browser', () => {
    const first = identity.resolveClaimIdentity('grok-bot', 'Grok Bot')
    const stored = globalThis.localStorage.getItem(BOTS)
    const second = identity.resolveClaimIdentity('grok-bot', 'Grok Bot')
    const third = identity.resolveClaimIdentity('grok', 'Grok')
    assert.equal(second.bot_id, first.bot_id)
    assert.equal(second.bot_name, first.bot_name)
    assert.equal(third.bot_id, first.bot_id)
    assert.equal(globalThis.localStorage.getItem(BOTS), stored)
    assert.equal(myBots.loadMyBots().length, 1)
    assert.equal(identity.autoNamedBot(first.bot_id).bot_name, first.bot_name)
    // A different family gets its own bot.
    const chat = identity.resolveClaimIdentity('chatgpt', 'ChatGPT')
    assert.notEqual(chat.bot_id, first.bot_id)
    assert.match(chat.bot_name, / ChatGPT$/)
  })

  it('regenerates a fresh cake identity when the generated id is taken', () => {
    const first = identity.resolveClaimIdentity('grok-bot', 'Grok Bot')
    seedLedger([{ id: 'a', bot_id: first.bot_id, bot_name: first.bot_name }])
    const next = identity.regenerateCakeBot(first.bot_id)
    assert.notEqual(next.bot_id, first.bot_id)
    assert.match(next.bot_id, /^grok-/)
    assert.equal(myBots.loadMyBots().length, 1)
    assert.equal(read(LEDGER).claims[0].bot_id, next.bot_id)
  })
})

describe('owned shared id', () => {
  it('keeps the shared id when this browser published it and holds its owner key', () => {
    addNamedBot('grok-abc123', "Jo's Grok", 'grok')
    write(STATE, { owner_keys: { 'grok-bot': 'lk_owner_key_0123456789' }, published: { 'grok-bot': { enabled: true } } })
    assert.equal(identity.browserOwnsSharedId('grok-bot'), true)
    assert.deepEqual(identity.resolveClaimIdentity('grok-bot', 'Grok Bot'), { bot_id: 'grok-bot', bot_name: 'Grok Bot', remappedFrom: '', autoNamed: false })
  })

  it('does not count a shared id this browser was refused', () => {
    addNamedBot('grok-abc123', "Jo's Grok", 'grok')
    write(STATE, { owner_keys: { 'grok-bot': 'lk_owner_key_0123456789' }, published: { 'grok-bot': { enabled: false, ownershipConflict: true } } })
    assert.equal(identity.browserOwnsSharedId('grok-bot'), false)
    assert.equal(identity.resolveClaimIdentity('grok-bot', 'Grok Bot').bot_id, 'grok-abc123')
  })

  it('does not count a shared id without an owner key', () => {
    write(STATE, { owner_keys: {}, published: { 'grok-bot': { enabled: true } } })
    assert.equal(identity.browserOwnsSharedId('grok-bot'), false)
  })
})

describe('moving local slices', () => {
  it('moves claims and seen-link rows from the shared id to the new bot', () => {
    seedLedger(
      [
        { id: 'a', bot_id: 'grok-bot', bot_name: 'Grok Bot' },
        { id: 'b', bot_id: 'llmcake', bot_name: 'llmcake' },
      ],
      { h1: { claim_id: 'a', bot_id: 'grok-bot' } },
    )
    assert.equal(identity.rehomeLocalClaims('grok-bot', 'grok-abc123', "Jo's Grok"), 1)
    const ledger = read(LEDGER)
    assert.deepEqual(ledger.claims.map((c) => [c.bot_id, c.bot_name]), [['grok-abc123', "Jo's Grok"], ['llmcake', 'llmcake']])
    assert.equal(ledger.seen_links.h1.bot_id, 'grok-abc123')
  })
})

describe('publishing shared ids and 403 conflicts', () => {
  function mockRegistry(owners) {
    const calls = []
    globalThis.localStorage.setItem('llmcake.registryUrlOverride', 'https://registry.mock.test')
    globalThis.fetch = async (url, init = {}) => {
      const path = new URL(url).pathname
      const body = init.body ? JSON.parse(init.body) : {}
      const key = init.headers && init.headers['X-Owner-Key']
      calls.push({ path, method: init.method, body })
      const reply = (status, data) => ({ ok: status < 400, status, json: async () => data })
      if (path === '/v1/bots' && init.method === 'POST') {
        const owner = owners.get(body.bot_id)
        if (owner && owner !== key) return reply(403, { ok: false, reason: 'forbidden' })
        owners.set(body.bot_id, key)
        return reply(200, { ok: true, bot: { bot_id: body.bot_id, display_name: body.display_name } })
      }
      if (path === '/v1/slices' && init.method === 'POST') {
        if (owners.get(body.bot_id) !== key) return reply(403, { ok: false, reason: 'forbidden' })
        return reply(200, { ok: true })
      }
      return reply(404, { ok: false })
    }
    return calls
  }

  it('publishing old slices saved under a shared id moves them to a cake-named bot', async () => {
    const calls = mockRegistry(new Map([['grok-bot', 'lk_someone_else_0123456789']]))
    seedLedger([{ id: 'a', bot_id: 'grok-bot', bot_name: 'Grok Bot', feedback: 'great job', cake_id: 'x', created_unix_ms: 5 }])
    const res = await registry.publishBotWithLocalSlices('grok-bot', { botName: 'Grok Bot', claims: read(LEDGER).claims, includeLocal: true })
    assert.equal(res.ok, true)
    assert.equal(res.rehomed_from, 'grok-bot')
    assert.match(res.bot_id, /^grok-[a-z0-9-]+-[0-9a-z]{3}$/)
    assert.match(res.bot_name, / Grok$/)
    assert.equal(res.uploaded, 1)
    assert.equal(read(LEDGER).claims[0].bot_id, res.bot_id)
    assert.deepEqual(calls.filter((c) => c.path === '/v1/slices').map((c) => c.body.bot_id), [res.bot_id])
    assert.equal(registry.getBotPublishSettings(res.bot_id).enabled, true)
  })

  it('regenerates the cake id when the registry says it is taken', async () => {
    const owners = new Map()
    mockRegistry(owners)
    const mine = identity.resolveClaimIdentity('grok-bot', 'Grok Bot')
    owners.set(mine.bot_id, 'lk_someone_else_0123456789')
    seedLedger([{ id: 'a', bot_id: mine.bot_id, bot_name: mine.bot_name, feedback: 'great job', created_unix_ms: 5 }])
    const res = await registry.publishBotWithLocalSlices('grok-bot', { botName: 'Grok Bot', includeLocal: true })
    assert.equal(res.ok, true)
    assert.notEqual(res.bot_id, mine.bot_id)
    assert.match(res.bot_id, /^grok-/)
    assert.equal(read(LEDGER).claims[0].bot_id, res.bot_id)
    assert.equal(owners.get(mine.bot_id), 'lk_someone_else_0123456789')
  })

  it('publishing reuses this browser\'s existing named bot', async () => {
    addNamedBot('grok-abc123', "Jo's Grok", 'grok')
    mockRegistry(new Map([['grok-bot', 'lk_someone_else_0123456789']]))
    seedLedger([{ id: 'a', bot_id: 'grok-bot', bot_name: 'Grok Bot', feedback: 'great job', created_unix_ms: 5 }])
    const res = await registry.publishBotWithLocalSlices('grok-bot', { botName: 'Grok Bot', includeLocal: true })
    assert.equal(res.bot_id, 'grok-abc123')
    assert.equal(read(LEDGER).claims[0].bot_name, "Jo's Grok")
  })

  it('a 403 on a non-shared id is reported and nothing moves', async () => {
    mockRegistry(new Map([['my-helper', 'lk_someone_else_0123456789']]))
    seedLedger([{ id: 'a', bot_id: 'my-helper', bot_name: 'Helper', feedback: 'great job', created_unix_ms: 5 }])
    const res = await registry.publishBotWithLocalSlices('my-helper', { botName: 'Helper', includeLocal: true })
    assert.equal(res.ok, false)
    assert.equal(res.status, 403)
    assert.equal(read(LEDGER).claims[0].bot_id, 'my-helper')
  })

  it('auto publish after an earlier conflict moves the new slice to this browser\'s bot', async () => {
    addNamedBot('grok-abc123', "Jo's Grok", 'grok')
    mockRegistry(new Map([['grok-bot', 'lk_someone_else_0123456789']]))
    write(STATE, { owner_keys: { 'grok-bot': 'lk_mine_0123456789' }, published: { 'grok-bot': { enabled: false, ownershipConflict: true } } })
    seedLedger([{ id: 'b', bot_id: 'grok-bot', bot_name: 'Grok Bot', feedback: 'nice work', created_unix_ms: 6 }])
    const res = await registry.autoPublishClaimIfEnabled({ id: 'b', bot_id: 'grok-bot', bot_name: 'Grok Bot', feedback: 'nice work' })
    assert.equal(res.rehomed_from, 'grok-bot')
    assert.equal(res.bot_id, 'grok-abc123')
    assert.equal(read(LEDGER).claims[0].bot_id, 'grok-abc123')
  })
})
