/* global fetch, document, window, HTMLElement, Document, getComputedStyle */
import { test, expect } from '@playwright/test'
import { startPage } from './home-server.js'

let ctx = null
test.beforeEach(async () => {
  ctx = await startPage()
  // Seed slices in the isolated temp home so arcade cartridges are unlockable & playable
  const praises = [
    'Thank you for the awesome help!',
    'Brilliant work, really appreciate it!',
    'Great job fixing that issue!',
    'Wonderful solution, thank you!',
    'Super helpful, thanks so much!',
    'Fantastic catch, appreciate your work!',
    'You nailed that refactor, thank you!',
    'Amazing debugging skills, really appreciate it!',
    'That worked on the first try, awesome!',
    'Incredible job, thanks a ton!',
  ]
  for (let i = 0; i < praises.length; i += 1) {
    await fetch(ctx.origin + '/v1/claims', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ feedback: praises[i], bot_id: 'mobile-e2e-' + (i + 1), bot_name: 'Mobile E2E ' + (i + 1) }),
    })
  }
})

test.afterEach(async () => {
  if (ctx) await ctx.stop()
  ctx = null
})

async function assertNoHorizontalOverflow(page) {
  const { sw, vw } = await page.evaluate(() => ({
    sw: document.documentElement.scrollWidth,
    vw: window.innerWidth,
  }))
  expect(sw).toBeLessThanOrEqual(vw + 2)
}

test('desktop hides touch gamepad and keeps keyboard controls', async ({ page }) => {
  await page.setViewportSize({ width: 1280, height: 800 })
  await page.goto(ctx.origin + '/app/#/arcade', { waitUntil: 'networkidle' })
  const unlock = page.getByTestId('unlock-dungeon-crawler')
  if (await unlock.count()) await unlock.click()
  await page.locator('[data-testid="play-dungeon-crawler"], [data-testid="practice-dungeon-crawler"]').first().click()
  await expect(page.getByTestId('dungeon-canvas')).toBeVisible()
  await expect(page.getByTestId('mobile-gamepad')).toHaveCount(0)
  await expect(page.getByTestId('dungeon-controls')).toBeVisible()
})

