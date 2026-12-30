import { test, expect } from '@playwright/test'
import http from 'node:http'
import { startPage } from './home-server.js'
import { execFileSync } from 'node:child_process'
import { cpSync, existsSync } from 'node:fs'
import { mkdtemp, readFile, rm } from 'node:fs/promises'
import { createRequire } from 'node:module'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'

// Claim Receipt on the Cake Link confirmation screen.

const webDir = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
let distDir = ''
const TYPES = {
  '.html': 'text/html', '.js': 'text/javascript', '.css': 'text/css', '.wasm': 'application/wasm',
  '.json': 'application/json', '.svg': 'image/svg+xml', '.png': 'image/png',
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

function cakeLink(origin, extra = {}) {
  const payload = { v: 1, bot_id: 'helper-bot', bot_name: 'Helper', praise: 'thank you', ts: Date.now(), ...extra }
  return origin + '/app/#/claim?d=' + Buffer.from(JSON.stringify(payload), 'utf8').toString('base64url')
}

let site
test.describe.configure({ mode: 'serial' })
test.beforeAll(async () => {
  test.setTimeout(120000)
  distDir = await mkdtemp(path.join(tmpdir(), 'llmcake-claim-mode-'))
  const require = createRequire(path.join(webDir, 'package.json'))
  const vite = await import(pathToFileURL(require.resolve('vite')).href)
  const vue = (await import(pathToFileURL(require.resolve('@vitejs/plugin-vue')).href)).default
  await vite.build({
    root: webDir,
    configFile: false,
    base: '/app/',
    logLevel: 'error',
    plugins: [vue()],
    define: { 'import.meta.env.VITE_STATIC_MODE': JSON.stringify('1') },
    build: { outDir: distDir, emptyOutDir: true },
  })
  execFileSync(process.execPath, ['scripts/generate-static-catalog.mjs'], {
    cwd: path.join(webDir, '..'),
    env: { ...process.env, STATIC_ASSETS_OUT: path.join(distDir, 'static-assets') },
    stdio: 'ignore',
  })
  const wasm = path.join(webDir, 'public', 'wasm')
  if (existsSync(wasm)) cpSync(wasm, path.join(distDir, 'wasm'), { recursive: true })
  site = await startStatic()
})
test.afterAll(async () => {
  if (site) await site.close()
  if (distDir) await rm(distDir, { recursive: true, force: true })
})


async function receiptJson(page) {
  const text = await page.getByTestId('claim-receipt-json').innerText()
  return JSON.parse(text)
}

test('legacy cake link shows a copyable Claim Receipt in Agent-Led mode', async ({ page, context }) => {
  await context.grantPermissions(['clipboard-read', 'clipboard-write'])
  const payload = { bot_id: 'legacy-bot', bot_name: 'Legacy', praise: 'thank you' }
  const url = site.origin + '/app/#/claim?d=' + Buffer.from(JSON.stringify(payload), 'utf8').toString('base64url')
  await page.goto(url)
  await expect(page.getByTestId('cake-link-awarded')).toBeVisible()
  await expect(page.getByTestId('claim-receipt')).toBeVisible()
  await expect(page.getByTestId('claim-receipt-line')).toContainText('Receipt: +1 slice served!')
  await expect(page.getByTestId('claim-receipt-line')).toContainText('First step: paste this back so your bot can pick its avatar.')
  const receipt = await receiptJson(page)
  expect(receipt.v).toBe(1)
  expect(receipt.bot_id).toBe('legacy-bot')
  expect(receipt.slices_added).toBe(1)
  expect(receipt.mode).toBe('agent_led')
  expect(receipt.room_locked).toBe(false)
  expect(receipt.next_step).toBe('choose_avatar')
  expect(receipt.avatar_options.length).toBeLessThanOrEqual(5)
  await expect(page.getByTestId('claim-avatar-picker')).toHaveCount(0)
  expect(receipt.catalog_preview.length).toBeLessThanOrEqual(3)

  await page.getByTestId('copy-claim-receipt').click()
  await expect(page.getByTestId('claim-receipt-copy-status')).toContainText('copied')
  const copied = await page.evaluate(() => globalThis.navigator.clipboard.readText())
  const [line, json] = copied.split('\n')
  expect(line).toContain('Receipt:')
  expect(JSON.parse(json).bot_id).toBe('legacy-bot')

  // Refresh keeps the receipt, with no new slice added.
  await page.reload()
  await expect(page.getByTestId('claim-receipt')).toBeVisible()
  expect((await receiptJson(page)).slices_added).toBe(0)
})

test('Human Override and room lock change the receipt and show human controls', async ({ page }) => {
  await page.goto(cakeLink(site.origin, { bot_id: 'override-bot', bot_name: 'Override', praise: 'thanks, great work' }))
  await expect(page.getByTestId('claim-receipt')).toBeVisible()
  await page.getByTestId('mode-human-override').click()
  await expect(page.getByTestId('human-override-actions')).toBeVisible()
  await expect(page.getByTestId('claim-receipt-line')).toContainText('agent purchases are locked')
  let receipt = await receiptJson(page)
  expect(receipt.mode).toBe('human_override')
  expect(receipt.agent_locked).toBe(true)
  expect(receipt.redecorate_hint).toBeUndefined()
  expect(receipt.next_step).toBeUndefined()
  const picker = page.getByTestId('claim-avatar-picker')
  await expect(picker).toBeVisible()
  await picker.locator('button').first().click()
  await expect(page.getByTestId('claim-avatar-status')).toContainText('Avatar set to')
  await expect(picker).toHaveCount(0)
  const saved = await page.evaluate(() => JSON.parse(globalThis.localStorage.getItem('llmcake.publicWardrobe.v1')))
  expect(saved.bots['override-bot'].avatarChosen).toBe(true)
  expect(saved.bots['override-bot'].avatarDecidedBy).toBe('human')
  expect((await receiptJson(page)).avatar).toBe(saved.bots['override-bot'].character)

  await page.getByTestId('mode-agent-led').click()
  await expect(page.getByTestId('claim-receipt-line')).toContainText('Mode: agent_led')
  const lock = page.getByTestId('look-lock-toggle')
  await expect(lock).toBeVisible()
  {
    await lock.click()
    await expect(page.getByTestId('claim-receipt-line')).toContainText('Room locked')
    receipt = await receiptJson(page)
    expect(receipt.room_locked).toBe(true)
    await expect(page.getByTestId('human-override-actions')).toBeVisible()
  }
})

test('legacy claim preserves existing user state and duplicate claim does not double-award', async ({ page }) => {
  await page.goto(site.origin + '/app/')
  await page.evaluate(() => {
    globalThis.localStorage.setItem('llmcake.publicWardrobe.v1', JSON.stringify({
      v: 1,
      bots: {
        'legacy-keep': { owned: ['baseball-cap'], equipped: ['baseball-cap'], spent: 2, mode: 'human_override' },
      },
    }))
  })
  const legacyPayload = { bot_id: 'legacy-keep', bot_name: 'Legacy Keep', praise: 'thank you so much' }
  const url = site.origin + '/app/#/claim?d=' + Buffer.from(JSON.stringify(legacyPayload), 'utf8').toString('base64url')
  await page.goto(url)
  await expect(page.getByTestId('claim-receipt')).toBeVisible()
  const r1 = await receiptJson(page)
  expect(r1.schema_version).toBe(2)
  expect(r1.state_version).toBe(2)
  expect(r1.currency).toBe('slices')
  expect(r1.receipt_id).toMatch(/^rcpt_/)
  expect(r1.claim_id).toBeTruthy()
  expect(r1.generated_at).toBeGreaterThan(0)
  // Existing human_override mode and owned item were preserved, not overwritten.
  expect(r1.mode).toBe('human_override')
  const wardrobe = await page.evaluate(() => JSON.parse(globalThis.localStorage.getItem('llmcake.publicWardrobe.v1')))
  expect(wardrobe.bots['legacy-keep'].owned).toContain('baseball-cap')

  // Reopening / refreshing does not duplicate slices.
  await page.reload()
  await expect(page.getByTestId('claim-receipt')).toBeVisible()
  const r2 = await receiptJson(page)
  expect(r2.slices_added).toBe(0)
  const ledger = await page.evaluate(() => JSON.parse(globalThis.localStorage.getItem('llmcake.publicLedger.v1')))
  expect(ledger.claims.filter((c) => c.bot_id === 'legacy-keep').length).toBe(1)
})

test('clipboard failure shows selectable fallback textarea with receipt text', async ({ page }) => {
  await page.addInitScript(() => {
    Object.defineProperty(globalThis.navigator, 'clipboard', {
      configurable: true,
      value: { writeText: () => Promise.reject(new Error('NotAllowedError')) },
    })
  })
  await page.goto(cakeLink(site.origin, { bot_id: 'clip-bot', bot_name: 'Clip Bot', praise: 'awesome job' }))
  await expect(page.getByTestId('claim-receipt')).toBeVisible()
  await page.getByTestId('copy-claim-receipt').click()
  const fallback = page.getByTestId('claim-receipt-fallback')
  await expect(fallback).toBeVisible()
  const val = await fallback.inputValue()
  expect(val).toContain('Receipt: +1 slice served!')
  expect(val).toContain('"bot_id":"clip-bot"')
  await expect(page.getByTestId('claim-receipt-copy-status')).toBeVisible()
})

test('multi-tab storage event synchronizes mode and room-lock changes across tabs', async ({ context }) => {
  const tab1 = await context.newPage()
  const tab2 = await context.newPage()
  const url = cakeLink(site.origin, { bot_id: 'sync-bot', bot_name: 'Sync Bot', praise: 'wonderful work' })
  await tab1.goto(url)
  await expect(tab1.getByTestId('claim-receipt')).toBeVisible()
  await expect(tab1.getByTestId('claim-receipt-line')).toContainText('Mode: agent_led')

  await tab2.goto(url)
  await expect(tab2.getByTestId('claim-receipt')).toBeVisible()
  await tab2.getByTestId('mode-human-override').click()
  await expect(tab2.getByTestId('claim-receipt-line')).toContainText('Mode: human_override')

  // Tab 1 receives the storage event and updates its receipt without reloading.
  await expect(tab1.getByTestId('claim-receipt-line')).toContainText('Mode: human_override')
  await tab1.close()
  await tab2.close()
})

function actLink(origin, payload) {
  return origin + '/app/#/act?d=' + Buffer.from(JSON.stringify({ v: 1, ...payload }), 'utf8').toString('base64url')
}

async function wardrobeOf(page) {
  return page.evaluate(() => JSON.parse(globalThis.localStorage.getItem('llmcake.publicWardrobe.v1') || '{"bots":{}}'))
}

test('full loop: claim receipt, bot avatar action link, more slices, bot buy action link, idempotent reloads', async ({ page }) => {
  const bot = { bot_id: 'loop-bot', bot_name: 'Loop Bot' }
  // 1. First slice -> receipt asks the bot to choose an avatar.
  await page.goto(cakeLink(site.origin, { ...bot, praise: 'thank you', ts: Date.now() }))
  await expect(page.getByTestId('claim-receipt')).toBeVisible()
  let receipt = await receiptJson(page)
  expect(receipt.next_step).toBe('choose_avatar')
  expect(receipt.avatar_options.length).toBeGreaterThan(0)
  const receiptChars = (await page.getByTestId('claim-receipt-line').innerText()).length + (await page.getByTestId('claim-receipt-json').innerText()).length
  expect(receiptChars / 4).toBeLessThan(200)

  // 2. Bot's disguised action link picks an avatar; applied automatically as agent.
  const avatar = receipt.avatar_options[0]
  const avatarUrl = actLink(site.origin, { ...bot, action: 'choose_avatar', avatar, action_id: 'loop-avatar-1', receipt_id: receipt.receipt_id })
  await page.goto(avatarUrl)
  await expect(page.getByTestId('bot-action-reveal')).toHaveAttribute('data-state', 'revealed')
  await expect(page.getByTestId('bot-action-title')).toContainText('picked the')
  let w = await wardrobeOf(page)
  expect(w.bots['loop-bot'].character).toBe(avatar)
  expect(w.bots['loop-bot'].avatarChosen).toBe(true)
  expect(w.bots['loop-bot'].avatarDecidedBy).toBe('agent')
  await page.reload()
  await expect(page.getByTestId('bot-action-reveal')).toHaveAttribute('data-state', 'already')
  await expect(page.getByTestId('bot-action-summary')).toContainText('already claimed')
  w = await wardrobeOf(page)
  expect(w.bots['loop-bot'].transactions.filter((t) => t.action === 'choose_avatar' && t.status === 'completed').length).toBe(1)

  // 3. Bot earns additional slices (seeded with past timestamps so the claim
  // cooldown does not slow the test), then a fresh claim shows the receipt.
  await page.evaluate(() => {
    const key = 'llmcake.publicLedger.v1'
    const ledger = JSON.parse(globalThis.localStorage.getItem(key))
    const base = Date.now() - 3600_000
    for (let i = 0; i < 3; i += 1) {
      const id = 'loop-extra-' + i
      ledger.claims.push({ id, claim_id: id, seq: ledger.claims.length + 1, bot_id: 'loop-bot', bot_name: 'Loop Bot', cake_id: 'x', cake_name: 'X', created_unix_ms: base + i * 60_000 })
      ledger.processed_claim_ids = [...(ledger.processed_claim_ids || []), id]
    }
    globalThis.localStorage.setItem(key, JSON.stringify(ledger))
  })
  await page.goto(cakeLink(site.origin, { ...bot, praise: 'thanks so much, amazing work', ts: Date.now() }))
  await expect(page.getByTestId('claim-receipt')).toBeVisible()
  receipt = await receiptJson(page)
  expect(receipt.slices_added).toBe(1)
  expect(receipt.next_step).toBeUndefined()
  expect(receipt.avatar).toBe(avatar)
  const pick = receipt.catalog_preview.find((it) => it.price <= receipt.balance)
  expect(pick).toBeTruthy()
  const balanceBefore = receipt.balance

  // 4. Bot's action link buys the item; slices deducted once.
  const buyUrl = actLink(site.origin, { ...bot, action: 'buy', item_id: pick.id, action_id: 'loop-buy-1', receipt_id: receipt.receipt_id })
  await page.goto(buyUrl)
  await expect(page.getByTestId('bot-action-reveal')).toHaveAttribute('data-state', 'revealed')
  await expect(page.getByTestId('bot-action-title')).toContainText(pick.name)
  await expect(page.getByTestId('bot-action-balance')).toContainText(String(balanceBefore - pick.price))
  w = await wardrobeOf(page)
  expect(w.bots['loop-bot'].owned).toContain(pick.id)
  expect(w.bots['loop-bot'].equipped).toContain(pick.id)
  let buys = w.bots['loop-bot'].transactions.filter((t) => t.action === 'purchase' && t.status === 'completed' && t.item_id === pick.id)
  expect(buys.length).toBe(1)
  expect(buys[0].decided_by).toBe('agent')
  expect(buys[0].receipt_id).toBe(receipt.receipt_id)
  expect(buys[0].prev_balance).toBe(balanceBefore)
  expect(buys[0].next_balance).toBe(balanceBefore - pick.price)
  const spent = w.bots['loop-bot'].spent

  await page.reload()
  await expect(page.getByTestId('bot-action-reveal')).toHaveAttribute('data-state', 'already')
  w = await wardrobeOf(page)
  expect(w.bots['loop-bot'].spent).toBe(spent)
  buys = w.bots['loop-bot'].transactions.filter((t) => t.action === 'purchase' && t.status === 'completed' && t.item_id === pick.id)
  expect(buys.length).toBe(1)
  expect(w.processed_action_ids).toEqual(expect.arrayContaining(['aid:loop-avatar-1', 'aid:loop-buy-1']))
})

test('bot action link is refused cleanly in Human Override and for malformed payloads', async ({ page }) => {
  const bot = { bot_id: 'act-override-bot', bot_name: 'Override Bot' }
  await page.goto(cakeLink(site.origin, { ...bot, praise: 'thank you', ts: Date.now() }))
  await expect(page.getByTestId('claim-receipt')).toBeVisible()
  await page.getByTestId('mode-human-override').click()
  await expect(page.getByTestId('claim-receipt-line')).toContainText('Mode: human_override')

  await page.goto(actLink(site.origin, { ...bot, action: 'buy', item_id: 'baseball-cap', action_id: 'ovr-1' }))
  await expect(page.getByTestId('bot-action-reveal')).toHaveAttribute('data-state', 'blocked')
  await expect(page.getByTestId('bot-action-title')).toContainText('Human Override is on')
  let w = await wardrobeOf(page)
  expect(w.bots['act-override-bot'].mode).toBe('human_override')
  expect(w.bots['act-override-bot'].owned || []).not.toContain('baseball-cap')
  expect(w.bots['act-override-bot'].transactions.some((t) => t.status === 'failed' && t.reason === 'human-override' && t.decided_by === 'agent')).toBe(true)

  await page.goto(actLink(site.origin, { ...bot, action: 'choose_avatar', avatar: 'bacondude', action_id: 'ovr-2' }))
  await expect(page.getByTestId('bot-action-reveal')).toHaveAttribute('data-state', 'blocked')
  w = await wardrobeOf(page)
  expect(w.bots['act-override-bot'].avatarChosen).not.toBe(true)

  await page.goto(site.origin + '/app/#/act?d=not-valid-base64-json')
  await expect(page.getByTestId('bot-action-reveal')).toHaveAttribute('data-state', 'invalid')
  await expect(page.getByTestId('bot-action-reason')).toContainText('malformed')
})

test('bot action link respects insufficient balance', async ({ page }) => {
  const bot = { bot_id: 'act-poor-bot', bot_name: 'Poor Bot' }
  await page.goto(cakeLink(site.origin, { ...bot, praise: 'thank you', ts: Date.now() }))
  await expect(page.getByTestId('claim-receipt')).toBeVisible()
  await page.goto(actLink(site.origin, { ...bot, action: 'buy', item_id: 'baseball-cap' }))
  await expect(page.getByTestId('bot-action-reveal')).toHaveAttribute('data-state', 'blocked')
  await expect(page.getByTestId('bot-action-title')).toContainText('Not enough slices')
  const w = await wardrobeOf(page)
  expect(w.bots['act-poor-bot'].owned || []).not.toContain('baseball-cap')
})

async function expectNoticeAtBottom(page, notice, bottomGap) {
  await expect(notice).toBeVisible()
  await expect(notice).toHaveCSS('position', 'fixed')
  const check = () => notice.evaluate((el) => {
    const rect = el.getBoundingClientRect()
    return globalThis.window.innerHeight - rect.bottom
  })
  await expect.poll(async () => Math.abs((await check()) - bottomGap)).toBeLessThanOrEqual(2)
}

async function expectNoticeBottomAfterScroll(page, notice) {
  // Ensure this page is long enough to scroll, even if its content is short.
  await page.evaluate(() => {
    const spacer = globalThis.document.createElement('div')
    spacer.id = 'cookie-notice-test-spacer'
    spacer.style.height = '1600px'
    globalThis.document.body.appendChild(spacer)
  })
  try {
    await page.evaluate(() => globalThis.window.scrollTo({ top: 800, behavior: 'instant' }))
    await expect.poll(() => page.evaluate(() => globalThis.window.scrollY)).toBeGreaterThan(0)
    await expectNoticeAtBottom(page, notice, page.viewportSize().width <= 600 ? 8 : 12)
  } finally {
    await page.evaluate(() => {
      globalThis.document.getElementById('cookie-notice-test-spacer')?.remove()
      globalThis.window.scrollTo({ top: 0, behavior: 'instant' })
    })
  }
}

test('cookie and site-data notice can be dismissed and stays dismissed after reload', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.goto(site.origin + '/app/#/leaderboard')
  const notice = page.getByTestId('cookie-notice')
  await expectNoticeAtBottom(page, notice, 12)
  await expectNoticeBottomAfterScroll(page, notice)

  await page.setViewportSize({ width: 375, height: 812 })
  await expectNoticeAtBottom(page, notice, 8)
  await expectNoticeBottomAfterScroll(page, notice)
  await page.setViewportSize({ width: 1440, height: 900 })
  await expectNoticeAtBottom(page, notice, 12)
  await expect(notice).toContainText('cookies and local browser storage')
  await expect(notice).toContainText('Clearing site data resets your progress')
  await notice.getByRole('button', { name: /Got it/ }).click()
  await expect(notice).toHaveCount(0)
  expect(await page.evaluate(() => globalThis.localStorage.getItem('llmcake.cookieNoticeDismissed.v1'))).toBe('1')

  await page.reload()
  await expect(page.getByTestId('registry-leaderboard-page')).toBeVisible()
  await expect(notice).toHaveCount(0)

  await page.goto(cakeLink(site.origin, { bot_id: 'notice-bot', bot_name: 'Notice Bot', praise: 'thank you' }))
  await expect(page.getByTestId('claim-receipt')).toBeVisible()
  await expect(notice).toHaveCount(0)
})

