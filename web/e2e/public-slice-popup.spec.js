/* global document, window, StorageEvent, BroadcastChannel, MutationObserver, Element */
import { test, expect } from '@playwright/test'
import { createServer } from 'node:http'
import { mkdtemp, readFile, rm, stat } from 'node:fs/promises'
import { createRequire } from 'node:module'
import { tmpdir } from 'node:os'
import path from 'node:path'
import { Buffer } from 'node:buffer'
import { fileURLToPath, pathToFileURL } from 'node:url'

const webRoot = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const repoRoot = path.resolve(webRoot, '..')
const STORAGE_KEY = 'llmcake.publicLedger.v1'
const CHANNEL = 'llmcake.publicSlices.v1'
const TYPES = {
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.css': 'text/css; charset=utf-8',
  '.json': 'application/json',
  '.wasm': 'application/wasm',
  '.svg': 'image/svg+xml',
  '.png': 'image/png',
}

let buildDir
let server
let origin

test.describe.configure({ timeout: 90000 })

test.beforeAll(async () => {
  test.setTimeout(120000)
  buildDir = await mkdtemp(path.join(tmpdir(), 'llmcake-static-popup-'))
  const require = createRequire(path.join(webRoot, 'package.json'))
  const vite = await import(pathToFileURL(require.resolve('vite')).href)
  const vue = (await import(pathToFileURL(require.resolve('@vitejs/plugin-vue')).href)).default
  await vite.build({
    root: webRoot,
    configFile: false,
    base: '/llmcake/app/',
    logLevel: 'error',
    plugins: [vue()],
    define: { 'import.meta.env.VITE_STATIC_MODE': JSON.stringify('1') },
    build: { outDir: buildDir, emptyOutDir: true },
  })

  server = createServer(async (req, res) => {
    try {
      const url = new globalThis.URL(req.url, 'http://127.0.0.1')
      const prefix = '/llmcake/app/'
      if (!url.pathname.startsWith(prefix)) {
        res.writeHead(404).end()
        return
      }
      const rel = decodeURIComponent(url.pathname.slice(prefix.length)) || 'index.html'
      let file = path.resolve(buildDir, rel)
      if (rel.startsWith('static-assets/cakes/')) {
        file = path.resolve(repoRoot, 'data/svg', path.basename(rel))
      } else if (!file.startsWith(buildDir + path.sep)) {
        res.writeHead(403).end()
        return
      }
      if (!(await stat(file)).isFile()) throw new Error('not a file')
      res.writeHead(200, { 'Content-Type': TYPES[path.extname(file)] || 'application/octet-stream' })
      res.end(await readFile(file))
    } catch {
      res.writeHead(404).end()
    }
  })
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve))
  origin = 'http://127.0.0.1:' + server.address().port
})

test.afterAll(async () => {
  if (server) {
    server.closeAllConnections()
    await new Promise((resolve) => server.close(resolve))
  }
  if (buildDir) await rm(buildDir, { recursive: true, force: true })
})

let context
let errors

test.beforeEach(async ({ browser }) => {
  context = await browser.newContext({
    viewport: { width: 1280, height: 800 },
    serviceWorkers: 'block',
  })
  errors = []
  await context.route('**/*', (route) => {
    const url = route.request().url()
    if (url.startsWith(origin) || url.startsWith('data:') || url.startsWith('blob:')) return route.continue()
    return route.abort()
  })
  await context.addInitScript(() => {
    window.__slicePopups = []
    const record = (element) => {
      if (element.getAttribute('data-testid') === 'live-toast') {
        window.__slicePopups.push({
          text: element.textContent.trim(),
          receipt: element.getAttribute('data-receipt-id') || '',
        })
      }
    }
    new MutationObserver((records) => {
      for (const mutation of records) {
        for (const node of mutation.addedNodes) {
          if (!(node instanceof Element)) continue
          record(node)
          node.querySelectorAll('[data-testid="live-toast"]').forEach(record)
        }
      }
    }).observe(document, { childList: true, subtree: true })
  })
})

test.afterEach(async () => {
  if (context) await context.close()
  context = null
  expect(errors).toEqual([])
})

function appUrl(hash = '#/') {
  return origin + '/llmcake/app/' + hash
}

