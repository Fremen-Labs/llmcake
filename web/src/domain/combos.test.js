import assert from 'node:assert/strict'
import test from 'node:test'
import { comboComplete, presentCombos, progressCombos } from './combos.js'

const combos = [
  {
    id: 'royal_bakery',
    name: 'Royal Bakery',
    kind: 'outfit',
    room_affinity: 'kitchen',
    require: { hat: ['crown-crumb'], eyewear: ['gold-monocle'], hand: ['cake_matcha'] },
    reward: { badge: 'Patisserie Sovereign', aura: 'gold_crown', fx: 'crown_glint' },
  },
  {
    id: 'boba_flight',
    name: 'Boba Flight',
    kind: 'owned',
    items: ['boba_coffee', 'boba_mango', 'boba_matcha', 'boba_taro'],
    count: 3,
    reward: { badge: 'Boba Fan', aura: 'pearl_pop', fx: 'pearl_pop' },
  },
]

test('outfit combo needs hat eyewear and hand', () => {
  assert.equal(comboComplete(combos[0], [], ['crown-crumb', 'gold-monocle'], 'kitchen', {}), false)
  assert.equal(comboComplete(combos[0], [], ['crown-crumb', 'gold-monocle', 'cake_matcha'], 'kitchen', {}), true)
})

test('owned combo uses count threshold', () => {
  const rows = progressCombos(combos, ['boba_coffee', 'boba_mango', 'boba_matcha'], [], '', {})
  const boba = rows.find((row) => row.id === 'boba_flight')
  assert.equal(boba.complete, true)
})

test('presentCombos toggles aura', () => {
  const on = presentCombos(combos, ['boba_coffee', 'boba_mango', 'boba_matcha'], [], '', 'boba_flight', true, {})
  assert.equal(on.badge, 'Boba Fan')
  assert.equal(on.activeAura, 'pearl_pop')
})
