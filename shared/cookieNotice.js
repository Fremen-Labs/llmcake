// Shared dismissal state for the site-data notice on the landing site and in the app.
export const COOKIE_NOTICE_KEY = 'llmcake.cookieNoticeDismissed.v1'
export const COOKIE_NOTICE_TEXT = "Your slices, avatars, and items are stored on the LLM Cake server. This site uses cookies and local browser storage only for your owner key and preferences. It is free with no account. Clearing site data only removes this browser's owner key."

let dismissedInMemory = false

function readValue(type) {
  try {
    return globalThis[type]?.getItem(COOKIE_NOTICE_KEY) === '1'
  } catch {
    return false
  }
}

export function isCookieNoticeDismissed() {
  if (dismissedInMemory) return true
  return readValue('localStorage') || readValue('sessionStorage')
}

export function dismissCookieNotice() {
  dismissedInMemory = true
  try {
    const storage = globalThis.localStorage
    if (!storage) throw new Error('localStorage unavailable')
    storage.setItem(COOKIE_NOTICE_KEY, '1')
    return
  } catch {
    // Try to remember the dismissal for this browser tab.
  }
  try {
    globalThis.sessionStorage?.setItem(COOKIE_NOTICE_KEY, '1')
  } catch {
    // Memory fallback keeps the notice hidden for the current page session.
  }
}

/** Hide the notice if another tab dismisses it. Returns an unsubscribe function. */
export function watchCookieNotice(onDismissed) {
  const win = globalThis.window
  if (!win) return () => {}
  const listener = (event) => {
    if (event && event.key === COOKIE_NOTICE_KEY && event.newValue === '1') {
      dismissedInMemory = true
      onDismissed()
    }
  }
  win.addEventListener('storage', listener)
  return () => win.removeEventListener('storage', listener)
}
