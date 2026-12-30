// Strict input validation, size caps, hashing, and CORS policy for llmcake-registry.

const ALLOWED_ORIGINS = new Set([
  'https://fremen-labs.github.io',
]);

const LOCALHOST_RE = /^http:\/\/(localhost|127\.0\.0\.1)(:\d{1,5})?$/;

export const MAX_BODY_BYTES = 16 * 1024;
export const MAX_BOT_ID_LEN = 64;
export const MAX_DISPLAY_NAME_LEN = 80;
export const MAX_ASSISTANT_KIND_LEN = 32;
export const MAX_AVATAR_CONFIG_BYTES = 4096;
export const MAX_CAKE_ID_LEN = 80;
export const MAX_CAKE_NAME_LEN = 120;
export const MAX_OWNER_KEY_LEN = 128;
export const MIN_OWNER_KEY_LEN = 16;

const VALID_SIZES = new Set(['sliver', 'slice', 'slab']);
const VALID_KINDS = new Set([
  'chatgpt', 'claude', 'gemini', 'grok', 'meta', 'copilot', 'cursor', 'local', 'custom',
]);
const BOT_ID_RE = /^[a-z0-9][a-z0-9_-]{0,63}$/;

export function isOriginAllowed(origin) {
  if (!origin || typeof origin !== 'string') return false;
  if (ALLOWED_ORIGINS.has(origin)) return true;
  if (LOCALHOST_RE.test(origin)) return true;
  return false;
}

export function corsHeaders(origin) {
  const headers = {
    'Vary': 'Origin',
  };
  if (isOriginAllowed(origin)) {
    headers['Access-Control-Allow-Origin'] = origin;
    headers['Access-Control-Allow-Methods'] = 'GET, POST, DELETE, OPTIONS';
    headers['Access-Control-Allow-Headers'] = 'Content-Type, X-Owner-Key';
    headers['Access-Control-Max-Age'] = '86400';
  }
  return headers;
}

export function jsonResponse(body, status = 200, origin = '', extraHeaders = {}) {
  return new Response(JSON.stringify(body), {
    status,
    headers: {
      'Content-Type': 'application/json; charset=utf-8',
      'Cache-Control': 'no-store',
      ...corsHeaders(origin),
      ...extraHeaders,
    },
  });
}

export async function readJsonBody(request) {
  const contentLength = request.headers.get('content-length');
  if (contentLength && Number(contentLength) > MAX_BODY_BYTES) {
    return { ok: false, status: 413, error: 'Request body too large.' };
  }
  const text = await request.text();
  if (new TextEncoder().encode(text).length > MAX_BODY_BYTES) {
    return { ok: false, status: 413, error: 'Request body too large.' };
  }
  if (!text.trim()) {
    return { ok: false, status: 400, error: 'Empty request body.' };
  }
  try {
    const data = JSON.parse(text);
    if (!data || typeof data !== 'object' || Array.isArray(data)) {
      return { ok: false, status: 400, error: 'JSON body must be an object.' };
    }
    return { ok: true, data };
  } catch {
    return { ok: false, status: 400, error: 'Invalid JSON.' };
  }
}

export async function sha256Hex(str) {
  const bytes = new TextEncoder().encode(String(str));
  const digest = await crypto.subtle.digest('SHA-256', bytes);
  const arr = new Uint8Array(digest);
  let hex = '';
  for (let i = 0; i < arr.length; i += 1) {
    hex += arr[i].toString(16).padStart(2, '0');
  }
  return hex;
}

export function sanitizeBotId(raw) {
  if (typeof raw !== 'string') return '';
  const cleaned = raw.trim().toLowerCase();
  if (!cleaned || cleaned.length > MAX_BOT_ID_LEN) return '';
  if (!BOT_ID_RE.test(cleaned)) return '';
  return cleaned;
}

export function sanitizeDisplayName(raw, fallback = '') {
  const s = typeof raw === 'string' ? raw.trim().replace(/[\r\n\t]+/g, ' ') : '';
  const val = (s || fallback).slice(0, MAX_DISPLAY_NAME_LEN).trim();
  return val;
}

export function sanitizeAssistantKind(raw) {
  if (typeof raw !== 'string') return 'custom';
  const cleaned = raw.trim().toLowerCase().slice(0, MAX_ASSISTANT_KIND_LEN);
  return VALID_KINDS.has(cleaned) ? cleaned : 'custom';
}

export function sanitizeAvatarConfig(raw) {
  if (!raw || typeof raw !== 'object' || Array.isArray(raw)) {
    return '{}';
  }
  const clean = {};
  if (typeof raw.style === 'string' && raw.style.trim()) {
    clean.style = raw.style.trim().slice(0, 40);
  }
  if (typeof raw.character === 'string' && raw.character.trim()) {
    clean.character = raw.character.trim().slice(0, 64);
  }
  if (typeof raw.stage === 'string' && raw.stage.trim()) {
    clean.stage = raw.stage.trim().slice(0, 64);
  }
  if (raw.equipped_items && typeof raw.equipped_items === 'object' && !Array.isArray(raw.equipped_items)) {
    const eq = {};
    for (const [k, v] of Object.entries(raw.equipped_items)) {
      if (typeof k === 'string' && k.length <= 32 && typeof v === 'string' && v.length <= 80) {
        eq[k] = v;
      }
    }
    clean.equipped_items = eq;
  }
  const json = JSON.stringify(clean);
  if (new TextEncoder().encode(json).length > MAX_AVATAR_CONFIG_BYTES) {
    return '{}';
  }
  return json;
}

export function sanitizeSize(raw) {
  const s = typeof raw === 'string' ? raw.trim().toLowerCase() : '';
  return VALID_SIZES.has(s) ? s : 'slice';
}

export function extractOwnerKey(request, body = null) {
  const fromHeader = request.headers.get('X-Owner-Key');
  const fromBody = body && typeof body.owner_key === 'string' ? body.owner_key : '';
  const key = (fromHeader || fromBody || '').trim();
  if (key.length < MIN_OWNER_KEY_LEN || key.length > MAX_OWNER_KEY_LEN) {
    return '';
  }
  return key;
}

export function clampLimit(raw, defaultVal = 50, maxVal = 100) {
  const n = Number(raw);
  if (!Number.isFinite(n) || n <= 0) return defaultVal;
  return Math.min(maxVal, Math.floor(n));
}

export function clientIp(request) {
  return (
    request.headers.get('CF-Connecting-IP') ||
    request.headers.get('X-Forwarded-For')?.split(',')[0]?.trim() ||
    '127.0.0.1'
  );
}
