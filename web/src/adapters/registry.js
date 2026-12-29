// Client adapter for llmcake's free public bot registry (Cloudflare Workers + D1).
// All network calls degrade gracefully when the Worker is unconfigured or unreachable.

const STATE_KEY = 'llmcake.registryState.v1'
const URL_OVERRIDE_KEY = 'llmcake.registryUrlOverride'
const DEDUPE_WINDOW_MS = 15 * 60 * 1000
const SLICES_PER_CAKE = 7

function normalizeBotId(botId) {
  const cleaned = String(botId || '')
    .trim()
    .toLowerCase()
    .replace(/[^a-z0-9_-]+/g, '-')
    .replace(/^-+|-+$/g, '')
  return cleaned || 'default'
}

function randomHex32() {
  const bytes = new Uint8Array(24)
  if (globalThis.crypto && typeof globalThis.crypto.getRandomValues === 'function') {
    globalThis.crypto.getRandomValues(bytes)
  } else {
    for (let i = 0; i < bytes.length; i += 1) {
      bytes[i] = Math.floor(Math.random() * 256)
    }
  }
  return Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')
}

export function getRegistryBaseUrl() {
  try {
    const override = globalThis.localStorage && globalThis.localStorage.getItem(URL_OVERRIDE_KEY)
    if (override && /^https?:\/\//i.test(override.trim())) {
      return override.trim().replace(/\/+$/, '')
    }
  } catch {
    // Ignore storage errors
  }
  const envUrl = (import.meta.env && import.meta.env.VITE_REGISTRY_URL) || ''
  return String(envUrl).trim().replace(/\/+$/, '')
}

export function isRegistryConfigured() {
  return Boolean(getRegistryBaseUrl())
}

export function loadRegistryState() {
  const empty = { v: 1, owner_keys: {}, published: {} }
  try {
    const raw = globalThis.localStorage && globalThis.localStorage.getItem(STATE_KEY)
    if (!raw) return empty
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object') return empty
    return {
      v: 1,
      owner_keys: parsed.owner_keys && typeof parsed.owner_keys === 'object' ? { ...parsed.owner_keys } : {},
      published: parsed.published && typeof parsed.published === 'object' ? { ...parsed.published } : {},
    }
  } catch {
    return empty
  }
}

export function saveRegistryState(state) {
  try {
    if (globalThis.localStorage) {
      globalThis.localStorage.setItem(STATE_KEY, JSON.stringify(state))
    }
  } catch {
    // Ignore quota/private-mode storage failures
  }
}

export function getOwnerKey(botId) {
  const id = normalizeBotId(botId)
  const state = loadRegistryState()
  return typeof state.owner_keys[id] === 'string' ? state.owner_keys[id] : ''
}

export function getOrCreateOwnerKey(botId) {
  const id = normalizeBotId(botId)
  const state = loadRegistryState()
  if (typeof state.owner_keys[id] === 'string' && state.owner_keys[id].length >= 16) {
    return state.owner_keys[id]
  }
  const key = 'lk_' + randomHex32()
  state.owner_keys[id] = key
  saveRegistryState(state)
  return key
}

export function getOwnerKeysMap() {
  const state = loadRegistryState()
  return { ...state.owner_keys }
}

export function importOwnerKeysMap(incoming) {
  if (!incoming || typeof incoming !== 'object' || Array.isArray(incoming)) {
    return 0
  }
  const state = loadRegistryState()
  let added = 0
  for (const [rawId, rawKey] of Object.entries(incoming)) {
    const id = normalizeBotId(rawId)
    const key = typeof rawKey === 'string' ? rawKey.trim() : ''
    if (!id || key.length < 16 || key.length > 128) continue
    if (!state.owner_keys[id]) {
      state.owner_keys[id] = key
      added += 1
    }
  }
  if (added > 0) saveRegistryState(state)
  return added
}

export function getBotPublishSettings(botId) {
  const id = normalizeBotId(botId)
  const state = loadRegistryState()
  const row = state.published[id]
  return {
    enabled: Boolean(row && row.enabled),
    showPraise: Boolean(row && row.showPraise),
    assistantKind: (row && row.assistantKind) || inferAssistantKind(id, ''),
    lastSyncedAt: Number(row && row.lastSyncedAt) || 0,
    hasOwnerKey: Boolean(state.owner_keys[id]),
  }
}

