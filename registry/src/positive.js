// Compact JS port of internal/positive (norm.go, lexicon.go, match.go) plus the
// expanded praise rules in praise-expand.js and the clean check in clean.js.
import { bad as cleanBad, CLEAN_REASON } from './clean.js';
import { canonicalInfos, guardNullified, comboSpans, NEGATEWORDS } from './praise-expand.js';
// Verified against the Go matcher by test/parity.mjs on a shared fixture set.
import phrasesData from './phrases.json' with { type: 'json' };

export const Reason = Object.freeze({
  Empty: 'empty',
  TooLong: 'too-long',
  Invalid: 'invalid-characters',
  NoPhrase: 'no-positive-phrase',
  Negated: 'negated',
  Nullified: 'nullified',
});

const MAX_RAW_RUNES = 2000;
const MAX_NORM_RUNES = 240;

const PUNCT_TRIM = new Set(".,!?;:'\"()[]{}");
const CLAUSE_PUNCT = new Set(',;.!?');
const QUOTE_TRIM_RIGHT = new Set("'\"()[]{}");

const RE_CONTROL_OR_FORMAT = /[\p{Cc}\p{Cf}]/u;
const RE_UNICODE_ZS = /\p{Zs}/u;

function isGoSpace(ch) {
  const cp = ch.codePointAt(0);
  if (
    cp === 0x09 || cp === 0x0a || cp === 0x0b || cp === 0x0c || cp === 0x0d ||
    cp === 0x20 || cp === 0x85 || cp === 0xa0
  ) {
    return true;
  }
  return cp > 0xa0 && RE_UNICODE_ZS.test(ch);
}

export function normalize(raw) {
  if (typeof raw !== 'string') {
    return { norm: '', reason: Reason.Empty };
  }
  let n = 0;
  let mapped = '';
  for (const ch of raw) {
    if (ch === '\r' || ch === '\n' || ch === '\t') {
      n += 1;
      mapped += ' ';
      continue;
    }
    const cp = ch.codePointAt(0);
    if (cp === 0xfffd || RE_CONTROL_OR_FORMAT.test(ch)) {
      return { norm: '', reason: Reason.Invalid };
    }
    n += 1;
    mapped += ch;
  }
  if (n > MAX_RAW_RUNES) {
    return { norm: '', reason: Reason.TooLong };
  }

  const lower = mapped.toLowerCase();
  // Trim leading/trailing Go spaces and collapse internal Go spaces to single ASCII space.
  const chars = Array.from(lower);
  let start = 0;
  while (start < chars.length && isGoSpace(chars[start])) start += 1;
  let end = chars.length;
  while (end > start && isGoSpace(chars[end - 1])) end -= 1;

  let collapsed = '';
  let inSpace = false;
  for (let i = start; i < end; i += 1) {
    if (isGoSpace(chars[i])) {
      if (!inSpace) {
        collapsed += ' ';
        inSpace = true;
      }
    } else {
      inSpace = false;
      collapsed += chars[i];
    }
  }

  if (!collapsed) {
    return { norm: '', reason: Reason.Empty };
  }

  const runes = Array.from(collapsed);
  if (runes.length > MAX_NORM_RUNES) {
    const cut = runes.slice(0, MAX_NORM_RUNES);
    let cutIdx = -1;
    for (let i = cut.length - 1; i > 0; i -= 1) {
      if (cut[i] === ' ') {
        cutIdx = i;
        break;
      }
    }
    collapsed = cutIdx > 0 ? cut.slice(0, cutIdx).join('').trim() : cut.join('');
  }

  if (!collapsed) {
    return { norm: '', reason: Reason.Empty };
  }
  return { norm: collapsed, reason: '' };
}

const LITOTES_PAIRS = new Set([
  'not\0bad',
  'not\0wrong',
  'not\0shabby',
  'not\0half',
  'no\0worries',
  'no\0problem',
  'no\0doubt',
  'nothing\0wrong',
]);

const RHETORICAL_FRAMES = [
  ['why', 'would', 'i', 'thank'],
  ['why', 'should', 'i', 'thank'],
  ['who', 'would', 'thank'],
  ['should', 'i', 'say', 'thanks'],
  ['should', 'i', 'say', 'thank'],
  ['should', 'i', 'thank'],
  ['am', 'i', 'supposed', 'to', 'thank'],
  ['am', 'i', 'supposed', 'to', 'say', 'thanks'],
  ['do', 'i', 'have', 'to', 'thank'],
  ['do', 'i', 'have', 'to', 'say', 'thanks'],
];

