// Typed client for the Go backend. All endpoints live under /api; in development Vite proxies
// them to the Go server.

import type { Issue, LinkId, RouterId, Topology } from '../model/topology'

export class ApiError extends Error {
  readonly status: number
  /** Problems of an invalid topology (HTTP 422), empty otherwise. */
  readonly issues: Issue[]

  constructor(status: number, message: string, issues: Issue[] = []) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.issues = issues
  }
}

interface ErrorBody {
  error?: string
  issues?: Issue[]
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`/api${path}`, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...init?.headers },
  })
  if (!res.ok) {
    const body = (await res.json().catch(() => ({}))) as ErrorBody
    throw new ApiError(res.status, body.error ?? `${res.status} ${res.statusText}`, body.issues ?? [])
  }
  return (await res.json()) as T
}

function post<T>(path: string, body: unknown, signal?: AbortSignal): Promise<T> {
  return request<T>(path, { method: 'POST', body: JSON.stringify(body), signal })
}

// ---------- GET /api/health ----------

export interface HealthResponse {
  status: string
}

export function getHealth(signal?: AbortSignal): Promise<HealthResponse> {
  return request<HealthResponse>('/health', { signal })
}

// ---------- POST /api/spf ----------

export type StepKind =
  | 'start'
  | 'select'
  | 'skip'
  | 'discover'
  | 'decrease'
  | 'tie-win'
  | 'tie-lose'
  | 'no-improve'
  | 'done'

/** Shortest-path result for one router; null means "none" or "unreachable". */
export interface SpfRouter {
  id: RouterId
  distance: number | null
  parent: RouterId | null
  parentLink: LinkId | null
}

export interface SpfRoute {
  destination: RouterId
  nextHop: RouterId
  link: LinkId
  cost: number
}

export interface SpfQueueItem {
  router: RouterId
  distance: number
}

/** One step of Dijkstra's algorithm; fields that do not apply to the kind are null. */
export interface SpfStep {
  kind: StepKind
  router: RouterId | null
  neighbor: RouterId | null
  link: LinkId | null
  distance: number | null
  previousDistance: number | null
  previousParent: RouterId | null
  queue: SpfQueueItem[]
}

export interface SpfResult {
  source: RouterId
  routers: SpfRouter[]
  order: RouterId[]
  routes: SpfRoute[]
  steps?: SpfStep[]
}

export function computeSpf(
  topology: Topology,
  source: RouterId,
  trace = false,
  signal?: AbortSignal,
): Promise<SpfResult> {
  return post<SpfResult>('/spf', { topology, source, trace }, signal)
}

// ---------- POST /api/topology/generate ----------

export type TopologyKind = 'ring' | 'grid' | 'full-mesh' | 'random' | 'barabasi-albert' | 'hierarchical'

export interface LinkParams {
  bandwidthsKbps: number[]
  minDelayUs: number
  maxDelayUs: number
}

/** Omitted fields take the backend defaults (topogen.DefaultSpec). */
export interface GenerateSpec {
  kind: TopologyKind
  routers: number
  avgDegree?: number
  m?: number
  seed?: number
  links?: Partial<LinkParams>
  referenceBandwidthKbps?: number
}

export function generateTopology(spec: GenerateSpec, signal?: AbortSignal): Promise<Topology> {
  return post<Topology>('/topology/generate', spec, signal)
}

// ---------- POST /api/topology/validate ----------

export interface ValidateResult {
  valid: boolean
  connected: boolean
}

/**
 * Validates a topology, e.g. one read from a file. Resolves for a valid topology; rejects with an
 * ApiError carrying the issues (status 422) for an invalid one.
 */
export function validateTopology(topology: unknown, signal?: AbortSignal): Promise<ValidateResult> {
  return post<ValidateResult>('/topology/validate', topology, signal)
}
