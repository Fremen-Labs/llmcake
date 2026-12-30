// JS port of internal/positive/expand.go, combo.go and guard.go (expanded praise).
// Generated vocabulary is copied from the Go sources; keep both in sync.
// Parity is checked by registry/test/parity.mjs.

const S = (s) => new Set(s.split(' ').filter(Boolean));

const STRONGADJ = S('great excellent amazing awesome fantastic brilliant wonderful superb outstanding incredible phenomenal magnificent marvelous marvellous splendid terrific fabulous stellar exceptional remarkable extraordinary impressive perfect flawless beautiful gorgeous lovely legendary epic glorious spectacular sensational stupendous tremendous masterful elegant seamless polished impeccable immaculate pristine exquisite sublime delightful admirable smashing nifty splendiferous fantabulous breathtaking unreal fab grand divine heavenly majestic top-notch topnotch first-rate first-class world-class mind-blowing mindblowing jaw-dropping awe-inspiring beautiful bravo perfect ace lovely sweet legendary');

const MILDADJ = S('good cool nice solid fine neat decent slick clean sharp smooth clever smart helpful useful handy clear tidy snazzy crisp fresh');

const SLANGADJ = S('sick fire lit dope killer dank goated cracked based rad tubular groovy bussin poggers savage filthy clutch tight badass kickass');

const INTENSIFIERS = S('so very really super extremely incredibly absolutely truly totally quite pretty ultra mega insanely ridiculously remarkably exceptionally especially particularly amazingly mighty real seriously genuinely honestly simply wicked crazy mad hella proper too');

const IDENTITYNOUNS = S('rockstar rockstars rock-star legend legends genius geniuses wizard wizards hero heroes star superstar superstars beast mvp gem lifesaver life-saver champion champ goat ace pro master maestro icon boss king queen treasure angel saint magician ninja guru expert whiz wiz prodigy machine all-star allstar winner marvel wonder star heroine virtuoso brainiac einstein sheriff');

const IDENTITYSTANDALONE = S('rockstar legend genius superstar mvp goat goated champ champion lifesaver');

const PRAISEEMOJI = S('🎉 🙌 🔥 ❤ 👏 💯 ⭐ 🚀 ✨ 🥳 🎊 👍 💪 🏆 😍 🤩 💖 💕 💗 💙 💚 💛 🧡 💜 🥰 😘 😎 🎂 🍰 ✅ 🌟 💫 🫶 😻 🤗 😀 😃 😄 😁 😊 👌 🥇 🎈 🍾 🥂 🤟 💓 💞 💘 💝 ♥ 🙏 💐 🌹 ⚡ 🌈 🦄 💃 🕺 🎶 🌸 😋 🙂');

const GRATITUDEWORDS = S('gracias merci danke obrigado obrigada arigato arigatou grazie dankjewel tack kiitos spasibo shukran dhanyavad dhanyavaad xiexie mahalo salamat dziekuje dzieki hvala gamsahamnida kamusta tysm tyvm tyty thanx thnx tnx thankies props shoutout');

const CELEBRATIONWORDS = S('woohoo wohoo woo yay hooray hurray hurrah huzzah yippee yahoo woot whoopee eureka bravo encore');

const FOREIGNPRAISE = S('genial estupendo excelente perfecto fantastico fantástico magnifico magnífico maravillo maravilloso bellissimo benissimo bravissimo wunderbar wunderbare fantastisch superbe magnifique parfait formidable fantastique génial ótimo otimo incrível incrivel perfeito maravilhoso sugoi subarashii kudos');

const SUBJECTS = S('you u ya ye thou');

const COPULAS = S('are r re were was is be been remain rock');

const ARTICLES = S('a an the one such');

const IDENTITYMODS = S('absolute total real true complete proper actual certified utter bona-fide bonafide genuine pure living regular straight damn freaking bloody goddamn flippin flipping friggin bloomin');

const LEXICONSTRONG = S('awesome amazing perfect wonderful brilliant lovely beautiful marvelous sweet legendary excellent great nice fantastic superb outstanding terrific impressive stellar incredible phenomenal splendid solid');

const FILLERWORDS = S('oh wow hey yo ok okay well so and yes yeah yep omg lol haha hehe man dude buddy mate pal friend bro team folks guys everyone all there again bot dear my you u just really very indeed truly absolutely totally please now then also too ah ahh ooh yay ha right alright nice cool great awesome thanks thank');

const SARCASMMARKERS = S('/s \\s jk j/k kidding sarcasm sarcastic not! /sarcasm #sarcasm s/');

const COMPLAINTOPENERS = S('oh ugh meh sigh sighs whatever sure yeah yea k kk fine mhm hmm welp yay wow');

const DEFECTNOUNS = S('bug bugs error errors regression regressions crash crashes issue issues problem problems failure failures mess disaster mistake mistakes delay outage downtime glitch glitches typo typos broken fail');

const COMPLAINTWORDS = S('broken fails failing failed fail buggy useless worse worst crashed crashing crash garbage trash terrible awful horrible sucks suck unusable wrong bug bugs error errors regression regressions broke ruined messed slow ugly annoying bad poor disappointing disappointed missing lost deleted stuck hangs frozen laggy confusing hate hated');

const COMPLAINTSIGNALS = S('still again now yet unfortunately sadly alas');

const STATEVERBS = S("is it's its was are were it this that's be been got gets keeps kept looks seems feels has have");

const REMOVALWORDS = S('gone fixed removed faster better resolved closed solved eliminated cleaned no zero without fewer less');

const NEGATEWORDS = S("not no never isn't isnt aren't arent don't dont cannot cant can't without hardly neither nor none nothing nobody nowhere nope nah won't wont wouldn't wouldnt couldn't couldnt shouldn't shouldnt didn't didnt doesn't doesnt hasn't hasnt haven't havent wasn't wasnt weren't werent ain't aint barely scarcely rarely mustn't mustnt");

