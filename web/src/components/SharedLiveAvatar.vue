<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import AgentAvatar from './AgentAvatar.vue'
import RoomFurniture from './RoomFurniture.vue'
import StageLighting from './StageLighting.vue'
import StageViewport from './StageViewport.vue'
import { isStaticMode } from '../adapters/mode.js'
import { apiGetBot } from '../adapters/cakeApi.js'
import { getOwnerKey } from '../adapters/registry.js'
import { staticGetAvatarOptions, staticGetRoomView } from '../adapters/staticStore.js'
import { getAvatarOptions, getAvatarState } from '../adapters/api.js'
import { canonicalAvatarId } from '../domain/avatarAliases.js'
import { equippedIdsFromState, overlaysFromManifest, overlaysFromState } from '../assets/gear/catalog.js'
import { stageAvatarStyle, previewFurniture } from '../domain/rooms.js'
import { stageFocus } from '../domain/stageView.js'
import { useTimeOfDay } from '../domain/useTimeOfDay.js'
import { countValue, rankProgress } from '../domain/ranks.js'
import { presentCombos, readActiveCombo, readAuraOn } from '../domain/combos.js'

const props = defineProps({
  botId: { type: String, default: '' },
  compact: { type: Boolean, default: false },
  fullscreen: { type: Boolean, default: false },
  paused: { type: Boolean, default: false },
  refreshKey: { type: [Number, String], default: 0 },
  // Homepage passes its asset base because it is served outside /app/.
  appBase: { type: String, default: '' },
  showcase: { type: Boolean, default: false },
  rabbitSrc: { type: String, default: '' },
})
const emit = defineEmits(['fullscreen', 'update'])

const data = ref(null)
const status = ref('loading')
let alive = true
let sequence = 0
let timer = null
let events = null
const { band } = useTimeOfDay()

function asset(url) {
  if (!props.appBase || typeof url !== 'string') return url
  const match = url.startsWith("./static-assets/") ? [url, url.slice("./static-assets/".length)] : url.startsWith("static-assets/") ? [url, url.slice(14)] : null
  return match ? props.appBase + 'static-assets/' + match[1] : url
}

function rebase(value) {
  if (!props.appBase || !value || typeof value !== 'object') return value
  if (Array.isArray(value)) return value.map(rebase)
  const out = {}
  for (const [key, child] of Object.entries(value)) {
    out[key] = (key === 'url' || key === 'stage_url') && typeof child === 'string' ? asset(child) : rebase(child)
  }
  return out
}

// Homepage-only showcase, before the visitor has chosen a bot.
// Spread repeated wall and floor objects out so every kitchen option is visible.
const SHOWCASE_LAYOUT = {
  // id: [left, bottom, height]
  'window': [2, 25, 22],
  'painting-city': [24, 18, 13],
  'window-double-left': [40, 24, 20],
  'window-double-right': [59, 24, 20],
  'doorway': [80, 48, 44],
  'wooden-door': [11, 49, 32],
  'stairs-left': [0, 63, 38],
  'kitchen-cabinet': [20, 59, 34],
  'fridge': [32, 62, 39],
  'refrigerator': [41, 63, 39],
  'sink-cabinet': [51, 60, 31],
  'stove-oven': [63, 61, 29],
  'counter-drawers': [73, 74, 28],
  'plant-yellow-pot': [8, 78, 22],
  'rug-kitchen': [40, 96, 17],
  'dining-table-kitchen': [23, 84, 20],
  'chair-top-kitchen': [27, 69, 13],
  'chair-left': [17, 86, 21],
  'chair-right': [35, 86, 21],
  'chair-front': [26, 98, 17],
  'potted-tree': [90, 88, 28],
  'plant-grey-pot': [82, 96, 18],
  'fridge-white': [1, 99, 30],
}

async function readShowcase() {
  const base = props.appBase || '/app/'
  const res = await globalThis.fetch(base + 'static-assets/stages/manifest.json')
  if (!res.ok) throw new Error('Kitchen unavailable')
  const catalog = await res.json()
  const kitchen = (catalog.stages || []).find((st) => st.id === 'kitchen')
  const all = (catalog.furniture || []).filter((f) => Array.isArray(f.rooms) && f.rooms.includes('kitchen'))
  const pieces = previewFurniture(
    all.map((f) => ({ ...f, category: 'furniture', equipped: true })),
    null, catalog.furniture || [], 'kitchen',
  ).filter((f) => all.some((a) => a.id === f.id))
  return {
    botId: '', name: 'BAKERY RABBIT', character: 'bakery-rabbit', meta: {},
    balance: 0, total: 0, title: 'Crumb Rookie',
    room: 'kitchen', stageUrl: asset(kitchen.url),
    layout: (catalog.layouts || {}).kitchen || null,
    furniture: rebase(pieces.map((f) => {
      const pos = SHOWCASE_LAYOUT[f.id]
      if (!pos) return f
      const [left, bottom, height] = pos
      const width = height * (f.width / f.height) / (512 / 290)
      return {
        ...f,
        slots: {
          ...f.slots,
          kitchen: {
            left, top: bottom - height, width, height, anchor: 'center',
            z: f.id === 'rug-kitchen' ? -1 : Math.round(bottom / 10),
          },
        },
      }
    })),
    stages: catalog.stages || [], equippedIds: [], gear: [], combos: [], owned: [], treats: [],
  }
}

