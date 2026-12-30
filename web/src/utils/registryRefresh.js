import { onMounted, onBeforeUnmount } from 'vue'
import { isRegistryConfigured, REGISTRY_CHANGED_EVENT } from '../adapters/registry.js'

const POLL_MS = 45000
const FOCUS_THROTTLE_MS = 10000

// Poll only while the page is visible. Refresh immediately after this browser publishes.
export function useRegistryRefresh(refresh) {
  let timer = null
  let channel = null
  let lastRun = 0
  let running = false
  let active = false
  let pending = false

  const visible = () => globalThis.document.visibilityState !== 'hidden'

  async function run(force = false, throttle = 0) {
    if (!active || !visible() || !isRegistryConfigured()) return
    const now = Date.now()
    if (running) {
      if (force) pending = true
      return
    }
    if (!force && now - lastRun < throttle) return
    running = true
    lastRun = now
    try {
      await refresh()
    } catch {
      // Keep the last successful data; the next refresh will try again.
    } finally {
      running = false
      if (pending && active) {
        pending = false
        run(true)
      }
    }
  }

  const schedule = () => {
    if (timer) globalThis.clearInterval(timer)
    timer = globalThis.setInterval(() => { run(false, POLL_MS - 1000) }, POLL_MS)
  }
  const onReturn = () => { run(false, FOCUS_THROTTLE_MS) }
  const onChanged = () => { run(true) }

  onMounted(() => {
    active = true
    lastRun = Date.now()
    globalThis.window.addEventListener('focus', onReturn)
    globalThis.window.addEventListener('online', onReturn)
    globalThis.document.addEventListener('visibilitychange', onReturn)
    globalThis.window.addEventListener(REGISTRY_CHANGED_EVENT, onChanged)
    if (typeof globalThis.BroadcastChannel === 'function') {
      channel = new globalThis.BroadcastChannel(REGISTRY_CHANGED_EVENT)
      channel.onmessage = onChanged
    }
    schedule()
  })

  onBeforeUnmount(() => {
    active = false
    globalThis.clearInterval(timer)
    globalThis.window.removeEventListener('focus', onReturn)
    globalThis.window.removeEventListener('online', onReturn)
    globalThis.document.removeEventListener('visibilitychange', onReturn)
    globalThis.window.removeEventListener(REGISTRY_CHANGED_EVENT, onChanged)
    if (channel) channel.close()
  })
}
