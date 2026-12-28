<script setup>
import { computed, ref, watch } from 'vue'

const props = defineProps({
  item: {
    type: Object,
    required: true,
  },
})

const isRoom = computed(() => props.item.category === 'rooms')
const isCurtainRod = computed(() => props.item.id === 'curtain-rod')
const croppedSrc = ref('')
let cropToken = 0

function cropTransparentPadding(url) {
  return new Promise((resolve) => {
    const img = new globalThis.Image()
    img.decoding = 'async'
    img.onload = () => {
      try {
        const width = img.naturalWidth
        const height = img.naturalHeight
        if (!width || !height) {
          resolve('')
          return
        }
        const source = globalThis.document.createElement('canvas')
        source.width = width
        source.height = height
        const ctx = source.getContext('2d', { willReadFrequently: true })
        ctx.drawImage(img, 0, 0)
        const pixels = ctx.getImageData(0, 0, width, height).data
        let minX = width
        let minY = height
        let maxX = -1
        let maxY = -1
        for (let y = 0; y < height; y += 1) {
          for (let x = 0; x < width; x += 1) {
            if (pixels[(y * width + x) * 4 + 3] > 8) {
              if (x < minX) minX = x
              if (y < minY) minY = y
              if (x > maxX) maxX = x
              if (y > maxY) maxY = y
            }
          }
        }
        if (maxX < 0) {
          resolve('')
          return
        }
        const pad = 1
        minX = Math.max(0, minX - pad)
        minY = Math.max(0, minY - pad)
        maxX = Math.min(width - 1, maxX + pad)
        maxY = Math.min(height - 1, maxY + pad)
        const cropW = maxX - minX + 1
        const cropH = maxY - minY + 1
        const scale = Math.max(1, Math.ceil(256 / Math.max(cropW, cropH)))
        const out = globalThis.document.createElement('canvas')
        out.width = cropW * scale
        out.height = cropH * scale
        const outCtx = out.getContext('2d')
        outCtx.imageSmoothingEnabled = false
        outCtx.drawImage(source, minX, minY, cropW, cropH, 0, 0, out.width, out.height)
        resolve(out.toDataURL('image/png'))
      } catch {
        resolve('')
      }
    }
    img.onerror = () => resolve('')
    img.src = url
  })
}

watch(
  () => [props.item.url, props.item.category, props.item.id],
  async () => {
    const token = ++cropToken
    croppedSrc.value = ''
    if (!props.item.url || isRoom.value || isCurtainRod.value) return
    const next = await cropTransparentPadding(props.item.url)
    if (token === cropToken) croppedSrc.value = next
  },
  { immediate: true },
)
</script>

<template>
  <div
    class="wardrobe-art-stage"
    :class="{
      'is-room': isRoom,
      'is-furniture': item.category === 'furniture',
      'is-curtain-rod': isCurtainRod,
    }"
  >
    <template v-if="isRoom && item.url">
      <img
        alt=""
        class="wardrobe-art-room"
        loading="lazy"
        :src="item.url"
      >
      <span
        class="room-window-glint"
        aria-hidden="true"
      />
    </template>
    <template v-else-if="isCurtainRod && item.url">
      <div
        class="curtain-rod-mount"
        aria-hidden="true"
      >
        <span class="rod-bracket rod-bracket-l" />
        <img
          alt=""
          class="wardrobe-art-pixel is-rod"
          loading="lazy"
          :src="item.url"
        >
        <span class="rod-bracket rod-bracket-r" />
      </div>
    </template>
    <img
      v-else-if="croppedSrc || item.url"
      alt=""
      class="wardrobe-art-pixel"
      loading="lazy"
      :src="croppedSrc || item.url"
    >
    <svg
      v-else-if="item.id === 'crumb-tattoo'"
      class="wardrobe-art-svg"
      viewBox="0 0 32 32"
      aria-hidden="true"
    >
      <circle
        cx="16"
        cy="17"
        r="7"
        fill="#e2b23a"
        stroke="#8a5a12"
        stroke-width="1.6"
      />
      <circle
        cx="13.2"
        cy="14.4"
        r="1.5"
        fill="#fff1b8"
      />
      <circle
        cx="18.6"
        cy="18.8"
        r="1.1"
        fill="#c48a1a"
      />
    </svg>
    <svg
      v-else-if="item.id === 'spatula'"
      class="wardrobe-art-svg"
      viewBox="0 0 32 32"
      aria-hidden="true"
    >
      <rect
        x="9"
        y="3"
        width="14"
        height="13"
        rx="3"
        fill="#fff7ea"
        stroke="#c9b49a"
        stroke-width="1.4"
      />
      <rect
        x="14"
        y="15"
        width="4"
        height="13"
        rx="1.6"
        fill="#6b4423"
      />
      <rect
        x="14.6"
        y="16.2"
        width="1.4"
        height="9"
        rx="0.6"
        fill="#8a5a32"
      />
    </svg>
    <span
      v-else
      class="wardrobe-art-fallback"
      aria-hidden="true"
    >✨</span>
  </div>
</template>

<style scoped>
.wardrobe-art-stage {
  position: relative;
  display: grid;
  place-items: center;
  width: 100%;
  height: 100%;
  overflow: hidden;
}

.wardrobe-art-room {
  width: 100%;
  height: 100%;
  object-fit: cover;
  object-position: center 55%;
  image-rendering: pixelated;
  display: block;
}

.room-window-glint {
  position: absolute;
  inset: 0;
  pointer-events: none;
  box-shadow: inset 0 0 0 2px rgba(255, 250, 243, 0.35), inset 0 -10px 18px rgba(42, 27, 46, 0.18);
}

.wardrobe-art-pixel {
  max-width: 92%;
  max-height: 92%;
  width: auto;
  height: auto;
  object-fit: contain;
  image-rendering: pixelated;
  filter: drop-shadow(0 3px 0 rgba(42, 27, 46, 0.22));
}

.curtain-rod-mount {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 88%;
  padding: 0.9rem 0.45rem;
  border-radius: 0.7rem;
  background: repeating-linear-gradient(
    90deg,
    rgba(77, 226, 255, 0.12) 0 14px,
    rgba(255, 250, 243, 0.16) 14px 28px
  );
  border: 1.5px dashed rgba(42, 27, 46, 0.25);
}

.wardrobe-art-pixel.is-rod {
  width: 82%;
  height: 10px;
  max-width: none;
  max-height: none;
  object-fit: fill;
  filter: drop-shadow(0 2px 0 rgba(42, 27, 46, 0.35));
}

.rod-bracket {
  width: 7px;
  height: 16px;
  border-radius: 3px;
  background: #5c3b2e;
  border: 2px solid #241824;
  flex-shrink: 0;
}

.wardrobe-art-svg {
  width: 72%;
  height: 72%;
  display: block;
  filter: drop-shadow(0 3px 0 rgba(42, 27, 46, 0.22));
}

.wardrobe-art-fallback {
  font-size: 2rem;
}
</style>
