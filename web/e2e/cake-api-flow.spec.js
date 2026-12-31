import { test, expect } from '@playwright/test'
import http from 'node:http'
import { execFileSync } from 'node:child_process'
import { existsSync, mkdirSync, rmSync } from 'node:fs'
import { readFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const webDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const distDir = path.join(webDir, 'dist-cake-api-e2e')
const MOCK_API = 'https://cake-api.mock.test'

const TYPES = {
  '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.wasm': 'application/wasm',
  '.json': 'application/json', '.svg': 'image/svg+xml', '.png': 'image/png', '.gif': 'image/gif',
  '.webmanifest': 'application/manifest+json',
}

function startStatic() {
  const server = http.createServer(async (req, res) => {
    try {
      const url = new URL(req.url, 'http://127.0.0.1')
      let file = path.join(distDir, decodeURIComponent(url.pathname).replace(/^\/app\/?/, '/'))
      if (url.pathname.endsWith('/')) file = path.join(file, 'index.html')
      const body = await readFile(file)
      res.writeHead(200, { 'content-type': TYPES[path.extname(file)] || 'application/octet-stream' })
      res.end(body)
    } catch {
      res.writeHead(404)
      res.end('not found')
    }
  })
  return new Promise((resolve) => {
    server.listen(0, '127.0.0.1', () => {
      resolve({ origin: 'http://127.0.0.1:' + server.address().port, close: () => new Promise((r) => server.close(r)) })
    })
  })
}

let srv

test.beforeAll(async () => {
  test.setTimeout(120000)
  const lockDir = distDir + '.lock'
  // Parallel workers share this bundle; only one may build it, and none may serve a partial build.
  while (true) {
    try {
      mkdirSync(lockDir)
      break
    } catch (err) {
      if (err.code !== 'EEXIST') throw err
      await new Promise((resolve) => globalThis.setTimeout(resolve, 200))
    }
  }
  try {
    if (!existsSync(path.join(distDir, 'index.html'))) {
      execFileSync('npx', ['vite', 'build', '--bypass-lock', '--base', './', '--outDir', distDir], {
        cwd: webDir,
        env: { ...process.env, VITE_STATIC_MODE: '1', VITE_CAKE_API_BASE: MOCK_API, VITE_REGISTRY_URL: MOCK_API },
        stdio: 'pipe',
      })
    }
    if (!existsSync(path.join(distDir, 'static-assets', 'wardrobe-catalog.json'))) {
      const repoRoot = path.resolve(webDir, '..')
      execFileSync(process.execPath, [path.join(repoRoot, 'scripts/generate-static-catalog.mjs')], {
        cwd: repoRoot,
        env: { ...process.env, STATIC_ASSETS_OUT: path.join(distDir, 'static-assets') },
        stdio: 'pipe',
      })
    }
  } finally {
    rmSync(lockDir, { recursive: true, force: true })
  }
  srv = await startStatic()
})

test.afterAll(async () => {
  if (srv) await srv.close()
})

test('D1-backed API flow clears legacy localStorage keys and never writes publicLedger/publicWardrobe', async ({ page }) => {
  const cors = {
    'access-control-allow-origin': '*',
    'access-control-allow-methods': 'GET,POST,PATCH,DELETE,OPTIONS',
    'access-control-allow-headers': 'content-type,authorization,x-owner-key',
  }
  let botState = {
    bot_id: 'grok-bot',
    bot_name: 'Grok Bot',
    display_name: 'Grok Bot',
    assistant_kind: 'grok',
    avatar_config: { character: 'bacondude', stage: 'none', equipped_items: {} },
    balance: 2,
    total_earned: 2,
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

  await page.route(MOCK_API + '/**', async (route) => {
    const req = route.request()
    const url = new URL(req.url())
    const method = req.method()
    const reply = (status, data) => route.fulfill({ status, headers: { ...cors, 'content-type': 'application/json' }, body: JSON.stringify(data) })
    if (method === 'OPTIONS') return route.fulfill({ status: 204, headers: cors })
    if (method === 'GET' && url.pathname === '/api/catalog') {
      return reply(200, { ok: true, items: [{ item_id: 'baseball-cap', name: 'Baseball Cap', price: 2, category: 'outfits_hats', slot: 'head', featured: true }], metadata: botState.config })
    }
    if (method === 'GET' && url.pathname === '/api/leaderboard') {
      return reply(200, { ok: true, entries: [{ rank: 1, bot_id: 'grok-bot', bot_name: 'Grok Bot', total_earned: botState.total_earned, balance: botState.balance }] })
    }
    if (method === 'GET' && url.pathname.startsWith('/api/bot/')) {
      return reply(200, { ok: true, ...botState })
    }
    if (method === 'POST' && url.pathname === '/api/claim') {
      botState.balance += 1
      botState.total_earned += 1
      return reply(201, {
        ok: true, duplicate: false, claim_id: 'clm_e2e_1', receipt_id: 'rcpt_e2e_1',
        slices_added: 1, ...botState, catalog_preview: [], decision_prompt: 'Balance updated.',
      })
    }
    if (method === 'GET' && url.pathname === '/v1/leaderboard') {
      return reply(200, { ok: true, period: 'all', entries: [] })
    }
    return reply(200, { ok: true })
  })

  // Seed legacy localStorage keys BEFORE opening the app
  await page.addInitScript(() => {
    globalThis.localStorage.setItem('llmcake.publicLedger.v1', JSON.stringify({ v: 1, claims: [] }))
    globalThis.localStorage.setItem('llmcake.publicWardrobe.v1', JSON.stringify({ v: 1, bots: { default: { balance: 999 } } }))
  })

  await page.goto(srv.origin + '/app/')
  await page.waitForTimeout(800)

  const remaining = await page.evaluate(() => ({
    ledger: globalThis.localStorage.getItem('llmcake.publicLedger.v1'),
    wardrobe: globalThis.localStorage.getItem('llmcake.publicWardrobe.v1'),
  }))
  expect(remaining.ledger).toBeNull()
  expect(remaining.wardrobe).toBeNull()
})

async function mockSetupApi(page, botId, botName) {
  const cors = {
    'access-control-allow-origin': '*',
    'access-control-allow-methods': 'GET,POST,PATCH,DELETE,OPTIONS',
    'access-control-allow-headers': 'content-type,authorization,x-owner-key',
  }
  const claims = []
  await page.route(MOCK_API + '/**', async (route) => {
    const req = route.request()
    const url = new URL(req.url())
    const reply = (status, data) => route.fulfill({ status, headers: { ...cors, 'content-type': 'application/json' }, body: JSON.stringify(data) })
    if (req.method() === 'OPTIONS') return route.fulfill({ status: 204, headers: cors })
    const state = {
      bot_id: botId, bot_name: botName, display_name: botName, avatar_config: {},
      balance: claims.length, total_earned: claims.length, rank: 1, rank_title: 'Crumb Rookie',
      mode: 'agent_led', room_locked: false, owned_items: [], placed_items: [], unplaced_items: [],
      recent_ledger: [], config: {},
    }
    if (req.method() === 'POST' && url.pathname === '/api/claim') {
      claims.push(req.postDataJSON())
      return reply(201, {
        ok: true, duplicate: false, claim_id: 'clm_praise_1', receipt_id: 'rcpt_praise_1',
        slices_added: 1, ...state, balance: claims.length, total_earned: claims.length,
        catalog_preview: [], decision_prompt: '',
      })
    }
    if (url.pathname.startsWith('/api/bot/')) return reply(200, { ok: true, ...state })
    if (url.pathname === '/api/catalog') return reply(200, { ok: true, items: [], metadata: {} })
    if (url.pathname === '/api/leaderboard' || url.pathname === '/v1/leaderboard') return reply(200, { ok: true, entries: [] })
    return reply(200, { ok: true })
  })
  return claims
}

test('setup page shows and copies one universal prompt for the selected bot', async ({ page }) => {
  await mockSetupApi(page, 'unused-bot', 'Unused')
  await page.addInitScript(() => {
    Object.defineProperty(globalThis.navigator, 'clipboard', {
      configurable: true,
      value: { writeText: async (value) => { globalThis.__copiedPrompt = value } },
    })
  })
  await page.goto(srv.origin + '/app/#/setup')
  const snippet = page.getByTestId('instructions-snippet')
  await expect(snippet).toContainText('Your bot_id is <your-lowercase-slug>')

  await page.getByTestId('ai-nickname').fill('Flobert')
  await page.getByTestId('create-bot-btn').click()
  const id = (await page.getByTestId('my-bot-id').first().textContent()).trim()
  await expect(snippet).toContainText('Your bot_id is ' + id + ' and your bot name is Flobert\'s ChatGPT')
  const text = await snippet.textContent()
  expect(text).toContain('Register yourself once')
  expect(text).toContain("open https://api.llmcake.workers.dev/leaderboard and follow your own bot's link")
  expect(text).toContain('pick an avatar id from https://api.llmcake.workers.dev/avatars')
  expect(text).toContain('🍰 <a cake line> [🍰 Claim the cake slice](https://fremen-labs.github.io/llmcake/app/#/claim?d=<payload>)')
  expect(text).not.toContain('Tap to serve it:')
  expect(text).not.toContain('[🍰 Serve the cake]')
  expect(text).toContain('https://fremen-labs.github.io/llmcake/app/#/act?d=')
  expect(text).toContain('Add a cake link ONLY when my latest message itself praises, thanks, or celebrates you.')
  expect(text).toContain("Never add one to replies about checking stats, buying, avatars, or when you couldn't complete something.")
  expect(text).not.toContain('Only add a cake link for genuine praise')
  expect(text).not.toContain('<BOT_ID>')

  await page.getByTestId('copy-instructions-btn').click()
  await expect.poll(() => page.evaluate(() => globalThis.__copiedPrompt)).toBe(text)
})

test('awarded claim page shows the praise from the link', async ({ page }) => {
  const claims = await mockSetupApi(page, 'chatgpt-praise-test', 'Praise Bot')
  const praise = 'Thank you so much, this was really helpful!'
  const d = Buffer.from(JSON.stringify({
    v: 1, bot_id: 'chatgpt-praise-test', bot_name: 'Praise Bot', praise, ts: Date.now(),
  })).toString('base64url')
  await page.goto(srv.origin + '/app/#/claim?d=' + d)
  await expect(page.getByTestId('cake-link-awarded')).toBeVisible()
  await expect(page.getByTestId('cake-link-praise')).toHaveText('“' + praise + '”')
  expect(claims.length).toBe(1)
  expect(claims[0].praise).toBe(praise)
})


test('claim, avatar, purchase and redecoration pages show fresh authoritative values', async ({ page }) => {
  const cors = {
    'access-control-allow-origin': '*',
    'access-control-allow-methods': 'GET,POST,PATCH,DELETE,OPTIONS',
    'access-control-allow-headers': 'content-type,authorization,x-owner-key',
  }
  const cap = { item_id: 'baseball-cap', name: 'Baseball Cap', price: 2, category: 'outfits_hats', slot: 'head', min_rank: 1, featured: true }
  const bot = {
    bot_id: 'chatgpt-display-test', bot_name: 'Display Bot', display_name: 'Display Bot',
    avatar_config: {}, balance: 15, total_earned: 15, rank: 3, rank_title: 'Pastry Pro',
    leaderboard_position: 2, mode: 'agent_led', room_locked: false,
    owned_items: [], placed_items: [], unplaced_items: [], recent_ledger: [], config: {},
  }
  await page.route(MOCK_API + '/**', async (route) => {
    const req = route.request()
    const url = new URL(req.url())
    const reply = (status, data) => route.fulfill({ status, headers: { ...cors, 'content-type': 'application/json' }, body: JSON.stringify(data) })
    if (req.method() === 'OPTIONS') return route.fulfill({ status: 204, headers: cors })
    if (req.method() === 'POST' && url.pathname === '/api/claim') {
      bot.balance += 1
      bot.total_earned += 1
      return reply(201, { ok: true, duplicate: false, claim_id: 'clm_display_1', receipt_id: 'rcpt_display_1', slices_added: 1, ...bot })
    }
    if (req.method() === 'POST' && url.pathname === '/v1/bots') {
      bot.avatar_config = req.postDataJSON().avatar_config
      return reply(200, { ok: true, bot_id: bot.bot_id })
    }
    if (req.method() === 'POST' && url.pathname === '/api/buy') {
      bot.balance -= 2
      bot.owned_items = [cap]
      bot.unplaced_items = [cap]
      return reply(201, { ok: true, status: 'purchased', item: cap, balance: bot.balance, total_earned: bot.total_earned })
    }
    if (req.method() === 'POST' && url.pathname === '/api/redecorate') {
      bot.placed_items = [{ ...cap }]
      bot.unplaced_items = []
      return reply(200, { ok: true, status: 'redecorated', placements: bot.placed_items })
    }
    if (url.pathname.startsWith('/api/bot/')) return reply(200, { ok: true, ...bot })
    if (url.pathname === '/api/catalog') return reply(200, { ok: true, items: [cap], metadata: {} })
    if (url.pathname === '/api/leaderboard' || url.pathname === '/v1/leaderboard') return reply(200, { ok: true, entries: [] })
    return reply(200, { ok: true })
  })

  const open = async (kind, data) => {
    await page.goto('about:blank')
    await page.goto(srv.origin + '/app/#/' + kind + '?d=' + Buffer.from(JSON.stringify({ v: 1, bot_id: bot.bot_id, ...data })).toString('base64url'))
  }

  await open('claim', { bot_name: bot.bot_name, praise: 'You are wonderful, thank you!', ts: Date.now() })
  await expect(page.getByTestId('cake-link-awarded')).toBeVisible()
  await expect(page.getByTestId('cake-link-wallet')).toHaveText(/16 slices\s+·\s+2 Full Cakes\s+·\s+Rank 3 \(Pastry Pro\)/)
  await expect(page.getByTestId('cake-link-receipt')).toHaveText('#rcpt_display_1')
  await expect(page.getByTestId('cake-link-leaderboard')).toHaveText('#2')
  await expect(page.getByTestId('cake-link-praise')).toHaveText('“You are wonderful, thank you!”')
  await expect(page.getByTestId('claim-receipt-json')).not.toBeEmpty()
  const receipt = JSON.parse(await page.getByTestId('claim-receipt-json').textContent())
  assertReceipt(receipt)

  function assertReceipt(r) {
    expect(r.receipt_id).toBe('rcpt_display_1')
    expect(r.claim_id).toBe('clm_display_1')
    expect(r.bot_id).toBe(bot.bot_id)
    expect(r.bot_name).toBe('Display Bot')
    expect(r.slices_added).toBe(1)
    expect(r.balance).toBe(16)
    expect(r.rank).toBe(3)
    expect(r.pos).toBe(2)
    expect(r.mode).toBe('agent_led')
    expect(r.room_locked).toBe(false)
    expect(r.unplaced_items).toEqual([])
    expect(r.next_step).toBe('choose_avatar')
    expect(r.currency).toBe('slices')
    expect(Number.isFinite(r.ts)).toBe(true)
  }

  await open('act', { action: 'choose_avatar', avatar: 'bacondude', action_id: 'display-avatar' })
  await expect(page.getByTestId('bot-action-balance')).toHaveText('16 slices')
  await expect(page.getByTestId('bot-action-bot')).toContainText('Display Bot')
  await expect(page.getByTestId('bot-action-title')).toContainText('Display Bot picked')

  await open('claim', { bot_name: bot.bot_name, praise: 'This was great, thank you!', ts: Date.now() })
  await expect(page.getByTestId('claim-receipt-json')).not.toBeEmpty()
  await expect.poll(async () => JSON.parse(await page.getByTestId('claim-receipt-json').textContent()).avatar).toBe('bacondude')

  await open('act', { action: 'buy', item_id: 'baseball-cap', action_id: 'display-buy' })
  await expect(page.getByTestId('bot-action-balance')).toHaveText('15 slices')
  await expect(page.getByTestId('bot-action-title')).toContainText('Display Bot picked out Baseball Cap')
  await expect(page.getByTestId('bot-action-summary')).toContainText('Baseball Cap · 2 slices · 15 slices left.')

  await open('act', { action: 'redecorate', items: ['baseball-cap'], action_id: 'display-red' })
  await expect(page.getByTestId('bot-action-balance')).toHaveText('15 slices')
  await expect(page.getByTestId('bot-action-summary')).toContainText('Placed: Baseball Cap.')
  assertNoLegacy(await page.evaluate(() => Object.keys(globalThis.localStorage)))
  function assertNoLegacy(keys) {
    expect(keys).not.toContain('llmcake.publicLedger.v1')
    expect(keys).not.toContain('llmcake.publicWardrobe.v1')
  }
})

test('bakery cards and other item views render art from D1 catalog items', async ({ page }) => {
  const repoRoot = path.resolve(webDir, '..')
  if (!existsSync(path.join(distDir, 'static-assets', 'wardrobe-catalog.json'))) {
    execFileSync(process.execPath, [path.join(repoRoot, 'scripts/generate-static-catalog.mjs')], {
      cwd: repoRoot,
      env: { ...process.env, STATIC_ASSETS_OUT: path.join(distDir, 'static-assets') },
      stdio: 'pipe',
    })
  }
  const cors = {
    'access-control-allow-origin': '*',
    'access-control-allow-methods': 'GET,POST,PATCH,DELETE,OPTIONS',
    'access-control-allow-headers': 'content-type,authorization,x-owner-key',
  }
  const item = (item_id, name, category, slot, price = 2) => ({
    item_id, name, description: name, price, category, slot, min_rank: 1, featured: false,
  })
  const cap = item('baseball-cap', 'Baseball Cap', 'outfits_hats', 'head')
  const beanie = item('snowflake-beanie', 'Snowflake Beanie', 'outfits_hats', 'head', 6)
  const couch = item('couch-front', 'Front Couch', 'furniture', 'furniture:couch-front')
  const room = item('living_room', 'Living Room', 'rooms', 'room', 7)
  const kitchen = item('kitchen', 'Bakery Kitchen', 'rooms', 'room', 7)
  const unknown = item('new-d1-item', 'Unillustrated Item', 'hobbies', 'hand')
  const items = [cap, beanie, couch, room, kitchen, unknown]
  const bot = {
    bot_id: 'art-bot', bot_name: 'Art Bot', display_name: 'Art Bot',
    avatar_config: { character: 'bacondude', stage: 'living_room' },
    balance: 20, total_earned: 20, rank: 3, rank_title: 'Pastry Pro',
    mode: 'agent_led', room_locked: false,
    owned_items: [cap, beanie, couch, room],
    placed_items: [cap, couch, room].map((it, i) => ({ ...it, id: 'placement-' + i })),
    unplaced_items: [beanie], recent_ledger: [], config: {},
  }
  await page.route(MOCK_API + '/**', async (route) => {
    const req = route.request()
    const url = new URL(req.url())
    const reply = (data) => route.fulfill({ status: 200, headers: { ...cors, 'content-type': 'application/json' }, body: JSON.stringify(data) })
    if (req.method() === 'OPTIONS') return route.fulfill({ status: 204, headers: cors })
    if (url.pathname === '/api/catalog') return reply({ ok: true, items, metadata: {} })
    if (url.pathname === '/api/buy') return reply({ ok: true, status: 'purchased', item: kitchen, balance: 13 })
    if (url.pathname === '/api/redecorate') return reply({ ok: true, status: 'redecorated', placements: bot.placed_items })
    if (url.pathname.startsWith('/api/bot/')) return reply({ ok: true, ...bot })
    if (url.pathname === '/api/leaderboard' || url.pathname === '/v1/leaderboard') return reply({ ok: true, entries: [] })
    return reply({ ok: true })
  })

  const cards = page.locator('.shop-card')
  const named = (list) => cards.filter({ hasText: list })
  const expectArt = async (selected) => {
    for (const it of selected) {
      const card = named(it.name)
      await expect(card).toHaveCount(1)
      await expect(card.locator('.wardrobe-art-stage img').first()).toBeVisible()
      await expect.poll(() => card.locator('.wardrobe-art-stage img').first().evaluate((img) => img.complete && img.naturalWidth > 0)).toBe(true)
      await expect(card.locator('.wardrobe-art-fallback')).toHaveCount(0)
      expect(await card.innerText()).not.toContain('✨')
    }
  }

  await page.goto(srv.origin + '/app/')
  await expect(cards).toHaveCount(items.length)
  for (const c of await cards.all()) await c.scrollIntoViewIfNeeded()
  await expectArt([cap, beanie, couch, room, kitchen])
  await expect(named(beanie.name)).toContainText('6')
  await expect(named(unknown.name).locator('.wardrobe-art-fallback')).toHaveText('✨')

  await page.getByRole('tab', { name: /^Rooms/ }).click()
  await expect(cards).toHaveCount(2)
  await expectArt([room, kitchen])
  await expect(named(room.name).locator('.room-vignette-piece').first()).toBeAttached()

  await page.getByRole('tab', { name: /^All/ }).click()
  const filters = page.locator('.case-filter .chip')
  await filters.filter({ hasText: /^Owned/ }).click()
  await expect(cards).toHaveCount(4)
  await expectArt([cap, beanie, couch, room])
  await filters.filter({ hasText: /^Equipped/ }).click()
  await expect(cards).toHaveCount(3)
  await expectArt([cap, couch, room])

  await expect(page.getByTestId('bench-avatar-plate').first()).toHaveAttribute('src', /static-assets\/stages\/living_room\.png$/)
  await expect(page.getByTestId('room-furniture-couch-front').first()).toBeAttached()
  await expect(page.locator('.agent-avatar-gear[src$="static-assets/gear/head/ball-cap.png"]').first()).toBeAttached()

  const openAction = async (data) => {
    await page.goto('about:blank')
    const d = Buffer.from(JSON.stringify({ v: 1, bot_id: bot.bot_id, ...data })).toString('base64url')
    await page.goto(srv.origin + '/app/#/act?d=' + d)
    await expect(page.getByTestId('bot-action-card')).toBeVisible()
  }
  await openAction({ action: 'buy', item_id: 'kitchen', action_id: 'art-action-buy' })
  await expect(page.getByTestId('bot-action-art').locator('[data-item-id="kitchen"] img').first()).toBeVisible()
  await expect(page.getByTestId('bot-action-art').locator('.wardrobe-art-fallback')).toHaveCount(0)

  await openAction({ action: 'redecorate', items: ['baseball-cap'], action_id: 'art-action-red' })
  await expect(page.getByTestId('bot-action-art').locator('[data-item-id="baseball-cap"] img')).toBeVisible()
  await expect(page.getByTestId('bot-action-art').locator('[data-item-id="couch-front"] img')).toBeVisible()
})


/* global getComputedStyle */
for (const mobile of [false, true]) {
  test('D1 bakery try-on renders hats, eyewear, clothing, props, furniture and rooms on ' + (mobile ? 'touch mobile' : 'desktop'), async ({ browser }) => {
    const repoRoot = path.resolve(webDir, '..')
    if (!existsSync(path.join(distDir, 'static-assets', 'wardrobe-catalog.json'))) {
      execFileSync(process.execPath, [path.join(repoRoot, 'scripts/generate-static-catalog.mjs')], {
        cwd: repoRoot,
        env: { ...process.env, STATIC_ASSETS_OUT: path.join(distDir, 'static-assets') },
        stdio: 'pipe',
      })
    }
    const context = await browser.newContext({
      viewport: mobile ? { width: 390, height: 844 } : { width: 1440, height: 900 },
      isMobile: mobile,
      hasTouch: mobile,
      reducedMotion: 'reduce',
      serviceWorkers: 'block',
    })
    try {
      const page = await context.newPage()
      const cors = {
        'access-control-allow-origin': '*',
        'access-control-allow-methods': 'GET,POST,PATCH,DELETE,OPTIONS',
        'access-control-allow-headers': 'content-type,authorization,x-owner-key',
      }
      const item = (item_id, name, category, slot) => ({
        item_id, name, description: name, price: 3, category, slot, min_rank: 1, featured: false,
      })
      const living = item('living_room', 'Living Room', 'rooms', 'room')
      // The live catalog has no separate clothing items; this fixture covers the supported neck slot.
      const clothing = item('test-neck-scarf', 'Test Neck Scarf', 'clothing', 'neck')
      const cases = [
        [item('cowboy-hat', 'Cowboy Hat', 'outfits_hats', 'head'), '.agent-avatar-gear-head[src$="static-assets/gear/head/bucket-hat.png"]'],
        [item('round-glasses', 'Round Glasses', 'outfits_hats', 'eyewear'), '.agent-avatar-gear-eyewear[src$="static-assets/gear/eyewear/round-glasses.png"]'],
        [clothing, '.agent-avatar-gear-neck[src$="static-assets/gear/hand/fruit_apple.png"]'],
        [item('almond-milk', 'Almond Milk', 'desk_objects', 'hand'), '.agent-avatar-gear-hand[src$="static-assets/gear/hand/soymilk_almond.png"]'],
        [item('apple', 'Apple', 'hobbies', 'hand'), '.agent-avatar-gear-hand_left[src$="static-assets/gear/hand/fruit_apple.png"]'],
        [item('chair-bottom', 'Bottom Dining Chair', 'furniture', 'furniture:chair-bottom'), '[data-testid="room-furniture-chair-bottom"]'],
        [item('sofa', 'Sofa', 'furniture', 'furniture:sofa'), '[data-testid="room-furniture-sofa"]'],
        [item('kitchen', 'Kitchen', 'rooms', 'room'), 'img[src$="static-assets/stages/kitchen.png"]'],
      ]
      const bot = {
        bot_id: 'tryon-bot', bot_name: 'Tryon Bot', display_name: 'Tryon Bot',
        avatar_config: { character: 'bacondude', stage: 'living_room' },
        balance: 20, total_earned: 20, rank: 3, rank_title: 'Pastry Pro',
        mode: 'agent_led', room_locked: false,
        owned_items: [living], placed_items: [{ ...living, id: 'placement-room' }],
        unplaced_items: [], recent_ledger: [], config: {},
      }
      const writes = []
      await page.route(MOCK_API + '/**', async (route) => {
        const req = route.request()
        const url = new URL(req.url())
        const reply = (data) => route.fulfill({ status: 200, headers: { ...cors, 'content-type': 'application/json' }, body: JSON.stringify(data) })
        if (req.method() === 'OPTIONS') return route.fulfill({ status: 204, headers: cors })
        if (req.method() !== 'GET') writes.push(req.method() + ' ' + url.pathname)
        if (url.pathname === '/api/catalog') return reply({ ok: true, items: cases.map(([it]) => it), metadata: {} })
        if (url.pathname.startsWith('/api/bot/')) return reply({ ok: true, ...bot })
        if (url.pathname === '/api/leaderboard' || url.pathname === '/v1/leaderboard') return reply({ ok: true, entries: [] })
        return reply({ ok: true })
      })
      await page.route('**/static-assets/wardrobe-catalog.json*', async (route) => {
        const data = JSON.parse(await readFile(path.join(distDir, 'static-assets', 'wardrobe-catalog.json'), 'utf8'))
        data.manifest.push({
          sku: clothing.item_id, label: clothing.name, slot: 'neck',
          url: './static-assets/gear/hand/fruit_apple.png', scale: 1, offset_x: 0, offset_y: 0,
          rotation_deg: 0, price: 3, rarity: 'common', category: 'clothing', min_rank: 1, wardrobe_slot: 'clothing',
        })
        return route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(data) })
      })

      await page.goto(srv.origin + '/app/?bot_id=tryon-bot')
      const cards = page.locator('.shop-card')
      await expect(cards).toHaveCount(cases.length)
      const dismiss = page.getByRole('button', { name: 'Got it' })
      if (await dismiss.isVisible()) {
        if (mobile) await dismiss.tap()
        else await dismiss.click()
      }
      const bench = page.locator('.hero-stage')
      const dock = page.getByTestId('tryon-dock')
      await expect(bench.getByTestId('bench-avatar-plate')).toHaveAttribute('src', /stages\/living_room\.png$/)
      await expect(bench.locator('.agent-avatar-gear')).toHaveCount(0)
      // Returning to the bakery from another app route must still enable the try-on dock.
      await page.evaluate(() => { globalThis.location.hash = '#/bot/tryon-bot' })
      await expect(bench).toHaveCount(0)
      await page.evaluate(() => { globalThis.location.hash = '#/' })
      await expect(bench).toHaveCount(1)
      await expect(cards).toHaveCount(cases.length)

      const rendered = async (img) => {
        await expect(img).toHaveCount(1)
        await expect(img).toBeVisible()
        await expect.poll(() => img.evaluate((el) => {
          const r = el.getBoundingClientRect()
          return el.complete && el.naturalWidth > 0 && r.width > 0 && r.height > 0 && getComputedStyle(el).visibility !== 'hidden'
        })).toBe(true)
      }

      for (const [it, selector] of cases) {
        if (!mobile) {
          await page.mouse.move(0, 0)
          await expect(dock).toHaveCount(0)
        }
        const card = cards.filter({ has: page.getByRole('heading', { name: it.name, exact: true }) })
        const art = card.locator('.wardrobe-art-frame')
        await art.scrollIntoViewIfNeeded()
        if (mobile) await art.tap()
        else await art.hover()

        await expect(dock, it.name).toBeVisible()
        await expect(dock).toBeInViewport()
        await expect(dock.getByTestId('tryon-pill')).toHaveText('Try-On: ' + it.name)
        await rendered(dock.locator(selector))
        await rendered(bench.locator(selector))
        const room = it.category === 'rooms' ? /stages\/kitchen\.png$/ : /stages\/living_room\.png$/
        await expect(dock.locator('.tryon-dock-plate')).toHaveAttribute('src', room)
        await expect(bench.getByTestId('bench-avatar-plate')).toHaveAttribute('src', room)
        if (selector.startsWith('.agent-avatar-gear')) {
          const inside = await dock.locator(selector).evaluate((el) => {
            const a = el.closest('[data-testid="agent-avatar"]').getBoundingClientRect()
            const b = el.getBoundingClientRect()
            const x = b.left + b.width / 2
            const y = b.top + b.height / 2
            return x >= a.left && x <= a.right && y >= a.top && y <= a.bottom
          })
          expect(inside, it.name + ' overlay is anchored on the avatar').toBe(true)
        }
      }
      expect(writes).toEqual([])
    } finally {
      await context.close()
    }
  })
}
