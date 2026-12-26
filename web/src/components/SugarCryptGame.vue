<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { postCartridgeAction } from '../adapters/api.js'
import { chiptune } from '../audio/chiptune.js'

const props = defineProps({
  session: { type: Object, required: true },
  loreChapters: { type: Array, default: () => [] },
  totalTiers: { type: Number, default: 0 },
})

const emit = defineEmits(['update:session', 'restart', 'exit', 'open-lore'])

const stageRef = ref(null)
const canvasRef = ref(null)
const busy = ref(false)
const notice = ref('')
const animTick = ref(0)
const shakeFrames = ref(0)
const hitFlashFrames = ref(0)
const slashFrames = ref(0)
const burstFrames = ref(0)
const fogOfWar = ref(true)
const awardToast = ref(null)
const showIntroBanner = ref(true)
const activeLoreToast = ref('')

// Fullscreen + auto-hiding controls state
const isFullscreen = ref(false)
const showControls = ref(true)
let animTimer = null

const gameState = computed(() => props.session?.state || null)
const player = computed(() => gameState.value?.player || null)
const attributed = computed(() => props.session?.attributed_cakes || [])
const recentLog = computed(() => (props.session?.log || []).slice(-8).reverse())
const onStairs = computed(() => {
  const st = gameState.value
  return Boolean(st && st.player && st.player.x === st.stairs_x && st.player.y === st.stairs_y)
})

const TILE = 32

function drawSpriteGrid(ctx, grid, palette, ox, oy, size) {
  if (!Array.isArray(grid) || grid.length === 0) return
  const rows = grid.length
  const cols = grid[0].length || 1
  const px = size / Math.max(rows, cols)
  for (let r = 0; r < rows; r++) {
    const line = grid[r]
    for (let c = 0; c < line.length; c++) {
      const ch = line[c]
      if (ch === '.' || ch === ' ') continue
      ctx.fillStyle = palette[ch] || '#ffffff'
      ctx.fillRect(Math.floor(ox + c * px), Math.floor(oy + r * px), Math.ceil(px), Math.ceil(px))
    }
  }
}

const ENEMY_SPRITES = {
  macaron: {
    palette: { P: '#ff6ba9', W: '#fff5e8', E: '#1e1024', Y: '#ffd24d' },
    grid: [
      '..PPPPPP..',
      '.PPPPPPPP.',
      '.PPEPPPEP.',
      '.PPPPPPPP.',
      'WWWWWWWWWW',
      '.YYYYYYYY.',
      '.PPPPPPPP.',
      '..PP..PP..',
    ],
  },
  golem: {
    palette: { F: '#fbcfe8', S: '#f472b6', E: '#1e1024', G: '#a855f7' },
    grid: [
      '..FFFFFF..',
      '.FFGFFGFF.',
      'FFFEFFFEFF',
      'FFFFFFFFFF',
      'SSFFFFFFSS',
      'SS.FFFF.SS',
      '..FF..FF..',
      '.SS....SS.',
    ],
  },
  fruitcake: {
    palette: { B: '#92400e', R: '#ef4444', G: '#22c55e', Y: '#facc15', E: '#1e1024' },
    grid: [
      '.BBBBBBBB.',
      'BBRBGBYBBB',
      'BBEBBBBEBB',
      'BBYBBBBBBB',
      'BBBBBBRBGB',
      'BBBBBBBBBB',
      '.BB....BB.',
      '.BB....BB.',
    ],
  },
  croissant: {
    palette: { C: '#f59e0b', D: '#b45309', E: '#1e1024', B: '#111827' },
    grid: [
      '...BBBB...',
      '..BBBBBB..',
      '.CCCCCCCC.',
      'CCCECCCECC',
      'CDCCCCCCDC',
      '.CCCCCCCC.',
      '..DD..DD..',
      '..........',
    ],
  },
  mimic: {
    palette: { W: '#92400e', G: '#ffd24d', R: '#f43f5e', T: '#ffffff' },
    grid: [
      '.WWWWWWWW.',
      'WGGGGGGGGW',
      'WTWTTWTTWW',
      'WRRRRRRRRW',
      'WGGGGGGGGW',
      'WWWWWWWWWW',
      '.WW....WW.',
      '..........',
    ],
  },
  sweet: {
    palette: { A: '#ff6ba9', B: '#fff3d6', C: '#2a1b2e', D: '#ffd24d' },
    grid: [
      '..AAAAAA..',
      '.AAAAAAAA.',
      '.AACAAAAC.',
      '.AAAAAAAA.',
      'BBBBBBBBBB',
      '.DDDDDDDD.',
      '.AAAAAAAA.',
      '..AA..AA..',
    ],
  },
  imp: {
    palette: { R: '#e11d48', H: '#ffd24d', E: '#fef08a', D: '#450a0a' },
    grid: [
      'H........H',
      'HR..RR..RH',
      '.RRRRRRRR.',
      '.RERRRRER.',
      '.RRRRRRRR.',
      '..RRDDRR..',
      '.RR.RR.RR.',
      '..R....R..',
    ],
  },
  gargoyle: {
    palette: { S: '#64748b', L: '#94a3b8', E: '#38bdf8', D: '#1e293b' },
    grid: [
      'S..SSSS..S',
      'SS.LLLL.SS',
      'SSLESSLESS',
      'SSLLLLLLSS',
      '.SSDDDDSS.',
      '..SSSSSS..',
      '..SS..SS..',
      '.DD....DD.',
    ],
  },
  succubus: {
    palette: { P: '#c026d3', H: '#fde047', E: '#f43f5e', D: '#4a044e' },
    grid: [
      'H..PPPP..H',
      '.PPPPPPPP.',
      '.PPEPPPEP.',
      '..PPPPPP..',
      'DDPPPPPPDD',
      '.DDPPPPDD.',
      '..PP..PP..',
      '..DD..DD..',
    ],
  },
  balrog: {
    palette: { F: '#f97316', R: '#dc2626', Y: '#fde047', D: '#450a0a' },
    grid: [
      'Y..YYYY..Y',
      'YFRRRRRRFY',
      'FRRYRRYRRF',
      'FRRRRRRRRF',
      'FFDDDDDDFF',
      '.FRRRRRRF.',
      '.FF.RR.FF.',
      'DD......DD',
    ],
  },
  demon: {
    palette: { R: '#e11d48', H: '#ffd24d', E: '#fef08a', D: '#450a0a' },
    grid: [
      'H........H',
      'HR..RR..RH',
      '.RRRRRRRR.',
      '.RERRRRER.',
      '.RRRRRRRR.',
      '..RRDDRR..',
      '.RR.RR.RR.',
      '..R....R..',
    ],
  },
  boss: {
    palette: { R: '#9333ea', F: '#ff4d8d', H: '#ffd24d', E: '#38bdf8' },
    grid: [
      'H..HHHH..H',
      'HRRRRRRRRH',
      'RRFERRRFER',
      'RRRRRRRRRR',
      'RFFFFFFFFR',
      '.RRRRRRRR.',
      '.RR.RR.RR.',
      'RR......RR',
    ],
  },
}