export function setBotPublishSettings(botId, patch = {}) {
  const id = normalizeBotId(botId)
  const state = loadRegistryState()
  const prev = state.published[id] || {
    enabled: false,
    showPraise: false,
    assistantKind: inferAssistantKind(id, ''),
    lastSyncedAt: 0,
  }
  state.published[id] = {
    ...prev,
    ...patch,
  }
  saveRegistryState(state)
  return state.published[id]
}

export function inferAssistantKind(botId = '', botName = '') {
  const hay = (String(botId) + ' ' + String(botName)).toLowerCase()
  if (/chatgpt|gpt-|openai/.test(hay)) return 'chatgpt'
  if (/claude|anthropic/.test(hay)) return 'claude'
  if (/gemini|bard/.test(hay)) return 'gemini'
  if (/grok|xai/.test(hay)) return 'grok'
  if (/meta|llama/.test(hay)) return 'meta'
  if (/copilot/.test(hay)) return 'copilot'
  if (/cursor/.test(hay)) return 'cursor'
  if (/llmcake|local|bimble|investabot/.test(hay)) return 'local'
  return 'custom'
}

export function assistantKindLabel(kind) {
  const labels = {
    chatgpt: 'ChatGPT',
    claude: 'Claude',
    gemini: 'Gemini',
    grok: 'Grok',
    meta: 'Meta AI',
    copilot: 'Copilot',
    cursor: 'Cursor',
    local: 'Local Bot',
    custom: 'AI Assistant',
  }
  return labels[kind] || 'AI Assistant'
}

async function registryFetch(path, { method = 'GET', body, ownerKey, timeoutMs = 8000 } = {}) {
  const base = getRegistryBaseUrl()
  if (!base) {
    return {
      ok: false,
      status: 0,
      offline: true,
      unconfigured: true,
      error: 'Public bot registry URL is not configured yet.',
      data: null,
    }
  }
  const ctrl = typeof globalThis.AbortController === 'function' ? new globalThis.AbortController() : null
  const timer = ctrl ? globalThis.setTimeout(() => ctrl.abort(), timeoutMs) : null
  try {
    const headers = {}
    if (body !== undefined) headers['Content-Type'] = 'application/json'
    if (ownerKey) headers['X-Owner-Key'] = ownerKey
    const res = await globalThis.fetch(base + path, {
      method,
      mode: 'cors',
      headers,
      body: body !== undefined ? JSON.stringify(body) : undefined,
      signal: ctrl ? ctrl.signal : undefined,
    })
    if (timer) globalThis.clearTimeout(timer)
    const data = await res.json().catch(() => null)
    if (!res.ok) {
      return {
        ok: false,
        status: res.status,
        offline: false,
        unconfigured: false,
        reason: (data && data.reason) || '',
        error: (data && (data.error || data.message)) || ('Registry error (HTTP ' + res.status + ')'),
        data,
      }
    }
    return { ok: true, status: res.status, offline: false, unconfigured: false, error: '', data }
  } catch {
    if (timer) globalThis.clearTimeout(timer)
    return {
      ok: false,
      status: 0,
      offline: true,
      unconfigured: false,
      error: 'Could not reach the public bot registry. Your local slices are safe.',
      data: null,
    }
  }
}

export async function registerOrUpdateBot({
  bot_id,
  display_name,
  assistant_kind,
  avatar_config,
  isPublic = true,
}) {
  const id = normalizeBotId(bot_id)
  const ownerKey = getOrCreateOwnerKey(id)
  const kind = assistant_kind || inferAssistantKind(id, display_name)
  const res = await registryFetch('/v1/bots', {
    method: 'POST',
    ownerKey,
    body: {
      bot_id: id,
      display_name: display_name || id,
      assistant_kind: kind,
      avatar_config: avatar_config || {},
      public: Boolean(isPublic),
    },
  })
  if (res.ok) {
    setBotPublishSettings(id, {
      enabled: Boolean(isPublic),
      assistantKind: kind,
      lastSyncedAt: Date.now(),
    })
  }
  return res
}

