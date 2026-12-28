<script setup>
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  STAGE_ZOOM_DEFAULT,
  STAGE_ZOOM_MAX,
  STAGE_ZOOM_MIN,
  STAGE_ZOOM_STEP,
  clampStageView,
  focusedStageView,
  zoomStageView,
} from '../domain/stageView.js'

const props = defineProps({
  active: {
    type: Boolean,
    default: true,
  },
  resetKey: {
    type: String,
    default: '',
  },
  focusX: {
    type: Number,
    default: 50,
  },
  focusY: {
    type: Number,
    default: 68,
  },
})

const viewport = ref(null)
const view = ref({ zoom: STAGE_ZOOM_DEFAULT, x: 0, y: 0 })
const panning = ref(false)
let observer = null
let drag = null
let dragged = false
let ready = false

const worldStyle = computed(() => {
  if (!props.active) return undefined
  return {
    transform: `translate(${view.value.x}px, ${view.value.y}px) scale(${view.value.zoom})`,
  }
})

function size() {
  const el = viewport.value
  if (!el) return { w: 0, h: 0 }
  return { w: el.clientWidth, h: el.clientHeight }
}

function resetView() {
  const { w, h } = size()
  if (!(w > 0 && h > 0)) return
  ready = true
  view.value = focusedStageView(w, h, { x: props.focusX, y: props.focusY })
}

function setView(next) {
  const { w, h } = size()
  if (!(w > 0 && h > 0)) return
  view.value = clampStageView(next, w, h)
}

function zoomBy(direction, originX, originY) {
  if (!props.active) return
  const { w, h } = size()
  if (!(w > 0 && h > 0)) return
  const ox = Number.isFinite(originX) ? originX : w / 2
  const oy = Number.isFinite(originY) ? originY : h / 2
  setView(zoomStageView(view.value, w, h, view.value.zoom + direction * STAGE_ZOOM_STEP, ox, oy))
}

function onWheel(event) {
  if (!props.active) return
  event.preventDefault()
  const el = viewport.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  const direction = event.deltaY < 0 ? 1 : -1
  zoomBy(direction, event.clientX - rect.left, event.clientY - rect.top)
}

function onPointerDown(event) {
  if (!props.active || event.button !== 0) return
  if (event.target && event.target.closest && event.target.closest('.stage-zoom')) return
  if (!viewport.value) return
  dragged = false
  drag = {
    id: event.pointerId,
    x: event.clientX,
    y: event.clientY,
    viewX: view.value.x,
    viewY: view.value.y,
  }
  const selection = globalThis.getSelection && globalThis.getSelection()
  if (selection) selection.removeAllRanges()
}

function onPointerMove(event) {
  if (!drag || event.pointerId !== drag.id) return
  const dx = event.clientX - drag.x
  const dy = event.clientY - drag.y
  // Clicks often jitter a few pixels; capture only after a real pan so the avatar still gets the click.
  if (!dragged && Math.hypot(dx, dy) < 8) return
  if (!dragged) {
    const el = viewport.value
    if (el) el.setPointerCapture(event.pointerId)
  }
  dragged = true
  panning.value = true
  setView({ zoom: view.value.zoom, x: drag.viewX + dx, y: drag.viewY + dy })
}

function onPointerUp(event) {
  if (!drag || event.pointerId !== drag.id) return
  const el = viewport.value
  if (el && el.hasPointerCapture(event.pointerId)) el.releasePointerCapture(event.pointerId)
  drag = null
  panning.value = false
}

function onClickCapture(event) {
  if (!dragged) return
  event.preventDefault()
  event.stopPropagation()
  dragged = false
}

onMounted(() => {
  resetView()
  const el = viewport.value
  if (!el) return
  el.addEventListener('wheel', onWheel, { passive: false })
  if (typeof globalThis.ResizeObserver === 'function') {
    observer = new globalThis.ResizeObserver(() => {
      const { w, h } = size()
      if (!(w > 0 && h > 0)) return
      if (!ready) {
        resetView()
        return
      }
      view.value = clampStageView(view.value, w, h)
    })
    observer.observe(el)
  }
})

onUnmounted(() => {
  const el = viewport.value
  if (el) el.removeEventListener('wheel', onWheel)
  if (observer) observer.disconnect()
})

watch(() => [props.active, props.resetKey, props.focusX, props.focusY], () => {
  resetView()
})
</script>

<template>
  <div
    ref="viewport"
    class="stage-viewport"
    :class="{ active, panning }"
    data-testid="stage-viewport"
    @click.capture="onClickCapture"
    @pointercancel="onPointerUp"
    @pointerdown="onPointerDown"
    @pointermove="onPointerMove"
    @pointerup="onPointerUp"
  >
    <div
      class="stage-world"
      :style="worldStyle"
    >
      <slot />
    </div>
    <div
      v-if="active"
      class="stage-zoom"
    >
      <button
        aria-label="Zoom in"
        class="stage-zoom-btn"
        data-testid="stage-zoom-in"
        type="button"
        :disabled="view.zoom >= STAGE_ZOOM_MAX"
        @click="zoomBy(1)"
      >
        +
      </button>
      <button
        aria-label="Zoom out"
        class="stage-zoom-btn"
        data-testid="stage-zoom-out"
        type="button"
        :disabled="view.zoom <= STAGE_ZOOM_MIN"
        @click="zoomBy(-1)"
      >
        −
      </button>
    </div>
  </div>
</template>
