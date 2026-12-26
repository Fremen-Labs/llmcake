export const SLOT_ANCHORS = {
  aura: { left: 50, top: 50, width: 100, origin: 'center center', z: 0, rotation: 0 },
  head: { left: 50, top: 10, width: 38, origin: 'bottom center', z: 2, rotation: 0 },
  eyewear: { left: 50, top: 28, width: 34, origin: 'center center', z: 2, rotation: 0 },
  neck: { left: 50, top: 48, width: 28, origin: 'top center', z: 2, rotation: 0 },
  hand: { left: 78, top: 58, width: 30, origin: '20% 80%', z: 2, rotation: 0 },
  feet: { left: 50, top: 92, width: 42, origin: 'bottom center', z: 2, rotation: 0 },
  fx: { left: 50, top: 50, width: 100, origin: 'center center', z: 3, rotation: 0 },
}

export const WEARABLE_SLOTS = { head: true, eyewear: true, neck: true, hand: true, feet: true }
export const STAGE_SLOTS = { aura: true, fx: true }

export const gearOverlays = {
  'chef-hat': { slot: 'head', scale: 1 },
  'studio-headphones': { slot: 'eyewear', scale: 1 },
  'sparkle-tattoo': { slot: 'neck', scale: 0.85, offsetX: -22 },
  'pixel-heart-tattoo': { slot: 'neck', scale: 0.85, offsetX: 22 },
  'arcade-sleeve-tattoo': { slot: 'neck', scale: 0.85 },
  'cozy-apron': { slot: 'neck', scale: 1 },
  'strawberry-bomber': { slot: 'neck', scale: 1 },
  'cargo-pants': { slot: 'feet', scale: 1 },
  'pleated-skirt': { slot: 'feet', scale: 1 },
  'cozy-joggers': { slot: 'feet', scale: 1 },
  'desk-plant': { slot: 'hand', scale: 1 },
  'golden-whisk': { slot: 'hand', scale: 1 },
  skateboard: { slot: 'hand', scale: 1.05 },
  'arcade-cabinet': { slot: 'hand', scale: 1 },
  'bonsai-kit': { slot: 'hand', scale: 1 },
  'electric-guitar': { slot: 'hand', scale: 1.05 },
}

const FRAME = 256
const WIDTH_BASE = 0.6
const WIDTH_MIN = 0.75
const WIDTH_MAX = 1.35
const SCALE_MIN = 0.6
const SCALE_MAX = 1.5

function clamp(n, lo, hi) {
  return Math.min(hi, Math.max(lo, n))
}

function pxToPct(n) {
  return (n / FRAME) * 100
}

function finite(n) {
  return typeof n === 'number' && Number.isFinite(n)
}

function bandBox(data, w, h) {
  let minx = w
  let miny = h
  let maxx = -1
  let maxy = -1
  for (let y = 0; y < h; y += 1) {
    for (let x = 0; x < w; x += 1) {
      if (data[(y * w + x) * 4 + 3] > 16) {
        if (x < minx) minx = x
        if (y < miny) miny = y
        if (x > maxx) maxx = x
        if (y > maxy) maxy = y
      }
    }
  }
  if (maxx < 0) return null
  return { minx, miny, maxx, maxy }
}

export function boundsFromImageData(data, w, h) {
  const box = bandBox(data, w, h)
  if (!box) return null
  const width = box.maxx - box.minx + 1
  const height = box.maxy - box.miny + 1
  if (width <= 0 || height <= 0) return null
  return {
    min_x: box.minx,
    max_x: box.maxx,
    min_y: box.miny,
    max_y: box.maxy,
    width_ratio: width / FRAME,
    height_ratio: height / FRAME,
    center_x: (box.minx + box.maxx + 1) / 2,
  }
}

export function boundsOK(bounds) {
  if (!bounds) return false
  const keys = ['min_x', 'max_x', 'min_y', 'max_y', 'width_ratio', 'height_ratio', 'center_x']
  for (const key of keys) {
    if (!finite(bounds[key])) return false
  }
  return bounds.max_x >= bounds.min_x && bounds.max_y >= bounds.min_y && bounds.width_ratio > 0 && bounds.height_ratio > 0
}

