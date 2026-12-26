function escapeXml(str) {
  return String(str)
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&apos;')
}

function triggerDownload(blob, filename) {
  const url = globalThis.URL.createObjectURL(blob)
  const link = globalThis.document.createElement('a')
  link.href = url
  link.download = filename
  globalThis.document.body.appendChild(link)
  link.click()
  link.remove()
  globalThis.setTimeout(() => globalThis.URL.revokeObjectURL(url), 1000)
}

export async function exportMascotCard({
  svgEl,
  rank,
  rankTitle,
  slices,
  fullCakes,
  streakDays,
  equippedNames,
}) {
  if (!svgEl) return false
  const clone = svgEl.cloneNode(true)
  const serializer = new globalThis.XMLSerializer()
  const rawViewBox = svgEl.getAttribute('viewBox') || '0 0 320 300'
  let innerMarkup = ''
  for (const child of Array.from(clone.childNodes)) {
    innerMarkup += serializer.serializeToString(child)
  }

  const rankLine = `Rank ${rank} · ${rankTitle}`
  const statsParts = [
    `${slices} ${slices === 1 ? 'Slice' : 'Slices'}`,
    `${fullCakes} ${fullCakes === 1 ? 'Full Cake' : 'Full Cakes'}`,
  ]
  if (streakDays > 0) {
    statsParts.push(`${streakDays}d Streak`)
  }
  const statsLine = statsParts.join(' · ')
  const gearLine = equippedNames.length > 0
    ? `Wearing: ${equippedNames.slice(0, 3).join(', ')}${equippedNames.length > 3 ? ` +${equippedNames.length - 3}` : ''}`
    : 'Fresh out of the oven'

  const cardSvg = `<svg xmlns="http://www.w3.org/2000/svg" width="560" height="640" viewBox="0 0 560 640">
  <rect x="0" y="0" width="560" height="640" rx="34" fill="#FFF7EA" />
  <rect x="18" y="18" width="520" height="600" rx="28" fill="#2A1B2E" />
  <rect x="10" y="10" width="520" height="600" rx="28" fill="#FFFDF9" stroke="#2A1B2E" stroke-width="6" />
  <rect x="34" y="34" width="136" height="36" rx="18" fill="#FF4D8D" stroke="#2A1B2E" stroke-width="4" />
  <text x="102" y="58" text-anchor="middle" font-family="ui-rounded, 'Nunito', system-ui, sans-serif" font-weight="900" font-size="18" fill="#FFFFFF">llmcake</text>
  <rect x="336" y="34" width="170" height="36" rx="18" fill="#2EC4FF" stroke="#2A1B2E" stroke-width="4" />
  <text x="421" y="58" text-anchor="middle" font-family="ui-rounded, 'Nunito', system-ui, sans-serif" font-weight="800" font-size="15" fill="#2A1B2E">${escapeXml(rankLine)}</text>
  <svg x="60" y="84" width="420" height="380" viewBox="${escapeXml(rawViewBox)}">
    ${innerMarkup}
  </svg>
  <rect x="34" y="476" width="472" height="106" rx="20" fill="#FFF7EA" stroke="#2A1B2E" stroke-width="4" />
  <text x="270" y="514" text-anchor="middle" font-family="ui-rounded, 'Nunito', system-ui, sans-serif" font-weight="900" font-size="22" fill="#2A1B2E">${escapeXml(statsLine)}</text>
  <text x="270" y="550" text-anchor="middle" font-family="ui-rounded, 'Nunito', system-ui, sans-serif" font-weight="700" font-size="16" fill="#6B566E">${escapeXml(gearLine)}</text>
</svg>`

  const svgBlob = new globalThis.Blob([cardSvg], { type: 'image/svg+xml;charset=utf-8' })

  // Try PNG export via offscreen canvas, falling back cleanly to SVG.
  try {
    const svgUrl = globalThis.URL.createObjectURL(svgBlob)
    const pngBlob = await new Promise((resolve, reject) => {
      const img = new globalThis.Image()
      img.onload = () => {
        try {
          const canvas = globalThis.document.createElement('canvas')
          canvas.width = 1120
          canvas.height = 1280
          const ctx = canvas.getContext('2d')
          if (!ctx) {
            reject(new Error('no-2d'))
            return
          }
          ctx.scale(2, 2)
          ctx.drawImage(img, 0, 0, 560, 640)
          canvas.toBlob((blob) => {
            if (blob) resolve(blob)
            else reject(new Error('no-blob'))
          }, 'image/png')
        } catch (err) {
          reject(err)
        }
      }
      img.onerror = () => reject(new Error('img-load'))
      img.src = svgUrl
    })
    globalThis.URL.revokeObjectURL(svgUrl)
    triggerDownload(pngBlob, 'llmcake-mascot.png')
    return true
  } catch {
    triggerDownload(svgBlob, 'llmcake-mascot.svg')
    return true
  }
}