const TYPOMAP = new Map([
  ["awsome", "awesome"],
  ["awesom", "awesome"],
  ["awesone", "awesome"],
  ["awsum", "awesome"],
  ["excelent", "excellent"],
  ["exellent", "excellent"],
  ["excellant", "excellent"],
  ["thnaks", "thanks"],
  ["thansk", "thanks"],
  ["tnanks", "thanks"],
  ["thaks", "thanks"],
  ["tahanks", "thanks"],
  ["thanx", "thanks"],
  ["thnx", "thanks"],
  ["tnx", "thanks"],
  ["amzing", "amazing"],
  ["amazng", "amazing"],
  ["amazaing", "amazing"],
  ["briliant", "brilliant"],
  ["brillant", "brilliant"],
  ["fantastc", "fantastic"],
  ["beatiful", "beautiful"],
  ["beutiful", "beautiful"],
  ["beautifull", "beautiful"],
  ["wonderfull", "wonderful"],
  ["woderful", "wonderful"],
  ["incredable", "incredible"],
  ["increadible", "incredible"],
  ["impresive", "impressive"],
  ["oustanding", "outstanding"],
  ["perfet", "perfect"],
  ["perect", "perfect"],
  ["perferct", "perfect"],
  ["apreciate", "appreciate"],
  ["appreicate", "appreciate"],
  ["appriciate", "appreciate"],
  ["apreciated", "appreciated"],
  ["appreiciated", "appreciated"],
  ["greate", "great"],
  ["graet", "great"],
  ["gerat", "great"],
  ["gr8", "great"],
  ["ncie", "nice"],
  ["noice", "nice"],
  ["rocksatr", "rockstar"],
  ["genuis", "genius"],
  ["stelular", "stellar"],
  ["youre", "you're"],
  ["thankyou", "thankyou"],
  ["thanku", "thanku"],
  ["luv", "love"],
  ["luvs", "love"],
  ["epicc", "epic"],
  ["goood", "good"],
]);

const SPLITTOKENS = new Map([
  ["thankyou", ["thank", "you"]],
  ["thanku", ["thank", "u"]],
  ["goodjob", ["good", "job"]],
  ["welldone", ["well", "done"]],
  ["greatjob", ["great", "job"]],
  ["nicework", ["nice", "work"]],
  ["tyvm", ["tyvm"]],
]);

const DISMISSIVEPHRASES = [
  ["nice", "try"],
  ["good", "try"],
  ["good", "grief"],
  ["yeah", "right"],
  ["yea", "right"],
  ["ya", "right"],
  ["yes", "right"],
  ["cool", "story"],
  ["good", "luck", "with", "that"],
  ["as", "if"],
  ["big", "deal"],
  ["who", "cares"],
  ["whatever", "you", "say"],
  ["if", "you", "say", "so"],
  ["sure", "jan"],
  ["wow", "just", "wow"],
  ["for", "nothing"],
  ["einstein"],
  ["thanks", "for", "nothing"],
  ["thank", "you", "for", "nothing"],
  ["thanks", "for", "wasting"],
  ["thank", "you", "for", "wasting"],
  ["good", "job", "einstein"],
  ["nice", "job", "einstein"],
  ["great", "job", "einstein"],
  ["thanks", "einstein"],
  ["way", "to", "go", "genius"],
  ["nice", "going", "genius"],
  ["good", "going"],
  ["smooth", "move"],
  ["real", "genius"],
  ["oh", "joy"],
  ["oh", "great"],
  ["oh", "wonderful"],
  ["oh", "fantastic"],
  ["oh", "perfect"],
  ["oh", "goodie"],
  ["oh", "good"],
  ["oh", "lovely"],
  ["oh", "brilliant"],
  ["oh", "nice"],
  ["oh", "awesome"],
  ["oh", "amazing"],
  ["just", "great"],
  ["just", "perfect"],
  ["just", "wonderful"],
  ["just", "fantastic"],
  ["just", "lovely"],
  ["just", "brilliant"],
  ["just", "awesome"],
  ["just", "what", "i", "needed"],
  ["love", "it", "when"],
  ["love", "that", "when"],
  ["i", "love", "when"],
];

const DISMISSIVESUFFIXES = [
  ["thanks", "for", "the", "bug"],
  ["thanks", "for", "the", "bugs"],
  ["thank", "you", "for", "the", "bug"],
];

const RHETORICALFRAMES = [
  ["why", "would", "i", "thank"],
  ["why", "should", "i", "thank"],
  ["who", "would", "thank"],
  ["should", "i", "say", "thanks"],
  ["should", "i", "say", "thank"],
  ["should", "i", "thank"],
  ["am", "i", "supposed", "to", "thank"],
  ["am", "i", "supposed", "to", "say", "thanks"],
  ["do", "i", "have", "to", "thank"],
  ["do", "i", "have", "to", "say", "thanks"],
];

