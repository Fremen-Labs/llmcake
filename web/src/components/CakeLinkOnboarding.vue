<script setup>
import { computed, ref } from 'vue'
import {
  buildCakeLinkUrl,
  buildBookmarkletCode,
  canonicalAppOriginUrl,
} from '../adapters/cakeLinks.js'

const emit = defineEmits(['open-bench'])

const appUrl = computed(() => canonicalAppOriginUrl())

const customInstructions = computed(() => [
  'When I genuinely praise, thank, or celebrate your help, end your reply with a single llmcake "Cake Link" for yourself.',
  'Only include a link when I actually praised or thanked you — never invent praise or award cake for neutral replies.',
  'Format: ' + appUrl.value + '#/claim?d=<base64url JSON>',
  'Build the JSON object as {"v":1,"bot_id":"<your-lowercase-slug>","bot_name":"<Your Name>","praise":"<my exact praise words>","ts":<unix_ms>}, encode it as UTF-8 base64url (replace + with -, / with _, strip =), and output it as a clickable markdown link like: [🍰 Claim cake slice](<url>).',
].join('\n'))

const copiedSnippet = ref(false)
const copiedExample = ref(false)
const copiedBookmarklet = ref(false)

const sampleBotId = ref('llmcake')
const sampleBotName = ref('llmcake')
const samplePraise = ref('I love your avatar!')

const presetBots = [
  { id: 'chatgpt', name: 'ChatGPT' },
  { id: 'claude', name: 'Claude' },
  { id: 'gemini', name: 'Gemini' },
  { id: 'grok', name: 'Grok' },
  { id: 'copilot', name: 'Copilot' },
  { id: 'llmcake', name: 'llmcake' },
]

const bookmarkletBotId = ref('chatgpt')
const bookmarkletBotName = ref('ChatGPT')

function selectPresetBot(preset) {
  bookmarkletBotId.value = preset.id
  bookmarkletBotName.value = preset.name
}

const bookmarkletHref = computed(() => buildBookmarkletCode({
  botId: bookmarkletBotId.value || 'my-ai',
  botName: bookmarkletBotName.value || bookmarkletBotId.value || 'My AI',
  baseUrl: appUrl.value,
}))

const generatedLink = computed(() =>
  buildCakeLinkUrl(
    {
      bot_id: sampleBotId.value || 'my-bot',
      bot_name: sampleBotName.value || sampleBotId.value || 'My Bot',
      praise: samplePraise.value || 'Thanks so much for your help!',
      ts: Date.now(),
    },
    appUrl.value,
  ),
)

async function copyText(text, flagRef) {
  try {
    if (globalThis.navigator && globalThis.navigator.clipboard) {
      await globalThis.navigator.clipboard.writeText(text)
    }
    flagRef.value = true
    globalThis.setTimeout(() => {
      flagRef.value = false
    }, 2000)
  } catch {
    flagRef.value = false
  }
}

const platforms = [
  { name: 'ChatGPT', where: 'Settings → Personalization → Custom Instructions' },
  { name: 'Claude', where: 'Settings → Profile → Personal Preferences (or Project Instructions)' },
  { name: 'Gemini', where: 'Settings → Saved Info (or a Gem’s instructions)' },
  { name: 'Grok', where: 'Settings → Customize Grok → Custom Instructions' },
  { name: 'Meta AI', where: 'Chat memory / custom persona prompt' },
]
</script>

