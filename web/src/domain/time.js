const MINUTE = 60 * 1000
const HOUR = 60 * MINUTE
const DAY = 24 * HOUR

function formatDate(ms) {
  return new Intl.DateTimeFormat('en', {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
  }).format(new Date(ms))
}

export function relativeTime(ms, now = Date.now()) {
  if (typeof ms !== 'number' || !Number.isFinite(ms) || ms < 0) return 'Unknown time'
  const delta = now - ms
  if (delta < -45000) return formatDate(ms)
  const abs = Math.abs(delta)
  if (abs < 45000) return 'just now'
  const minutes = Math.floor(abs / MINUTE)
  if (minutes < 60) {
    const n = Math.max(1, minutes)
    return n === 1 ? '1 minute ago' : `${n} minutes ago`
  }
  const hours = Math.floor(abs / HOUR)
  if (hours < 24) return hours === 1 ? '1 hour ago' : `${hours} hours ago`
  const days = Math.floor(abs / DAY)
  if (days < 30) return days === 1 ? '1 day ago' : `${days} days ago`
  return formatDate(ms)
}

export function isoTime(ms) {
  if (typeof ms !== 'number' || !Number.isFinite(ms) || ms < 0) return ''
  const date = new Date(ms)
  if (Number.isNaN(date.getTime())) return ''
  return date.toISOString()
}

export function localTime(ms) {
  if (typeof ms !== 'number' || !Number.isFinite(ms) || ms < 0) return ''
  const date = new Date(ms)
  if (Number.isNaN(date.getTime())) return ''
  return new Intl.DateTimeFormat(undefined, {
    dateStyle: 'medium',
    timeStyle: 'short',
  }).format(date)
}
