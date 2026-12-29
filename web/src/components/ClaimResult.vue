<script setup>
import { computed, ref } from 'vue'
import { isStaticMode } from '../adapters/mode.js'
import { cakeSvgUrl } from '../adapters/cakeLinks.js'
import { sizeSentence } from '../domain/claims.js'
import { shareSliceCard } from '../utils/shareCard.js'

const props = defineProps({
  status: {
    type: Object,
    required: true,
  },
})

const sharing = ref(false)
const shareMsg = ref('')

const claim = computed(() => props.status.claim || null)
const name = computed(() => (claim.value && typeof claim.value.cake_name === 'string' ? claim.value.cake_name : ''))
const claimId = computed(() => (claim.value && typeof claim.value.id === 'string' ? claim.value.id : ''))
const sentence = computed(() => sizeSentence(claim.value))
const description = computed(() => (
  claim.value && typeof claim.value.description === 'string' ? claim.value.description : ''
))
const cakeSvg = computed(() => (claim.value ? cakeSvgUrl(claim.value.cake_id, isStaticMode) : ''))

async function onShare() {
  if (!claim.value) return
  sharing.value = true
  shareMsg.value = ''
  try {
    const res = await shareSliceCard(claim.value, { cakeImgUrl: cakeSvg.value })
    if (res && res.ok) {
      shareMsg.value = res.method === 'web-share' ? 'Shared!' : 'Share card downloaded!'
      globalThis.setTimeout(() => {
        shareMsg.value = ''
      }, 2400)
    }
  } catch {
    shareMsg.value = 'Could not generate share card'
  } finally {
    sharing.value = false
  }
}
</script>

<template>
  <div
    v-if="status.kind === 'pending'"
    class="notice notice-pending"
  >
    <p>Giving cake…</p>
  </div>
  <div
    v-else-if="status.kind === 'awarded'"
    class="notice notice-good award-celebrate"
    data-testid="award-celebration"
  >
    <div class="award-result-top">
      <img
        v-if="cakeSvg"
        :alt="name"
        :src="cakeSvg"
        class="award-cake-thumb"
        height="72"
        width="72"
      >
      <div class="award-result-copy">
        <p class="status-label">
          Awarded 🍰
        </p>
        <h2 v-if="name">
          {{ name }}
        </h2>
        <p v-if="sentence">
          {{ sentence }}
        </p>
      </div>
    </div>
    <p v-if="description">
      {{ description }}
    </p>
    <div class="award-result-actions">
      <button
        :disabled="sharing"
        class="arcade-btn btn-sm btn-primary"
        data-testid="result-share-png-btn"
        type="button"
        @click="onShare"
      >
        {{ shareMsg || (sharing ? 'Rendering PNG…' : 'Share Slice Card (PNG)') }}
      </button>
      <span
        v-if="claimId"
        class="mono award-id-chip"
      >#{{ claimId.slice(0, 12) }}</span>
    </div>
  </div>
  <div
    v-else-if="status.kind === 'refused'"
    class="notice notice-bad"
  >
    <p>{{ status.sentence }}</p>
    <p v-if="status.reason">
      Reason
      <span class="mono">{{ status.reason }}</span>
    </p>
  </div>
</template>
