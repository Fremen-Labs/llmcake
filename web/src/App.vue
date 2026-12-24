<script setup>
import { onMounted, onUnmounted, ref } from 'vue'
import CakeGallery from './components/CakeGallery.vue'
import ClaimForm from './components/ClaimForm.vue'
import ClaimLog from './components/ClaimLog.vue'
import ClaimResult from './components/ClaimResult.vue'
import { getCakes, getClaims, postClaim } from './adapters/api.js'
import { unverifiedCount } from './domain/claims.js'
import { readQuery, writeQuery } from './domain/query.js'
import { FALLBACK, sentenceForReason } from './domain/reasons.js'

const feedbackPending = ref(false)
const clearToken = ref(0)
const result = ref({ kind: 'idle' })

const claims = ref([])
const claimsLoading = ref(true)
const claimsError = ref('')
const unverified = ref(0)

const cakes = ref([])
const cakesLoading = ref(true)
const cakesError = ref('')

const query = ref(readQuery())

let alive = true
let claimsGen = 0
let cakesGen = 0
let claimsLoaded = false

async function loadClaims() {
  const gen = ++claimsGen
  claimsLoading.value = true
  claimsError.value = ''
  try {
    const data = await getClaims()
    if (!alive || gen !== claimsGen) return
    claims.value = data.claims
    unverified.value = unverifiedCount(data.rejected, data.skipped_version)
    claimsLoaded = true
  } catch {
    if (!alive || gen !== claimsGen) return
    claimsError.value = FALLBACK
    if (!claimsLoaded) {
      claims.value = []
      unverified.value = 0
    }
  } finally {
    if (alive && gen === claimsGen) claimsLoading.value = false
  }
}

async function loadCakes() {
  const gen = ++cakesGen
  cakesLoading.value = true
  cakesError.value = ''
  try {
    const data = await getCakes()
    if (!alive || gen !== cakesGen) return
    cakes.value = data
  } catch {
    if (!alive || gen !== cakesGen) return
    cakesError.value = FALLBACK
    cakes.value = []
  } finally {
    if (alive && gen === cakesGen) cakesLoading.value = false
  }
}

function refusalFrom(outcome) {
  const mapped = outcome.status === 422 ? sentenceForReason(outcome.reason) : ''
  return {
    kind: 'refused',
    sentence: mapped || FALLBACK,
    reason: outcome.reason || '',
  }
}

async function onGive(feedback) {
  if (feedbackPending.value) return
  feedbackPending.value = true
  result.value = { kind: 'pending' }
  let outcome
  try {
    outcome = await postClaim(feedback)
  } catch {
    outcome = { awarded: false, status: 0, reason: '', claim: null }
  }
  if (!alive) return
  if (outcome.awarded) {
    result.value = { kind: 'awarded', claim: outcome.claim }
    clearToken.value += 1
    feedbackPending.value = false
    await loadClaims()
    return
  }
  result.value = refusalFrom(outcome)
  feedbackPending.value = false
}

function onQuery(next) {
  query.value = next
  writeQuery(next)
}

function onPopState() {
  query.value = readQuery()
}

onMounted(() => {
  globalThis.addEventListener('popstate', onPopState)
  loadClaims()
  loadCakes()
})

onUnmounted(() => {
  alive = false
  globalThis.removeEventListener('popstate', onPopState)
})
</script>

<template>
  <main>
    <header class="intro">
      <h1>llmcake</h1>
      <p class="lede">
        Bots get cake based on positive feedback.
      </p>
    </header>
    <ClaimForm
      :clear-token="clearToken"
      :pending="feedbackPending"
      @submit="onGive"
    />
    <section
      aria-live="polite"
      data-testid="claim-result"
      role="status"
    >
      <ClaimResult :status="result" />
    </section>
    <ClaimLog
      :claims="claims"
      :error="claimsError"
      :loading="claimsLoading"
      :unverified="unverified"
    />
    <CakeGallery
      :cakes="cakes"
      :error="cakesError"
      :loading="cakesLoading"
      :query="query"
      @change="onQuery"
    />
  </main>
</template>