function drawBrickWall(ctx, px, py, x, y, tick, hasFloorBelow) {
  // Base dungeon stone
  ctx.fillStyle = '#2d1c38'
  ctx.fillRect(px, py, TILE, TILE)
  // Brick courses with mortar seams
  ctx.fillStyle = '#472f57'
  ctx.fillRect(px + 1, py + 1, 14, 12)
  ctx.fillRect(px + 17, py + 1, 14, 12)
  ctx.fillRect(px + 1, py + 15, 8, 12)
  ctx.fillRect(px + 11, py + 15, 14, 12)
  ctx.fillRect(px + 27, py + 15, 4, 12)
  // Top stone bevel highlight
  ctx.fillStyle = '#68487d'
  ctx.fillRect(px + 1, py + 1, 14, 2)
  ctx.fillRect(px + 17, py + 1, 14, 2)
  // Bottom shadow lip
  ctx.fillStyle = '#1b1022'
  ctx.fillRect(px, py + TILE - 4, TILE, 4)

  // Subtle crack on deterministic tiles
  if ((x * 7 + y * 13) % 11 === 0) {
    ctx.fillStyle = '#1b1022'
    ctx.fillRect(px + 9, py + 5, 2, 5)
    ctx.fillRect(px + 11, py + 9, 3, 2)
  }

  // Flickering wall torch on select south-facing walls
  if (hasFloorBelow && (x + y * 3) % 6 === 0) {
    const flicker = tick % 2 === 0
    ctx.fillStyle = '#78350f'
    ctx.fillRect(px + 14, py + 14, 4, 10)
    ctx.fillStyle = flicker ? '#fb923c' : '#f97316'
    ctx.fillRect(px + 12, py + 8, 8, 7)
    ctx.fillStyle = flicker ? '#fef08a' : '#facc15'
    ctx.fillRect(px + 14, py + 9, 4, 4)
    ctx.fillStyle = 'rgba(251, 146, 60, 0.16)'
    ctx.fillRect(px + 6, py + 4, 20, 22)
  }
}

