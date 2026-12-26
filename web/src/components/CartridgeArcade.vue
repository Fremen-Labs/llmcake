<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  getCartridgeAwards,
  getCartridgeLeaderboard,
  getCartridges,
  postCartridgeExpand,
  postCartridgeSession,
  postCartridgeUnlock,
} from '../adapters/api.js'
import { chiptune } from '../audio/chiptune.js'
import BakeryMudTerminal from './BakeryMudTerminal.vue'
import LoreCodexModal from './LoreCodexModal.vue'
import SugarCryptGame from './SugarCryptGame.vue'

const emit = defineEmits(['close', 'balance-changed'])

const loading = ref(true)
const error = ref('')
const slicesEarned = ref(0)
const walletBalance = ref(0)
const cartridges = ref([])
const avatarPresets = ref([])
const expansionTracks = ref([])
const mudExpansionTracks = ref([])
const loreChapters = ref([])
const selectedAvatarId = ref('baker-knight')
const playerName = ref('Bimble')
const hiddenDiscovered = ref(false)
const secretToast = ref('')
const showLoreModal = ref(false)
const maxFloorSeen = ref(1)

const activeSession = ref(null)
const leaderboard = ref([])
const awards = ref([])
const awardsUnlocked = ref(0)
const awardsTotal = ref(0)
const leaderboardCartridgeId = ref('dungeon-crawler')
const busyId = ref('')
const expandBusyId = ref('')

const muted = ref(false)
const volume = ref(0.25)
const previewCanvasRef = ref(null)

let typedBuffer = ''
const KONAMI = ['ArrowUp', 'ArrowUp', 'ArrowDown', 'ArrowDown', 'ArrowLeft', 'ArrowRight', 'ArrowLeft', 'ArrowRight', 'b', 'a']
let konamiIdx = 0

const totalExpansionTiers = computed(() =>
  expansionTracks.value.reduce((sum, t) => sum + (t.tier || 0), 0),
)

const selectedAvatar = computed(() => {
  return avatarPresets.value.find((a) => a.id === selectedAvatarId.value) || avatarPresets.value[0] || null
})

const previewASCII = computed(() => {
  const av = selectedAvatar.value
  if (!av || !Array.isArray(av.grid)) return ''
  const ramp = '@#%*+=-:.'
  return av.grid.map((row) => {
    let out = ''
    for (const ch of row) {
      if (ch === '.' || ch === ' ') {
        out += '  '
      } else {
        const hex = av.palette?.[ch] || '#ffffff'
        const r = Number.parseInt(hex.slice(1, 3), 16) || 128
        const g = Number.parseInt(hex.slice(3, 5), 16) || 128
        const b = Number.parseInt(hex.slice(5, 7), 16) || 128
        const lum = Math.round((299 * r + 587 * g + 114 * b) / 1000)
        const idx = Math.max(0, Math.min(ramp.length - 1, Math.floor((lum * (ramp.length - 1)) / 255)))
        out += ramp[idx] + ramp[idx]
      }
    }
    return out
  }).join('\n')
})

function drawAvatarPreview() {
  const canvas = previewCanvasRef.value
  const av = selectedAvatar.value
  if (!canvas || !av || !Array.isArray(av.grid)) return
  const ctx = canvas.getContext('2d')
  if (!ctx) return
  ctx.imageSmoothingEnabled = false
  ctx.clearRect(0, 0, canvas.width, canvas.height)
  ctx.fillStyle = '#18111c'
  ctx.fillRect(0, 0, canvas.width, canvas.height)
  const rows = av.grid.length
  const cols = av.grid[0].length || 12
  const px = Math.floor(Math.min(canvas.width / cols, canvas.height / rows))
  const ox = Math.floor((canvas.width - cols * px) / 2)
  const oy = Math.floor((canvas.height - rows * px) / 2)
  for (let r = 0; r < rows; r++) {
    for (let c = 0; c < av.grid[r].length; c++) {
      const ch = av.grid[r][c]
      if (ch === '.' || ch === ' ') continue
      ctx.fillStyle = av.palette?.[ch] || '#ffffff'
      ctx.fillRect(ox + c * px, oy + r * px, px, px)
    }
  }
}

