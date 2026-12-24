// Unicode White_Space, the same set as Go unicode.IsSpace.
// U+0085 is included. U+FEFF is not.
const SPACES = new Set([
  0x0009, 0x000a, 0x000b, 0x000c, 0x000d,
  0x0020, 0x0085, 0x00a0, 0x1680,
  0x2000, 0x2001, 0x2002, 0x2003, 0x2004,
  0x2005, 0x2006, 0x2007, 0x2008, 0x2009, 0x200a,
  0x2028, 0x2029, 0x202f, 0x205f, 0x3000,
])

export function trimUnicodeSpace(value) {
  if (typeof value !== 'string') return ''
  const chars = Array.from(value)
  let start = 0
  let end = chars.length
  while (start < end && SPACES.has(chars[start].codePointAt(0))) start += 1
  while (end > start && SPACES.has(chars[end - 1].codePointAt(0))) end -= 1
  return chars.slice(start, end).join('')
}

export function isBlank(value) {
  return trimUnicodeSpace(value) === ''
}
