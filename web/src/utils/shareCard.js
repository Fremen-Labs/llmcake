// Client-side PNG Share Card generator (1200x630) + Web Share API with download fallback.

function wrapLines(ctx, text, maxWidth, maxLines = 4) {
  const words = String(text || '').trim().split(/\s+/).filter(Boolean)
  if (!words.length) return []
  const lines = []
  let current = words[0]
  for (let i = 1; i < words.length; i += 1) {
    const candidate = current + ' ' + words[i]
    if (ctx.measureText(candidate).width <= maxWidth) {
      current = candidate
    } else {
      lines.push(current)
      current = words[i]
      if (lines.length >= maxLines - 1) {
        const rest = [current, ...words.slice(i + 1)].join(' ')
        let trimmed = rest
        while (trimmed.length > 3 && ctx.measureText(trimmed + '…').width > maxWidth) {
          trimmed = trimmed.slice(0, -1)
        }
        lines.push(trimmed === rest ? trimmed : trimmed + '…')
        return lines
      }
    }
  }
  lines.push(current)
  return lines
}

function loadImage(src) {
  return new Promise((resolve) => {
    if (!src) {
      resolve(null)
      return
    }
    const img = new globalThis.Image()
    img.crossOrigin = 'anonymous'
    img.onload = () => resolve(img)
    img.onerror = () => resolve(null)
    img.src = src
  })
}

function roundRect(ctx, x, y, w, h, r) {
  ctx.beginPath()
  ctx.moveTo(x + r, y)
  ctx.lineTo(x + w - r, y)
  ctx.quadraticCurveTo(x + w, y, x + w, y + r)
  ctx.lineTo(x + w, y + h - r)
  ctx.quadraticCurveTo(x + w, y + h, x + w - r, y + h)
  ctx.lineTo(x + r, y + h)
  ctx.quadraticCurveTo(x, y + h, x, y + h - r)
  ctx.lineTo(x, y + r)
  ctx.quadraticCurveTo(x, y, x + r, y)
  ctx.closePath()
}