const KNOWN_EXTRA = ["thanks", "thank", "you", "you're", "your", "good", "cool", "nice", "work", "job", "done", "well", "love", "loved", "loving", "it", "this", "that", "the", "best", "cheers", "appreciate", "sweet", "perfect", "awesome", "amazing", "excellent", "wonderful", "brilliant", "great", "clean", "solid", "congratulations", "congrats", "hooray", "huzzah", "yay", "woohoo", "lets", "let's", "go", "yes", "yeah", "please", "and", "for", "help", "very", "much", "really", "so", "too", "top", "notch", "spot", "on", "point", "bang", "props", "shoutout", "kudos", "hats", "off", "legend", "rockstar", "genius", "star", "hero", "smooth", "slick", "sharp", "clever", "smart", "helpful", "beautiful", "gorgeous", "lovely", "flawless", "impressive", "outstanding", "superb", "stellar", "fantastic", "incredible", "phenomenal", "magnificent", "marvelous", "splendid", "terrific", "fabulous", "exceptional", "remarkable", "bravo", "neat", "rad", "clutch", "goat", "boss", "ace", "fine", "ok", "okay", "sure", "wow", "lol", "team", "all", "everyone", "buddy", "mate", "pal", "dude", "bro", "man", "folks", "guys", "again", "lot", "bunch", "million", "ton", "heaps", "tons", "kindly", "appreciated", "grateful", "saved", "day", "life", "lifesaver", "fixed", "works", "working", "perfectly", "exactly", "needed", "huge", "big", "help", "game", "changer", "nailed", "crushed", "killed", "rocked", "smashed", "aced", "slayed", "delivered", "rock", "rocks", "call", "idea", "move", "catch", "thinking", "played", "said", "one", "stuff", "effort", "result", "results", "solution", "fix", "design", "code", "feature", "update", "release", "build", "test", "tests", "docs", "documentation", "app", "site", "page", "change", "changes", "improvement", "progress", "super", "genial", "gracias", "merci", "danke", "grazie", "obrigado", "arigato", "are", "is", "was", "were", "be", "been", "am", "i", "we", "they", "he", "she", "my", "me", "our", "us", "a", "an", "of", "in", "to", "with", "at", "by", "from", "as", "if", "but", "or", "not", "no", "what", "how", "who", "why", "there", "here", "now", "then", "just", "like", "looks", "look", "seems", "sound", "sounds", "feel", "feels", "made", "make", "did", "do", "does", "can", "could", "will", "would", "should", "have", "has", "had", "got", "get", "keep", "kept", "going", "went", "came", "come", "see", "saw", "seen", "know", "knew", "think", "thought", "want", "need", "right", "true", "good-looking", "way", "ways", "thing", "things", "time", "times", "today", "always", "ever", "more", "most", "much", "many", "some", "any", "each", "every", "other", "another", "such", "own", "same", "new", "old", "first", "last", "next", "also", "even", "still", "yet", "about", "over", "up", "down", "out", "off", "only", "both", "few", "own", "too", "very", "can", "just", "don", "should", "now"];

const KNOWN_VOCAB = new Set(KNOWN_EXTRA);
for (const m of [STRONGADJ, MILDADJ, SLANGADJ, INTENSIFIERS, IDENTITYNOUNS, GRATITUDEWORDS, CELEBRATIONWORDS, FOREIGNPRAISE]) {
  for (const w of m) KNOWN_VOCAB.add(w);
}

function isEmojiRune(cp) {
  return (cp >= 0x1f000 && cp <= 0x1faff) || (cp >= 0x2600 && cp <= 0x27bf) || (cp >= 0x2b00 && cp <= 0x2bff);
}

function isEmojiJoiner(cp) {
  return cp === 0xfe0f || cp === 0xfe0e || cp === 0x200d || (cp >= 0x1f3fb && cp <= 0x1f3ff);
}

function splitEmoji(tok) {
  const out = [];
  let cur = [];
  const flush = () => {
    if (cur.length) {
      out.push(cur.join(''));
      cur = [];
    }
  };
  for (const ch of tok) {
    const cp = ch.codePointAt(0);
    if (isEmojiJoiner(cp)) continue;
    if (isEmojiRune(cp)) {
      flush();
      out.push(ch);
      continue;
    }
    if (cur.length && isEmojiRune(cur[0].codePointAt(0))) flush();
    cur.push(ch);
  }
  flush();
  return out;
}

function collapseRunsTo(tok, keep) {
  const rs = Array.from(tok);
  const b = [];
  for (let i = 0; i < rs.length;) {
    let j = i;
    while (j < rs.length && rs[j] === rs[i]) j += 1;
    let n = j - i;
    if (n >= 3 && n > keep) n = keep;
    for (let k = 0; k < n; k += 1) b.push(rs[i]);
    i = j;
  }
  return b.join('');
}

const RE_LETTER = /\p{L}/u;

function collapseDoubles(tok) {
  const rs = Array.from(tok);
  const b = [];
  for (let i = 0; i < rs.length; i += 1) {
    if (i > 0 && rs[i] === rs[i - 1] && RE_LETTER.test(rs[i])) continue;
    b.push(rs[i]);
  }
  return b.join('');
}

function fixApostrophes(tok) {
  return tok.replace(/[\u2019\u2018\u02BC\u0060\u00B4]/g, "'");
}

function canonicalToken(input) {
  const tok = fixApostrophes(input);
  if (KNOWN_VOCAB.has(tok)) return tok;
  if (TYPOMAP.has(tok)) return TYPOMAP.get(tok);
  for (const keep of [2, 1]) {
    const c = collapseRunsTo(tok, keep);
    if (c === tok) continue;
    if (KNOWN_VOCAB.has(c)) return c;
    if (TYPOMAP.has(c)) return TYPOMAP.get(c);
  }
  const c = collapseDoubles(tok);
  if (c !== tok && KNOWN_VOCAB.has(c)) return c;
  return tok;
}

// canonicalInfos rewrites tokens for matching only. The stored norm is unchanged.
function canonicalInfos(infos) {
  const out = [];
  for (const info of infos) {
    const parts = splitEmoji(info.text);
    if (!parts.length) continue;
    for (let pi = 0; pi < parts.length; pi += 1) {
      const last = pi === parts.length - 1;
      const p = canonicalToken(parts[pi]);
      if (SPLITTOKENS.has(p)) {
        const sp = SPLITTOKENS.get(p);
        for (let si = 0; si < sp.length; si += 1) {
          out.push({ text: sp[si], endsClause: last && si === sp.length - 1 && info.endsClause });
        }
        continue;
      }
      out.push({ text: p, endsClause: last && info.endsClause });
    }
  }
  return out;
}

