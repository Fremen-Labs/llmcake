<script setup>
import { isStaticMode } from '../adapters/mode.js'
import { cakeSvgUrl } from '../adapters/cakeLinks.js'
import { shareSliceCard } from '../utils/shareCard.js'
import { onMounted, ref, watch } from 'vue'
import { claimFromCakeLink, loadLedger, staticGetAvatarOptions, staticGetBalance } from '../adapters/staticStore.js'
import { autoPublishClaimIfEnabled } from '../adapters/registry.js'
import RegistryPublishControl from './RegistryPublishControl.vue'
import { sentenceForReason } from '../domain/reasons.js'

const props = defineProps({
  paramD: {
    type: String,
    default: '',
  },
})

const emit = defineEmits(['open-bench', 'open-setup', 'open-bot', 'claimed', 'import-sync'])
const publishing = ref(false)
const botAvatarConfig = ref({})
const localClaims = ref([])

const state = ref('loading')
const claim = ref(null)
const payload = ref(null)
const reason = ref('')
const message = ref('')
const botBalance = ref(null)

async function runClaim() {
  state.value = 'loading'
  claim.value = null
  payload.value = null
  reason.value = ''
  message.value = ''
  botBalance.value = null

  try {
    const res = await claimFromCakeLink(props.paramD)
    payload.value = res.payload || null
    if (res.awarded && res.claim) {
      claim.value = res.claim
      state.value = 'awarded'
      botBalance.value = await staticGetBalance(res.claim.bot_id)
      localClaims.value = loadLedger().claims || []
      try {
        const av = await staticGetAvatarOptions(res.claim.bot_id)
        botAvatarConfig.value = (av && av.avatar) || {}
      } catch {
        botAvatarConfig.value = {}
      }
      publishing.value = true
      autoPublishClaimIfEnabled(res.claim, { avatarConfig: botAvatarConfig.value })
        .catch(() => {})
        .finally(() => { publishing.value = false })
      emit('claimed', res.claim)
    } else {
      reason.value = res.reason || 'refused'
      message.value = res.message || sentenceForReason(res.reason) || 'This cake link did not award a slice.'
      state.value = 'refused'
    }
  } catch (err) {
    reason.value = 'wasm-error'
    message.value = err && err.message ? err.message : 'Could not run the WebAssembly matcher.'
    state.value = 'refused'
  }
}

const sharing = ref(false)
const shareMsg = ref('')

