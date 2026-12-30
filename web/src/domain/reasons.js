export const FALLBACK = 'The cake did not go through. Try again.'

const REASONS = {
  empty: 'Say something kind first.',
  'too-long': 'That is too long. Keep it to a short note.',
  'no-positive-phrase': 'That does not read as thanks, celebration, or congratulations.',
  negated: 'That takes back the kind part.',
  nullified: 'That is not a compliment.',
  'invalid-characters': 'Use ordinary letters, not control characters.',
  'not-kind': 'Keep it kind. Mean or hateful words do not belong here.',
  cooldown: 'Easy there — wait a moment before claiming another slice for this bot.',
  duplicate: 'A very similar compliment was already rewarded recently. Share fresh, specific praise!',
  'low-effort-repeat': 'Short repetitive praise is paced. Wait a few minutes or share a specific 4+ word compliment.',
  'rate-limited': 'That bot hit its recent slice pace limit. Try again in a few minutes!',
  'already-claimed': 'This cake link was already redeemed in this browser.',
  'invalid-link': 'This cake link payload is missing or malformed.',
}

export function sentenceForReason(reason) {
  if (typeof reason !== 'string') return ''
  if (!Object.prototype.hasOwnProperty.call(REASONS, reason)) return ''
  return REASONS[reason]
}