export function resolveCharNudge(raw) {
  if (!raw || typeof raw !== 'object') return { dx: 0, dy: 0, scale: 1 }
  const hasNew = raw.dx != null || raw.dy != null || raw.scale != null
  if (hasNew) {
    const scale = raw.scale == null || raw.scale === 0 ? 1 : Number(raw.scale)
    return {
      dx: finite(Number(raw.dx)) ? Number(raw.dx) : 0,
      dy: finite(Number(raw.dy)) ? Number(raw.dy) : 0,
      scale: finite(scale) && scale > 0 ? scale : 1,
    }
  }
  return {
    dx: finite(Number(raw.x)) ? Number(raw.x) : 0,
    dy: finite(Number(raw.y)) ? Number(raw.y) : 0,
    scale: 1,
  }
}

function widthScale(bounds) {
  const ratio = boundsOK(bounds) ? bounds.width_ratio : WIDTH_BASE
  return clamp(ratio / WIDTH_BASE, WIDTH_MIN, WIDTH_MAX)
}

function slotBox(slot, baseline) {
  const spec = SLOT_ANCHORS[slot] || SLOT_ANCHORS.neck
  const cx = boundsOK(baseline) ? pxToPct(baseline.center_x) : 50
  const wScale = widthScale(baseline)
  let left = cx
  if (slot === 'hand') left = cx + (spec.left - 50) * wScale
  let top = spec.top
  if (slot === 'head' && boundsOK(baseline)) {
    top = spec.top + (pxToPct(baseline.min_y) - spec.top)
  }
  return { left, top, width: spec.width, origin: spec.origin, z: spec.z, rotation: spec.rotation || 0 }
}

function frameDelta(current, baseline) {
  if (!boundsOK(current) || !boundsOK(baseline)) return { x: 0, y: 0 }
  return {
    x: pxToPct(current.center_x) - pxToPct(baseline.center_x),
    y: pxToPct(current.min_y) - pxToPct(baseline.min_y),
  }
}

function overlayBox(slot, item, offsets, current, baseline) {
  const spec = SLOT_ANCHORS[slot]
  if (!spec) return null
  if (STAGE_SLOTS[slot]) {
    return {
      top: `${spec.top}%`,
      left: `${spec.left}%`,
      width: `${spec.width}%`,
      transform: 'translate(-50%, -50%)',
      transformOrigin: spec.origin,
      zIndex: String(spec.z),
    }
  }
  const box = slotBox(slot, baseline)
  const nudge = resolveCharNudge(offsets && offsets[slot])
  const delta = frameDelta(current, baseline)
  const itemDX = item && finite(Number(item.offset_x)) ? Number(item.offset_x) : 0
  const itemDY = item && finite(Number(item.offset_y)) ? Number(item.offset_y) : 0
  const itemScale = item && finite(Number(item.scale)) && Number(item.scale) !== 0 ? Number(item.scale) : 1
  const itemRot = item && finite(Number(item.rotation_deg)) ? Number(item.rotation_deg) : 0
  const left = box.left + itemDX + nudge.dx + delta.x
  const top = box.top + itemDY + nudge.dy + delta.y
  const scale = clamp(widthScale(baseline) * itemScale * nudge.scale, SCALE_MIN, SCALE_MAX)
  const rot = box.rotation + itemRot
  const parts = []
  if (slot === 'hand') parts.push('translate(-20%, -80%)')
  else parts.push('translate(-50%, 0)')
  if (scale !== 1) parts.push(`scale(${scale})`)
  if (rot) parts.push(`rotate(${rot}deg)`)
  return {
    top: `${top}%`,
    left: `${left}%`,
    width: `${box.width}%`,
    height: 'auto',
    transform: parts.join(' '),
    transformOrigin: box.origin,
    zIndex: String(box.z),
  }
}

export function portraitSrc(character, cacheKey) {
  const v = cacheKey || 0
  if (character) return `/v1/avatar/portraits/${character}.png?v=${v}`
  return `/v1/avatar.png?v=${v}`
}