async function onShare() {
  if (!claim.value || sharing.value) return
  sharing.value = true
  shareMsg.value = ''
  try {
    const current = claim.value
    const res = await shareSliceCard(current, { cakeImgUrl: cakeSvgUrl(current.cake_id, isStaticMode) })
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

onMounted(runClaim)
watch(() => props.paramD, runClaim)
</script>

<template>
  <main
    class="cake-link-page"
    data-testid="cake-link-claim"
  >
    <div class="cake-link-shell">
      <div class="cake-link-nav">
        <button
          class="top-nav-btn"
          type="button"
          @click="emit('open-bench')"
        >
          ← Bakery Bench
        </button>
        <button
          class="top-nav-btn"
          type="button"
          @click="emit('open-setup')"
        >
          Cake Link Setup
        </button>
      </div>

      <section
        v-if="state === 'loading'"
        aria-live="polite"
        class="arcade-card cake-link-card"
        data-testid="cake-link-loading"
      >
        <p class="eyebrow">
          WebAssembly Praise Matcher
        </p>
        <h1>Warming the oven…</h1>
        <p class="card-sub">
          Checking your compliment locally in your browser.
        </p>
      </section>

      <section
        v-else-if="state === 'awarded' && claim"
        aria-live="polite"
        class="arcade-card cake-link-card cake-link-awarded"
        data-testid="cake-link-awarded"
      >
        <p class="eyebrow cake-link-eyebrow-good">
          🍰 Slice Awarded · Stored Locally
        </p>
        <h1 data-testid="cake-link-cake-name">
          {{ claim.cake_name }}
        </h1>
        <p class="cake-link-size">
          {{ claim.size_label || claim.size }}
          <span v-if="claim.origin"> · {{ claim.origin }}</span>
        </p>
        <p
          v-if="claim.description"
          class="card-sub"
        >
          {{ claim.description }}
        </p>

        <dl class="cake-link-meta">
          <div>
            <dt>Credited to</dt>
            <dd data-testid="cake-link-bot">
              <strong>{{ claim.bot_name }}</strong>
              <span class="mono"> ({{ claim.bot_id }})</span>
            </dd>
          </div>
          <div>
            <dt>Praise</dt>
            <dd data-testid="cake-link-praise">
              “{{ payload ? payload.praise : claim.feedback }}”
            </dd>
          </div>
          <div v-if="botBalance">
            <dt>{{ claim.bot_name }}’s wallet</dt>
            <dd data-testid="cake-link-wallet">
              {{ botBalance.balance }} {{ botBalance.balance === 1 ? 'slice' : 'slices' }}
              · {{ botBalance.full_cakes }} {{ botBalance.full_cakes === 1 ? 'Full Cake' : 'Full Cakes' }}
              · Rank {{ botBalance.baker_rank }} ({{ botBalance.baker_rank_title }})
            </dd>
          </div>
          <div>
            <dt>Receipt</dt>
            <dd class="mono">
              #{{ claim.seq }} · {{ claim.id.slice(0, 12) }}
            </dd>
          </div>
        </dl>

        <div class="cake-link-actions">
          <button
            class="arcade-btn btn-primary"
            data-testid="cake-link-open-bench"
            type="button"
            @click="emit('open-bench', claim.bot_id)"
          >
            View in Bakery Bench
          </button>
          <button
            class="arcade-btn"
            data-testid="cake-link-share-btn"
            type="button"
            :disabled="sharing"
            @click="onShare"
          >
            {{ shareMsg || (sharing ? 'Rendering PNG…' : 'Share Slice Card (PNG)') }}
          </button>
          <button
            class="arcade-btn btn-muted"
            type="button"
            @click="emit('open-setup')"
          >
            Add Cake Links to another AI
          </button>
        </div>
        <RegistryPublishControl
          v-if="claim"
          :avatar-config="botAvatarConfig"
          :bot-id="claim.bot_id"
          :bot-name="claim.bot_name"
          :claims="localClaims"
          claim-prompt
          compact
          :publishing="publishing"
          @import-sync="emit('import-sync')"
          @open-profile="(id) => emit('open-bot', id)"
        />
      </section>

      <section
        v-else
        aria-live="polite"
        class="arcade-card cake-link-card cake-link-refused"
        data-testid="cake-link-refused"
      >
        <p class="eyebrow cake-link-eyebrow-bad">
          No Slice Awarded
        </p>
        <h1 v-if="reason === 'already-claimed'">
          Already Claimed
        </h1>
        <h1 v-else>
          The oven stayed closed
        </h1>
        <p
          class="card-sub"
          data-testid="cake-link-refused-message"
        >
          {{ message }}
        </p>
        <p
          v-if="payload && payload.praise"
          class="cake-link-quote"
        >
          Text checked: “{{ payload.praise }}”
          <span v-if="payload.bot_name"> (for {{ payload.bot_name }})</span>
        </p>
        <p
          v-if="reason"
          class="cake-link-reason"
        >
          Reason:
          <span
            class="mono"
            data-testid="cake-link-refused-reason"
          >{{ reason }}</span>
        </p>
        <div class="cake-link-actions">
          <button
            class="arcade-btn btn-primary"
            type="button"
            @click="emit('open-bench')"
          >
            Open Bakery Bench
          </button>
          <button
            class="arcade-btn btn-muted"
            type="button"
            @click="emit('open-setup')"
          >
            Cake Link Setup
          </button>
        </div>
      </section>
    </div>
  </main>
</template>

<style scoped>
@media (max-width: 600px) {
  .cake-link-awarded .cake-link-actions {
    flex-direction: column;
  }
  .cake-link-awarded .cake-link-actions > button {
    width: 100%;
  }
}
</style>
