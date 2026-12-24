<script setup>
import { computed, watch } from 'vue'
import CakeCard from './CakeCard.vue'
import {
  BASES,
  REGIONS,
  cakeHref,
  filterCakes,
} from '../domain/gallery.js'

const props = defineProps({
  cakes: {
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
  query: {
    type: Object,
    required: true,
  },
})

const emit = defineEmits(['change'])

const filtered = computed(() => filterCakes(props.cakes, props.query))
const showGrid = computed(() => (
  !props.loading
  && !props.error
  && !filtered.value.baseError
  && !filtered.value.regionError
  && filtered.value.cakes.length > 0
))
const showEmpty = computed(() => (
  !props.loading
  && !props.error
  && !filtered.value.baseError
  && !filtered.value.regionError
  && filtered.value.cakes.length === 0
))
const emptyText = computed(() => {
  const query = props.query
  if (query.q || query.base || query.region) return 'No cakes match.'
  return 'No cakes to show.'
})
const hiddenSelection = computed(() => {
  const id = props.query.cake
  if (!id || props.loading || props.error) return ''
  if (filtered.value.baseError || filtered.value.regionError) return ''
  const exists = props.cakes.some((cake) => cake && cake.id === id)
  if (!exists) return 'No cake matches that link.'
  const visible = filtered.value.cakes.some((cake) => cake.id === id)
  if (!visible) return 'That cake is hidden by the current filter.'
  return ''
})

function onSearch(event) {
  emit('change', { ...props.query, q: event.target.value })
}

function toggle(key, value) {
  const next = props.query[key] === value ? '' : value
  emit('change', { ...props.query, [key]: next })
}

function onSelect(id) {
  emit('change', { ...props.query, cake: id })
}

function cssEscape(value) {
  const css = globalThis.CSS
  if (css && typeof css.escape === 'function') return css.escape(value)
  return String(value).replace(/[^a-zA-Z0-9_-]/g, '')
}

function scrollToSelected() {
  const id = props.query.cake
  if (!id) return
  const root = globalThis.document
  if (!root) return
  const el = root.querySelector(
    `[data-testid="cake-card"][data-cake-id="${cssEscape(id)}"]`,
  )
  if (el && typeof el.scrollIntoView === 'function') {
    el.scrollIntoView({ block: 'nearest' })
  }
}

watch(() => props.query.cake, () => {
  scrollToSelected()
}, { flush: 'post' })

watch(() => props.loading, (loading) => {
  if (!loading) scrollToSelected()
}, { flush: 'post' })
</script>

<template>
  <section class="block">
    <div class="measure">
      <h2>Cakes</h2>
      <div class="field search-field">
        <label for="cake-search">Search cakes</label>
        <input
          id="cake-search"
          autocomplete="off"
          data-testid="search"
          type="text"
          :value="query.q"
          @input="onSearch"
        >
      </div>
      <fieldset>
        <legend>Base</legend>
        <div class="chips">
          <button
            v-for="item in BASES"
            :key="item.id"
            :aria-pressed="query.base === item.id"
            class="chip"
            type="button"
            @click="toggle('base', item.id)"
          >
            {{ query.base === item.id ? '✓ ' : '' }}{{ item.label }}
          </button>
        </div>
      </fieldset>
      <fieldset>
        <legend>Region</legend>
        <div class="chips">
          <button
            v-for="item in REGIONS"
            :key="item.id"
            :aria-pressed="query.region === item.id"
            class="chip"
            type="button"
            @click="toggle('region', item.id)"
          >
            {{ query.region === item.id ? '✓ ' : '' }}{{ item.label }}
          </button>
        </div>
      </fieldset>
      <p
        v-if="loading"
        class="status-line"
      >
        Loading cakes.
      </p>
      <p
        v-else-if="error"
        class="notice notice-bad"
        role="alert"
      >
        {{ error }}
      </p>
      <template v-else>
        <p
          v-if="filtered.baseError"
          class="notice notice-bad"
          role="alert"
        >
          That base filter is not recognized.
        </p>
        <p
          v-if="filtered.regionError"
          class="notice notice-bad"
          role="alert"
        >
          That region filter is not recognized.
        </p>
        <p
          v-if="hiddenSelection"
          class="status-line"
        >
          {{ hiddenSelection }}
        </p>
        <p
          v-if="showEmpty"
          class="status-line"
        >
          {{ emptyText }}
        </p>
      </template>
    </div>
    <ul
      v-if="showGrid"
      class="gallery-grid"
    >
      <li
        v-for="cake in filtered.cakes"
        :key="cake.id"
      >
        <CakeCard
          :cake="cake"
          :href="cakeHref(query, cake.id)"
          :selected="query.cake === cake.id"
          @select="onSelect"
        />
      </li>
    </ul>
  </section>
</template>