export function spriteSrc(character, clip, cacheKey, currentSprite) {
  const v = cacheKey || 0
  const action = clip || 'idle'
  if (currentSprite) return `/v1/avatar/sprite.png?action=${action}&v=${v}`
  if (character) return `/v1/avatar/sprites/${character}/${action}.png?v=${v}`
  return ''
}

export function spriteFrameIndex(elapsed, duration, frames, loop) {
  const n = Math.max(1, frames || 1)
  const d = Math.max(1, duration || 1)
  if (elapsed <= 0) return 0
  if (!loop && elapsed >= d) return n - 1
  const t = loop ? elapsed % d : elapsed
  return Math.min(n - 1, Math.floor((t / d) * n))
}

export function measureAvatarFit(src) {
  return new Promise((resolve) => {
    if (typeof globalThis.Image === 'undefined' || !globalThis.document) {
      resolve(null)
      return
    }
    const img = new globalThis.Image()
    img.onload = () => {
      try {
        const canvas = globalThis.document.createElement('canvas')
        canvas.width = FRAME
        canvas.height = FRAME
        const ctx = canvas.getContext('2d', { willReadFrequently: true })
        if (!ctx) {
          resolve(null)
          return
        }
        const sw = Math.min(img.naturalWidth || FRAME, FRAME)
        const sh = Math.min(img.naturalHeight || FRAME, FRAME)
        ctx.drawImage(img, 0, 0, sw, sh, 0, 0, FRAME, FRAME)
        resolve(boundsFromImageData(ctx.getImageData(0, 0, FRAME, FRAME).data, FRAME, FRAME))
      } catch {
        resolve(null)
      }
    }
    img.onerror = () => resolve(null)
    img.src = src
  })
}

export function measureSpriteFits(src, frames) {
  return new Promise((resolve) => {
    if (!src || typeof globalThis.Image === 'undefined' || !globalThis.document) {
      resolve(null)
      return
    }
    const img = new globalThis.Image()
    img.onload = () => {
      try {
        const n = Math.max(1, frames || 1)
        const fw = Math.max(1, Math.floor((img.naturalWidth || FRAME) / n))
        const fh = img.naturalHeight || FRAME
        const canvas = globalThis.document.createElement('canvas')
        canvas.width = FRAME
        canvas.height = FRAME
        const ctx = canvas.getContext('2d', { willReadFrequently: true })
        if (!ctx) {
          resolve(null)
          return
        }
        const fits = []
        for (let i = 0; i < n; i += 1) {
          ctx.clearRect(0, 0, FRAME, FRAME)
          ctx.drawImage(img, i * fw, 0, fw, fh, 0, 0, FRAME, FRAME)
          fits.push(boundsFromImageData(ctx.getImageData(0, 0, FRAME, FRAME).data, FRAME, FRAME))
        }
        resolve(fits)
      } catch {
        resolve(null)
      }
    }
    img.onerror = () => resolve(null)
    img.src = src
  })
}

export function overlayStyle(sku, offsets, fit, baseline) {
  const row = gearOverlays[sku]
  if (!row) return null
  const item = {
    offset_x: row.offsetX || 0,
    offset_y: row.offsetY || 0,
    scale: row.scale || 1,
    rotation_deg: 0,
  }
  return overlayBox(row.slot, item, offsets, fit, baseline || fit)
}

