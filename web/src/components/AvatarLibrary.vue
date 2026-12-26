<script setup>
defineProps({
  characters: { type: Array, default: () => [] },
  current: { type: String, default: '' },
})
defineEmits(['pick'])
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
      {{ characters.length }} vendored CC0 characters. Click one to wear it.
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
          @click="$emit('pick', row.id)"
        >
          <img
            :alt="row.display_name"
            :src="`/v1/avatar/portraits/${row.id}.png`"
          >
          <span>{{ row.display_name }}</span>
        </button>
      </li>
    </ul>
  </section>
</template>