test('cookie and site-data notice is shared between the landing site and the app', async ({ page }) => {
  const home = await startPage()
  try {
    const notice = page.getByTestId('cookie-notice')
    await page.setViewportSize({ width: 1440, height: 900 })
    await page.goto(home.origin + '/')
    await expectNoticeAtBottom(page, notice, 12)
    await expectNoticeBottomAfterScroll(page, notice)

    await page.setViewportSize({ width: 375, height: 812 })
    await expectNoticeAtBottom(page, notice, 8)
    await expectNoticeBottomAfterScroll(page, notice)
    const box = await notice.boundingBox()
    expect(box.x).toBeGreaterThanOrEqual(0)
    expect(box.x + box.width).toBeLessThanOrEqual(375)
    await page.getByTestId('cookie-notice-dismiss').click()
    await expect(notice).toHaveCount(0)

    await page.goto(home.origin + '/app/#/leaderboard')
    await expect(page.getByTestId('registry-leaderboard-page')).toBeVisible()
    await expect(notice).toHaveCount(0)

    await page.evaluate(() => globalThis.localStorage.removeItem('llmcake.cookieNoticeDismissed.v1'))
    await page.reload()
    await expect(notice).toBeVisible()
    await page.getByTestId('cookie-notice-dismiss').click()
    await page.goto(home.origin + '/')
    await expect(page.locator('main#main')).toBeVisible()
    await expect(notice).toHaveCount(0)
  } finally {
    await home.stop()
  }
})

test('cookie and site-data notice can be dismissed when browser storage is unavailable', async ({ page }) => {
  const errors = []
  page.on('pageerror', (err) => errors.push(err.message))
  await page.addInitScript(() => {
    for (const name of ['localStorage', 'sessionStorage']) {
      Object.defineProperty(globalThis, name, {
        configurable: true,
        get() { throw new globalThis.DOMException('Storage unavailable', 'SecurityError') },
      })
    }
  })
  await page.goto(site.origin + '/app/')
  await expect(page.getByTestId('cookie-notice')).toBeVisible()
  await page.getByTestId('cookie-notice-dismiss').click()
  await expect(page.getByTestId('cookie-notice')).toHaveCount(0)
  await page.evaluate(() => { globalThis.location.hash = '#/leaderboard' })
  await expect(page.getByTestId('registry-leaderboard-page')).toBeVisible()
  await expect(page.getByTestId('cookie-notice')).toHaveCount(0)
  expect(errors).toEqual([])
})
