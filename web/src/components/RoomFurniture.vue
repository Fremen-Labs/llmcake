<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'

const PLATE = 512

const props = defineProps({
  pieces: {
    type: Array,
    default: () => [],
  },
  room: {
    type: String,
    default: '',
  },
})

const layer = ref(null)
const box = ref({ w: PLATE, h: PLATE })
let observer = null

function measure() {
  const el = layer.value
  if (!el) return
  const w = el.clientWidth
  const h = el.clientHeight
  if (w > 0 && h > 0) box.value = { w, h }
}

function slotWidth(row, slot) {
  const stageAspect = box.value.h > 0 ? box.value.w / box.value.h : 0
  const spriteAspect = Number(row.width) > 0 && Number(row.height) > 0 ? Number(row.width) / Number(row.height) : 0
  if (!(spriteAspect > 0) || !(stageAspect > 0)) return Number(slot.width)
  return Number(slot.height) * spriteAspect / stageAspect
}

function slotFor(row) {
  const slot = row && row.slots && props.room ? row.slots[props.room] : null
  if (!slot || !(Number(slot.width) > 0) || !(Number(slot.height) > 0)) return null
  return slot
}

onMounted(() => {
  measure()
  if (typeof globalThis.ResizeObserver === 'function' && layer.value) {
    observer = new globalThis.ResizeObserver(measure)
    observer.observe(layer.value)
  }
})

onUnmounted(() => {
  if (observer) observer.disconnect()
})

const placed = computed(() => {
  const scale = (box.value.h / PLATE) * 0.82
  const seen = new Set()
  return (props.pieces || []).filter((row, index, all) => {
    if (!row || !row.url) return false
    if (props.room !== 'kitchen') return true
    if (seen.has(row.id)) return false
    seen.add(row.id)
    return !all.slice(0, index).some((prev) => prev && prev.url === row.url &&
      JSON.stringify(prev.slots?.[props.room]) === JSON.stringify(row.slots?.[props.room]))
  }).map((row) => {
    const slot = slotFor(row)
    if (slot) {
      const top = slot.anchor === 'bottom' && Number.isFinite(Number(slot.bottom_y))
        ? Number(slot.bottom_y) - Number(slot.height)
        : Number(slot.top)
      const fitted = props.room === 'bedroom' || props.room === 'living_room' || props.room === 'bathroom' || props.room === 'kitchen'
      const width = fitted ? slotWidth(row, slot) : null
      return {
        ...row,
        style: {
          left: `${width == null ? Number(slot.left) : Number(slot.left) + (Number(slot.width) - width) / 2}%`,
          top: `${top}%`,
          height: `${slot.height}%`,
          width: width == null ? 'auto' : `${width}%`,
          zIndex: Number.isFinite(Number(slot.z)) ? Number(slot.z) : 2,
        },
      }
    }
    const srcW = Number(row.width) > 0 ? Number(row.width) : 96
    const srcH = Number(row.height) > 0 ? Number(row.height) : 96
    const pw = srcW * scale
    const ph = srcH * scale
    const x = Number.isFinite(Number(row.x)) ? Number(row.x) : 2
    const y = Number.isFinite(Number(row.y)) ? Number(row.y) : 50
    const left = Math.max(0, Math.min((x / 100) * box.value.w, box.value.w - pw))
    const top = Math.max(0, Math.min((y / 100) * box.value.h, box.value.h - ph))
    return {
      ...row,
      style: {
        height: `${ph}px`,
        width: `${pw}px`,
        left: `${left}px`,
        top: `${top}px`,
        zIndex: 2,
      },
    }
  })
})
</script>

<template>
  <div
    ref="layer"
    class="room-furniture-layer"
  >
    <img
      v-for="piece in placed"
      :key="piece.id"
      alt=""
      class="room-furniture"
      draggable="false"
      :data-testid="'room-furniture-' + piece.id"
      :src="piece.url"
      :style="piece.style"
    >
  </div>
</template>
