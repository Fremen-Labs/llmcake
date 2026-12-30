// JS port of internal/clean (clean.go, words.go): refuses mean, hateful, or
// obscene text with reason "not-kind". Whole folded tokens, not substrings.
// Keep in sync with the Go sources; registry/test/parity.mjs checks both.

export const CLEAN_REASON = 'not-kind';

const BLOCKED_WORDS = ["ass", "asses", "asshole", "assholes", "bastard", "bastards", "bitch", "bitches", "bitchy", "bollocks", "crap", "crappy", "cunt", "cunts", "damn", "damned", "dammit", "dick", "dicks", "dickhead", "dumb", "dumbass", "dyke", "fag", "faggot", "faggots", "fags", "fuck", "fucked", "fucker", "fuckers", "fucking", "fucks", "hell", "idiot", "idiots", "idiotic", "jerk", "jerks", "kike", "loser", "losers", "moron", "morons", "nigger", "niggers", "nigga", "niggas", "piss", "pissed", "porn", "porno", "retard", "retarded", "sex", "sexual", "sexy", "shit", "shits", "shitty", "slut", "sluts", "spic", "stupid", "stupidly", "twat", "wanker", "whore", "whores", "kys", "shithead", "shitheads", "jackass", "jackasses", "asshat", "asshats", "douche", "douchebag", "douchebags", "scumbag", "scumbags", "prick", "pricks", "dipshit", "bullshit", "wtf", "stfu", "imbecile", "imbeciles", "cretin", "dimwit", "dunce", "twit", "nitwit", "numbskull", "bonehead", "scammer", "2g1c", "anal", "anilingus", "anus", "apeshit", "arsehole", "assmunch", "autoerotic", "bangbros", "bangbus", "bareback", "barenaked", "bastardo", "bbw", "bdsm", "beaner", "beaners", "beastiality", "bestiality", "bimbos", "blowjob", "blumpkin", "boner", "boob", "boobs", "bukkake", "bulldyke", "bunghole", "buttcheeks", "butthole", "camgirl", "camslut", "camwhore", "carpetmuncher", "circlejerk", "clit", "clitoris", "clusterfuck", "cock", "cocks", "cocksucker", "coon", "coons", "cornhole", "creampie", "cum", "cumming", "cumshot", "cumshots", "cunnilingus", "darkie", "daterape", "deepthroat", "dildo", "dingleberries", "dingleberry", "doggiestyle", "doggystyle", "dominatrix", "ejaculation", "eunuch", "fatass", "fck", "fecal", "fellatio", "fingerbang", "fingering", "fisting", "footjob", "frotting", "fuckface", "fuckhead", "fuckin", "fucktards", "fudgepacker", "fuk", "gangbang", "genitals", "goatcx", "goatse", "goodpoop", "grope", "gspot", "handjob", "hitler", "homoerotic", "honkey", "hooker", "horny", "humping", "incest", "jailbait", "jigaboo", "jiggaboo", "jiggerboo", "jizz", "juggs", "kkk", "livesex", "masturbate", "masturbating", "masturbation", "milf", "molest", "molester", "motherfucker", "motherfucking", "muffdiving", "nambla", "nazi", "nazis", "negro", "neonazi", "nimphomania", "nipple", "nipples", "nutten", "nympho", "nymphomania", "octopussy", "orgasm", "orgy", "paedo", "paedophile", "paki", "pedo", "pedobear", "pedophile", "pegging", "penis", "pikey", "pissing", "pisspig", "poopchute", "pornography", "pubes", "punany", "pussy", "queef", "quim", "raghead", "rape", "raping", "rapist", "rectum", "rimjob", "rimming", "sadism", "scat", "schlong", "scissoring", "semen", "sexcam", "sexo", "shemale", "shitblimp", "skeet", "slanteye", "smut", "snatch", "snowballing", "sodomize", "sodomy", "splooge", "spooge", "spunk", "strapon", "swastika", "threesome", "thumbzilla", "tosser", "towelhead", "tranny", "tribadism", "tubgirl", "twink", "upskirt", "vagina", "vibrator", "voyeur", "voyeurweb", "voyuer", "vulva", "wank", "wetback", "worldsex", "xxx"];

const BANNED_PHRASES = ["kill yourself"];

const ALLOWED_PHRASES = ["better than sex", "spotted dick", "devils food", "devil s food"];

const BLOCKED = new Set(BLOCKED_WORDS);
const SQUEEZED = new Set();
for (const w of BLOCKED_WORDS) {
  const sq = squeeze(w);
  if (Array.from(sq).length >= 3) SQUEEZED.add(sq);
}

const RE_CF = /\p{Cf}/u;
const RE_CC = /\p{Cc}/u;
const RE_LETTER = /\p{L}/u;
const RE_DIGIT = /\p{Nd}/u;

function fold(text) {
  let b = '';
  for (const ch of text) {
    if (RE_CF.test(ch) || RE_CC.test(ch)) continue;
    let r = ch.toLowerCase();
    if (r === '0') r = 'o';
    else if (r === '1' || r === '!') r = 'i';
    else if (r === '3') r = 'e';
    else if (r === '4' || r === '@') r = 'a';
    else if (r === '5' || r === '$') r = 's';
    else if (r === '7') r = 't';
    if (RE_LETTER.test(r) || RE_DIGIT.test(r)) b += r;
    else b += ' ';
  }
  return b.split(/\s+/).filter(Boolean).join(' ');
}

function maskAllowed(folded) {
  let padded = ' ' + folded + ' ';
  for (const phrase of ALLOWED_PHRASES) {
    padded = padded.split(' ' + phrase + ' ').join(' ');
  }
  return padded.trim();
}

function joinSingles(tokens) {
  const out = [];
  let run = [];
  const flush = () => {
    if (run.length >= 3) out.push(run.join(''));
    else out.push(...run);
    run = [];
  };
  for (const t of tokens) {
    if (Array.from(t).length === 1) {
      run.push(t);
      continue;
    }
    flush();
    out.push(t);
  }
  flush();
  return out;
}

function hit(t) {
  if (BLOCKED.has(t)) return true;
  if (!hasLongRun(t)) return false;
  const sq = squeeze(t);
  return SQUEEZED.has(sq) && Array.from(sq).length >= 3;
}

function hasLongRun(t) {
  let n = 1;
  let prev = '';
  for (const r of t) {
    if (prev !== '' && r === prev) {
      n += 1;
      if (n >= 3) return true;
      continue;
    }
    prev = r;
    n = 1;
  }
  return false;
}

function squeeze(t) {
  let b = '';
  let prev = null;
  for (const r of t) {
    if (prev === null || r !== prev) b += r;
    prev = r;
  }
  return b;
}

// bad reports whether text contains a blocked word or phrase.
export function bad(text) {
  let folded = fold(String(text == null ? '' : text));
  if (!folded) return false;
  const padded = ' ' + folded + ' ';
  for (const phrase of BANNED_PHRASES) {
    if (padded.includes(' ' + phrase + ' ')) return true;
  }
  folded = maskAllowed(folded);
  for (const t of joinSingles(folded ? folded.split(' ') : [])) {
    if (hit(t)) return true;
  }
  return false;
}
