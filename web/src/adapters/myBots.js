// "Name your AI": stable, unique identities for default internet assistants
// (ChatGPT, Claude, Grok, ...). Stored only in this browser's localStorage.

const BOTS_KEY = 'llmcake.myBots.v1'
const ACTIVE_KEY = 'llmcake.myBots.active.v1'

export const AI_KINDS = [
  { kind: 'chatgpt', label: 'ChatGPT' },
  { kind: 'claude', label: 'Claude' },
  { kind: 'gemini', label: 'Gemini' },
  { kind: 'grok', label: 'Grok' },
  { kind: 'meta-ai', label: 'Meta AI' },
  { kind: 'copilot', label: 'Copilot' },
  { kind: 'other', label: 'Other' },
]

export function kindLabel(kind) {
  const hit = AI_KINDS.find((k) => k.kind === kind)
  return hit ? hit.label : 'AI'
}

function randomBase36(len) {
  const alphabet = '0123456789abcdefghijklmnopqrstuvwxyz'
  let out = ''
  const cryptoObj = globalThis.crypto
  if (cryptoObj && typeof cryptoObj.getRandomValues === 'function') {
    const bytes = new Uint8Array(len)
    cryptoObj.getRandomValues(bytes)
    for (let i = 0; i < len; i += 1) out += alphabet[bytes[i] % 36]
    return out
  }
  for (let i = 0; i < len; i += 1) out += alphabet[Math.floor(Math.random() * 36)]
  return out
}

export function generateBotId(kind, existing = []) {
  const taken = new Set(existing.map((b) => b.bot_id))
  let id
  do {
    id = kind + '-' + randomBase36(6)
  } while (taken.has(id))
  return id
}

/** "Jon" + ChatGPT -> "Jon's ChatGPT"; "Chris" -> "Chris' ChatGPT"; blank -> "ChatGPT". */
export function displayNameFor(kind, nickname) {
  const label = kindLabel(kind)
  const nick = String(nickname || '').trim().replace(/\s+/g, ' ')
  if (!nick) return label
  if (nick.toLowerCase().includes(label.toLowerCase())) return nick
  const possessive = /s$/i.test(nick) ? nick + "'" : nick + "'s"
  return possessive + ' ' + label
}

function readJson(key, fallback) {
  try {
    const raw = globalThis.localStorage && globalThis.localStorage.getItem(key)
    if (!raw) return fallback
    const parsed = JSON.parse(raw)
    return parsed == null ? fallback : parsed
  } catch {
    return fallback
  }
}

function writeJson(key, value) {
  try {
    if (globalThis.localStorage) globalThis.localStorage.setItem(key, JSON.stringify(value))
  } catch {
    // Storage unavailable; the list still works for this page view.
  }
}

export function loadMyBots() {
  const list = readJson(BOTS_KEY, [])
  if (!Array.isArray(list)) return []
  return list.filter((b) => b && typeof b.bot_id === 'string' && typeof b.bot_name === 'string')
}

export function saveMyBots(list) {
  writeJson(BOTS_KEY, list)
}

export function loadActiveBotId() {
  const v = readJson(ACTIVE_KEY, '')
  return typeof v === 'string' ? v : ''
}

export function saveActiveBotId(id) {
  writeJson(ACTIVE_KEY, String(id || ''))
}
