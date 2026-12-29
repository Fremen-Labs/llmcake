export function pluralWord(count, singular, plural = singular + 's') {
  return Number(count) === 1 ? singular : plural
}

export function countLabel(count, singular, plural = singular + 's') {
  return count + ' ' + pluralWord(count, singular, plural)
}
