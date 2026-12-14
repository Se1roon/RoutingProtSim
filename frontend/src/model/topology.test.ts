import { describe, expect, it } from 'vitest'
import {
  AUTO_COST,
  costFromBandwidth,
  DEFAULT_REFERENCE_BANDWIDTH_KBPS,
  effectiveCost,
  emptyTopology,
  findLink,
  type Link,
  MAX_COST,
  MIN_COST,
  nextLinkId,
  nextRouterId,
} from './topology'

const link = (overrides: Partial<Link>): Link => ({
  id: 1, a: 1, b: 2, bandwidthKbps: 1000, delayUs: 0, cost: AUTO_COST, ...overrides,
})

describe('costFromBandwidth', () => {
  // Same cases as the backend test (topology_test.go), so both sides compute identical costs.
  it.each([
    [10_000, 100_000, 10],
    [100_000, 100_000, 1],
    [10_000_000, 100_000, MIN_COST],
    [1544, 100_000, 64],
    [64, 100_000, 1562],
    [10_000_000, 100_000_000, 10],
    [1, 100_000_000, MAX_COST],
    [0, 100_000, MAX_COST],
    [-5, 100_000, MAX_COST],
  ])('bandwidth %i kbps, reference %i kbps -> %i', (bandwidth, reference, want) => {
    expect(costFromBandwidth(bandwidth, reference)).toBe(want)
  })
})

describe('effectiveCost', () => {
  it('derives auto cost from bandwidth', () => {
    expect(effectiveCost(link({ bandwidthKbps: 10_000 }), DEFAULT_REFERENCE_BANDWIDTH_KBPS)).toBe(10)
  })
  it('uses manual cost as is', () => {
    expect(effectiveCost(link({ bandwidthKbps: 10_000, cost: 7 }), DEFAULT_REFERENCE_BANDWIDTH_KBPS)).toBe(7)
  })
})

describe('ids', () => {
  it('starts at 1 for an empty topology', () => {
    const t = emptyTopology()
    expect(nextRouterId(t)).toBe(1)
    expect(nextLinkId(t)).toBe(1)
  })
  it('continues after the highest id, ignoring gaps', () => {
    const t = emptyTopology()
    t.routers = [{ id: 3, name: '', x: 0, y: 0 }, { id: 8, name: '', x: 0, y: 0 }]
    t.links = [link({ id: 5 })]
    expect(nextRouterId(t)).toBe(9)
    expect(nextLinkId(t)).toBe(6)
  })
})

describe('findLink', () => {
  it('finds a link in both directions', () => {
    const t = emptyTopology()
    t.links = [link({ id: 4, a: 1, b: 2 })]
    expect(findLink(t, 1, 2)?.id).toBe(4)
    expect(findLink(t, 2, 1)?.id).toBe(4)
    expect(findLink(t, 1, 3)).toBeUndefined()
  })
})

describe('emptyTopology', () => {
  it('matches the backend defaults', () => {
    expect(emptyTopology('lab')).toEqual({
      version: 1,
      name: 'lab',
      referenceBandwidthKbps: 100_000,
      routers: [],
      links: [],
    })
  })
})
