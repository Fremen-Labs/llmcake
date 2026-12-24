<script setup>
import { computed } from 'vue'
import {
  BASES,
  REGIONS,
  httpsUrl,
  labelFor,
} from '../domain/gallery.js'

const props = defineProps({
  cake: {
    type: Object,
    required: true,
  },
  href: {
    type: String,
    required: true,
  },
  selected: {
    type: Boolean,
    default: false,
  },
})

const emit = defineEmits(['select'])

const name = computed(() => (typeof props.cake.name === 'string' && props.cake.name !== '' ? props.cake.name : 'Cake'))
const origin = computed(() => (typeof props.cake.origin === 'string' ? props.cake.origin : ''))
const description = computed(() => (typeof props.cake.description === 'string' ? props.cake.description : ''))
const baseLabel = computed(() => labelFor(BASES, props.cake.base))
const regionLabel = computed(() => labelFor(REGIONS, props.cake.region))
const facts = computed(() => [baseLabel.value, regionLabel.value].filter(Boolean).join(' · '))
const rawBase = computed(() => (typeof props.cake.base === 'string' ? props.cake.base : ''))
const rawRegion = computed(() => (typeof props.cake.region === 'string' ? props.cake.region : ''))
const source = computed(() => httpsUrl(props.cake.source))
const rawSource = computed(() => (typeof props.cake.source === 'string' ? props.cake.source : ''))
const art = computed(() => {
  const id = props.cake.id
  return typeof id === 'string' && /^[a-z0-9-]{2,64}$/.test(id) ? `/v1/cakes/${id}/svg` : ''
})

function onNameClick(event) {
  if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey || event.button !== 0) return
  event.preventDefault()
  emit('select', props.cake.id)
}
</script>

<template>
  <article
    :aria-current="selected ? 'true' : undefined"
    class="cake-card"
    :class="{ 'is-selected': selected }"
    :data-cake-id="cake.id"
    data-testid="cake-card"
  >
    <img
      v-if="art"
      class="cake-art"
      :src="art"
      :alt="name"
      width="128"
      height="128"
    >
    <p
      v-if="selected"
      class="selected-flag"
    >
      Selected
    </p>
    <h3>
      <a
        :href="href"
        @click="onNameClick"
      >{{ name }}</a>
    </h3>
    <p v-if="origin">
      {{ origin }}
    </p>
    <p v-if="facts">
      {{ facts }}
    </p>
    <p v-if="rawBase && !baseLabel">
      Base
      <span class="mono">{{ rawBase }}</span>
    </p>
    <p v-if="rawRegion && !regionLabel">
      Region
      <span class="mono">{{ rawRegion }}</span>
    </p>
    <p v-if="description">
      {{ description }}
    </p>
    <p v-if="source">
      Source
      <a
        class="mono"
        :href="source"
        rel="noreferrer"
      >{{ source }}</a>
    </p>
    <p v-else-if="rawSource">
      Source
      <span class="mono">{{ rawSource }}</span>
    </p>
  </article>
</template>