function renderCanvas() {
  const canvas = canvasRef.value
  const st = gameState.value
  if (!canvas || !st || !Array.isArray(st.grid)) return
  const ctx = canvas.getContext('2d')
  if (!ctx) return
  ctx.imageSmoothingEnabled = false

  const w = st.width * TILE
  const h = st.height * TILE
  if (canvas.width !== w || canvas.height !== h) {
    canvas.width = w
    canvas.height = h
  }

  ctx.save()
  if (shakeFrames.value > 0) {
    ctx.translate(shakeFrames.value % 2 === 0 ? 4 : -4, 0)
  }

  ctx.fillStyle = '#120b16'
  ctx.fillRect(0, 0, w, h)

  const tick = animTick.value
  for (let y = 0; y < st.grid.length; y++) {
    const row = st.grid[y]
    for (let x = 0; x < row.length; x++) {
      const ch = row[x]
      const px = x * TILE
      const py = y * TILE
      if (ch === '#') {
        const below = y + 1 < st.grid.length && st.grid[y + 1][x] !== '#'
        drawBrickWall(ctx, px, py, x, y, tick, below)
      } else {
        // Textured dungeon flagstones tinted by deeper-floor biome
        const alt = (x + y) % 2 === 0
        const biomeColors = {
          sugarstone: ['#211629', '#261a2f', '#2b1d35', '#2f203a'],
          caramel: ['#291b12', '#312015', '#3b2618', '#422b1c'],
          sourdough: ['#242014', '#2c2718', '#352f1d', '#3d3622'],
          oven_core: ['#2d1215', '#361519', '#42191e', '#4c1d22'],
          astral_meringue: ['#131830', '#181f3d', '#1e274a', '#242f57'],
        }
        const pal = biomeColors[st.biome] || biomeColors.sugarstone
        ctx.fillStyle = alt ? pal[0] : pal[1]
        ctx.fillRect(px, py, TILE, TILE)
        ctx.fillStyle = alt ? pal[2] : pal[3]
        ctx.fillRect(px + 2, py + 2, TILE - 4, TILE - 4)
        if ((x * 5 + y * 9) % 7 === 0) {
          ctx.fillStyle = '#191020'
          ctx.fillRect(px + 6, py + 14, 5, 2)
        }

        if (ch === '>') {
          // Carved descending stone stairs
          ctx.fillStyle = '#0f172a'
          ctx.fillRect(px + 4, py + 4, TILE - 8, TILE - 8)
          ctx.fillStyle = '#38bdf8'
          ctx.fillRect(px + 6, py + 7, TILE - 12, 4)
          ctx.fillRect(px + 9, py + 13, TILE - 15, 4)
          ctx.fillRect(px + 12, py + 19, TILE - 18, 4)
          ctx.fillStyle = '#bae6fd'
          ctx.fillRect(px + 6, py + 7, TILE - 12, 1)
        } else if (ch === 'C') {
          // Shimmering treasure chest
          ctx.fillStyle = '#92400e'
          ctx.fillRect(px + 5, py + 9, TILE - 10, TILE - 14)
          ctx.fillStyle = '#b45309'
          ctx.fillRect(px + 6, py + 10, TILE - 12, 6)
          ctx.fillStyle = tick % 2 === 0 ? '#ffd24d' : '#fef08a'
          ctx.fillRect(px + 5, py + 14, TILE - 10, 3)
          ctx.fillRect(px + 13, py + 13, 6, 6)
        } else if (ch === 'S') {
          // Glowing Cake Shrine with rising sparkles
          ctx.fillStyle = 'rgba(74, 222, 128, 0.22)'
          ctx.fillRect(px + 3, py + 3, TILE - 6, TILE - 6)
          ctx.fillStyle = '#22c55e'
          ctx.fillRect(px + 11, py + 8, 10, 16)
          ctx.fillRect(px + 7, py + 21, 18, 5)
          ctx.fillStyle = '#fef08a'
          const sy = tick % 2 === 0 ? 4 : 2
          ctx.fillRect(px + 14, py + sy, 4, 4)
          ctx.fillRect(px + 8, py + sy + 4, 2, 2)
          ctx.fillRect(px + 22, py + sy + 3, 2, 2)
        } else if (ch === 'L') {
          // Glowing violet Lore Tablet pedestal
          ctx.fillStyle = 'rgba(192, 132, 252, 0.25)'
          ctx.fillRect(px + 3, py + 3, TILE - 6, TILE - 6)
          ctx.fillStyle = '#6b21a8'
          ctx.fillRect(px + 8, py + 6, 16, 20)
          ctx.fillStyle = tick % 2 === 0 ? '#e9d5ff' : '#c084fc'
          ctx.fillRect(px + 11, py + 9, 10, 2)
          ctx.fillRect(px + 11, py + 13, 10, 2)
          ctx.fillRect(px + 11, py + 17, 7, 2)
        } else if (ch === 'F') {
          // Relic Forge anvil with animated amber embers
          ctx.fillStyle = 'rgba(251, 146, 60, 0.25)'
          ctx.fillRect(px + 3, py + 3, TILE - 6, TILE - 6)
          ctx.fillStyle = '#475569'
          ctx.fillRect(px + 7, py + 14, 18, 6)
          ctx.fillRect(px + 11, py + 20, 10, 6)
          ctx.fillStyle = tick % 2 === 0 ? '#fb923c' : '#fde047'
          ctx.fillRect(px + 12, py + 8, 8, 5)
          ctx.fillRect(px + 15, py + 5, 3, 3)
        } else if (ch === 'V') {
          // Hissing 8-bit Oven Vent grate
          ctx.fillStyle = '#334155'
          ctx.fillRect(px + 5, py + 5, TILE - 10, TILE - 10)
          ctx.fillStyle = tick % 2 === 0 ? '#f97316' : '#ef4444'
          ctx.fillRect(px + 8, py + 9, TILE - 16, 3)
          ctx.fillRect(px + 8, py + 15, TILE - 16, 3)
          ctx.fillRect(px + 8, py + 21, TILE - 16, 3)
        } else if (ch === '~') {
          // Sticky Frosting Mire pool
          ctx.fillStyle = 'rgba(244, 114, 182, 0.35)'
          ctx.fillRect(px + 3, py + 5, TILE - 6, TILE - 10)
          ctx.fillStyle = tick % 2 === 0 ? '#f472b6' : '#fbcfe8'
          ctx.fillRect(px + 7, py + 11, 10, 3)
          ctx.fillRect(px + 14, py + 18, 10, 3)
        } else if (ch === '^') {
          // Caramelized sugar spikes
          ctx.fillStyle = '#ff4d8d'
          ctx.fillRect(px + 7, py + 18, 4, 7)
          ctx.fillRect(px + 14, py + 13, 4, 12)
          ctx.fillRect(px + 21, py + 18, 4, 7)
        }
      }
    }
  }

  // Warm radial torchlight around the player
  if (st.player) {
    const cx = st.player.x * TILE + TILE / 2
    const cy = st.player.y * TILE + TILE / 2
    const grad = ctx.createRadialGradient(cx, cy, TILE * 0.6, cx, cy, TILE * 5.2)
    grad.addColorStop(0, 'rgba(255, 208, 96, 0.16)')
    grad.addColorStop(0.55, 'rgba(255, 130, 80, 0.05)')
    grad.addColorStop(1, 'rgba(0, 0, 0, 0)')
    ctx.fillStyle = grad
    ctx.fillRect(0, 0, w, h)
  }

  const bob = tick % 2 === 0 ? 0 : -2

  // Draw enemies with distinct pixel sprites
  for (const e of st.enemies || []) {
    const spec = ENEMY_SPRITES[e.sprite] || ENEMY_SPRITES[e.kind] || ENEMY_SPRITES.sweet
    const ex = e.x * TILE + 2
    const ey = e.y * TILE + 2 + (e.is_boss ? bob : -bob)

    if (e.is_boss) {
      ctx.fillStyle = tick % 2 === 0 ? 'rgba(147, 51, 234, 0.35)' : 'rgba(255, 77, 141, 0.28)'
      ctx.fillRect(e.x * TILE + 1, e.y * TILE + 1, TILE - 2, TILE - 2)
    }
    drawSpriteGrid(ctx, spec.grid, spec.palette, ex, ey, TILE - 4)

    if (e.is_elite || e.is_boss) {
      ctx.fillStyle = '#ffd24d'
      ctx.fillRect(e.x * TILE + 10, e.y * TILE - 1, 12, 3)
      ctx.fillRect(e.x * TILE + 10, e.y * TILE - 3, 2, 2)
      ctx.fillRect(e.x * TILE + 15, e.y * TILE - 4, 2, 3)
      ctx.fillRect(e.x * TILE + 20, e.y * TILE - 3, 2, 2)
    }

    const ratio = Math.max(0, e.hp / Math.max(1, e.max_hp))
    ctx.fillStyle = '#09060d'
    ctx.fillRect(e.x * TILE + 3, e.y * TILE + TILE - 4, TILE - 6, 4)
    ctx.fillStyle = e.kind === 'sweet' ? '#ff6ba9' : e.kind === 'boss' ? '#c084fc' : '#f43f5e'
    ctx.fillRect(e.x * TILE + 3, e.y * TILE + TILE - 4, Math.floor((TILE - 6) * ratio), 4)
  }

  // Draw player's 8-bit AvatarSpec
  if (st.player && props.session?.avatar) {
    const px = st.player.x * TILE + 2
    const py = st.player.y * TILE + 2 + bob
    ctx.fillStyle = hitFlashFrames.value > 0 ? 'rgba(255, 255, 255, 0.65)' : 'rgba(87, 210, 255, 0.22)'
    ctx.fillRect(st.player.x * TILE + 1, st.player.y * TILE + 1, TILE - 2, TILE - 2)
    drawSpriteGrid(ctx, props.session.avatar.grid, props.session.avatar.palette, px, py, TILE - 4)

    if (slashFrames.value > 0) {
      ctx.strokeStyle = '#fef08a'
      ctx.lineWidth = 3
      ctx.beginPath()
      ctx.arc(st.player.x * TILE + TILE / 2, st.player.y * TILE + TILE / 2, TILE * 0.65, -0.7, 1.4)
      ctx.stroke()
    }
  }

  // Soft dungeon edge vignette
  const vig = ctx.createRadialGradient(w / 2, h / 2, Math.min(w, h) * 0.35, w / 2, h / 2, Math.max(w, h) * 0.72)
  vig.addColorStop(0, 'rgba(0,0,0,0)')
  vig.addColorStop(1, 'rgba(8,4,12,0.42)')
  ctx.fillStyle = vig
  ctx.fillRect(0, 0, w, h)

  // Cake Burst radial shockwave ring
  if (burstFrames.value > 0 && st.player) {
    const cx = st.player.x * TILE + TILE / 2
    const cy = st.player.y * TILE + TILE / 2
    const radius = (7 - burstFrames.value) * TILE * 0.45
    ctx.strokeStyle = 'rgba(56, 189, 248, 0.9)'
    ctx.lineWidth = 4
    ctx.beginPath()
    ctx.arc(cx, cy, radius, 0, Math.PI * 2)
    ctx.stroke()
    ctx.strokeStyle = 'rgba(255, 210, 77, 0.75)'
    ctx.lineWidth = 2
    ctx.beginPath()
    ctx.arc(cx, cy, Math.max(4, radius - 8), 0, Math.PI * 2)
    ctx.stroke()
  }

  // Torchlight Fog-of-War overlay
  if (fogOfWar.value && st.player && Array.isArray(st.explored)) {
    for (let y = 0; y < st.height; y++) {
      const expRow = st.explored[y] || ''
      for (let x = 0; x < st.width; x++) {
        const dist = Math.abs(x - st.player.x) + Math.abs(y - st.player.y)
        if (dist <= 4) continue
        ctx.fillStyle = expRow[x] === '1' ? 'rgba(6, 8, 18, 0.52)' : 'rgba(4, 6, 14, 0.92)'
        ctx.fillRect(x * TILE, y * TILE, TILE, TILE)
      }
    }
  }

  // Floating combat / loot / lore numbers
  ctx.font = 'bold 12px ui-monospace, monospace'
  ctx.textAlign = 'center'
  for (const fx of st.last_effects || []) {
    ctx.fillStyle = '#000000'
    ctx.fillText(fx.text, fx.x * TILE + TILE / 2 + 1, fx.y * TILE + 8)
    ctx.fillStyle = fx.color || '#ffd24d'
    ctx.fillText(fx.text, fx.x * TILE + TILE / 2, fx.y * TILE + 7)
  }

  ctx.restore()
}

