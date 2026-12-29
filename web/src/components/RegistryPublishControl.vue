<script setup>
import { computed, ref, watch } from 'vue'
import {
  deletePublishedBot,
  getBotPublishSettings,
  isRegistryConfigured,
  publishBotWithLocalSlices,
  setBotPublishSettings,
} from '../adapters/registry.js'

const props = defineProps({
  botId: { type: String, required: true },
  botName: { type: String, default: '' },
  avatarConfig: { type: Object, default: () => ({}) },
  claims: { type: Array, default: () => [] },
  compact: { type: Boolean, default: false },
})

const emit = defineEmits(['published', 'open-profile'])

const configured = computed(() => isRegistryConfigured())
const settings = ref(getBotPublishSettings(props.botId))
const showPraise = ref(settings.value.showPraise)
const busy = ref(false)
const notice = ref('')
const errorMsg = ref('')

watch(() => props.botId, (nextId) => {
  settings.value = getBotPublishSettings(nextId)
  showPraise.value = settings.value.showPraise
  notice.value = ''
  errorMsg.value = ''
})

async function onPublish() {
  busy.value = true
  notice.value = ''
  errorMsg.value = ''
  try {
    const res = await publishBotWithLocalSlices(props.botId, {
      botName: props.botName || props.botId,
      avatarConfig: props.avatarConfig,
      claims: props.claims,
      showPraise: showPraise.value,
      isPublic: true,
    })
    if (!res.ok) {
      errorMsg.value = res.error || 'Could not publish right now.'
      return
    }
    settings.value = getBotPublishSettings(props.botId)
    notice.value = 'Published! Synced ' + (res.uploaded + res.deduped) + ' slice(s) to the public registry.'
    emit('published', { botId: props.botId, res })
  } finally {
    busy.value = false
  }
}

async function onTogglePraise() {
  setBotPublishSettings(props.botId, { showPraise: showPraise.value })
  settings.value = getBotPublishSettings(props.botId)
  if (settings.value.enabled) {
    await onPublish()
  }
}

async function onUnpublish() {
  busy.value = true
  notice.value = ''
  errorMsg.value = ''
  try {
    const res = await deletePublishedBot(props.botId)
    if (!res.ok) {
      errorMsg.value = res.error || 'Could not remove bot from registry.'
      return
    }
    settings.value = getBotPublishSettings(props.botId)
    notice.value = 'Removed from the public registry. Local slices stay intact.'
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <section
    v-if="configured"
    :class="['arcade-card', 'reg-publish-card', { compact }]"
    data-testid="registry-publish-control"
  >
    <div class="reg-publish-head">
      <div>
        <p class="eyebrow">
          Public Bot Registry · Free Cross-Device &amp; Leaderboard
        </p>
        <h3 v-if="settings.enabled">
          {{ botName || botId }} is published
        </h3>
        <h3 v-else>
          Publish {{ botName || botId }} to the leaderboard?
        </h3>
        <p class="card-sub">
          Optional &amp; free. Your browser keeps an owner key (carried in Sync QR/export) — no account needed.
          Praise text stays private by default.
        </p>
      </div>
      <div class="reg-publish-actions">
        <button
          :disabled="busy"
          class="arcade-btn btn-primary btn-sm"
          data-testid="publish-bot-btn"
          type="button"
          @click="onPublish"
        >
          {{ busy ? 'Syncing…' : (settings.enabled ? '↻ Sync to Registry' : '🌐 Publish My Bot') }}
        </button>
        <button
          v-if="settings.enabled"
          class="arcade-btn btn-muted btn-sm"
          data-testid="view-public-profile-btn"
          type="button"
          @click="emit('open-profile', botId)"
        >
          View Public Profile →
        </button>
        <button
          v-if="settings.enabled"
          :disabled="busy"
          class="arcade-btn btn-muted btn-sm"
          data-testid="unpublish-bot-btn"
          type="button"
          @click="onUnpublish"
        >
          Remove
        </button>
      </div>
    </div>

    <label class="reg-praise-toggle">
      <input
        v-model="showPraise"
        data-testid="show-praise-checkbox"
        type="checkbox"
        @change="onTogglePraise"
      >
      <span>Show praise text publicly on this bot’s profile (off by default — only a hash is stored when off)</span>
    </label>

    <p
      v-if="notice"
      class="reg-notice-ok"
      data-testid="registry-publish-notice"
      role="status"
    >
      {{ notice }}
    </p>
    <p
      v-if="errorMsg"
      class="reg-notice-err"
      role="alert"
    >
      {{ errorMsg }}
    </p>
  </section>
</template>

<style scoped>
.reg-publish-card {
  margin-top: 1rem;
}
.reg-publish-card.compact {
  text-align: left;
}
.reg-publish-head {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: flex-start;
  gap: 0.75rem;
}
.reg-publish-head h3 {
  margin: 0.15rem 0 0.25rem;
  font-size: 1.05rem;
}
.reg-publish-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  align-items: center;
}
.reg-praise-toggle {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  margin-top: 0.75rem;
  font-size: 0.85rem;
  cursor: pointer;
}
.reg-notice-ok {
  margin: 0.5rem 0 0;
  color: #2bb673;
  font-weight: 700;
  font-size: 0.88rem;
}
.reg-notice-err {
  margin: 0.5rem 0 0;
  color: #ff4d8d;
  font-weight: 700;
  font-size: 0.88rem;
}
</style>
