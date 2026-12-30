/* global document, window */
import { test, expect } from '@playwright/test'
import { startPage } from './home-server.js'

// Upstream landing shop keeps category tabs, the item grid, and the combos strip.
// This branch adds the LLM Avatar control mode on that same layout.

let ctx = null

test.beforeEach(async () => {
  ctx = await startPage()
})

test.afterEach(async () => {
  if (ctx) await ctx.stop()
  ctx = null
})

for (const [name, viewport] of [['desktop', { width: 1440, height: 900 }], ['mobile', { width: 375, height: 812 }]]) {
  test('landing shop keeps upstream category tabs and item cards on ' + name, async ({ page }) => {
    await page.setViewportSize(viewport)
    await page.goto(ctx.origin + '/')
    await expect(page.getByRole('heading', { name: 'Your LLM Avatar' })).toBeVisible()
    await expect(page.getByTestId('landing-control-mode')).toBeVisible()
    await expect(page.locator('#shop button', { hasText: 'Hats' }).first()).toBeVisible()
    await expect(page.locator('#shop [data-testid^="shop-card-"]').first()).toBeVisible()
    await expect(page.getByTestId('front-sets-strip-toggle')).toBeVisible()
    await expect(page.getByTestId('shop-items-toggle')).toHaveCount(0)
    await expect(page.getByTestId('stage-fullscreen')).toHaveCount(0)
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
    expect(overflow).toBeLessThanOrEqual(0)
  })
}
