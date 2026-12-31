import { test, expect } from '@playwright/test'
import http from 'node:http'
import { execFileSync } from 'node:child_process'
import { readFile, mkdir } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const webDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const root = path.resolve(webDir, '..')
const siteDir = path.join(webDir, 'dist-home-live-e2e')
const API = 'https://cake-api.mock.test'
const types = {
  '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.json': 'application/json',
  '.png': 'image/png', '.svg': 'image/svg+xml', '.webp': 'image/webp', '.woff2': 'font/woff2', '.ttf': 'font/ttf',
}
let server
let origin

test.beforeAll(async () => {
  test.setTimeout(120000)
  execFileSync('npx', ['vite', 'build', '--outDir', siteDir], {
    cwd: path.join(root, 'site'),
    env: { ...process.env, PAGES_BASE: '/', VITE_CAKE_API_BASE: API, VITE_REGISTRY_URL: API },
    stdio: 'pipe',
  })
  await mkdir(path.join(siteDir, 'app'), { recursive: true })
  execFileSync(process.execPath, [path.join(root, 'scripts/generate-static-catalog.mjs')], {
    cwd: root,
    env: { ...process.env, STATIC_ASSETS_OUT: path.join(siteDir, 'app', 'static-assets') },
    stdio: 'pipe',
  })
  server = http.createServer(async (req, res) => {
    try {
      const url = new URL(req.url, 'http://127.0.0.1')
      let file = path.join(siteDir, decodeURIComponent(url.pathname))
      if (url.pathname === '/app/') {
        res.writeHead(200, { 'content-type': 'text/html' })
        res.end('<!doctype html><title>App destination</title>')
        return
      }
      if (url.pathname.endsWith('/')) file = path.join(file, 'index.html')
      const body = await readFile(file)
      res.writeHead(200, { 'content-type': types[path.extname(file)] || 'application/octet-stream' })
      res.end(body)
    } catch {
      res.writeHead(404)
      res.end()
    }
  })
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve))
  origin = 'http://127.0.0.1:' + server.address().port
})

test.afterAll(async () => {
  if (server) await new Promise((resolve) => server.close(resolve))
})

async function mock(page) {
  const requests = []
  const writes = []
  const item = (item_id, category, slot) => ({ item_id, id: item_id, name: item_id, category, slot, acquired_at: 1 })
  const kitchen = item('kitchen', 'rooms', 'room')
  const fridge = item('fridge', 'furniture', 'furniture')
  const hat = item('cowboy-hat', 'outfits_hats', 'head')
  const glasses = item('round-glasses', 'outfits_hats', 'eyewear')
  const bots = {
    'chatgpt-3kwuyb': {
      bot_id: 'chatgpt-3kwuyb', bot_name: "Flobert's ChatGPT", display_name: "Flobert's ChatGPT",
      avatar_config: { character: 'robothead', stage: 'kitchen', equipped_items: {} },
      balance: 4, total_earned: 6, owned_items: [kitchen, fridge, hat, glasses],
      placed_items: [kitchen, fridge, hat], unplaced_items: [glasses], recent_ledger: [],
    },
    'other-bot': {
      bot_id: 'other-bot', bot_name: 'Other Bot', display_name: 'Other Bot',
      avatar_config: { character: 'cool-cone', stage: 'none', equipped_items: {} },
      balance: 0, total_earned: 0, owned_items: [], placed_items: [], unplaced_items: [], recent_ledger: [],
    },
  }
  await page.route((url) => url.origin === API || url.hostname.endsWith('workers.dev'), async (route) => {
    const req = route.request()
    const url = new URL(req.url())
    const headers = {
      'access-control-allow-origin': '*',
      'access-control-allow-headers': 'content-type,authorization,x-owner-key',
      'access-control-allow-methods': 'GET,POST,PATCH,OPTIONS',
    }
    if (req.method() === 'OPTIONS') return route.fulfill({ status: 204, headers })
    if (req.method() !== 'GET') {
      writes.push(url.pathname)
      return route.fulfill({ status: 400, headers, body: '{}' })
    }
    if (url.pathname.startsWith('/api/bot/')) {
      const id = decodeURIComponent(url.pathname.slice('/api/bot/'.length))
      requests.push(id)
      return route.fulfill({
        status: bots[id] ? 200 : 404, headers, contentType: 'application/json',
        body: JSON.stringify(bots[id] ? { ok: true, ...bots[id] } : { ok: false }),
      })
    }
    return route.fulfill({ status: 200, headers, contentType: 'application/json', body: JSON.stringify({ ok: true, entries: [], items: [] }) })
  })
  return { requests, writes }
}

