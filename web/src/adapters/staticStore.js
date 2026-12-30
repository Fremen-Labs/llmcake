// Browser-local llmcake ledger powered by Go WebAssembly + localStorage.
import { decodeCakeLinkPayload, hashLinkPayload } from './cakeLinks.js'
import { evaluatePraise, getWasmCatalog } from './wasm.js'
import { publishPublicLedger } from './sliceEvents.js'
import { canonicalGearId } from '../domain/gearAliases.js'
import {
  DECIDED_BY_AGENT,
  DECIDED_BY_HUMAN,
  MODE_AGENT_LED,
  MODE_HUMAN_OVERRIDE,
  TX_STATUS_COMPLETED,
  TX_STATUS_FAILED,
  TX_STATUS_RECOMMENDED,
  TX_STATUS_REQUESTED,
  migratePurchases,
  normalizeDecidedBy,
  normalizeMode,
  normalizeTxStatus,
  resolveItemState,
} from '../domain/controlMode.js'
import { canonicalAvatarId } from '../domain/avatarAliases.js'
import { getOwnerKeysMap, importOwnerKeysMap, syncPublishedLocalSlices } from './registry.js'
import { resolveClaimIdentity } from './botIdentity.js'
import { parseBotActionLink } from '../domain/botActionLink.js'

const STORAGE_KEY = 'llmcake.publicLedger.v1'
export const STATE_VERSION = 2
const SLICES_PER_CAKE = 7
const MAX_TRANSACTIONS = 200

const memoryFallback = new Map()
let storageFallbackActive = false
let lastStorageError = ''

function safeGetItem(key) {
  try {
    if (globalThis.localStorage && typeof globalThis.localStorage.getItem === 'function') {
      const val = globalThis.localStorage.getItem(key)
      storageFallbackActive = false
      return val
    }
  } catch (err) {
    storageFallbackActive = true
    lastStorageError = err && err.message ? String(err.message) : 'localStorage unavailable'
  }
  return memoryFallback.has(key) ? memoryFallback.get(key) : null
}

function safeSetItem(key, value) {
  const str = String(value)
  try {
    if (globalThis.localStorage && typeof globalThis.localStorage.setItem === 'function') {
      globalThis.localStorage.setItem(key, str)
      memoryFallback.delete(key)
      storageFallbackActive = false
      lastStorageError = ''
      return true
    }
  } catch (err) {
    storageFallbackActive = true
    lastStorageError = err && err.message ? String(err.message) : 'localStorage unavailable'
  }
  memoryFallback.set(key, str)
  return false
}

export function getStorageHealth() {
  return {
    available: !storageFallbackActive,
    fallbackActive: storageFallbackActive,
    lastError: lastStorageError,
    stateVersion: STATE_VERSION,
  }
}

export function resetStorageFallback() {
  memoryFallback.clear()
  storageFallbackActive = false
  lastStorageError = ''
}

const RANKS = [
  { rank: 1, title: 'Crumb Rookie', min: 0 },
  { rank: 2, title: 'Batter Apprentice', min: 5 },
  { rank: 3, title: 'Frosting Artisan', min: 15 },
  { rank: 4, title: 'Pastry Architect', min: 35 },
  { rank: 5, title: 'Master Patissier', min: 75 },
  { rank: 6, title: 'Grand Cake Visionary', min: 150 },
]

function randomHex16() {
  const bytes = new Uint8Array(16)
  if (globalThis.crypto && typeof globalThis.crypto.getRandomValues === 'function') {
    globalThis.crypto.getRandomValues(bytes)
  } else {
    for (let i = 0; i < 16; i += 1) bytes[i] = Math.floor(Math.random() * 256)
  }
  return Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')
}

function emptyLedger() {
  return {
    v: 1,
    state_version: STATE_VERSION,
    install_id: randomHex16(),
    claims: [],
    seen_links: {},
    processed_claim_ids: [],
    notes: {},
    shoutouts: [],
  }
}

export function validateAndMigrateLedger(parsed) {
  if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
    return emptyLedger()
  }
  if (parsed.state_version !== undefined && (!Number.isInteger(parsed.state_version) || parsed.state_version < 1 || parsed.state_version > STATE_VERSION)) {
    return emptyLedger()
  }
  const claims = Array.isArray(parsed.claims)
    ? parsed.claims
      .filter((c) => c && typeof c === 'object' && !Array.isArray(c))
      .map((c, idx) => {
        const cid = typeof c.claim_id === 'string' && c.claim_id.trim()
          ? c.claim_id.trim()
          : (typeof c.id === 'string' && c.id.trim() ? c.id.trim() : 'clm_migrated_' + idx)
        return { ...c, id: c.id || cid, claim_id: cid }
      })
    : []
  const seenLinks = parsed.seen_links && typeof parsed.seen_links === 'object' && !Array.isArray(parsed.seen_links)
    ? { ...parsed.seen_links }
    : {}
  const processedSet = new Set(
    Array.isArray(parsed.processed_claim_ids)
      ? parsed.processed_claim_ids.filter((x) => typeof x === 'string' && x.trim())
      : [],
  )
  for (const c of claims) processedSet.add(c.claim_id)
  for (const entry of Object.values(seenLinks)) {
    if (entry && typeof entry.claim_id === 'string' && entry.claim_id.trim()) {
      processedSet.add(entry.claim_id.trim())
    }
  }
  return {
    v: 1,
    state_version: STATE_VERSION,
    install_id: typeof parsed.install_id === 'string' && /^[0-9a-f]{32}$/.test(parsed.install_id)
      ? parsed.install_id
      : randomHex16(),
    claims,
    seen_links: seenLinks,
    processed_claim_ids: Array.from(processedSet),
    notes: parsed.notes && typeof parsed.notes === 'object' && !Array.isArray(parsed.notes) ? parsed.notes : {},
    shoutouts: Array.isArray(parsed.shoutouts) ? parsed.shoutouts : [],
  }
}

export function loadLedger() {
  try {
    const raw = safeGetItem(STORAGE_KEY)
    if (!raw) {
      const fresh = emptyLedger()
      saveLedger(fresh)
      return fresh
    }
    const parsed = JSON.parse(raw)
    if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
      const fresh = emptyLedger()
      saveLedger(fresh)
      return fresh
    }
    return validateAndMigrateLedger(parsed)
  } catch {
    return emptyLedger()
  }
}

export function saveLedger(ledger) {
  const doc = { ...ledger, v: 1, state_version: STATE_VERSION }
  const persisted = safeSetItem(STORAGE_KEY, JSON.stringify(doc))
  publishPublicLedger(doc, { persisted })
}

function normalizeBotId(botId) {
  const cleaned = String(botId || '').trim().toLowerCase().replace(/[^a-z0-9_-]+/g, '-').replace(/^-+|-+$/g, '')
  return cleaned || 'default'
}

function botDisplayName(botId, botName) {
  const n = String(botName || '').trim()
  if (n) return n
  const id = normalizeBotId(botId)
  return id === 'default' ? 'Primary Baker' : id
}

