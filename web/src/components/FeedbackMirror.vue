<script setup>
import { isStaticMode } from '../adapters/mode.js'
import { portraitSrc } from '../assets/gear/catalog.js'
import { ref } from 'vue'
import { postBotShoutout, postCakeNote } from '../adapters/api.js'

const props = defineProps({
  gallery: {
    type: Object,
    required: true,
  },
  praise: {
    type: Array,
    required: true,
  },
  praiseTotal: {
    type: Number,
    default: 0,
  },
  bots: {
    type: Array,
    required: true,
  },
  shoutouts: {
    type: Array,
    required: true,
  },
  activeBotId: {
    type: String,
    default: '',
  },
  avatarTick: {
    type: [Number, String],
    default: 0,
  },
})

const emit = defineEmits(['refresh', 'toast', 'customize'])

function botAvatarSrc(bot) {
  if (isStaticMode && !(bot && typeof bot.avatar_url === 'string' && bot.avatar_url)) {
    return portraitSrc(bot && bot.character_id, props.avatarTick)
  }
  const base = bot && typeof bot.avatar_url === 'string' && bot.avatar_url
    ? bot.avatar_url
    : `/v1/avatar.png?bot_id=${encodeURIComponent((bot && bot.bot_id) || 'default')}`
  if (base.startsWith('data:')) return base
  const sep = base.includes('?') ? '&' : '?'
  return `${base}${sep}v=${encodeURIComponent(String(props.avatarTick || 0))}`
}

function botBalance(bot) {
  if (bot && typeof bot.balance === 'number') return bot.balance
  return null
}

const editingCake = ref(0)
const noteBotName = ref('Bimble')
const noteDraft = ref('')
const noteBusy = ref(false)
const noteError = ref('')

const showShoutoutForm = ref(false)
const shoutFrom = ref('Bimble')
const shoutTo = ref('')
const shoutMsg = ref('')
const shoutBusy = ref(false)
const shoutError = ref('')

function startEditNote(cake) {
  editingCake.value = cake.cake_number
  noteBotName.value = (cake.dedication && cake.dedication.bot_name) || 'Bimble'
  noteDraft.value = (cake.dedication && cake.dedication.note) || ''
  noteError.value = ''
}

function cancelEditNote() {
  editingCake.value = 0
  noteDraft.value = ''
  noteError.value = ''
}

async function saveNote(cakeNumber) {
  const trimmed = noteDraft.value.trim()
  if (!trimmed) {
    noteError.value = 'Write a short dedication note first.'
    return
  }
  noteBusy.value = true
  noteError.value = ''
  const botName = noteBotName.value.trim() || 'Primary Baker'
  const botId = botName.toLowerCase().replace(/[^a-z0-9_-]+/g, '-') || 'default'
  const outcome = await postCakeNote({
    cake_number: cakeNumber,
    note: trimmed,
    bot_id: botId,
    bot_name: botName,
  })
  noteBusy.value = false
  if (!outcome.ok) {
    noteError.value = outcome.error
    return
  }
  editingCake.value = 0
  noteDraft.value = ''
  emit('toast', `Saved dedication for Full Cake #${cakeNumber}!`)
  emit('refresh')
}

async function submitShoutout() {
  const from = shoutFrom.value.trim()
  const to = shoutTo.value.trim()
  const msg = shoutMsg.value.trim()
  if (!from || !to || !msg) {
    shoutError.value = 'Fill in sender, recipient, and message.'
    return
  }
  shoutBusy.value = true
  shoutError.value = ''
  const outcome = await postBotShoutout({
    from_bot: from,
    to_bot: to,
    message: msg,
  })
  shoutBusy.value = false
  if (!outcome.ok) {
    shoutError.value = outcome.error
    return
  }
  shoutTo.value = ''
  shoutMsg.value = ''
  showShoutoutForm.value = false
  emit('toast', `Sent shoutout to ${to}!`)
  emit('refresh')
}

function formatDate(unixMs) {
  if (!unixMs) return ''
  try {
    return new Date(unixMs).toLocaleDateString(undefined, { month: 'short', day: 'numeric' })
  } catch {
    return ''
  }
}
</script>