// ------------------------------------------------------------------ guards

function containsSpan(t, phrase) {
  const s = spanStarts(t, phrase);
  return s.length ? s[0] : -1;
}

function endsWithNot(t) {
  if (t.length < 2) return false;
  return t[t.length - 1] === 'not' || t[t.length - 1] === "n't";
}

function followedByComplaint(t, from) {
  for (let i = from; i < t.length; i += 1) {
    if (COMPLAINTWORDS.has(t[i]) || t[i] === 'another') return true;
  }
  return false;
}

// Passive-aggressive hedges, grudging timing remarks and backhanded compliments.
// Mirrored in internal/positive/passive.go.
const PA_PHRASES = ["i guess", "i suppose", "or whatever", "if you say so", "i mean sure", "said no one", "said nobody", "sure jan", "for once", "took you long enough", "took u long enough", "took ya long enough", "bless your heart", "per my last message", "per my last messages", "per my last email", "per my last emails", "per my last e-mail", "as i already said", "as previously stated", "must be nice", "well that's something", "well thats something", "well that is something", "better than nothing", "that's one way to do it", "thats one way to do it", "that is one way to do it", "interesting choice", "not bad for a bot", "not bad for an ai", "surprisingly not terrible", "you actually did it", "u actually did it", "for a change", "thanks for finally", "thank you for finally", "thx for finally", "ty for finally", "thank u for finally", "tysm for finally", "thanks for you finally", "thank you for you finally", "congrats on finally", "congratulations on finally", "congrats for finally", "congratulations for finally", "nice of you to finally", "nice of u to finally", "glad you finally", "glad u finally", "glad that you finally", "glad to see you finally", "k thanks", "k thx", "k ty", "k thank you"].map((x) => x.split(' '));
const PA_NUMBERS = new Set(["zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen", "twenty", "thirty", "forty", "fifty", "hundred", "thousand", "several", "many", "multiple", "numerous", "few", "couple", "dozen", "some"]);
const PA_RETRY = new Set(["tries", "try", "attempts", "attempt", "retries", "retry"]);
const PA_UNITS = new Set(["tries", "try", "attempts", "attempt", "retries", "retry", "hours", "hour", "hrs", "hr"]);
const PA_COMPLAINTS = new Set(["broken", "broke", "fails", "fail", "failing", "failed", "buggy", "useless", "worse", "worst", "crashed", "crashing", "crash", "garbage", "trash", "terrible", "awful", "horrible", "sucks", "suck", "unusable", "wrong", "bug", "bugs", "error", "errors", "regression", "regressions", "ruined", "messed", "slow", "ugly", "annoying", "bad", "poor", "disappointing", "disappointed", "missing", "lost", "deleted", "stuck", "hangs", "frozen", "laggy", "confusing", "hate", "hated", "another", "late", "ignored", "ignoring", "ignores", "didn't", "doesn't", "won't", "isn't", "not", "no", "never", "still"]);

function paCount(w) {
  return PA_NUMBERS.has(w) || /^[0-9]+$/.test(w);
}

function paCounted(t, i, units) {
  let counted = false;
  for (let j = i + 1, steps = 0; j < t.length && steps < 4; j += 1, steps += 1) {
    const w = t[j];
    if (counted && units.has(w)) return true;
    if (paCount(w)) {
      counted = true;
    } else if (w === 'a' || w === 'an') {
      const next = tok(t, j + 1);
      if (units.has(next) && PA_UNITS.has(next) && !PA_RETRY.has(next)) return true;
    } else if (!(counted && w === 'of')) {
      return false;
    }
  }
  return false;
}

function passiveAggressive(infos) {
  const t = infos.map((x) => x.text);
  for (const p of PA_PHRASES) {
    if (containsSpan(t, p) >= 0) return true;
  }
  const whole = t.filter((w) => !PRAISEEMOJI.has(w)).join(' ');
  if (whole === 'good for you' || whole === 'cool cool cool') return true;

  for (let i = 0; i < t.length; i += 1) {
    const w = t[i];
    if (w === 'about' && tok(t, i + 1) === 'time') {
      if (!['someone', 'somebody', 'anyone', 'anybody'].includes(tok(t, i + 2))) return true;
    }
    if (w === 'only' && tok(t, i + 1) === 'took') {
      let k = i + 1;
      if (['you', 'u', 'ya'].includes(tok(t, k + 1))) k += 1;
      if (paCounted(t, k, PA_UNITS)) return true;
    }
    if (w === 'after' && paCounted(t, i, PA_RETRY)) return true;
    if (w === 'third' && (tok(t, i + 1) === "time's" || tok(t, i + 1) === 'times') && tok(t, i + 2) === 'the' && tok(t, i + 3) === 'charm') return true;
    if (w === 'third' && tok(t, i + 1) === 'time' && tok(t, i + 2) === 'is' && tok(t, i + 3) === 'the' && tok(t, i + 4) === 'charm') return true;
    if (w === 'wow') {
      let end = -1;
      if (tok(t, i + 1) === 'thanks' && tok(t, i + 2) === 'so' && tok(t, i + 3) === 'much') end = i + 4;
      else if (tok(t, i + 1) === 'thank' && tok(t, i + 2) === 'you' && tok(t, i + 3) === 'so' && tok(t, i + 4) === 'much') end = i + 5;
      if (end >= 0) {
        for (let k = end; k < t.length; k += 1) {
          if (PA_COMPLAINTS.has(t[k])) return true;
        }
      }
    }
  }
  return false;
}

