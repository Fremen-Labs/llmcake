import { createApp } from 'vue'
import App from './App.vue'
import './styles.css'
import './responsive.css'

createApp(App).mount('#app')

if (
  typeof globalThis.navigator !== 'undefined' &&
  'serviceWorker' in globalThis.navigator &&
  globalThis.location &&
  (globalThis.location.protocol === 'https:' || globalThis.location.hostname === 'localhost' || globalThis.location.hostname === '127.0.0.1')
) {
  globalThis.window.addEventListener('load', () => {
    const base = (import.meta.env && import.meta.env.BASE_URL) ? import.meta.env.BASE_URL : './'
    const swUrl = (base.endsWith('/') ? base : base + '/') + 'sw.js'
    globalThis.navigator.serviceWorker.register(swUrl).catch(() => {
      // Service worker registration is best-effort.
    })
  })
}
