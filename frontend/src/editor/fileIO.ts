// Saving and opening topology files (the backend JSON format).

import type { Topology } from '../model/topology'

/** Serializes like the backend (2-space indentation, trailing newline). */
export function serializeTopology(topology: Topology): string {
  return `${JSON.stringify(topology, null, 2)}\n`
}

/** File name derived from the topology name, keeping letters (also non-ASCII) and digits. */
export function topologyFileName(topology: Topology): string {
  const slug = (topology.name ?? '')
    .trim()
    .replace(/[^\p{L}\p{N}_.-]+/gu, '-')
    .replace(/^[-.]+|[-.]+$/g, '')
  return `${slug || 'topology'}.json`
}

/** Offers the topology as a file download. */
export function downloadTopology(topology: Topology): void {
  const blob = new Blob([serializeTopology(topology)], { type: 'application/json' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = topologyFileName(topology)
  a.click()
  URL.revokeObjectURL(url)
}

/** Parses file contents; the result still has to be validated by the backend. */
export function parseTopologyFile(text: string): unknown {
  try {
    return JSON.parse(text)
  } catch (err) {
    throw new Error(`The file is not valid JSON: ${err instanceof Error ? err.message : String(err)}`, {
      cause: err,
    })
  }
}
