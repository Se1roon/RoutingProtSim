import { describe, expect, it } from 'vitest'
import { fitToView, IDENTITY, MAX_SCALE, MIN_SCALE, screenToWorld, type Viewport, zoomAt } from './viewport'

const worldToScreen = (v: Viewport, p: { x: number; y: number }) => ({ x: p.x * v.scale + v.x, y: p.y * v.scale + v.y })

describe('screenToWorld', () => {
  it('inverts the viewport transform', () => {
    const v = { x: 30, y: -20, scale: 2 }
    expect(screenToWorld(v, { x: 130, y: 80 })).toEqual({ x: 50, y: 50 })
  })
})

describe('zoomAt', () => {
  it('keeps the world point under the cursor in place', () => {
    const v = { x: 10, y: 20, scale: 1.5 }
    const cursor = { x: 200, y: 150 }
    const before = screenToWorld(v, cursor)
    const zoomed = zoomAt(v, cursor, 1.7)

    expect(zoomed.scale).toBeCloseTo(2.55)
    const after = screenToWorld(zoomed, cursor)
    expect(after.x).toBeCloseTo(before.x)
    expect(after.y).toBeCloseTo(before.y)
  })

  it('clamps the scale', () => {
    expect(zoomAt(IDENTITY, { x: 0, y: 0 }, 1000).scale).toBe(MAX_SCALE)
    expect(zoomAt(IDENTITY, { x: 0, y: 0 }, 0.0001).scale).toBe(MIN_SCALE)
  })
})

describe('fitToView', () => {
  it('returns the identity for no points', () => {
    expect(fitToView([], 800, 600)).toEqual(IDENTITY)
  })

  it('centres a small topology without zooming in', () => {
    const v = fitToView([{ x: 0, y: 0 }, { x: 100, y: 50 }], 800, 600)
    expect(v.scale).toBe(1)
    expect(worldToScreen(v, { x: 50, y: 25 })).toEqual({ x: 400, y: 300 })
  })

  it('zooms out so a large topology fits inside the padding', () => {
    const points = [{ x: 0, y: 0 }, { x: 10_000, y: 2000 }]
    const v = fitToView(points, 800, 600, 50)
    for (const p of points) {
      const s = worldToScreen(v, p)
      expect(s.x).toBeGreaterThanOrEqual(50 - 1e-9)
      expect(s.x).toBeLessThanOrEqual(750 + 1e-9)
      expect(s.y).toBeGreaterThanOrEqual(50 - 1e-9)
      expect(s.y).toBeLessThanOrEqual(550 + 1e-9)
    }
  })
})