function guardNullified(infos) {
  if (passiveAggressive(infos)) return true;
  const t = infos.map((x) => x.text);
  const n = t.length;
  if (n === 0) return false;
  for (const w of t) {
    if (SARCASMMARKERS.has(w)) return true;
  }
  for (const p of DISMISSIVEPHRASES) {
    const at = containsSpan(t, p);
    if (at >= 0) {
      if (p[0] === 'oh' || p[0] === 'just') {
        if (at !== 0) continue;
        if (n === p.length || followedByComplaint(t, p.length) || endsWithNot(t)) return true;
        continue;
      }
      return true;
    }
  }
  for (const p of DISMISSIVESUFFIXES) {
    if (isSuffix(t, p)) return true;
  }
  if (endsWithNot(t)) return true;
  if (n >= 2 && COMPLAINTOPENERS.has(t[0]) && infos[0].endsClause) {
    if (t[0] !== 'wow' && t[0] !== 'yay' && t[0] !== 'ok' && t[0] !== 'okay' && t[0] !== 'well') return true;
  }
  if (n >= 2 && ['sure', 'yeah', 'meh', 'ugh', 'whatever', 'sigh'].includes(t[0])) {
    if (t[0] === 'yeah' && (t[1] === 'great' || t[1] === 'sure') && n === 2 && infos[0].endsClause) return true;
    if (t[0] !== 'yeah') return true;
  }
  for (let i = 0; i + 1 < n; i += 1) {
    if (t[i] === 'another' && DEFECTNOUNS.has(t[i + 1])) return true;
    if (t[i] === 'more' && DEFECTNOUNS.has(t[i + 1]) && i > 0 && (t[i - 1] === 'and' || infos[i - 1].endsClause)) return true;
  }
  if (complaintAfterPraise(infos)) return true;
  for (let i = 0; i + 1 < n; i += 1) {
    if (
      t[i] === "don't" || t[i] === 'dont' || (t[i] === 'do' && t[i + 1] === 'not') || t[i] === "didn't" ||
      t[i] === 'didnt' || t[i] === 'cannot' || t[i] === "can't" || t[i] === 'cant'
    ) {
      let j = i + 1;
      if (t[i] === 'do') j = i + 2;
      const v = tok(t, j);
      if (v === 'say' && tok(t, j + 1) !== 'enough') return true; // "can't say it's great"
      if (['think', 'like', 'love', 'see', 'feel', 'believe', 'agree', 'want', 'care'].includes(v)) {
        if ((t[i] === "can't" || t[i] === 'cant' || t[i] === 'cannot') && v === 'believe') continue;
        return true;
      }
    }
  }
  return false;
}

// Soft notes ("but slow", "the docs are missing") may follow genuine praise
// across a contrast word; without one they still count as complaints.
const MILD_CRITIQUE = S('slow missing ugly annoying confusing laggy poor disappointing disappointed odd');
const CONTRAST_BEFORE = S('but though although however yet');
function mildCritiqueAfterContrast(t, i) {
  if (!MILD_CRITIQUE.has(t[i])) return false;
  for (let j = i - 1; j >= 0; j -= 1) {
    if (CONTRAST_BEFORE.has(t[j])) return true;
  }
  return false;
}

function complaintAfterPraise(infos) {
  const t = infos.map((x) => x.text);
  for (let i = 0; i < t.length; i += 1) {
    if (i === 0) continue;
    const w = t[i];
    let bad = COMPLAINTWORDS.has(w);
    let bigram = false;
    if (!bad && i + 1 < t.length) {
      for (const [a, b] of DEFECT_BIGRAMS) {
        if (w === a && t[i + 1] === b) {
          bad = true;
          bigram = true;
        }
      }
    }
    if (!bad) continue;
    if (LITOTES_PAIRS.has(t[i - 1] + '\0' + w)) continue;
    if (mildCritiqueAfterContrast(t, i)) continue;
    if (['no', 'not', 'without', 'never', 'zero'].includes(t[i - 1])) continue;
    let removed = false;
    for (let j = i + 1; j < t.length && j <= i + 3; j += 1) {
      if (REMOVALWORDS.has(t[j])) removed = true;
    }
    if (removed) continue;
    let rescued = false;
    for (let j = 0; j < t.length; j += 1) {
      if (j !== i && RESCUE_VERBS.has(t[j])) {
        rescued = true;
        break;
      }
    }
    if (rescued) continue;
    let signaled = bigram || BLAME_VERBS.has(w);
    for (let j = i - 1; j >= 0 && j >= i - 3; j -= 1) {
      if (COMPLAINTSIGNALS.has(t[j]) || STATEVERBS.has(t[j])) signaled = true;
    }
    if (infos[i - 1].endsClause && (DEFECT_WORDS.has(w) || w === 'broke' || w === 'bad' || w === 'wrong')) signaled = true;
    if (signaled) return true;
  }
  return false;
}

// ------------------------------------------------------------------- combos

function tok(t, i) {
  if (i < 0 || i >= t.length) return '';
  return t[i];
}

function nounPhraseStart(t, i) {
  let j = i;
  while (j > 0) {
    const p = t[j - 1];
    if (ARTICLES.has(p) || IDENTITYMODS.has(p) || INTENSIFIERS.has(p)) {
      j -= 1;
      continue;
    }
    break;
  }
  return j;
}

const GOAT_FRAME = S("you're youre ur yer are is what our an absolute total the a");
function goatShortPraise(t, s, e) {
  for (let i = 0; i < t.length; i += 1) {
    if (i >= s && i < e) continue;
    const w = t[i];
    if (FILLERWORDS.has(w) || PRAISEEMOJI.has(w) || GOAT_FRAME.has(w) || SUBJECTS.has(w)) continue;
    return false;
  }
  return true;
}

function onlyFillersAround(t, s, e) {
  for (let i = 0; i < t.length; i += 1) {
    if (i >= s && i < e) continue;
    if (FILLERWORDS.has(t[i]) || PRAISEEMOJI.has(t[i])) continue;
    return false;
  }
  return true;
}