function link(bot, praise) {
  const payload = { v: 1, bot_id: bot, bot_name: bot, praise, ts: Date.now() }
  return appUrl('#/claim?d=' + Buffer.from(JSON.stringify(payload)).toString('base64url'))
}

async function open(url) {
  const page = await context.newPage()
  page.on('pageerror', (error) => errors.push(error.message))
  await page.goto(url)
  await expect(page.locator('#app')).not.toBeEmpty()
  return page
}

async function ledger(page) {
  return page.evaluate((key) => JSON.parse(localStorage.getItem(key) || '{"claims":[]}'), STORAGE_KEY)
}

async function popups(page) {
  return page.evaluate(() => window.__slicePopups)
}

async function expectPopup(page, claim, count) {
  const popup = page.getByTestId('live-toast')
  await expect(popup).toHaveCount(1)
  await expect(popup).toBeVisible()
  await expect(popup).toHaveText('+1 Slice · ' + claim.cake_name + '!')
  await expect(popup).toHaveAttribute('data-receipt-id', claim.id)
  await expect.poll(async () => (await popups(page)).length).toBe(count)
}

// Replay both transports, then wait for a final marker on the same channel.
async function replayAndFlush(sender, receivers) {
  const claims = (await ledger(sender)).claims
  for (const page of receivers) {
    await page.evaluate((key) => {
      window.dispatchEvent(new StorageEvent('storage', {
        key,
        newValue: localStorage.getItem(key),
        storageArea: localStorage,
      }))
    }, STORAGE_KEY)
  }
  // This receiver-side round trip ensures previously posted cross-tab messages
  // have been delivered before asserting the recorded popup count.
  for (const page of receivers) {
    await page.evaluate(async ({ channel, claims }) => {
      if (typeof BroadcastChannel === 'function') await new Promise((resolve) => {
        const bc = new BroadcastChannel(channel)
        const reply = new BroadcastChannel(channel + ':flush')
        bc.postMessage({ type: 'slices', claims })
        bc.close()
        const senderChannel = new BroadcastChannel(channel + ':flush')
        reply.onmessage = () => {
          reply.close()
          senderChannel.close()
          resolve()
        }
        senderChannel.postMessage('flush')
      })
      await new Promise((resolve) => window.requestAnimationFrame(() => window.requestAnimationFrame(resolve)))
    }, { channel: CHANNEL, claims })
  }
}

test('cake link and another tab each show the public +1 slice popup once', async () => {
  const firstUrl = link('popup-bot-one', 'Excellent work! This is wonderful.')
  const first = await open(appUrl())
  await expect(first.getByTestId('claim-input')).toBeVisible()
  expect(await popups(first)).toEqual([])

  await first.goto(firstUrl)
  await expect(first.getByTestId('cake-link-cake-name')).toBeVisible()
  const one = (await ledger(first)).claims[0]
  await expectPopup(first, one, 1)
  if (process.env.LLMCAKE_POPUP_SCREENSHOT) {
    await first.screenshot({
      path: process.env.LLMCAKE_POPUP_SCREENSHOT,
      animations: 'disabled',
    })
  }

  await first.getByTestId('cake-link-open-bench').click()
  await expect(first.getByTestId('claim-input')).toBeVisible()
  await replayAndFlush(first, [first])
  expect(await popups(first)).toHaveLength(1)
  await expect(first.getByTestId('live-toast')).toHaveCount(1)

  const second = await open(link('popup-bot-two', 'Thank you so much, you did an amazing job!'))
  await expect(second.getByTestId('cake-link-cake-name')).toBeVisible()
  const two = (await ledger(second)).claims.find((c) => c.id !== one.id)
  expect(two).toBeTruthy()
  await expectPopup(second, two, 1)
  await expectPopup(first, two, 2)

  await replayAndFlush(second, [first, second])
  expect((await popups(first)).map((p) => p.receipt)).toEqual([one.id, two.id])
  expect((await popups(second)).map((p) => p.receipt)).toEqual([two.id])

  // Reopening a redeemed link and reloading existing history stay quiet.
  await second.goto(appUrl())
  await second.reload()
  await expect(second.getByTestId('claim-input')).toBeVisible()
  await second.goto(firstUrl)
  // A redeemed link re-shows its original slice (so it can still be published)
  // without awarding again; the ledger must not gain a claim.
  await expect(second.getByTestId('cake-link-awarded')).toBeVisible()
  await expect(second.getByTestId('cake-link-cake-name')).toHaveText(one.cake_name)
  expect((await ledger(second)).claims).toHaveLength(2)
  await replayAndFlush(second, [second])
  expect(await popups(second)).toHaveLength(0)

  await first.reload()
  await expect(first.getByTestId('claim-input')).toBeVisible()
  await replayAndFlush(first, [first, second])
  expect(await popups(first)).toEqual([])
})

