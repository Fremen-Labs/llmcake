<script setup>
import { computed, ref, watch } from 'vue'
import { isBlank } from '../domain/space.js'

const props = defineProps({
  pending: {
    type: Boolean,
    default: false,
  },
  clearToken: {
    type: Number,
    default: 0,
  },
})

const emit = defineEmits(['submit'])

const text = ref('')
const disabled = computed(() => props.pending || isBlank(text.value))

watch(() => props.clearToken, () => {
  text.value = ''
})

function onSubmit() {
  if (disabled.value) return
  emit('submit', text.value)
}
</script>

<template>
  <form
    class="give"
    :aria-busy="pending"
    @submit.prevent="onSubmit"
  >
    <div class="field">
      <label for="claim-feedback">Kind words</label>
      <input
        id="claim-feedback"
        v-model="text"
        autocomplete="off"
        data-testid="claim-input"
        type="text"
      >
    </div>
    <button
      class="primary"
      data-testid="claim-submit"
      type="submit"
      :disabled="disabled"
    >
      Give cake
    </button>
  </form>
</template>
