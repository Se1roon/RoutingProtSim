// Network model, mirroring backend/internal/topology. The JSON format is shared with the backend.

export type RouterId = number
export type LinkId = number

export interface Router {
  id: RouterId
  name: string
  x: number
  y: number
}

/** Bidirectional point-to-point link; parameters apply to both directions. */
export interface Link {
  id: LinkId
  a: RouterId
  b: RouterId
  bandwidthKbps: number
  /** One-way propagation delay in microseconds. */
  delayUs: number
  /** Routing cost; AUTO_COST (0) means derived from the bandwidth. */
  cost: number
}

export interface Topology {
  version: number
  name?: string
  referenceBandwidthKbps: number
  routers: Router[]
  links: Link[]
}

/** A problem found by the backend validation; points to the offending router or link. */
export interface Issue {
  routerId?: RouterId
  linkId?: LinkId
  message: string
}

export const FORMAT_VERSION = 1
export const AUTO_COST = 0
export const MIN_COST = 1
export const MAX_COST = 65535
/** 100 Mbps, the Cisco IOS default for OSPF. */
export const DEFAULT_REFERENCE_BANDWIDTH_KBPS = 100_000

export function emptyTopology(name = ''): Topology {
  return {
    version: FORMAT_VERSION,
    name,
    referenceBandwidthKbps: DEFAULT_REFERENCE_BANDWIDTH_KBPS,
    routers: [],
    links: [],
  }
}

/** OSPF formula: reference / bandwidth (integer division), clamped to [MIN_COST, MAX_COST]. */
export function costFromBandwidth(bandwidthKbps: number, referenceBandwidthKbps: number): number {
  if (bandwidthKbps <= 0) return MAX_COST
  const cost = Math.floor(referenceBandwidthKbps / bandwidthKbps)
  return Math.min(MAX_COST, Math.max(MIN_COST, cost))
}

export function effectiveCost(link: Link, referenceBandwidthKbps: number): number {
  return link.cost === AUTO_COST ? costFromBandwidth(link.bandwidthKbps, referenceBandwidthKbps) : link.cost
}

export function nextRouterId(topology: Topology): RouterId {
  return topology.routers.reduce((max, r) => Math.max(max, r.id), 0) + 1
}

export function nextLinkId(topology: Topology): LinkId {
  return topology.links.reduce((max, l) => Math.max(max, l.id), 0) + 1
}

/** Returns the link between routers a and b in either direction. */
export function findLink(topology: Topology, a: RouterId, b: RouterId): Link | undefined {
  return topology.links.find((l) => (l.a === a && l.b === b) || (l.a === b && l.b === a))
}
