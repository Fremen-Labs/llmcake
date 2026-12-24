import { trimUnicodeSpace } from './space.js'

export const BASES = [
  { id: 'sponge', label: 'Sponge' },
  { id: 'butter', label: 'Butter' },
  { id: 'chocolate', label: 'Chocolate' },
  { id: 'cheesecake', label: 'Cheesecake' },
  { id: 'fruitcake', label: 'Fruitcake' },
  { id: 'meringue', label: 'Meringue' },
  { id: 'yeasted', label: 'Yeasted' },
  { id: 'flourless', label: 'Flourless' },
  { id: 'rice', label: 'Rice' },
  { id: 'pastry', label: 'Pastry' },
]

export const REGIONS = [
  { id: 'africa', label: 'Africa' },
  { id: 'americas', label: 'Americas' },
  { id: 'asia', label: 'Asia' },
  { id: 'europe', label: 'Europe' },
  { id: 'oceania', label: 'Oceania' },
  { id: 'multiple', label: 'Multiple' },
]

export function labelFor(list, id) {
  const found = list.find((item) => item.id === id)
  return found ? found.label : ''
}

function haystack(cake) {
  return [cake.name, cake.origin, cake.description]
    .filter((part) => typeof part === 'string')
    .join('\n')
    .toLowerCase()
}

export function filterCakes(cakes, query) {
  const list = Array.isArray(cakes) ? cakes : []
  const base = query && typeof query.base === 'string' ? query.base : ''
  const region = query && typeof query.region === 'string' ? query.region : ''
  const q = query && typeof query.q === 'string' ? query.q : ''
  const baseError = base !== '' && !BASES.some((item) => item.id === base)
  const regionError = region !== '' && !REGIONS.some((item) => item.id === region)
  if (baseError || regionError) {
    return { cakes: [], baseError, regionError }
  }
  const needle = trimUnicodeSpace(q).toLowerCase()
  const filtered = list.filter((cake) => {
    if (!cake || typeof cake !== 'object') return false
    if (base && cake.base !== base) return false
    if (region && cake.region !== region) return false
    if (!needle) return true
    return haystack(cake).includes(needle)
  })
  return { cakes: filtered, baseError: false, regionError: false }
}

const HEX = /^#[0-9a-fA-F]{6}$/

function safeHex(value) {
  return typeof value === 'string' && HEX.test(value) ? value.toLowerCase() : ''
}

export function swatchStyle(colors) {
  const crumb = safeHex(colors && colors.crumb)
  const frosting = safeHex(colors && colors.frosting)
  if (!crumb && !frosting) return {}
  const top = frosting || crumb
  const bottom = crumb || frosting
  return {
    backgroundColor: bottom,
    backgroundImage: `linear-gradient(to bottom, ${top} 0%, ${top} 38%, ${bottom} 38%, ${bottom} 100%)`,
  }
}

export function httpsUrl(value) {
  if (typeof value !== 'string' || value === '') return ''
  try {
    const url = new globalThis.URL(value)
    if (url.protocol !== 'https:') return ''
    return url.href
  } catch {
    return ''
  }
}

export function cakeHref(query, id) {
  const params = new globalThis.URLSearchParams()
  if (query.q) params.set('q', query.q)
  if (query.base) params.set('base', query.base)
  if (query.region) params.set('region', query.region)
  params.set('cake', id)
  return `?${params.toString()}`
}
