<script setup>
import { computed, onUnmounted, ref } from 'vue'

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
  slotById: {
    type: Object,
    default: () => ({}),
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

const confirmId = ref('')
let confirmTimer = null

function clearConfirm() {
  confirmId.value = ''
  if (confirmTimer !== null) {
    globalThis.clearTimeout(confirmTimer)
    confirmTimer = null
  }
}

// Two-click purchase: first click arms "Confirm · N slices", second click buys.
// Equip/unequip of owned items is free and stays single-click.
function onPrimaryClick(item) {
  if (item.owned) {
    emit('action', item)
    return
  }
  if (confirmId.value !== item.id) {
    clearConfirm()
    confirmId.value = item.id
    confirmTimer = globalThis.setTimeout(() => {
      confirmId.value = ''
      confirmTimer = null
    }, 4000)
    return
  }
  clearConfirm()
  emit('action', item)
}

function slotLabel(item) {
  const slot = props.slotById[item.id]
  const labels = {
    hair: 'Hat / Hair',
    clothing: 'Outfit',
    bottoms: 'Bottoms',
    neck_tattoo: 'Tattoo',
    held_prop: 'Held Prop',
  }
  return slot && labels[slot] ? labels[slot] : ''
}

onUnmounted(() => {
  clearConfirm()
})

function primaryButtonText(item) {
  if (props.busyId === item.id) return 'Working…'
  if (item.owned) return item.equipped ? 'Unequip' : 'Equip'
  if (isRankLocked(item)) return `Rank ${item.min_rank} Locked`
  if (!canAfford(item)) return `Need ${item.price - props.balance} more`
  if (confirmId.value === item.id) return `Confirm · ${item.price} ${item.price === 1 ? 'slice' : 'slices'}`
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
          Dress the Cake Mascot
        </h2>
        <p class="tryon-hint">
          Wardrobe gear is worn by the Cake Mascot. Hover or focus any item to try it on live.
          One item per slot: a new hat replaces the current hat, but hats and outfits stay on together.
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
          <span
            v-if="slotLabel(item)"
            class="rank-chip slot-chip"
          >
            {{ slotLabel(item) }}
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
              { 'is-confirm': !item.owned && confirmId === item.id },
            ]"
            :disabled="busyId === item.id || (!item.owned && (isRankLocked(item) || !canAfford(item)))"
            type="button"
            @blur="confirmId === item.id && clearConfirm()"
            @click="onPrimaryClick(item)"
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