async function loadCatalog() {
  loading.value = true
  error.value = ''
  try {
    const data = await getCartridges(hiddenDiscovered.value)
    slicesEarned.value = data.slices_earned
    walletBalance.value = typeof data.wallet_balance === 'number' ? data.wallet_balance : data.slices_earned
    cartridges.value = data.cartridges
    avatarPresets.value = data.avatar_presets || []
    expansionTracks.value = data.expansion_tracks || []
    mudExpansionTracks.value = data.mud_expansion_tracks || []
    loreChapters.value = data.lore_chapters || []
    if (!selectedAvatarId.value && avatarPresets.value.length > 0) {
      selectedAvatarId.value = avatarPresets.value[0].id
    }
    await Promise.all([loadLeaderboard(leaderboardCartridgeId.value), loadAwards()])
  } catch {
    error.value = 'Could not load Cartridge Arcade catalog.'
  } finally {
    loading.value = false
  }
}

async function loadAwards() {
  const data = await getCartridgeAwards()
  awards.value = data.awards || []
  awardsUnlocked.value = data.unlocked_count || 0
  awardsTotal.value = data.total_count || awards.value.length
}

async function loadLeaderboard(id) {
  leaderboardCartridgeId.value = id
  leaderboard.value = await getCartridgeLeaderboard(id)
}

async function onUnlock(cart) {
  busyId.value = cart.id
  error.value = ''
  try {
    const res = await postCartridgeUnlock(cart.id)
    if (!res.ok) {
      error.value = res.reason || 'Need more cake slices to unlock this cartridge.'
      return
    }
    chiptune.playSFX('level_up')
    await loadCatalog()
  } finally {
    busyId.value = ''
  }
}

async function onExpandMud(track) {
  if (!track || expandBusyId.value) return
  expandBusyId.value = track.id
  error.value = ''
  try {
    const res = await postCartridgeExpand('hidden-mud', track.id)
    if (!res.ok) {
      error.value = res.reason || 'Could not expand Crumb Zero yet.'
      return
    }
    chiptune.playSFX('level_up')
    walletBalance.value = res.data.wallet_balance ?? walletBalance.value
    mudExpansionTracks.value = res.data.mud_expansion_tracks || []
    loadAwards()
  } finally {
    expandBusyId.value = ''
  }
}

async function onExpandDungeon(track) {
  expandBusyId.value = track.id
  error.value = ''
  try {
    const res = await postCartridgeExpand('dungeon-crawler', track.id)
    if (!res.ok) {
      error.value = res.reason || 'Could not expand dungeon.'
      return
    }
    chiptune.playSFX('level_up')
    walletBalance.value = res.data.wallet_balance
    expansionTracks.value = res.data.expansion_tracks || []
    loadAwards()
    emit('balance-changed')
  } finally {
    expandBusyId.value = ''
  }
}

async function onInsertCartridge(cartId) {
  busyId.value = cartId
  error.value = ''
  try {
    const res = await postCartridgeSession(cartId, {
      player_name: playerName.value.trim() || 'Bimble',
      avatar_id: selectedAvatarId.value,
    })
    if (!res.ok) {
      error.value = res.reason || 'Could not start cartridge session.'
      return
    }
    chiptune.playSFX('cartridge_insert')
    activeSession.value = res.session
  } finally {
    busyId.value = ''
  }
}

function onSessionUpdate(sess) {
  activeSession.value = sess
  const fl = sess?.state?.floor || 1
  if (fl > maxFloorSeen.value) maxFloorSeen.value = fl
}

