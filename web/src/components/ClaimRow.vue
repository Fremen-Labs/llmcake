<script setup>
import { computed, ref } from 'vue'
import { sizeLabel } from '../domain/claims.js'
import { isoTime, localTime, relativeTime } from '../domain/time.js'

const props = defineProps({
  claim: {
    type: Object,
    required: true,
  },
})

const open = ref(false)
const copied = ref(false)

const name = computed(() => (
  typeof props.claim.cake_name === 'string' && props.claim.cake_name !== ''
    ? props.claim.cake_name
    : 'Cake'
))
const cakeSvg = computed(() => (
  typeof props.claim.cake_id === 'string' && props.claim.cake_id !== ''
    ? `/v1/cakes/${encodeURIComponent(props.claim.cake_id)}/svg`
    : ''
))
const label = computed(() => sizeLabel(props.claim))
const when = computed(() => relativeTime(props.claim.created_unix_ms))
const iso = computed(() => isoTime(props.claim.created_unix_ms))
const exactTime = computed(() => localTime(props.claim.created_unix_ms))
const claimId = computed(() => (typeof props.claim.id === 'string' ? props.claim.id : ''))
const shortId = computed(() => (
  claimId.value.length > 12 ? `${claimId.value.slice(0, 12)}…` : claimId.value
))
const note = computed(() => (typeof props.claim.feedback === 'string' ? props.claim.feedback : ''))
const long = computed(() => Array.from(note.value).length > 96)

function toggleNote() {
  open.value = !open.value
}

async function copyId() {
  if (!claimId.value) return
  try {
    if (globalThis.navigator && globalThis.navigator.clipboard) {
      await globalThis.navigator.clipboard.writeText(claimId.value)
      copied.value = true
      globalThis.setTimeout(() => {
        copied.value = false
      }, 1500)
    }
  } catch {
    // Clipboard unavailable; tooltip still exposes the full SHA-256 ID.
  }
}
</script>

<template>
  <article class="claim-row">
    <div class="claim-head">
      <img
        v-if="cakeSvg"
        class="claim-thumb"
        :src="cakeSvg"
        :alt="name"
        width="64"
        height="64"
        loading="lazy"
      >
      <div class="claim-body">
        <div class="claim-title-row">
          <h3>{{ name }}</h3>
          <span
            v-if="label"
            class="size-pill"
          >{{ label }}</span>
        </div>
        <p class="when">
          <time
            v-if="iso"
            :datetime="iso"
            :title="exactTime"
          >{{ when }}</time>
          <span v-else>{{ when }}</span>
          <template v-if="claimId">
            <span
              class="claim-id mono"
              :title="claimId"
            >#{{ shortId }}</span>
            <button
              class="copy-btn"
              type="button"
              :aria-label="`Copy full claim ID ${claimId}`"
              @click="copyId"
            >
              {{ copied ? 'Copied!' : 'Copy ID' }}
            </button>
          </template>
        </p>
        <div
          v-if="note"
          class="note"
        >
          <p :class="{ 'note-clamp': long && !open }">
            “{{ note }}”
          </p>
          <button
            v-if="long"
            class="quiet"
            type="button"
            :aria-expanded="open"
            @click="toggleNote"
          >
            {{ open ? 'Hide note' : 'Show note' }}
          </button>
        </div>
      </div>
    </div>
  </article>
</template>
