// Units for displaying and entering values stored in base units (kbps, µs).

export interface Unit {
  label: string
  /** Number of base units in one unit. */
  factor: number
}

export const BANDWIDTH_UNITS: Unit[] = [
  { label: 'kbps', factor: 1 },
  { label: 'Mbps', factor: 1_000 },
  { label: 'Gbps', factor: 1_000_000 },
]

export const DELAY_UNITS: Unit[] = [
  { label: 'µs', factor: 1 },
  { label: 'ms', factor: 1_000 },
]

/** The largest unit in which the value is at least 1 (the smallest unit for 0). */
export function bestUnit(value: number, units: Unit[]): Unit {
  return [...units].reverse().find((u) => Math.abs(value) >= u.factor) ?? units[0]
}

/** Formats a number with at most 3 decimal places and no trailing zeros. */
export function formatNumber(value: number): string {
  return String(Number(value.toFixed(3)))
}

export function formatWithUnit(value: number, units: Unit[]): string {
  const unit = bestUnit(value, units)
  return `${formatNumber(value / unit.factor)} ${unit.label}`
}

export const formatBandwidth = (kbps: number) => formatWithUnit(kbps, BANDWIDTH_UNITS)
export const formatDelay = (us: number) => formatWithUnit(us, DELAY_UNITS)

/** Parses user input, accepting a decimal comma; returns NaN for empty or invalid input. */
export function parseNumber(text: string): number {
  const trimmed = text.trim().replace(',', '.')
  return trimmed === '' ? Number.NaN : Number(trimmed)
}
