<script setup>
import { computed } from 'vue'
import { sizeSentence } from '../domain/claims.js'

const props = defineProps({
  status: {
    type: Object,
    required: true,
  },
})

const claim = computed(() => props.status.claim || null)
const name = computed(() => (claim.value && typeof claim.value.cake_name === 'string' ? claim.value.cake_name : ''))
const claimId = computed(() => (claim.value && typeof claim.value.id === 'string' ? claim.value.id : ''))
const sentence = computed(() => sizeSentence(claim.value))
const description = computed(() => (
  claim.value && typeof claim.value.description === 'string' ? claim.value.description : ''
))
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
    class="notice notice-good"
  >
    <p class="status-label">
      Awarded
    </p>
    <h2 v-if="name">
      {{ name }}
    </h2>
    <p v-if="claimId">
      Claim
      <span class="mono">{{ claimId }}</span>
    </p>
    <p v-if="sentence">
      {{ sentence }}
    </p>
    <p v-if="description">
      {{ description }}
    </p>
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