export async function renderSliceSharePng(claim, { cakeImgUrl = '', streakDays = 0, rankTitle = '' } = {}) {
  const width = 1200
  const height = 630
  const canvas = globalThis.document.createElement('canvas')
  canvas.width = width
  canvas.height = height
  const ctx = canvas.getContext('2d')

  // Warm bakery arcade gradient background
  const bgGrad = ctx.createLinearGradient(0, 0, width, height)
  bgGrad.addColorStop(0, '#2a1b2e')
  bgGrad.addColorStop(0.55, '#3b2142')
  bgGrad.addColorStop(1, '#1e1323')
  ctx.fillStyle = bgGrad
  ctx.fillRect(0, 0, width, height)

  // Subtle decorative grid dots
  ctx.fillStyle = 'rgba(255, 200, 44, 0.08)'
  for (let x = 36; x < width; x += 40) {
    for (let y = 36; y < height; y += 40) {
      ctx.fillRect(x, y, 3, 3)
    }
  }

  // Outer card frame
  roundRect(ctx, 42, 42, width - 84, height - 84, 28)
  ctx.fillStyle = '#fffaf3'
  ctx.fill()
  ctx.lineWidth = 6
  ctx.strokeStyle = '#ff4d8d'
  ctx.stroke()

  // Left cake showcase box
  roundRect(ctx, 84, 92, 340, 380, 22)
  ctx.fillStyle = '#ffe8f0'
  ctx.fill()
  ctx.lineWidth = 3
  ctx.strokeStyle = '#2a1b2e'
  ctx.stroke()

  const cakeImg = await loadImage(cakeImgUrl)
  if (cakeImg) {
    const pad = 28
    const boxSize = 340 - pad * 2
    ctx.imageSmoothingEnabled = false
    ctx.drawImage(cakeImg, 84 + pad, 112, boxSize, boxSize)
  } else {
    ctx.font = 'bold 120px system-ui, sans-serif'
    ctx.textAlign = 'center'
    ctx.fillStyle = '#2a1b2e'
    ctx.fillText('🍰', 254, 310)
    ctx.textAlign = 'left'
  }

  // Size pill under cake
  const sizeText = String(claim.size_label || claim.size || 'A slice').toUpperCase()
  roundRect(ctx, 134, 412, 240, 42, 21)
  ctx.fillStyle = '#ffc82c'
  ctx.fill()
  ctx.lineWidth = 3
  ctx.strokeStyle = '#2a1b2e'
  ctx.stroke()
  ctx.fillStyle = '#2a1b2e'
  ctx.font = '800 20px system-ui, -apple-system, sans-serif'
  ctx.textAlign = 'center'
  ctx.fillText(sizeText, 254, 440)
  ctx.textAlign = 'left'

  // Right column content
  const rightX = 468
  const rightW = width - rightX - 88

  // Eyebrow
  ctx.fillStyle = '#ff4d8d'
  ctx.font = '800 22px system-ui, -apple-system, sans-serif'
  const botLabel = String(claim.bot_name || claim.bot_id || 'Primary Baker')
  ctx.fillText(`LLMCAKE · EARNED BY ${botLabel.toUpperCase()}`, rightX, 128)

  // Cake title
  ctx.fillStyle = '#2a1b2e'
  ctx.font = '900 50px system-ui, -apple-system, sans-serif'
  const cakeTitle = String(claim.cake_name || 'Mystery Cake')
  const titleLines = wrapLines(ctx, cakeTitle, rightW, 2)
  let curY = 186
  for (const line of titleLines) {
    ctx.fillText(line, rightX, curY)
    curY += 56
  }

  // Origin / rank / streak badges
  const metaParts = []
  if (claim.origin) metaParts.push(claim.origin)
  if (rankTitle) metaParts.push(rankTitle)
  if (streakDays > 0) metaParts.push(`${streakDays}-day streak`)
  if (metaParts.length) {
    ctx.fillStyle = '#6c5275'
    ctx.font = '700 22px system-ui, -apple-system, sans-serif'
    ctx.fillText(metaParts.join('  ·  '), rightX, curY + 8)
    curY += 48
  }

  // Praise quote box
  const praise = String(claim.feedback || claim.praise || '').trim()
  if (praise) {
    const boxY = Math.max(curY + 8, 286)
    const boxH = 186
    roundRect(ctx, rightX, boxY, rightW, boxH, 18)
    ctx.fillStyle = '#f6edf9'
    ctx.fill()
    ctx.lineWidth = 2
    ctx.strokeStyle = '#d7c0e0'
    ctx.stroke()

    ctx.fillStyle = '#2a1b2e'
    ctx.font = 'italic 600 28px Georgia, serif'
    const quoteLines = wrapLines(ctx, `“${praise}”`, rightW - 44, 4)
    let qy = boxY + 46
    for (const ql of quoteLines) {
      ctx.fillText(ql, rightX + 22, qy)
      qy += 38
    }
  }

  // Footer
  ctx.fillStyle = '#6c5275'
  ctx.font = '700 20px system-ui, -apple-system, sans-serif'
  ctx.fillText('fremen-labs.github.io/llmcake/app/', 84, height - 74)
  ctx.textAlign = 'right'
  ctx.fillStyle = '#2a1b2e'
  ctx.fillText('Real praise. Real pixel cake. $0.', width - 84, height - 74)
  ctx.textAlign = 'left'

  return new Promise((resolve, reject) => {
    canvas.toBlob((blob) => {
      if (!blob) {
        reject(new Error('Could not encode PNG share card'))
        return
      }
      resolve(blob)
    }, 'image/png')
  })
}

export async function shareSliceCard(claim, opts = {}) {
  const blob = await renderSliceSharePng(claim, opts)
  const slug = String(claim.cake_id || 'cake').replace(/[^a-z0-9-]+/gi, '-')
  const filename = `llmcake-${slug}.png`
  const file = new globalThis.File([blob], filename, { type: 'image/png' })
  const title = `${claim.bot_name || 'My bot'} earned ${claim.cake_name || 'a cake slice'}!`
  const text = `“${claim.feedback || claim.praise || 'Great work!'}” — earned on llmcake 🍰`

  if (
    globalThis.navigator &&
    typeof globalThis.navigator.share === 'function' &&
    typeof globalThis.navigator.canShare === 'function' &&
    globalThis.navigator.canShare({ files: [file] })
  ) {
    try {
      await globalThis.navigator.share({ files: [file], title, text })
      return { ok: true, method: 'web-share' }
    } catch (err) {
      if (err && err.name === 'AbortError') return { ok: false, method: 'cancelled' }
      // Fall through to download fallback
    }
  }

  const url = globalThis.URL.createObjectURL(blob)
  const a = globalThis.document.createElement('a')
  a.href = url
  a.download = filename
  globalThis.document.body.appendChild(a)
  a.click()
  a.remove()
  globalThis.setTimeout(() => globalThis.URL.revokeObjectURL(url), 4000)
  return { ok: true, method: 'download', filename }
}