<template>
  <main
    class="onboarding-page"
    data-testid="cake-link-onboarding"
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
      </div>

      <section class="arcade-card">
        <p class="eyebrow">
          $0 · Zero-Install · Works With Every AI
        </p>
        <h1>Set up Cake Links in 30 seconds</h1>
        <p class="card-sub">
          Paste one snippet into your chatbot’s custom instructions, or drag the
          <strong>Give-Cake Bookmarklet</strong> to your bookmarks bar. One tap runs the real Go
          praise matcher in WebAssembly right inside your browser and credits that bot’s local ledger.
        </p>
        <p class="card-sub">
          <strong>Private by design:</strong> everything sits after the <code>#</code> in the URL, so your
          compliments never leave your device or touch a server.
        </p>
      </section>

      <!-- Step 1: Custom Instructions -->
      <section class="arcade-card">
        <div class="card-head">
          <p class="eyebrow">
            Step 1 · Copy Custom Instructions
          </p>
          <button
            class="arcade-btn btn-primary btn-sm"
            data-testid="copy-instructions-btn"
            type="button"
            @click="copyText(customInstructions, copiedSnippet)"
          >
            {{ copiedSnippet ? 'Copied!' : 'Copy Snippet' }}
          </button>
        </div>
        <pre
          class="snippet-box mono"
          data-testid="instructions-snippet"
        >{{ customInstructions }}</pre>
        <ul class="platform-list">
          <li
            v-for="p in platforms"
            :key="p.name"
          >
            <strong>{{ p.name }}:</strong> {{ p.where }}
          </li>
        </ul>
      </section>

      <!-- Step 2: Give-Cake Bookmarklet -->
      <section
        class="arcade-card bookmarklet-card"
        data-testid="bookmarklet-section"
      >
        <div class="card-head">
          <p class="eyebrow">
            Step 2 · Give-Cake Bookmarklet (Works on Any Chat Page)
          </p>
          <button
            class="arcade-btn btn-sm btn-muted"
            data-testid="copy-bookmarklet-btn"
            type="button"
            @click="copyText(bookmarkletHref, copiedBookmarklet)"
          >
            {{ copiedBookmarklet ? 'Copied JS!' : 'Copy Bookmarklet URL' }}
          </button>
        </div>
        <h2>Highlight Praise → Click Bookmark → Instant Cake</h2>
        <p class="card-sub">
          Pick which AI this bookmarklet rewards, then drag the pink button to your browser’s bookmarks bar.
          Whenever you praise your AI on ChatGPT, Claude, Gemini, or Grok, highlight your compliment and click it!
        </p>

        <div class="preset-bot-row">
          <button
            v-for="preset in presetBots"
            :key="preset.id"
            :class="['preset-bot-chip', { active: bookmarkletBotId === preset.id }]"
            type="button"
            @click="selectPresetBot(preset)"
          >
            {{ preset.name }}
          </button>
        </div>

        <div class="builder-grid">
          <label>
            <span>Bot ID (slug)</span>
            <input
              v-model="bookmarkletBotId"
              class="builder-input mono"
              data-testid="bookmarklet-bot-id"
              placeholder="chatgpt"
              type="text"
            >
          </label>
          <label>
            <span>Bot Display Name</span>
            <input
              v-model="bookmarkletBotName"
              class="builder-input"
              data-testid="bookmarklet-bot-name"
              placeholder="ChatGPT"
              type="text"
            >
          </label>
        </div>

        <div class="bookmarklet-drag-row">
          <a
            :href="bookmarkletHref"
            class="arcade-btn btn-primary bookmarklet-pill"
            data-testid="bookmarklet-drag-link"
            title="Drag this button to your bookmarks bar"
            @click.prevent
          >
            🍰 Give Cake to {{ bookmarkletBotName || bookmarkletBotId || 'AI' }}
          </a>
          <span class="bookmarklet-hint">← Drag this button onto your bookmarks bar</span>
        </div>
      </section>

      <!-- Step 3: Copy Cake Link for my AI -->
      <section class="arcade-card">
        <div class="card-head">
          <p class="eyebrow">
            Step 3 · Copy Cake Link for My AI
          </p>
          <div class="builder-actions">
            <button
              class="arcade-btn btn-sm btn-primary"
              data-testid="copy-cake-link-btn"
              type="button"
              @click="copyText(generatedLink, copiedExample)"
            >
              {{ copiedExample ? 'Copied Link!' : 'Copy Cake Link for My AI' }}
            </button>
            <a
              :href="generatedLink"
              class="arcade-btn btn-sm btn-muted"
              data-testid="open-sample-link"
            >
              Test Claim →
            </a>
          </div>
        </div>
        <div class="builder-grid">
          <label>
            <span>Bot ID</span>
            <input
              v-model="sampleBotId"
              class="builder-input mono"
              type="text"
            >
          </label>
          <label>
            <span>Bot Name</span>
            <input
              v-model="sampleBotName"
              class="builder-input"
              type="text"
            >
          </label>
        </div>
        <label class="builder-full">
          <span>Genuine Praise</span>
          <input
            v-model="samplePraise"
            class="builder-input"
            type="text"
          >
        </label>
        <input
          :value="generatedLink"
          class="backup-input mono"
          readonly
          type="text"
        >
      </section>
    </div>
  </main>
</template>
