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
  'ball-cap': { slot: 'head', scale: 1 },
  'round-glasses': { slot: 'eyewear', scale: 1 },
  'jean-vest': { slot: 'neck', scale: 1 },
  'crumb-tattoo': { slot: 'neck', scale: 0.85, offsetX: -22 },
  'apron-skirt': { slot: 'feet', scale: 1 },
  'coffee-mug': { slot: 'hand', scale: 1 },
  spatula: { slot: 'hand', scale: 1 },
  beanie: { slot: 'head', scale: 1 },
  'bucket-hat': { slot: 'head', scale: 1 },
  visor: { slot: 'head', scale: 1 },
  bandana: { slot: 'head', scale: 1 },
  'paper-toque': { slot: 'head', scale: 1 },
  beret: { slot: 'head', scale: 1 },
  'headband-ears': { slot: 'head', scale: 1 },
  'party-cone': { slot: 'head', scale: 1 },
  'chef-cloche': { slot: 'head', scale: 1 },
  'crown-crumb': { slot: 'head', scale: 1 },
  'sleep-mask': { slot: 'eyewear', scale: 1 },
  'pixel-shades': { slot: 'eyewear', scale: 1 },
  'safety-goggles': { slot: 'eyewear', scale: 1 },
  'visor-tint': { slot: 'eyewear', scale: 1 },
  'heart-frames': { slot: 'eyewear', scale: 1 },
  earmuffs: { slot: 'eyewear', scale: 1 },
  'gold-monocle': { slot: 'eyewear', scale: 1 },
  aviators: { slot: 'eyewear', scale: 1 },
  'work-shirt': { slot: 'neck', scale: 1 },
  hoodie: { slot: 'neck', scale: 1 },
  cardigan: { slot: 'neck', scale: 1 },
  'baker-coat': { slot: 'neck', scale: 1 },
  'overalls-bib': { slot: 'neck', scale: 1 },
  pinafore: { slot: 'neck', scale: 1 },
  raincoat: { slot: 'neck', scale: 1 },
  'puffer-vest': { slot: 'neck', scale: 1 },
  'varsity-letter': { slot: 'neck', scale: 1 },
  cape: { slot: 'neck', scale: 1 },
  'trench-coat': { slot: 'neck', scale: 1 },
  'jean-shorts': { slot: 'feet', scale: 1 },
  'baker-trousers': { slot: 'feet', scale: 1 },
  'track-pants': { slot: 'feet', scale: 1 },
  'overall-pants': { slot: 'feet', scale: 1 },
  'denim-skirt': { slot: 'feet', scale: 1 },
  'tennis-skirt': { slot: 'feet', scale: 1 },
  'cargo-shorts': { slot: 'feet', scale: 1 },
  'painter-pants': { slot: 'feet', scale: 1 },
  tutu: { slot: 'feet', scale: 1 },
  culottes: { slot: 'feet', scale: 1 },
  'skater-skirt': { slot: 'feet', scale: 1 },
  'wide-leg-jeans': { slot: 'feet', scale: 1 },
  'maxi-skirt': { slot: 'feet', scale: 1 },
  'sprinkle-mark': { slot: 'neck', scale: 0.85, offsetX: -22 },
  'star-stamp': { slot: 'neck', scale: 0.85, offsetX: 22 },
  'whisk-tattoo': { slot: 'neck', scale: 0.85, offsetX: 22 },
  'controller-tattoo': { slot: 'neck', scale: 0.85 },
  'doughnut-crest': { slot: 'neck', scale: 0.85 },
  'arcade-cuff': { slot: 'neck', scale: 0.85 },
  'rolling-pin-sleeve': { slot: 'neck', scale: 0.85 },
  'frosting-sleeve': { slot: 'neck', scale: 0.85 },
  'recipe-book': { slot: 'hand', scale: 1 },
  'rolling-pin': { slot: 'hand', scale: 1 },
  'timer-egg': { slot: 'hand', scale: 1 },
  'piping-bag': { slot: 'hand', scale: 1 },
  cartridge: { slot: 'hand', scale: 1 },
  'desk-lamp': { slot: 'hand', scale: 1 },
  'mug-warmer': { slot: 'hand', scale: 1 },
  'floppy-disk': { slot: 'hand', scale: 1 },
  'donut-box': { slot: 'hand', scale: 1 },
  'yarn-ball': { slot: 'hand', scale: 1 },
  'jump-rope': { slot: 'hand', scale: 1 },
  'stylus-pen': { slot: 'hand', scale: 1 },
  'handheld-console': { slot: 'hand', scale: 1 },
  'paint-palette': { slot: 'hand', scale: 1 },
  ukulele: { slot: 'hand', scale: 1 },
  'fishing-rod': { slot: 'hand', scale: 1 },
  keytar: { slot: 'hand', scale: 1 },
  'trophy-cup': { slot: 'hand', scale: 1 },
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

function pct(n) {
  return `${(n / FRAME) * 100}%`
}

