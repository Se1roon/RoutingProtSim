import { describe, expect, it } from 'vitest'
import { emptyTopology, type Topology } from '../model/topology'
import { parseTopologyFile, serializeTopology, topologyFileName } from './fileIO'

const triangle: Topology = {
  ...emptyTopology('triangle'),
  routers: [
    { id: 1, name: 'R1', x: 0, y: 0 },
    { id: 2, name: 'R2', x: 100, y: 0 },
  ],
  links: [{ id: 1, a: 1, b: 2, bandwidthKbps: 100_000, delayUs: 1000, cost: 0 }],
}

describe('serializeTopology', () => {
  it('round-trips through parseTopologyFile', () => {
    expect(parseTopologyFile(serializeTopology(triangle))).toEqual(triangle)
  })

  it('uses the backend layout: 2-space indentation and a trailing newline', () => {
    const text = serializeTopology(emptyTopology())
    expect(text).toBe(
      '{\n  "version": 1,\n  "name": "",\n  "referenceBandwidthKbps": 100000,\n  "routers": [],\n  "links": []\n}\n',
    )
  })
})

describe('topologyFileName', () => {
  it.each([
    ['triangle', 'triangle.json'],
    ['  my lab  ', 'my-lab.json'],
    ['sieć szkieletowa', 'sieć-szkieletowa.json'],
    ['a/b\\c:d', 'a-b-c-d.json'],
    ['', 'topology.json'],
    ['...', 'topology.json'],
  ])('%j -> %s', (name, file) => {
    expect(topologyFileName(emptyTopology(name))).toBe(file)
  })
})

describe('parseTopologyFile', () => {
  it('reports invalid JSON', () => {
    expect(() => parseTopologyFile('{"version": ')).toThrow(/not valid JSON/)
  })
})
