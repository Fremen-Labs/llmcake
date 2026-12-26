<script setup>
import { computed, ref, watch } from 'vue'

const PAGE_SIZE = 24

const props = defineProps({
  cakes: {
    type: Array,
    default: () => [],
  },
  claims: {
    type: Array,
    default: () => [],
  },
  loading: {
    type: Boolean,
    default: false,
  },
})

const activeFilter = ref('all')
const searchText = ref('')
const visibleLimit = ref(PAGE_SIZE)

watch([activeFilter, searchText], () => {
  visibleLimit.value = PAGE_SIZE
})

const countsById = computed(() => {
  const map = new Map()
  for (const cl of props.claims) {
    if (!cl || !cl.cake_id) continue
    map.set(cl.cake_id, (map.get(cl.cake_id) || 0) + 1)
  }
  return map
})

const enrichedCakes = computed(() =>
  props.cakes.map((ck) => {
    const count = countsById.value.get(ck.id) || 0
    return {
      ...ck,
      count,
      discovered: count > 0,
    }
  }),
)

const discoveredCount = computed(() =>
  enrichedCakes.value.filter((ck) => ck.discovered).length,
)

const undiscoveredCount = computed(() =>
  Math.max(0, enrichedCakes.value.length - discoveredCount.value),
)

const uniqueOriginsCollected = computed(() => {
  const set = new Set()
  for (const ck of enrichedCakes.value) {
    if (ck.discovered && ck.origin) set.add(ck.origin)
  }
  return set.size
})

const totalOrigins = computed(() => {
  const set = new Set()
  for (const ck of enrichedCakes.value) {
    if (ck.origin) set.add(ck.origin)
  }
  return set.size
})

const progressPercent = computed(() => {
  const total = enrichedCakes.value.length
  if (total === 0) return 0
  return Math.min(100, Math.round((discoveredCount.value / total) * 100))
})

const filteredCakes = computed(() => {
  const q = searchText.value.trim().toLowerCase()
  const list = enrichedCakes.value.filter((ck) => {
    if (activeFilter.value === 'discovered' && !ck.discovered) return false
    if (activeFilter.value === 'undiscovered' && ck.discovered) return false
    if (!q) return true
    const name = ck.discovered ? (ck.name || '').toLowerCase() : ''
    const origin = (ck.origin || '').toLowerCase()
    return name.includes(q) || origin.includes(q)
  })
  return list.slice().sort((a, b) => {
    if (a.discovered !== b.discovered) return a.discovered ? -1 : 1
    if (a.count !== b.count) return b.count - a.count
    return (a.name || '').localeCompare(b.name || '')
  })
})

const visibleCakes = computed(() =>
  filteredCakes.value.slice(0, visibleLimit.value),
)

const remainingCount = computed(() =>
  Math.max(0, filteredCakes.value.length - visibleCakes.value.length),
)

function showMore() {
  visibleLimit.value += PAGE_SIZE
}
</script>

<template>
  <section
    aria-labelledby="cakedex-heading"
    class="arcade-section cake-dex"
    data-testid="cake-dex"
  >
    <div class="section-head dex-head">
      <div>
        <p class="eyebrow">
          Cake-Dex · World Cakes
        </p>
        <h2 id="cakedex-heading">
          Discovered {{ discoveredCount }} / {{ cakes.length }} World Cakes
        </h2>
        <p class="card-sub dex-sub">
          {{ uniqueOriginsCollected }} / {{ totalOrigins }} world origins collected
        </p>
      </div>
      <span class="badge-gold dex-pct">
        {{ progressPercent }}%
      </span>
    </div>

    <div
      :aria-valuenow="progressPercent"
      aria-label="Cake-Dex discovery progress"
      aria-valuemax="100"
      aria-valuemin="0"
      class="meter-track dex-meter"
      role="progressbar"
    >
      <div
        :style="{ width: `${progressPercent}%` }"
        class="meter-fill dex-meter-fill"
      />
    </div>

    <div class="dex-controls">
      <div
        aria-label="Filter Cake-Dex"
        class="dex-filters"
        role="group"
      >
        <button
          :class="['gate-pill', { active: activeFilter === 'discovered' }]"
          type="button"
          @click="activeFilter = 'discovered'"
        >
          Discovered ({{ discoveredCount }})
        </button>
        <button
          :class="['gate-pill', { active: activeFilter === 'all' }]"
          type="button"
          @click="activeFilter = 'all'"
        >
          All {{ cakes.length }}
        </button>
        <button
          :class="['gate-pill', { active: activeFilter === 'undiscovered' }]"
          type="button"
          @click="activeFilter = 'undiscovered'"
        >
          Undiscovered ({{ undiscoveredCount }})
        </button>
      </div>
      <input
        v-model="searchText"
        aria-label="Search Cake-Dex"
        class="dex-search"
        placeholder="Search by cake or origin…"
        type="search"
      >
    </div>

    <p
      v-if="loading && cakes.length === 0"
      class="card-sub"
    >
      Loading World Cakes…
    </p>

    <p
      v-else-if="visibleCakes.length === 0"
      class="card-sub dex-empty"
    >
      <template v-if="activeFilter === 'discovered' && discoveredCount === 0">
        No slices collected yet — compliment your bot or bake from the Mixing Bowl to unlock your first cake!
      </template>
      <template v-else>
        No cakes match that filter.
      </template>
    </p>

    <div
      v-else
      class="dex-grid"
    >
      <article
        v-for="ck in visibleCakes"
        :key="ck.id"
        :class="['dex-card', ck.discovered ? 'is-discovered' : 'is-mystery']"
      >
        <template v-if="ck.discovered">
          <div class="dex-art">
            <img
              :alt="ck.name"
              :src="`/v1/cakes/${encodeURIComponent(ck.id)}/svg`"
              height="64"
              loading="lazy"
              width="64"
            >
            <span
              v-if="ck.count > 1"
              class="dex-count"
            >
              ×{{ ck.count }}
            </span>
          </div>
          <strong class="dex-name">{{ ck.name }}</strong>
          <span class="dex-origin">{{ ck.origin || 'World Bakery' }}</span>
        </template>
        <template v-else>
          <div
            aria-hidden="true"
            class="dex-art dex-mystery-art"
          >
            <span class="dex-qmark">?</span>
          </div>
          <strong class="dex-name">???</strong>
          <span class="dex-origin">{{ ck.origin || 'World Bakery' }}</span>
        </template>
      </article>
    </div>

    <div
      v-if="remainingCount > 0"
      class="dex-more"
    >
      <button
        class="arcade-btn btn-secondary btn-sm"
        type="button"
        @click="showMore"
      >
        Show more ({{ remainingCount }} left)
      </button>
    </div>
  </section>
</template>