test('first visit shows the still Bakery Rabbit in the kitchen with every kitchen object', async ({ page }, testInfo) => {
  const calls = await mock(page)
  await page.setViewportSize({ width: 1440, height: 1000 })
  await page.goto(origin + '/')
  const card = page.getByTestId('hero-player-card')
  const live = card.getByTestId('shared-live-avatar')
  await expect(live).toHaveAttribute('data-status', 'ready')
  await expect(card.locator('.arcade-stage-caption')).toHaveText('BAKERY RABBIT')
  await expect(live.getByTestId('live-avatar-plate')).toHaveAttribute('src', /stages\/kitchen\.png$/)
  const rabbit = live.locator('.arcade-hero-rabbit')
  await expect(rabbit).toBeVisible()
  await expect(rabbit).toHaveCSS('animation-name', 'none')

  const manifest = JSON.parse(await readFile(path.join(root, 'data/stages/manifest.json'), 'utf8'))
  const expected = manifest.furniture.filter((f) => f.rooms.includes('kitchen')).map((f) => f.id).sort()
  const actual = await live.locator('.room-furniture').evaluateAll((els) => els.map((el) => el.getAttribute('data-testid').slice('room-furniture-'.length)).sort())
  expect(actual).toEqual(expected)
  await expect.poll(() => live.locator('img').evaluateAll((els) => els.every((el) => el.complete && el.naturalWidth > 0))).toBe(true)
  await expect(card.getByTestId('hero-live-avatar-link')).toHaveCount(0)
  await testInfo.attach('homepage-default-kitchen', { body: await card.screenshot(), contentType: 'image/png' })
  expect(calls.requests).toEqual([])
  expect(calls.writes).toEqual([])
})

for (const source of ['selected', 'owner']) {
  test('homepage renders the ' + source + ' bot live from D1', async ({ page }) => {
    const calls = await mock(page)
    await page.addInitScript((source) => {
      localStorage.setItem('llmcake.registryState.v1', JSON.stringify({
        v: 1, published: {},
        owner_keys: { [source === 'owner' ? 'chatgpt-3kwuyb' : 'other-bot']: 'test-owner-key-0123456789' },
      }))
      if (source === 'selected') localStorage.setItem('llmcake.activeBotId', 'chatgpt-3kwuyb')
    }, source)
    await page.goto(origin + '/')
    const card = page.getByTestId('hero-player-card')
    const live = card.getByTestId('shared-live-avatar')
    await expect(live).toHaveAttribute('data-character', 'robothead')
    await expect(card.locator('.arcade-stage-caption')).toHaveText("Flobert's ChatGPT")
    await expect(card.locator('.arcade-stage-badge')).toContainText('Sous Whisk')
    await expect(card.locator('.arcade-stage-badge')).toContainText('4 SLICE')
    await expect(live.locator('.arcade-hero-rabbit')).toHaveCount(0)
    await expect(live.locator('.room-furniture[data-testid="room-furniture-fridge"]')).toHaveCount(1)
    await expect(live.locator('.room-furniture[data-testid="room-furniture-window"]')).toHaveCount(0)
    await expect(live.locator('.agent-avatar-gear')).toHaveCount(1)
    const avatarStrip = live.locator('.agent-avatar-strip')
    await expect(avatarStrip).toHaveCSS('background-image', /robothead\.png/)
    expect(calls.requests.every((id) => id === 'chatgpt-3kwuyb')).toBe(true)

    const destination = origin + '/app/#/?tab=avatar&bot=chatgpt-3kwuyb'
    await expect(card.getByTestId('hero-live-avatar-link')).toHaveAttribute('href', '/app/#/?tab=avatar&bot=chatgpt-3kwuyb')
    const previewLink = page.getByTestId('live-avatar-link')
    if (await previewLink.count()) await expect(previewLink).toHaveAttribute('href', '/app/#/?tab=avatar&bot=chatgpt-3kwuyb')
    await card.getByTestId('hero-live-avatar-link').click()
    await expect(page).toHaveURL(destination)
    expect(calls.writes).toEqual([])
  })
}
