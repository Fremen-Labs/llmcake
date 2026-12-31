export function bakeryPathBase() {
  const base = import.meta.env.BASE_URL || '/'
  return (base.endsWith('/') ? base : base + '/') + 'app/'
}
