<script setup>
import { computed, ref } from 'vue'
import { sizeLabel } from '../domain/claims.js'
import { isoTime, relativeTime } from '../domain/time.js'

const props = defineProps({
  claim: {
    type: Object,
    required: true,
  },
})

const open = ref(false)

const name = computed(() => (
  typeof props.claim.cake_name === 'string' && props.claim.cake_name !== ''
    ? props.claim.cake_name
    : 'Cake'
))
const label = computed(() => sizeLabel(props.claim))
const when = computed(() => relativeTime(props.claim.created_unix_ms))
const iso = computed(() => isoTime(props.claim.created_unix_ms))
const ms = computed(() => (
  typeof props.claim.created_unix_ms === 'number' && Number.isFinite(props.claim.created_unix_ms)
    ? String(props.claim.created_unix_ms)
    : ''
))
const claimId = computed(() => (typeof props.claim.id === 'string' ? props.claim.id : ''))
const note = computed(() => (typeof props.claim.feedback === 'string' ? props.claim.feedback : ''))
const long = computed(() => Array.from(note.value).length > 96)

function toggleNote() {
  open.value = !open.value
}
</script>

<template>
  <article class="claim-row">
    <h3>{{ name }}</h3>
    <p v-if="label">
      {{ label }}
    </p>
    <p class="when">
      <time
        v-if="iso"
        :datetime="iso"
      >{{ when }}</time>
      <span v-else>{{ when }}</span>
      <span
        v-if="ms"
        class="mono"
      >{{ ms }}</span>
    </p>
    <p v-if="claimId">
      Claim
      <span class="mono">{{ claimId }}</span>
    </p>
    <div
      v-if="note"
      class="note"
    >
      <p :class="{ 'note-clamp': long && !open }">
        {{ note }}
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
  </article>
</template>
