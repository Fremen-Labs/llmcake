import { test, expect } from '@playwright/test'
import http from 'node:http'
import { execFileSync } from 'node:child_process'
import { existsSync } from 'node:fs'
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
  if (!existsSync(path.join(distDir, 'index.html'))) {
    execFileSync('npx', ['vite', 'build', '--bypass-lock', '--base', './', '--outDir', distDir], {
      cwd: webDir,
      env: { ...process.env, VITE_STATIC_MODE: '1', VITE_CAKE_API_BASE: MOCK_API, VITE_REGISTRY_URL: MOCK_API },
      stdio: 'pipe',
    })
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
  expect(text).toContain('https://fremen-labs.github.io/llmcake/app/#/claim?d=')
  expect(text).toContain('https://fremen-labs.github.io/llmcake/app/#/act?d=')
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