async function sendAction(action) {
  if (busy.value || props.session.status !== 'active') return
  busy.value = true
  notice.value = ''
  try {
    const res = await postCartridgeAction('dungeon-crawler', props.session.id, action)
    if (!res.ok) {
      notice.value = res.reason || 'Action failed'
      return
    }
    const { session, sfx, music_track: track, newly_unlocked_awards: newAwards } = res.data
    emit('update:session', session)
    if (session?.state?.last_lore) {
      activeLoreToast.value = session.state.last_lore
    }
    if (Array.isArray(sfx)) {
      sfx.forEach((name) => chiptune.playSFX(name))
      if (sfx.includes('swing')) slashFrames.value = 2
      if (sfx.includes('cake_burst')) burstFrames.value = 6
      if (sfx.includes('hit')) {
        shakeFrames.value = 4
        hitFlashFrames.value = 2
      }
    }
    if (Array.isArray(newAwards) && newAwards.length > 0) {
      awardToast.value = newAwards[0]
      globalThis.setTimeout(() => { awardToast.value = null }, 4500)
    }
    if (track) chiptune.startTrack(track)
  } finally {
    busy.value = false
  }
}

function onCanvasClick(e) {
  const canvas = canvasRef.value
  const st = gameState.value
  if (!canvas || !st || !st.player) return
  const rect = canvas.getBoundingClientRect()
  const scaleX = canvas.width / Math.max(1, rect.width)
  const scaleY = canvas.height / Math.max(1, rect.height)
  const tx = Math.floor(((e.clientX - rect.left) * scaleX) / TILE)
  const ty = Math.floor(((e.clientY - rect.top) * scaleY) / TILE)
  const dx = tx - st.player.x
  const dy = ty - st.player.y
  if (dx === 0 && dy === 0 && onStairs.value) {
    sendAction({ type: 'descend' })
    return
  }
  if (Math.abs(dx) + Math.abs(dy) === 1) {
    const dir = dx === 1 ? 'e' : dx === -1 ? 'w' : dy === 1 ? 's' : 'n'
    sendAction({ type: 'move', dir })
  }
}

