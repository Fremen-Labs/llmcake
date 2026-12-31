// Authentication, authorization, and HMAC-SHA256 signed claim tokens for LLM Cake REST API.
import { extractBearerToken, extractOwnerKey, sha256Hex, timingSafeEqualStr } from './validation.js';

function b64urlEncodeBytes(bytes) {
  let bin = '';
  for (let i = 0; i < bytes.length; i += 1) {
    bin += String.fromCharCode(bytes[i]);
  }
  return btoa(bin).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}

function b64urlDecodeBytes(str) {
  const padded = str.replace(/-/g, '+').replace(/_/g, '/') + '='.repeat((4 - (str.length % 4)) % 4);
  const bin = atob(padded);
  const bytes = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i += 1) {
    bytes[i] = bin.charCodeAt(i);
  }
  return bytes;
}

async function importHmacKey(secret) {
  const keyData = new TextEncoder().encode(String(secret));
  return crypto.subtle.importKey(
    'raw',
    keyData,
    { name: 'HMAC', hash: 'SHA-256' },
    false,
    ['sign', 'verify'],
  );
}

/**
 * Mint a short-lived HMAC-SHA256 signed claim token.
 * Format: v1.<base64url(payloadJson)>.<base64url(signature)>
 */
export async function signClaimToken(secret, { bot_id, claim_id = '', ttlSec = 600, nowMs = Date.now() }) {
  if (!secret || typeof secret !== 'string' || secret.length < 16) {
    throw new Error('CLAIM_SIGNING_SECRET is not configured.');
  }
  const iat = Math.floor(nowMs / 1000);
  const exp = iat + Math.max(30, Math.min(3600, Math.floor(ttlSec)));
  const payload = { bot_id, iat, exp };
  if (claim_id) payload.claim_id = claim_id;

  const payloadB64 = b64urlEncodeBytes(new TextEncoder().encode(JSON.stringify(payload)));
  const signingInput = `v1.${payloadB64}`;
  const key = await importHmacKey(secret);
  const sigBuf = await crypto.subtle.sign('HMAC', key, new TextEncoder().encode(signingInput));
  const sigB64 = b64urlEncodeBytes(new Uint8Array(sigBuf));
  return { token: `${signingInput}.${sigB64}`, payload };
}

/**
 * Verify a short-lived HMAC-SHA256 signed claim token.
 * Checks signature, expiration, bot_id binding, and optional claim_id binding.
 */
export async function verifyClaimToken(secret, token, { bot_id, claim_id = '', nowMs = Date.now() }) {
  if (!secret || typeof secret !== 'string' || secret.length < 16) {
    return { ok: false, reason: 'claim-signing-unconfigured', error: 'Claim token signing is not configured on the server.' };
  }
  if (typeof token !== 'string' || !token.trim()) {
    return { ok: false, reason: 'missing-claim-token', error: 'Missing claim_token.' };
  }
  const parts = token.trim().split('.');
  if (parts.length !== 3 || parts[0] !== 'v1') {
    return { ok: false, reason: 'malformed-claim-token', error: 'Malformed claim_token.' };
  }
  const [, payloadB64, sigB64] = parts;
  let payload;
  let sigBytes;
  try {
    const payloadStr = new TextDecoder().decode(b64urlDecodeBytes(payloadB64));
    payload = JSON.parse(payloadStr);
    sigBytes = b64urlDecodeBytes(sigB64);
  } catch {
    return { ok: false, reason: 'malformed-claim-token', error: 'Invalid claim_token encoding.' };
  }
  if (!payload || typeof payload !== 'object') {
    return { ok: false, reason: 'malformed-claim-token', error: 'Invalid claim_token payload.' };
  }

  const key = await importHmacKey(secret);
  const signingInput = `v1.${payloadB64}`;
  const validSig = await crypto.subtle.verify('HMAC', key, sigBytes, new TextEncoder().encode(signingInput));
  if (!validSig) {
    return { ok: false, reason: 'invalid-claim-token', error: 'Invalid claim_token signature.' };
  }

  const nowSec = Math.floor(nowMs / 1000);
  if (!Number.isFinite(payload.exp) || payload.exp < nowSec) {
    return { ok: false, reason: 'expired-claim-token', error: 'Claim token has expired.' };
  }
  if (payload.bot_id !== bot_id) {
    return { ok: false, reason: 'claim-token-bot-mismatch', error: 'Claim token does not match bot_id.' };
  }
  if (payload.claim_id && claim_id && payload.claim_id !== claim_id) {
    return { ok: false, reason: 'claim-token-id-mismatch', error: 'Claim token does not match claim_id.' };
  }

  return { ok: true, payload };
}

export function hasValidAgentApiKey(request, env) {
  const configured = typeof env?.API_KEY === 'string' ? env.API_KEY.trim() : '';
  if (!configured) return false;
  const bearer = extractBearerToken(request);
  if (!bearer) return false;
  return timingSafeEqualStr(bearer, configured);
}

export async function hasValidOwnerKeyForBot(request, botRow) {
  const ownerKey = extractOwnerKey(request);
  if (!ownerKey || !botRow?.owner_key_hash) return false;
  const hash = await sha256Hex('owner:' + ownerKey);
  return timingSafeEqualStr(hash, botRow.owner_key_hash);
}

/**
 * Determine actor ('human' or 'agent') strictly from authenticated credentials.
 * Never trusts body.actor.
 */
export async function authenticateActor(request, env, botRow) {
  const ownerKey = extractOwnerKey(request);
  if (ownerKey) {
    const hash = await sha256Hex('owner:' + ownerKey);
    if (botRow?.owner_key_hash && timingSafeEqualStr(hash, botRow.owner_key_hash)) {
      return { ok: true, actor: 'human' };
    }
    return { ok: false, status: 403, reason: 'invalid-owner-key', error: 'Invalid X-Owner-Key for this bot.' };
  }

  const bearer = extractBearerToken(request);
  if (bearer) {
    if (hasValidAgentApiKey(request, env)) {
      return { ok: true, actor: 'agent' };
    }
    return { ok: false, status: 401, reason: 'invalid-api-key', error: 'Invalid API key.' };
  }

  return {
    ok: false,
    status: 401,
    reason: 'unauthorized',
    error: 'Authentication required. Provide X-Owner-Key (human owner) or Authorization: Bearer <API_KEY> (AI agent).',
  };
}

/**
 * Strictly enforce owner-level authentication for human-only controls (mode, room_locked).
 * Rejects agent API keys with 403.
 */
export async function authenticateOwnerOnly(request, env, botRow) {
  const ownerKey = extractOwnerKey(request);
  if (ownerKey) {
    const hash = await sha256Hex('owner:' + ownerKey);
    if (botRow?.owner_key_hash && timingSafeEqualStr(hash, botRow.owner_key_hash)) {
      return { ok: true, actor: 'human' };
    }
    return { ok: false, status: 403, reason: 'invalid-owner-key', error: 'Invalid X-Owner-Key for this bot.' };
  }

  const bearer = extractBearerToken(request);
  if (bearer && hasValidAgentApiKey(request, env)) {
    return {
      ok: false,
      status: 403,
      reason: 'owner-auth-required',
      error: 'AI agent API keys cannot modify human control settings. Owner authentication (X-Owner-Key) is required.',
    };
  }

  return {
    ok: false,
    status: 401,
    reason: 'unauthorized',
    error: 'Owner authentication (X-Owner-Key) is required for this endpoint.',
  };
}
