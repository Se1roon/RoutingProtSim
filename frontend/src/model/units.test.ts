import { describe, expect, it } from 'vitest'
import { BANDWIDTH_UNITS, bestUnit, formatBandwidth, formatDelay, formatNumber, parseNumber } from './units'

describe('bestUnit', () => {
  it.each([
    [0, 'kbps'],
    [64, 'kbps'],
    [999, 'kbps'],
    [1000, 'Mbps'],
    [1544, 'Mbps'],
    [100_000_000, 'Gbps'],
  ])('%i kbps -> %s', (value, label) => {
    expect(bestUnit(value, BANDWIDTH_UNITS).label).toBe(label)
  })
})

describe('formatting', () => {
  it.each([
    [64, '64 kbps'],
    [1544, '1.544 Mbps'],
    [100_000, '100 Mbps'],
    [10_000_000, '10 Gbps'],
  ])('bandwidth %i kbps -> %s', (kbps, text) => {
    expect(formatBandwidth(kbps)).toBe(text)
  })

  it.each([
    [0, '0 µs'],
    [250, '250 µs'],
    [1000, '1 ms'],
    [12_345, '12.345 ms'],
  ])('delay %i µs -> %s', (us, text) => {
    expect(formatDelay(us)).toBe(text)
  })

  it('rounds to 3 decimal places without trailing zeros', () => {
    expect(formatNumber(1.23456)).toBe('1.235')
    expect(formatNumber(2.5)).toBe('2.5')
    expect(formatNumber(3)).toBe('3')
  })
})

describe('parseNumber', () => {
  it('accepts dot and comma decimals', () => {
    expect(parseNumber('1.5')).toBe(1.5)
    expect(parseNumber(' 1,5 ')).toBe(1.5)
  })
  it('returns NaN for empty or invalid input', () => {
    expect(parseNumber('')).toBeNaN()
    expect(parseNumber('   ')).toBeNaN()
    expect(parseNumber('abc')).toBeNaN()
  })
})
