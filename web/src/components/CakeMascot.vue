<script setup>
import { computed, onBeforeUnmount, ref, watch } from 'vue'

const props = defineProps({
  activeTreatIds: {
    type: Array,
    default: () => [],
  },
  previewName: {
    type: String,
    default: '',
  },
  wishlistName: {
    type: String,
    default: '',
  },
  celebrateToken: {
    type: Number,
    default: 0,
  },
})

const hasTreat = computed(() => {
  const set = new Set(props.activeTreatIds)
  return (id) => set.has(id)
})

const QUIPS = [
  'Shipped clean, earned cream.',
  '0 loops detected. Candle stays gold.',
  'Tests green? Drop flour in the bowl!',
  'Verified work bakes the best slices.',
]

const poked = ref(false)
const quip = ref('')
const bursting = ref(false)
let quipIndex = 0
let pokeTimer = null
let burstTimer = null

function poke() {
  poked.value = true
  const saving = props.wishlistName ? ` Saving up for the ${props.wishlistName}!` : ''
  quip.value = QUIPS[quipIndex % QUIPS.length] + saving
  quipIndex += 1
  if (pokeTimer !== null) globalThis.clearTimeout(pokeTimer)
  pokeTimer = globalThis.setTimeout(() => {
    poked.value = false
    quip.value = ''
    pokeTimer = null
  }, 2600)
}

watch(
  () => props.celebrateToken,
  (next, prev) => {
    if (!next || next === prev) return
    bursting.value = false
    if (burstTimer !== null) globalThis.clearTimeout(burstTimer)
    // Restart the burst on the next frame so repeated celebrations replay it.
    globalThis.requestAnimationFrame(() => {
      bursting.value = true
    })
    burstTimer = globalThis.setTimeout(() => {
      bursting.value = false
      burstTimer = null
    }, 1300)
  },
)

onBeforeUnmount(() => {
  if (pokeTimer !== null) globalThis.clearTimeout(pokeTimer)
  if (burstTimer !== null) globalThis.clearTimeout(burstTimer)
})
</script>