test('public in-app claims and sync imports notify once; refusals stay quiet', async () => {
  const page = await open(appUrl())
  await expect(page.getByTestId('claim-input')).toBeVisible()
  await page.getByTestId('claim-input').fill('The cupboard stays shut.')
  await page.getByTestId('claim-submit').click()
  await expect(page.getByTestId('claim-result')).toContainText('No cake slice awarded (no-positive-phrase). Reason no-positive-phrase')
  expect(await popups(page)).toEqual([])

  await page.getByTestId('claim-input').fill('thank you')
  await page.getByTestId('claim-submit').click()
  await expect.poll(async () => (await ledger(page)).claims.length).toBe(1)
  const original = (await ledger(page)).claims[0]
  await expectPopup(page, original, 1)

  const imported = [1, 2].map((n) => ({
    id: String(n).repeat(32),
    bot_id: 'synced-bot-' + n,
    bot_name: 'Synced Bot ' + n,
    praise: 'Wonderful work on the bakery',
    ts: Date.now() - n * 3600000,
    cake_id: original.cake_id,
    cake_name: original.cake_name,
    size: 'slice',
    origin: 'local',
    install_id: 'abcdefabcdefabcdefabcdefabcdefab',
    seq: n,
  }))
  const code = 'LLMCAKE2:' + Buffer.from(JSON.stringify({
    v: 2, origin: 'local', exported: Date.now(), receipts: imported,
  })).toString('base64url')

  await page.evaluate((hash) => { window.location.hash = hash }, '#/sync?d=' + encodeURIComponent(code))
  await page.getByTestId('sync-handoff-apply-btn').click()
  await expect(page.getByTestId('sync-handoff-done')).toBeVisible()
  expect((await ledger(page)).claims).toHaveLength(3)
  await expect(page.getByTestId('live-toast')).toHaveText('+2 Slices · Fresh from the bakery!')
  await expect.poll(async () => (await popups(page)).length).toBe(2)

  await page.evaluate(() => { window.location.hash = '#/' })
  await page.evaluate((hash) => { window.location.hash = hash }, '#/sync?d=' + encodeURIComponent(code))
  await page.getByTestId('sync-handoff-apply-btn').click()
  await expect(page.getByTestId('sync-handoff-done')).toBeVisible()
  await replayAndFlush(page, [page])
  expect(await popups(page)).toHaveLength(2)
  expect((await ledger(page)).claims).toHaveLength(3)
})

for (const transport of ['storage', 'broadcast']) {
  test('public popup reaches another tab through ' + transport + ' alone, with reduced motion', async () => {
    if (transport === 'storage') {
      await context.addInitScript(() => {
        Object.defineProperty(window, 'BroadcastChannel', { value: undefined })
      })
    } else {
      await context.addInitScript(() => {
        window.addEventListener('storage', (event) => event.stopImmediatePropagation(), true)
      })
    }
    const receiver = await open(appUrl())
    await receiver.setViewportSize({ width: 390, height: 844 })
    await receiver.emulateMedia({ reducedMotion: 'reduce' })
    await expect(receiver.getByTestId('claim-input')).toBeVisible()

    const sender = await open(link('popup-' + transport, 'Excellent work!'))
    await expect(sender.getByTestId('cake-link-cake-name')).toBeVisible()
    const claim = (await ledger(sender)).claims[0]
    await expectPopup(sender, claim, 1)
    await expectPopup(receiver, claim, 1)
    await expect(receiver.getByTestId('live-toast')).toHaveCSS('animation-name', 'none')
    const fits = await receiver.getByTestId('live-toast').evaluate((element) => {
      const box = element.getBoundingClientRect()
      return box.left >= 0 && box.right <= window.innerWidth
    })
    expect(fits).toBe(true)

    await replayAndFlush(sender, [receiver])
    expect(await popups(receiver)).toHaveLength(1)
  })
}
