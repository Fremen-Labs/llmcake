<script setup>
import { computed, onBeforeUnmount, ref, watch } from 'vue'

const props = defineProps({
  equippedIds: {
    type: Array,
    default: () => [],
  },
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

const has = computed(() => {
  const set = new Set(props.equippedIds)
  return (id) => set.has(id)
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
      aria-label="Living three-tier birthday cake mascot wearing equipped wardrobe items"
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

      <!-- HOBBIES LAYER (Left side of counter) -->
      <g v-if="has('skateboard')">
        <g transform="translate(22 252) rotate(-14)">
          <rect
            fill="#2EC4FF"
            height="18"
            rx="9"
            stroke="#2A1B2E"
            stroke-width="4"
            width="86"
            x="0"
            y="44"
          />
          <path
            d="M12 44h62c0 6-8 6-12 2-6 6-14 6-20 0-6 6-14 6-20 0-4 4-10 4-10-2z"
            fill="#FF4D8D"
            stroke="#2A1B2E"
            stroke-width="2.5"
          />
          <circle
            cx="20"
            cy="67"
            fill="#FFC82C"
            r="8"
            stroke="#2A1B2E"
            stroke-width="3.5"
          />
          <circle
            cx="66"
            cy="67"
            fill="#FFC82C"
            r="8"
            stroke="#2A1B2E"
            stroke-width="3.5"
          />
        </g>
      </g>

      <g v-if="has('bonsai-kit')">
        <rect
          fill="#2EC4FF"
          height="20"
          rx="6"
          stroke="#2A1B2E"
          stroke-width="4"
          width="66"
          x="24"
          y="324"
        />
        <path
          d="M56 324c-2-18 8-28 2-46"
          fill="none"
          stroke="#6B4423"
          stroke-linecap="round"
          stroke-width="9"
        />
        <path
          d="M56 324c-2-18 8-28 2-46"
          fill="none"
          stroke="#2A1B2E"
          stroke-linecap="round"
          stroke-width="3"
        />
        <ellipse
          cx="44"
          cy="280"
          fill="#2ECC71"
          rx="22"
          ry="13"
          stroke="#2A1B2E"
          stroke-width="4"
        />
        <ellipse
          cx="68"
          cy="266"
          fill="#3AE374"
          rx="20"
          ry="12"
          stroke="#2A1B2E"
          stroke-width="4"
        />
      </g>

      <g v-if="has('electric-guitar')">
        <g transform="translate(26 176) rotate(-10)">
          <rect
            fill="#FFC82C"
            height="72"
            rx="4"
            stroke="#2A1B2E"
            stroke-width="4"
            width="12"
            x="30"
            y="16"
          />
          <rect
            fill="#2A1B2E"
            height="18"
            rx="5"
            width="24"
            x="24"
            y="4"
          />
          <path
            d="M14 96c0-18 14-24 22-24s22 6 22 24c10 10 10 38-8 46-12 6-16 2-28 0-18-4-18-32-8-46z"
            fill="#FF4D8D"
            stroke="#2A1B2E"
            stroke-linejoin="round"
            stroke-width="4"
          />
          <rect
            fill="#FFF7EA"
            height="14"
            rx="3"
            stroke="#2A1B2E"
            stroke-width="2.5"
            width="18"
            x="27"
            y="102"
          />
          <circle
            cx="48"
            cy="126"
            fill="#FFC82C"
            r="4"
            stroke="#2A1B2E"
            stroke-width="2"
          />
        </g>
      </g>

      <!-- DESK OBJECTS LAYER (Right side of counter) -->
      <g v-if="has('desk-plant')">
        <path
          d="M366 306h48l-6 38h-36z"
          fill="#FF8A5B"
          stroke="#2A1B2E"
          stroke-linejoin="round"
          stroke-width="4"
        />
        <rect
          fill="#FF9F7A"
          height="10"
          rx="4"
          stroke="#2A1B2E"
          stroke-width="3.5"
          width="54"
          x="363"
          y="300"
        />
        <path
          d="M390 300c-2-24-22-34-26-18-4 12 12 20 26 18z"
          fill="#2ECC71"
          stroke="#2A1B2E"
          stroke-linejoin="round"
          stroke-width="3.5"
        />
        <path
          d="M390 300c2-28 24-38 28-20 4 14-14 22-28 20z"
          fill="#3AE374"
          stroke="#2A1B2E"
          stroke-linejoin="round"
          stroke-width="3.5"
        />
      </g>

      <g v-if="has('golden-whisk')">
        <rect
          fill="#2A1B2E"
          height="14"
          rx="4"
          width="48"
          x="366"
          y="330"
        />
        <rect
          fill="#FFC82C"
          height="42"
          rx="6"
          stroke="#2A1B2E"
          stroke-width="4"
          width="14"
          x="383"
          y="288"
        />
        <ellipse
          cx="390"
          cy="260"
          fill="none"
          rx="20"
          ry="30"
          stroke="#FFC82C"
          stroke-width="7"
        />
        <ellipse
          cx="390"
          cy="260"
          fill="none"
          rx="20"
          ry="30"
          stroke="#2A1B2E"
          stroke-width="3.5"
        />
        <ellipse
          cx="390"
          cy="260"
          fill="none"
          rx="10"
          ry="30"
          stroke="#2A1B2E"
          stroke-width="3"
        />
      </g>

      <g v-if="has('arcade-cabinet')">
        <path
          d="M358 242h70v102h-70z"
          fill="#FF4D8D"
          stroke="#2A1B2E"
          stroke-linejoin="round"
          stroke-width="4"
        />
        <rect
          fill="#FFC82C"
          height="16"
          rx="4"
          stroke="#2A1B2E"
          stroke-width="3.5"
          width="62"
          x="362"
          y="246"
        />
        <rect
          fill="#2EC4FF"
          height="36"
          rx="5"
          stroke="#2A1B2E"
          stroke-width="3.5"
          width="54"
          x="366"
          y="268"
        />
        <circle
          cx="380"
          cy="318"
          fill="#FFC82C"
          r="5"
          stroke="#2A1B2E"
          stroke-width="2.5"
        />
        <circle
          cx="402"
          cy="318"
          fill="#FFF7EA"
          r="4"
          stroke="#2A1B2E"
          stroke-width="2.5"
        />
        <circle
          cx="414"
          cy="318"
          fill="#2EC4FF"
          r="4"
          stroke="#2A1B2E"
          stroke-width="2.5"
        />
      </g>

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

        <!-- PANTS & SKIRTS LAYER (around bottom tier) -->
        <g v-if="has('cargo-pants')">
          <path
            d="M108 292h244v32c0 10-8 16-18 16H246l-16-22-16 22H126c-10 0-18-6-18-16z"
            fill="#8D9E6E"
            stroke="#2A1B2E"
            stroke-linejoin="round"
            stroke-width="4.5"
          />
          <rect
            fill="#738457"
            height="22"
            rx="4"
            stroke="#2A1B2E"
            stroke-width="3.5"
            width="34"
            x="124"
            y="304"
          />
          <rect
            fill="#738457"
            height="22"
            rx="4"
            stroke="#2A1B2E"
            stroke-width="3.5"
            width="34"
            x="302"
            y="304"
          />
          <line
            stroke="#2A1B2E"
            stroke-width="3.5"
            x1="108"
            x2="352"
            y1="296"
            y2="296"
          />
        </g>

        <g v-if="has('pleated-skirt')">
          <path
            d="M104 290h252l10 46H94z"
            fill="#FF4D8D"
            stroke="#2A1B2E"
            stroke-linejoin="round"
            stroke-width="4.5"
          />
          <path
            d="M138 290l-4 46M178 290l-2 46M230 290v46M282 290l2 46M322 290l4 46"
            stroke="#2A1B2E"
            stroke-width="3.5"
          />
          <rect
            fill="#FFF7EA"
            height="10"
            stroke="#2A1B2E"
            stroke-width="3"
            width="256"
            x="102"
            y="314"
          />
          <rect
            fill="#2EC4FF"
            height="10"
            stroke="#2A1B2E"
            stroke-width="3"
            width="36"
            x="140"
            y="314"
          />
          <rect
            fill="#2EC4FF"
            height="10"
            stroke="#2A1B2E"
            stroke-width="3"
            width="36"
            x="232"
            y="314"
          />
          <rect
            fill="#FFC82C"
            height="10"
            stroke="#2A1B2E"
            stroke-width="3"
            width="36"
            x="284"
            y="314"
          />
        </g>

        <g v-if="has('cozy-joggers')">
          <path
            d="M108 292h244v32c0 10-8 16-18 16H246l-16-18-16 18H126c-10 0-18-6-18-16z"
            fill="#2EC4FF"
            stroke="#2A1B2E"
            stroke-linejoin="round"
            stroke-width="4.5"
          />
          <path
            d="M222 292c-2 14-8 20-12 24M238 292c2 14 8 20 12 24"
            fill="none"
            stroke="#FFF7EA"
            stroke-linecap="round"
            stroke-width="4"
          />
          <rect
            fill="#FFF7EA"
            height="10"
            rx="4"
            stroke="#2A1B2E"
            stroke-width="3"
            width="82"
            x="124"
            y="330"
          />
          <rect
            fill="#FFF7EA"
            height="10"
            rx="4"
            stroke="#2A1B2E"
            stroke-width="3"
            width="82"
            x="254"
            y="330"
          />
        </g>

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

        <!-- OUTFITS LAYER (Middle tier overlays: apron or strawberry bomber) -->
        <g v-if="has('cozy-apron')">
          <path
            d="M174 236h112v68c0 10-14 16-56 16s-56-6-56-16z"
            fill="#FFF7EA"
            stroke="#2A1B2E"
            stroke-linejoin="round"
            stroke-width="4.5"
          />
          <rect
            fill="#FFC82C"
            height="20"
            rx="6"
            stroke="#2A1B2E"
            stroke-width="3.5"
            width="48"
            x="206"
            y="268"
          />
        </g>

        <g v-if="has('strawberry-bomber')">
          <path
            d="M134 226h192v56c0 10-8 16-18 16H152c-10 0-18-6-18-16z"
            fill="#FF4D8D"
            stroke="#2A1B2E"
            stroke-linejoin="round"
            stroke-width="4.5"
          />
          <rect
            fill="#FFF7EA"
            height="58"
            rx="8"
            stroke="#2A1B2E"
            stroke-width="3.5"
            width="24"
            x="138"
            y="230"
          />
          <rect
            fill="#FFF7EA"
            height="58"
            rx="8"
            stroke="#2A1B2E"
            stroke-width="3.5"
            width="24"
            x="298"
            y="230"
          />
          <line
            stroke="#2A1B2E"
            stroke-width="4"
            x1="230"
            x2="230"
            y1="228"
            y2="298"
          />
          <path
            d="M266 250l4 9 9 2-7 6 2 9-8-5-8 5 2-9-7-6 9-2z"
            fill="#FFC82C"
            stroke="#2A1B2E"
            stroke-linejoin="round"
            stroke-width="2.5"
          />
        </g>

        <!-- TATTOOS LAYER (Inked on frosting tier) -->
        <g v-if="has('sparkle-tattoo')">
          <path
            d="M164 218l3 9 9 3-9 3-3 9-3-9-9-3 9-3z"
            fill="#FFC82C"
            stroke="#2A1B2E"
            stroke-linejoin="round"
            stroke-width="2.5"
          />
          <circle
            cx="180"
            cy="214"
            fill="#2EC4FF"
            r="3"
          />
        </g>

        <g v-if="has('pixel-heart-tattoo')">
          <path
            d="M286 226l-10-10c-4-4-2-12 5-12 3 0 5 2 5 4 0-2 2-4 5-4 7 0 9 8 5 12z"
            fill="#FF4D8D"
            stroke="#2A1B2E"
            stroke-linejoin="round"
            stroke-width="3"
          />
          <rect
            fill="#FFF7EA"
            height="4"
            width="4"
            x="280"
            y="208"
          />
        </g>

        <g v-if="has('arcade-sleeve-tattoo')">
          <path
            d="M150 212l12-10-4 12 10 2-14 14 4-12z"
            fill="#2EC4FF"
            stroke="#2A1B2E"
            stroke-linejoin="round"
            stroke-width="2.5"
          />
          <path
            d="M294 210l4 8 8 2-6 5 1 8-7-4-7 4 1-8-6-5 8-2z"
            fill="#FFC82C"
            stroke="#2A1B2E"
            stroke-linejoin="round"
            stroke-width="2.5"
          />
          <circle
            cx="296"
            cy="242"
            fill="#FF4D8D"
            r="5"
            stroke="#2A1B2E"
            stroke-width="2.5"
          />
        </g>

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

        <!-- HATS & HEADPHONES LAYER (Top tier) -->
        <g v-if="has('studio-headphones')">
          <path
            d="M164 150c0-48 132-48 132 0"
            fill="none"
            stroke="#2A1B2E"
            stroke-linecap="round"
            stroke-width="10"
          />
          <path
            d="M164 150c0-48 132-48 132 0"
            fill="none"
            stroke="#2EC4FF"
            stroke-linecap="round"
            stroke-width="4"
          />
          <rect
            fill="#2EC4FF"
            height="34"
            rx="10"
            stroke="#2A1B2E"
            stroke-width="4"
            width="20"
            x="152"
            y="138"
          />
          <rect
            fill="#2EC4FF"
            height="34"
            rx="10"
            stroke="#2A1B2E"
            stroke-width="4"
            width="20"
            x="288"
            y="138"
          />
          <rect
            fill="#FF4D8D"
            height="22"
            rx="4"
            width="6"
            x="164"
            y="144"
          />
          <rect
            fill="#FF4D8D"
            height="22"
            rx="4"
            width="6"
            x="290"
            y="144"
          />
        </g>

        <g v-if="has('chef-hat')">
          <g transform="translate(174 40) rotate(-6)">
            <path
              d="M16 62c-16-4-20-26-2-34 2-18 28-24 42-10 14-14 40-8 42 10 18 8 14 30-2 34z"
              fill="#FFFFFF"
              stroke="#2A1B2E"
              stroke-linejoin="round"
              stroke-width="4.5"
            />
            <rect
              fill="#FFF7EA"
              height="18"
              rx="5"
              stroke="#2A1B2E"
              stroke-width="4.5"
              width="78"
              x="17"
              y="58"
            />
          </g>
        </g>

        <!-- Glowing birthday candle -->
        <g v-if="!has('chef-hat')">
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
