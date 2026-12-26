<script setup>
import { ref } from 'vue'
import AgentAvatar from './AgentAvatar.vue'

defineProps({
  characters: { type: Array, default: () => [] },
  current: { type: String, default: '' },
})
defineEmits(['pick'])

const previewId = ref('')
</script>

<template>
  <section
    class="avatar-library"
    data-testid="avatar-library"
  >
    <p class="avatar-library-kicker">
      Avatar library
    </p>
    <h1>Choose a portrait</h1>
    <p class="avatar-library-lead">
      {{ characters.length }} vendored CC0 characters. Hover to preview moves, then click one to wear it.
    </p>
    <ul class="avatar-library-grid">
      <li
        v-for="row in characters"
        :key="row.id"
      >
        <button
          class="avatar-library-card"
          :class="{ current: row.id === current }"
          type="button"
          :data-testid="`avatar-library-${row.id}`"
          @mouseenter="previewId = row.id"
          @mouseleave="previewId = ''"
          @focus="previewId = row.id"
          @blur="previewId = ''"
          @click="$emit('pick', row.id)"
        >
          <AgentAvatar
            v-if="previewId === row.id && row.animations"
            :animations="row.animations"
            :anchor-offsets="row.anchor_offsets"
            auto-play
            :bounds="row.bounds"
            :bounds-source="row.bounds_source"
            :character="row.id"
            cycle-on-hover
          />
          <img
            v-else
            :alt="row.display_name"
            :src="`/v1/avatar/portraits/${row.id}.png`"
          >
          <span>{{ row.display_name }}</span>
        </button>
      </li>
    </ul>
  </section>
</template>