async function revealHiddenMud(triggerLabel) {
  if (hiddenDiscovered.value) return
  hiddenDiscovered.value = true
  chiptune.playSFX('shrine')
  secretToast.value = 'SECRET CARTRIDGE DISCOVERED (' + triggerLabel + '): THE BAKERY BELOW unlocked in slot!'
  await loadCatalog()
}

function onToggleMute() {
  muted.value = !muted.value
  chiptune.setMuted(muted.value)
  if (!muted.value && !activeSession.value) {
    chiptune.startTrack('lobby')
  }
}

function onVolumeChange(e) {
  volume.value = Number(e.target.value)
  chiptune.setVolume(volume.value)
}

function onExitGame() {
  const prevId = activeSession.value?.cartridge_id || 'dungeon-crawler'
  activeSession.value = null
  chiptune.startTrack('lobby')
  loadLeaderboard(prevId)
  loadAwards()
}

function onGlobalKeyDown(e) {
  if (e.target && ['INPUT', 'TEXTAREA', 'SELECT'].includes(e.target.tagName)) return
  if (activeSession.value) return

  if (e.key.toLowerCase() === 'l') {
    e.preventDefault()
    showLoreModal.value = !showLoreModal.value
    return
  }

  const expected = KONAMI[konamiIdx]
  if (e.key === expected || e.key.toLowerCase() === expected) {
    konamiIdx++
    if (konamiIdx === KONAMI.length) {
      konamiIdx = 0
      revealHiddenMud('KONAMI CODE')
    }
  } else {
    konamiIdx = 0
  }

  if (e.key.length === 1) {
    typedBuffer = (typedBuffer + e.key.toLowerCase()).slice(-8)
    if (typedBuffer.endsWith('xyzzy')) {
      typedBuffer = ''
      revealHiddenMud('XYZZY')
    } else if (typedBuffer.endsWith('mud')) {
      typedBuffer = ''
      revealHiddenMud('MUD')
    }
  }
}

watch(selectedAvatar, () => drawAvatarPreview(), { flush: 'post' })

onMounted(async () => {
  await loadCatalog()
  drawAvatarPreview()
  globalThis.window.addEventListener('keydown', onGlobalKeyDown)
})

onUnmounted(() => {
  globalThis.window.removeEventListener('keydown', onGlobalKeyDown)
  chiptune.stopTrack()
})
</script>

