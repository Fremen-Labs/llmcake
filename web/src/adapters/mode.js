export const isStaticMode = (import.meta.env && import.meta.env.VITE_STATIC_MODE) === '1'

export function staticAssetUrl(path) {
  const base = (import.meta.env && import.meta.env.BASE_URL) ? import.meta.env.BASE_URL : './'
  const norm = base.endsWith('/') ? base : base + '/'
  return norm + 'static-assets/' + path
}