function hasOtherCelebration(t, i) {
  for (let j = 0; j < t.length; j += 1) {
    if (j !== i && t[j] !== 'yay' && CELEBRATIONWORDS.has(t[j])) return true;
  }
  return false;
}

const DONE_ADVERBS = S('beautifully perfectly brilliantly wonderfully masterfully excellently nicely superbly splendidly magnificently flawlessly skillfully');
const IDEA_ADJ = S('genius brilliant great smart clever inspired excellent');
const IDEA_NOUNS = S('move idea thinking solution call catch find fix');
const QUALITY_ADJ = S('great nice good awesome excellent');
const QUALITY_NOUNS = S('question news find progress effort stuff results result');
const SLANG_INTENS = S('so pretty really very super absolutely totally hella mad crazy straight pure');
const SLANG_COPULA = S('is was looks looked sounds feels seems are');
const SLANG_CONTRACTION = S("that's it's this's thats youre you're");
const SLANG_NOUNS = S('work job stuff feature features skills skill design code fix move solution idea build update release ui app site mode results result play shot find catch demo implementation refactor');
const DID_WORDS = S('great amazing awesome well good fantastic wonderful brilliant excellent beautifully splendidly marvelously superbly perfectly incredible');
const HELP_MODS = S('huge big massive great enormous major real super tremendous immense giant');