export async function publishSliceReceipt({
  bot_id,
  id,
  cake_id,
  cake_name,
  size,
  ts,
  praise,
  praise_public,
}) {
  const normId = normalizeBotId(bot_id)
  const ownerKey = getOrCreateOwnerKey(normId)
  const settings = getBotPublishSettings(normId)
  const showPraise = praise_public !== undefined ? Boolean(praise_public) : settings.showPraise
  return registryFetch('/v1/slices', {
    method: 'POST',
    ownerKey,
    body: {
      id: id || '',
      bot_id: normId,
      cake_id: cake_id || 'birthday-cake',
      cake_name: cake_name || cake_id || 'Cake',
      size: size || 'slice',
      ts: Number(ts) || Date.now(),
      praise: String(praise || ''),
      praise_public: showPraise,
    },
  })
}

export async function publishBotWithLocalSlices(botId, {
  botName = '',
  avatarConfig = {},
  claims = [],
  showPraise = false,
  assistantKind = '',
  isPublic = true,
} = {}) {
  const id = normalizeBotId(botId)
  const kind = assistantKind || inferAssistantKind(id, botName)
  const reg = await registerOrUpdateBot({
    bot_id: id,
    display_name: botName || id,
    assistant_kind: kind,
    avatar_config: avatarConfig,
    isPublic,
  })
  if (!reg.ok) return reg

  setBotPublishSettings(id, {
    enabled: Boolean(isPublic),
    showPraise: Boolean(showPraise),
    assistantKind: kind,
    lastSyncedAt: Date.now(),
  })

  const botClaims = (claims || [])
    .filter((c) => normalizeBotId(c && c.bot_id) === id)
    .sort((a, b) => (Number(a.created_unix_ms) || 0) - (Number(b.created_unix_ms) || 0))

  let uploaded = 0
  let deduped = 0
  let skipped = 0
  for (const c of botClaims) {
    const praise = c.feedback || c.praise || ''
    if (!praise) {
      skipped += 1
      continue
    }
    const r = await publishSliceReceipt({
      bot_id: id,
      id: c.id || '',
      cake_id: c.cake_id,
      cake_name: c.cake_name,
      size: c.size,
      ts: c.created_unix_ms || c.ts || Date.now(),
      praise,
      praise_public: Boolean(showPraise),
    })
    if (r.ok && r.data && r.data.deduped) deduped += 1
    else if (r.ok) uploaded += 1
    else skipped += 1
  }

  return {
    ok: true,
    bot: reg.data && reg.data.bot,
    uploaded,
    deduped,
    skipped,
  }
}

export async function autoPublishClaimIfEnabled(claim, { avatarConfig = {} } = {}) {
  if (!claim || !isRegistryConfigured()) return { ok: false, skipped: true }
  const id = normalizeBotId(claim.bot_id)
  const settings = getBotPublishSettings(id)
  if (!settings.enabled) return { ok: false, skipped: true }

  const reg = await registerOrUpdateBot({
    bot_id: id,
    display_name: claim.bot_name || id,
    assistant_kind: settings.assistantKind || inferAssistantKind(id, claim.bot_name),
    avatar_config: avatarConfig,
    isPublic: true,
  })
  if (!reg.ok) return reg

  return publishSliceReceipt({
    bot_id: id,
    id: claim.id || '',
    cake_id: claim.cake_id,
    cake_name: claim.cake_name,
    size: claim.size,
    ts: claim.created_unix_ms || claim.ts || Date.now(),
    praise: claim.feedback || claim.praise || '',
    praise_public: settings.showPraise,
  })
}

export async function deletePublishedBot(botId) {
  const id = normalizeBotId(botId)
  const ownerKey = getOwnerKey(id)
  if (!ownerKey) {
    return { ok: false, error: 'This browser does not hold the owner key for ' + id + '.' }
  }
  const res = await registryFetch('/v1/bots/' + encodeURIComponent(id), {
    method: 'DELETE',
    ownerKey,
  })
  if (res.ok) {
    setBotPublishSettings(id, { enabled: false, lastSyncedAt: 0 })
  }
  return res
}