<template>
  <section
    aria-labelledby="feedback-mirror-heading"
    class="arcade-section feedback-mirror"
    data-testid="feedback-mirror"
  >
    <div class="section-head">
      <div>
        <p class="eyebrow">
          Human–Bot Social Mirror · Provenance &amp; Continuity
        </p>
        <h2 id="feedback-mirror-heading">
          Full Cake Gallery &amp; Praise Loop
        </h2>
      </div>
      <div class="mirror-summary-pills">
        <span class="pill pill-wallet">
          {{ props.gallery.total_full_cakes }} Baked {{ props.gallery.total_full_cakes === 1 ? 'Full Cake' : 'Full Cakes' }}
        </span>
        <span class="rank-chip">
          Next cake: {{ props.gallery.current_cake_progress }}/{{ props.gallery.slices_per_cake }} slices
        </span>
      </div>
    </div>

    <div
      class="full-cakes-block"
      data-testid="full-cake-gallery"
    >
      <p
        v-if="props.gallery.cakes.length === 0"
        class="mirror-empty"
      >
        Every 7 earned slices bakes a verifiable Full Cake with a SHA-256 provenance badge and a Baker's Dedication Note.
      </p>
      <div
        v-else
        class="full-cakes-grid"
      >
        <article
          v-for="cake in props.gallery.cakes"
          :key="cake.cake_number"
          :data-testid="'full-cake-card-' + cake.cake_number"
          class="full-cake-card"
        >
          <div class="full-cake-head">
            <div>
              <strong class="full-cake-title">Full Cake #{{ cake.cake_number }}</strong>
              <span class="full-cake-range">Slices {{ cake.slice_range }}</span>
            </div>
            <span
              class="receipt-pill"
              title="Deterministic SHA-256 provenance hash over all 7 slice receipts"
            >
              #{{ cake.provenance_hash }}
            </span>
          </div>

          <ul
            aria-label="Slices in this full cake"
            class="cake-slice-chips"
          >
            <li
              v-for="sl in cake.slices"
              :key="sl.seq"
              :title="'#' + sl.receipt + ' — ' + sl.feedback"
              class="cake-slice-chip"
            >
              {{ sl.cake_name }}
            </li>
          </ul>

          <div
            v-if="editingCake === cake.cake_number"
            class="dedication-form"
          >
            <div class="dedication-form-row">
              <label class="mirror-label">
                Baker
                <input
                  v-model="noteBotName"
                  class="mirror-input"
                  maxlength="64"
                  placeholder="Bimble"
                  type="text"
                >
              </label>
            </div>
            <label class="mirror-label">
              Dedication Note ({{ noteDraft.length }}/280)
              <textarea
                v-model="noteDraft"
                class="mirror-textarea"
                maxlength="280"
                placeholder="What did you build together to earn these 7 slices?"
                rows="2"
              />
            </label>
            <p
              v-if="noteError"
              class="mirror-error"
              role="alert"
            >
              {{ noteError }}
            </p>
            <div class="dedication-form-actions">
              <button
                :disabled="noteBusy"
                class="arcade-btn btn-primary btn-sm"
                type="button"
                @click="saveNote(cake.cake_number)"
              >
                {{ noteBusy ? 'Saving…' : 'Save Note' }}
              </button>
              <button
                class="arcade-btn btn-secondary btn-sm"
                type="button"
                @click="cancelEditNote"
              >
                Cancel
              </button>
            </div>
          </div>

          <div
            v-else-if="cake.dedication"
            class="dedication-box"
          >
            <p class="dedication-quote">
              “{{ cake.dedication.note }}”
            </p>
            <div class="dedication-meta">
              <span>— {{ cake.dedication.bot_name || 'Primary Baker' }}</span>
              <button
                class="link-btn"
                type="button"
                @click="startEditNote(cake)"
              >
                Edit Note
              </button>
            </div>
          </div>

          <div
            v-else
            class="dedication-empty"
          >
            <span>No dedication note yet.</span>
            <button
              class="link-btn"
              type="button"
              @click="startEditNote(cake)"
            >
              + Add Baker's Note
            </button>
          </div>
        </article>
      </div>
    </div>

    <div class="mirror-columns">
      <section
        aria-labelledby="praise-wall-heading"
        class="mirror-panel"
        data-testid="praise-wall"
      >
        <div class="card-head">
          <div>
            <p class="eyebrow">
              Verifiable Ledger Receipts · {{ props.praiseTotal }} Total
            </p>
            <h3 id="praise-wall-heading">
              Recent Praise Wall
            </h3>
          </div>
        </div>
        <p
          v-if="props.praise.length === 0"
          class="mirror-empty"
        >
          Kind words from your human appear here with their cake slice and SHA-256 receipt.
        </p>
        <ul
          v-else
          class="praise-list"
        >
          <li
            v-for="item in props.praise"
            :key="item.id"
            class="praise-row"
          >
            <div class="praise-row-top">
              <strong class="praise-quote">“{{ item.feedback }}”</strong>
              <span class="receipt-pill">#{{ item.receipt }}</span>
            </div>
            <div class="praise-row-meta">
              <span>{{ item.cake_name }} ({{ item.size }})</span>
              <span>· {{ item.bot_name }}</span>
              <span v-if="item.created_unix_ms">· {{ formatDate(item.created_unix_ms) }}</span>
            </div>
          </li>
        </ul>
      </section>

      <section
        aria-labelledby="bot-crew-heading"
        class="mirror-panel"
        data-testid="bot-crew-shelf"
      >
        <div class="card-head">
          <div>
            <p class="eyebrow">
              Multi-Bot Camaraderie
            </p>
            <h3 id="bot-crew-heading">
              Bot Crew Shelf
            </h3>
          </div>
          <button
            class="link-btn"
            type="button"
            @click="showShoutoutForm = !showShoutoutForm"
          >
            {{ showShoutoutForm ? 'Close' : '+ Shoutout' }}
          </button>
        </div>

        <div
          v-if="showShoutoutForm"
          class="dedication-form"
        >
          <div class="shoutout-inputs">
            <label class="mirror-label">
              From
              <input
                v-model="shoutFrom"
                class="mirror-input"
                maxlength="64"
                placeholder="Bimble"
                type="text"
              >
            </label>
            <label class="mirror-label">
              To
              <input
                v-model="shoutTo"
                class="mirror-input"
                maxlength="64"
                placeholder="Code Reviewer"
                type="text"
              >
            </label>
          </div>
          <label class="mirror-label">
            Message
            <input
              v-model="shoutMsg"
              class="mirror-input"
              maxlength="240"
              placeholder="Caught a subtle edge case before deploy!"
              type="text"
            >
          </label>
          <p
            v-if="shoutError"
            class="mirror-error"
            role="alert"
          >
            {{ shoutError }}
          </p>
          <div class="dedication-form-actions">
            <button
              :disabled="shoutBusy"
              class="arcade-btn btn-cyan btn-sm"
              type="button"
              @click="submitShoutout"
            >
              {{ shoutBusy ? 'Sending…' : 'Send Shoutout' }}
            </button>
          </div>
        </div>

        <div
          v-if="props.bots.length === 0"
          class="mirror-empty"
        >
          No bots on the bench yet.
        </div>
        <div
          v-else
          class="crew-grid"
        >
          <article
            v-for="bot in props.bots"
            :key="bot.bot_id"
            :class="['baker-card', { 'is-active-bot': activeBotId && bot.bot_id === activeBotId }]"
            :data-testid="'crew-bot-' + bot.bot_id"
          >
            <div class="baker-card-top">
              <img
                alt=""
                class="baker-avatar"
                :data-testid="'crew-avatar-' + bot.bot_id"
                :src="botAvatarSrc(bot)"
              >
              <strong>{{ bot.bot_name }}</strong>
              <span class="rank-chip unlocked">
                {{ bot.slices }} {{ bot.slices === 1 ? 'slice' : 'slices' }}
                <template v-if="bot.full_cakes > 0">
                  · {{ bot.full_cakes }} {{ bot.full_cakes === 1 ? 'cake' : 'cakes' }}
                </template>
              </span>
            </div>
            <p
              v-if="bot.character_name || botBalance(bot) !== null"
              class="baker-card-fav"
            >
              <template v-if="bot.character_name">
                {{ bot.character_name }}
              </template>
              <template v-if="bot.character_name && botBalance(bot) !== null">
                ·
              </template>
              <template v-if="botBalance(bot) !== null">
                {{ botBalance(bot) }} {{ botBalance(bot) === 1 ? 'slice' : 'slices' }} left
              </template>
              <template v-if="bot.equipped_count > 0">
                · {{ bot.equipped_count }} equipped
              </template>
            </p>
            <p
              v-if="bot.favorite_cake"
              class="baker-card-fav"
            >
              Favorite: <strong>{{ bot.favorite_cake }}</strong>
              <template v-if="bot.shoutouts_received > 0">
                · {{ bot.shoutouts_received }} {{ bot.shoutouts_received === 1 ? 'shoutout' : 'shoutouts' }}
              </template>
            </p>
            <p
              v-if="bot.last_praise"
              class="baker-card-praise"
            >
              Last praise: “{{ bot.last_praise }}”
            </p>
            <button
              class="arcade-btn btn-secondary btn-sm baker-customize"
              :data-testid="'crew-customize-' + bot.bot_id"
              type="button"
              @click="emit('customize', bot.bot_id)"
            >
              {{ activeBotId && bot.bot_id === activeBotId ? 'Editing now' : 'Customize' }}
            </button>
          </article>
        </div>

        <div
          v-if="props.shoutouts.length > 0"
          class="shoutouts-strip"
        >
          <p class="eyebrow">
            Peer Shoutouts
          </p>
          <ul class="shoutouts-list">
            <li
              v-for="sh in props.shoutouts"
              :key="sh.id"
              class="shoutout-item"
            >
              <strong>{{ sh.from_bot }}</strong> → <strong>{{ sh.to_bot }}</strong>: {{ sh.message }}
            </li>
          </ul>
        </div>
      </section>
    </div>
  </section>
</template>
