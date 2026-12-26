export const SLOT_ANCHORS = {
  aura: { top: '8%', left: '50%', transform: 'translateX(-50%)', width: '78%' },
  head: { top: '4%', left: '50%', transform: 'translateX(-50%)', width: '46%' },
  eyewear: { top: '26%', left: '50%', transform: 'translateX(-50%)', width: '52%' },
  neck: { top: '48%', left: '50%', transform: 'translateX(-50%)', width: '44%' },
  hand: { top: '56%', right: '12%', width: '28%' },
  feet: { top: '54%', left: '50%', transform: 'translateX(-50%)', width: '30%' },
}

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

function pct(n) {
  return `${(n / FRAME) * 100}%`
}

function bandBox(data, w, h, y0, y1) {
  let minx = w
  let miny = h
  let maxx = -1
  let maxy = -1
  const top = Math.max(0, y0)
  const bot = Math.min(h, y1)
  for (let y = top; y < bot; y += 1) {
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

function boxCX(box) {
  return (box.minx + box.maxx + 1) / 2
}

function rightHand(data, w, h, y0, y1, minX) {
  let maxx = -1
  const ys = []
  const top = Math.max(0, y0)
  const bot = Math.min(h, y1)
  for (let y = top; y < bot; y += 1) {
    for (let x = Math.max(0, minX); x < w; x += 1) {
      if (data[(y * w + x) * 4 + 3] > 16) {
        if (x > maxx) {
          maxx = x
          ys.length = 0
          ys.push(y)
        } else if (x === maxx) {
          ys.push(y)
        }
      }
    }
  }
  if (maxx < 0 || !ys.length) return null
  return { x: maxx, y: ys[Math.floor(ys.length / 2)] }
}

function medianSpan(data, w, h, y0, y1) {
  const spans = []
  const top = Math.max(0, y0)
  const bot = Math.min(h, y1)
  for (let y = top; y < bot; y += 1) {
    let minx = w
    let maxx = -1
    for (let x = 0; x < w; x += 1) {
      if (data[(y * w + x) * 4 + 3] > 16) {
        if (x < minx) minx = x
        if (x > maxx) maxx = x
      }
    }
    if (maxx >= 0) spans.push(maxx - minx + 1)
  }
  if (!spans.length) return 0
  spans.sort((a, b) => a - b)
  return spans[Math.floor(spans.length / 2)]
}

function rowWidth(data, w, y) {
  let minx = w
  let maxx = -1
  for (let x = 0; x < w; x += 1) {
    if (data[(y * w + x) * 4 + 3] > 16) {
      if (x < minx) minx = x
      if (x > maxx) maxx = x
    }
  }
  return maxx < 0 ? 0 : maxx - minx + 1
}

function findNeckY(data, w, h, full, bh) {
  const sampleBot = Math.min(full.maxy + 1, full.miny + Math.max(6, Math.round(bh * 0.2)))
  const coreW = medianSpan(data, w, h, full.miny, sampleBot) || full.maxx - full.minx + 1
  const start = full.miny + Math.max(4, Math.round(bh * 0.08))
  const end = Math.min(full.maxy, full.miny + Math.round(bh * 0.45))
  let run = 0
  for (let y = start; y <= end; y += 1) {
    if (rowWidth(data, w, y) >= coreW * 1.32) {
      run += 1
      if (run >= 3) return y - 2
    } else {
      run = 0
    }
  }
  return full.miny + Math.round(bh * 0.22)
}

function findHipY(data, w, h, full, bh) {
  const sampleTop = Math.max(full.miny, full.maxy - Math.max(6, Math.round(bh * 0.18)))
  const legW = medianSpan(data, w, h, sampleTop, full.maxy + 1) || 1
  const start = full.maxy - Math.max(4, Math.round(bh * 0.08))
  const end = full.miny + Math.round(bh * 0.4)
  let run = 0
  for (let y = start; y >= end; y -= 1) {
    if (rowWidth(data, w, y) >= legW * 1.45) {
      run += 1
      if (run >= 3) return y + 2
    } else {
      run = 0
    }
  }
  return full.miny + Math.round(bh * 0.62)
}

export function fitFromImageData(data, w, h) {
  const full = bandBox(data, w, h, 0, h)
  if (!full) return null
  const bh = full.maxy - full.miny + 1
  const y = (t) => full.miny + Math.round(bh * t)
  const neckY = findNeckY(data, w, h, full, bh)
  const hipY = Math.max(neckY + 8, findHipY(data, w, h, full, bh))
  const head = bandBox(data, w, h, full.miny, neckY) || full
  const chest = bandBox(data, w, h, neckY, hipY) || full
  const chestBand = bandBox(data, w, h, y(0.4), y(0.68)) || full
  const grip = bandBox(data, w, h, y(0.46), y(0.74)) || chestBand
  const held = rightHand(data, w, h, y(0.3), y(0.78), chestBand.maxx + 1)
  const headW = medianSpan(data, w, h, full.miny, neckY) || head.maxx - head.minx + 1
  const chestW = medianSpan(data, w, h, y(0.4), y(0.68)) || chestBand.maxx - chestBand.minx + 1
  const legsW = medianSpan(data, w, h, hipY, full.maxy + 1) || headW
  const legsWOld = medianSpan(data, w, h, y(0.78), full.maxy + 1) || legsW
  const headH = Math.max(8, neckY - full.miny)
  const torsoH = Math.max(12, hipY - neckY)
  const garmentW = Math.max(28, Math.min(Math.max(legsW * 1.55, headW * 1.05), bh * 0.4))
  const bottomsW = Math.max(28, Math.min(Math.max(legsWOld * 1.45, bh * 0.28), bh * 0.36))
  const bottomsTop = full.miny + Math.round(bh * 0.54)
  const hatH = Math.max(10, Math.round(Math.max(headH * 0.72, headW * 0.7)))
  const phonesH = Math.max(10, Math.round(Math.max(headW * 0.46, headH * 0.36)))
  return {
    head: {
      top: pct(full.miny - Math.round(hatH * 0.64)),
      left: pct(boxCX(head)),
      width: pct(Math.max(18, Math.round(headW * 1.12))),
      height: pct(hatH),
    },
    eyewear: {
      top: pct(full.miny + Math.round(headH * 0.46)),
      left: pct(boxCX(head)),
      width: pct(Math.max(18, Math.round(headW * 2.08))),
      height: pct(phonesH),
    },
    neck: {
      top: pct(neckY),
      left: pct(boxCX(chest)),
      width: pct(Math.max(18, Math.min(Math.round(headW * 1.15), Math.round(bh * 0.36)))),
    },
    clothing: {
      top: pct(neckY),
      left: pct(boxCX(head)),
      width: pct(garmentW),
      height: pct(torsoH),
    },
    hand: {
      top: pct(held ? held.y : grip.miny + (grip.maxy - grip.miny) * 0.08),
      left: pct((held ? held.x : grip.maxx) + 2),
      width: pct(Math.max(20, Math.min(chestW * 0.95, bh * 0.28))),
      grip: true,
    },
    feet: {
      top: pct(bottomsTop),
      left: pct(boxCX(full)),
      width: pct(bottomsW),
      height: pct(Math.max(24, full.maxy - bottomsTop - Math.round(bh * 0.02))),
    },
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
        resolve(fitFromImageData(ctx.getImageData(0, 0, FRAME, FRAME).data, FRAME, FRAME))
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
          fits.push(fitFromImageData(ctx.getImageData(0, 0, FRAME, FRAME).data, FRAME, FRAME))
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

export function overlayStyle(sku, offsets, fit) {
  const row = gearOverlays[sku]
  if (!row) return null
  const fitted = fitForSku(sku, row.slot, fit)
  const anchor = fitted || SLOT_ANCHORS[row.slot]
  const nudge = offsets && offsets[row.slot] ? offsets[row.slot] : { x: 0, y: 0 }
  const ox = (row.offsetX || 0) + (nudge.x || 0)
  const oy = (row.offsetY || 0) + (nudge.y || 0)
  const scale = row.scale || 1
  const garment = Boolean(TOP_SKUS[sku] || BOTTOM_SKUS[sku])
  const parts = []
  if (fitted && fitted.grip) parts.push('translate(-72%, 0)')
  else if (anchor.transform) parts.push(anchor.transform)
  else parts.push('translateX(-50%)')
  if (ox || oy) parts.push(`translate(${ox}%, ${oy}%)`)
  if (scale !== 1) parts.push(`scale(${scale})`)
  return {
    top: anchor.top,
    bottom: anchor.bottom,
    left: anchor.left,
    right: fitted ? undefined : anchor.right,
    width: anchor.width,
    height: garment && fitted && fitted.height ? fitted.height : 'auto',
    aspectRatio: garment && fitted && fitted.height ? 'auto' : undefined,
    transform: parts.join(' ') || undefined,
  }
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

const HAND_GRIPS = {
  pickaxe_diamond: { x: 28, y: 86 },
}

const TOP_SKUS = { 'cozy-apron': true, 'strawberry-bomber': true }
const BOTTOM_SKUS = { 'cargo-pants': true, 'pleated-skirt': true, 'cozy-joggers': true }
const HEAD_SKUS = { 'chef-hat': true }
const EYE_SKUS = { 'studio-headphones': true }
const GARMENT_CANVAS = 32
const GARMENT_CONTENT = {
  'chef-hat': { x: 6, y: 6, w: 20, h: 16 },
  'studio-headphones': { x: 1, y: 9, w: 30, h: 11 },
  'cozy-apron': { x: 6, y: 4, w: 20, h: 24 },
  'strawberry-bomber': { x: 4, y: 8, w: 24, h: 18 },
  'cargo-pants': { x: 6, y: 8, w: 20, h: 20 },
  'pleated-skirt': { x: 4, y: 8, w: 24, h: 20 },
  'cozy-joggers': { x: 6, y: 8, w: 20, h: 18 },
}

function pctNum(value) {
  return value ? parseFloat(value) : 0
}

function fitForSku(sku, slot, fit) {
  if (!fit) return null
  if (HEAD_SKUS[sku] && fit.head) return fit.head
  if (EYE_SKUS[sku] && fit.eyewear) return fit.eyewear
  if (TOP_SKUS[sku] && fit.clothing) return fit.clothing
  if (BOTTOM_SKUS[sku] && fit.feet) return fit.feet
  return slot && fit[slot] ? fit[slot] : null
}

function garmentBoxStyle(sku, fitted) {
  const content = GARMENT_CONTENT[sku]
  if (!content || !fitted.height || !fitted.top) return null
  const boxW = pctNum(fitted.width)
  const boxH = pctNum(fitted.height)
  const imgW = (boxW * GARMENT_CANVAS) / content.w
  const imgH = (boxH * GARMENT_CANVAS) / content.h
  return {
    top: `${pctNum(fitted.top) - (content.y / GARMENT_CANVAS) * imgH}%`,
    width: `${imgW}%`,
    height: `${imgH}%`,
  }
}

export function pngOverlayStyle(item, offsets, fit) {
  if (!item) return {}
  const slot = item.anchor || item.slot
  const sku = item.sku || ''
  const fitted = fitForSku(sku, slot, fit)
  const anchor = fitted || SLOT_ANCHORS[slot] || {}
  const nudge = offsets && offsets[slot] ? offsets[slot] : { x: 0, y: 0 }
  const mapped = Boolean(GARMENT_CONTENT[sku])
  const ox = (mapped ? 0 : item.offset_x || 0) + (nudge.x || 0)
  const oy = (mapped ? 0 : item.offset_y || 0) + (nudge.y || 0)
  const scale = mapped ? 1 : item.scale || 1
  const rot = item.rotation_deg || 0
  const grip = slot === 'hand' ? (HAND_GRIPS[sku] || { x: 50, y: 82 }) : null
  const parts = []
  if (grip) parts.push(`translate(${-grip.x}%, ${-grip.y}%)`)
  else if (slot !== 'hand') parts.push('translate(-50%, 0)')
  else if (anchor.transform) parts.push(anchor.transform)
  if (ox || oy) parts.push(`translate(${ox}%, ${oy}%)`)
  if (scale !== 1) parts.push(`scale(${scale})`)
  if (rot) parts.push(`rotate(${rot}deg)`)
  const style = { transform: parts.join(' ') || undefined }
  if (grip) style.transformOrigin = `${grip.x}% ${grip.y}%`
  if (fitted) {
    const box = mapped ? garmentBoxStyle(sku, fitted) : null
    style.top = (box && box.top) || fitted.top || 'auto'
    style.bottom = box ? 'auto' : fitted.bottom || 'auto'
    style.left = fitted.left
    style.right = 'auto'
    style.width = (box && box.width) || fitted.width
    style.height = (box && box.height) || fitted.height || 'auto'
  }
  return style
}
