<script setup>
import { computed } from 'vue'
import ClaimRow from './ClaimRow.vue'
import { unverifiedSentence } from '../domain/claims.js'

const props = defineProps({
  claims: {
    type: Array,
    default: () => [],
  },
  loading: {
    type: Boolean,
    default: false,
  },
  error: {
    type: String,
    default: '',
  },
  unverified: {
    type: Number,
    default: 0,
  },
})

const unverifiedText = computed(() => unverifiedSentence(props.unverified))

function rowKey(claim, index) {
  return typeof claim.id === 'string' && claim.id !== '' ? claim.id : `row-${index}`
}
</script>

<template>
  <section
    class="block"
    data-testid="claim-log"
  >
    <div class="measure">
      <h2>Cakes given</h2>
      <p
        v-if="loading"
        class="status-line"
      >
        Loading cakes given.
      </p>
      <p
        v-if="error"
        class="notice notice-bad"
        role="alert"
      >
        {{ error }}
      </p>
      <p
        v-if="unverifiedText"
        class="status-line"
      >
        {{ unverifiedText }}
      </p>
      <p
        v-if="!loading && !error && claims.length === 0"
        class="status-line"
      >
        No cakes yet.
      </p>
    </div>
    <ol
      v-if="claims.length"
      class="log-list"
    >
      <li
        v-for="(claim, index) in claims"
        :key="rowKey(claim, index)"
      >
        <ClaimRow :claim="claim" />
      </li>
    </ol>
  </section>
</template>
