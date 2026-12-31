/* global document */
import { createApp, h } from 'vue'
import SharedLiveAvatar from './components/SharedLiveAvatar.vue'
import appCss from './styles.css?inline'
import responsiveCss from './responsive.css?inline'
import { bakeryPathBase } from './sharedAvatarBase.js'
import { isStaticMode } from './adapters/mode.js'

export function mountSharedLiveAvatar(host, options) {
  const shadow = host.shadowRoot || host.attachShadow({ mode: 'open' })
  shadow.replaceChildren()
  const style = document.createElement('style')
  style.textContent = (appCss + '\n' + responsiveCss).replace(/:root/g, ':host') + `
    :host { display: block; width: 100%; height: 100%; background: transparent; }
  `
  // Keep the homepage's document styles isolated from the shared bakery component.
  const mount = document.createElement('div')
  mount.style.width = '100%'
  mount.style.height = '100%'
  shadow.append(style, mount)
  const app = createApp({
    render: () => h(SharedLiveAvatar, {
      botId: options.botId,
      compact: true,
      showcase: Boolean(options.showcase),
      rabbitSrc: options.rabbitSrc || '',
      appBase: isStaticMode || options.showcase ? bakeryPathBase() : '',
      onUpdate: options.onUpdate,
    }),
  })
  app.mount(mount)
  return () => {
    app.unmount()
    shadow.replaceChildren()
  }
}
