import { afterEach, describe, expect, it, vi } from 'vitest'
import { emptyTopology } from '../model/topology'
import { ApiError, computeSpf, generateTopology, validateTopology } from './client'

function mockFetch(status: number, body: unknown) {
  const fetchMock = vi.fn().mockResolvedValue(
    new Response(typeof body === 'string' ? body : JSON.stringify(body), { status }),
  )
  vi.stubGlobal('fetch', fetchMock)
  return fetchMock
}

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('computeSpf', () => {
  it('posts the topology, source and trace flag', async () => {
    const topology = emptyTopology()
    const fetchMock = mockFetch(200, { source: 1, routers: [], order: [], routes: [] })

    const result = await computeSpf(topology, 1, true)

    expect(result.source).toBe(1)
    const [url, init] = fetchMock.mock.calls[0]
    expect(url).toBe('/api/spf')
    expect(init.method).toBe('POST')
    expect(JSON.parse(init.body)).toEqual({ topology, source: 1, trace: true })
  })
})

describe('generateTopology', () => {
  it('posts the spec to the generate endpoint', async () => {
    const fetchMock = mockFetch(200, emptyTopology())
    await generateTopology({ kind: 'ring', routers: 5 })

    const [url, init] = fetchMock.mock.calls[0]
    expect(url).toBe('/api/topology/generate')
    expect(JSON.parse(init.body)).toEqual({ kind: 'ring', routers: 5 })
  })
})

describe('errors', () => {
  it('exposes the message and validation issues', async () => {
    mockFetch(422, { error: 'invalid topology', issues: [{ linkId: 3, message: 'bad link' }] })

    const err = await computeSpf(emptyTopology(), 1).catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect(err).toMatchObject({ status: 422, message: 'invalid topology', issues: [{ linkId: 3, message: 'bad link' }] })
  })

  it('falls back to the status text when the body is not JSON', async () => {
    mockFetch(502, 'Bad Gateway')

    const err = await generateTopology({ kind: 'ring', routers: 5 }).catch((e: unknown) => e)
    expect(err).toBeInstanceOf(ApiError)
    expect(err).toMatchObject({ status: 502, issues: [] })
  })
})

describe('validateTopology', () => {
  it('posts the topology as the request body', async () => {
    const fetchMock = mockFetch(200, { valid: true, connected: false })
    const topology = emptyTopology()

    await expect(validateTopology(topology)).resolves.toEqual({ valid: true, connected: false })
    const [url, init] = fetchMock.mock.calls[0]
    expect(url).toBe('/api/topology/validate')
    expect(JSON.parse(init.body)).toEqual(topology)
  })
})
