/* global window */
import { test, expect } from '@playwright/test'
import { startPage } from './home-server.js'

// Landing page follows upstream main: rewards before the wardrobe.

let ctx = null

test.beforeEach(async () => {
  ctx = await startPage()
})

test.afterEach(async () => {
  if (ctx) await ctx.stop()
  ctx = null
})

const SECTIONS = ['top', 'how', 'rewards', 'shop', 'leaderboard']

for (const [name, viewport] of [['desktop', { width: 1440, height: 900 }], ['mobile', { width: 375, height: 812 }]]) {
  test('landing sections and nav follow the upstream rewards → wardrobe order on ' + name, async ({ page }) => {
    await page.setViewportSize(viewport)
    await page.goto(ctx.origin + '/')
    await expect(page.locator('#rewards')).toBeAttached()

    const ids = await page.locator('main#main > section[id]').evaluateAll((els) => els.map((el) => el.id))
    expect(ids).toEqual(SECTIONS)
    const top = async (id) => page.locator('#' + id).evaluate((el) => el.getBoundingClientRect().top + window.scrollY)
    expect(await top('rewards')).toBeLessThan(await top('shop'))
    expect(await top('shop')).toBeLessThan(await top('leaderboard'))

    await expect(page.getByText('Slice cabinet')).toHaveCount(1)

    if (name === 'mobile') await page.getByRole('button', { name: 'Open menu' }).click()
    const nav = page.getByRole('navigation', { name: name === 'mobile' ? 'Mobile' : 'Primary' })
    const hrefs = await nav.locator('a[href^="#"]').evaluateAll((els) => els.map((el) => el.getAttribute('href')))
    const order = ['#how', '#rewards', '#leaderboard', '#shop']
    expect(hrefs.filter((href) => order.includes(href))).toEqual(order)
  })
}
