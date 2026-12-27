// Zero-dependency client-side HTML5 Canvas renderer for exportable 8-bit Cartridge Card PNGs.
export function exportCartridgeCardPNG(opts = {}) {
  const {
    gameTitle = 'SUGAR CRYPT',
    subtitle = 'LLMCAKE CARTRIDGE ARCADE',
    seedCode = 'CRYPT-0000-0000',
    playerName = 'Bimble',
    cakeName = 'House Frosting Slice',
    score = 0,
    progressLabel = 'FLOOR 1',
    branchLabel = 'STANDARD RUN',
    difficulty = '',
    weaponName = 'Starter Spatula',
    weaponRarity = 'common',
    armorName = 'Linen Apron',
    armorRarity = 'common',
    isDaily = false,
    dailyRanked = false,
    accentColor = '#ff6ba9',
  } = opts

  const W = 680
  const H = 420
  const canvas = globalThis.document.createElement('canvas')
  canvas.width = W
  canvas.height = H
  const ctx = canvas.getContext('2d')
  if (!ctx) return false

  const rarityColor = (r) => {
    const low = String(r || '').toLowerCase()
    if (low === 'legendary') return '#ffd24d'
    if (low === 'magic') return '#60a5fa'
    return '#cbd5e1'
  }

  // Cartridge outer shell (NES/Game Boy charcoal plastic)
  ctx.fillStyle = '#1b1626'
  ctx.fillRect(0, 0, W, H)

  // Molded cartridge grip ridges along top
  ctx.fillStyle = '#2d243f'
  for (let i = 0; i < 6; i++) {
    ctx.fillRect(28, 14 + i * 7, 130, 3)
    ctx.fillRect(W - 158, 14 + i * 7, 130, 3)
  }

  // Top center notch header
  ctx.fillStyle = '#120d1a'
  ctx.fillRect(178, 12, W - 356, 40)
  ctx.strokeStyle = '#4c3b68'
  ctx.lineWidth = 2
  ctx.strokeRect(178, 12, W - 356, 40)
  ctx.fillStyle = '#ffd24d'
  ctx.font = 'bold 14px monospace'
  ctx.textAlign = 'center'
  ctx.fillText('LLMCAKE · 8-BIT CARTRIDGE', W / 2, 37)

  // Inner sticker label frame
  const lx = 30
  const ly = 66
  const lw = W - 60
  const lh = H - 102
  ctx.fillStyle = '#0f0a17'
  ctx.fillRect(lx, ly, lw, lh)
  ctx.strokeStyle = accentColor
  ctx.lineWidth = 4
  ctx.strokeRect(lx, ly, lw, lh)
  ctx.strokeStyle = '#ffd24d'
  ctx.lineWidth = 2
  ctx.strokeRect(lx + 8, ly + 8, lw - 16, lh - 16)

  // Retro horizontal scanline header band
  const grad = ctx.createLinearGradient(lx + 12, ly + 12, lx + lw - 12, ly + 86)
  grad.addColorStop(0, '#2a163d')
  grad.addColorStop(1, '#181028')
  ctx.fillStyle = grad
  ctx.fillRect(lx + 12, ly + 12, lw - 24, 76)

  ctx.textAlign = 'left'
  ctx.fillStyle = accentColor
  ctx.font = 'bold 26px monospace'
  ctx.fillText(String(gameTitle).toUpperCase().slice(0, 26), lx + 26, ly + 48)

  ctx.fillStyle = '#94a3b8'
  ctx.font = '12px monospace'
  ctx.fillText(String(subtitle).toUpperCase().slice(0, 48), lx + 26, ly + 72)

  // Daily badge or Seed Code pill on top right of sticker
  ctx.textAlign = 'right'
  if (isDaily) {
    ctx.fillStyle = dailyRanked ? '#ffd24d' : '#38bdf8'
    ctx.font = 'bold 12px monospace'
    ctx.fillText(dailyRanked ? '★ DAILY RANKED' : '◎ DAILY PRACTICE', lx + lw - 24, ly + 36)
  }
  ctx.fillStyle = '#5eead4'
  ctx.font = 'bold 16px monospace'
  ctx.fillText(String(seedCode || 'NO-SEED'), lx + lw - 24, ly + 66)

  // Main stat grid
  ctx.textAlign = 'left'
  const col1 = lx + 26
  const col2 = lx + lw / 2 + 12

  ctx.fillStyle = '#94a3b8'
  ctx.font = 'bold 11px monospace'
  ctx.fillText('PLAYER / BOT', col1, ly + 114)
  ctx.fillStyle = '#fff5e8'
  ctx.font = 'bold 18px monospace'
  ctx.fillText(String(playerName).slice(0, 22), col1, ly + 136)

  ctx.fillStyle = '#94a3b8'
  ctx.font = 'bold 11px monospace'
  ctx.fillText('SCORE & PROGRESS', col2, ly + 114)
  ctx.fillStyle = '#ffd24d'
  ctx.font = 'bold 18px monospace'
  ctx.fillText(String(score) + ' PTS · ' + String(progressLabel).slice(0, 18), col2, ly + 136)

  ctx.fillStyle = '#94a3b8'
  ctx.font = 'bold 11px monospace'
  ctx.fillText('ATTRIBUTED CAKE', col1, ly + 168)
  ctx.fillStyle = '#f9a8d4'
  ctx.font = 'bold 15px monospace'
  ctx.fillText(String(cakeName).slice(0, 28), col1, ly + 188)

  ctx.fillStyle = '#94a3b8'
  ctx.font = 'bold 11px monospace'
  ctx.fillText('STORY BRANCH', col2, ly + 168)
  ctx.fillStyle = '#a7f3d0'
  ctx.font = 'bold 15px monospace'
  ctx.fillText(String(branchLabel).slice(0, 28), col2, ly + 188)
  if (difficulty) {
    ctx.fillStyle = '#fcd34d'
    ctx.font = 'bold 12px monospace'
    ctx.fillText('DIFFICULTY: ' + String(difficulty).slice(0, 24), col2, ly + 206)
  }

  // Gear boxes (Weapon + Armor)
  const boxY = ly + 212
  const boxW = (lw - 68) / 2
  const drawGearBox = (bx, label, name, rarity) => {
    const rCol = rarityColor(rarity)
    ctx.fillStyle = '#181124'
    ctx.fillRect(bx, boxY, boxW, 68)
    ctx.strokeStyle = rCol
    ctx.lineWidth = 2
    ctx.strokeRect(bx, boxY, boxW, 68)
    ctx.fillStyle = rCol
    ctx.font = 'bold 11px monospace'
    ctx.fillText(label + ' · ' + String(rarity || 'common').toUpperCase(), bx + 12, boxY + 22)
    ctx.fillStyle = '#ffffff'
    ctx.font = 'bold 14px monospace'
    ctx.fillText(String(name || 'None').slice(0, 26), bx + 12, boxY + 48)
  }
  drawGearBox(col1, 'WEAPON', weaponName, weaponRarity)
  drawGearBox(col2, 'ARMOR', armorName, armorRarity)

  // Footer barcode/connector strip
  ctx.fillStyle = '#64748b'
  ctx.font = '11px monospace'
  ctx.textAlign = 'center'
  ctx.fillText('PASTE SEED CODE IN LLMCAKE ARCADE TO PLAY THIS EXACT WORLD', W / 2, H - 14)

  const url = canvas.toDataURL('image/png')
  const a = globalThis.document.createElement('a')
  a.href = url
  a.download = String(seedCode || 'llmcake-card').toLowerCase() + '.png'
  globalThis.document.body.appendChild(a)
  a.click()
  globalThis.document.body.removeChild(a)
  return true
}
