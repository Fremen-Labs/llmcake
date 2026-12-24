export const FALLBACK = 'The cake did not go through. Try again.'

const REASONS = {
  empty: 'Say something kind first.',
  'too-long': 'That is too long. Keep it to a short note.',
  'no-positive-phrase': 'That does not read as thanks, celebration, or congratulations.',
  negated: 'That takes back the kind part.',
  nullified: 'That is not a compliment.',
  'invalid-characters': 'Use ordinary letters, not control characters.',
  'not-kind': 'Keep it kind. Mean or hateful words do not belong here.',
}

export function sentenceForReason(reason) {
  if (typeof reason !== 'string') return ''
  if (!Object.prototype.hasOwnProperty.call(REASONS, reason)) return ''
  return REASONS[reason]
}
