// Editor state and all operations on it, as a pure reducer.

import {
  AUTO_COST,
  emptyTopology,
  findLink,
  type Link,
  type LinkId,
  MAX_COST,
  MIN_COST,
  nextLinkId,
  nextRouterId,
  type Router,
  type RouterId,
  type Topology,
} from '../model/topology'

/** Parameters of a newly drawn link. */
export const DEFAULT_LINK_BANDWIDTH_KBPS = 100_000
export const DEFAULT_LINK_DELAY_US = 1000

export type Selection = { kind: 'router'; id: RouterId } | { kind: 'link'; id: LinkId }

export interface EditorState {
  topology: Topology
  selection: Selection | null
  /** IDs for the next router and link; they only grow, so IDs of removed elements are never reused. */
  nextRouterId: RouterId
  nextLinkId: LinkId
}

export type LinkChanges = Partial<Pick<Link, 'bandwidthKbps' | 'delayUs' | 'cost'>>
export type TopologyChanges = Partial<Pick<Topology, 'name' | 'referenceBandwidthKbps'>>

export type EditorAction =
  | { type: 'addRouter'; x: number; y: number }
  | { type: 'moveRouter'; id: RouterId; x: number; y: number }
  | { type: 'renameRouter'; id: RouterId; name: string }
  | { type: 'removeRouter'; id: RouterId }
  | { type: 'addLink'; a: RouterId; b: RouterId }
  | { type: 'updateLink'; id: LinkId; changes: LinkChanges }
  | { type: 'removeLink'; id: LinkId }
  | { type: 'updateTopology'; changes: TopologyChanges }
  | { type: 'select'; selection: Selection | null }
  | { type: 'load'; topology: Topology }

export function initialEditorState(topology: Topology = emptyTopology()): EditorState {
  return { topology, selection: null, nextRouterId: nextRouterId(topology), nextLinkId: nextLinkId(topology) }
}

/** Reports whether the changes keep the link valid (the same rules as the backend validation). */
export function isValidLinkChange(changes: LinkChanges): boolean {
  const { bandwidthKbps, delayUs, cost } = changes
  return (
    (bandwidthKbps === undefined || (Number.isInteger(bandwidthKbps) && bandwidthKbps > 0)) &&
    (delayUs === undefined || (Number.isInteger(delayUs) && delayUs >= 0)) &&
    (cost === undefined || cost === AUTO_COST || (Number.isInteger(cost) && cost >= MIN_COST && cost <= MAX_COST))
  )
}

function isValidTopologyChange(changes: TopologyChanges): boolean {
  const ref = changes.referenceBandwidthKbps
  return ref === undefined || (Number.isInteger(ref) && ref > 0)
}

function withTopology(state: EditorState, topology: Topology): EditorState {
  return { ...state, topology }
}

function mapRouter(topology: Topology, id: RouterId, update: (r: Router) => Router): Topology {
  return { ...topology, routers: topology.routers.map((r) => (r.id === id ? update(r) : r)) }
}

/**
 * Applies an action. Invalid actions (unknown IDs, a self-loop or duplicate link, values the
 * backend would reject) leave the state unchanged.
 */
export function editorReducer(state: EditorState, action: EditorAction): EditorState {
  const { topology } = state

  switch (action.type) {
    case 'addRouter': {
      const id = state.nextRouterId
      const router: Router = { id, name: `R${id}`, x: Math.round(action.x), y: Math.round(action.y) }
      return {
        ...state,
        topology: { ...topology, routers: [...topology.routers, router] },
        selection: { kind: 'router', id },
        nextRouterId: id + 1,
      }
    }

    case 'moveRouter':
      return withTopology(
        state,
        mapRouter(topology, action.id, (r) => ({ ...r, x: Math.round(action.x), y: Math.round(action.y) })),
      )

    case 'renameRouter':
      return withTopology(state, mapRouter(topology, action.id, (r) => ({ ...r, name: action.name })))

    case 'removeRouter': {
      if (!topology.routers.some((r) => r.id === action.id)) return state
      const removedLinks = new Set(
        topology.links.filter((l) => l.a === action.id || l.b === action.id).map((l) => l.id),
      )
      const selection = state.selection
      const selectionRemoved =
        (selection?.kind === 'router' && selection.id === action.id) ||
        (selection?.kind === 'link' && removedLinks.has(selection.id))
      return {
        ...state,
        topology: {
          ...topology,
          routers: topology.routers.filter((r) => r.id !== action.id),
          links: topology.links.filter((l) => !removedLinks.has(l.id)),
        },
        selection: selectionRemoved ? null : selection,
      }
    }

    case 'addLink': {
      const { a, b } = action
      const exists = (id: RouterId) => topology.routers.some((r) => r.id === id)
      if (a === b || !exists(a) || !exists(b) || findLink(topology, a, b)) return state
      const link: Link = {
        id: state.nextLinkId,
        a,
        b,
        bandwidthKbps: DEFAULT_LINK_BANDWIDTH_KBPS,
        delayUs: DEFAULT_LINK_DELAY_US,
        cost: AUTO_COST,
      }
      return {
        ...state,
        topology: { ...topology, links: [...topology.links, link] },
        selection: { kind: 'link', id: link.id },
        nextLinkId: link.id + 1,
      }
    }

    case 'updateLink':
      if (!isValidLinkChange(action.changes)) return state
      return withTopology(state, {
        ...topology,
        links: topology.links.map((l) => (l.id === action.id ? { ...l, ...action.changes } : l)),
      })

    case 'removeLink': {
      const selection =
        state.selection?.kind === 'link' && state.selection.id === action.id ? null : state.selection
      return {
        ...state,
        topology: { ...topology, links: topology.links.filter((l) => l.id !== action.id) },
        selection,
      }
    }

    case 'updateTopology':
      if (!isValidTopologyChange(action.changes)) return state
      return withTopology(state, { ...topology, ...action.changes })

    case 'select':
      return { ...state, selection: action.selection }

    case 'load':
      return initialEditorState(action.topology)
  }
}
