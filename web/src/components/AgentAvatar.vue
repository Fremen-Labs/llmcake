<script setup>
import { computed, onUnmounted, ref, watch } from 'vue'

const props = defineProps({
  character: { type: String, default: '' },
  animations: { type: Object, default: null },
  celebrateToken: { type: Number, default: 0 },
  waveToken: { type: Number, default: 0 },
  clipRequest: { type: String, default: '' },
  clipToken: { type: Number, default: 0 },
  cacheKey: { type: [Number, String], default: 0 },
  currentSprite: { type: Boolean, default: false },
  cycleOnHover: { type: Boolean, default: false },
})

const emit = defineEmits(['hover'])

const MOVES = {
  hop: 800,
  bounce: 1000,
  sway: 1100,
  nod: 900,
  dance: 1200,
  spin: 900,
  wiggle: 800,
  squash: 700,
}
const hoverOrder = ['wave', 'hop', 'celebrate', 'sway', 'dance', 'nod', 'bounce', 'spin', 'wiggle', 'squash', 'idle']

const clip = ref('idle')
const playKey = ref(0)
const hovering = ref(false)
let hoverTimer = null
let moveTimer = null

const spriteClip = computed(() => (MOVES[clip.value] ? 'idle' : clip.value))

const spec = computed(() => {
  const anims = props.animations
  if (!anims || typeof anims !== 'object') return null
  const row = anims[spriteClip.value]
  if (!row || !row.frames || !row.duration_ms) return null
  return row
})

const clipDuration = computed(() => MOVES[clip.value] || (spec.value && spec.value.duration_ms) || 900)

const stripStyle = computed(() => {
  if (!spec.value || !props.character) return {}
  const frames = spec.value.frames
  const loop = spec.value.loop ? 'infinite' : '1'
  const action = spriteClip.value
  return {
    width: `${frames * 100}%`,
    backgroundImage: props.currentSprite
      ? `url(/v1/avatar/sprite.png?action=${action}&v=${props.cacheKey})`
      : `url(/v1/avatar/sprites/${props.character}/${action}.png?v=${props.cacheKey})`,
    animation: `agent-avatar-play ${spec.value.duration_ms}ms steps(${frames}) ${loop} both`,
  }
})

function reducedMotion() {
  return typeof globalThis.matchMedia === 'function'
    && globalThis.matchMedia('(prefers-reduced-motion: reduce)').matches
}

function stopHoverCycle() {
  if (hoverTimer === null) return
  globalThis.clearTimeout(hoverTimer)
  hoverTimer = null
}

function stopMoveTimer() {
  if (moveTimer === null) return
  globalThis.clearTimeout(moveTimer)
  moveTimer = null
}

function play(name) {
  if (MOVES[name]) {
    if (reducedMotion() || !props.animations || !props.animations.idle) return
  } else if (!props.animations || !props.animations[name]) {
    return
  }
  stopMoveTimer()
  clip.value = name
  playKey.value += 1
  if (!MOVES[name] || hovering.value) return
  moveTimer = globalThis.setTimeout(() => {
    moveTimer = null
    if (hovering.value || clip.value !== name) return
    clip.value = 'idle'
    playKey.value += 1
  }, MOVES[name])
}

function onWave() {
  if (clip.value === 'celebrate') return
  play('wave')
}

function nextHoverClip() {
  const i = hoverOrder.indexOf(clip.value)
  play(hoverOrder[(i + 1) % hoverOrder.length])
}

function queueHoverAdvance() {
  stopHoverCycle()
  hoverTimer = globalThis.setTimeout(() => {
    hoverTimer = null
    if (!hovering.value || !props.cycleOnHover) return
    nextHoverClip()
    queueHoverAdvance()
  }, clipDuration.value)
}

function startHoverCycle() {
  hovering.value = true
  emit('hover', true)
  play('wave')
  queueHoverAdvance()
}

function onEnter() {
  if (props.cycleOnHover) {
    startHoverCycle()
    return
  }
  onWave()
}

function onLeave() {
  if (!props.cycleOnHover) return
  hovering.value = false
  emit('hover', false)
  stopHoverCycle()
  stopMoveTimer()
  clip.value = 'idle'
  playKey.value += 1
}

function onClick() {
  if (props.cycleOnHover) {
    if (!hovering.value) startHoverCycle()
    else {
      nextHoverClip()
      queueHoverAdvance()
    }
    return
  }
  onWave()
}

function playCelebrate() {
  play('celebrate')
}

function onEnd(event) {
  if (clip.value === 'idle' || MOVES[clip.value]) return
  if (String(event.currentTarget.dataset.play) !== String(playKey.value)) return
  if (props.cycleOnHover && hovering.value) return
  clip.value = 'idle'
  playKey.value += 1
}

onUnmounted(() => {
  stopHoverCycle()
  stopMoveTimer()
})

watch(
  () => props.celebrateToken,
  (next, prev) => {
    if (!next || next === prev) return
    playCelebrate()
  },
)

watch(
  () => props.waveToken,
  (next, prev) => {
    if (!next || next === prev) return
    play('wave')
  },
)

watch(
  () => props.clipToken,
  (next, prev) => {
    if (!next || next === prev) return
    if (props.clipRequest) play(props.clipRequest)
  },
)

watch(
  () => props.character,
  (next, prev) => {
    // First award can change the default character in the same tick as last_seq.
    if (clip.value === 'celebrate') return
    if (prev && next && next !== prev && props.animations && props.animations.wave) {
      play('wave')
      return
    }
    clip.value = 'idle'
    playKey.value += 1
  },
)
</script>

<template>
  <div
    v-if="spec"
    aria-label="Agent avatar"
    class="agent-avatar agent-avatar-sprite"
    :data-clip="clip"
    data-testid="agent-avatar"
    role="img"
    @click="onClick"
    @mouseenter="onEnter"
    @mouseleave="onLeave"
  >
    <div
      :key="`${character}-${clip}-${playKey}`"
      class="agent-avatar-motion"
      :class="MOVES[clip] ? `agent-avatar-move-${clip}` : ''"
    >
      <div class="agent-avatar-viewport">
        <div
          class="agent-avatar-strip"
          :data-play="playKey"
          :style="stripStyle"
          @animationend="onEnd"
        />
      </div>
    </div>
  </div>
  <img
    v-else
    alt="Agent avatar"
    class="agent-avatar"
    data-testid="agent-avatar"
    :src="`/v1/avatar.png?v=${cacheKey}`"
  >
</template>