async function readBot(id) {
  if (isStaticMode) {
    const res = await apiGetBot(id, { ownerKey: getOwnerKey(id) })
    if (res.status === 404) return null
    if (!res.ok || !res.data) throw new Error('Bot data unavailable')
    const bot = res.data.bot && typeof res.data.bot === 'object' ? res.data.bot : res.data
    let config = bot.avatar_config || {}
    if (typeof config === 'string') {
      try { config = JSON.parse(config) } catch { config = {} }
    }
    const character = canonicalAvatarId(typeof config.character === 'string' ? config.character : '')
    const [room, options] = await Promise.all([staticGetRoomView(id), staticGetAvatarOptions(id)])
    const meta = (options.characters || []).find((c) => c.id === character) || {}
    const equipped = rebase(room.equipped_items || {})
    let overlays = overlaysFromState(equipped)
    if (props.appBase) overlays = rebase(overlays)
    return {
      botId: id,
      name: String(bot.bot_name || bot.display_name || '').trim() || id,
      character,
      meta,
      balance: countValue(bot.balance),
      total: countValue(bot.total_earned),
      title: rankProgress({ total_earned: bot.total_earned }).title,
      room: room.stage || 'none',
      stageUrl: asset(room.stage_url || ''),
      layout: room.stage_layout || null,
      furniture: rebase(room.furniture || []),
      stages: options.all_stages || [],
      equippedIds: equippedIdsFromState(equipped),
      gear: overlays,
      combos: [],
      owned: room.owned_ids || [],
      treats: [],
    }
  }

  const [state, options] = await Promise.all([getAvatarState(id), getAvatarOptions(id)])
  const c = state.character || {}
  const meta = typeof c === 'object' ? c : {}
  const character = canonicalAvatarId(typeof c === 'string' ? c : c.id || '')
  const ledger = state.ledger || {}
  const balance = countValue(ledger.balance_slices)
  const total = countValue(ledger.lifetime_slices ?? (balance + countValue(ledger.spent)))
  return {
    botId: id,
    name: String(state.bot_name || '').trim() || (id !== 'default' ? id : 'Primary Baker'),
    character,
    meta: {
      ...meta,
      animations: state.animations || meta.animations || null,
      bounds: state.bounds || meta.bounds || null,
      bounds_source: state.bounds_source || meta.bounds_source || '',
      anchor_offsets: state.anchor_offsets || meta.anchor_offsets || null,
    },
    balance,
    total,
    title: ledger.baker_rank_title || rankProgress({ total_earned: total }).title,
    room: state.stage || 'none',
    stageUrl: state.stage_url || '',
    layout: state.stage_layout || null,
    furniture: Array.isArray(state.furniture) ? state.furniture : [],
    stages: options.all_stages || options.stages || [],
    equippedIds: equippedIdsFromState(state.equipped_items),
    gear: overlaysFromState(state.equipped_items).length
      ? overlaysFromState(state.equipped_items)
      : overlaysFromManifest(equippedIdsFromState(state.equipped_items), []),
    combos: state.combos || [],
    owned: state.owned_ids || [],
    treats: (state.active_treats || []).filter((t) => !t.expires_unix_ms || t.expires_unix_ms > Date.now()).map((t) => t.id),
  }
}

async function load() {
  const id = props.botId
  const seq = ++sequence
  if (props.showcase) {
    try {
      const next = await readShowcase()
      if (!alive || seq !== sequence) return
      data.value = next
      status.value = 'ready'
    } catch {
      if (alive && seq === sequence) status.value = 'error'
    }
    return
  }
  if (!id || (isStaticMode && id === 'default')) {
    data.value = null
    status.value = 'empty'
    emit('update', { status: 'empty', data: null })
    return
  }
  try {
    const next = await readBot(id)
    if (!alive || seq !== sequence || id !== props.botId) return
    if (!next) {
      data.value = null
      status.value = 'missing'
    } else {
      // Preserve walking state when a poll returns the same data.
      if (JSON.stringify(data.value) !== JSON.stringify(next)) data.value = next
      status.value = 'ready'
    }
  } catch {
    if (!alive || seq !== sequence || id !== props.botId) return
    if (!data.value) status.value = 'error'
  }
  emit('update', {
    status: status.value,
    data: data.value ? {
      botId: data.value.botId,
      name: data.value.name,
      character: data.value.character,
      balance: data.value.balance,
      total: data.value.total,
      title: data.value.title,
    } : null,
  })
}