<template>
  <section
    class="arcade-cabinet"
    data-testid="cartridge-arcade"
  >
    <header class="cabinet-bezel">
      <div class="bezel-title">
        <p class="eyebrow">
          LLMCAKE · 8-BIT CARTRIDGE ARCADE
        </p>
        <h2>Insert Cartridge &amp; Play Your Cake</h2>
      </div>

      <div class="bezel-controls">
        <button
          :title="hiddenDiscovered ? 'Secret MUD discovered!' : 'Blinking 1989 terminal LED...'"
          class="secret-led"
          data-testid="secret-mud-led"
          type="button"
          @click="revealHiddenMud('CRT BEZEL LED')"
        >
          &gt;_
        </button>

        <button
          class="arcade-btn btn-secondary btn-sm"
          data-testid="lobby-lore-btn"
          type="button"
          @click="showLoreModal = true"
        >
          📜 Lore [L]
        </button>

        <button
          class="arcade-btn btn-secondary btn-sm"
          data-testid="audio-mute-btn"
          type="button"
          @click="onToggleMute"
        >
          {{ muted ? '🔇 Muted' : '🔊 8-Bit Synth' }}
        </button>

        <input
          :value="volume"
          aria-label="8-bit synthesizer volume"
          class="vol-slider"
          max="1"
          min="0"
          step="0.05"
          type="range"
          @input="onVolumeChange"
        >

        <button
          class="arcade-btn btn-cyan btn-sm"
          type="button"
          @click="emit('close')"
        >
          ← Back to Bakery
        </button>
      </div>
    </header>

    <p
      v-if="secretToast"
      class="secret-banner"
      data-testid="secret-mud-banner"
    >
      {{ secretToast }}
    </p>
    <p
      v-if="error"
      class="arcade-error"
    >
      {{ error }}
    </p>

    <SugarCryptGame
      v-if="activeSession && activeSession.cartridge_id === 'dungeon-crawler'"
      :lore-chapters="loreChapters"
      :session="activeSession"
      :total-tiers="totalExpansionTiers"
      @exit="onExitGame"
      @open-lore="showLoreModal = true"
      @restart="onInsertCartridge('dungeon-crawler')"
      @update:session="onSessionUpdate"
    />

    <BakeryMudTerminal
      v-else-if="activeSession && activeSession.cartridge_id === 'hidden-mud'"
      :session="activeSession"
      @exit="onExitGame"
      @restart="onInsertCartridge('hidden-mud')"
      @update:session="activeSession = $event"
    />

    <div
      v-else
      class="lobby-grid"
    >
      <div class="lobby-main">
        <div class="arcade-card">
          <div class="card-head">
            <p class="eyebrow">
              Cartridge Slots · {{ slicesEarned }} Lifetime Slices · {{ walletBalance }} Wallet Balance
            </p>
            <span class="badge-gold">Non-destructive Milestone Unlocks</span>
          </div>

          <p
            v-if="loading"
            class="card-sub"
          >
            Blowing dust out of cartridge pins…
          </p>

          <div
            v-else
            class="cartridge-list"
          >
            <article
              v-for="cart in cartridges"
              :key="cart.id"
              :class="['cart-slot', { hidden: cart.hidden, unlocked: cart.unlocked }]"
              :data-testid="'cartridge-' + cart.id"
            >
              <div class="cart-head">
                <div>
                  <span class="cart-genre">{{ cart.genre.toUpperCase() }}</span>
                  <h3>{{ cart.title }}</h3>
                </div>
                <span :class="['cart-pill', { unlocked: cart.unlocked }]">
                  {{ cart.unlocked ? 'UNLOCKED' : cart.unlock_slices + ' SLICES' }}
                </span>
              </div>
              <p class="cart-sub">
                {{ cart.subtitle }}
              </p>
              <div class="cart-progress">
                <div
                  :style="{ width: Math.min(100, Math.round((slicesEarned / Math.max(1, cart.unlock_slices)) * 100)) + '%' }"
                  class="cart-progress-fill"
                />
              </div>
              <div class="cart-actions">
                <button
                  v-if="cart.unlocked"
                  :disabled="busyId === cart.id"
                  :data-testid="'play-' + cart.id"
                  class="arcade-btn btn-sm"
                  type="button"
                  @click="onInsertCartridge(cart.id)"
                >
                  {{ busyId === cart.id ? 'Booting…' : 'Insert Cartridge' }}
                </button>
                <button
                  v-else
                  :disabled="busyId === cart.id || cart.slices_needed > 0"
                  :data-testid="'unlock-' + cart.id"
                  class="arcade-btn btn-secondary btn-sm"
                  type="button"
                  @click="onUnlock(cart)"
                >
                  {{ cart.slices_needed > 0 ? 'Need ' + cart.slices_needed + ' more slices' : 'Unlock Cartridge (' + cart.unlock_slices + ' slices)' }}
                </button>
                <button
                  class="arcade-btn btn-cyan btn-sm"
                  type="button"
                  @click="loadLeaderboard(cart.id)"
                >
                  High Scores
                </button>
              </div>
            </article>
          </div>
        </div>

        <div
          class="arcade-card"
          data-testid="dungeon-expansions-panel"
        >
          <div class="card-head">
            <p class="eyebrow">
              Expand Sugar Crypt · Spend Wallet Slices
            </p>
            <span class="badge-gold">{{ walletBalance }} slices available</span>
          </div>
          <p class="card-sub">
            Permanently grow Sugar Crypt with bigger procedural chambers, deadlier Sisyphean baddies, and richer awards. Spending wallet slices never reduces lifetime unlocks or cake attribution.
          </p>
          <div class="expansion-grid">
            <article
              v-for="tr in expansionTracks"
              :key="tr.id"
              :data-testid="'expand-track-' + tr.id"
              class="expand-card"
            >
              <div class="expand-head">
                <strong>{{ tr.name }}</strong>
                <span class="tier-pips">
                  <span
                    v-for="n in tr.max_tier"
                    :key="n"
                    :class="['tier-pip', { filled: n <= tr.tier }]"
                  />
                </span>
              </div>
              <p class="expand-desc">
                {{ tr.description }}
              </p>
              <p class="expand-effect">
                Current: <strong>{{ tr.effect }}</strong>
              </p>
              <button
                :disabled="tr.tier >= tr.max_tier || walletBalance < tr.next_cost || expandBusyId === tr.id"
                :data-testid="'expand-btn-' + tr.id"
                class="arcade-btn btn-secondary btn-sm"
                type="button"
                @click="onExpandDungeon(tr)"
              >
                <template v-if="tr.tier >= tr.max_tier">
                  MAX TIER ({{ tr.max_tier }}/{{ tr.max_tier }})
                </template>
                <template v-else-if="expandBusyId === tr.id">
                  Expanding…
                </template>
                <template v-else>
                  Expand → Tier {{ tr.tier + 1 }} ({{ tr.next_cost }} slices)
                </template>
              </button>
            </article>
          </div>
        </div>

        <div
          class="arcade-card"
          data-testid="mud-expansions-panel"
        >
          <div class="card-head">
            <p class="eyebrow">
              Expand Crumb Zero MUD · Spend Wallet Slices
            </p>
            <span class="badge-gold">{{ walletBalance }} slices available</span>
          </div>
          <p class="card-sub">
            Permanently expand The Bakery Below: Crumb Zero with new Outer Districts on the live ASCII map, advanced Fortress Blueprints, and a Survivor Network.
          </p>
          <div class="expansion-grid">
            <article
              v-for="tr in mudExpansionTracks"
              :key="tr.id"
              :data-testid="'mud-expand-track-' + tr.id"
              class="expand-card"
            >
              <div class="expand-head">
                <strong>{{ tr.name }}</strong>
                <span class="tier-pips">
                  <span
                    v-for="n in tr.max_tier"
                    :key="n"
                    :class="['tier-pip', { filled: n <= tr.tier }]"
                  />
                </span>
              </div>
              <p class="expand-desc">
                {{ tr.description }}
              </p>
              <p class="expand-effect">
                Current: <strong>{{ tr.effect }}</strong>
              </p>
              <button
                :disabled="tr.tier >= tr.max_tier || walletBalance < tr.next_cost || expandBusyId === tr.id"
                :data-testid="'mud-expand-btn-' + tr.id"
                class="arcade-btn btn-secondary btn-sm"
                type="button"
                @click="onExpandMud(tr)"
              >
                <template v-if="tr.tier >= tr.max_tier">
                  MAX TIER ({{ tr.max_tier }}/{{ tr.max_tier }})
                </template>
                <template v-else-if="expandBusyId === tr.id">
                  Expanding…
                </template>
                <template v-else>
                  Expand → Tier {{ tr.tier + 1 }} ({{ tr.next_cost }} slices)
                </template>
              </button>
            </article>
          </div>
        </div>

        <div
          class="arcade-card"
          data-testid="arcade-awards-panel"
        >
          <div class="card-head">
            <div>
              <p class="eyebrow">
                Arcade Trophy Case · Persistent Awards
              </p>
              <p class="card-sub">
                Unlocked {{ awardsUnlocked }} / {{ awardsTotal }} achievements across Sugar Crypt &amp; Crumb Zero MUD.
              </p>
            </div>
            <span class="badge-gold">🏆 {{ awardsUnlocked }}/{{ awardsTotal }}</span>
          </div>
          <div class="awards-progress-track">
            <div
              :style="{ width: (awardsTotal ? Math.round((awardsUnlocked / awardsTotal) * 100) : 0) + '%' }"
              class="awards-progress-fill"
            />
          </div>
          <div class="awards-grid">
            <article
              v-for="aw in awards"
              :key="aw.id"
              :class="['award-tile', aw.rarity, { unlocked: aw.unlocked }]"
            >
              <div class="award-top">
                <span class="award-icon">{{ aw.icon }}</span>
                <span :class="['rarity-pill', aw.rarity]">{{ aw.rarity }}</span>
              </div>
              <h4>{{ aw.title }}</h4>
              <p class="award-desc">
                {{ aw.description }}
              </p>
              <div class="award-foot">
                <span
                  v-if="aw.unlocked"
                  class="award-done"
                >✓ UNLOCKED{{ aw.attributed_cake ? ' · ' + aw.attributed_cake : '' }}</span>
                <span
                  v-else
                  class="award-prog"
                >{{ aw.current }} / {{ aw.target }}</span>
              </div>
            </article>
          </div>
        </div>

        <div class="arcade-card">
          <div class="card-head">
            <p class="eyebrow">
              High Scores · {{ leaderboardCartridgeId }}
            </p>
          </div>
          <p
            v-if="leaderboard.length === 0"
            class="card-sub"
          >
            No high scores recorded yet — insert a cartridge and claim the #1 spot!
          </p>
          <ol
            v-else
            class="lb-list"
          >
            <li
              v-for="row in leaderboard.slice(0, 8)"
              :key="row.id"
              class="lb-row"
            >
              <strong>{{ row.player_name }}</strong> ({{ row.avatar_name }})
              <span class="lb-cake">{{ row.signature_cake }}</span>
              <span class="badge-gold">{{ row.score }} pts</span>
            </li>
          </ol>
        </div>
      </div>

      <aside class="lobby-side">
        <div class="arcade-card avatar-card">
          <p class="eyebrow">
            8-Bit Avatar Rig
          </p>
          <label class="field-label">
            Pilot Name
            <input
              v-model="playerName"
              class="pilot-input"
              maxlength="32"
              type="text"
            >
          </label>

          <div class="avatar-preview-row">
            <canvas
              ref="previewCanvasRef"
              class="avatar-canvas"
              height="96"
              width="96"
            />
            <div v-if="selectedAvatar">
              <h3>{{ selectedAvatar.name }}</h3>
              <p class="card-sub">
                {{ selectedAvatar.title }}
              </p>
              <small>Helm: {{ selectedAvatar.headgear }}</small>
            </div>
          </div>

          <div class="preset-chips">
            <button
              v-for="av in avatarPresets"
              :key="av.id"
              :class="['preset-btn', { active: av.id === selectedAvatarId }]"
              type="button"
              @click="selectedAvatarId = av.id"
            >
              {{ av.name }}
            </button>
          </div>

          <p class="eyebrow">
            Live MUD ASCII Preview
          </p>
          <pre class="mini-ascii">{{ previewASCII }}</pre>
        </div>
      </aside>
    </div>

    <LoreCodexModal
      v-if="showLoreModal"
      :chapters="loreChapters"
      :max-floor="maxFloorSeen"
      :total-tiers="totalExpansionTiers"
      @close="showLoreModal = false"
    />
  </section>