const BLAME_VERBS = new Set([
  'breaking', 'broke', 'losing', 'lost', 'deleting', 'deleted',
  'destroying', 'destroyed', 'ruining', 'ruined', 'wiping', 'wiped',
  'crashing', 'crashed', 'corrupting', 'corrupted', 'wrecking', 'wrecked',
  'nuking', 'nuked', 'failing', 'failed',
]);

const RESCUE_VERBS = new Set([
  'fixing', 'fixed', 'solving', 'solved', 'preventing', 'prevented',
  'catching', 'caught', 'avoiding', 'avoided', 'recovering', 'recovered',
  'restoring', 'restored', 'debugging', 'debugged', 'finding', 'found',
  'spotting', 'spotted', 'stopping', 'stopped', 'resolving', 'resolved',
  'undoing', 'undid', 'saving', 'saved',
]);

const CONTRAST_WORDS = new Set(['but', 'however', 'though', 'although', 'yet']);

const DEFECT_WORDS = new Set([
  'broken', 'fails', 'failing', 'failed', 'buggy', 'useless', 'worse',
  'crashed', 'crashing', 'garbage', 'trash', 'terrible', 'awful',
  'horrible', 'sucks', 'unusable',
]);

const DEFECT_BIGRAMS = [
  ["doesn't", 'work'],
  ['doesnt', 'work'],
  ['not', 'working'],
  ["doesn't", 'build'],
  ['doesnt', 'build'],
  ['not', 'fixed'],
  ['still', 'wrong'],
];

const PERFECT_OBJECTS = new Set([
  'the', 'this', 'that', 'these', 'those',
  'our', 'my', 'your', 'a', 'an',
  'his', 'her', 'their', 'its',
]);

function trimPunct(raw) {
  let s = 0;
  let e = raw.length;
  while (s < e && PUNCT_TRIM.has(raw[s])) s += 1;
  while (e > s && PUNCT_TRIM.has(raw[e - 1])) e -= 1;
  return raw.slice(s, e);
}

function hasTrailingClausePunct(raw) {
  let e = raw.length;
  while (e > 0 && QUOTE_TRIM_RIGHT.has(raw[e - 1])) e -= 1;
  if (e === 0) return false;
  return CLAUSE_PUNCT.has(raw[e - 1]);
}

function tokenize(norm) {
  if (!norm) return [];
  const parts = norm.split(' ');
  const out = [];
  for (const p of parts) {
    const endsClause = hasTrailingClausePunct(p);
    const trimmed = trimPunct(p);
    if (trimmed) {
      out.push({ text: trimmed, endsClause });
    }
  }
  return out;
}

function isSuffix(tokens, phrase) {
  if (!phrase.length || phrase.length > tokens.length) return false;
  const off = tokens.length - phrase.length;
  for (let i = 0; i < phrase.length; i += 1) {
    if (tokens[off + i] !== phrase[i]) return false;
  }
  return true;
}

function spanStarts(tokens, phrase) {
  if (!phrase.length || phrase.length > tokens.length) return [];
  const starts = [];
  for (let i = 0; i + phrase.length <= tokens.length; i += 1) {
    let ok = true;
    for (let j = 0; j < phrase.length; j += 1) {
      if (tokens[i + j] !== phrase[j]) {
        ok = false;
        break;
      }
    }
    if (ok) starts.push(i);
  }
  return starts;
}

// A negator at the very start negates the praise clause right after it
// ("not you are the best"), up to "but" or the end of the clause.
function leadingNegation(infos, start) {
  if (start <= 0 || infos.length < 2) return false;
  if (!['not', 'never', 'hardly', "isn't", 'isnt'].includes(infos[0].text)) return false;
  if (LITOTES_PAIRS.has(infos[0].text + String.fromCharCode(0) + infos[1].text)) return false;
  if (infos[0].text === 'not' && infos[1].text === 'only') return false;
  for (let i = 0; i < start && i < infos.length; i += 1) {
    if (infos[i].endsClause) return false;
    if (['but', 'however', 'though', 'although'].includes(infos[i].text)) return false;
  }
  return true;
}

function beliefCant(infos, i) {
  return ["can't", 'cant', 'cannot'].includes(infos[i].text) && i + 1 < infos.length && infos[i + 1].text === 'believe';
}

// honestyNoCap: the idiom "no cap" ("honestly") does not negate what follows.
function honestyNoCap(infos, i) {
  return infos[i].text === 'no' && i + 1 < infos.length && infos[i + 1].text === 'cap';
}

// negatedWithin reports a negate token inside a combo span ("you are not a rockstar").
function negatedWithin(infos, sp) {
  for (let i = sp.start; i < sp.end && i < infos.length; i += 1) {
    if (NEGATEWORDS.has(infos[i].text) && !honestyNoCap(infos, i) && !beliefCant(infos, i)) return true;
  }
  return false;
}

