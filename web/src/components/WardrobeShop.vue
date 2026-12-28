<script setup>
import { computed, ref } from 'vue'

const props = defineProps({
  items: {
    type: Array,
    default: () => [],
  },
  balance: {
    type: Number,
    default: 0,
  },
  bakerRank: {
    type: Number,
    default: 1,
  },
  wishlistId: {
    type: String,
    default: '',
  },
  busyId: {
    type: String,
    default: '',
  },
})

const emit = defineEmits(['action', 'pin', 'preview'])

const categories = [
  { id: 'all', label: 'All' },
  { id: 'tattoos', label: 'Tattoos' },
  { id: 'outfits_hats', label: 'Hats' },
  { id: 'desk_objects', label: 'Desk Objects' },
  { id: 'hobbies', label: 'Hobbies' },
  { id: 'rooms', label: 'Rooms' },
  { id: 'furniture', label: 'Furniture' },
]

const activeCategory = ref('all')

const filteredItems = computed(() => {
  if (activeCategory.value === 'all') return props.items
  return props.items.filter((item) => item.category === activeCategory.value)
})

function rarityLabel(rarity) {
  if (!rarity) return 'Common'
  return rarity.charAt(0).toUpperCase() + rarity.slice(1)
}

function isRankLocked(item) {
  return !item.owned && props.bakerRank < (item.min_rank || 1)
}

function canAfford(item) {
  return props.balance >= item.price
}

function primaryButtonText(item) {
  if (props.busyId === item.id) return 'Working…'
  if (item.owned) return item.equipped ? 'Unequip' : 'Equip'
  if (isRankLocked(item)) return `Rank ${item.min_rank} Locked`
  if (!canAfford(item)) return `Need ${item.price - props.balance} more`
  return `Buy · ${item.price} ${item.price === 1 ? 'slice' : 'slices'}`
}
</script>

<template>
  <section
    aria-labelledby="wardrobe-heading"
    class="arcade-section"
  >
    <div class="section-head">
      <div>
        <p class="eyebrow">
          Agent Wardrobe &amp; Shop
        </p>
        <h2 id="wardrobe-heading">
          Dress Up Your Agent
        </h2>
        <p class="tryon-hint">
          Hover or focus any item to try it on live.
        </p>
      </div>
      <div
        aria-label="Shop categories"
        class="category-tabs"
        role="tablist"
      >
        <button
          v-for="cat in categories"
          :key="cat.id"
          :aria-selected="activeCategory === cat.id"
          :class="['tab-pill', { active: activeCategory === cat.id }]"
          role="tab"
          type="button"
          @click="activeCategory = cat.id"
        >
          {{ cat.label }}
        </button>
      </div>
    </div>

    <div class="shop-grid">
      <article
        v-for="item in filteredItems"
        :key="item.id"
        :class="['shop-card', { equipped: item.equipped, locked: isRankLocked(item) }]"
        tabindex="0"
        @focusin="emit('preview', item)"
        @focusout="emit('preview', null)"
        @mouseenter="emit('preview', item)"
        @mouseleave="emit('preview', null)"
      >
        <div class="shop-card-top">
          <img
            v-if="item.url"
            alt=""
            class="shop-card-icon"
            :src="item.url"
          >
          <span :class="['rarity-pill', `rarity-${item.rarity}`]">
            {{ rarityLabel(item.rarity) }}
          </span>
          <span
            v-if="item.min_rank > 1"
            class="rank-chip"
          >
            Rank {{ item.min_rank }}+
          </span>
        </div>

        <h3 class="shop-card-title">
          {{ item.name }}
        </h3>
        <p class="shop-card-blurb">
          {{ item.blurb }}
        </p>

        <div class="shop-card-meta">
          <strong class="shop-price">{{ item.price }} {{ item.price === 1 ? 'slice' : 'slices' }}</strong>
          <span
            v-if="item.equipped"
            class="state-pill state-equipped"
          >Equipped</span>
          <span
            v-else-if="item.owned"
            class="state-pill state-owned"
          >Owned</span>
        </div>

        <div class="shop-card-actions">
          <button
            :class="[
              'arcade-btn',
              item.owned
                ? (item.equipped ? 'btn-secondary' : 'btn-cyan')
                : (isRankLocked(item) || !canAfford(item) ? 'btn-muted' : 'btn-primary'),
            ]"
            :disabled="busyId === item.id || (!item.owned && (isRankLocked(item) || !canAfford(item)))"
            type="button"
            @click="emit('action', item)"
          >
            {{ primaryButtonText(item) }}
          </button>

          <button
            v-if="!item.owned"
            :aria-pressed="wishlistId === item.id"
            :class="['arcade-btn', 'btn-pin', { pinned: wishlistId === item.id }]"
            type="button"
            @click="emit('pin', wishlistId === item.id ? '' : item.id)"
          >
            {{ wishlistId === item.id ? 'Pinned ★' : 'Pin' }}
          </button>
        </div>
      </article>
    </div>
  </section>
</template>
