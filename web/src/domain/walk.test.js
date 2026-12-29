import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { describe, it } from 'node:test'
import { fileURLToPath } from 'node:url'
import {
  WALK_STEP_PX,
  advanceWalk,
  createWalkState,
  snapPx,
  walkPace,
  walkShiftPx,
  walkableRange,
} from './walk.js'

const root = join(dirname(fileURLToPath(import.meta.url)), '../../../data/stages')

function loadRoom(id) {
  return JSON.parse(readFileSync(join(root, id, 'manifest.json'), 'utf8'))
}

function furnitureFromManifest(doc) {
  return (doc.objects || []).map((row) => ({
    id: row.id,
    slots: {
      [doc.id]: {
        left: row.left,
        top: row.top,
        width: row.width,
        height: row.height,
        bottom_y: row.bottom_y,
        anchor: row.anchor,
        z: row.z,
      },
    },
  }))
}

describe('walkableRange', () => {
  it('keeps the living-room stand inside an open floor corridor', () => {
    const doc = loadRoom('living_room')
    const range = walkableRange(doc, furnitureFromManifest(doc), 'living_room', 8)
    assert.ok(range.max - range.min >= 8)
    assert.ok(range.home >= range.min && range.home <= range.max)
    assert.ok(range.min > 8)
    assert.ok(range.max < 92)
    // Couch-front and the dining chairs sit on the stand line, so the walk stays in the open middle.
    assert.ok(range.min >= 34)
    assert.ok(range.max <= 60)
  })

  it('keeps the kitchen stand off the dining set and plate edges', () => {
    const doc = loadRoom('kitchen')
    const range = walkableRange(doc, furnitureFromManifest(doc), 'kitchen', 8)
    assert.ok(range.home >= range.min && range.home <= range.max)
    assert.ok(range.min >= 44)
    assert.ok(range.max <= 92)
    assert.ok(range.max - range.min >= 8)
  })

  it('lets bedroom and bathroom walk the open front floor', () => {
    for (const id of ['bedroom', 'bathroom']) {
      const doc = loadRoom(id)
      const range = walkableRange(doc, furnitureFromManifest(doc), id, 8)
      assert.ok(range.home >= range.min && range.home <= range.max, id)
      assert.ok(range.max - range.min >= 20, id)
      assert.ok(range.min >= 8, id)
      assert.ok(range.max <= 92, id)
    }
  })

  it('ignores rugs so the avatar can cross them', () => {
    const layout = {
      datums: { floor_y: 0.4, floor_bottom_y: 1 },
      avatar: { left: 50, bottom_y: 84 },
    }
    const furniture = [{
      slots: {
        living_room: { left: 40, top: 70, width: 20, height: 16, bottom_y: 86, anchor: 'bottom', z: -1 },
      },
    }]
    const range = walkableRange(layout, furniture, 'living_room', 8)
    assert.ok(range.min < 40)
    assert.ok(range.max > 60)
  })

  it('stays on the plate when furniture fills the stand line', () => {
    const layout = {
      datums: { floor_y: 0.4, floor_bottom_y: 1 },
      avatar: { left: 50, bottom_y: 84 },
    }
    const furniture = [{
      slots: {
        living_room: { left: 10, top: 70, width: 80, height: 20, bottom_y: 90, anchor: 'bottom', z: 0 },
      },
    }]
    const range = walkableRange(layout, furniture, 'living_room', 8)
    assert.equal(range.min, range.max)
    assert.equal(range.home, 50)
  })
})

describe('walk stepping', () => {
  it('snaps to whole even pixels', () => {
    assert.equal(snapPx(5), 6)
    assert.equal(snapPx(4), 4)
    assert.equal(WALK_STEP_PX, 2)
  })

  it('varies pace by seed so two bots do not lockstep', () => {
    const a = walkPace('default:chad')
    const b = walkPace('sous:chad')
    assert.notEqual(`${a.stepMs}:${a.pauseMs}:${a.startDelayMs}:${a.startDir}`, `${b.stepMs}:${b.pauseMs}:${b.startDelayMs}:${b.startDir}`)
  })

  it('pauses at each end, then flips, and never leaves the range', () => {
    const range = { min: 40, max: 60, home: 50, standY: 84 }
    let state = createWalkState({ seed: 'test-bot', range, stageW: 200, now: 0 })
    state = { ...state, pauseUntil: 0, nextAt: 0, dir: 1, face: 1 }
    const seen = new Set()
    let flipped = false
    let pausedAtEnd = false
    for (let t = 0; t < 8000; t += 16) {
      state = advanceWalk(state, t, false)
      seen.add(state.x)
      assert.ok(state.x >= state.min && state.x <= state.max)
      assert.equal(state.x % 2, 0)
      if (!state.walking && (state.x === state.min || state.x === state.max)) pausedAtEnd = true
      if (pausedAtEnd && state.face === -1) flipped = true
    }
    assert.ok(pausedAtEnd)
    assert.ok(flipped)
    assert.ok(seen.size > 4)
    assert.equal(walkShiftPx({ ...state, x: state.home }), 0)
    assert.ok(['walk', 'anticipate', 'breathe', 'glance', 'idle'].includes(state.pose))
  })

  it('holds still while paused', () => {
    const range = { min: 20, max: 80, home: 50, standY: 84 }
    let state = createWalkState({ seed: 'hold', range, stageW: 400, now: 0 })
    state = { ...state, pauseUntil: 0, nextAt: 0 }
    const moved = advanceWalk(state, 20, false)
    const held = advanceWalk(moved, 40, true)
    assert.equal(held.x, moved.x)
    assert.equal(held.walking, false)
  })
})
