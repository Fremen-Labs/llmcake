<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import AgentAvatar from './AgentAvatar.vue'
import { getAvatarOptions, getAvatarState, patchAvatar } from '../adapters/api.js'

const state = ref(null)
const characters = ref([])
const connection = ref('reconnecting')
const celebrateToken = ref(0)
const waveToken = ref(0)
const clipRequest = ref('')
const clipToken = ref(0)
const cacheKey = ref(0)
const toast = ref('')
const rankFlash = ref(false)
const drawerOpen = ref(false)
const minimal = ref(false)
const pickBusy = ref(false)

let alive = true
let source = null
let pollTimer = null
let toastTimer = null
let rankTimer = null
let randomTimer = null
let holdRandomUntil = 0
let hoveringAvatar = false
let lastHash = ''
let lastSeq = 0
let lastCharacter = ''
let lastRank = 0
let seenState = false

const chips = computed(() => {
  const items = state.value && state.value.equipped_items ? state.value.equipped_items : {}
  return Object.keys(items)
    .map((slot) => ({ slot, ...items[slot] }))
    .filter((row) => row.id)
})

const treats = computed(() => {
  const rows = state.value && Array.isArray(state.value.active_treats) ? state.value.active_treats : []
  const now = Date.now()
  return rows.filter((row) => !row.expires_unix_ms || row.expires_unix_ms > now)
})

const aura = computed(() => treats.value.length > 0)

function showToast(text) {
  toast.value = text
  if (toastTimer !== null) globalThis.clearTimeout(toastTimer)
  toastTimer = globalThis.setTimeout(() => {
    toast.value = ''
    toastTimer = null
  }, 2200)
}

function flashRank() {
  rankFlash.value = true
  if (rankTimer !== null) globalThis.clearTimeout(rankTimer)
  rankTimer = globalThis.setTimeout(() => {
    rankFlash.value = false
    rankTimer = null
  }, 1200)
}

function applyState(next) {
  if (!next || typeof next !== 'object') return
  if (next.state_hash && next.state_hash === lastHash) return
  const seq = next.ledger && typeof next.ledger.last_seq === 'number' ? next.ledger.last_seq : 0
  const character = next.character && typeof next.character.id === 'string' ? next.character.id : ''
  const rank = next.ledger && typeof next.ledger.baker_rank === 'number' ? next.ledger.baker_rank : 0
  if (seenState && seq < lastSeq) return
  const earned = seenState && seq > lastSeq
  const switched = seenState && lastCharacter && character && character !== lastCharacter
  if (earned) {
    celebrateToken.value += 1
    showToast('Slice earned')
    holdRandomUntil = Date.now() + 2400
  } else if (switched) {
    waveToken.value += 1
    holdRandomUntil = Date.now() + 1800
  }
  if (seenState && rank > lastRank) flashRank()
  lastHash = next.state_hash || ''
  lastSeq = seq
  lastCharacter = character
  lastRank = rank
  seenState = true
  state.value = next
  cacheKey.value += 1
}

async function refresh() {
  try {
    const next = await getAvatarState()
    if (!alive) return
    applyState(next)
  } catch {
    if (alive) connection.value = 'reconnecting'
  }
}

function startPoll() {
  if (pollTimer !== null) return
  pollTimer = globalThis.setInterval(() => {
    refresh()
  }, 4000)
}

function stopPoll() {
  if (pollTimer === null) return
  globalThis.clearInterval(pollTimer)
  pollTimer = null
}

function connectEvents() {
  if (typeof globalThis.EventSource !== 'function') {
    startPoll()
    return
  }
  source = new globalThis.EventSource('/v1/avatar/events')
  source.addEventListener('update', () => {
    connection.value = 'live'
    refresh()
  })
  source.onopen = () => {
    connection.value = 'live'
    stopPoll()
  }
  source.onerror = () => {
    connection.value = 'reconnecting'
    startPoll()
  }
}

async function loadCharacters() {
  try {
    const options = await getAvatarOptions()
    if (!alive) return
    characters.value = Array.isArray(options.characters) ? options.characters : []
  } catch {
    // Picker stays empty until the next successful options fetch.
  }
}

async function onPick(event) {
  const id = event.target.value
  if (!id || pickBusy.value) return
  pickBusy.value = true
  try {
    const saved = await patchAvatar({ character: id })
    if (saved.ok) await refresh()
  } finally {
    pickBusy.value = false
  }
}

function onAvatarHover(over) {
  hoveringAvatar = Boolean(over)
}