function svgAvatarDataUri(botId, botName) {
  const palette = ['#ff4d8d', '#2ec4ff', '#ffc82c', '#7c5cff', '#2bb673', '#ff7a45']
  let hash = 0
  const key = String(botId || 'default')
  for (let i = 0; i < key.length; i += 1) {
    hash = ((hash * 31) + key.charCodeAt(i)) >>> 0
  }
  const bg = palette[hash % palette.length]
  const initials = (String(botName || botId || 'B').trim().slice(0, 2) || 'B').toUpperCase()
    .replace(/[<>&"']/g, '')
  const svg = '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64"><rect width="64" height="64" rx="14" fill="' + bg + '"/><text x="32" y="40" text-anchor="middle" font-family="system-ui,sans-serif" font-weight="800" font-size="24" fill="#2a1b2e">' + initials + '</text></svg>'
  return 'data:image/svg+xml;utf8,' + encodeURIComponent(svg)
}

function computeRank(slices) {
  let current = RANKS[0]
  let nextMin = RANKS[1].min
  for (let i = 0; i < RANKS.length; i += 1) {
    if (slices >= RANKS[i].min) {
      current = RANKS[i]
      nextMin = i + 1 < RANKS.length ? RANKS[i + 1].min : RANKS[i].min
    }
  }
  return { rank: current.rank, title: current.title, nextMin }
}

function rankTitle(rank) {
  const found = RANKS.find((r) => r.rank === rank)
  return found ? found.title : RANKS[RANKS.length - 1].title
}

function computeStreaks(claims) {
  if (!claims.length) return { streak: 0, best: 0 }
  const daySet = new Set()
  for (const c of claims) {
    const ms = Number(c.created_unix_ms) || 0
    if (ms <= 0) continue
    const d = new Date(ms)
    const key = d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0') + '-' + String(d.getDate()).padStart(2, '0')
    daySet.add(key)
  }
  const days = Array.from(daySet).sort()
  if (!days.length) return { streak: 0, best: 0 }
  let best = 1
  let run = 1
  for (let i = 1; i < days.length; i += 1) {
    const prev = new Date(days[i - 1] + 'T00:00:00').getTime()
    const cur = new Date(days[i] + 'T00:00:00').getTime()
    if (Math.round((cur - prev) / 86400000) === 1) {
      run += 1
      if (run > best) best = run
    } else {
      run = 1
    }
  }
  return { streak: run, best }
}

function claimsForBot(claims, botId) {
  const target = normalizeBotId(botId)
  return claims.filter((c) => normalizeBotId(c.bot_id) === target)
}

export async function staticPostClaim(feedback, botId = '', botName = '') {
  const ledger = loadLedger()
  const requestedId = botId ? normalizeBotId(botId) : 'default'
  const identity = resolveClaimIdentity(requestedId, botDisplayName(requestedId, botName))
  const normId = identity.bot_id
  const normName = botDisplayName(normId, identity.bot_name)
  const res = await evaluatePraise({
    text: feedback,
    botId: normId === 'default' ? '' : normId,
    botName: normId === 'default' ? '' : normName,
    history: ledger.claims,
    nowMs: Date.now(),
    installId: ledger.install_id,
  })
  if (!res || !res.accepted || !res.claim) {
    return {
      awarded: false,
      status: 422,
      reason: (res && res.reason) || 'no-positive-phrase',
      message: (res && res.message) || '',
      retry_after_sec: (res && res.retry_after_sec) || 0,
      claim: null,
    }
  }
  const claim = {
    ...res.claim,
    bot_id: identity.remappedFrom ? normId : normalizeBotId(res.claim.bot_id || normId),
    bot_name: identity.remappedFrom ? normName : botDisplayName(res.claim.bot_id || normId, res.claim.bot_name || normName),
    receipt_origin: 'public',
    install_id: ledger.install_id,
    ...(identity.remappedFrom ? { remapped_from: identity.remappedFrom } : {}),
  }
  ledger.claims.push(claim)
  saveLedger(ledger)
  return {
    awarded: true,
    status: 201,
    reason: '',
    message: '',
    claim,
  }
}

function findSeenClaim(ledger, seen) {
  if (!seen) return null
  const claims = Array.isArray(ledger.claims) ? ledger.claims : []
  if (seen.claim_id) {
    const hit = claims.find((c) => c && String(c.id) === String(seen.claim_id))
    if (hit) return hit
  }
  // Older receipts did not store claim_id; fall back to bot + claim time.
  const at = Number(seen.claimed_at) || 0
  return claims.find((c) => c && Number(c.created_unix_ms) === at && (!seen.bot_id || normalizeBotId(c.bot_id) === normalizeBotId(seen.bot_id))) || null
}

export async function claimFromCakeLink(rawParam) {
  const decoded = decodeCakeLinkPayload(rawParam)
  if (!decoded.ok) {
    return {
      awarded: false,
      reason: 'invalid-link',
      message: decoded.error,
      claim: null,
      payload: null,
    }
  }
  const { payload } = decoded
  const ledger = loadLedger()
  const linkHash = await hashLinkPayload(rawParam)
  if (ledger.seen_links[linkHash]) {
    return {
      awarded: false,
      reason: 'already-claimed',
      message: 'This cake link was already redeemed in this browser. Each link can only award one slice.',
      claim: null,
      payload,
      existing: ledger.seen_links[linkHash],
      existingClaim: findSeenClaim(ledger, ledger.seen_links[linkHash]),
    }
  }

  const requestedId = normalizeBotId(payload.bot_id)
  const identity = resolveClaimIdentity(requestedId, botDisplayName(requestedId, payload.bot_name))
  const normId = identity.bot_id
  const normName = botDisplayName(normId, identity.bot_name)
  const res = await evaluatePraise({
    text: payload.praise,
    botId: normId === 'default' ? '' : normId,
    botName: normId === 'default' ? '' : normName,
    history: ledger.claims,
    nowMs: Date.now(),
    installId: ledger.install_id,
  })
  if (!res || !res.accepted || !res.claim) {
    return {
      awarded: false,
      reason: (res && res.reason) || 'no-positive-phrase',
      message: (res && res.message) || 'No genuine compliment was detected.',
      retry_after_sec: (res && res.retry_after_sec) || 0,
      claim: null,
      payload,
    }
  }

  // Re-read persistent ledger before committing so another tab's newer state is never overwritten.
  const latestLedger = loadLedger()
  if (latestLedger.seen_links[linkHash]) {
    return {
      awarded: false,
      reason: 'already-claimed',
      message: 'This cake link was already redeemed in this browser. Each link can only award one slice.',
      claim: null,
      payload,
      existing: latestLedger.seen_links[linkHash],
      existingClaim: findSeenClaim(latestLedger, latestLedger.seen_links[linkHash]),
    }
  }
  const claimId = String(res.claim.claim_id || res.claim.id || ('clm_' + randomHex16().slice(0, 12)))
  if ((latestLedger.processed_claim_ids || []).includes(claimId)) {
    const existingClaim = latestLedger.claims.find((c) => c && (c.claim_id === claimId || c.id === claimId)) || null
    return {
      awarded: false,
      reason: 'already-claimed',
      message: 'This claim was already processed in this browser.',
      claim: null,
      payload,
      existingClaim,
    }
  }

  const targetBotId = identity.remappedFrom ? normId : normalizeBotId(res.claim.bot_id || normId)
  const prevBalance = Math.max(0, claimsForBot(latestLedger.claims, targetBotId).length - staticBotTotalSpent(targetBotId))
  const claim = {
    ...res.claim,
    id: res.claim.id || claimId,
    claim_id: claimId,
    bot_id: targetBotId,
    bot_name: identity.remappedFrom ? normName : botDisplayName(res.claim.bot_id || normId, res.claim.bot_name || normName),
    receipt_origin: 'public',
    install_id: latestLedger.install_id,
    ...(identity.remappedFrom ? { remapped_from: identity.remappedFrom } : {}),
  }
  latestLedger.claims.push(claim)
  latestLedger.seen_links[linkHash] = {
    claimed_at: claim.created_unix_ms,
    claim_id: claimId,
    bot_id: claim.bot_id,
  }
  latestLedger.processed_claim_ids = Array.from(new Set([...(latestLedger.processed_claim_ids || []), claimId]))
  saveLedger(latestLedger)
  const nextBalance = Math.max(0, claimsForBot(latestLedger.claims, targetBotId).length - staticBotTotalSpent(targetBotId))
  recordClaimLedgerEntry(claim.bot_id, {
    claimId,
    prevBalance,
    nextBalance,
    ts: claim.created_unix_ms || Date.now(),
  })
  staticSetPendingClaim(claim.bot_id, payload)
  return {
    awarded: true,
    reason: '',
    message: '',
    claim,
    payload,
  }
}

export async function staticGetClaims() {
  const ledger = loadLedger()
  const desc = [...ledger.claims].sort((a, b) => (Number(b.seq) || 0) - (Number(a.seq) || 0))
  return {
    claims: desc,
    rejected: 0,
    skipped_version: 0,
  }
}

export async function staticGetCakes() {
  const cat = await getWasmCatalog()
  return Array.isArray(cat.cakes) ? cat.cakes : []
}

export async function staticGetBalance(botId = '') {
  const ledger = loadLedger()
  const scoped = botId ? claimsForBot(ledger.claims, botId) : claimsForBot(ledger.claims, 'default')
  const slices = scoped.length
  const spent = staticBotTotalSpent(botId || 'default')
  const balance = Math.max(0, slices - spent)
  const { rank, title, nextMin } = computeRank(slices)
  const { streak, best } = computeStreaks(scoped)
  return {
    slices,
    spent,
    balance,
    slices_per_cake: SLICES_PER_CAKE,
    full_cakes: Math.floor(slices / SLICES_PER_CAKE),
    cake_progress: slices % SLICES_PER_CAKE,
    baker_rank: rank,
    baker_rank_title: title,
    next_rank_slices: nextMin,
    streak_days: streak,
    best_streak_days: best,
  }
}

export async function staticGetBots() {
  const ledger = loadLedger()
  const byId = new Map()
  for (const c of ledger.claims) {
    const id = normalizeBotId(c.bot_id)
    const name = botDisplayName(id, c.bot_name)
    const entry = byId.get(id) || {
      bot_id: id,
      bot_name: name,
      slices: 0,
      balance: 0,
      full_cakes: 0,
      last_claim_unix_ms: 0,
      avatar_url: svgAvatarDataUri(id, name),
    }
    entry.bot_name = name
    entry.slices += 1
    entry.balance += 1
    entry.full_cakes = Math.floor(entry.slices / SLICES_PER_CAKE)
    if ((Number(c.created_unix_ms) || 0) > entry.last_claim_unix_ms) {
      entry.last_claim_unix_ms = Number(c.created_unix_ms) || 0
    }
    byId.set(id, entry)
  }
  if (byId.size === 0) {
    byId.set('default', {
      bot_id: 'default',
      bot_name: 'Primary Baker',
      slices: 0,
      balance: 0,
      full_cakes: 0,
      last_claim_unix_ms: 0,
      avatar_url: svgAvatarDataUri('default', 'Primary Baker'),
    })
  }
  const wDoc = loadWardrobeState()
  const bots = Array.from(byId.values()).map((bot) => {
    // Same spend as the wallet (staticGetBalance): wardrobe buys plus arcade plays.
    const spent = staticBotTotalSpent(bot.bot_id)
    const wBot = wDoc.bots[bot.bot_id]
    const charId = wBot && wBot.character ? wBot.character : ''
    return {
      ...bot,
      spent,
      balance: Math.max(0, bot.slices - spent),
      character_id: charId,
      avatar_url: charId ? assetBase() + 'static-assets/avatars/' + charId + '.png' : bot.avatar_url,
    }
  }).sort((a, b) => b.slices - a.slices || a.bot_id.localeCompare(b.bot_id))
  return {
    bots,
    shoutouts: ledger.shoutouts || [],
  }
}

export async function staticGetPraise(limit = 10) {
  const ledger = loadLedger()
  const desc = [...ledger.claims].reverse()
  const praise = desc.slice(0, limit).map((c) => ({
    seq: c.seq,
    receipt: String(c.id || '').slice(0, 12),
    id: c.id,
    feedback: c.feedback,
    cake_name: c.cake_name,
    cake_id: c.cake_id,
    size: c.size,
    bot_id: normalizeBotId(c.bot_id),
    bot_name: botDisplayName(c.bot_id, c.bot_name),
    created_unix_ms: c.created_unix_ms,
  }))
  return { praise, total: ledger.claims.length }
}

export async function staticGetCakesGallery() {
  const ledger = loadLedger()
  const records = ledger.claims
  const fullCount = Math.floor(records.length / SLICES_PER_CAKE)
  const cakes = []
  for (let num = fullCount; num >= 1; num -= 1) {
    const start = (num - 1) * SLICES_PER_CAKE
    const chunk = records.slice(start, start + SLICES_PER_CAKE)
    const slices = chunk.map((c) => ({
      seq: c.seq,
      cake_name: c.cake_name,
      cake_id: c.cake_id,
      size: c.size,
      feedback: c.feedback,
      receipt: String(c.id || '').slice(0, 12),
      bot_id: normalizeBotId(c.bot_id),
      bot_name: botDisplayName(c.bot_id, c.bot_name),
      created_unix_ms: c.created_unix_ms,
    }))
    const last = chunk[chunk.length - 1]
    const first = chunk[0]
    const dedication = ledger.notes[String(num)] || null
    cakes.push({
      cake_number: num,
      slice_range: '#' + first.seq + '–#' + last.seq,
      slices,
      provenance_hash: String(last.id || '').slice(0, 16),
      completed_unix_ms: last.created_unix_ms,
      dedication,
    })
  }
  return {
    cakes,
    total_full_cakes: fullCount,
    current_cake_progress: records.length % SLICES_PER_CAKE,
    slices_per_cake: SLICES_PER_CAKE,
  }
}

export async function staticPostCakeNote(payload) {
  const ledger = loadLedger()
  const num = Number(payload && payload.cake_number)
  const note = String((payload && payload.note) || '').trim()
  if (!num || !note) {
    return { ok: false, error: 'Cake number and note are required.' }
  }
  const entry = {
    cake_number: num,
    note,
    bot_id: normalizeBotId(payload.bot_id),
    bot_name: botDisplayName(payload.bot_id, payload.bot_name),
    updated_unix_ms: Date.now(),
  }
  ledger.notes[String(num)] = entry
  saveLedger(ledger)
  return { ok: true, note: entry }
}

export async function staticPostBotShoutout(payload) {
  const ledger = loadLedger()
  const msg = String((payload && payload.message) || '').trim()
  if (!msg) return { ok: false, error: 'Write a shoutout first.' }
  const entry = {
    id: randomHex16(),
    from_bot: String((payload && payload.from_bot) || 'Primary Baker').trim(),
    to_bot: String((payload && payload.to_bot) || '').trim(),
    message: msg,
    created_unix_ms: Date.now(),
  }
  ledger.shoutouts = [entry, ...(ledger.shoutouts || [])].slice(0, 40)
  saveLedger(ledger)
  return { ok: true, shoutout: entry }
}

export function exportLedgerCode() {
  const ledger = loadLedger()
  const ownerKeys = getOwnerKeysMap()
  const payload = Object.keys(ownerKeys).length ? { ...ledger, owner_keys: ownerKeys } : ledger
  const json = JSON.stringify(payload)
  const bytes = new globalThis.TextEncoder().encode(json)
  let bin = ''
  for (let i = 0; i < bytes.length; i += 1) bin += String.fromCharCode(bytes[i])
  const b64 = globalThis.btoa(bin).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')
  return 'LLMCAKE1:' + b64
}

export function importLedgerCode(code, { replace = false } = {}) {
  const trimmed = String(code || '').trim()
  if (!trimmed.startsWith('LLMCAKE1:')) {
    return { ok: false, error: 'Ledger code must start with LLMCAKE1:' }
  }
  const b64 = trimmed.slice('LLMCAKE1:'.length).replace(/-/g, '+').replace(/_/g, '/')
  const pad = b64.length % 4 === 0 ? '' : '='.repeat(4 - (b64.length % 4))
  let imported
  try {
    const bin = globalThis.atob(b64 + pad)
    const bytes = new Uint8Array(bin.length)
    for (let i = 0; i < bin.length; i += 1) bytes[i] = bin.charCodeAt(i)
    imported = JSON.parse(new globalThis.TextDecoder('utf-8', { fatal: true }).decode(bytes))
  } catch {
    return { ok: false, error: 'Could not decode ledger code. Make sure you copied the whole string.' }
  }
  if (!imported || typeof imported !== 'object' || !Array.isArray(imported.claims)) {
    return { ok: false, error: 'Ledger code does not contain a valid claims list.' }
  }
  if (imported.owner_keys && typeof imported.owner_keys === 'object') {
    importOwnerKeysMap(imported.owner_keys)
  }

  if (replace) {
    const next = {
      v: 1,
      install_id: typeof imported.install_id === 'string' && /^[0-9a-f]{32}$/.test(imported.install_id)
        ? imported.install_id
        : randomHex16(),
      claims: imported.claims,
      seen_links: imported.seen_links && typeof imported.seen_links === 'object' ? imported.seen_links : {},
      notes: imported.notes && typeof imported.notes === 'object' ? imported.notes : {},
      shoutouts: Array.isArray(imported.shoutouts) ? imported.shoutouts : [],
    }
    saveLedger(next)
    syncPublishedLocalSlices([...next.claims.map((c) => c && c.bot_id), ...Object.keys(imported.owner_keys || {})].filter(Boolean)).catch(() => {})
    return { ok: true, count: next.claims.length }
  }

  const current = loadLedger()
  const existingIds = new Set(current.claims.map((c) => c.id))
  let added = 0
  for (const c of imported.claims) {
    if (c && typeof c.id === 'string' && !existingIds.has(c.id)) {
      current.claims.push(c)
      existingIds.add(c.id)
      added += 1
    }
  }
  current.claims.sort((a, b) => (Number(a.created_unix_ms) || 0) - (Number(b.created_unix_ms) || 0))
  current.claims.forEach((c, idx) => {
    c.seq = idx + 1
  })
  current.seen_links = { ...(imported.seen_links || {}), ...(current.seen_links || {}) }
  current.notes = { ...(imported.notes || {}), ...(current.notes || {}) }
  saveLedger(current)
  syncPublishedLocalSlices([...imported.claims.map((c) => c && c.bot_id), ...Object.keys(imported.owner_keys || {})].filter(Boolean)).catch(() => {})
  return { ok: true, count: current.claims.length, added }
}

// ---------- Sync Receipt Helpers ----------

export function exportPublicReceipts() {
  const ledger = loadLedger()
  return ledger.claims.map((c) => ({
    id: String(c.id || ''),
    bot_id: normalizeBotId(c.bot_id),
    bot_name: botDisplayName(c.bot_id, c.bot_name),
    praise: String(c.feedback || ''),
    ts: Number(c.created_unix_ms) || 0,
    cake_id: String(c.cake_id || ''),
    cake_name: String(c.cake_name || ''),
    size: String(c.size || 'slice'),
    origin: c.receipt_origin || 'public',
    aliases: Array.isArray(c.aliases) ? c.aliases : [],
    install_id: c.install_id || ledger.install_id,
    seq: Number(c.seq) || 0,
    catalog_sha256: c.catalog_sha256 || '',
  }))
}

export function applyMergedPublicReceipts(mergedReceipts = []) {
  const ledger = loadLedger()
  const existingById = new Map()
  for (const c of ledger.claims) {
    if (c && c.id) existingById.set(c.id, c)
  }
  const nextClaims = (Array.isArray(mergedReceipts) ? mergedReceipts : []).map((r, idx) => {
    const prev = existingById.get(r.id) || null
    const sizeLabels = { sliver: 'A sliver', slice: 'A slice', wedge: 'A wedge', slab: 'A slab' }
    return {
      id: r.id,
      cake_id: r.cake_id,
      cake_name: r.cake_name || (prev && prev.cake_name) || r.cake_id,
      size: r.size || 'slice',
      size_label: (prev && prev.size_label) || sizeLabels[r.size] || 'A slice',
      description: (prev && prev.description) || '',
      origin: (prev && prev.origin) || '',
      seq: idx + 1,
      created_unix_ms: Number(r.ts) || 0,
      feedback: String(r.praise || ''),
      bot_id: normalizeBotId(r.bot_id),
      bot_name: botDisplayName(r.bot_id, r.bot_name),
      catalog_sha256: r.catalog_sha256 || (prev && prev.catalog_sha256) || '',
      install_id: r.install_id || (prev && prev.install_id) || ledger.install_id,
      receipt_origin: r.origin || 'public',
      aliases: Array.isArray(r.aliases) ? r.aliases : [],
    }
  })
  ledger.claims = nextClaims
  saveLedger(ledger)
  return ledger
}

// ---------- Static Wardrobe Store & Interactive Avatars (origin-local spending) ----------

const WARDROBE_KEY = 'llmcake.publicWardrobe.v1'
const ARCADE_KEY = 'llmcake.publicArcade.v1'
let wardrobeCatalogPromise = null

function assetBase() {
  const base = (import.meta.env && import.meta.env.BASE_URL) ? import.meta.env.BASE_URL : './'
  return base.endsWith('/') ? base : base + '/'
}

// Catalogs built before the gear SKU rename (or served from an old service
// worker cache) still list legacy item ids. Purchases and saved wardrobes use
// the current label-slug ids, so map every shop item onto its canonical id.
// When a stale catalog and a fresh one disagree, the first entry wins.
export function normalizeWardrobeCatalog(cat) {
  if (!cat || typeof cat !== 'object') return null
  if (!Array.isArray(cat.shop_items)) return cat
  const seen = new Set()
  const shopItems = []
  for (const it of cat.shop_items) {
    if (!it || typeof it.id !== 'string' || !it.id) continue
    const id = canonicalGearId(it.id)
    if (seen.has(id)) continue
    seen.add(id)
    shopItems.push(id === it.id ? it : { ...it, id })
  }
  return { ...cat, shop_items: shopItems }
}

export async function loadStaticWardrobeCatalog() {
  if (wardrobeCatalogPromise) return wardrobeCatalogPromise
  const pending = globalThis.fetch(assetBase() + 'static-assets/wardrobe-catalog.json', { cache: 'no-cache' })
    .then((r) => (r.ok ? r.json() : null))
    .then((cat) => normalizeWardrobeCatalog(cat))
    .catch(() => null)
  wardrobeCatalogPromise = pending
  // Do not pin a failed load for the whole session; retry on the next call.
  pending.then((cat) => {
    if (!cat && wardrobeCatalogPromise === pending) wardrobeCatalogPromise = null
  })
  return pending
}

// Test hook: forget the memoized catalog so the next call fetches again.
export function resetStaticWardrobeCatalog() {
  wardrobeCatalogPromise = null
}

// Saved public wardrobes may still hold legacy gear ids (renamed SKUs) and
// legacy avatar ids (the old -voxel names). Map them onto the current ids.
function normalizeTransaction(tx, idx = 0) {
  if (!tx || typeof tx !== 'object') return null
  return {
    id: typeof tx.id === 'string' && tx.id ? tx.id : 'tx_migrated_' + idx,
    ts: Number.isFinite(Number(tx.ts)) ? Math.floor(Number(tx.ts)) : 0,
    action: typeof tx.action === 'string' && tx.action ? tx.action : 'purchase',
    item_id: typeof tx.item_id === 'string' ? tx.item_id : String(tx.itemId || ''),
    prev_balance: Number.isFinite(Number(tx.prev_balance)) ? Math.max(0, Math.floor(Number(tx.prev_balance))) : 0,
    next_balance: Number.isFinite(Number(tx.next_balance)) ? Math.max(0, Math.floor(Number(tx.next_balance))) : 0,
    decided_by: normalizeDecidedBy(tx.decided_by || tx.decidedBy),
    status: normalizeTxStatus(tx.status),
    claim_id: typeof tx.claim_id === 'string' ? tx.claim_id : '',
    receipt_id: typeof tx.receipt_id === 'string' ? tx.receipt_id : '',
    ...(typeof tx.reason === 'string' && tx.reason ? { reason: tx.reason } : {}),
  }
}

export function validateAndMigrateWardrobe(parsed) {
  if (!parsed || typeof parsed !== 'object' || Array.isArray(parsed)) {
    return { v: 1, state_version: STATE_VERSION, bots: {}, processed_actions: {}, processed_action_ids: [] }
  }
  if (parsed.state_version !== undefined && (!Number.isInteger(parsed.state_version) || parsed.state_version < 1 || parsed.state_version > STATE_VERSION)) {
    return { v: 1, state_version: STATE_VERSION, bots: {}, processed_actions: {}, processed_action_ids: [] }
  }
  const rawBots = parsed.bots && typeof parsed.bots === 'object' && !Array.isArray(parsed.bots) ? parsed.bots : {}
  const bots = {}
  for (const [k, rawBot] of Object.entries(rawBots)) {
    if (!rawBot || typeof rawBot !== 'object' || Array.isArray(rawBot)) continue
    const bot = { ...rawBot }
    bot.owned = Array.isArray(bot.owned) ? Array.from(new Set(bot.owned.filter((x) => typeof x === 'string' && x).map((id) => canonicalGearId(id)))) : []
    const ownedSet = new Set(bot.owned)
    bot.equipped = Array.isArray(bot.equipped)
      ? Array.from(new Set(bot.equipped.filter((x) => typeof x === 'string' && x).map((id) => canonicalGearId(id)).filter((id) => ownedSet.has(id))))
      : []
    bot.pendingPurchases = Array.isArray(bot.pendingPurchases)
      ? Array.from(new Set(bot.pendingPurchases.filter((x) => typeof x === 'string' && x).map((id) => canonicalGearId(id)).filter((id) => !ownedSet.has(id))))
      : []
    bot.spent = Number.isFinite(Number(bot.spent)) && Number(bot.spent) >= 0 ? Math.floor(Number(bot.spent)) : 0
    if (typeof bot.wishlist === 'string' && bot.wishlist) bot.wishlist = canonicalGearId(bot.wishlist)
    else bot.wishlist = ''
    if (typeof bot.character === 'string' && bot.character) bot.character = canonicalAvatarId(bot.character)
    bot.lookLocked = Boolean(bot.lookLocked)
    bot.mode = normalizeMode(bot.mode)
    bot.purchases = migratePurchases(bot)
    if (Array.isArray(bot.transactions)) {
      bot.transactions = bot.transactions.map((tx, i) => normalizeTransaction(tx, i)).filter(Boolean)
    } else {
      bot.transactions = bot.purchases.map((p, i) => normalizeTransaction({
        id: p.id || ('tx_legacy_' + i),
        ts: p.ts || 0,
        action: p.kind === 'redecorate' ? 'redecorate' : 'purchase',
        item_id: p.itemId || '',
        prev_balance: p.prevBalance || 0,
        next_balance: p.nextBalance || 0,
        decided_by: p.decidedBy,
        status: p.status || TX_STATUS_COMPLETED,
      }, i))
    }
    bots[k] = bot
  }
  const processedActions = {}
  const rawActions = parsed.processed_actions && typeof parsed.processed_actions === 'object' && !Array.isArray(parsed.processed_actions)
    ? parsed.processed_actions
    : {}
  for (const [k, v] of Object.entries(rawActions)) {
    if (typeof k === 'string' && k && v && typeof v === 'object' && !Array.isArray(v)) processedActions[k] = v
  }
  return { v: 1, state_version: STATE_VERSION, bots, processed_actions: processedActions, processed_action_ids: Object.keys(processedActions) }
}

function loadWardrobeState() {
  try {
    const raw = safeGetItem(WARDROBE_KEY)
    const parsed = raw ? JSON.parse(raw) : null
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
      return validateAndMigrateWardrobe(parsed)
    }
  } catch {
    // Ignore storage errors
  }
  return { v: 1, state_version: STATE_VERSION, bots: {}, processed_actions: {}, processed_action_ids: [] }
}

function saveWardrobeState(doc) {
  const payload = { ...doc, v: 1, state_version: STATE_VERSION }
  safeSetItem(WARDROBE_KEY, JSON.stringify(payload))
}

function appendTransaction(b, entry) {
  const tx = {
    id: entry.id || ('tx_' + randomHex16().slice(0, 12)),
    ts: Number(entry.ts) || Date.now(),
    action: String(entry.action || 'purchase'),
    item_id: String(entry.itemId || entry.item_id || ''),
    prev_balance: Math.max(0, Math.floor(Number(entry.prevBalance ?? entry.prev_balance) || 0)),
    next_balance: Math.max(0, Math.floor(Number(entry.nextBalance ?? entry.next_balance) || 0)),
    decided_by: normalizeDecidedBy(entry.decidedBy || entry.decided_by),
    status: normalizeTxStatus(entry.status),
    claim_id: String(entry.claimId || entry.claim_id || ''),
    receipt_id: String(entry.receiptId || entry.receipt_id || ''),
    ...(entry.reason ? { reason: String(entry.reason) } : {}),
  }
  const list = [...(Array.isArray(b.transactions) ? b.transactions : []), tx]
  b.transactions = list.length > MAX_TRANSACTIONS ? list.slice(list.length - MAX_TRANSACTIONS) : list
  return tx
}

function recordClaimLedgerEntry(botId, { claimId, prevBalance, nextBalance, ts }) {
  const doc = loadWardrobeState()
  const b = getBotWardrobe(doc, botId)
  appendTransaction(b, {
    action: 'claim',
    itemId: '',
    prevBalance,
    nextBalance,
    decidedBy: DECIDED_BY_HUMAN,
    status: TX_STATUS_COMPLETED,
    claimId,
    ts,
  })
  saveWardrobeState(doc)
}

function defaultCharForBot(botId, characters) {
  if (!characters || !characters.length) return 'bacondude'
  let hash = 0
  const key = String(botId || 'default')
  for (let i = 0; i < key.length; i += 1) hash = ((hash * 31) + key.charCodeAt(i)) >>> 0
  return characters[hash % characters.length].id
}

function getBotWardrobe(doc, botId, characters = []) {
  const id = normalizeBotId(botId)
  if (!doc.bots[id]) {
    doc.bots[id] = {
      owned: [],
      equipped: [],
      spent: 0,
      wishlist: '',
      character: defaultCharForBot(id, characters),
      stage: 'none',
      mode: MODE_AGENT_LED,
      purchases: [],
      pendingPurchases: [],
      transactions: [],
    }
  }
  const bot = doc.bots[id]
  bot.mode = normalizeMode(bot.mode)
  bot.purchases = migratePurchases(bot)
  if (!Array.isArray(bot.pendingPurchases)) bot.pendingPurchases = []
  if (!Array.isArray(bot.transactions)) bot.transactions = []
  return bot
}

export function staticBotArcadeSpent(botId) {
  try {
    const raw = globalThis.localStorage.getItem(ARCADE_KEY)
    if (!raw) return 0
    const parsed = JSON.parse(raw)
    const id = normalizeBotId(botId)
    const val = parsed && parsed.spentByBot ? Number(parsed.spentByBot[id]) : 0
    return Number.isFinite(val) && val > 0 ? val : 0
  } catch {
    return 0
  }
}

export async function staticGetBotEconomy(botId = 'default') {
  const ledger = loadLedger()
  const id = normalizeBotId(botId)
  const scoped = claimsForBot(ledger.claims, id)
  const bal = await staticGetBalance(id)
  return {
    bot_id: id,
    claims: scoped,
    slices_earned: bal.slices,
    wallet_balance: bal.balance,
  }
}

export function staticBotSpent(botId) {
  const doc = loadWardrobeState()
  const id = normalizeBotId(botId)
  const b = doc.bots[id]
  return b && Number.isFinite(Number(b.spent)) ? Number(b.spent) : 0
}

// Everything a bot has spent from its wallet: wardrobe buys plus arcade plays.
// The wallet balance and the bot picker both subtract this same total.
export function staticBotTotalSpent(botId) {
  return staticBotSpent(botId) + staticBotArcadeSpent(botId)
}

export async function staticGetGearManifest() {
  const cat = await loadStaticWardrobeCatalog()
  return { items: (cat && Array.isArray(cat.manifest)) ? cat.manifest : [] }
}

export async function staticGetGearCatalog() {
  const cat = await loadStaticWardrobeCatalog()
  const items = (cat && Array.isArray(cat.shop_items)) ? cat.shop_items : []
  return {
    items,
    slots: ['hair', 'neck_tattoo', 'clothing', 'held_prop', 'held_prop_left', 'bottoms'],
  }
}

export async function staticGetGear(botId = 'default') {
  const cat = await loadStaticWardrobeCatalog()
  const doc = loadWardrobeState()
  const b = getBotWardrobe(doc, botId, cat && cat.characters)
  const ownedSet = new Set(b.owned || [])
  const eqSet = new Set(b.equipped || [])
  const pendingSet = new Set(b.pendingPurchases || [])
  const items = ((cat && cat.shop_items) || []).map((it) => {
    const owned = ownedSet.has(it.id)
    const equipped = eqSet.has(it.id)
    const purchasePending = !owned && pendingSet.has(it.id)
    return {
      ...it,
      owned,
      equipped,
      purchase_pending: purchasePending,
      lifecycle_state: resolveItemState({ owned, equipped, purchasePending }),
    }
  })
  return {
    stateVersion: STATE_VERSION,
    items,
    pendingPurchases: Array.from(pendingSet),
    transactions: b.transactions || [],
    wishlistId: b.wishlist || '',
    treats: [],
    refundedRetiredSlices: 0,
    combos: (cat && Array.isArray(cat.combos)) ? cat.combos : [],
    controlMode: normalizeMode(b.mode),
    purchases: b.purchases || [],
    pendingClaim: b.pendingClaim || null,
    lookLocked: Boolean(b.lookLocked),
    lastLookUnixMs: Number(b.lastLookUnixMs) || 0,
    lastLookClaimCount: Number(b.lastLookClaimCount) || 0,
    lastLookTheme: b.lastLookTheme || '',
    character: b.character || '',
    avatarChosen: Boolean(b.avatarChosen),
    avatarDecidedBy: b.avatarChosen ? normalizeDecidedBy(b.avatarDecidedBy) : '',
    characters: ((cat && cat.characters) || []).map((c) => ({ id: c.id, name: c.display_name || c.name || c.id })),
  }
}

// Record an avatar choice for a bot, tagged with who decided (agent or human).
export async function staticChooseAvatar(botId = 'default', character = '', decidedBy = DECIDED_BY_HUMAN, { receiptId = '' } = {}) {
  const cat = await loadStaticWardrobeCatalog()
  const chars = (cat && Array.isArray(cat.characters)) ? cat.characters : []
  const want = canonicalAvatarId(String(character || '').trim())
  if (!want || (chars.length && !chars.some((c) => c.id === want))) {
    return { ok: false, error: 'invalid', reason: 'Unknown avatar.' }
  }
  const doc = loadWardrobeState()
  const b = getBotWardrobe(doc, botId, chars)
  const actor = normalizeDecidedBy(decidedBy)
  if (actor === DECIDED_BY_AGENT && normalizeMode(b.mode) === MODE_HUMAN_OVERRIDE) {
    return { ok: false, error: 'human-override', reason: 'Human Override is on. Pick the avatar yourself.' }
  }
  const bal = await staticGetBalance(botId)
  // Re-read fresh state before commit.
  const freshDoc = loadWardrobeState()
  const freshBot = getBotWardrobe(freshDoc, botId, chars)
  if (actor === DECIDED_BY_AGENT && normalizeMode(freshBot.mode) === MODE_HUMAN_OVERRIDE) {
    appendTransaction(freshBot, {
      action: 'choose_avatar',
      itemId: want,
      prevBalance: bal.balance,
      nextBalance: bal.balance,
      decidedBy: actor,
      status: TX_STATUS_FAILED,
      reason: 'human-override',
      receiptId,
    })
    saveWardrobeState(freshDoc)
    return { ok: false, error: 'human-override', reason: 'Human Override is on. Pick the avatar yourself.' }
  }
  freshBot.character = want
  freshBot.avatarChosen = true
  freshBot.avatarDecidedBy = actor
  appendTransaction(freshBot, {
    action: 'choose_avatar',
    itemId: want,
    prevBalance: bal.balance,
    nextBalance: bal.balance,
    decidedBy: actor,
    status: TX_STATUS_COMPLETED,
    receiptId,
  })
  saveWardrobeState(freshDoc)
  return { ok: true, character: want, decidedBy: actor }
}

export async function staticGetAvatarOptions(botId = 'default') {
  const cat = await loadStaticWardrobeCatalog()
  const doc = loadWardrobeState()
  const b = getBotWardrobe(doc, botId, cat && cat.characters)
  const ownedSet = new Set(b.owned || [])
  const allStages = (cat && Array.isArray(cat.stages)) ? cat.stages : [{ id: 'none', label: 'Plain', url: '' }]
  const roomItemToStage = {
    'room-living': 'living_room',
    'room-kitchen': 'kitchen',
    'room-bedroom': 'bedroom',
    'room-bathroom': 'bathroom',
  }
  const unlockedStageIds = new Set(['none'])
  for (const [itemId, stageId] of Object.entries(roomItemToStage)) {
    if (ownedSet.has(itemId)) unlockedStageIds.add(stageId)
  }
  const stages = allStages.filter((s) => unlockedStageIds.has(s.id))
  const eqSet = new Set(b.equipped || [])
  const shopMap = new Map(((cat && cat.shop_items) || []).map((it) => [it.id, it]))
  const equippedItems = {
    hair: '',
    eyewear: '',
    neck_tattoo: '',
    clothing: '',
    held_prop: '',
    held_prop_left: '',
    bottoms: '',
  }
  for (const id of eqSet) {
    const it = shopMap.get(id)
    if (it && it.wardrobe_slot && Object.prototype.hasOwnProperty.call(equippedItems, it.wardrobe_slot)) {
      equippedItems[it.wardrobe_slot] = id
    }
  }
  return {
    avatar: {
      style: 'voxel-art',
      character: b.character || 'bacondude',
      stage: unlockedStageIds.has(b.stage) ? b.stage : 'none',
      equipped_items: equippedItems,
    },
    characters: (cat && Array.isArray(cat.characters)) ? cat.characters : [],
    stages,
    all_stages: allStages,
    furniture: (cat && Array.isArray(cat.furniture)) ? cat.furniture : [],
    layouts: (cat && cat.layouts) || {},
  }
}

// Record an agent recommendation without modifying balance, ownership, or placement.
export async function staticRecordRecommendation(botId = 'default', { action = 'recommend', itemId = '', reason = '', receiptId = '' } = {}) {
  const bal = await staticGetBalance(botId)
  const doc = loadWardrobeState()
  const b = getBotWardrobe(doc, botId)
  const mode = normalizeMode(b.mode)
  if (mode === MODE_HUMAN_OVERRIDE && action === 'redecorate') {
    return { ok: false, error: 'human-override', reason: 'Agent redecorating recommendations are suppressed in Human Override.' }
  }
  const tx = appendTransaction(b, {
    action,
    itemId: itemId ? canonicalGearId(itemId) : '',
    prevBalance: bal.balance,
    nextBalance: bal.balance,
    decidedBy: DECIDED_BY_AGENT,
    status: TX_STATUS_RECOMMENDED,
      receiptId,
    reason,
  })
  saveWardrobeState(doc)
  return { ok: true, transaction: tx }
}

// Mark a purchase as requested (purchase_pending) without deducting balance yet.
export async function staticRequestPurchase(botId = 'default', id = '', decidedBy = DECIDED_BY_HUMAN, { receiptId = '' } = {}) {
  id = canonicalGearId(id)
  const cat = await loadStaticWardrobeCatalog()
  const shopItems = (cat && Array.isArray(cat.shop_items)) ? cat.shop_items : []
  const item = shopItems.find((it) => it.id === id)
  if (!item) {
    return { ok: false, error: 'not-found', reason: 'Item not found in catalog.' }
  }
  const bal = await staticGetBalance(botId)
  const doc = loadWardrobeState()
  const b = getBotWardrobe(doc, botId, cat && cat.characters)
  const actor = normalizeDecidedBy(decidedBy)
  const ownedSet = new Set(b.owned || [])
  const pendingSet = new Set(b.pendingPurchases || [])
  if (ownedSet.has(id)) {
    appendTransaction(b, { action: 'purchase', itemId: id, prevBalance: bal.balance, nextBalance: bal.balance, decidedBy: actor, status: TX_STATUS_FAILED, receiptId, reason: 'already-owned' })
    saveWardrobeState(doc)
    return { ok: false, error: 'already-owned', reason: 'This item is already owned.' }
  }
  if (pendingSet.has(id)) {
    return { ok: false, error: 'purchase-pending', reason: 'A purchase for this item is already pending.' }
  }
  pendingSet.add(id)
  b.pendingPurchases = Array.from(pendingSet)
  const tx = appendTransaction(b, {
    action: 'purchase',
    itemId: id,
    prevBalance: bal.balance,
    nextBalance: bal.balance,
    decidedBy: actor,
    status: TX_STATUS_REQUESTED,
      receiptId,
  })
  saveWardrobeState(doc)
  return { ok: true, transaction: tx }
}

// Explicit purchase that prevents accidental duplicate purchases.
export async function staticPurchaseItem(id, botId = 'default', decidedBy = DECIDED_BY_HUMAN, opts = {}) {
  return staticPostGear(id, opts.equip !== undefined ? Boolean(opts.equip) : true, botId, decidedBy, { ...opts, purchaseOnly: true })
}

// Explicit item assignment: requires ownership and respects room-lock even in human_override.
export async function staticAssignItem(botId = 'default', id = '', equip = true, decidedBy = DECIDED_BY_HUMAN, { receiptId = '' } = {}) {
  id = canonicalGearId(id)
  const cat = await loadStaticWardrobeCatalog()
  const shopItems = (cat && Array.isArray(cat.shop_items)) ? cat.shop_items : []
  const item = shopItems.find((it) => it.id === id)
  const bal = await staticGetBalance(botId)
  const doc = loadWardrobeState()
  const b = getBotWardrobe(doc, botId, cat && cat.characters)
  const actor = normalizeDecidedBy(decidedBy)
  const ownedSet = new Set(b.owned || [])
  if (!ownedSet.has(id)) {
    appendTransaction(b, { action: 'assign', itemId: id, prevBalance: bal.balance, nextBalance: bal.balance, decidedBy: actor, status: TX_STATUS_FAILED, receiptId, reason: 'not-owned' })
    saveWardrobeState(doc)
    return { ok: false, error: 'not-owned', reason: 'Items cannot be assigned unless owned.' }
  }
  if (b.lookLocked) {
    appendTransaction(b, { action: 'assign', itemId: id, prevBalance: bal.balance, nextBalance: bal.balance, decidedBy: actor, status: TX_STATUS_FAILED, receiptId, reason: 'look-locked' })
    saveWardrobeState(doc)
    return { ok: false, error: 'look-locked', reason: 'The room and look are locked. Unlock them before assigning items.' }
  }
  const eqSet = new Set(b.equipped || [])
  if (item && item.stage_id) {
    b.stage = equip ? item.stage_id : 'none'
  } else if (equip) {
    for (const existingId of Array.from(eqSet)) {
      const other = shopItems.find((it) => it.id === existingId)
      if (item && other && other.wardrobe_slot === item.wardrobe_slot) eqSet.delete(existingId)
    }
    eqSet.add(id)
  } else {
    eqSet.delete(id)
  }
  b.equipped = Array.from(eqSet)
  appendTransaction(b, { action: 'assign', itemId: id, prevBalance: bal.balance, nextBalance: bal.balance, decidedBy: actor, status: TX_STATUS_COMPLETED, receiptId })
  saveWardrobeState(doc)
  return { ok: true, error: '', reason: '' }
}

export async function staticPostGear(id, equip = true, botId = 'default', decidedBy = DECIDED_BY_HUMAN, opts = {}) {
  id = canonicalGearId(id)
  const cat = await loadStaticWardrobeCatalog()
  const shopItems = (cat && Array.isArray(cat.shop_items)) ? cat.shop_items : []
  const item = shopItems.find((it) => it.id === id)
  if (!item) {
    return {
      ok: false,
      error: 'not-found',
      reason: cat
        ? 'This item is missing from the wardrobe catalog. Reload the page to refresh the shop.'
        : 'The wardrobe catalog did not load. Check your connection and try again.',
    }
  }

  // Re-read authoritative state from localStorage before committing any balance or ledger change.
  const bal = await staticGetBalance(botId)
  const doc = loadWardrobeState()
  const b = getBotWardrobe(doc, botId, cat && cat.characters)
  const ownedSet = new Set(b.owned || [])
  const eqSet = new Set(b.equipped || [])
  const pendingSet = new Set(b.pendingPurchases || [])
  const actor = normalizeDecidedBy(decidedBy)
  const receiptId = String((opts && opts.receiptId) || '')
  const purchaseOnly = Boolean(opts && opts.purchaseOnly)

  const fail = (error, reason, action = 'purchase') => {
    appendTransaction(b, {
      action,
      itemId: id,
      prevBalance: bal.balance,
      nextBalance: bal.balance,
      decidedBy: actor,
      status: TX_STATUS_FAILED,
      receiptId,
      reason: error,
    })
    saveWardrobeState(doc)
    return { ok: false, error, reason }
  }

  const wasOwned = ownedSet.has(id)
  if (wasOwned && purchaseOnly) {
    return fail('already-owned', 'This item is already owned.')
  }

  if (!wasOwned) {
    const mode = normalizeMode(b.mode)
    if (actor === DECIDED_BY_HUMAN && mode !== 'human_override') {
      return fail('agent-led', 'This LLM Avatar is Agent-Led. Prompt the agent to decide, or switch to Human Override to buy.')
    }
    if (actor === DECIDED_BY_AGENT && mode === 'human_override') {
      return fail('human-override', 'Human Override is on. Switch back to Agent-Led for the agent to buy.')
    }
    const price = Number(item.price) || 0
    const minRank = Number(item.min_rank) || 1
    if (bal.baker_rank < minRank) {
      return fail('rank-locked', `Requires Baker Rank ${minRank} (${rankTitle(minRank)}).`)
    }
    if (bal.balance < price) {
      return fail('insufficient', `Need ${price} slices (you have ${bal.balance}).`)
    }
    ownedSet.add(id)
    pendingSet.delete(id)
    b.pendingPurchases = Array.from(pendingSet)
    b.spent = (Number(b.spent) || 0) + price
    b.owned = Array.from(ownedSet)
    const newBalance = Math.max(0, bal.balance - price)
    const nowTs = Date.now()
    b.purchases = [...(b.purchases || []), {
      id: id + '-' + nowTs,
      itemId: id,
      summary: item.name || id,
      cost: price,
      decidedBy: actor,
      ts: nowTs,
      status: TX_STATUS_COMPLETED,
      prevBalance: bal.balance,
      nextBalance: newBalance,
      ...(receiptId ? { receiptId } : {}),
    }]
    appendTransaction(b, {
      action: 'purchase',
      itemId: id,
      prevBalance: bal.balance,
      nextBalance: newBalance,
      decidedBy: actor,
      status: TX_STATUS_COMPLETED,
      receiptId,
      ts: nowTs,
    })
    b.pendingClaim = null
  } else if (b.lookLocked) {
    return fail('look-locked', 'The room and look are locked. Unlock them before changing equipped items.', 'assign')
  }

  // Respect room-lock: a newly purchased item while locked stays unplaced in inventory.
  const canPlace = !b.lookLocked
  if (canPlace) {
    if (item.stage_id) {
      b.stage = equip ? item.stage_id : 'none'
    } else if (equip) {
      // Unequip other items in same wardrobe_slot
      for (const existingId of Array.from(eqSet)) {
        const other = shopItems.find((it) => it.id === existingId)
        if (other && other.wardrobe_slot === item.wardrobe_slot) eqSet.delete(existingId)
      }
      eqSet.add(id)
    } else {
      eqSet.delete(id)
    }
    b.equipped = Array.from(eqSet)
    if (wasOwned) {
      appendTransaction(b, {
        action: 'assign',
        itemId: id,
        prevBalance: bal.balance,
        nextBalance: bal.balance,
        decidedBy: actor,
        status: TX_STATUS_COMPLETED,
        receiptId,
      })
    }
  }
  saveWardrobeState(doc)
  return { ok: true, error: '', reason: '' }
}

export async function staticPatchAvatar(patch = {}, botId = 'default') {
  const cat = await loadStaticWardrobeCatalog()
  const doc = loadWardrobeState()
  const b = getBotWardrobe(doc, botId, cat && cat.characters)
  if (typeof patch.character === 'string' && patch.character.trim()) {
    b.character = patch.character.trim()
  }
  if (typeof patch.stage === 'string') {
    b.stage = patch.stage
  }
  if (patch.equipped_items && typeof patch.equipped_items === 'object') {
    const nextEq = Object.values(patch.equipped_items).filter((v) => typeof v === 'string' && v.trim())
    b.equipped = Array.from(new Set(nextEq))
  }
  saveWardrobeState(doc)
  return { ok: true }
}

export async function staticPostWishlist(itemId = '', botId = 'default') {
  const doc = loadWardrobeState()
  const b = getBotWardrobe(doc, botId)
  b.wishlist = b.wishlist === itemId ? '' : String(itemId || '')
  saveWardrobeState(doc)
  return { ok: true, wishlistId: b.wishlist }
}

export function staticSetControlMode(botId, mode) {
  const doc = loadWardrobeState()
  const b = getBotWardrobe(doc, botId)
  b.mode = normalizeMode(mode)
  saveWardrobeState(doc)
  return { ok: true, controlMode: b.mode }
}

export function staticSetLookLock(botId, locked) {
  const doc = loadWardrobeState()
  const b = getBotWardrobe(doc, botId)
  b.lookLocked = Boolean(locked)
  saveWardrobeState(doc)
  return { ok: true, lookLocked: b.lookLocked }
}

export async function staticRedecorate(botId = 'default', { theme = '', items = [], decidedBy = DECIDED_BY_AGENT, receiptId = '' } = {}) {
  const cat = await loadStaticWardrobeCatalog()
  const doc = loadWardrobeState()
  const b = getBotWardrobe(doc, botId, cat && cat.characters)
  const actor = normalizeDecidedBy(decidedBy)
  const bal = await staticGetBalance(botId)
  if (actor === DECIDED_BY_AGENT && normalizeMode(b.mode) === MODE_HUMAN_OVERRIDE) {
    appendTransaction(b, { action: 'redecorate', itemId: '', prevBalance: bal.balance, nextBalance: bal.balance, decidedBy: actor, status: TX_STATUS_FAILED, receiptId, reason: 'human-override' })
    saveWardrobeState(doc)
    return { ok: false, error: 'human-override', reason: 'Human Override is on. The operator controls the room and look.' }
  }
  if (b.lookLocked) {
    appendTransaction(b, { action: 'redecorate', itemId: '', prevBalance: bal.balance, nextBalance: bal.balance, decidedBy: actor, status: TX_STATUS_FAILED, receiptId, reason: 'look-locked' })
    saveWardrobeState(doc)
    return { ok: false, error: 'look-locked', reason: 'The room and look are locked. Unlock them before redecorating.' }
  }
  const owned = new Set(b.owned || [])
  const placed = []
  const eq = new Set(b.equipped || [])
  for (const raw of items) {
    const id = canonicalGearId(raw)
    if (!owned.has(id)) {
      appendTransaction(b, { action: 'redecorate', itemId: id, prevBalance: bal.balance, nextBalance: bal.balance, decidedBy: actor, status: TX_STATUS_FAILED, receiptId, reason: 'not-owned' })
      saveWardrobeState(doc)
      return { ok: false, error: 'invalid', reason: 'Redecorate can only place items this bot already owns.' }
    }
    eq.add(id)
    placed.push(id)
  }
  b.equipped = Array.from(eq)
  const summary = placed.length ? `Redecorated: ${placed.join(', ')}` : 'Redecorated'
  const nowTs = Date.now()
  const row = {
    id: `look-${nowTs}`,
    itemId: 'redecorate',
    kind: 'redecorate',
    summary,
    theme: String(theme || ''),
    cost: 0,
    decidedBy: actor,
    ts: nowTs,
    status: TX_STATUS_COMPLETED,
    prevBalance: bal.balance,
    nextBalance: bal.balance,
  }
  b.purchases = [...(b.purchases || []), row]
  appendTransaction(b, { action: 'redecorate', itemId: placed[0] || '', prevBalance: bal.balance, nextBalance: bal.balance, decidedBy: actor, status: TX_STATUS_COMPLETED, receiptId, ts: nowTs })
  b.lastLookUnixMs = row.ts
  b.lastLookTheme = row.theme
  b.lastLookClaimCount = Number(b.lastLookClaimCount) || 0
  saveWardrobeState(doc)
  return {
    ok: true,
    summary,
    theme: row.theme,
    cost: 0,
    decidedBy: actor,
    replyLine: `🛋️ ${summary}`,
    purchases: b.purchases,
  }
}

export function staticSetPendingClaim(botId, payload) {
  const doc = loadWardrobeState()
  const b = getBotWardrobe(doc, botId)
  b.pendingClaim = payload || null
  saveWardrobeState(doc)
  return b.pendingClaim
}

export function staticClearPendingClaim(botId) {
  return staticSetPendingClaim(botId, null)
}

export async function staticGetWallet(botId = 'default') {
  const gear = await staticGetGear(botId)
  const bal = await staticGetBalance(botId)
  return {
    botId,
    mode: gear.controlMode,
    balance: bal.balance,
    pendingClaim: gear.pendingClaim || undefined,
    purchases: gear.purchases || [],
    items: gear.items,
  }
}

const MAX_PROCESSED_ACTIONS = 300

function fnv1a(text) {
  let h = 0x811c9dc5
  for (let i = 0; i < text.length; i += 1) {
    h ^= text.charCodeAt(i)
    h = Math.imul(h, 0x01000193) >>> 0
  }
  return h.toString(16).padStart(8, '0')
}

/** Idempotency key: the link's action_id, or a deterministic hash of its contents. */
export function botActionKey(payload, botId) {
  if (payload && typeof payload.action_id === 'string' && payload.action_id) return 'aid:' + payload.action_id
  const p = payload || {}
  const canon = JSON.stringify([
    p.v, normalizeBotId(botId || p.bot_id), p.action, p.avatar || '', p.item_id || '',
    p.equip === undefined ? null : Boolean(p.equip), Array.isArray(p.items) ? [...p.items].sort() : [],
    p.theme || '', p.receipt_id || '', p.ts === undefined ? null : p.ts,
  ])
  return 'act_' + fnv1a(canon)
}

function botNameFor(botId, fallback) {
  const ledger = loadLedger()
  const hit = (ledger.claims || []).find((c) => c && normalizeBotId(c.bot_id) === botId && c.bot_name)
  return (hit && hit.bot_name) || fallback || botId
}

/**
 * Execute a Bot Action Link (#/act?d=...) authoritatively.
 * Accepts the raw base64url param, a full link, or a decoded object.
 * Agent-Led only; idempotent via processed_actions in the wardrobe document.
 */
export async function staticExecuteBotAction(input) {
  const parsed = parseBotActionLink(input)
  if (!parsed.ok) {
    return { ok: false, status: 'invalid', error: 'invalid-link', reason: parsed.reason, errors: parsed.errors, payload: null }
  }
  const payload = parsed.payload
  const identity = resolveClaimIdentity(payload.bot_id, payload.bot_name || '')
  const botId = identity.bot_id
  const botName = identity.remappedFrom ? identity.bot_name : botNameFor(botId, payload.bot_name)
  const receiptId = String(payload.receipt_id || '')
  const key = botActionKey(payload, botId)

  // Re-read fresh persistent state before deciding or committing anything.
  let doc = loadWardrobeState()
  const prior = doc.processed_actions && doc.processed_actions[key]
  if (prior) {
    return { ...prior, alreadyClaimed: true, actionKey: key, payload }
  }

  const cat = await loadStaticWardrobeCatalog()
  const shopItems = (cat && Array.isArray(cat.shop_items)) ? cat.shop_items : []
  const chars = (cat && Array.isArray(cat.characters)) ? cat.characters : []
  doc = loadWardrobeState()
  if (doc.processed_actions && doc.processed_actions[key]) {
    return { ...doc.processed_actions[key], alreadyClaimed: true, actionKey: key, payload }
  }
  const bot = getBotWardrobe(doc, botId, chars)
  const mode = normalizeMode(bot.mode)
  const before = await staticGetBalance(botId)

  const base = {
    action: payload.action,
    bot_id: botId,
    bot_name: botName,
    receipt_id: receiptId,
    decided_by: DECIDED_BY_AGENT,
    mode,
    look_locked: Boolean(bot.lookLocked),
  }

  const record = (result) => {
    // Re-read again so a concurrent tab's newer wardrobe is not overwritten.
    const fresh = loadWardrobeState()
    if (fresh.processed_actions && fresh.processed_actions[key]) return
    const entries = Object.entries(fresh.processed_actions || {})
    const kept = entries.length >= MAX_PROCESSED_ACTIONS ? entries.slice(entries.length - MAX_PROCESSED_ACTIONS + 1) : entries
    fresh.processed_actions = Object.fromEntries([...kept, [key, { ...result, processed_at: Date.now() }]])
    fresh.processed_action_ids = Object.keys(fresh.processed_actions)
    saveWardrobeState(fresh)
  }

  if (mode !== MODE_AGENT_LED) {
    const fresh = loadWardrobeState()
    const b = getBotWardrobe(fresh, botId, chars)
    appendTransaction(b, {
      action: payload.action === 'buy' ? 'purchase' : payload.action,
      itemId: payload.item_id || payload.avatar || '',
      prevBalance: before.balance,
      nextBalance: before.balance,
      decidedBy: DECIDED_BY_AGENT,
      status: TX_STATUS_FAILED,
      receiptId,
      reason: 'human-override',
    })
    saveWardrobeState(fresh)
    return {
      ...base,
      ok: false,
      status: 'failed',
      error: 'human-override',
      reason: 'Human Override is on, so this bot cannot act on its own. Switch back to Agent-Led to let it pick.',
      balance: before.balance,
      actionKey: key,
      payload,
    }
  }

  let res
  const detail = {}
  if (payload.action === 'choose_avatar') {
    res = await staticChooseAvatar(botId, payload.avatar, DECIDED_BY_AGENT, { receiptId })
    const want = canonicalAvatarId(String(payload.avatar || ''))
    const ch = chars.find((c) => c.id === want)
    detail.avatar = want
    detail.avatar_name = (ch && (ch.display_name || ch.name)) || want
  } else if (payload.action === 'buy') {
    const itemId = canonicalGearId(payload.item_id)
    const item = shopItems.find((it) => it.id === itemId)
    detail.item_id = itemId
    detail.item_name = (item && item.name) || itemId
    detail.price = item ? Number(item.price) || 0 : 0
    res = await staticPurchaseItem(itemId, botId, DECIDED_BY_AGENT, {
      equip: payload.equip === undefined ? true : Boolean(payload.equip),
      receiptId,
    })
  } else {
    const items = Array.isArray(payload.items) ? payload.items.map((id) => canonicalGearId(id)) : []
    detail.items = items
    detail.item_names = items.map((id) => {
      const it = shopItems.find((x) => x.id === id)
      return (it && it.name) || id
    })
    detail.theme = String(payload.theme || '')
    res = await staticRedecorate(botId, { theme: detail.theme, items, decidedBy: DECIDED_BY_AGENT, receiptId })
    if (res.ok) detail.summary = res.summary
  }

  const after = await staticGetBalance(botId)
  const gearAfter = await staticGetGear(botId)
  if (payload.action === 'buy') {
    const it = (gearAfter.items || []).find((x) => x.id === detail.item_id)
    detail.item_state = it ? it.lifecycle_state : ''
    detail.placed = Boolean(it && it.equipped)
  }

  if (!res || !res.ok) {
    return {
      ...base,
      ...detail,
      ok: false,
      status: 'failed',
      error: (res && res.error) || 'failed',
      reason: (res && res.reason) || 'The bakery could not apply this action.',
      balance: after.balance,
      actionKey: key,
      payload,
    }
  }

  const result = {
    ...base,
    ...detail,
    ok: true,
    status: 'completed',
    error: '',
    reason: '',
    prev_balance: before.balance,
    balance: after.balance,
    look_locked: Boolean(gearAfter.lookLocked),
  }
  record(result)
  return { ...result, alreadyClaimed: false, actionKey: key, payload }
}

/** List processed Bot Action keys (idempotency records). */
export function staticProcessedActionIds() {
  const doc = loadWardrobeState()
  return Array.isArray(doc.processed_action_ids) ? doc.processed_action_ids : Object.keys(doc.processed_actions || {})
}
