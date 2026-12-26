<script setup>
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { postCartridgeAction } from '../adapters/api.js'
import { chiptune } from '../audio/chiptune.js'

const props = defineProps({
  session: { type: Object, required: true },
})

const emit = defineEmits(['update:session', 'restart', 'exit'])

const command = ref('')
const busy = ref(false)
const phosphor = ref('green')
const history = ref([])
const histIdx = ref(-1)
const outputRef = ref(null)
const awardToast = ref(null)

const mudState = computed(() => props.session?.state || {})
const asciiLines = computed(() => props.session?.avatar_ascii || [])
const attributed = computed(() => props.session?.attributed_cakes || [])
const logLines = computed(() => props.session?.log || [])

const quickCommands = [
  'look',
  'scan',
  'scavenge',
  'attack',
  'claim',
  'barricade',
  'build bakery-lab',
  'defend',
  'craft antidote',
  'rescue',
  'supply',
  'awards',
  'lore',
  'who',
  'help',
]

const miniMap = computed(() => {
  const cur = mudState.value?.room_id || 'bakery'
  const safes = mudState.value?.safehouses || {}
  const rooms = mudState.value?.rooms || {}
  const cell = (id, label) => {
    if (cur === id) return '[YOU]'
    if (safes[id]) return '[SAF]'
    if ((rooms[id]?.zombies || []).length > 0) return '[!' + label.slice(0, 2) + ']'
    return '[' + label + ']'
  }
  const hasMill = Boolean(rooms.mill)
  const hasFire = Boolean(rooms.firehouse)
  const hasArc = Boolean(rooms.arcade)
  const lines = []
  if (hasArc) {
    lines.push('          ' + cell('arcade', 'ARC'))
    lines.push('            |')
  }
  lines.push(cell('gate', 'GAT') + '---' + cell('tower', 'TWR') + '---' + cell('clocktower', 'CLK'))
  lines.push('  |       |       |')
  lines.push('  |     ' + cell('clinic', 'CLN') + '---+')
  lines.push('  |       |       |')
  const midLeft = hasFire ? cell('firehouse', 'FIR') + '-' : ''
  const midRight = hasMill ? '-' + cell('mill', 'MIL') : ''
  lines.push(midLeft + cell('diner', 'DNR') + '---' + cell('bakery', 'BKR') + '---' + cell('hardware', 'HDW') + midRight)
  lines.push('          |')
  lines.push('        ' + cell('subway', 'SUB') + ' (down)')
  lines.push('LEGEND: [YOU] [SAF]=Safehouse [!xx]=Horde')
  return lines.join('\n')
})

function lineClass(line) {
  if (line.startsWith('=== ') || line.startsWith('======')) return 'ansi-title'
  if (line.startsWith('> ')) return 'ansi-cmd'
  if (line.includes('[!]') || line.includes('Bites you') || line.includes('WARNING') || line.includes('☣️')) return 'ansi-danger'
  if (line.includes('VICTORY') || line.includes('SAFEHOUSE') || line.includes('BUILT') || line.includes('[Cake Attribution')) return 'ansi-gold'
  if (line.startsWith('Exits:') || line.startsWith('On the floor:') || line.includes('[SURVIVOR]')) return 'ansi-cyan'
  if (line.includes('[FILE ')) return 'ansi-lore'
  if (line.trim().startsWith('~ "') || line.includes('say,')) return 'ansi-chat'
  return 'ansi-base'
}

async function scrollBottom() {
  await nextTick()
  if (outputRef.value) {
    outputRef.value.scrollTop = outputRef.value.scrollHeight
  }
}

async function runCommand(raw) {
  const cmd = String(raw ?? command.value).trim()
  if (!cmd || busy.value || props.session.status !== 'active') return
  busy.value = true
  history.value.unshift(cmd)
  if (history.value.length > 40) history.value.pop()
  histIdx.value = -1
  command.value = ''
  try {
    const res = await postCartridgeAction('hidden-mud', props.session.id, { command: cmd })
    if (res.ok) {
      const { session, sfx, newly_unlocked_awards: newAwards } = res.data
      emit('update:session', session)
      if (Array.isArray(sfx)) {
        sfx.forEach((name) => chiptune.playSFX(name))
      }
      if (Array.isArray(newAwards) && newAwards.length > 0) {
        awardToast.value = newAwards[0]
        globalThis.setTimeout(() => { awardToast.value = null }, 4500)
      }
      await scrollBottom()
    }
  } finally {
    busy.value = false
  }
}

function onInputKeyDown(e) {
  if (e.key === 'ArrowUp') {
    e.preventDefault()
    if (history.value.length > 0 && histIdx.value + 1 < history.value.length) {
      histIdx.value++
      command.value = history.value[histIdx.value]
    }
  } else if (e.key === 'ArrowDown') {
    e.preventDefault()
    if (histIdx.value > 0) {
      histIdx.value--
      command.value = history.value[histIdx.value]
    } else {
      histIdx.value = -1
      command.value = ''
    }
  }
}

