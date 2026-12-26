import { test, expect } from '@playwright/test'
import { URL } from 'node:url'
import { startPage } from './home-server.js'

let ctx = null

test.beforeEach(async () => {
  ctx = await startPage()
})

test.afterEach(async () => {
  if (ctx) await ctx.stop()
  ctx = null
})

function collectErrors(page) {
  const errors = []
  page.on('pageerror', (err) => {
    errors.push(`pageerror: ${err.message}`)
  })
  page.on('console', (msg) => {
    if (msg.type() === 'error') errors.push(`console.error: ${msg.text()}`)
  })
  return errors
}

async function expectVisibleMascot(page, selector) {
  const svg = page.locator(selector).first()
  await expect(svg).toBeVisible()
  const box = await svg.boundingBox()
  expect(box, 'mascot SVG should have a layout box').not.toBeNull()
  expect(box.width).toBeGreaterThan(0)
  expect(box.height).toBeGreaterThan(0)
}

test('/app/ renders the cake mascot with no runtime errors and hover try-on works', async ({ page }) => {
  const errors = collectErrors(page)
  const gear = page.waitForResponse((res) => new URL(res.url()).pathname === '/v1/gear' && res.ok())
  await page.goto(`${ctx.origin}/app/`)
  await gear

  await expect(page.locator('.hero-stage svg.mascot-svg')).toHaveCount(1)
  await expectVisibleMascot(page, '.hero-stage svg.mascot-svg')

  const card = page.locator('.shop-card').filter({
    has: page.getByRole('heading', { name: 'Strawberry Bomber Jacket', exact: true }),
  })
  await expect(card).toHaveCount(1)
  await card.scrollIntoViewIfNeeded()
  await card.hover()

  const pill = page.locator('.hero-stage .tryon-pill')
  await expect(pill).toBeVisible()
  await expect(pill).toContainText('Try-On:')
  await expect(pill).toContainText('Strawberry Bomber Jacket')

  // The shop sits below the hero, so a floating dock keeps the try-on in view.
  const dock = page.getByTestId('tryon-dock')
  await expect(dock).toBeVisible()
  await expect(dock).toBeInViewport()
  await expect(dock.locator('.tryon-pill')).toHaveText('Try-On: Strawberry Bomber Jacket')
  await expect(dock.locator('svg.mascot-svg')).toBeVisible()

  // Leaving the card clears the live preview.
  await page.mouse.move(0, 0)
  await expect(pill).toHaveCount(0)

  // Poking the mascot shows a mood bubble without errors.
  await page.locator('.hero-stage .mascot-wrap').click()
  await expect(page.locator('.hero-stage .mascot-bubble')).toBeVisible()

  // Save Mascot Card button and Cake-Dex render cleanly without errors.
  await expect(page.getByTestId('save-mascot-btn')).toBeVisible()
  const dex = page.getByTestId('cake-dex')
  await dex.scrollIntoViewIfNeeded()
  await expect(dex).toBeVisible()
  await expect(dex.locator('.dex-card').first()).toBeVisible()

  expect(errors).toEqual([])
})

test('/ renders the landing cake mascot with no runtime errors', async ({ page }) => {
  const errors = collectErrors(page)
  await page.goto(`${ctx.origin}/`)
  await expectVisibleMascot(page, 'svg[aria-label^="Living three-tier birthday cake mascot"]')
  await page.locator('[aria-label="Poke the cake mascot"]').first().click()
  await page.waitForLoadState('networkidle')
  expect(errors).toEqual([])
})
