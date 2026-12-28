export function furnitureFromCatalog(ids, catalog) {
  const want = new Set(ids || [])
  return (catalog || []).filter((row) => row && want.has(row.id))
}

export function equippedFurnitureIds(items) {
  return (items || [])
    .filter((item) => item && item.equipped && item.category === 'furniture')
    .map((item) => item.id)
}

export function furnitureFitsRoom(row, room) {
  return Boolean(row && room && room !== 'none' && Array.isArray(row.rooms) && row.rooms.includes(room))
}

export function previewRoom(stage, preview, catalog) {
  if (preview && preview.category === 'rooms' && preview.id && preview.id !== 'none') {
    return preview.id
  }
  if (preview && preview.category === 'furniture') {
    const row = (catalog || []).find((item) => item && item.id === preview.id)
    if (row && Array.isArray(row.rooms) && row.rooms.length) {
      if (stage && row.rooms.includes(stage)) return stage
      return row.rooms[0]
    }
  }
  return stage && stage !== 'none' ? stage : 'none'
}

export function previewFurniture(equipped, preview, catalog, stage) {
  const room = previewRoom(stage, preview, catalog)
  if (room === 'none') return []
  const ids = equippedFurnitureIds(equipped)
  if (preview && preview.category === 'furniture' && !ids.includes(preview.id)) {
    ids.push(preview.id)
  }
  const placed = furnitureFromCatalog(ids, catalog).filter((row) => furnitureFitsRoom(row, room))
  const seen = new Set(placed.map((row) => row.id))
  for (const row of catalog || []) {
    if (row && row.fixture && furnitureFitsRoom(row, room) && !seen.has(row.id)) placed.push(row)
  }
  return placed
}

export function previewStageSrc(stageSrc, preview, catalog, stage) {
  const room = previewRoom(stage, preview, catalog)
  if (room === 'none') return ''
  if (preview && preview.category === 'rooms' && preview.url) return preview.url
  if (stageSrc && room === stage) return stageSrc
  return `/v1/stages/${room}.png`
}

export function furnitureForRoom(pieces, room) {
  return (pieces || []).filter((row) => furnitureFitsRoom(row, room))
}