watch(() => props.botId, () => {
  data.value = null
  status.value = 'loading'
  load()
})
watch(() => props.refreshKey, () => load())

onMounted(() => {
  load()
  timer = globalThis.setInterval(() => {
    if (!props.showcase && !props.paused && !globalThis.document.hidden) load()
  }, 5000)
  if (!props.showcase && !isStaticMode && typeof globalThis.EventSource === 'function') {
    events = new globalThis.EventSource('/v1/avatar/events')
    events.addEventListener('update', () => {
      if (!props.paused) load()
    })
  }
})
onUnmounted(() => {
  alive = false
  sequence += 1
  globalThis.clearInterval(timer)
  if (events) events.close()
})

const style = computed(() => data.value ? stageAvatarStyle(data.value.layout, data.value.room, data.value.stages) : undefined)
const focus = computed(() => stageFocus(data.value && data.value.layout))
const look = computed(() => {
  const d = data.value
  if (!d) return {}
  return presentCombos(d.combos, d.owned, d.equippedIds, d.room, readActiveCombo(d.botId), readAuraOn(d.botId), {})
})
const roomClass = computed(() => {
  const room = data.value && data.value.room
  return {
    staged: Boolean(data.value && data.value.stageUrl),
    bedroom: room === 'bedroom',
    bathroom: room === 'bathroom',
    kitchen: room === 'kitchen',
    'living-room': room === 'living_room',
  }
})
</script>

<template>
  <section
    class="shared-live-avatar"
    :class="{ 'shared-live-avatar--compact': compact, 'shared-live-avatar--fullscreen': fullscreen, 'shared-live-avatar--showcase': showcase }"
    :data-bot-id="botId"
    :data-character="data ? data.character : ''"
    :data-status="status"
    data-testid="shared-live-avatar"
    aria-label="Live avatar"
  >
    <div
      v-if="!compact && !fullscreen"
      class="hero-preview-head shared-live-head"
    >
      <p
        v-if="data"
        class="shared-live-stats"
        data-testid="shared-live-stats"
      >
        <strong>{{ data.name }}</strong>
        · {{ data.title }}
        · {{ data.balance }} {{ data.balance === 1 ? 'slice' : 'slices' }}
      </p>
      <p
        v-else
        class="shared-live-stats"
      >
        {{ status === 'loading' ? 'Loading bot…' : status === 'error' ? 'Bot data unavailable' : status === 'missing' ? 'Bot not found' : 'No bot yet. Set up Cake Links' }}
      </p>
      <button
        v-if="data && data.character"
        class="hero-preview-expand"
        data-testid="hero-avatar-fullscreen"
        type="button"
        aria-haspopup="dialog"
        @click="emit('fullscreen')"
      >
        Full screen
      </button>
    </div>
    <template v-if="data">
      <div
        v-if="data.character"
        class="bench-avatar-scene shared-live-scene"
        :class="roomClass"
        :data-tod="data.stageUrl ? band : undefined"
        :style="style"
      >
        <StageViewport
          :active="Boolean(data.stageUrl)"
          :focus-x="focus.x"
          :focus-y="focus.y"
          :reset-key="data.botId + '-' + data.room + (fullscreen ? '-full' : '')"
        >
          <img
            v-if="data.stageUrl"
            alt=""
            class="bench-avatar-plate"
            data-testid="live-avatar-plate"
            :src="data.stageUrl"
          >
          <RoomFurniture
            :pieces="data.furniture"
            :room="data.room"
          />
          <StageLighting
            v-if="data.stageUrl"
            :layout="data.layout"
            :pieces="data.furniture"
          />
          <img
            v-if="showcase"
            class="shared-live-rabbit arcade-hero-rabbit"
            :src="rabbitSrc"
            alt="Pixel rabbit mascot wearing a gold crown with red jewels and black pixel sunglasses"
          >
          <AgentAvatar
            v-else
            :key="data.botId + '-' + data.character"
            :anchor-offsets="data.meta.anchor_offsets || null"
            :animations="data.meta.animations || null"
            :bounds="data.meta.bounds || null"
            :bounds-source="data.meta.bounds_source || ''"
            :character="data.character"
            :equipped-ids="data.equippedIds"
            :gear-items="data.gear"
            :treat-ids="data.treats"
            :set-aura="look.activeAura"
            :set-fx="look.activeFx"
            :set-shape="look.activeShape"
            :room-vibe="Boolean(look.roomVibe)"
            :bot-id="data.botId"
            :walk-enabled="Boolean(data.stageUrl) && !paused"
            :walk-furniture="data.furniture"
            :walk-layout="data.layout"
            :walk-room="data.room"
          />
        </StageViewport>
      </div>
      <p
        v-else
        class="shared-live-message"
      >
        No avatar chosen yet
      </p>
    </template>
  </section>
</template>