function comboSpans(infos) {
  const t = infos.map((x) => x.text);
  const n = t.length;
  const out = [];
  const add = (s, e) => out.push({ start: s, end: e });

  for (let i = 0; i < n; i += 1) {
    const w = t[i];
    const prev = tok(t, i - 1);
    const next = tok(t, i + 1);

    if (IDENTITYNOUNS.has(w)) {
      const np = nounPhraseStart(t, i);
      let framed = false;
      let start = np;
      if (np > 0) {
        const p = t[np - 1];
        if (COPULAS.has(p) && np > 1 && SUBJECTS.has(t[np - 2])) {
          framed = true; start = np - 2;
        } else if (p === "you're" || p === 'ur' || p === 'yer' || p === 'youre') {
          framed = true; start = np - 1;
        } else if (SUBJECTS.has(p) && w !== 'boss' && w !== 'king' && w !== 'queen' && w !== 'machine') {
          framed = true; start = np - 1;
        } else if (p === 'what' && np < i) {
          framed = true; start = np - 1;
        } else if (p === 'my' || p === 'our') {
          framed = true; start = np - 1;
        }
      }
      if (!framed && np < i && np === 0) {
        if (IDENTITYMODS.has(t[np])) {
          framed = true; start = np;
        }
      }
      if (!framed && np === i && i === 0 && i === n - 1 && IDENTITYSTANDALONE.has(w)) {
        framed = true; start = i;
      }
      if (!framed && IDENTITYSTANDALONE.has(w) && onlyFillersAround(t, i, i + 1)) {
        framed = true; start = i;
      }
      if (framed) add(start, i + 1);
    }

    if (IDENTITYNOUNS.has(w)) {
      const np = nounPhraseStart(t, i);
      let k = np;
      let neg = false;
      while (k > 0 && ['not', "aren't", 'arent', 'no', 'never', 'hardly', 'barely'].includes(t[k - 1])) {
        neg = true;
        k -= 1;
      }
      if (neg) add(k, i + 1);
    }
    if ((w === 'rock' && next === 'star') || w === 'rock-star') {
      if (w === 'rock') {
        const np = nounPhraseStart(t, i);
        if (np > 0 && (t[np - 1] === "you're" || t[np - 1] === 'ur' || (COPULAS.has(t[np - 1]) && np > 1 && SUBJECTS.has(t[np - 2])) || t[np - 1] === 'a')) {
          add(np, i + 2);
        }
      }
    }
    if (w === 'best' && (next === 'bot' || prev === "you're" || prev === 'ur' || (prev === 'are' && i > 1 && SUBJECTS.has(t[i - 2])))) {
      add(i, i + 1);
    }
    if ((w === "you're" || w === 'ur') && next === 'good') add(i, i + 2);
    if (SUBJECTS.has(w) && (next === 'are' || next === 'r') && tok(t, i + 2) === 'good') add(i, i + 3);
    if ((w === 'that' || w === 'this' || w === 'it') && (next === 'rocks' || next === 'slaps')) add(i, i + 2);
    if ((w === 'done' || next === 'done') && DONE_ADVERBS.has(w)) add(i, i + 2);
    if (IDEA_ADJ.has(w) && IDEA_NOUNS.has(next)) add(i, i + 2);
    if (w === 'iconic') add(i, i + 1);
    if (((w === 'five' || w === '5') && next === 'stars') || (w === 'gold' && next === 'star')) add(i, i + 2);
    if (w === 'salute' || (w === 'deserved' && prev === 'well') || (w === 'earned' && next === 'it')) add(i, i + 1);
    if (w === 'proud' && ['so', 'very', 'really', 'super'].includes(prev)) add(i - 1, i + 1);
    if ((w === 'vielen' && next === 'dank') || w === 'dankeschön' || w === 'dankeschoen' || w === 'danke') add(i, i + 1);
    if (w === 'ta' && (i === 0 || next === 'much' || next === 'very')) add(i, i + 1);
    if (QUALITY_ADJ.has(w) && QUALITY_NOUNS.has(next)) add(i, i + 2);
    if ((w === 'great' || w === 'good' || w === 'nice') && next === 'to' && (tok(t, i + 2) === 'hear' || tok(t, i + 2) === 'see')) add(i, i + 3);
    if (w === 'glad' && (next === 'to' || next === 'you')) add(i, i + 1);
    if (['insane', 'crazy', 'wicked', 'unreal', 'cracked'].includes(w)) {
      if (
        next === 'work' || next === 'job' || next === 'good' || next === 'skills' || prev === "that's" || prev === "it's" ||
        (prev === 'is' && i > 1 && (t[i - 2] === 'that' || t[i - 2] === 'this')) ||
        (w === 'cracked' && (prev === "you're" || prev === 'are'))
      ) {
        add(i, i + 1);
      }
    }
    if ((w === "you're" || w === 'you') && (next === 'the' || next === 'da') && tok(t, i + 2) === 'man') add(i, i + 3);
    if (w === 'one' && next === 'of' && tok(t, i + 2) === 'a' && tok(t, i + 3) === 'kind') add(i, i + 4);
    if ((w === 'legend' && next === 'status') || w === 'legendary') add(i, i + 1);
    if ((w === 'a' || w === 'an') && IDENTITYSTANDALONE.has(next) && i === 0) add(i, i + 2);
    if (w === 'absolute' && next === 'unit') add(i, i + 2);
    if (w === 'you' && next === 'beauty') add(i, i + 2);
    if (w === 'fair' && next === 'point') add(i, i + 2);
    if (w === 'sharp' && next === 'eye') add(i, i + 2);

    if (w === 'best') {
      if (prev === 'the' || prev === 'da' || prev === 'my') add(i - 1, i + 1);
      else if (i === 0 && n === 1) add(i, i + 1);
    }

    if (SUBJECTS.has(w) || w === 'ya') {
      if (['rock', 'rocks', 'rocked', 'rule', 'rules'].includes(next)) add(i, i + 2);
    }
    if (['crushed', 'nailed', 'killed', 'rocked', 'smashed', 'aced', 'slayed', 'dominated', 'delivered', 'shined', 'shone', 'excelled'].includes(w)) {
      if (next === 'it') add(i, i + 2);
    }
    if ((w === 'did' || w === 'done') && DID_WORDS.has(next)) add(i, i + 2);

    if (MILDADJ.has(w) && INTENSIFIERS.has(prev) && prev !== 'too') add(i - 1, i + 1);

    if (SLANGADJ.has(w) || w === 'beast') {
      let framed = false;
      let start = i;
      if (SLANG_INTENS.has(prev)) {
        framed = true; start = i - 1;
      } else if (SLANG_COPULA.has(prev)) {
        framed = true;
        start = i - 1;
        if (i - 2 >= 0 && (t[i - 2] === 'that' || t[i - 2] === 'this' || t[i - 2] === 'it' || SUBJECTS.has(t[i - 2]))) start = i - 2;
      } else if (SLANG_CONTRACTION.has(prev)) {
        framed = true; start = i - 1;
      }
      if (SLANG_NOUNS.has(next) && w !== 'beast') {
        framed = true; start = i;
      }
      if (w === 'beast' && next === 'mode' && prev !== 'beast') {
        if (prev === 'in' || prev === '') {
          framed = true; start = i;
        }
      }
      if ((w === 'fire' || w === 'lit' || w === 'dope') && i === 0 && onlyFillersAround(t, i, i + 1)) {
        framed = true; start = i;
      }
      if (w === 'slaps' && onlyFillersAround(t, i, i + 1)) {
        framed = true; start = i;
      }
      if (framed) add(start, i + 1);
    }

    if ((w === 'slaps' || w === 'rad' || w === 'tubular') && onlyFillersAround(t, i, i + 1)) add(i, i + 1);

    switch (w) {
      case "chef's":
      case 'chefs':
        if (next === 'kiss') add(i, i + 2);
        break;
      case 'top':
        if (['notch', 'tier', 'quality', 'marks', 'drawer', 'shelf', 'class'].includes(next)) add(i, i + 2);
        if (i === 0 && n === 1) add(i, i + 1);
        break;
      case 'spot':
        if (next === 'on') add(i, i + 2);
        break;
      case 'bang':
        if (next === 'on') add(i, i + 2);
        break;
      case 'on':
        if (
          next === 'point' &&
          (prev === 'is' || prev === 'was' || prev === 'looks' || prev === '' || prev === "that's" || prev === "it's" || infos[i - 1].endsClause || i === 0)
        ) {
          add(i, i + 2);
        }
        if (next === 'fire' || next === 'point!') add(i, i + 2);
        break;
      case '10/10':
      case '100/100':
      case '5/5':
      case '11/10':
      case '12/10':
      case 'a+':
      case 'a++':
      case 'a*':
      case '💯/💯':
        add(i, i + 1);
        break;
      case 'exactly':
        if (next === 'what' || next === 'right' || next === 'perfect') add(i, i + 1);
        break;
      case 'works':
        if (
          next === 'perfectly' || next === 'great' || next === 'beautifully' || next === 'flawlessly' || next === 'wonderfully' ||
          (next === 'like' && tok(t, i + 2) === 'a' && tok(t, i + 3) === 'charm') || next === 'now'
        ) {
          if (next !== 'now') add(i, i + 2);
        }
        break;
      case 'fixed':
        if (next === 'it' && (prev === 'that' || prev === 'this' || prev === 'you' || prev === '')) add(i, i + 2);
        break;
      default:
        break;
    }
    if (HELP_MODS.has(w) && (next === 'help' || next === 'relief')) add(i, i + 2);
    if ((w === 'game' && next === 'changer') || (w === 'life' && next === 'saver')) add(i, i + 2);
    if (w === 'life-saver' || w === 'game-changer' || w === 'lifesaver') add(i, i + 1);
    if (w === 'life' && next === 'saver') add(i, i + 2);

    if ((w === "let's" || w === 'lets') && (next === 'go' || next === 'goo')) add(i, i + 2);
    if (CELEBRATIONWORDS.has(w) && !(w === 'yay' && onlyFillersAround(t, i, i + 1) && !hasOtherCelebration(t, i))) add(i, i + 1);
    if (PRAISEEMOJI.has(w)) add(i, i + 1);

    if (GRATITUDEWORDS.has(w)) add(i, i + 1);
    if (FOREIGNPRAISE.has(w)) add(i, i + 1);
    if (
      w === 'super' &&
      ((i === 0 && n === 1) || onlyFillersAround(t, i, i + 1) ||
        ['helpful', 'useful', 'impressive', 'happy', 'excited', 'proud', 'pleased', 'thankful', 'grateful'].includes(next))
    ) {
      add(i, i + 1);
    }
    if (w === 'bravo' || w === 'brava' || w === 'bravissimo') add(i, i + 1);
    if ((w === 'much' || w === 'many') && next === 'love') add(i, i + 2);
    if (w === 'love' && ['u', 'ya', 'you', 'it', 'this'].includes(next)) add(i, i + 2);
    if (w === 'ily' || (w === 'appreciate' && ['it', 'you', 'that', 'u'].includes(next))) add(i, i + 1);
    if (w === 'appreciated' && (prev === 'much' || prev === 'greatly' || prev === '' || prev === 'very')) add(i, i + 1);
    if (w === 'hats' && next === 'off') add(i, i + 2);
    if (w === 'shout' && next === 'out') add(i, i + 2);
    if (['good', 'nice', 'great', 'well'].includes(w) && next === 'bot') add(i, i + 2);
    if (w === 'cool' && next === 'beans') add(i, i + 2);
    if (w === 'well' && (next === 'played' || next === 'done')) add(i, i + 2);
    if (w === 'kudos' || w === 'chapeau') add(i, i + 1);
    if (w === 'good' && next === 'things' && i >= 3 && tok(t, i - 1) === 'enough' && tok(t, i - 2) === 'say' &&
      ["can't", 'cant', 'cannot'].includes(tok(t, i - 3))) {
      add(i, i + 2);
    }
    if (w === 'respect' && (prev === '' || prev === 'much' || prev === 'big' || i === 0) && n <= 3) add(i, i + 1);
    if (['big', 'huge', 'massive', 'major'].includes(w) && next === 'w') add(i, i + 2);
    if ((w === 'nailed' || w === 'crushed' || w === 'killed') && next !== 'it' && next === '') add(i, i + 1);
    if (w === 'goated') add(i, i + 1);
    if (w === 'goat') {
      let gs = i;
      if (prev === 'the' || prev === 'a') gs = i - 1;
      if (goatShortPraise(t, gs, i + 1)) add(gs, i + 1);
    }
    if (w === 'slay' && ((i === 0 && n === 1) || prev === 'you' || next === 'queen' || next === 'king')) add(i, i + 1);
    if (w === 'ate' && next === '' && prev === 'you') add(i - 1, i + 1);
    if (w === 'masterpiece' || w === 'perfection' || w === 'beautiful!') add(i, i + 1);
    if (w === 'smooth' && (next === 'work' || next === 'job' || onlyFillersAround(t, i, i + 1))) add(i, i + 2);
    if (['slick', 'clean', 'elegant', 'classy', 'sharp'].includes(w) && ['work', 'job', 'solution', 'design', 'code', 'fix', 'implementation'].includes(next)) {
      add(i, i + 2);
    }
    if ((w === 'slick' || w === 'elegant' || w === 'classy') && i === 0 && onlyFillersAround(t, i, i + 1)) add(i, i + 1);
    if (
      ['slick', 'elegant', 'clean', 'sharp', 'smooth'].includes(w) &&
      ['so', 'very', 'really', 'super', 'looks', 'is', "that's", "it's"].includes(prev)
    ) {
      add(i - 1, i + 1);
    }
    if (w === 'flawless' || w === 'magnificent' || w === 'gorgeous' || w === 'phenomenal') add(i, i + 1);
    if (STRONGADJ.has(w) && !LEXICONSTRONG.has(w)) add(i, i + 1);
  }
  return out;
}

