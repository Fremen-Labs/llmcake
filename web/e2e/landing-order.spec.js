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
  test('landing sections and nav follow the bakery → rewards order on ' + name, async ({ page }) => {
    await page.setViewportSize(viewport)
    await page.goto(ctx.origin + '/')
    await expect(page.locator('#rewards')).toBeAttached()
    await expect(page.getByTestId('cookie-notice')).toHaveCount(0)

    const ids = await page.locator('main#main > section[id]').evaluateAll((els) => els.map((el) => el.id))
    expect(ids).toEqual(SECTIONS)
    const top = async (id) => page.locator('#' + id).evaluate((el) => el.getBoundingClientRect().top + window.scrollY)
    expect(await top('shop')).toBeLessThan(await top('rewards'))
    expect(await top('rewards')).toBeLessThan(await top('leaderboard'))

    await expect(page.getByText('Slice cabinet')).toHaveCount(0)
    await expect(page.getByText('+1 SLICE · VERIFIED CLAIM')).toHaveCount(0)

    await page.getByRole('button', { name: 'Open menu' }).click()
    const nav = page.getByRole('navigation', { name: 'Menu' })
    const sections = ['avatar', 'wardrobe', 'bakery', 'stats', 'leaderboard', 'setup', 'arcade']
    const hrefs = await nav.locator('a').evaluateAll((els) => els.map((el) => el.getAttribute('href')))
    expect(hrefs).toEqual(['/', ...sections.map((tab) => '/app/#/?tab=' + tab)])

    await expect(nav.getByRole('link', { name: 'Bakery', exact: true })).toHaveAttribute('href', '/app/#/?tab=bakery')
    await nav.getByRole('link', { name: 'Wardrobe', exact: true }).click()
    await expect(page).toHaveURL(ctx.origin + '/app/#/?tab=wardrobe')
    await expect(page.getByTestId('wardrobe-preview')).toBeVisible()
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
  test('landing hero keeps the original banner and rabbit size on ' + name, async ({ page }) => {
    await page.emulateMedia({ reducedMotion: 'reduce' })
    await page.setViewportSize(viewport)
    await page.goto(ctx.origin + '/')
    const banner = page.locator('.arcade-banner img')
    const rabbit = page.locator('.arcade-hero-rabbit')
    await expect(banner).toBeVisible()
    await expect(rabbit).toBeVisible()
    await page.waitForFunction(() => [...document.querySelectorAll('.arcade-banner img, .arcade-hero-rabbit')]
      .every((img) => img.complete && img.naturalWidth > 0))

    const bannerBox = await banner.boundingBox()
    expect(Math.abs(bannerBox.width - viewport.width)).toBeLessThanOrEqual(2)
    expect(Math.abs(bannerBox.width / bannerBox.height - 1248 / 832)).toBeLessThan(0.03)

    const rabbitBox = await rabbit.boundingBox()
    expect(Math.abs(rabbitBox.width - rabbitWidth)).toBeLessThanOrEqual(2)
    expect(Math.abs(rabbitBox.height - rabbitWidth * 302 / 206)).toBeLessThanOrEqual(3)
    await expect(rabbit).toHaveCSS('image-rendering', 'pixelated')
    const headline = await page.locator('#top h1').boundingBox()
    const stage = await page.locator('.arcade-stage').boundingBox()
    // The introduction comes first so visitors see what llmcake is without scrolling past the banner.
    expect(bannerBox.y).toBeGreaterThanOrEqual(headline.y + headline.height)
    expect(bannerBox.y).toBeGreaterThanOrEqual(stage.y + stage.height)
    if (name !== 'mobile') expect(headline.x).toBeLessThan(stage.x)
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
      const nodes = [el, ...el.querySelectorAll('*')]
      return {
        positions: [el.querySelector('.arcade-hero-rabbit'), ...el.querySelectorAll('.arcade-unlock')].map((node) => {
          const r = node.getBoundingClientRect()
          return { x: r.x + window.scrollX, y: r.y + window.scrollY }
        }),
        animations: nodes.flatMap((node) => ['', '::before', '::after'].map((pseudo) => {
          const c = getComputedStyle(node, pseudo || null)
          return { name: c.animationName, transform: pseudo ? 'none' : c.transform }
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
    }
  })
}

test('landing hero links to setup and the cake mascot cycles quips with the keyboard', async ({ page }) => {
  await page.setViewportSize({ width: 1440, height: 900 })
  await page.emulateMedia({ reducedMotion: 'reduce' })
  await page.goto(ctx.origin + '/')
  const hero = page.locator('#top')
  await expect(hero.getByRole('heading', { level: 1 })).toHaveText('Reward your AI bots with cake.')
  await expect(hero.getByRole('link', { name: 'Get Started' })).toHaveAttribute('href', '/app/#/setup')

  const cake = hero.getByRole('button', { name: 'Poke the cake mascot for a quip' })
  await expect(cake).toContainText('+1 SLICE')
  await expect(cake.locator('img')).toHaveAttribute('src', '/voxel-cake-still.png')
  await expect(cake.locator('.hero-cake-badge')).toHaveCSS('animation-name', 'none')
  const quips = [
    'Shipped clean, earned cream.',
    'Sarcasm detected. Oven stays closed.',
    'Still zero free cake (ADR-0003).',
    '0 loops detected. Candle stays gold.',
    'Hover any wardrobe item to try it on!',
  ]
  for (let i = 0; i <= quips.length; i++) {
    if (i === 0) await cake.click()
    else await cake.press(i % 2 ? 'Enter' : 'Space')
    await expect(hero.getByRole('status')).toHaveText(quips[i % quips.length])
  }
  await expect(page.locator('#how .arcade-step-chips')).toHaveCount(3)
  await hero.getByRole('link', { name: 'See How It Works' }).click()
  await expect(page).toHaveURL(ctx.origin + '/#how')
  await expect(page.locator('#how')).toBeInViewport()

  await page.emulateMedia({ reducedMotion: 'no-preference' })
  await expect(cake.locator('img')).toHaveAttribute('src', '/voxel-cake-bounce.gif')
})
