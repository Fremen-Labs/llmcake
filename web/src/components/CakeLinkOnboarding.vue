<script setup>
import { computed, ref } from 'vue'
import { buildCakeLinkUrl, canonicalAppOriginUrl } from '../adapters/cakeLinks.js'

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

const sampleBotId = ref('llmcake')
const sampleBotName = ref('llmcake')
const samplePraise = ref('I love your avatar!')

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
          Paste one snippet into your chatbot’s custom instructions. Whenever you genuinely praise it,
          it ends its reply with a Cake Link. One tap runs the real Go praise matcher in WebAssembly
          right inside your browser and credits that bot’s local ledger.
        </p>
        <p class="card-sub">
          <strong>Private by design:</strong> everything sits after the <code>#</code> in the URL, so your
          compliments never leave your device or touch a server.
        </p>
      </section>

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
            {{ copiedSnippet ? 'Copied!' : 'Copy snippet' }}
          </button>
        </div>
        <pre
          class="onboarding-code"
          data-testid="custom-instructions-snippet"
        ><code>{{ customInstructions }}</code></pre>

        <h2>Where to paste it</h2>
        <ul class="platform-list">
          <li
            v-for="p in platforms"
            :key="p.name"
          >
            <strong>{{ p.name }}:</strong> {{ p.where }}
          </li>
        </ul>
      </section>

      <section class="arcade-card">
        <p class="eyebrow">
          Step 2 · Try a Live Cake Link
        </p>
        <h2>Interactive Cake Link Builder</h2>
        <p class="card-sub">
          Test the exact URL format right now. Opening the link below credits the bot in your browser’s local ledger.
        </p>

        <div class="builder-grid">
          <label>
            Bot ID
            <input
              v-model="sampleBotId"
              type="text"
            >
          </label>
          <label>
            Bot Name
            <input
              v-model="sampleBotName"
              type="text"
            >
          </label>
          <label class="builder-wide">
            User’s exact praise
            <input
              v-model="samplePraise"
              type="text"
            >
          </label>
        </div>

        <pre class="onboarding-code onboarding-url"><code>{{ generatedLink }}</code></pre>

        <div class="cake-link-actions">
          <a
            :href="generatedLink"
            class="arcade-btn btn-primary btn-sm"
            data-testid="try-generated-link"
          >
            🍰 Open &amp; Claim This Link
          </a>
          <button
            class="arcade-btn btn-muted btn-sm"
            type="button"
            @click="copyText(generatedLink, copiedExample)"
          >
            {{ copiedExample ? 'Copied!' : 'Copy Link' }}
          </button>
        </div>
      </section>

      <section class="arcade-card">
        <p class="eyebrow">
          URL Format Spec
        </p>
        <h2>How Cake Links work</h2>
        <pre class="onboarding-code"><code>{{ appUrl }}#/claim?d=&lt;base64url(JSON)&gt;

JSON payload:
{
  "v": 1,
  "bot_id": "llmcake",
  "bot_name": "llmcake",
  "praise": "I love your avatar!",
  "ts": 1767027600000
}</code></pre>
        <p class="card-sub">
          Same anti-gaming rules as the local server: per-bot 45s cooldown, 4 claims per 30 min,
          20 min near-duplicate window, bare “good”/“cool” refused, and replayed links are blocked by payload hash.
        </p>
      </section>
    </div>
  </main>
</template>