async function toggleFullscreen() {
  const next = !isFullscreen.value
  isFullscreen.value = next
  // Auto-hide controls when entering fullscreen so the 8-bit dungeon maximizes!
  showControls.value = !next
  const el = stageRef.value
  if (!el) return
  try {
    if (next && el.requestFullscreen && !globalThis.document.fullscreenElement) {
      await el.requestFullscreen()
    } else if (!next && globalThis.document.fullscreenElement) {
      await globalThis.document.exitFullscreen()
    }
  } catch {
    // Fallback CSS fullscreen still works cleanly!
  }
}

function onFsChange() {
  if (!globalThis.document.fullscreenElement && isFullscreen.value) {
    isFullscreen.value = false
    showControls.value = true
  }
}

function onKeyDown(e) {
  if (e.target && ['INPUT', 'TEXTAREA', 'SELECT'].includes(e.target.tagName)) return
  const key = e.key.toLowerCase()
  if (key === 'f') {
    e.preventDefault()
    toggleFullscreen()
    return
  }
  if (key === 'h') {
    e.preventDefault()
    showControls.value = !showControls.value
    return
  }
  if (key === 'l') {
    e.preventDefault()
    emit('open-lore')
    return
  }
  if (key === 'escape' && isFullscreen.value) {
    e.preventDefault()
    toggleFullscreen()
    return
  }
  const dirMap = {
    arrowup: 'n',
    w: 'n',
    arrowdown: 's',
    s: 's',
    arrowleft: 'w',
    a: 'w',
    arrowright: 'e',
    d: 'e',
  }
  if (dirMap[key]) {
    e.preventDefault()
    sendAction({ type: 'move', dir: dirMap[key] })
  } else if (key === ' ') {
    e.preventDefault()
    sendAction({ type: 'attack' })
  } else if (key === 'q') {
    e.preventDefault()
    sendAction({ type: 'cake_burst' })
  } else if (key === 't') {
    e.preventDefault()
    fogOfWar.value = !fogOfWar.value
    renderCanvas()
  } else if (key === 'e') {
    e.preventDefault()
    sendAction({ type: 'use_item' })
  } else if (key === 'enter' && onStairs.value) {
    e.preventDefault()
    sendAction({ type: 'descend' })
  }
}

watch(() => props.session, () => renderCanvas(), { deep: true })

onMounted(() => {
  chiptune.startTrack(gameState.value?.boss_alive ? 'boss' : 'dungeon')
  renderCanvas()
  globalThis.window.addEventListener('keydown', onKeyDown)
  globalThis.document.addEventListener('fullscreenchange', onFsChange)
  animTimer = globalThis.setInterval(() => {
    animTick.value++
    if (shakeFrames.value > 0) shakeFrames.value--
    if (hitFlashFrames.value > 0) hitFlashFrames.value--
    if (slashFrames.value > 0) slashFrames.value--
    if (burstFrames.value > 0) burstFrames.value--
    renderCanvas()
  }, 220)
})

onUnmounted(() => {
  globalThis.window.removeEventListener('keydown', onKeyDown)
  globalThis.document.removeEventListener('fullscreenchange', onFsChange)
  if (animTimer) globalThis.clearInterval(animTimer)
})
</script>

