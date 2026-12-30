// llmcake public name filter, shared by the Cloudflare registry Worker
// (registry/src/index.js) and the web app (Name your AI, rename, publish).
//
// Word data: shared/name-wordlist.json, curated from the LDNOOBW English list
// (Shutterstock), CC-BY-4.0. See shared/NAME-FILTER-LICENSE.md.
//
// Matching strategy (avoids the Scunthorpe problem):
//  - Every listed word matches whole tokens only (tokens split on spaces,
//    dots, dashes, underscores and other separators), plus simple plurals.
//  - Only the short "substring" list of unambiguous long slurs matches inside
//    a longer token or across the separator-free form of the name.
//  - Obfuscation is undone first: NFKC, zero-width removal, diacritics,
//    Cyrillic/Greek lookalikes, leetspeak, runs of 3+ letters.

import wordlist from './name-wordlist.json' with { type: 'json' };

export const NAME_NOT_ALLOWED_MESSAGE = "That name isn't allowed on the public board. Try another name.";
export const MIN_DISPLAY_NAME_LEN = 2;
export const MAX_DISPLAY_NAME_LEN = 40;

const ZERO_WIDTH_RE = /[\u00AD\u034F\u061C\u115F\u1160\u17B4\u17B5\u180B-\u180F\u200B-\u200F\u202A-\u202E\u2060-\u206F\uFE00-\uFE0F\uFEFF\uFFF9-\uFFFB]/g;
const CONTROL_RE = /[\u0000-\u001F\u007F-\u009F]/;

// Cyrillic and Greek letters that look like Latin letters.
const HOMOGLYPHS = {
  '\u0430': 'a', '\u0435': 'e', '\u043E': 'o', '\u0440': 'p', '\u0441': 'c', '\u0443': 'y', '\u0445': 'x',
  '\u0456': 'i', '\u0458': 'j', '\u0455': 's', '\u04BB': 'h', '\u0501': 'd', '\u051B': 'q', '\u051D': 'w',
  '\u0432': 'b', '\u043A': 'k', '\u043C': 'm', '\u043D': 'h', '\u0442': 't', '\u0433': 'r', '\u043F': 'n',
  '\u04CF': 'l', '\u0261': 'g',
  '\u03B1': 'a', '\u03B2': 'b', '\u03B5': 'e', '\u03B9': 'i', '\u03BA': 'k', '\u03BD': 'v', '\u03BF': 'o',
  '\u03C1': 'p', '\u03C4': 't', '\u03C5': 'u', '\u03C7': 'x', '\u03B3': 'y', '\u03B7': 'n', '\u03BC': 'u',
  '\u03C2': 's',
};

const LEET = { '0': 'o', '3': 'e', '4': 'a', '5': 's', '7': 't', '@': 'a', '$': 's', '!': 'i', '|': 'l' };

function foldBase(raw) {
  let s = String(raw == null ? '' : raw);
  try { s = s.normalize('NFKC'); } catch { /* keep */ }
  s = s.replace(ZERO_WIDTH_RE, '');
  s = s.toLowerCase();
  try { s = s.normalize('NFD').replace(/\p{M}+/gu, ''); } catch { /* keep */ }
  let out = '';
  for (const ch of s) out += HOMOGLYPHS[ch] || ch;
  return out;
}

function leetFold(s, oneAs) {
  let out = '';
  for (const ch of s) {
    if (ch === '1') out += oneAs;
    else out += LEET[ch] || ch;
  }
  return out;
}

function collapseRuns(s) {
  return s.replace(/(.)\1{2,}/g, '$1');
}

function tokenize(s) {
  return s.split(/[^\p{L}\p{N}]+/u).filter(Boolean);
}

// Build the lookup sets once. Words are stored in their collapsed form too so
// "booooobs" and "boobs" meet in the middle.
const collapseWord = (w) => w.replace(/(.)\1+/g, '$1');

const WORD_SET = new Set();
const WORD_COLLAPSED = new Set();
for (const w of wordlist.words) {
  WORD_SET.add(w);
  WORD_COLLAPSED.add(collapseWord(w));
}
const SUBSTRINGS = wordlist.substring.slice();
const PHRASES = wordlist.phrases.map((p) => p.split(/[^a-z0-9]+/).filter(Boolean));

