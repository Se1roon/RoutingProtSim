import { describe, expect, it } from 'vitest'
import { AUTO_COST, emptyTopology, MAX_COST } from '../model/topology'
import {
  DEFAULT_LINK_BANDWIDTH_KBPS,
  DEFAULT_LINK_DELAY_US,
  type EditorAction,
  editorReducer,
  type EditorState,
  initialEditorState,
} from './editorState'

const apply = (state: EditorState, ...actions: EditorAction[]) => actions.reduce(editorReducer, state)

/** Three routers R1, R2, R3 and links 1: R1-R2, 2: R2-R3. */
function threeRouters(): EditorState {
  return apply(
    initialEditorState(),
    { type: 'addRouter', x: 0, y: 0 },
    { type: 'addRouter', x: 100, y: 0 },
    { type: 'addRouter', x: 200, y: 0 },
    { type: 'addLink', a: 1, b: 2 },
    { type: 'addLink', a: 2, b: 3 },
  )
}

describe('routers', () => {
  it('adds a router with the next id, a default name and a rounded position, and selects it', () => {
    const state = apply(initialEditorState(), { type: 'addRouter', x: 10.4, y: 20.6 })
    expect(state.topology.routers).toEqual([{ id: 1, name: 'R1', x: 10, y: 21 }])
    expect(state.selection).toEqual({ kind: 'router', id: 1 })
  })

  it('does not reuse the id of a removed router', () => {
    const state = apply(threeRouters(), { type: 'removeRouter', id: 3 }, { type: 'addRouter', x: 0, y: 0 })
    expect(state.topology.routers.map((r) => r.id)).toEqual([1, 2, 4])
  })

  it('moves and renames a router', () => {
    const state = apply(
      threeRouters(),
      { type: 'moveRouter', id: 2, x: 55.5, y: -7.2 },
      { type: 'renameRouter', id: 2, name: 'Core' },
    )
    expect(state.topology.routers[1]).toEqual({ id: 2, name: 'Core', x: 56, y: -7 })
  })

  it('removes a router together with its links', () => {
    const state = apply(threeRouters(), { type: 'removeRouter', id: 2 })
    expect(state.topology.routers.map((r) => r.id)).toEqual([1, 3])
    expect(state.topology.links).toEqual([])
  })

  it('clears the selection when the selected router or one of its links is removed', () => {
    const routerSelected = apply(threeRouters(), { type: 'select', selection: { kind: 'router', id: 2 } })
    expect(editorReducer(routerSelected, { type: 'removeRouter', id: 2 }).selection).toBeNull()

    const linkSelected = apply(threeRouters(), { type: 'select', selection: { kind: 'link', id: 1 } })
    expect(editorReducer(linkSelected, { type: 'removeRouter', id: 1 }).selection).toBeNull()
    expect(editorReducer(linkSelected, { type: 'removeRouter', id: 3 }).selection).toEqual({ kind: 'link', id: 1 })
  })
})

describe('links', () => {
  it('adds a link with default parameters and selects it', () => {
    const state = threeRouters()
    expect(state.topology.links[1]).toEqual({
      id: 2,
      a: 2,
      b: 3,
      bandwidthKbps: DEFAULT_LINK_BANDWIDTH_KBPS,
      delayUs: DEFAULT_LINK_DELAY_US,
      cost: AUTO_COST,
    })
    expect(state.selection).toEqual({ kind: 'link', id: 2 })
  })

  it.each([
    ['self-loop', 1, 1],
    ['duplicate', 1, 2],
    ['duplicate in reverse', 2, 1],
    ['missing router', 1, 9],
  ])('ignores a %s', (_, a, b) => {
    const state = threeRouters()
    expect(editorReducer(state, { type: 'addLink', a, b })).toBe(state)
  })

  it('updates link parameters', () => {
    const state = apply(threeRouters(), { type: 'updateLink', id: 1, changes: { bandwidthKbps: 10_000, cost: 5 } })
    expect(state.topology.links[0]).toMatchObject({ bandwidthKbps: 10_000, cost: 5, delayUs: DEFAULT_LINK_DELAY_US })
  })

  it.each([
    ['zero bandwidth', { bandwidthKbps: 0 }],
    ['fractional bandwidth', { bandwidthKbps: 1.5 }],
    ['negative delay', { delayUs: -1 }],
    ['negative cost', { cost: -3 }],
    ['cost above maximum', { cost: MAX_COST + 1 }],
  ])('rejects %s', (_, changes) => {
    const state = threeRouters()
    expect(editorReducer(state, { type: 'updateLink', id: 1, changes })).toBe(state)
  })

  it('does not reuse the id of a removed link', () => {
    const state = apply(threeRouters(), { type: 'removeLink', id: 2 }, { type: 'addLink', a: 1, b: 3 })
    expect(state.topology.links.map((l) => l.id)).toEqual([1, 3])
  })

  it('removes a link and clears its selection', () => {
    const state = apply(threeRouters(), { type: 'removeLink', id: 2 })
    expect(state.topology.links.map((l) => l.id)).toEqual([1])
    expect(state.selection).toBeNull()
  })
})

describe('topology', () => {
  it('updates name and reference bandwidth', () => {
    const state = apply(initialEditorState(), {
      type: 'updateTopology',
      changes: { name: 'lab', referenceBandwidthKbps: 1_000_000 },
    })
    expect(state.topology).toMatchObject({ name: 'lab', referenceBandwidthKbps: 1_000_000 })
  })

  it('rejects a non-positive reference bandwidth', () => {
    const state = initialEditorState()
    expect(editorReducer(state, { type: 'updateTopology', changes: { referenceBandwidthKbps: 0 } })).toBe(state)
  })

  it('loads a topology, clears the selection and continues ids after the loaded ones', () => {
    const loaded = { ...emptyTopology('loaded'), routers: [{ id: 7, name: 'X', x: 1, y: 2 }] }
    const state = apply(threeRouters(), { type: 'load', topology: loaded })
    expect(state).toEqual({ topology: loaded, selection: null, nextRouterId: 8, nextLinkId: 1 })
  })

  it('never mutates the previous state', () => {
    const before = threeRouters()
    const snapshot = structuredClone(before)
    apply(
      before,
      { type: 'moveRouter', id: 1, x: 5, y: 5 },
      { type: 'updateLink', id: 1, changes: { delayUs: 3 } },
      { type: 'removeRouter', id: 2 },
    )
    expect(before).toEqual(snapshot)
  })
})