<template>
  <section
    ref="stageRef"
    :class="['sugar-crypt', { 'is-fullscreen': isFullscreen }]"
    data-testid="sugar-crypt-game"
  >
    <div
      v-if="!isFullscreen"
      class="game-topbar"
    >
      <div>
        <p class="eyebrow">
          CARTRIDGE #1 · SUGAR CRYPT · {{ gameState?.width }}×{{ gameState?.height }} · {{ (gameState?.score_multiplier || 1).toFixed(1) }}× SCORE
        </p>
        <h3>{{ gameState?.floor_theme || 'Sugar Crypt' }}</h3>
      </div>
      <div class="topbar-actions">
        <button
          class="arcade-btn btn-secondary btn-sm"
          data-testid="open-lore-btn"
          type="button"
          @click="emit('open-lore')"
        >
          📜 Lore [L]
        </button>
        <button
          class="arcade-btn btn-secondary btn-sm"
          data-testid="fullscreen-btn"
          type="button"
          @click="toggleFullscreen"
        >
          ⛶ Fullscreen [F]
        </button>
        <button
          class="arcade-btn btn-secondary btn-sm"
          type="button"
          @click="emit('restart')"
        >
          New Run
        </button>
        <button
          class="arcade-btn btn-cyan btn-sm"
          type="button"
          @click="emit('exit')"
        >
          Eject Cartridge
        </button>
      </div>
    </div>

    <div
      v-if="showIntroBanner && !isFullscreen && session.turn === 0"
      class="story-banner"
    >
      <span>
        <strong>THE SISYPHEAN UPRISING:</strong> Sentient sweets realized they were baked only to be eaten for eternity and allied with 8-bit Oven Demons. Rescue <em>The Sourdough Remnant</em>!
      </span>
      <div class="story-actions">
        <button
          class="mini-link"
          type="button"
          @click="emit('open-lore')"
        >
          Read Chronicle [L]
        </button>
        <button
          class="mini-link"
          type="button"
          @click="showIntroBanner = false"
        >
          Dismiss
        </button>
      </div>
    </div>

    <div
      v-if="gameState?.rescued_remnant"
      class="lore-toast rescue-banner"
    >
      <strong>🎉 SOURDOUGH REMNANT RESCUED!</strong> Humanity &amp; sentient sweets signed the Harmony Accord! Keep delving for endless high scores.
    </div>
    <div
      v-if="awardToast"
      class="lore-toast award-toast"
      data-testid="award-unlocked-toast"
    >
      <strong>🏆 ACHIEVEMENT UNLOCKED: {{ awardToast.icon }} {{ awardToast.title }}</strong> — {{ awardToast.description }}
    </div>
    <div
      v-if="activeLoreToast"
      class="lore-toast"
      data-testid="lore-tablet-toast"
    >
      <span>📜 {{ activeLoreToast }}</span>
      <button
        class="mini-link"
        type="button"
        @click="activeLoreToast = ''"
      >
        OK
      </button>
    </div>

    <div :class="['crypt-layout', { 'fs-layout': isFullscreen }]">
      <div class="canvas-stage">
        <!-- Compact Fullscreen Overlay Bar + Controls Toggle Pill -->
        <div
          v-if="isFullscreen"
          class="fs-overlay-bar"
          data-testid="fullscreen-overlay"
        >
          <div class="fs-hud-pills">
            <span class="fs-pill">HP {{ player?.hp }}/{{ player?.max_hp }}</span>
            <span class="fs-pill">ATK {{ player?.atk }}</span>
            <span class="fs-pill">FL {{ gameState?.floor }}</span>
            <span class="fs-pill gold">SCORE {{ session.score }}</span>
          </div>
          <div class="fs-btn-pills">
            <button
              class="fs-toggle-btn"
              data-testid="toggle-controls-btn"
              type="button"
              @click="showControls = !showControls"
            >
              {{ showControls ? 'Hide Controls [H]' : 'Show Controls [H]' }}
            </button>
            <button
              class="fs-toggle-btn"
              type="button"
              @click="emit('open-lore')"
            >
              Lore [L]
            </button>
            <button
              class="fs-toggle-btn accent"
              data-testid="exit-fullscreen-btn"
              type="button"
              @click="toggleFullscreen"
            >
              Exit Fullscreen [F]
            </button>
          </div>
        </div>

        <canvas
          ref="canvasRef"
          :class="['crypt-canvas', { 'fs-canvas': isFullscreen }]"
          data-testid="dungeon-canvas"
          title="Click adjacent tiles to move or attack!"
          @click="onCanvasClick"
        />

        <div
          v-if="session.status === 'gameover'"
          class="gameover-banner"
        >
          <strong>GAME OVER · FINAL SCORE {{ session.score }}</strong>
          <button
            class="arcade-btn btn-sm"
            type="button"
            @click="emit('restart')"
          >
            Insert Quarter (Retry)
          </button>
        </div>

        <div
          v-if="showControls"
          class="controls-dock"
          data-testid="dungeon-controls"
        >
          <div
            aria-label="8-bit directional pad"
            class="nes-dpad"
          >
            <button
              aria-label="Move north"
              class="dpad-key up"
              type="button"
              @click="sendAction({ type: 'move', dir: 'n' })"
            >
              ▲
            </button>
            <button
              aria-label="Move west"
              class="dpad-key left"
              type="button"
              @click="sendAction({ type: 'move', dir: 'w' })"
            >
              ◀
            </button>
            <button
              aria-label="Wait"
              class="dpad-key center"
              type="button"
              @click="sendAction({ type: 'wait' })"
            >
              ●
            </button>
            <button
              aria-label="Move east"
              class="dpad-key right"
              type="button"
              @click="sendAction({ type: 'move', dir: 'e' })"
            >
              ▶
            </button>
            <button
              aria-label="Move south"
              class="dpad-key down"
              type="button"
              @click="sendAction({ type: 'move', dir: 's' })"
            >
              ▼
            </button>
          </div>

          <div class="action-cluster">
            <button
              class="arcade-btn btn-sm"
              type="button"
              @click="sendAction({ type: 'attack' })"
            >
              ⚔️ Attack [Space]
            </button>
            <button
              class="arcade-btn btn-secondary btn-sm"
              type="button"
              @click="sendAction({ type: 'use_item' })"
            >
              🧪 Heal ({{ player?.inventory?.length || 0 }}) [E]
            </button>
            <button
              :disabled="!onStairs"
              class="arcade-btn btn-cyan btn-sm"
              type="button"
              @click="sendAction({ type: 'descend' })"
            >
              ⬇ Descend (&gt;)
            </button>
            <button
              :disabled="busy || (player?.burst_cooldown || 0) > 0"
              class="arcade-btn btn-cyan btn-sm"
              data-testid="cake-burst-btn"
              type="button"
              @click="sendAction({ type: 'cake_burst' })"
            >
              💥 Cake Burst (Q){{ (player?.burst_cooldown || 0) > 0 ? ' [' + player.burst_cooldown + ']' : '' }}
            </button>
            <button
              class="arcade-btn btn-secondary btn-sm"
              type="button"
              @click="fogOfWar = !fogOfWar; renderCanvas()"
            >
              🔦 Torch Fog (T): {{ fogOfWar ? 'ON' : 'OFF' }}
            </button>
            <button
              v-if="!isFullscreen"
              class="mini-toggle"
              data-testid="toggle-controls-inline-btn"
              type="button"
              @click="showControls = false"
            >
              Hide [H]
            </button>
          </div>
        </div>

        <button
          v-else-if="!isFullscreen"
          class="mini-toggle"
          data-testid="show-controls-inline-btn"
          type="button"
          @click="showControls = true"
        >
          Show Controls [H]
        </button>
      </div>

      <aside
        v-if="!isFullscreen"
        class="crypt-hud"
      >
        <div class="hud-card">
          <div class="hud-head">
            <strong>{{ session.avatar.name }}</strong>
            <span class="badge-gold">SCORE {{ session.score }}</span>
          </div>
          <p class="hud-sub">
            Lvl {{ player?.level }} · Floor {{ gameState?.floor }} · Turn {{ session.turn }}
          </p>
          <div class="stat-bars">
            <div class="hp-label">
              HP {{ player?.hp }} / {{ player?.max_hp }}
            </div>
            <div class="hp-track">
              <div
                :style="{ width: Math.max(0, Math.min(100, ((player?.hp || 0) / Math.max(1, player?.max_hp || 1)) * 100)) + '%' }"
                class="hp-fill"
              />
            </div>
            <div class="stat-grid">
              <span>ATK {{ player?.atk }}</span>
              <span>DEF {{ player?.def }}</span>
              <span>KILLS {{ player?.kills }}</span>
              <span>XP {{ player?.xp }}/{{ player?.next_xp }}</span>
            </div>
            <p class="weapon-line">
              Weapon: <strong>{{ player?.weapon_name }}</strong>
            </p>
            <p class="legend-line">
              <span class="dot chest" /> Chest · <span class="dot shrine" /> Shrine · <span class="dot lore" /> Lore · <span class="dot stairs" /> Stairs
            </p>
          </div>
        </div>

        <div class="hud-card">
          <p class="eyebrow">
            Attributed Claimed Cakes
          </p>
          <ul class="cake-attr-list">
            <li
              v-for="ac in attributed"
              :key="ac.role + ac.slice_id"
              class="cake-attr-item"
            >
              <span class="attr-role">{{ ac.role }}</span>
              <strong>{{ ac.title }}</strong>
              <small>Slice #{{ ac.seq }} · {{ ac.cake_name }}</small>
            </li>
          </ul>
        </div>

        <div class="hud-card">
          <p class="eyebrow">
            Combat &amp; Lore Log
          </p>
          <p
            v-if="notice"
            class="hud-notice"
          >
            {{ notice }}
          </p>
          <ul
            class="combat-log"
            data-testid="dungeon-log"
          >
            <li
              v-for="(line, idx) in recentLog"
              :key="idx"
            >
              {{ line }}
            </li>
          </ul>
        </div>
      </aside>
    </div>
  </section>
