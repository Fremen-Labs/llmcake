/* global document, window, getComputedStyle */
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
    const order = ['#how', '#rewards', '#leaderboard']
    expect(hrefs.filter((href) => order.includes(href))).toEqual(order)

    await expect(nav.getByRole('link', { name: 'Wardrobe', exact: true })).toHaveAttribute('href', '/app/#/?tab=wardrobe')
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
  ['desktop', { width: 1440, height: 900 }, 206],
  ['1024px', { width: 1024, height: 638 }, 206],
  ['820px', { width: 820, height: 530 }, 206],
  ['mobile', { width: 390, height: 844 }, 103],
]) {
  test('landing hero keeps the original banner and card size on ' + name, async ({ page }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await page.setViewportSize(viewport)
    await page.goto(ctx.origin + '/')
    const banner = page.locator('.arcade-banner img')
    const rabbit = page.locator('.arcade-hero-rabbit')
    await expect(banner).toBeVisible()
    await expect(rabbit).toBeVisible()
    await page.waitForFunction(() =>  [...document.querySelectorAll('.arcade-banner img'), ...document.querySelector('[data-testid="home-shared-live"]')?.shadowRoot?.querySelectorAll('.arcade-hero-rabbit') || []]
      .every((img) => img.complete && img.naturalWidth > 0))

    const bannerBox = await banner.boundingBox()
    expect(Math.abs(bannerBox.width - viewport.width)).toBeLessThanOrEqual(2)
    expect(Math.abs(bannerBox.width / bannerBox.height - 1248 / 832)).toBeLessThan(0.03)

    const rabbitBox = await rabbit.boundingBox()
    expect(rabbitBox.width).toBeGreaterThan(0)
    expect(Math.abs(rabbitBox.height / rabbitBox.width - 302 / 206)).toBeLessThanOrEqual(0.03)
    const castBox = await page.locator('.arcade-stage-cast').boundingBox()
    expect(Math.abs(castBox.height - (rabbitWidth === 103 ? 168 : 320))).toBeLessThanOrEqual(3)
    await expect(rabbit).toHaveCSS('image-rendering', 'pixelated')
    if (name !== 'mobile') {
      const bannerBottom = bannerBox.y + bannerBox.height
      const headline = await page.locator('#top h1').boundingBox()
      const stage = await page.locator('.arcade-stage').boundingBox()
      expect(headline.y).toBeGreaterThanOrEqual(bannerBottom)
      expect(headline.x).toBeLessThan(stage.x)
    }
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth)
    expect(overflow).toBeLessThanOrEqual(0)
  })
}

for (const [name, viewport, reducedMotion] of [
  ['desktop', { width: 1440, height: 900 }, 'no-preference'],
  ['mobile', { width: 390, height: 844 }, 'no-preference'],
  ['reduced motion', { width: 1440, height: 900 }, 'reduce'],
]) {
  test('landing hero rabbit and decorations stay still on ' + name, async ({ page }) => {
    await page.emulateMedia({ reducedMotion })
    await page.setViewportSize(viewport)
    await page.goto(ctx.origin + '/')
    const stage = page.locator('.arcade-stage')
    await expect(stage.locator('.arcade-hero-rabbit')).toBeVisible()
    await expect(stage.locator('.arcade-unlock')).toHaveCount(3)
    await page.evaluate(() => document.fonts.ready.then(() => true))

    const sample = () => stage.evaluate((el) => {
      const shadow = el.querySelector('[data-testid="home-shared-live"]')?.shadowRoot
      const nodes = [el, ...el.querySelectorAll('*'), ...(shadow ? shadow.querySelectorAll('*') : [])]
      return {
        positions: [shadow.querySelector('.arcade-hero-rabbit'), ...el.querySelectorAll('.arcade-unlock')].map((node) => {
          const r = node.getBoundingClientRect()
          return { x: r.x + window.scrollX, y: r.y + window.scrollY }
        }),
        staticTransforms: [...shadow.querySelectorAll('*')].map((node) => getComputedStyle(node).transform),
        animations: nodes.flatMap((node) => ['', '::before', '::after'].map((pseudo) => {
          const c = getComputedStyle(node, pseudo || null)
          // Kitchen objects use fixed transforms for placement; compare those over time below.
          const staticPosition = shadow.contains(node)
          return { name: c.animationName, transform: pseudo || staticPosition ? 'none' : c.transform }
        })).filter((item) => item.name !== 'none' || item.transform !== 'none'),
      }
    })

    const initial = await sample()
    expect(initial.animations).toEqual([])
    for (let i = 0; i < 5; i++) {
      await page.waitForTimeout(250)
      const current = await sample()
      expect(current.positions).toEqual(initial.positions)
      expect(current.animations).toEqual([])
      expect(current.staticTransforms).toEqual(initial.staticTransforms)
    }
  })
}