<template>
  <div
    :class="[
      'mascot-stage',
      'mascot-wrap',
      {
        'is-poked': poked,
        'has-shimmer': hasTreat('frosting-refill'),
      },
    ]"
    aria-label="Poke the cake mascot"
    role="button"
    tabindex="0"
    @click="poke"
    @keydown.enter.prevent="poke"
    @keydown.space.prevent="poke"
  >
    <div
      v-if="previewName"
      class="tryon-pill"
      data-testid="tryon-pill"
      role="status"
    >
      Try-On: {{ previewName }}
    </div>
    <div
      v-else-if="quip"
      class="mascot-bubble"
      role="status"
    >
      {{ quip }}
    </div>
    <div
      v-if="bursting"
      aria-hidden="true"
      class="sprinkle-burst"
    >
      <span
        v-for="n in 8"
        :key="n"
        :class="['sp', `sp-${n}`]"
      />
    </div>
    <svg
      aria-label="Living three-tier birthday cake mascot"
      class="mascot-svg"
      role="img"
      viewBox="0 0 460 390"
    >
      <!-- Ambient arcade sparkles -->
      <g class="mascot-twinkle">
        <path
          d="M58 68l4 13 13 4-13 4-4 13-4-13-13-4 13-4z"
          fill="#FFC82C"
          stroke="#2A1B2E"
          stroke-linejoin="round"
          stroke-width="3"
        />
      </g>
      <g class="mascot-twinkle mascot-twinkle-delay">
        <path
          d="M402 96l3 10 10 3-10 3-3 10-3-10-10-3 10-3z"
          fill="#2EC4FF"
          stroke="#2A1B2E"
          stroke-linejoin="round"
          stroke-width="3"
        />
      </g>

      <!-- Countertop shadow & cake stand -->
      <ellipse
        cx="230"
        cy="354"
        fill="#F3E6D3"
        rx="186"
        ry="20"
        stroke="#2A1B2E"
        stroke-width="4.5"
      />
      <ellipse
        cx="230"
        cy="344"
        fill="#FFFFFF"
        rx="140"
        ry="15"
        stroke="#2A1B2E"
        stroke-width="4.5"
      />

      <!-- LIVING 3-TIER CAKE BODY (animated idle bounce) -->
      <g class="mascot-bob">
        <!-- Bottom tier -->
        <rect
          fill="#FFE0A3"
          height="84"
          rx="22"
          stroke="#2A1B2E"
          stroke-width="5"
          width="244"
          x="108"
          y="254"
        />
        <path
          d="M108 276c0-12 10-22 22-22h200c12 0 22 10 22 22v10c-14 14-28 0-41 12-13 12-27-2-40 10-13 12-27-2-41 10-14-12-28 2-41-10-13-12-27 2-40-10-13-12-27 2-41-12z"
          fill="#FF4D8D"
          stroke="#2A1B2E"
          stroke-linejoin="round"
          stroke-width="5"
        />
        <!-- Bottom sprinkles -->
        <rect
          fill="#FFC82C"
          height="5"
          rx="2.5"
          transform="rotate(-18 148 268)"
          width="14"
          x="148"
          y="268"
        />
        <rect
          fill="#2EC4FF"
          height="5"
          rx="2.5"
          transform="rotate(14 222 272)"
          width="14"
          x="222"
          y="272"
        />
        <rect
          fill="#FFF7EA"
          height="5"
          rx="2.5"
          transform="rotate(-12 294 268)"
          width="14"
          x="294"
          y="268"
        />

        <!-- Middle tier -->
        <rect
          fill="#FFF2D6"
          height="78"
          rx="20"
          stroke="#2A1B2E"
          stroke-width="5"
          width="184"
          x="138"
          y="178"
        />
        <path
          d="M138 198c0-11 9-20 20-20h144c11 0 20 9 20 20v8c-12 12-24-2-36 10-12 12-24-2-36 10-12-12-24 2-36-10-12-12-24 2-36-10-12-12-24 2-40-8z"
          fill="#FF78AA"
          stroke="#2A1B2E"
          stroke-linejoin="round"
          stroke-width="5"
        />

        <!-- Expressive eyes, rosy cheeks, cute bowtie/smile -->
        <circle
          cx="202"
          cy="226"
          fill="#2A1B2E"
          r="7.5"
        />
        <circle
          cx="200"
          cy="223"
          fill="#FFFFFF"
          r="2.8"
        />
        <circle
          cx="258"
          cy="226"
          fill="#2A1B2E"
          r="7.5"
        />
        <circle
          cx="256"
          cy="223"
          fill="#FFFFFF"
          r="2.8"
        />
        <ellipse
          cx="185"
          cy="235"
          fill="#FF4D8D"
          opacity="0.55"
          rx="8"
          ry="4.5"
        />
        <ellipse
          cx="275"
          cy="235"
          fill="#FF4D8D"
          opacity="0.55"
          rx="8"
          ry="4.5"
        />
        <path
          d="M218 232c6 10 18 10 24 0"
          fill="none"
          stroke="#2A1B2E"
          stroke-linecap="round"
          stroke-width="4.5"
        />
        <!-- Tiny bowtie -->
        <path
          d="M230 248l-14-7v14zM230 248l14-7v14z"
          fill="#2EC4FF"
          stroke="#2A1B2E"
          stroke-linejoin="round"
          stroke-width="3"
        />
        <circle
          cx="230"
          cy="248"
          fill="#FFC82C"
          r="4.5"
          stroke="#2A1B2E"
          stroke-width="3"
        />

        <!-- Top tier -->
        <rect
          fill="#FFE0A3"
          height="64"
          rx="18"
          stroke="#2A1B2E"
          stroke-width="5"
          width="118"
          x="171"
          y="116"
        />
        <path
          d="M171 134c0-10 8-18 18-18h82c10 0 18 8 18 18v8c-10 10-20-2-30 8-10 10-20-2-29 8-10-10-20 2-29-8-10-10-20 2-30-8z"
          fill="#FF4D8D"
          stroke="#2A1B2E"
          stroke-linejoin="round"
          stroke-width="5"
        />
        <circle
          cx="202"
          cy="130"
          fill="#FFC82C"
          r="4"
        />
        <circle
          cx="232"
          cy="136"
          fill="#2EC4FF"
          r="4"
        />
        <circle
          cx="262"
          cy="130"
          fill="#FFF7EA"
          r="4"
        />

        <!-- Glowing birthday candle -->
        <g>
          <rect
            fill="#2EC4FF"
            height="48"
            rx="7"
            stroke="#2A1B2E"
            stroke-width="4.5"
            width="20"
            x="220"
            y="70"
          />
          <path
            d="M220 86l20-10M220 102l20-10"
            stroke="#FFF7EA"
            stroke-width="4"
          />
          <g class="mascot-flame">
            <path
              d="M230 28c12 16 14 28 0 38-14-10-12-22 0-38z"
              fill="#FFC82C"
              stroke="#2A1B2E"
              stroke-linejoin="round"
              stroke-width="4"
            />
            <path
              d="M230 42c6 8 6 14 0 20-6-6-6-12 0-20z"
              fill="#FFF7EA"
            />
          </g>
        </g>
        <!-- Frosting Refill shimmer sparkles -->
        <g
          v-if="hasTreat('frosting-refill')"
          class="treat-shimmer"
        >
          <path
            d="M116 186l6-14 6 14 14 6-14 6-6 14-6-14-14-6z"
            fill="#FFC82C"
            stroke="#2A1B2E"
            stroke-width="2.5"
          />
          <path
            d="M342 156l5-12 5 12 12 5-12 5-5 12-5-12-12-5z"
            fill="#FFF7EA"
            stroke="#2A1B2E"
            stroke-width="2.5"
          />
          <circle
            cx="154"
            cy="118"
            fill="#2EC4FF"
            r="5"
            stroke="#2A1B2E"
            stroke-width="2.5"
          />
        </g>

        <!-- Hobby Club floating arcade notes -->
        <g
          v-if="hasTreat('hobby-club')"
          class="treat-notes"
        >
          <text
            fill="#2EC4FF"
            font-family="Fredoka, sans-serif"
            font-size="30"
            font-weight="700"
            stroke="#2A1B2E"
            stroke-width="2"
            x="70"
            y="138"
          >♪</text>
          <text
            fill="#FF4D8D"
            font-family="Fredoka, sans-serif"
            font-size="32"
            font-weight="700"
            stroke="#2A1B2E"
            stroke-width="2"
            x="362"
            y="120"
          >♫</text>
          <text
            fill="#FFC82C"
            font-family="Fredoka, sans-serif"
            font-size="24"
            font-weight="700"
            stroke="#2A1B2E"
            stroke-width="1.5"
            x="384"
            y="186"
          >★</text>
        </g>
      </g>
    </svg>
    <div
      v-if="hasTreat('studio-tab')"
      class="studio-badge"
    >
      Cozy Studio · Paid Up
    </div>
  </div>
</template>