watch(() => props.session?.log?.length, () => {
  scrollBottom()
})

onMounted(() => {
  chiptune.startTrack('mud')
  scrollBottom()
})
</script>

<template>
  <section
    :class="['mud-terminal', 'phosphor-' + phosphor]"
    data-testid="bakery-mud-terminal"
  >
    <div class="mud-topbar">
      <div>
        <p class="eyebrow">
          SECRET CARTRIDGE · THE BAKERY BELOW: CRUMB ZERO (SWEETS ZOMBIE MUD)
        </p>
        <h3>
          {{ mudState.rooms?.[mudState.room_id]?.name || 'Patient Zero Bakery' }}
          <span
            v-if="mudState.victory_ending"
            class="victory-badge"
          >🏆 {{ mudState.victory_ending }}</span>
        </h3>
      </div>
      <div class="mud-controls">
        <button
          class="arcade-btn btn-secondary btn-sm"
          type="button"
          @click="phosphor = phosphor === 'green' ? 'amber' : 'green'"
        >
          Phosphor: {{ phosphor === 'green' ? 'P31 Green' : 'P3 Amber' }}
        </button>
        <button
          class="arcade-btn btn-secondary btn-sm"
          type="button"
          @click="emit('restart')"
        >
          Reconnect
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
      v-if="awardToast"
      class="mud-award-toast"
      data-testid="mud-award-toast"
    >
      🏆 ACHIEVEMENT UNLOCKED: {{ awardToast.icon }} {{ awardToast.title }} — {{ awardToast.description }}
    </div>

    <div class="mud-grid">
      <div class="crt-bezel">
        <div
          aria-hidden="true"
          class="crt-scanlines"
        />
        <div class="crt-status">
          <span>HP {{ mudState.hp ?? 0 }}/{{ mudState.max_hp ?? 42 }}</span>
          <span :class="{ 'inf-warn': (mudState.infection ?? 0) >= 50 }">INF {{ mudState.infection ?? 0 }}%</span>
          <span>NOISE {{ mudState.noise ?? 0 }}%</span>
          <span>MATS {{ mudState.materials ?? 0 }}</span>
          <span>HERBS {{ mudState.herbs ?? 0 }}</span>
          <span>PATH {{ mudState.path || 'Survivor' }}</span>
          <span>SCORE {{ session.score }}</span>
        </div>

        <div
          ref="outputRef"
          class="crt-output"
          data-testid="mud-output"
        >
          <div
            v-for="(line, idx) in logLines"
            :key="idx"
            :class="['crt-line', lineClass(line)]"
          >
            {{ line || '\u00a0' }}
          </div>
        </div>

        <form
          class="crt-prompt"
          @submit.prevent="runCommand()"
        >
          <span class="prompt-glyph">&gt;</span>
          <input
            v-model="command"
            :disabled="busy || session.status !== 'active'"
            aria-label="MUD command input"
            autocomplete="off"
            class="crt-input"
            data-testid="mud-input"
            placeholder="scan, scavenge, attack, claim, barricade, build bakery-lab, craft antidote, rescue..."
            type="text"
            @keydown="onInputKeyDown"
          >
          <button
            :disabled="busy || session.status !== 'active'"
            class="crt-send"
            type="submit"
          >
            SEND
          </button>
        </form>

        <div class="quick-cmds">
          <button
            v-for="q in quickCommands"
            :key="q"
            class="cmd-chip"
            type="button"
            @click="runCommand(q)"
          >
            {{ q }}
          </button>
        </div>
      </div>

      <aside class="mud-sidebar">
        <div class="crt-card">
          <p class="crt-label">
            LIVE CRUMB ZERO TOWN MAP
          </p>
          <pre class="mini-map">{{ miniMap }}</pre>
          <p class="crt-exp">
            Expansions: Districts T{{ mudState.expansions?.outer_districts || 0 }} · Blueprints T{{ mudState.expansions?.fortress_blueprints || 0 }} · Network T{{ mudState.expansions?.survivor_network || 0 }}
          </p>
        </div>

        <div class="crt-card">
          <p class="crt-label">
            YOUR 1989 ASCII AVATAR
          </p>
          <pre class="ascii-art">{{ asciiLines.join('\n') }}</pre>
        </div>

        <div class="crt-card">
          <p class="crt-label">
            OUTBREAK CAKE ATTRIBUTION
          </p>
          <ul class="attr-list">
            <li
              v-for="ac in attributed"
              :key="ac.role + ac.seq"
            >
              <strong>{{ ac.role }}:</strong> {{ ac.cake_name }}
            </li>
          </ul>
        </div>
      </aside>
    </div>
  </section>
</template>

