const SIZE_LABELS = {
  sliver: 'A sliver',
  slice: 'A slice',
  wedge: 'A wedge',
  slab: 'A slab',
}

export function sizeLabel(claim) {
  if (!claim || typeof claim !== 'object') return ''
  if (typeof claim.size_label === 'string' && claim.size_label !== '') {
    return claim.size_label
  }
  if (typeof claim.size === 'string' && SIZE_LABELS[claim.size]) {
    return SIZE_LABELS[claim.size]
  }
  return ''
}

export function sizeSentence(claim) {
  const label = sizeLabel(claim)
  if (!label) return ''
  return label.endsWith('.') ? label : `${label}.`
}

function wholeCount(value) {
  if (typeof value !== 'number' || !Number.isFinite(value) || value <= 0) return 0
  return Math.floor(value)
}

export function unverifiedCount(rejected, skipped) {
  return wholeCount(rejected) + wholeCount(skipped)
}

export function unverifiedSentence(count) {
  if (count === 1) return '1 claim could not be verified'
  if (count > 1) return `${count} claims could not be verified`
  return ''
}
