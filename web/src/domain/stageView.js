export const STAGE_ZOOM_MIN = 1
export const STAGE_ZOOM_MAX = 3
export const STAGE_ZOOM_DEFAULT = 1.75
export const STAGE_ZOOM_STEP = 0.25

export function stageFocus(layout) {
  const avatar = layout && layout.avatar ? layout.avatar : null
  const left = avatar ? Number(avatar.left) : 50
  const bottomY = avatar ? Number(avatar.bottom_y) : 84
  return {
    x: Number.isFinite(left) ? left : 50,
    y: Number.isFinite(bottomY) ? Math.max(24, bottomY - 16) : 68,
  }
}

export function clampStageView(view, width, height) {
  const zoom = Math.min(STAGE_ZOOM_MAX, Math.max(STAGE_ZOOM_MIN, Number(view.zoom) || STAGE_ZOOM_DEFAULT))
  const worldW = width * zoom
  const worldH = height * zoom
  let x = Number(view.x) || 0
  let y = Number(view.y) || 0
  if (worldW <= width) x = (width - worldW) / 2
  else x = Math.min(0, Math.max(width - worldW, x))
  if (worldH <= height) y = (height - worldH) / 2
  else y = Math.min(0, Math.max(height - worldH, y))
  return { zoom, x, y }
}

export function focusedStageView(width, height, focus, zoom = STAGE_ZOOM_DEFAULT) {
  const nextZoom = Math.min(STAGE_ZOOM_MAX, Math.max(STAGE_ZOOM_MIN, zoom))
  const fx = width * ((focus && Number.isFinite(focus.x) ? focus.x : 50) / 100)
  const fy = height * ((focus && Number.isFinite(focus.y) ? focus.y : 68) / 100)
  return clampStageView({
    zoom: nextZoom,
    x: width / 2 - fx * nextZoom,
    y: height / 2 - fy * nextZoom,
  }, width, height)
}

export function zoomStageView(view, width, height, nextZoom, originX, originY) {
  const zoom = Math.min(STAGE_ZOOM_MAX, Math.max(STAGE_ZOOM_MIN, nextZoom))
  const worldX = (originX - view.x) / view.zoom
  const worldY = (originY - view.y) / view.zoom
  return clampStageView({
    zoom,
    x: originX - worldX * zoom,
    y: originY - worldY * zoom,
  }, width, height)
}