function reducedMotion() {
  return typeof globalThis.matchMedia === 'function'
    && globalThis.matchMedia('(prefers-reduced-motion: reduce)').matches
}

function scheduleRandomClip() {
  if (randomTimer !== null) globalThis.clearTimeout(randomTimer)
  if (reducedMotion()) return
  const wait = 2800 + Math.floor(Math.random() * 1800)
  randomTimer = globalThis.setTimeout(() => {
    randomTimer = null
    if (!alive) return
    if (!hoveringAvatar && Date.now() >= holdRandomUntil && !toast.value) {
      const clips = ['idle', 'wave', 'celebrate', 'hop', 'bounce', 'sway', 'nod', 'dance', 'spin', 'wiggle', 'squash']
      clipRequest.value = clips[Math.floor(Math.random() * clips.length)]
      clipToken.value += 1
    }
    scheduleRandomClip()
  }, wait)
}

onMounted(async () => {
  const params = new globalThis.URLSearchParams(globalThis.location.search)
  minimal.value = params.get('minimal') === '1'
  await Promise.all([refresh(), loadCharacters()])
  connectEvents()
  scheduleRandomClip()
})

onUnmounted(() => {
  alive = false
  stopPoll()
  if (source) source.close()
  if (toastTimer !== null) globalThis.clearTimeout(toastTimer)
  if (rankTimer !== null) globalThis.clearTimeout(rankTimer)
  if (randomTimer !== null) globalThis.clearTimeout(randomTimer)
})
</script>

<template>
  <main
    class="live-avatar-stage"
    :class="{ minimal, aura }"
    data-testid="live-avatar-stage"
  >
    <div
      v-if="!minimal"
      class="intro-top live-avatar-nav"
    >
      <a
        class="top-nav"
        href="/app/"
      >← Claim bench</a>
      <a
        class="top-nav"
        href="/"
      >Bakery Home</a>
      <a
        class="top-nav"
        href="/app/avatars"
      >Avatar library</a>
    </div>
    <p
      class="live-avatar-status"
      data-testid="live-avatar-connection"
    >
      {{ connection }}
    </p>
    <p
      v-if="toast"
      class="live-avatar-toast"
      data-testid="live-avatar-toast"
      role="status"
    >
      {{ toast }}
    </p>
    <div
      v-if="state"
      class="status-pills live-avatar-pills"
    >
      <span
        class="pill pill-rank live-avatar-rank"
        :class="{ flash: rankFlash }"
        data-testid="live-avatar-rank"
      >
        Rank {{ state.ledger.baker_rank }} · {{ state.ledger.baker_rank_title }}
      </span>
      <span
        class="pill pill-wallet"
        data-testid="live-avatar-ledger"
      >
        {{ state.ledger.balance_slices }} {{ state.ledger.balance_slices === 1 ? 'slice' : 'slices' }}
        · {{ state.ledger.full_cakes }} {{ state.ledger.full_cakes === 1 ? 'Full Cake' : 'Full Cakes' }}
      </span>
    </div>
    <div
      v-if="state"
      class="live-avatar-frame"
    >
      <AgentAvatar
        :animations="state.animations"
        :cache-key="cacheKey"
        :celebrate-token="celebrateToken"
        :character="state.character.id"
        :clip-request="clipRequest"
        :clip-token="clipToken"
        current-sprite
        cycle-on-hover
        :wave-token="waveToken"
        @hover="onAvatarHover"
      />
      <p class="live-avatar-name">
        {{ state.character.display_name }}
      </p>
    </div>
    <ul
      v-if="!minimal && chips.length"
      class="live-avatar-chips"
      data-testid="live-avatar-chips"
    >
      <li
        v-for="chip in chips"
        :key="chip.slot"
      >
        {{ chip.name || chip.id }}
      </li>
    </ul>
    <details
      v-if="!minimal"
      class="live-avatar-drawer"
      :open="drawerOpen"
      @toggle="drawerOpen = $event.target.open"
    >
      <summary>Controls</summary>
      <label v-if="characters.length">
        Character
        <select
          data-testid="live-avatar-character"
          :disabled="pickBusy"
          :value="state ? state.character.id : ''"
          @change="onPick"
        >
          <option
            v-for="row in characters"
            :key="row.id"
            :value="row.id"
          >
            {{ row.display_name }}
          </option>
        </select>
      </label>
      <label class="live-avatar-minimal">
        <input
          v-model="minimal"
          data-testid="live-avatar-minimal"
          type="checkbox"
        >
        Minimal mode
      </label>
      <a
        class="top-nav"
        href="/app/"
      >Claim bench</a>
    </details>
  </main>
</template>