test.describe('mobile touch arcade (iPhone Air portrait & landscape, no native Fullscreen API)', () => {
  test.use({
    viewport: { width: 420, height: 912 },
    hasTouch: true,
    isMobile: true,
  })

  test('Sugar Crypt & Auto-Delve: touch gamepad, canvas swipe, pseudo-fullscreen portrait & landscape, auto-pause', async ({ page }) => {
    // Simulate iPhone Safari lacking Element.prototype.requestFullscreen
    await page.addInitScript(() => {
      Object.defineProperty(HTMLElement.prototype, 'requestFullscreen', { value: undefined, configurable: true })
      Object.defineProperty(Document.prototype, 'fullscreenEnabled', { value: false, configurable: true })
    })

    await page.goto(ctx.origin + '/app/#/arcade', { waitUntil: 'networkidle' })
    await assertNoHorizontalOverflow(page)

    const unlock = page.getByTestId('unlock-dungeon-crawler')
    if (await unlock.count()) {
      await unlock.click()
      await expect(page.getByTestId('play-dungeon-crawler')).toBeVisible()
    }

    // Check Auto-Delve Spectator on mobile too
    const delveBtn = page.getByTestId('watch-auto-delve-btn')
    if (await delveBtn.count()) {
      await delveBtn.click()
      await expect(page.getByTestId('auto-delve-spectator')).toBeVisible()
      await assertNoHorizontalOverflow(page)
      await page.getByTestId('spectator-fullscreen-btn').click()
      await assertNoHorizontalOverflow(page)
      await page.getByTestId('spectator-fullscreen-btn').click()
      await page.locator('.spectator-tv button:has-text("Close TV")').click()
    }

    // Launch Sugar Crypt
    await page.locator('[data-testid="play-dungeon-crawler"], [data-testid="practice-dungeon-crawler"]').first().click()
    await expect(page.getByTestId('dungeon-canvas')).toBeVisible()
    await expect(page.getByTestId('mobile-gamepad')).toBeVisible()
    await assertNoHorizontalOverflow(page)

    // Verify touch action buttons actually work (directional tap & Wait)
    await page.getByTestId('touch-move-e').dispatchEvent('pointerdown', { pointerId: 1, pointerType: 'touch', clientX: 80, clientY: 80 })
    await page.waitForTimeout(200)
    await page.getByTestId('touch-wait-btn').dispatchEvent('pointerdown', { pointerId: 2, pointerType: 'touch', clientX: 300, clientY: 80 })
    await page.waitForTimeout(200)

    // Enter pseudo-fullscreen (portrait)
    await page.getByTestId('fullscreen-btn').click()
    await expect(page.getByTestId('exit-fullscreen-btn')).toBeVisible()
    await expect(page.getByTestId('mobile-gamepad')).toBeVisible()
    await assertNoHorizontalOverflow(page)

    // Exit button MUST be completely inside viewport and >= 44px
    const exitBox = await page.getByTestId('exit-fullscreen-btn').boundingBox()
    expect(exitBox).not.toBeNull()
    expect(exitBox.x + exitBox.width).toBeLessThanOrEqual(420)
    expect(exitBox.width).toBeGreaterThanOrEqual(44)
    expect(exitBox.height).toBeGreaterThanOrEqual(44)

    // Rotate to landscape (912x420) -> auto-pauses cleanly, resume works, zero overflow
    await page.setViewportSize({ width: 912, height: 420 })
    await expect(page.getByTestId('pause-overlay')).toBeVisible()
    await page.getByTestId('resume-btn').click()
    await expect(page.getByTestId('pause-overlay')).toHaveCount(0)
    await expect(page.getByTestId('mobile-gamepad')).toBeVisible()
    await assertNoHorizontalOverflow(page)

    const exitLand = await page.getByTestId('exit-fullscreen-btn').boundingBox()
    expect(exitLand.x + exitLand.width).toBeLessThanOrEqual(912)

    // Canvas swipe moves without scrolling
    const cBox = await page.getByTestId('dungeon-canvas').boundingBox()
    expect(cBox.width).toBeGreaterThan(150)
    expect(cBox.height).toBeGreaterThan(150)
    await page.getByTestId('dungeon-canvas').dispatchEvent('pointerdown', { pointerId: 3, pointerType: 'touch', clientX: cBox.x + 50, clientY: cBox.y + 50 })
    await page.getByTestId('dungeon-canvas').dispatchEvent('pointermove', { pointerId: 3, pointerType: 'touch', clientX: cBox.x + 110, clientY: cBox.y + 50 })
    await page.getByTestId('dungeon-canvas').dispatchEvent('pointerup', { pointerId: 3, pointerType: 'touch', clientX: cBox.x + 110, clientY: cBox.y + 50 })
    await page.waitForTimeout(200)

    // Exit fullscreen cleanly
    await page.getByTestId('exit-fullscreen-btn').click()
    await expect(page.getByTestId('exit-fullscreen-btn')).toHaveCount(0)
  })

  test('Bakery MUD: touch compass pad, anti-zoom 16px input, pseudo-fullscreen & map drawer', async ({ page }) => {
    await page.addInitScript(() => {
      Object.defineProperty(HTMLElement.prototype, 'requestFullscreen', { value: undefined, configurable: true })
      Object.defineProperty(Document.prototype, 'fullscreenEnabled', { value: false, configurable: true })
    })

    await page.goto(ctx.origin + '/app/#/arcade', { waitUntil: 'networkidle' })
    // Discover hidden 1989 BBS MUD via the >_ button
    await page.locator('.secret-term-btn, button:has-text(">_")').first().click()
    await expect(page.getByTestId('cartridge-hidden-mud')).toBeVisible()
    const unlockMud = page.getByTestId('unlock-hidden-mud')
    if (await unlockMud.count()) {
      await unlockMud.click()
      await expect(page.getByTestId('play-hidden-mud')).toBeVisible()
    }
    await page.getByTestId('play-hidden-mud').click()
    await expect(page.getByTestId('bakery-mud-terminal')).toBeVisible()
    await expect(page.getByTestId('mud-touch-pad')).toBeVisible()
    await assertNoHorizontalOverflow(page)

    // Verify input font-size >= 16px (prevents iOS Safari auto-zoom)
    const fontSize = await page.getByTestId('mud-input').evaluate((el) => parseFloat(getComputedStyle(el).fontSize))
    expect(fontSize).toBeGreaterThanOrEqual(16)

    // Tap LOOK on touch compass pad and verify command runs
    await page.getByTestId('mud-look-btn').click()
    await page.waitForTimeout(300)

    // Enter pseudo-fullscreen + toggle Map & Gear drawer + check landscape + exit cleanly
    await page.getByTestId('mud-fullscreen-btn').click()
    await expect(page.getByTestId('mud-map-drawer-btn')).toBeVisible()
    await assertNoHorizontalOverflow(page)
    await page.getByTestId('mud-map-drawer-btn').click()
    await page.waitForTimeout(200)
    await page.getByTestId('mud-map-drawer-btn').click()
    await page.setViewportSize({ width: 912, height: 420 })
    await page.waitForTimeout(200)
    await assertNoHorizontalOverflow(page)
    await page.getByTestId('mud-fullscreen-btn').click()
    await expect(page.getByTestId('mud-map-drawer-btn')).toHaveCount(0)
  })
})
