// Pan and zoom of the editor canvas: screen = world * scale + (x, y).

export interface Viewport {
  x: number
  y: number
  scale: number
}

export interface Point {
  x: number
  y: number
}

export const MIN_SCALE = 0.02
export const MAX_SCALE = 4
export const IDENTITY: Viewport = { x: 0, y: 0, scale: 1 }

const clampScale = (s: number) => Math.min(MAX_SCALE, Math.max(MIN_SCALE, s))

export function screenToWorld(v: Viewport, p: Point): Point {
  return { x: (p.x - v.x) / v.scale, y: (p.y - v.y) / v.scale }
}

/** Zooms by factor keeping the world point under the screen point p in place. */
export function zoomAt(v: Viewport, p: Point, factor: number): Viewport {
  const scale = clampScale(v.scale * factor)
  const k = scale / v.scale
  return { scale, x: p.x - (p.x - v.x) * k, y: p.y - (p.y - v.y) * k }
}

/** Returns a viewport showing all points centred in a width × height area, never zooming in past 1. */
export function fitToView(points: Point[], width: number, height: number, padding = 60): Viewport {
  if (points.length === 0 || width <= 0 || height <= 0) return IDENTITY
  const xs = points.map((p) => p.x)
  const ys = points.map((p) => p.y)
  const minX = Math.min(...xs)
  const maxX = Math.max(...xs)
  const minY = Math.min(...ys)
  const maxY = Math.max(...ys)

  const availableW = Math.max(1, width - 2 * padding)
  const availableH = Math.max(1, height - 2 * padding)
  const scale = clampScale(Math.min(1, availableW / Math.max(1, maxX - minX), availableH / Math.max(1, maxY - minY)))
  return {
    scale,
    x: width / 2 - ((minX + maxX) / 2) * scale,
    y: height / 2 - ((minY + maxY) / 2) * scale,
  }
}