export const gearGlyphs = {
  'chef-hat': [
    [3, 3, 10, 6, '#fff7ea', true],
    [2, 6, 2, 3, '#fff7ea', true],
    [12, 6, 2, 3, '#fff7ea', true],
    [3, 9, 10, 3, '#f3e6d3', true],
  ],
  'studio-headphones': [
    [1, 4, 3, 9, '#2ec4ff', true],
    [12, 4, 3, 9, '#2ec4ff', true],
  ],
  'sparkle-tattoo': [
    [7, 3, 2, 2, '#ffc82c', false],
    [5, 5, 6, 2, '#ffc82c', false],
    [7, 7, 2, 4, '#ffc82c', false],
  ],
  'pixel-heart-tattoo': [
    [4, 4, 3, 2, '#ff4d8d', false],
    [9, 4, 3, 2, '#ff4d8d', false],
    [3, 6, 10, 3, '#ff4d8d', false],
    [5, 9, 6, 2, '#ff4d8d', false],
    [7, 11, 2, 2, '#ff4d8d', false],
  ],
  'arcade-sleeve-tattoo': [
    [2, 4, 3, 3, '#2ec4ff', true],
    [11, 4, 3, 3, '#ffc82c', true],
    [6, 8, 4, 3, '#ff4d8d', true],
  ],
  'cozy-apron': [
    [5, 1, 2, 3, '#ffe0a3', true],
    [9, 1, 2, 3, '#ffe0a3', true],
    [3, 4, 10, 10, '#ffe0a3', true],
    [6, 8, 4, 3, '#ffc82c', true],
  ],
  'strawberry-bomber': [
    [2, 3, 12, 10, '#ff4d8d', true],
    [2, 3, 3, 10, '#fff7ea', true],
    [11, 3, 3, 10, '#fff7ea', true],
  ],
  'cargo-pants': [
    [3, 3, 10, 3, '#6f7d52', true],
    [3, 6, 4, 8, '#6f7d52', true],
    [9, 6, 4, 8, '#6f7d52', true],
  ],
  'pleated-skirt': [
    [4, 3, 8, 3, '#ff4d8d', true],
    [2, 6, 12, 8, '#ff4d8d', true],
    [5, 6, 2, 8, '#fff7ea', false],
    [9, 6, 2, 8, '#2ec4ff', false],
  ],
  'cozy-joggers': [
    [3, 3, 10, 3, '#2ec4ff', true],
    [3, 6, 4, 7, '#2ec4ff', true],
    [9, 6, 4, 7, '#2ec4ff', true],
  ],
  'desk-plant': [
    [5, 2, 6, 4, '#2ec4ff', true],
    [7, 6, 2, 3, '#6b4423', false],
    [4, 9, 8, 5, '#ff4d8d', true],
  ],
  'golden-whisk': [
    [7, 2, 2, 8, '#ffc82c', true],
    [4, 3, 8, 1, '#ffc82c', false],
    [5, 10, 6, 4, '#ffc82c', true],
  ],
  skateboard: [
    [1, 6, 14, 3, '#2ec4ff', true],
    [3, 10, 2, 2, '#ffc82c', true],
    [11, 10, 2, 2, '#ffc82c', true],
  ],
  'arcade-cabinet': [
    [4, 1, 8, 14, '#ff4d8d', true],
    [5, 3, 6, 4, '#2ec4ff', true],
  ],
  'bonsai-kit': [
    [7, 6, 2, 5, '#6b4423', false],
    [4, 2, 8, 5, '#2ec4ff', true],
    [4, 11, 8, 3, '#2ec4ff', true],
  ],
  'electric-guitar': [
    [7, 1, 2, 7, '#ffc82c', true],
    [4, 8, 8, 6, '#ff4d8d', true],
  ],
}

export function equippedIdsFromState(equipped) {
  if (!equipped || typeof equipped !== 'object') return []
  return Object.keys(equipped)
    .map((slot) => equipped[slot] && (equipped[slot].sku || equipped[slot].id))
    .filter(Boolean)
}

export function overlaysFromState(equipped) {
  if (!equipped || typeof equipped !== 'object') return []
  return Object.keys(equipped)
    .map((slot) => equipped[slot])
    .filter((row) => row && row.url && (row.anchor || row.slot))
}

export function overlaysFromManifest(ids, items) {
  if (!Array.isArray(ids) || !Array.isArray(items)) return []
  const bySku = {}
  for (const row of items) {
    if (row && row.sku) bySku[row.sku] = row
  }
  return ids.map((id) => bySku[id]).filter((row) => row && row.url && row.slot)
}

export function pngOverlayStyle(item, offsets, fit, baseline) {
  if (!item) return {}
  const slot = item.anchor || item.slot
  return overlayBox(slot, item, offsets, fit, baseline || fit) || {}
}
