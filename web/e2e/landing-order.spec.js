/* global document, window */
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

test('how it works art is about half width on phones and unchanged on desktop', async ({ page }) => {
  const sizes = async () => page.locator('#how .arcade-step').evaluateAll((cards) => cards.map((card) => {
    const img = card.querySelector('.arcade-step-art img').getBoundingClientRect()
    return { card: card.getBoundingClientRect().width, w: img.width, h: img.height, nw: card.querySelector('.arcade-step-art img').naturalWidth, nh: card.querySelector('.arcade-step-art img').naturalHeight }
  }))
  await page.setViewportSize({ width: 375, height: 812 })
  await page.goto(ctx.origin + '/')
  await expect(page.locator('#how .arcade-step-art img').first()).toBeVisible()
  await page.waitForFunction(() => [...document.querySelectorAll('#how .arcade-step-art img')].every((img) => img.complete && img.naturalWidth > 0))
  for (const s of await sizes()) {
    expect(s.w).toBeGreaterThan(100)
    expect(s.w).toBeLessThan(s.card * 0.6)
    // Aspect ratio is kept.
    expect(Math.abs(s.w / s.h - s.nw / s.nh)).toBeLessThan(0.03)
  }
  const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
  expect(overflow).toBeLessThanOrEqual(0)

  await page.setViewportSize({ width: 1440, height: 900 })
  for (const s of await sizes()) expect(s.w).toBeGreaterThan(300)
})


for (const [name, viewport, rabbitWidth] of [
  ['desktop', { width: 1440, height: 900 }, 412],
  ['tablet', { width: 1000, height: 700 }, 1000 * 0.38],
  ['mobile', { width: 390, height: 844 }, 206],
]) {
  test('landing hero scales to the viewport and doubles the pixel rabbit on ' + name, async ({ page }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await page.setViewportSize(viewport)
    await page.goto(ctx.origin + '/')
    const banner = page.locator('.arcade-banner img')
    const rabbit = page.locator('.arcade-hero-rabbit')
    const stage = page.locator('.arcade-stage')
    await expect(banner).toBeVisible()
    await expect(rabbit).toBeVisible()
    await page.waitForFunction(() => [...document.querySelectorAll('.arcade-banner img, .arcade-hero-rabbit')]
      .every((img) => img.complete && img.naturalWidth > 0))

    await page.evaluate(() => document.fonts.ready.then(() => true))
    await expect.poll(async () => {
      const box = await rabbit.boundingBox()
      return box ? Math.abs(box.width - rabbitWidth) : Infinity
    }).toBeLessThanOrEqual(2)
    const heroBox = await page.locator('#top').boundingBox()
    expect(heroBox.height).toBeGreaterThanOrEqual(viewport.height * 0.66 - 1)
    const stageBox = await stage.boundingBox()
    expect(stageBox.height).toBeGreaterThanOrEqual(viewport.height * 0.66 - 1)

    const bannerBox = await banner.boundingBox()
    if (name === 'mobile') {
      expect(bannerBox.width).toBeGreaterThanOrEqual(viewport.width * 0.95)
    } else {
      expect(Math.abs(bannerBox.height - viewport.height * 0.66)).toBeLessThanOrEqual(2)
    }
    expect(Math.abs(bannerBox.width / bannerBox.height - 1248 / 832)).toBeLessThan(0.03)

    const rabbitBox = await rabbit.boundingBox()
    expect(Math.abs(rabbitBox.width - rabbitWidth)).toBeLessThanOrEqual(2)
    expect(Math.abs(rabbitBox.height - rabbitWidth * 302 / 206)).toBeLessThanOrEqual(3)
    await expect(rabbit).toHaveCSS('image-rendering', 'pixelated')

    const floor = await page.locator('.arcade-stage-floor').boundingBox()
    const caption = await page.locator('.arcade-stage-caption').boundingBox()
    expect(Math.abs((rabbitBox.x + rabbitBox.width / 2) - (floor.x + floor.width / 2))).toBeLessThan(4)
    expect(floor.y).toBeGreaterThan(rabbitBox.y + rabbitBox.height * 0.85)
    expect(floor.y).toBeLessThanOrEqual(rabbitBox.y + rabbitBox.height + 20)
    expect(caption.y).toBeGreaterThanOrEqual(floor.y)
    for (const locator of [rabbit, stage.locator('.arcade-stage-badge'), page.locator('.arcade-stage-caption')]) {
      const box = await locator.boundingBox()
      expect(box.x).toBeGreaterThanOrEqual(stageBox.x - 1)
      expect(box.y).toBeGreaterThanOrEqual(stageBox.y - 1)
      expect(box.x + box.width).toBeLessThanOrEqual(stageBox.x + stageBox.width + 1)
      expect(box.y + box.height).toBeLessThanOrEqual(stageBox.y + stageBox.height + 1)
    }
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
    expect(overflow).toBeLessThanOrEqual(0)
  })
}