<style scoped>
.mud-terminal {
  --crt-fg: #4ade80;
  --crt-dim: #22c55e;
  --crt-bg: #041109;
  --crt-border: rgba(74, 222, 128, 0.35);
  color: var(--crt-fg);
}
.mud-terminal.phosphor-amber {
  --crt-fg: #fbbf24;
  --crt-dim: #d97706;
  --crt-bg: #120c03;
  --crt-border: rgba(251, 191, 36, 0.35);
}
.mud-topbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 0.75rem;
  margin-bottom: 0.75rem;
}
.mud-topbar h3 {
  margin: 0.15rem 0 0;
  color: #111827;
  display: flex;
  align-items: center;
  gap: 0.5rem;
}
.victory-badge {
  font-size: 0.72rem;
  background: rgba(255, 210, 77, 0.2);
  color: #fde047;
  border: 1px solid rgba(255, 210, 77, 0.5);
  border-radius: 999px;
  padding: 0.15rem 0.55rem;
}
.mud-award-toast {
  margin-bottom: 0.65rem;
  padding: 0.55rem 0.85rem;
  border-radius: 10px;
  background: linear-gradient(90deg, #2e1065, #1e1b4b);
  border: 2px solid #facc15;
  color: #fef08a;
  font-family: ui-monospace, monospace;
  font-size: 0.8rem;
  font-weight: 700;
}
.mud-controls {
  display: flex;
  gap: 0.45rem;
  flex-wrap: wrap;
}
.mud-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.85fr) minmax(250px, 1fr);
  gap: 0.85rem;
}
.crt-bezel {
  position: relative;
  background: var(--crt-bg);
  border: 2px solid var(--crt-border);
  border-radius: 12px;
  padding: 0.75rem;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  overflow: hidden;
  box-shadow: inset 0 0 28px rgba(0, 0, 0, 0.75);
}
.crt-scanlines {
  position: absolute;
  inset: 0;
  pointer-events: none;
  background: repeating-linear-gradient(
    to bottom,
    rgba(255, 255, 255, 0.03) 0px,
    rgba(255, 255, 255, 0.03) 1px,
    transparent 2px,
    transparent 4px
  );
}
.crt-status {
  display: flex;
  flex-wrap: wrap;
  gap: 0.6rem;
  font-size: 0.74rem;
  font-weight: 700;
  padding-bottom: 0.5rem;
  margin-bottom: 0.5rem;
  border-bottom: 1px dashed var(--crt-border);
}
.inf-warn {
  color: #fb7185;
}
.crt-output {
  height: 350px;
  overflow-y: auto;
  font-size: 0.82rem;
  line-height: 1.42;
  padding-right: 0.35rem;
  white-space: pre-wrap;
  word-break: break-word;
}
.crt-line.ansi-title { color: #fde047; font-weight: 700; }
.crt-line.ansi-cmd { color: #38bdf8; }
.crt-line.ansi-danger { color: #fb7185; font-weight: 600; }
.crt-line.ansi-gold { color: #fbbf24; font-weight: 600; }
.crt-line.ansi-cyan { color: #67e8f9; }
.crt-line.ansi-lore { color: #d8b4fe; }
.crt-line.ansi-chat { color: #86efac; font-style: italic; }
.crt-prompt {
  display: flex;
  align-items: center;
  gap: 0.45rem;
  margin-top: 0.55rem;
  padding-top: 0.55rem;
  border-top: 1px dashed var(--crt-border);
}
.prompt-glyph { font-weight: 800; }
.crt-input {
  flex: 1;
  background: transparent;
  border: none;
  color: var(--crt-fg);
  font-family: inherit;
  font-size: 0.86rem;
  outline: none;
}
.crt-send {
  background: transparent;
  border: 1px solid var(--crt-border);
  color: var(--crt-fg);
  font-family: inherit;
  font-size: 0.72rem;
  font-weight: 700;
  padding: 0.25rem 0.6rem;
  border-radius: 6px;
  cursor: pointer;
}
.quick-cmds {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem;
  margin-top: 0.55rem;
}
.cmd-chip {
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid var(--crt-border);
  color: var(--crt-fg);
  font-family: inherit;
  font-size: 0.7rem;
  padding: 0.18rem 0.48rem;
  border-radius: 6px;
  cursor: pointer;
}
.cmd-chip:hover { background: rgba(255, 255, 255, 0.11); }
.mud-sidebar {
  display: flex;
  flex-direction: column;
  gap: 0.65rem;
}
.crt-card {
  background: var(--crt-bg);
  border: 1px solid var(--crt-border);
  border-radius: 10px;
  padding: 0.65rem;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
}
.crt-label {
  margin: 0 0 0.35rem;
  font-size: 0.68rem;
  letter-spacing: 0.08em;
  color: #fde047;
  font-weight: 700;
}
.mini-map,
.ascii-art {
  margin: 0;
  font-size: 0.68rem;
  line-height: 1.3;
  overflow-x: auto;
}
.attr-list {
  list-style: none;
  padding: 0;
  margin: 0;
  font-size: 0.72rem;
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}
@media (max-width: 900px) {
  .mud-grid { grid-template-columns: 1fr; }
}
.crt-exp {
  margin: 0.4rem 0 0;
  font-size: 0.65rem;
  color: #67e8f9;
}
</style>
