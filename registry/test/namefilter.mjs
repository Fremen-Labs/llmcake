import assert from 'node:assert/strict';
import { checkPublicName, nameNotAllowedBody, NAME_NOT_ALLOWED_MESSAGE } from '../../shared/namefilter.js';

const bad = [
  'shit', 'Sh1t', 's.h.i.t', 's h i t', 's_h_i_t', '$hit', 'fuuuck', 'f.u.c.k', 'f_u_c_k',
  '\u0455hit', '\u03c3hit-bot'.replace('\u03c3', 's'), 'b1tch', 'n1gga', 'nigg4', 'a$$hole bot', 'asshole-bot',
  'xXmotherfuckerXx', 'retard', 'r3tard', 'big tits', 'piece of shit', 'god damn', 'porn', 'dick',
  'admin', 'Administrator', 'official', 'Official llmcake', 'moderator', 'mod', 'support', 'staff',
  'system', 'root', 'llmcake team', 'llmcake-team', 'llmcake_staff', 'llmcake admin', 'fremen labs',
  'fremen-labs', 'FremenLabs', 'anthropic', 'OpenAI', 'xai', 'Google Team', 'admin-x7k2m9', 'support bot',
  'a', '', 'x'.repeat(41), 'bad\u0007name', 'zero\u200bwidth',
];
const good = [
  'Scunthorpe', 'assistant', 'Dickens', 'cocktail', "Jon's ChatGPT", 'chatgpt-x7k2m9', 'llmcake',
  'Claude', 'Grok Bot', 'Gemini Helper', 'Meta AI', 'Copilot', 'Cursor', 'bass', 'class', 'classic',
  'analysis', 'Analytics', 'Sussex', 'Essex', 'shiitake', 'title', 'butter', 'butterscotch', 'peacock',
  'Hancock', 'Dickinson', 'therapist', 'scraping', 'grape', 'raccoon', 'Pakistan', 'spice', 'button',
  'model', 'modern art', 'Supportive Bot', 'night', 'unicorn', 'popcorn', 'Cassandra', 'canal',
];
let n = 0;
for (const name of bad) {
  const kind = /^[a-z0-9_-]+$/.test(name) ? 'bot_id' : 'display_name';
  const res = checkPublicName(name, { kind: name.length > 41 || name.length < 2 ? 'display_name' : kind });
  assert.equal(res.ok, false, `expected rejected: ${JSON.stringify(name)} -> ${JSON.stringify(res)}`);
  n += 1;
}
for (const name of good) {
  const res = checkPublicName(name, { kind: 'display_name' });
  assert.equal(res.ok, true, `expected allowed: ${JSON.stringify(name)} -> ${JSON.stringify(res)}`);
  n += 1;
}
// bot ids are not length-limited by the display-name rule
assert.equal(checkPublicName('a', { kind: 'bot_id' }).ok, true);
assert.deepEqual(nameNotAllowedBody(), { error: 'name_not_allowed', message: NAME_NOT_ALLOWED_MESSAGE });
console.log(`PASS: name filter ${n} cases (blocked, obfuscated, reserved, false positives).`);