</template>

<style scoped>
.arcade-cabinet {
  display: grid;
  gap: 1.25rem;
}
.cabinet-bezel {
  background: var(--surface);
  border: 3px solid var(--border);
  border-radius: 16px;
  padding: 1rem 1.2rem;
  box-shadow: 6px 6px 0 var(--shadow);
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 0.75rem;
}
.bezel-controls {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.55rem;
}
.secret-led {
  background: #07130a;
  color: #5cff7e;
  border: 2px solid #1d5c2d;
  border-radius: 6px;
  padding: 0.25rem 0.5rem;
  font-family: ui-monospace, monospace;
  font-weight: 800;
  cursor: pointer;
  animation: blinkLed 1.6s steps(2, end) infinite;
}
@keyframes blinkLed {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.35; }
}
.vol-slider {
  width: 5.5rem;
  accent-color: var(--primary);
}
.secret-banner {
  background: #07130a;
  color: #5cff7e;
  border: 2px solid #5cff7e;
  border-radius: 10px;
  padding: 0.65rem 0.9rem;
  font-family: ui-monospace, monospace;
  font-size: 0.85rem;
  font-weight: 700;
}
.arcade-error {
  background: var(--bad-bg);
  border: 2px solid var(--bad-border);
  border-radius: 10px;
  padding: 0.65rem 0.9rem;
  font-weight: 700;
}
.lobby-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.35fr) minmax(18rem, 0.85fr);
  gap: 1.25rem;
  align-items: start;
}
@media (max-width: 900px) {
  .lobby-grid {
    grid-template-columns: 1fr;
  }
}
.lobby-main,
.lobby-side {
  display: grid;
  gap: 1rem;
}
.cartridge-list {
  display: grid;
  gap: 0.9rem;
  margin-top: 0.75rem;
}
.cart-slot {
  background: var(--surface-alt);
  border: 2.5px solid var(--border);
  border-radius: 12px;
  padding: 0.9rem;
  display: grid;
  gap: 0.5rem;
}
.cart-slot.hidden {
  border-color: #1d5c2d;
  box-shadow: 0 0 12px rgba(92, 255, 126, 0.2);
}
.cart-head {
  display: flex;
  justify-content: space-between;
  align-items: start;
  gap: 0.5rem;
}
.cart-genre {
  font-size: 0.7rem;
  letter-spacing: 0.08em;
  color: var(--primary);
  font-weight: 800;
}
.cart-pill {
  font-size: 0.72rem;
  font-weight: 800;
  padding: 0.2rem 0.55rem;
  border-radius: 99px;
  border: 2px solid var(--border);
  background: var(--surface);
}
.cart-pill.unlocked {
  background: var(--good-bg);
  border-color: var(--good-border);
}
.cart-sub {
  font-size: 0.88rem;
  color: var(--muted);
}
.cart-progress {
  height: 8px;
  background: var(--surface);
  border: 1.5px solid var(--border);
  border-radius: 99px;
  overflow: hidden;
}
.cart-progress-fill {
  height: 100%;
  background: linear-gradient(90deg, var(--primary), var(--accent-gold));
}
.cart-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin-top: 0.2rem;
}
.expansion-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(13.5rem, 1fr));
  gap: 0.75rem;
  margin-top: 0.75rem;
}
.expand-card {
  background: var(--surface-alt);
  border: 2px solid var(--border);
  border-radius: 12px;
  padding: 0.75rem;
  display: grid;
  gap: 0.45rem;
  align-content: space-between;
}
.expand-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 0.4rem;
}
.tier-pips {
  display: flex;
  gap: 4px;
}
.tier-pip {
  width: 10px;
  height: 10px;
  border-radius: 3px;
  border: 1.5px solid var(--border);
  background: var(--surface);
}
.tier-pip.filled {
  background: var(--accent-gold);
}
.expand-desc {
  font-size: 0.8rem;
  color: var(--muted);
}
.expand-effect {
  font-size: 0.78rem;
}
.avatar-card {
  display: grid;
  gap: 0.7rem;
}
.field-label {
  display: grid;
  gap: 0.25rem;
  font-size: 0.8rem;
  font-weight: 700;
}
.pilot-input {
  padding: 0.45rem 0.6rem;
  border: 2px solid var(--border);
  border-radius: 8px;
  background: var(--surface-alt);
  color: var(--fg);
  font: inherit;
}
.avatar-preview-row {
  display: flex;
  align-items: center;
  gap: 0.85rem;
}
.avatar-canvas {
  width: 84px;
  height: 84px;
  image-rendering: pixelated;
  border: 2.5px solid var(--border);
  border-radius: 10px;
  background: #18111c;
}
.preset-chips {
  display: flex;
  flex-wrap: wrap;
  gap: 0.4rem;
}
.preset-btn {
  border: 2px solid var(--border);
  background: var(--surface-alt);
  color: var(--fg);
  border-radius: 8px;
  padding: 0.3rem 0.55rem;
  font-size: 0.78rem;
  font-weight: 700;
  cursor: pointer;
}
.preset-btn.active {
  background: var(--primary);
  color: var(--primary-fg);
}
.mini-ascii {
  margin: 0;
  background: #07130a;
  color: #5cff7e;
  border: 2px solid #1d5c2d;
  border-radius: 8px;
  padding: 0.5rem;
  font-size: 0.58rem;
  line-height: 1.05;
  overflow-x: auto;
}
.lb-list {
  margin: 0.6rem 0 0;
  padding-left: 1.2rem;
  display: grid;
  gap: 0.45rem;
  font-size: 0.85rem;
}
.lb-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.45rem;
}
.lb-cake {
  color: var(--muted);
  font-size: 0.8rem;
}

