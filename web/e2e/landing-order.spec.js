/* global window */
import { test, expect } from '@playwright/test'
import { startPage } from './home-server.js'

// Landing page section order: Rewards & progression sits right after the
// Agent Wardrobe & Shop, and the nav links follow the page order.

let ctx = null

test.beforeEach(async () => {
  ctx = await startPage()
})

test.afterEach(async () => {
  if (ctx) await ctx.stop()
  ctx = null
})

const SECTIONS = ['top', 'how', 'shop', 'rewards', 'leaderboard']

for (const [name, viewport] of [['desktop', { width: 1440, height: 900 }], ['mobile', { width: 375, height: 812 }]]) {
  test('landing sections and nav follow the wardrobe → rewards order on ' + name, async ({ page }) => {
    await page.setViewportSize(viewport)
    await page.goto(ctx.origin + '/')
    await expect(page.locator('#rewards')).toBeAttached()

    const ids = await page.locator('main#main > section[id]').evaluateAll((els) => els.map((el) => el.id))
    expect(ids).toEqual(SECTIONS)
    const top = async (id) => page.locator('#' + id).evaluate((el) => el.getBoundingClientRect().top + window.scrollY)
    expect(await top('shop')).toBeLessThan(await top('rewards'))
    expect(await top('rewards')).toBeLessThan(await top('leaderboard'))

    await expect(page.getByText('Slice cabinet')).toHaveCount(0)
    await expect(page.getByText('+1 SLICE · VERIFIED CLAIM')).toHaveCount(0)

    if (name === 'mobile') await page.getByRole('button', { name: 'Open menu' }).click()
    const nav = page.getByRole('navigation', { name: name === 'mobile' ? 'Mobile' : 'Primary' })
    const hrefs = await nav.locator('a[href^="#"]').evaluateAll((els) => els.map((el) => el.getAttribute('href')))
    const order = ['#how', '#shop', '#rewards', '#leaderboard']
    expect(hrefs.filter((href) => order.includes(href))).toEqual(order)

    await nav.getByRole('link', { name: 'Rewards' }).click()
    await expect(page).toHaveURL(/#rewards$/)
    await expect(page.locator('#rewards')).toBeInViewport()
  })
}