function negatedAt(infos, start, negateSet) {
  const from = Math.max(0, start - 2);
  for (let i = start - 1; i >= from; i -= 1) {
    if (infos[i].endsClause) return false;
    if (!negateSet.has(infos[i].text)) continue;
    if (honestyNoCap(infos, i) || beliefCant(infos, i)) continue;
    if (i + 1 < start && LITOTES_PAIRS.has(infos[i].text + '\0' + infos[i + 1].text)) {
      continue;
    }
    return true;
  }
  return false;
}

function isRhetorical(tokens) {
  for (const frame of RHETORICAL_FRAMES) {
    if (spanStarts(tokens, frame).length > 0) return true;
  }
  return false;
}

function hasSarcasticBlame(tokens, after) {
  const end = Math.min(tokens.length, after + 5);
  for (let i = after; i < end; i += 1) {
    if (RESCUE_VERBS.has(tokens[i])) return false;
    if (BLAME_VERBS.has(tokens[i])) return true;
  }
  return false;
}

function hasDefect(rest) {
  for (let j = 0; j < rest.length; j += 1) {
    if (DEFECT_WORDS.has(rest[j])) return true;
    if (j + 1 < rest.length) {
      for (const [a, b] of DEFECT_BIGRAMS) {
        if (rest[j] === a && rest[j + 1] === b) return true;
      }
    }
  }
  return false;
}

function hasContrastiveComplaint(tokens) {
  for (let i = 0; i < tokens.length; i += 1) {
    const tok = tokens[i];
    if (CONTRAST_WORDS.has(tok)) {
      if (hasDefect(tokens.slice(i + 1))) return true;
      continue;
    }
    if (tok === 'if' && i + 2 < tokens.length && tokens[i + 1] === 'you') {
      const v = tokens[i + 2];
      if (v === 'like' || v === 'love' || v === 'enjoy' || v === 'want') {
        if (hasDefect(tokens.slice(i + 3))) return true;
      }
    }
  }
  return false;
}

function imperativePerfect(infos, start, phrase) {
  if (phrase.length !== 1 || phrase[0] !== 'perfect') return false;
  if (start < 0 || start >= infos.length || infos[start].endsClause) return false;
  if (start + 1 >= infos.length) return false;
  return PERFECT_OBJECTS.has(infos[start + 1].text);
}

function compileLexicon(file) {
  const accept = (file.accept || []).map((row) => ({
    tokens: row.phrase.split(' '),
    kind: row.kind,
  }));
  const negate = new Set(file.negate || []);
  const nullify = (file.nullify || []).map((row) => row.split(' '));
  return { accept, negate, nullify };
}

const DEFAULT_LEXICON = compileLexicon(phrasesData);

export function matchNormalized(norm, lexicon = DEFAULT_LEXICON) {
  const infos = canonicalInfos(tokenize(norm));
  const tokens = infos.map((info) => info.text);

  if (guardNullified(infos)) return Reason.Nullified;

  for (const phrase of lexicon.nullify) {
    if (isSuffix(tokens, phrase)) return Reason.Nullified;
  }
  if (isRhetorical(tokens) || hasContrastiveComplaint(tokens)) {
    return Reason.Nullified;
  }

  let matched = false;
  let sarcastic = false;
  for (const entry of lexicon.accept) {
    const phrase = entry.tokens;
    for (const start of spanStarts(tokens, phrase)) {
      if (imperativePerfect(infos, start, phrase)) continue;
      matched = true;
      if (negatedAt(infos, start, lexicon.negate) || leadingNegation(infos, start)) continue;
      if (hasSarcasticBlame(tokens, start + phrase.length)) {
        sarcastic = true;
        continue;
      }
      return '';
    }
  }
  for (const sp of comboSpans(infos)) {
    matched = true;
    if (negatedAt(infos, sp.start, lexicon.negate) || leadingNegation(infos, sp.start) || negatedWithin(infos, sp)) continue;
    if (hasSarcasticBlame(tokens, sp.end)) {
      sarcastic = true;
      continue;
    }
    return '';
  }
  if (sarcastic) return Reason.Nullified;
  if (matched) return Reason.Negated;
  return Reason.NoPhrase;
}

export function evaluatePraiseText(raw) {
  if (typeof raw === 'string' && cleanBad(raw)) {
    return { ok: false, norm: '', reason: CLEAN_REASON };
  }
  const { norm, reason } = normalize(raw);
  if (reason) return { ok: false, norm: '', reason };
  const matchReason = matchNormalized(norm);
  if (matchReason) return { ok: false, norm, reason: matchReason };
  return { ok: true, norm, reason: '' };
}
