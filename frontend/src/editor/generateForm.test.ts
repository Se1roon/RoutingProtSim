import { describe, expect, it } from 'vitest'
import { buildGenerateSpec, DEFAULT_GENERATE_FORM, type GenerateForm, MAX_EDITOR_ROUTERS } from './generateForm'

const form = (changes: Partial<GenerateForm>): GenerateForm => ({ ...DEFAULT_GENERATE_FORM, ...changes })

describe('buildGenerateSpec', () => {
  it('builds the default request', () => {
    expect(buildGenerateSpec(DEFAULT_GENERATE_FORM)).toEqual({
      spec: { kind: 'ring', routers: 10, seed: 1, referenceBandwidthKbps: 100_000_000 },
    })
  })

  it('sends avgDegree only for random graphs and m only for Barabási–Albert', () => {
    expect(buildGenerateSpec(form({ kind: 'random', avgDegree: '2,5' }))).toMatchObject({
      spec: { kind: 'random', avgDegree: 2.5 },
    })
    expect(buildGenerateSpec(form({ kind: 'barabasi-albert', m: '3' }))).toMatchObject({
      spec: { kind: 'barabasi-albert', m: 3 },
    })
    const grid = buildGenerateSpec(form({ kind: 'grid' }))
    expect(grid).not.toHaveProperty('spec.avgDegree')
    expect(grid).not.toHaveProperty('spec.m')
  })

  it.each([
    ['routers', { routers: '' }],
    ['routers', { routers: '1' }],
    ['routers', { routers: '4.5' }],
    ['routers', { routers: String(MAX_EDITOR_ROUTERS + 1) }],
    ['avgDegree', { kind: 'random' as const, avgDegree: '-1' }],
    ['m', { kind: 'barabasi-albert' as const, m: '0' }],
    ['seed', { seed: '-3' }],
    ['seed', { seed: 'abc' }],
  ])('reports an invalid %s', (field, changes) => {
    const result = buildGenerateSpec(form(changes))
    expect(result).toHaveProperty(`errors.${field}`)
  })

  it('ignores parameters of other kinds', () => {
    expect(buildGenerateSpec(form({ kind: 'ring', avgDegree: 'x', m: 'y' }))).toHaveProperty('spec')
  })
})