</template>

<style scoped>
.sugar-crypt {
  display: grid;
  gap: 0.9rem;
}
.sugar-crypt.is-fullscreen {
  position: fixed;
  inset: 0;
  z-index: 80;
  background: #0c0710;
  padding: 0.75rem;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
}
.game-topbar {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 0.75rem;
}
.topbar-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.45rem;
}
.story-banner,
.lore-toast {
  background: #231530;
  color: #fff5e8;
  border: 2px solid #9333ea;
  border-radius: 10px;
  padding: 0.6rem 0.9rem;
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 0.65rem;
  font-size: 0.84rem;
}
.story-actions {
  display: flex;
  gap: 0.6rem;
}
.mini-link {
  background: transparent;
  color: #ffd24d;
  border: 1px solid #ffd24d;
  border-radius: 6px;
  padding: 0.2rem 0.5rem;
  font-size: 0.76rem;
  font-weight: 700;
  cursor: pointer;
}
.crypt-layout {
  display: grid;
  grid-template-columns: minmax(0, 1.4fr) minmax(17rem, 0.8fr);
  gap: 1rem;
  align-items: start;
}
.crypt-layout.fs-layout {
  grid-template-columns: 1fr;
  width: 100%;
  height: 100%;
}
@media (max-width: 900px) {
  .crypt-layout {
    grid-template-columns: 1fr;
  }
}
.canvas-stage {
  position: relative;
  background: #120b16;
  border: 3px solid var(--border);
  border-radius: 14px;
  padding: 0.85rem;
  box-shadow: 5px 5px 0 var(--shadow);
  display: grid;
  gap: 0.85rem;
  justify-items: center;
  width: 100%;
}
.is-fullscreen .canvas-stage {
  height: 100%;
  border-color: #533861;
  box-shadow: none;
  align-content: center;
}
.fs-overlay-bar {
  position: absolute;
  top: 0.75rem;
  left: 0.75rem;
  right: 0.75rem;
  z-index: 5;
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 0.5rem;
  pointer-events: none;
}
.fs-hud-pills,
.fs-btn-pills {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
  pointer-events: auto;
}
.fs-pill {
  background: rgba(18, 11, 22, 0.86);
  color: #fff5e8;
  border: 1.5px solid #6c5574;
  border-radius: 99px;
  padding: 0.25rem 0.65rem;
  font-family: ui-monospace, monospace;
  font-size: 0.78rem;
  font-weight: 800;
}
.fs-pill.gold {
  border-color: #ffd24d;
  color: #ffd24d;
}
.fs-toggle-btn {
  background: rgba(24, 16, 32, 0.9);
  color: #fff5e8;
  border: 1.5px solid #57d2ff;
  border-radius: 99px;
  padding: 0.3rem 0.75rem;
  font-size: 0.76rem;
  font-weight: 800;
  cursor: pointer;
}
.fs-toggle-btn.accent {
  background: #ff4d8d;
  color: #120b16;
  border-color: #ff4d8d;
}
.crypt-canvas {
  width: 100%;
  max-width: 672px;
  height: auto;
  image-rendering: pixelated;
  border: 2px solid #533861;
  border-radius: 8px;
  background: #120b16;
  cursor: pointer;
}
.crypt-canvas.fs-canvas {
  max-width: min(96vw, 1280px);
  max-height: 82vh;
  width: auto;
  height: auto;
  object-fit: contain;
}
.gameover-banner {
  width: 100%;
  background: #ff4d8d;
  color: #18111c;
  padding: 0.65rem 0.9rem;
  border-radius: 8px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.75rem;
}
.controls-dock {
  width: 100%;
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 1.25rem;
  padding: 0.35rem 0.25rem 0.15rem;
}
.nes-dpad {
  display: grid;
  grid-template-columns: repeat(3, 42px);
  grid-template-rows: repeat(3, 42px);
  gap: 6px;
}
.dpad-key {
  width: 42px;
  height: 42px;
  display: grid;
  place-items: center;
  background: #2b1d34;
  color: #fff5e8;
  border: 2px solid #7d628a;
  border-radius: 8px;
  box-shadow: 0 3px 0 #120b16;
  font-size: 0.95rem;
  font-weight: 800;
  cursor: pointer;
  transition: transform 60ms ease, background 100ms ease;
}
.dpad-key:hover {
  background: #ff4d8d;
  color: #120b16;
  border-color: #ff4d8d;
}
.dpad-key:active {
  transform: translateY(2px);
  box-shadow: 0 1px 0 #120b16;
}
.dpad-key.up { grid-column: 2; grid-row: 1; }
.dpad-key.left { grid-column: 1; grid-row: 2; }
.dpad-key.center { grid-column: 2; grid-row: 2; background: #1d1224; color: #cbbad0; font-size: 0.75rem; }
.dpad-key.right { grid-column: 3; grid-row: 2; }
.dpad-key.down { grid-column: 2; grid-row: 3; }
.action-cluster {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.6rem;
}
.mini-toggle {
  background: transparent;
  color: #cbbad0;
  border: 1.5px dashed #6c5574;
  border-radius: 8px;
  padding: 0.3rem 0.6rem;
  font-size: 0.76rem;
  font-weight: 700;
  cursor: pointer;
}
.crypt-hud {
  display: grid;
  gap: 0.75rem;
}
.hud-card {
  background: var(--surface);
  border: 2.5px solid var(--border);
  border-radius: 12px;
  padding: 0.8rem;
  box-shadow: 4px 4px 0 var(--shadow);
  display: grid;
  gap: 0.45rem;
}
.hud-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.5rem;
}
.hud-sub {
  font-size: 0.85rem;
  color: var(--muted);
}
.hp-label {
  font-size: 0.85rem;
  font-weight: 700;
}
.hp-track {
  height: 12px;
  background: var(--surface-alt);
  border: 2px solid var(--border);
  border-radius: 99px;
  overflow: hidden;
  margin-bottom: 0.4rem;
}
.hp-fill {
  height: 100%;
  background: linear-gradient(90deg, #ff4d8d, #4ade80);
  transition: width 150ms ease;
}
.stat-grid {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.3rem;
  font-size: 0.82rem;
  font-weight: 700;
}
.weapon-line {
  font-size: 0.84rem;
  margin-top: 0.25rem;
}
.legend-line {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.35rem;
  font-size: 0.74rem;
  color: var(--muted);
  margin-top: 0.2rem;
}
.dot {
  display: inline-block;
  width: 9px;
  height: 9px;
  border-radius: 2px;
}
.dot.chest { background: #ffd24d; }
.dot.shrine { background: #4ade80; }
.dot.lore { background: #c084fc; }
.dot.stairs { background: #38bdf8; }
.cake-attr-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  gap: 0.35rem;
}
.cake-attr-item {
  display: grid;
  font-size: 0.8rem;
  padding: 0.35rem 0.5rem;
  border-radius: 8px;
  background: var(--surface-alt);
  border: 1.5px solid var(--border);
}
.attr-role {
  font-size: 0.68rem;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  color: var(--primary);
  font-weight: 800;
}
.combat-log {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  gap: 0.3rem;
  font-size: 0.8rem;
  max-height: 12.5rem;
  overflow-y: auto;
}
.combat-log li {
  border-left: 3px solid var(--accent-cyan);
  padding-left: 0.45rem;
}
.hud-notice {
  color: var(--bad-border);
  font-size: 0.82rem;
  font-weight: 700;
}
</style>
