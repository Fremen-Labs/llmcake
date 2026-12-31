/* global document, getComputedStyle */
import { test, expect } from '@playwright/test'
import { startStaticSite, mockBakery } from './ui-static-server.js'

let srv
test.beforeAll(async () => {
  test.setTimeout(120000)
  srv = await startStaticSite()
})
test.afterAll(async () => {
  if (srv) await srv.stop()
})

const MODES = ['auto', 'morning', 'day', 'evening', 'night']

for (const width of [360, 390, 430, 1280]) {
  test('time-of-day controls stay in place in every mode at ' + width + 'px', async ({ page }) => {
    await page.setViewportSize({ width, height: 900 })
    await mockBakery(page)
    await page.clock.install({ time: new Date('2026-12-31T08:00:00-07:00') })
    const urls = ['/?fresh=1', '/app/#/?tab=avatar']
    for (const url of urls) {
      await page.goto('about:blank')
      await page.goto(srv.origin + url)
      const live = page.locator(url.startsWith('/app') ? '#bakery-panel-avatar' : '#shop').getByTestId('shared-live-avatar')
      await expect(live).toBeVisible()
      if (url.startsWith('/?')) {
        await live.getByTestId('live-bot-switch').click()
        await live.locator('[data-testid="live-bot-switch-option"][data-value=""]').click()
      }
      const switcher = live.getByTestId('tod-switcher')
      await switcher.scrollIntoViewIfNeeded()
      await expect(switcher).toBeVisible()
      await page.evaluate(() => document.fonts.ready)

      const measure = () => switcher.evaluate((el) => {
        const root = el.getBoundingClientRect()
        const rect = (node) => {
          const b = node.getBoundingClientRect()
          return {
            x: Number((b.x).toFixed(2)),
            y: Number((b.y - root.y).toFixed(2)),
            width: Number(b.width.toFixed(2)),
            height: Number(b.height.toFixed(2)),
          }
        }
        const row = el.querySelector('.tod-switcher-dots')
        const abs = row.getBoundingClientRect()
        return {
          row: rect(row),
          height: root.height,
          label: rect(el.querySelector('[data-testid="tod-label"]')),
          alignment: getComputedStyle(el.querySelector('[data-testid="tod-label"]')).textAlign,
          buttons: [...row.querySelectorAll('button')].map(rect),
          overflow: [...row.querySelectorAll('button')].some((b) => b.scrollWidth > b.clientWidth + 1),
          left: abs.left,
          right: abs.right,
        }
      })

      let baseline
      for (const mode of MODES) {
        await switcher.getByTestId('tod-' + mode).click()
        const current = await measure()
        if (!baseline) baseline = current
        expect(current.row, url + ' ' + mode).toEqual(baseline.row)
        expect(current.buttons, url + ' ' + mode).toEqual(baseline.buttons)
        expect(current.label, url + ' ' + mode).toEqual(baseline.label)
        expect(current.height, url + ' ' + mode).toBe(baseline.height)
        expect(current.label.y + current.label.height).toBeLessThanOrEqual(current.row.y + 0.5)
        expect(current.alignment).toBe('center')
        expect(current.buttons).toHaveLength(5)
        for (const button of current.buttons) {
          expect(Math.abs(button.width - current.buttons[0].width)).toBeLessThan(1)
          expect(Math.abs(button.y - current.buttons[0].y)).toBeLessThan(0.5)
        }
        expect(current.overflow).toBe(false)
        expect(current.left).toBeGreaterThanOrEqual(0)
        expect(current.right).toBeLessThanOrEqual(width)
      }

      await switcher.getByTestId('tod-auto').click()
      await page.clock.setSystemTime(new Date('2026-12-31T22:00:00-07:00'))
      await page.clock.runFor(61000)
      const automatic = await measure()
      expect(automatic.row).toEqual(baseline.row)
      expect(automatic.height).toBe(baseline.height)
    }
  })
}