function bandBoxRange(data, w, h, y0, y1) {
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

function findShoulderY(data, w, h, full, bh) {
  const torsoW = medianSpan(data, w, h, full.miny + Math.round(bh * 0.52), full.miny + Math.round(bh * 0.78)) || 1
  const target = Math.max(12, Math.round(torsoW * 0.58))
  const need = Math.max(5, Math.round(bh * 0.035))
  const peakNeed = Math.max(14, Math.round(torsoW * 0.45))
  const neckStart = full.miny + Math.round(bh * 0.16)
  const neckEnd = Math.min(full.maxy, full.miny + Math.round(bh * 0.58))
  let peak = 0
  for (let y = full.miny; y < neckStart; y += 1) {
    const rw = rowWidth(data, w, y)
    if (rw > peak) peak = rw
  }
  let neck = null
  let dropRun = 0
  for (let y = neckStart; y <= neckEnd; y += 1) {
    const rw = rowWidth(data, w, y)
    if (rw > peak) {
      peak = rw
      dropRun = 0
    } else if (neck == null && peak >= peakNeed && rw > 0 && rw <= peak * 0.7) {
      dropRun += 1
      if (dropRun >= 2) neck = y - 1
    } else {
      dropRun = 0
    }
  }
  const start = neck != null ? neck : full.miny + Math.round(bh * 0.22)
  const end = Math.min(full.maxy, full.miny + Math.round(bh * 0.78))
  let run = 0
  for (let y = start; y <= end; y += 1) {
    if (rowWidth(data, w, y) >= target) {
      run += 1
      if (run >= need) return y - need + 1
    } else {
      run = 0
    }
  }
  return start
}

function pixLum(data, i) {
  return 0.2126 * data[i] + 0.7152 * data[i + 1] + 0.0722 * data[i + 2]
}

function findEyes(data, w, h, full, bh) {
  const y0 = full.miny
  const y1 = Math.min(h - 1, full.miny + Math.max(16, Math.round(bh * 0.36)))
  let hminx = w
  let hmaxx = -1
  const lums = []
  for (let y = y0; y <= y1; y += 1) {
    for (let x = 0; x < w; x += 1) {
      const i = (y * w + x) * 4
      if (data[i + 3] <= 16) continue
      if (x < hminx) hminx = x
      if (x > hmaxx) hmaxx = x
      lums.push(pixLum(data, i))
    }
  }
  if (hmaxx < 0 || !lums.length) return null
  lums.sort((a, b) => a - b)
  const med = lums[Math.floor(lums.length / 2)]
  const thresh = Math.min(88, Math.max(48, med * 0.62))
  const dark = new Set()
  for (let y = y0; y <= y1; y += 1) {
    for (let x = hminx; x <= hmaxx; x += 1) {
      const i = (y * w + x) * 4
      if (data[i + 3] <= 16) continue
      const lum = pixLum(data, i)
      if (lum > thresh && Math.max(data[i], data[i + 1], data[i + 2]) > thresh + 8) continue
      let outline = false
      const neigh = [[1, 0], [-1, 0], [0, 1], [0, -1]]
      for (const [dx, dy] of neigh) {
        const nx = x + dx
        const ny = y + dy
        if (nx < 0 || ny < 0 || nx >= w || ny >= h || data[(ny * w + nx) * 4 + 3] <= 16) {
          outline = true
          break
        }
      }
      if (!outline) dark.add(y * w + x)
    }
  }
  const seen = new Set()
  const blobs = []
  for (const start of dark) {
    if (seen.has(start)) continue
    const stack = [start]
    seen.add(start)
    const cells = []
    while (stack.length) {
      const key = stack.pop()
      cells.push(key)
      const x = key % w
      const y = (key - x) / w
      for (let dy = -1; dy <= 1; dy += 1) {
        for (let dx = -1; dx <= 1; dx += 1) {
          if (!dx && !dy) continue
          const nx = x + dx
          const ny = y + dy
          if (nx < 0 || ny < 0 || nx >= w || ny >= h) continue
          const nk = ny * w + nx
          if (dark.has(nk) && !seen.has(nk)) {
            seen.add(nk)
            stack.push(nk)
          }
        }
      }
    }
    let minx = w
    let miny = h
    let maxx = -1
    let maxy = -1
    for (const key of cells) {
      const x = key % w
      const y = (key - x) / w
      if (x < minx) minx = x
      if (y < miny) miny = y
      if (x > maxx) maxx = x
      if (y > maxy) maxy = y
    }
    const bw = maxx - minx + 1
    const bhgt = maxy - miny + 1
    if (cells.length < 4 || cells.length > 90 || bw > 16 || bhgt > 12) continue
    blobs.push({
      n: cells.length,
      minx,
      maxx,
      miny,
      maxy,
      cx: (minx + maxx + 1) / 2,
      cy: (miny + maxy + 1) / 2,
    })
  }
  const cx = (hminx + hmaxx + 1) / 2
  const headW = hmaxx - hminx + 1
  const maxGap = Math.max(16, headW - 4)
  const bandH = Math.max(1, y1 - y0)
  const pairs = []
  for (let i = 0; i < blobs.length; i += 1) {
    for (let j = i + 1; j < blobs.length; j += 1) {
      const a = blobs[i]
      const b = blobs[j]
      const left = a.cx < b.cx ? a : b
      const right = a.cx < b.cx ? b : a
      if (left.cx >= cx || right.cx <= cx) continue
      if (Math.abs(left.cy - right.cy) > 4) continue
      if (Math.abs(left.n - right.n) > Math.max(8, 0.9 * Math.max(left.n, right.n))) continue
      const gap = right.minx - left.maxx - 1
      if (gap < 2 || gap > maxGap) continue
      if (left.n + right.n < 8) continue
      const ey = Math.round((left.cy + right.cy) / 2)
      let holes = 0
      for (let x = left.maxx + 1; x < right.minx; x += 1) {
        if (data[(ey * w + x) * 4 + 3] <= 16) holes += 1
      }
      if (holes > 1) continue
      if ((ey - y0) / bandH < 0.15 && (left.n < 12 || right.n < 12)) continue
      pairs.push({ ey, gap, left, right })
    }
  }
  if (!pairs.length) return null
  pairs.sort((a, b) => a.ey - b.ey || a.gap - b.gap)
  const topY = pairs[0].ey
  const same = pairs.filter((pair) => Math.abs(pair.ey - topY) <= 3)
  same.sort((a, b) => a.gap - b.gap || Math.abs((a.left.cx + a.right.cx) / 2 - cx) - Math.abs((b.left.cx + b.right.cx) / 2 - cx))
  const pick = same[0]
  if (!standardEyePair(pick.left, pick.right, pick.gap)) return null
  return {
    minx: pick.left.minx,
    maxx: pick.right.maxx,
    miny: Math.min(pick.left.miny, pick.right.miny),
    maxy: Math.max(pick.left.maxy, pick.right.maxy),
  }
}

function standardEyePair(left, right, gap) {
  const lw = left.maxx - left.minx + 1
  const rw = right.maxx - right.minx + 1
  const lh = left.maxy - left.miny + 1
  const rh = right.maxy - right.miny + 1
  if (lw < 2 || lw > 6 || rw < 2 || rw > 6) return false
  if (lh < 2 || lh > 6 || rh < 2 || rh > 6) return false
  if (Math.abs(lw - rw) > 1 || Math.abs(lh - rh) > 1) return false
  if (gap < 8 || gap > 16) return false
  const span = right.maxx - left.minx + 1
  return span >= 14 && span <= 26
}

function glassesFitFromEyes(eyes) {
  const eyeW = eyes.maxx - eyes.minx + 1
  const eyeH = eyes.maxy - eyes.miny + 1
  const padX = Math.max(3, Math.round(eyeW * 0.18))
  const padY = Math.max(2, Math.round(eyeH * 0.45))
  return {
    top: pct(eyes.miny - padY),
    left: pct((eyes.minx + eyes.maxx + 1) / 2),
    width: pct(eyeW + padX * 2),
    height: pct(eyeH + padY * 2),
  }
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
  const full = bandBoxRange(data, w, h, 0, h)
  const bounds = boundsFromImageData(data, w, h)
  if (!full || !bounds) return null
  const bh = full.maxy - full.miny + 1
  const y = (t) => full.miny + Math.round(bh * t)
  const neckY = findNeckY(data, w, h, full, bh)
  const hipY = Math.max(neckY + 8, findHipY(data, w, h, full, bh))
  const shoulderY = Math.min(hipY - 8, Math.max(full.miny, findShoulderY(data, w, h, full, bh)))
  const shoulderBot = Math.min(hipY, shoulderY + Math.max(6, Math.round(bh * 0.08)))
  const head = bandBoxRange(data, w, h, full.miny, neckY) || full
  const chest = bandBoxRange(data, w, h, neckY, hipY) || full
  const shoulders = bandBoxRange(data, w, h, shoulderY, shoulderBot) || chest
  const chestBand = bandBoxRange(data, w, h, y(0.4), y(0.68)) || full
  const grip = bandBoxRange(data, w, h, y(0.46), y(0.74)) || chestBand
  const held = rightHand(data, w, h, y(0.3), y(0.78), chestBand.maxx + 1)
  const headW = medianSpan(data, w, h, full.miny, neckY) || head.maxx - head.minx + 1
  const chestW = medianSpan(data, w, h, y(0.4), y(0.68)) || chestBand.maxx - chestBand.minx + 1
  const legsW = medianSpan(data, w, h, hipY, full.maxy + 1) || headW
  const legsWOld = medianSpan(data, w, h, y(0.78), full.maxy + 1) || legsW
  const headH = Math.max(8, neckY - full.miny)
  const torsoH = Math.max(12, hipY - neckY)
  const shoulderW = medianSpan(data, w, h, shoulderY, shoulderBot) || chestW
  const garmentW = Math.max(28, Math.min(Math.max(legsW * 1.55, headW * 1.05), bh * 0.4))
  const bottomsW = Math.max(28, Math.min(Math.max(legsWOld * 1.45, bh * 0.28), bh * 0.36))
  const bottomsTop = full.miny + Math.round(bh * 0.54)
  const hatH = Math.max(10, Math.round(Math.max(headH * 0.72, headW * 0.7)))
  const phonesH = Math.max(10, Math.round(Math.max(headW * 0.46, headH * 0.36)))
  const eyes = findEyes(data, w, h, full, bh)
  return {
    ...bounds,
    glasses: eyes ? glassesFitFromEyes(eyes) : undefined,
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
    cape: {
      top: pct(shoulderY),
      left: pct(boxCX(shoulders)),
      width: pct(Math.max(22, Math.round(shoulderW * 1.18))),
      height: pct(Math.max(16, hipY - shoulderY)),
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
  else if (slot === 'feet') parts.push('translate(-50%, -100%)')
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


const HAND_GRIPS = {
  pickaxe_diamond: { x: 28, y: 86 },
}
const HEAD_SKUS = { 'chef-hat': true, 'ball-cap': true, 'beanie': true, 'bucket-hat': true, 'visor': true, 'bandana': true, 'paper-toque': true, 'beret': true, 'headband-ears': true, 'party-cone': true, 'chef-cloche': true, 'crown-crumb': true }
const EYE_SKUS = { 'studio-headphones': true, 'round-glasses': true, 'sleep-mask': true, 'pixel-shades': true, 'safety-goggles': true, 'visor-tint': true, 'heart-frames': true, 'earmuffs': true, 'gold-monocle': true, 'aviators': true }
const GLASS_SKUS = { 'round-glasses': true, 'sleep-mask': true, 'pixel-shades': true, 'safety-goggles': true, 'visor-tint': true, 'heart-frames': true, 'gold-monocle': true, aviators: true }
const TOP_SKUS = { 'cozy-apron': true, 'strawberry-bomber': true, 'jean-vest': true, 'work-shirt': true, 'hoodie': true, 'cardigan': true, 'baker-coat': true, 'overalls-bib': true, 'pinafore': true, 'raincoat': true, 'puffer-vest': true, 'varsity-letter': true, 'trench-coat': true }
const VEST_APRON_SKUS = { 'cozy-apron': true, 'jean-vest': true, 'puffer-vest': true, pinafore: true, 'overalls-bib': true }
const COAT_SKUS = { 'strawberry-bomber': true, 'work-shirt': true, hoodie: true, cardigan: true, 'baker-coat': true, raincoat: true, 'varsity-letter': true, 'trench-coat': true }
const BOTTOM_SKUS = { 'cargo-pants': true, 'pleated-skirt': true, 'cozy-joggers': true, 'apron-skirt': true, 'jean-shorts': true, 'baker-trousers': true, 'track-pants': true, 'overall-pants': true, 'denim-skirt': true, 'tennis-skirt': true, 'cargo-shorts': true, 'painter-pants': true, 'tutu': true, 'culottes': true, 'skater-skirt': true, 'wide-leg-jeans': true, 'maxi-skirt': true }
const TATTOO_SKUS = { 'sparkle-tattoo': true, 'crumb-tattoo': true, 'pixel-heart-tattoo': true, 'arcade-sleeve-tattoo': true, 'sprinkle-mark': true, 'star-stamp': true, 'whisk-tattoo': true, 'controller-tattoo': true, 'doughnut-crest': true, 'arcade-cuff': true, 'rolling-pin-sleeve': true, 'frosting-sleeve': true }
const TATTOO_CHEST = 0.52
const GARMENT_CONTENT = {
  'chef-hat': { x: 6, y: 6, w: 20, h: 16 },
  'studio-headphones': { x: 1, y: 9, w: 30, h: 11 },
  'cozy-apron': { x: 6, y: 4, w: 20, h: 24 },
  'strawberry-bomber': { x: 4, y: 8, w: 24, h: 18 },
  'cargo-pants': { x: 6, y: 8, w: 20, h: 20 },
  'pleated-skirt': { x: 4, y: 8, w: 24, h: 20 },
  'cozy-joggers': { x: 6, y: 8, w: 20, h: 18 },
  'ball-cap': { x: 3, y: 3, w: 26, h: 19 },
  'round-glasses': { x: 2, y: 9, w: 28, h: 11 },
  'jean-vest': { x: 6, y: 4, w: 20, h: 24 },
  'apron-skirt': { x: 4, y: 8, w: 24, h: 20 },
  beanie: { x: 7, y: 6, w: 18, h: 16 },
  'bucket-hat': { x: 3, y: 7, w: 26, h: 15 },
  visor: { x: 3, y: 13, w: 26, h: 9 },
  bandana: { x: 6, y: 12, w: 21, h: 10 },
  'paper-toque': { x: 8, y: 3, w: 16, h: 19 },
  beret: { x: 7, y: 7, w: 19, h: 15 },
  'headband-ears': { x: 6, y: 7, w: 20, h: 15 },
  'party-cone': { x: 6, y: 4, w: 21, h: 18 },
  'chef-cloche': { x: 3, y: 2, w: 26, h: 20 },
  'crown-crumb': { x: 6, y: 6, w: 20, h: 16 },
  'sleep-mask': { x: 4, y: 11, w: 24, h: 8 },
  'pixel-shades': { x: 3, y: 11, w: 26, h: 7 },
  'safety-goggles': { x: 3, y: 10, w: 26, h: 8 },
  'visor-tint': { x: 3, y: 11, w: 26, h: 7 },
  'heart-frames': { x: 4, y: 10, w: 24, h: 8 },
  earmuffs: { x: 3, y: 9, w: 26, h: 11 },
  'gold-monocle': { x: 2, y: 8, w: 28, h: 13 },
  aviators: { x: 3, y: 11, w: 26, h: 7 },
  'work-shirt': { x: 6, y: 4, w: 20, h: 24 },
  hoodie: { x: 6, y: 4, w: 20, h: 24 },
  cardigan: { x: 6, y: 4, w: 20, h: 24 },
  'baker-coat': { x: 6, y: 4, w: 20, h: 24 },
  'overalls-bib': { x: 8, y: 4, w: 16, h: 24 },
  pinafore: { x: 7, y: 4, w: 18, h: 24 },
  raincoat: { x: 6, y: 4, w: 20, h: 24 },
  'puffer-vest': { x: 6, y: 4, w: 20, h: 24 },
  'varsity-letter': { x: 6, y: 4, w: 20, h: 24 },
  cape: { x: 5, y: 8, w: 22, h: 20 },
  'trench-coat': { x: 6, y: 4, w: 20, h: 24 },
  'jean-shorts': { x: 7, y: 8, w: 18, h: 14 },
  'baker-trousers': { x: 7, y: 9, w: 18, h: 19 },
  'track-pants': { x: 7, y: 9, w: 18, h: 19 },
  'overall-pants': { x: 7, y: 9, w: 18, h: 19 },
  'denim-skirt': { x: 5, y: 8, w: 22, h: 16 },
  'tennis-skirt': { x: 5, y: 8, w: 22, h: 16 },
  'cargo-shorts': { x: 7, y: 8, w: 18, h: 14 },
  'painter-pants': { x: 7, y: 9, w: 18, h: 19 },
  tutu: { x: 3, y: 8, w: 26, h: 16 },
  culottes: { x: 7, y: 8, w: 18, h: 14 },
  'skater-skirt': { x: 5, y: 8, w: 22, h: 16 },
  'wide-leg-jeans': { x: 7, y: 9, w: 18, h: 19 },
  'maxi-skirt': { x: 5, y: 9, w: 22, h: 19 },
}

const GARMENT_CANVAS = 32
const STRAP_BODY_Y = { 'overalls-bib': 12, pinafore: 12, 'cozy-apron': 10, 'jean-vest': 6, 'puffer-vest': 10 }

function pctNum(value) {
  return value ? parseFloat(value) : 0
}

function tattooFit(fit) {
  const neck = fit && fit.neck
  if (!neck) return null
  let top = pctNum(neck.top)
  const glasses = fit.glasses
  if (glasses && glasses.top && glasses.height) {
    const glassesH = pctNum(glasses.height)
    top = Math.max(top, pctNum(glasses.top) + glassesH + Math.max(6, glassesH))
  } else if (boundsOK(fit)) {
    top = Math.max(top, pxToPct(fit.min_y) + fit.height_ratio * 100 * TATTOO_CHEST)
  }
  return { ...neck, top: `${top}%` }
}

function fitForSku(sku, slot, fit) {
  if (!fit || !fit.head) return null
  if (HEAD_SKUS[sku] && fit.head) return fit.head
  if (GLASS_SKUS[sku] && fit.glasses) return fit.glasses
  if (EYE_SKUS[sku] && fit.eyewear) return fit.eyewear
  if (sku === 'cape' && fit.cape) return fit.cape
  if (TOP_SKUS[sku] && fit.clothing) return fit.clothing
  if (BOTTOM_SKUS[sku] && fit.feet) return fit.feet
  if (TATTOO_SKUS[sku]) return tattooFit(fit)
  return slot && fit[slot] ? fit[slot] : null
}

function clothingFitForSku(sku, fitted) {
  if (!fitted || !fitted.height || !fitted.top) return fitted
  const dropRatio = COAT_SKUS[sku] ? 0.22 : (VEST_APRON_SKUS[sku] ? 0.1 : 0)
  if (!dropRatio) return fitted
  const top = pctNum(fitted.top)
  const height = pctNum(fitted.height)
  const drop = height * dropRatio
  return { ...fitted, top: `${top + drop}%`, height: `${height - drop}%` }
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

const FIT_SLOTS = ['head', 'eyewear', 'glasses', 'neck', 'clothing', 'cape', 'hand', 'feet']

function shiftPct(value, delta) {
  if (value == null || value === '') return value
  const n = parseFloat(value)
  if (!finite(n)) return value
  return `${n + delta}%`
}

function stickSlot(live, stable, dx, dy) {
  const src = stable || live
  if (!src) return null
  if (!dx && !dy) return src
  return {
    ...src,
    top: shiftPct(src.top, dy),
    left: shiftPct(src.left, dx),
    right: shiftPct(src.right, dx),
    bottom: shiftPct(src.bottom, dy),
  }
}

function stickFit(current, baseline) {
  if (!baseline || !baseline.head) return current || baseline || null
  if (!current) return baseline
  const delta = frameDelta(current, baseline)
  const next = { ...baseline }
  if (finite(current.min_y)) next.min_y = current.min_y
  if (finite(current.center_x)) next.center_x = current.center_x
  for (const slot of FIT_SLOTS) next[slot] = stickSlot(current[slot], baseline[slot], delta.x, delta.y)
  return next
}

function fittedOverlayStyle(item, offsets, fit) {
  const slot = item.anchor || item.slot
  const sku = item.sku || ''
  const fitted = clothingFitForSku(sku, fitForSku(sku, slot, fit))
  if (!fitted) return null
  const nudge = resolveCharNudge(offsets && offsets[slot])
  const mapped = Boolean(GARMENT_CONTENT[sku])
  const ox = (mapped ? 0 : Number(item.offset_x) || 0) + nudge.dx
  const oy = (mapped ? 0 : Number(item.offset_y) || 0) + nudge.dy
  const scale = (mapped ? 1 : (Number(item.scale) || 1)) * nudge.scale
  const rot = Number(item.rotation_deg) || 0
  const grip = slot === 'hand' ? (HAND_GRIPS[sku] || { x: 50, y: 82 }) : null
  const parts = []
  if (grip) parts.push(`translate(${-grip.x}%, ${-grip.y}%)`)
  else parts.push('translate(-50%, 0)')
  if (ox || oy) parts.push(`translate(${ox}%, ${oy}%)`)
  if (scale !== 1) parts.push(`scale(${scale})`)
  if (rot) parts.push(`rotate(${rot}deg)`)
  const box = mapped ? garmentBoxStyle(sku, fitted) : null
  const style = {
    top: (box && box.top) || fitted.top || 'auto',
    bottom: box ? 'auto' : fitted.bottom || 'auto',
    left: fitted.left,
    right: 'auto',
    width: (box && box.width) || fitted.width,
    height: (box && box.height) || fitted.height || 'auto',
    transform: parts.join(' ') || undefined,
  }
  if (grip) style.transformOrigin = `${grip.x}% ${grip.y}%`
  const bodyY = STRAP_BODY_Y[sku]
  if (bodyY && style.height) {
    const imgTop = pctNum(style.top)
    const imgH = pctNum(style.height)
    const clipY = fit && fit.cape && fit.cape.top ? pctNum(fit.cape.top) : (fit && fit.clothing && fit.clothing.top ? pctNum(fit.clothing.top) : 0)
    const clipInset = imgH && clipY ? ((clipY - imgTop) / imgH) * 100 : 0
    const inset = Math.max(0, Math.min((bodyY / GARMENT_CANVAS) * 100, clipInset))
    if (inset > 0.5) style.clipPath = `inset(${inset}% 0 0 0)`
  }
  return style
}

export function overlayStyle(sku, offsets, fit, baseline) {
  const row = gearOverlays[sku]
  if (!row) return null
  const item = {
    sku,
    offset_x: row.offsetX || 0,
    offset_y: row.offsetY || 0,
    scale: row.scale || 1,
    rotation_deg: 0,
  }
  const stuck = stickFit(fit, baseline)
  return fittedOverlayStyle(item, offsets, stuck) || fittedOverlayStyle(item, offsets, baseline) || overlayBox(row.slot, item, offsets, fit, baseline || fit)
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
  'ball-cap': [
    [4, 4, 8, 5, '#2ec4ff', true],
    [2, 9, 12, 3, '#6b4423', true],
    [7, 3, 2, 2, '#fff7ea', true],
  ],
  'round-glasses': [
    [1, 6, 6, 5, '#2ec4ff', true],
    [9, 6, 6, 5, '#2ec4ff', true],
    [7, 8, 2, 1, '#2a1b2e', false],
  ],
  'jean-vest': [
    [3, 2, 3, 3, '#3a5c8c', true],
    [10, 2, 3, 3, '#3a5c8c', true],
    [4, 4, 8, 3, '#fff7ea', true],
    [3, 6, 10, 8, '#3a5c8c', true],
    [7, 8, 2, 2, '#ffc82c', false],
  ],
  'crumb-tattoo': [
    [6, 6, 4, 4, '#ffc82c', false],
    [7, 5, 2, 1, '#ffc82c', false],
    [7, 10, 2, 1, '#ffc82c', false],
  ],
  'apron-skirt': [
    [4, 3, 8, 3, '#ffe0a3', true],
    [6, 4, 4, 2, '#ffc82c', true],
    [2, 6, 12, 8, '#fff7ea', true],
  ],
  'coffee-mug': [
    [3, 4, 8, 10, '#fff7ea', true],
    [4, 5, 6, 3, '#6b4423', false],
    [11, 6, 3, 5, '#ffc82c', true],
  ],
  spatula: [
    [4, 1, 8, 6, '#fff7ea', true],
    [6, 7, 3, 8, '#6b4423', true],
  ],
  beanie: [
    [4, 4, 8, 6, '#ff4d8d', true],
    [4, 9, 8, 3, '#fff7ea', true],
  ],
  'bucket-hat': [
    [4, 4, 8, 5, '#fff7ea', true],
    [2, 9, 12, 3, '#6b4423', true],
  ],
  visor: [
    [2, 8, 12, 3, '#2ec4ff', true],
  ],
  bandana: [
    [3, 6, 10, 5, '#ff4d8d', true],
    [12, 7, 2, 3, '#6b4423', true],
  ],
  'paper-toque': [
    [4, 3, 8, 6, '#fff7ea', true],
    [3, 9, 10, 2, '#ffc82c', true],
  ],
  beret: [
    [3, 5, 10, 5, '#b42846', true],
    [7, 3, 2, 2, '#6b4423', true],
  ],
  'headband-ears': [
    [2, 3, 3, 4, '#ffe0a3', true],
    [11, 3, 3, 4, '#ffe0a3', true],
    [4, 7, 8, 2, '#fff7ea', true],
  ],
  'party-cone': [
    [6, 2, 4, 10, '#ffc82c', true],
    [7, 5, 1, 1, '#ff4d8d', false],
  ],
  'chef-cloche': [
    [3, 5, 10, 6, '#fff7ea', true],
    [7, 3, 2, 2, '#ffc82c', true],
  ],
  'crown-crumb': [
    [2, 6, 12, 5, '#ffc82c', true],
    [3, 3, 2, 4, '#ffc82c', true],
    [7, 2, 2, 5, '#ffc82c', true],
    [11, 3, 2, 4, '#ffc82c', true],
  ],
  'sleep-mask': [
    [2, 6, 12, 4, '#fff7ea', true],
    [4, 7, 3, 2, '#2a1b2e', false],
    [9, 7, 3, 2, '#2a1b2e', false],
  ],
  'pixel-shades': [
    [1, 6, 6, 4, '#2a1b2e', true],
    [9, 6, 6, 4, '#2a1b2e', true],
  ],
  'safety-goggles': [
    [2, 6, 5, 4, '#ffc82c', true],
    [9, 6, 5, 4, '#ffc82c', true],
  ],
  'visor-tint': [
    [1, 6, 14, 4, '#2ec4ff', true],
  ],
  'heart-frames': [
    [1, 6, 6, 4, '#ff4d8d', true],
    [9, 6, 6, 4, '#ff4d8d', true],
  ],
  earmuffs: [
    [1, 5, 3, 6, '#ff4d8d', true],
    [12, 5, 3, 6, '#ff4d8d', true],
    [4, 5, 8, 2, '#fff7ea', true],
  ],
  'gold-monocle': [
    [8, 5, 5, 5, '#ffc82c', true],
  ],
  aviators: [
    [1, 6, 6, 4, '#ffc82c', true],
    [9, 6, 6, 4, '#ffc82c', true],
  ],
  'work-shirt': [
    [3, 3, 10, 10, '#5a6a7a', true],
    [9, 6, 3, 2, '#fff7ea', false],
  ],
  hoodie: [
    [3, 2, 10, 11, '#ff4d8d', true],
    [6, 5, 1, 4, '#fff7ea', false],
    [9, 5, 1, 4, '#fff7ea', false],
  ],
  cardigan: [
    [3, 3, 10, 10, '#6b4423', true],
    [7, 4, 2, 9, '#fff7ea', false],
  ],
  'baker-coat': [
    [3, 3, 10, 10, '#fff7ea', true],
    [6, 6, 1, 1, '#6b4423', false],
    [9, 6, 1, 1, '#6b4423', false],
  ],
  'overalls-bib': [
    [4, 2, 2, 4, '#3a5c8c', true],
    [10, 2, 2, 4, '#3a5c8c', true],
    [3, 6, 10, 7, '#3a5c8c', true],
  ],
  pinafore: [
    [4, 2, 2, 4, '#7ec8b0', true],
    [10, 2, 2, 4, '#7ec8b0', true],
    [3, 6, 10, 7, '#fff7ea', true],
  ],
  raincoat: [
    [3, 3, 10, 10, '#2ec4ff', true],
    [7, 6, 2, 2, '#ffc82c', false],
  ],
  'puffer-vest': [
    [3, 4, 10, 8, '#b42846', true],
    [7, 5, 2, 6, '#6b4423', false],
  ],
  'varsity-letter': [
    [2, 3, 12, 10, '#fff7ea', true],
    [2, 3, 2, 10, '#ff4d8d', true],
    [12, 3, 2, 10, '#ff4d8d', true],
  ],
  cape: [
    [3, 3, 10, 10, '#ff4d8d', true],
  ],
  'trench-coat': [
    [3, 3, 10, 10, '#c49a6c', true],
    [3, 8, 10, 2, '#6b4423', false],
  ],
  'jean-shorts': [
    [3, 4, 10, 3, '#3a5c8c', true],
    [3, 7, 4, 5, '#3a5c8c', true],
    [9, 7, 4, 5, '#3a5c8c', true],
  ],
  'baker-trousers': [
    [3, 3, 10, 3, '#fff7ea', true],
    [3, 6, 4, 7, '#fff7ea', true],
    [9, 6, 4, 7, '#fff7ea', true],
  ],
  'track-pants': [
    [3, 3, 10, 3, '#3a3a42', true],
    [3, 6, 4, 7, '#3a3a42', true],
    [9, 6, 4, 7, '#3a3a42', true],
  ],
  'overall-pants': [
    [3, 3, 10, 3, '#3a5c8c', true],
    [3, 6, 4, 7, '#3a5c8c', true],
    [9, 6, 4, 7, '#3a5c8c', true],
  ],
  'denim-skirt': [
    [4, 3, 8, 3, '#3a5c8c', true],
    [2, 6, 12, 7, '#3a5c8c', true],
  ],
  'tennis-skirt': [
    [4, 3, 8, 3, '#fff7ea', true],
    [2, 6, 12, 7, '#fff7ea', true],
    [2, 12, 12, 1, '#2ec4ff', false],
  ],
  'cargo-shorts': [
    [3, 4, 10, 3, '#6f7d52', true],
    [3, 7, 4, 5, '#6f7d52', true],
    [9, 7, 4, 5, '#6f7d52', true],
  ],
  'painter-pants': [
    [3, 3, 10, 3, '#fff7ea', true],
    [3, 6, 4, 7, '#fff7ea', true],
    [9, 6, 4, 7, '#fff7ea', true],
  ],
  tutu: [
    [3, 4, 10, 2, '#ff4d8d', true],
    [2, 6, 12, 6, '#ff8cb4', true],
  ],
  culottes: [
    [3, 4, 10, 3, '#6b4423', true],
    [2, 7, 5, 5, '#6b4423', true],
    [9, 7, 5, 5, '#6b4423', true],
  ],
  'skater-skirt': [
    [4, 3, 8, 3, '#2ec4ff', true],
    [2, 6, 12, 7, '#2ec4ff', true],
  ],
  'wide-leg-jeans': [
    [3, 3, 10, 3, '#3a5c8c', true],
    [2, 6, 5, 7, '#3a5c8c', true],
    [9, 6, 5, 7, '#3a5c8c', true],
  ],
  'maxi-skirt': [
    [4, 3, 8, 3, '#6b4423', true],
    [2, 6, 12, 8, '#6b4423', true],
  ],
  'sprinkle-mark': [
    [5, 6, 2, 2, '#ff4d8d', false],
    [8, 5, 2, 2, '#2ec4ff', false],
    [9, 8, 2, 2, '#ffc82c', false],
  ],
  'star-stamp': [
    [7, 4, 2, 8, '#2ec4ff', false],
    [4, 7, 8, 2, '#2ec4ff', false],
  ],
  'whisk-tattoo': [
    [7, 3, 2, 8, '#ffc82c', false],
    [5, 4, 6, 1, '#ffc82c', false],
  ],
  'controller-tattoo': [
    [4, 6, 8, 4, '#2ec4ff', true],
  ],
  'doughnut-crest': [
    [5, 5, 6, 6, '#ffc82c', true],
    [7, 7, 2, 2, '#fff7ea', false],
  ],
  'arcade-cuff': [
    [2, 7, 12, 3, '#2ec4ff', true],
  ],
  'rolling-pin-sleeve': [
    [6, 2, 4, 12, '#fff7ea', true],
    [5, 2, 6, 2, '#6b4423', true],
  ],
  'frosting-sleeve': [
    [5, 2, 6, 12, '#ff4d8d', true],
    [7, 5, 2, 2, '#2ec4ff', false],
  ],
  'recipe-book': [
    [4, 2, 8, 12, '#6b4423', true],
    [5, 3, 6, 10, '#fff7ea', false],
  ],
  'rolling-pin': [
    [2, 7, 12, 3, '#fff7ea', true],
    [2, 7, 2, 3, '#6b4423', true],
    [12, 7, 2, 3, '#6b4423', true],
  ],
  'timer-egg': [
    [5, 3, 6, 10, '#7ec8b0', true],
    [6, 6, 4, 3, '#fff7ea', false],
  ],
  'piping-bag': [
    [5, 2, 6, 8, '#ff4d8d', true],
    [6, 10, 4, 4, '#ffc82c', true],
  ],
  cartridge: [
    [4, 2, 8, 12, '#8c8c94', true],
    [5, 4, 6, 3, '#fff7ea', false],
  ],
  'desk-lamp': [
    [3, 2, 10, 4, '#2ec4ff', true],
    [7, 6, 2, 6, '#6b4423', true],
  ],
  'mug-warmer': [
    [3, 6, 10, 5, '#ffc82c', true],
  ],
  'floppy-disk': [
    [4, 2, 8, 12, '#2ec4ff', true],
    [5, 3, 6, 3, '#fff7ea', false],
  ],
  'donut-box': [
    [3, 5, 10, 8, '#ff4d8d', true],
    [7, 2, 2, 3, '#ffc82c', true],
  ],
  'yarn-ball': [
    [4, 3, 8, 8, '#ff4d8d', true],
    [11, 9, 3, 4, '#ff8cb4', false],
  ],
  'jump-rope': [
    [3, 10, 2, 3, '#ffc82c', true],
    [11, 10, 2, 3, '#ffc82c', true],
    [4, 4, 8, 2, '#ff4d8d', true],
  ],
  'stylus-pen': [
    [7, 2, 2, 10, '#2ec4ff', true],
    [7, 12, 2, 2, '#ffc82c', true],
  ],
  'handheld-console': [
    [4, 2, 8, 12, '#2ec4ff', true],
    [5, 3, 6, 4, '#6b4423', false],
  ],
  'paint-palette': [
    [3, 4, 10, 8, '#6b4423', true],
    [5, 6, 2, 2, '#ff4d8d', false],
    [9, 6, 2, 2, '#2ec4ff', false],
  ],
  ukulele: [
    [7, 1, 2, 6, '#6b4423', true],
    [5, 7, 6, 6, '#fff7ea', true],
  ],
  'fishing-rod': [
    [4, 12, 2, 3, '#6b4423', true],
    [5, 3, 2, 10, '#6b4423', true],
    [7, 3, 6, 1, '#2ec4ff', false],
  ],
  keytar: [
    [2, 6, 12, 5, '#b42846', true],
    [3, 7, 10, 2, '#fff7ea', false],
  ],
  'trophy-cup': [
    [4, 3, 8, 6, '#ffc82c', true],
    [6, 9, 4, 3, '#6b4423', true],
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
  const stuck = stickFit(fit, baseline)
  return fittedOverlayStyle(item, offsets, stuck) || fittedOverlayStyle(item, offsets, baseline) || overlayBox(slot, item, offsets, fit, baseline || fit) || {}
}