// Reserved impersonation names. Matched on the whole name (separator-free) or,
// for single words, on whole tokens. Assistant kinds such as chatgpt, claude,
// grok, gemini and copilot are deliberately not reserved.
const RESERVED_EXACT = [
  'admin', 'admins', 'administrator', 'administrators', 'official', 'moderator', 'moderators', 'mod', 'mods',
  'support', 'staff', 'system', 'root', 'owner', 'helpdesk', 'help desk', 'sysadmin', 'superuser',
  'llmcake team', 'llmcake staff', 'llmcake admin', 'llmcake official', 'llmcake support', 'llmcake mod',
  'llmcake moderator', 'the llmcake team', 'team llmcake',
  'fremen labs', 'fremenlabs', 'fremen labs team', 'fremen labs staff', 'mentat advisors',
  'anthropic', 'anthropic team', 'openai', 'openai team', 'xai', 'xai team', 'x.ai',
  'google', 'google team', 'microsoft', 'microsoft team', 'meta team',
];
const RESERVED_TOKEN_OK = new Set([
  'admin', 'admins', 'administrator', 'administrators', 'official', 'moderator', 'moderators', 'mod', 'mods',
  'support', 'staff', 'sysadmin', 'superuser', 'helpdesk',
]);
// A bot_id like "admin-x7k2m9" or "llmcake-team" is caught by token/exact checks.
const RESERVED_PREFIXES = ['llmcaketeam', 'llmcakestaff', 'llmcakeadmin', 'llmcakeofficial', 'llmcakesupport'];

const RESERVED_JOINED = new Set(RESERVED_EXACT.map((r) => foldBase(r).replace(/[^a-z0-9]+/g, '')));

function singulars(tok) {
  const out = [tok];
  if (tok.length > 3 && tok.endsWith('s')) out.push(tok.slice(0, -1));
  if (tok.length > 4 && tok.endsWith('es')) out.push(tok.slice(0, -2));
  return out;
}

function tokenBlocked(tok) {
  for (const t of singulars(tok)) {
    if (WORD_SET.has(t)) return true;
  }
  const c = collapseWord(tok);
  if (WORD_COLLAPSED.has(c)) return true;
  if (c.length > 3 && c.endsWith('s') && WORD_COLLAPSED.has(c.slice(0, -1))) return true;
  return false;
}

function phraseBlocked(tokens) {
  for (const phrase of PHRASES) {
    for (let i = 0; i + phrase.length <= tokens.length; i += 1) {
      let ok = true;
      for (let j = 0; j < phrase.length; j += 1) {
        if (tokens[i + j] !== phrase[j] && collapseWord(tokens[i + j]) !== collapseWord(phrase[j])) { ok = false; break; }
      }
      if (ok) return true;
    }
  }
  return false;
}

function substringBlocked(joined) {
  for (const s of SUBSTRINGS) {
    if (joined.includes(s)) return true;
    const c = collapseWord(s);
    if (c !== s && collapseWord(joined).includes(c)) return true;
  }
  return false;
}

function reservedBlocked(folded, tokens, joined) {
  if (RESERVED_JOINED.has(joined)) return true;
  for (const p of RESERVED_PREFIXES) if (joined.startsWith(p)) return true;
  for (const tok of tokens) {
    if (RESERVED_TOKEN_OK.has(tok)) return true;
  }
  // "llmcake" + "team" split across separators is covered by joined; also catch
  // "admin" spelled with separators between letters: "a d m i n".
  if (tokens.length > 1 && tokens.every((t) => t.length === 1) && RESERVED_JOINED.has(joined)) return true;
  void folded;
  return false;
}

function variantBlocked(folded) {
  const tokens = tokenize(folded);
  const joined = tokens.join('');
  if (reservedBlocked(folded, tokens, joined)) return 'reserved';
  for (const tok of tokens) if (tokenBlocked(tok)) return 'blocked-word';
  if (tokens.length > 1 && tokenBlocked(joined)) return 'blocked-word';
  // Single letters separated by spaces/dots: "f u c k" -> one joined token.
  if (phraseBlocked(tokens)) return 'blocked-phrase';
  if (substringBlocked(joined)) return 'blocked-word';
  for (const tok of tokens) if (substringBlocked(tok)) return 'blocked-word';
  return '';
}

/**
 * Check a public bot name or id.
 * Returns { ok: true } or { ok: false, reason }.
 * opts.kind: 'display_name' (length 2-40) or 'bot_id' (pattern checked elsewhere) or 'text'.
 */
export function checkPublicName(raw, opts = {}) {
  const kind = opts.kind || 'display_name';
  const value = String(raw == null ? '' : raw);
  if (CONTROL_RE.test(value) || /[\u200B-\u200F\u202A-\u202E\u2060-\u206F\uFEFF]/.test(value)) {
    return { ok: false, reason: 'control-characters' };
  }
  const trimmed = value.trim();
  if (kind === 'display_name') {
    const len = Array.from(trimmed).length;
    if (len < MIN_DISPLAY_NAME_LEN) return { ok: false, reason: 'too-short' };
    if (len > MAX_DISPLAY_NAME_LEN) return { ok: false, reason: 'too-long' };
  }
  if (!trimmed) return { ok: true };
  const base = foldBase(trimmed);
  const variants = new Set();
  for (const oneAs of ['i', 'l']) {
    const v = leetFold(base, oneAs);
    variants.add(v);
    variants.add(collapseRuns(v));
  }
  for (const v of variants) {
    const reason = variantBlocked(v);
    if (reason) return { ok: false, reason };
  }
  return { ok: true };
}

export function nameNotAllowedBody() {
  return { error: 'name_not_allowed', message: NAME_NOT_ALLOWED_MESSAGE };
}