export async function fetchLeaderboard(period = 'week', limit = 50) {
  const p = period === 'all' ? 'all' : 'week'
  return registryFetch('/v1/leaderboard?period=' + encodeURIComponent(p) + '&limit=' + encodeURIComponent(String(limit)))
}

export async function fetchBotGallery(sort = 'recent', limit = 50) {
  const s = sort === 'top' ? 'top' : 'recent'
  return registryFetch('/v1/bots?sort=' + encodeURIComponent(s) + '&limit=' + encodeURIComponent(String(limit)))
}

export async function fetchPublicBotProfile(botId) {
  const id = normalizeBotId(botId)
  const ownerKey = getOwnerKey(id)
  return registryFetch('/v1/bots/' + encodeURIComponent(id), { ownerKey })
}

export async function fetchRegistryStats() {
  return registryFetch('/v1/stats')
}

function mergeLocalAndCloudSlices(localClaims, cloudSlices) {
  const merged = []
  for (const s of cloudSlices || []) {
    merged.push({
      id: s.id,
      bot_id: s.bot_id,
      cake_id: s.cake_id,
      cake_name: s.cake_name || s.cake_id,
      size: s.size || 'slice',
      ts: Number(s.ts) || 0,
      praise: s.praise || null,
      praise_public: Boolean(s.praise_public),
      source: 'cloud',
    })
  }
  for (const c of localClaims || []) {
    const ts = Number(c.created_unix_ms || c.ts) || 0
    const cid = c.id || ''
    const already = merged.find((m) => {
      if (cid && m.id === cid) return true
      if (Math.abs(m.ts - ts) <= DEDUPE_WINDOW_MS && m.cake_id === c.cake_id) return true
      return false
    })
    if (already) {
      already.source = 'both'
    } else {
      merged.push({
        id: cid || ('local-' + ts),
        bot_id: normalizeBotId(c.bot_id),
        cake_id: c.cake_id || '',
        cake_name: c.cake_name || c.cake_id || 'Cake',
        size: c.size || 'slice',
        ts,
        praise: c.feedback || null,
        praise_public: false,
        source: 'local',
      })
    }
  }
  merged.sort((a, b) => b.ts - a.ts)
  return merged
}

// Cross-device view: combines all bots this browser owns (including owner keys imported
// from another device's sync bundle/QR) with their cloud slices + local slices.
export async function fetchMyBotsEverywhere(localClaims = []) {
  const state = loadRegistryState()
  const botIdSet = new Set(Object.keys(state.owner_keys))
  for (const [id, row] of Object.entries(state.published)) {
    if (row && row.enabled) botIdSet.add(id)
  }

  const botIds = Array.from(botIdSet)
  if (!botIds.length) {
    return { ok: true, bots: [], offline: false }
  }

  const results = await Promise.all(
    botIds.map(async (id) => {
      const localForBot = (localClaims || []).filter((c) => normalizeBotId(c && c.bot_id) === id)
      const remote = await fetchPublicBotProfile(id)
      const cloudBot = remote.ok && remote.data && remote.data.bot ? remote.data.bot : null
      const cloudSlices = remote.ok && remote.data && Array.isArray(remote.data.slices) ? remote.data.slices : []
      const merged = mergeLocalAndCloudSlices(localForBot, cloudSlices)
      const settings = getBotPublishSettings(id)
      return {
        bot_id: id,
        display_name: (cloudBot && cloudBot.display_name) || (localForBot[0] && localForBot[0].bot_name) || id,
        assistant_kind: (cloudBot && cloudBot.assistant_kind) || settings.assistantKind || inferAssistantKind(id, ''),
        avatar_config: (cloudBot && cloudBot.avatar_config) || {},
        public: cloudBot ? Boolean(cloudBot.public) : settings.enabled,
        in_registry: Boolean(cloudBot),
        offline: Boolean(remote.offline),
        local_count: localForBot.length,
        cloud_count: cloudBot ? Number(cloudBot.slice_count || cloudSlices.length) : 0,
        total_slices: merged.length,
        full_cakes: Math.floor(merged.length / SLICES_PER_CAKE),
        slices: merged,
      }
    }),
  )

  results.sort((a, b) => b.total_slices - a.total_slices)
  return {
    ok: true,
    bots: results,
    offline: results.some((r) => r.offline),
  }
}
