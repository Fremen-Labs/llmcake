// Single event bus for newly added receipts in the public browser ledger.
const STORAGE_KEY = 'llmcake.publicLedger.v1'
export const SLICE_CHANNEL = 'llmcake.publicSlices.v1'

const subscribers = new Set()
const known = new Set()
let channel = null
let active = false

function receiptIds(claim) {
  if (!claim || typeof claim !== 'object') return []
  const ids = []
  if ((typeof claim.id === 'string' && claim.id) || typeof claim.id === 'number') {
    ids.push(String(claim.id))
  }
  if (Array.isArray(claim.aliases)) {
    for (const alias of claim.aliases) {
      if (typeof alias === 'string' && alias) ids.push(alias)
    }
  }
  if (!ids.length) {
    ids.push('legacy:' + JSON.stringify([
      claim.created_unix_ms || 0,
      claim.cake_id || claim.cake_name || '',
      claim.bot_id || '',
      claim.seq || 0,
    ]))
  }
  return ids
}

function parseClaims(raw) {
  try {
    const doc = raw ? JSON.parse(raw) : null
    return doc && Array.isArray(doc.claims) ? doc.claims : []
  } catch {
    return []
  }
}

function currentClaims() {
  try {
    return parseClaims(globalThis.localStorage && globalThis.localStorage.getItem(STORAGE_KEY))
  } catch {
    return []
  }
}

function summary(claim) {
  return {
    id: claim.id ?? '',
    seq: claim.seq || 0,
    created_unix_ms: claim.created_unix_ms || 0,
    cake_id: claim.cake_id || '',
    cake_name: typeof claim.cake_name === 'string' ? claim.cake_name : '',
    bot_id: claim.bot_id || '',
    aliases: Array.isArray(claim.aliases) ? claim.aliases.filter((a) => typeof a === 'string') : [],
  }
}

function collectNew(claims) {
  const added = []
  if (!Array.isArray(claims)) return added
  for (const claim of claims) {
    const ids = receiptIds(claim)
    if (!ids.length) continue
    const seen = ids.some((id) => known.has(id))
    for (const id of ids) known.add(id)
    if (!seen) added.push(summary(claim))
  }
  return added
}

function emit(claims, source) {
  if (!active) return []
  const added = collectNew(claims)
  if (added.length) {
    for (const listener of [...subscribers]) {
      try {
        listener({ claims: added, source })
      } catch {
        // A notification failure must never prevent a claim from being saved.
      }
    }
  }
  return added
}

function onStorage(event) {
  if (event.key !== STORAGE_KEY || !event.newValue) return
  try {
    if (event.storageArea && event.storageArea !== globalThis.localStorage) return
  } catch {
    return
  }
  emit(parseClaims(event.newValue), 'storage')
}

function onMessage(event) {
  const data = event && event.data
  if (!data || data.type !== 'slices' || !Array.isArray(data.claims)) return
  emit(data.claims, 'broadcast')
}

// Called by the static ledger adapter after every save, covering all claim paths.
export function publishPublicLedger(ledger, { persisted = true } = {}) {
  if (!active || !ledger) return
  const added = emit(ledger.claims, 'local')
  if (added.length && persisted && channel) {
    try {
      channel.postMessage({ type: 'slices', claims: added })
    } catch {
      // Other tabs still receive the browser's storage event.
    }
  }
}

function start() {
  known.clear()
  // Existing receipts are history, not new celebrations.
  collectNew(currentClaims())
  active = true
  if (typeof globalThis.addEventListener === 'function') {
    globalThis.addEventListener('storage', onStorage)
  }
  if (typeof globalThis.BroadcastChannel === 'function') {
    try {
      channel = new globalThis.BroadcastChannel(SLICE_CHANNEL)
      channel.addEventListener('message', onMessage)
    } catch {
      channel = null
    }
  }
}

function stop() {
  active = false
  if (typeof globalThis.removeEventListener === 'function') {
    globalThis.removeEventListener('storage', onStorage)
  }
  if (channel) {
    channel.removeEventListener('message', onMessage)
    channel.close()
    channel = null
  }
  known.clear()
}

export function subscribeToPublicSlices(listener) {
  if (!active) start()
  subscribers.add(listener)
  return () => {
    subscribers.delete(listener)
    if (!subscribers.size && active) stop()
  }
}
