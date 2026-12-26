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

const mudState = computed(() => props.session?.state || {})
const asciiLines = computed(() => props.session?.avatar_ascii || [])
const attributed = computed(() => props.session?.attributed_cakes || [])
const logLines = computed(() => props.session?.log || [])

const quickCommands = ['look', 'north', 'east', 'west', 'take', 'equip', 'attack', 'who', 'cakes', 'lore', 'avatar', 'help']

const miniMap = computed(() => {
  const cur = mudState.value?.room_id || 'foyer'
  const cell = (id, label) => (cur === id ? '[YOU]' : '[' + label + ']')
  return [
    '        ' + cell('furnace', 'FRN') + '---' + cell('throne', 'THR'),
    '          |       |',
    '        ' + cell('wing', 'WNG') + '---' + cell('cellar', 'CEL'),
    '          |       |',
    cell('shrine', 'SHR') + '---' + cell('foyer', 'FOY') + '---' + cell('pantry', 'PAN'),
    '  |',
    cell('vault', 'VLT') + ' (down)',
  ].join('\n')
})

function lineClass(line) {
  if (line.startsWith('=== ') || line.startsWith('======')) return 'ansi-title'
  if (line.startsWith('> ')) return 'ansi-cmd'
  if (line.includes('[!]') || line.includes('strikes') || line.includes('hits back')) return 'ansi-danger'
  if (line.includes('[Cake Attribution') || line.includes('[WING_THEME]') || line.includes('[RELIC]') || line.includes('[BOSS]')) return 'ansi-gold'
  if (line.startsWith('Exits:') || line.startsWith('On the floor:') || line.startsWith('Also here:')) return 'ansi-cyan'
  if (line.includes('[Ch. ')) return 'ansi-lore'
  if (line.trim().startsWith('~ "') || line.includes('says:')) return 'ansi-chat'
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
      const { session, sfx } = res.data
      emit('update:session', session)
      if (Array.isArray(sfx)) {
        sfx.forEach((name) => chiptune.playSFX(name))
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
          SECRET CARTRIDGE · THE BAKERY BELOW (1989 DikuMUD)
        </p>
        <h3>
          {{ mudState.rooms?.[mudState.room_id]?.name || 'Sub-Basement Terminal' }}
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

    <div class="mud-grid">
      <div class="crt-bezel">
        <div
          aria-hidden="true"
          class="crt-scanlines"
        />
        <div class="crt-status">
          <span>HP {{ mudState.hp ?? 0 }}/{{ mudState.max_hp ?? 40 }}</span>
          <span>ATK {{ mudState.atk ?? 0 }}</span>
          <span>DEF {{ mudState.def ?? 0 }}</span>
          <span>SCORE {{ session.score }}</span>
          <span>TURN {{ session.turn }}</span>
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
            placeholder="look, north, attack, take, equip, lore, graffiti <note>, who..."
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
            LIVE DUNGEON MAP
          </p>
          <pre
            class="mini-map"
            data-testid="mud-mini-map"
          >{{ miniMap }}</pre>
        </div>

        <div class="crt-card">
          <p class="crt-label">
            ASCII AVATAR PORTRAIT
          </p>
          <pre
            class="ascii-portrait"
            data-testid="mud-ascii-avatar"
          >{{ asciiLines.join('\n') }}</pre>
        </div>

        <div class="crt-card">
          <p class="crt-label">
            WORLD CAKE ATTRIBUTION
          </p>
          <ul class="mud-attr-list">
            <li
              v-for="ac in attributed"
              :key="ac.role + ac.slice_id"
            >
              <strong>[{{ ac.role }}]</strong> {{ ac.title }}
              <small>Slice #{{ ac.seq }} ({{ ac.cake_name }})</small>
            </li>
          </ul>
        </div>
      </aside>
    </div>
  </section>
</template>

<style scoped>
.mud-terminal {
  --crt-bg: #07130a;
  --crt-fg: #5cff7e;
  --crt-dim: #2b8a42;
  --crt-border: #1d5c2d;
  display: grid;
  gap: 1rem;
}
.mud-terminal.phosphor-amber {
  --crt-bg: #160e04;
  --crt-fg: #ffbf3c;
  --crt-dim: #a87314;
  --crt-border: #6e4a0c;
}
.mud-topbar {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: center;
  gap: 0.75rem;
}
.mud-controls {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
}
.mud-grid {
  display: grid;
  grid-template-columns: minmax(0, 1.4fr) minmax(18rem, 0.85fr);
  gap: 1rem;
  align-items: start;
}
@media (max-width: 920px) {
  .mud-grid {
    grid-template-columns: 1fr;
  }
}
.crt-bezel {
  position: relative;
  overflow: hidden;
  background: var(--crt-bg);
  color: var(--crt-fg);
  border: 3px solid var(--crt-border);
  border-radius: 14px;
  padding: 0.9rem;
  box-shadow: 0 0 26px rgba(0, 0, 0, 0.5), inset 0 0 32px rgba(0, 0, 0, 0.7);
  display: grid;
  gap: 0.65rem;
  font-family: ui-monospace, "SFMono-Regular", Menlo, Monaco, Consolas, monospace;
}
.crt-scanlines {
  position: absolute;
  inset: 0;
  pointer-events: none;
  background: repeating-linear-gradient(
    to bottom,
    rgba(255, 255, 255, 0.03) 0px,
    rgba(255, 255, 255, 0.03) 1px,
    transparent 1px,
    transparent 3px
  );
}
.crt-status {
  display: flex;
  flex-wrap: wrap;
  gap: 0.9rem;
  font-size: 0.82rem;
  font-weight: 700;
  border-bottom: 1px dashed var(--crt-dim);
  padding-bottom: 0.45rem;
}
.crt-output {
  height: 24rem;
  overflow-y: auto;
  font-size: 0.8rem;
  line-height: 1.4;
  white-space: pre-wrap;
  word-break: break-word;
  text-shadow: 0 0 6px rgba(92, 255, 126, 0.2);
}
.crt-line.ansi-title { color: #fef08a; font-weight: 800; }
.crt-line.ansi-cmd { color: #ffffff; font-weight: 700; }
.crt-line.ansi-danger { color: #fb7185; font-weight: 700; }
.crt-line.ansi-gold { color: #ffd24d; }
.crt-line.ansi-cyan { color: #57d2ff; }
.crt-line.ansi-lore { color: #d8b4fe; }
.crt-line.ansi-chat { color: #86efac; font-style: italic; }
.crt-prompt {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  border-top: 1px dashed var(--crt-dim);
  padding-top: 0.55rem;
}
.prompt-glyph {
  font-weight: 800;
}
.crt-input {
  flex: 1;
  background: transparent;
  border: none;
  color: var(--crt-fg);
  font-family: inherit;
  font-size: 0.88rem;
  outline: none;
}
.crt-send {
  background: var(--crt-fg);
  color: var(--crt-bg);
  border: none;
  border-radius: 6px;
  padding: 0.35rem 0.7rem;
  font-family: inherit;
  font-weight: 800;
  cursor: pointer;
}
.quick-cmds {
  display: flex;
  flex-wrap: wrap;
  gap: 0.35rem;
}
.cmd-chip {
  background: transparent;
  color: var(--crt-fg);
  border: 1px solid var(--crt-dim);
  border-radius: 6px;
  padding: 0.2rem 0.5rem;
  font-family: inherit;
  font-size: 0.75rem;
  cursor: pointer;
}
.cmd-chip:hover {
  background: var(--crt-fg);
  color: var(--crt-bg);
}
.mud-sidebar {
  display: grid;
  gap: 0.75rem;
}
.crt-card {
  background: var(--crt-bg);
  color: var(--crt-fg);
  border: 2.5px solid var(--crt-border);
  border-radius: 12px;
  padding: 0.75rem;
  font-family: ui-monospace, "SFMono-Regular", Menlo, Monaco, Consolas, monospace;
}
.crt-label {
  font-size: 0.72rem;
  letter-spacing: 0.08em;
  color: var(--crt-dim);
  margin-bottom: 0.4rem;
  font-weight: 800;
}
.mini-map {
  margin: 0;
  font-size: 0.72rem;
  line-height: 1.25;
  color: #57d2ff;
  overflow-x: auto;
}
.ascii-portrait {
  margin: 0;
  font-size: 0.62rem;
  line-height: 1.12;
  overflow-x: auto;
}
.mud-attr-list {
  list-style: none;
  margin: 0;
  padding: 0;
  display: grid;
  gap: 0.45rem;
  font-size: 0.78rem;
}
.mud-attr-list small {
  display: block;
  color: var(--crt-dim);
}
</style>