.awards-progress-track {
  height: 8px;
  border-radius: 999px;
  background: rgba(15, 23, 42, 0.9);
  border: 1px solid rgba(255, 210, 77, 0.25);
  overflow: hidden;
  margin-bottom: 0.75rem;
}
.awards-progress-fill {
  height: 100%;
  background: linear-gradient(90deg, #ffd24d, #ff4d8d, #38bdf8);
  transition: width 0.3s ease;
}
.awards-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(175px, 1fr));
  gap: 0.55rem;
}
.award-tile {
  background: #141926;
  border: 2px solid #2b354b;
  border-radius: 10px;
  padding: 0.6rem 0.7rem;
  transition: transform 0.15s ease, border-color 0.15s ease;
}
.award-tile.unlocked {
  border-color: #facc15;
  background: linear-gradient(155deg, #272112 0%, #141926 70%);
  box-shadow: 0 4px 14px rgba(250, 204, 21, 0.18);
}
.award-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 0.25rem;
}
.award-icon {
  font-size: 1.15rem;
}
.rarity-pill {
  font-size: 0.62rem;
  text-transform: uppercase;
  letter-spacing: 0.06em;
  padding: 0.12rem 0.42rem;
  border-radius: 999px;
  font-weight: 800;
}
.rarity-pill.bronze { background: rgba(217, 119, 6, 0.28); color: #fdba74; border: 1px solid rgba(251, 146, 60, 0.45); }
.rarity-pill.silver { background: rgba(148, 163, 184, 0.25); color: #e2e8f0; border: 1px solid rgba(203, 213, 225, 0.45); }
.rarity-pill.gold { background: rgba(250, 204, 21, 0.24); color: #fde047; border: 1px solid rgba(250, 204, 21, 0.55); }
.rarity-pill.mythic { background: rgba(192, 132, 252, 0.26); color: #e9d5ff; border: 1px solid rgba(192, 132, 252, 0.55); }
.award-tile h4 {
  margin: 0 0 0.22rem;
  font-size: 0.82rem;
  color: #f8fafc;
}
.award-desc {
  margin: 0 0 0.4rem;
  font-size: 0.72rem;
  color: #cbd5e1;
  line-height: 1.35;
}
.award-foot {
  font-size: 0.68rem;
  font-family: ui-monospace, monospace;
}
.award-done { color: #fde047; font-weight: 700; }
.award-prog { color: #94a3b8; font-weight: 600; }
</style>