export { canonicalInfos, guardNullified, comboSpans, NEGATEWORDS };

// Local copies of the span helpers in positive.js (kept private there).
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

function isSuffix(tokens, phrase) {
  if (!phrase.length || phrase.length > tokens.length) return false;
  const off = tokens.length - phrase.length;
  for (let i = 0; i < phrase.length; i += 1) {
    if (tokens[off + i] !== phrase[i]) return false;
  }
  return true;
}

// Copies of guard tables from positive.js.
const DEFECT_BIGRAMS = [
  ["doesn't", 'work'],
  ['doesnt', 'work'],
  ['not', 'working'],
  ["doesn't", 'build'],
  ['doesnt', 'build'],
  ['not', 'fixed'],
  ['still', 'wrong'],
];
const LITOTES_PAIRS = new Set([
  'not\0bad', 'not\0wrong', 'not\0shabby', 'not\0half',
  'no\0worries', 'no\0problem', 'no\0doubt', 'nothing\0wrong',
]);
const RESCUE_VERBS = new Set([
  'fixing', 'fixed', 'solving', 'solved', 'preventing', 'prevented',
  'catching', 'caught', 'avoiding', 'avoided', 'recovering', 'recovered',
  'restoring', 'restored', 'debugging', 'debugged', 'finding', 'found',
  'spotting', 'spotted', 'stopping', 'stopped', 'resolving', 'resolved',
  'undoing', 'undid', 'saving', 'saved',
]);
const BLAME_VERBS = new Set([
  'breaking', 'broke', 'losing', 'lost', 'deleting', 'deleted',
  'destroying', 'destroyed', 'ruining', 'ruined', 'wiping', 'wiped',
  'crashing', 'crashed', 'corrupting', 'corrupted', 'wrecking', 'wrecked',
  'nuking', 'nuked', 'failing', 'failed',
]);
const DEFECT_WORDS = new Set([
  'broken', 'fails', 'failing', 'failed', 'buggy', 'useless', 'worse',
  'crashed', 'crashing', 'garbage', 'trash', 'terrible', 'awful',
  'horrible', 'sucks', 'unusable',
]);
