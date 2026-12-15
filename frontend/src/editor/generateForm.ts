// Form model of the "Generate topology" dialog: field values as typed, validation, request spec.

import type { GenerateSpec, TopologyKind } from '../api/client'
import { parseNumber } from '../model/units'

/** The editor is meant for small networks; larger ones belong to the simulator panel. */
export const MAX_EDITOR_ROUTERS = 200

export const TOPOLOGY_KINDS: { kind: TopologyKind; label: string; description: string }[] = [
  { kind: 'ring', label: 'Ring', description: 'Routers connected in a cycle.' },
  { kind: 'grid', label: '2D grid', description: 'Each router linked to its right and lower neighbour.' },
  { kind: 'full-mesh', label: 'Full mesh', description: 'Every router linked to every other one.' },
  { kind: 'random', label: 'Random (connected)', description: 'Random spanning tree plus random links.' },
  {
    kind: 'barabasi-albert',
    label: 'Barabási–Albert',
    description: 'Scale-free: a few hubs, many routers with few links.',
  },
  { kind: 'hierarchical', label: 'Hierarchical', description: 'Core, distribution and access tiers.' },
]

export const GENERATOR_REFERENCE_PRESETS = [100_000, 1_000_000, 10_000_000, 100_000_000]

export interface GenerateForm {
  kind: TopologyKind
  routers: string
  avgDegree: string
  m: string
  seed: string
  referenceBandwidthKbps: number
}

export type GenerateFormErrors = Partial<Record<'routers' | 'avgDegree' | 'm' | 'seed', string>>

export const DEFAULT_GENERATE_FORM: GenerateForm = {
  kind: 'ring',
  routers: '10',
  avgDegree: '3',
  m: '2',
  seed: '1',
  referenceBandwidthKbps: 100_000_000,
}

const isWhole = (v: number) => Number.isInteger(v)

/** Validates the form and builds the request; the backend checks kind-specific limits too. */
export function buildGenerateSpec(form: GenerateForm): { spec: GenerateSpec } | { errors: GenerateFormErrors } {
  const errors: GenerateFormErrors = {}
  const routers = parseNumber(form.routers)
  const avgDegree = parseNumber(form.avgDegree)
  const m = parseNumber(form.m)
  const seed = parseNumber(form.seed)

  if (!isWhole(routers) || routers < 2 || routers > MAX_EDITOR_ROUTERS) {
    errors.routers = `Enter a whole number from 2 to ${MAX_EDITOR_ROUTERS}.`
  }
  if (form.kind === 'random' && (Number.isNaN(avgDegree) || avgDegree < 0)) {
    errors.avgDegree = 'Enter a number of at least 0.'
  }
  if (form.kind === 'barabasi-albert' && (!isWhole(m) || m < 1)) {
    errors.m = 'Enter a whole number of at least 1.'
  }
  if (!isWhole(seed) || seed < 0 || !Number.isSafeInteger(seed)) {
    errors.seed = 'Enter a whole number of at least 0.'
  }
  if (Object.keys(errors).length > 0) return { errors }

  const spec: GenerateSpec = {
    kind: form.kind,
    routers,
    seed,
    referenceBandwidthKbps: form.referenceBandwidthKbps,
  }
  if (form.kind === 'random') spec.avgDegree = avgDegree
  if (form.kind === 'barabasi-albert') spec.m = m
  return { spec }
}
