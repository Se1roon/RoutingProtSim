import { useId, useState } from 'react'
import { bestUnit, formatNumber, parseNumber, type Unit } from '../model/units'

interface NumberUnitFieldProps {
  label: string
  /** Current value in base units (units[0]). */
  value: number
  units: Unit[]
  /** Returns an error message for an invalid value (in base units), or null. */
  validate: (value: number) => string | null
  /** Called only with valid values. */
  onChange: (value: number) => void
  /** Values (in base units) offered as quick-pick buttons. */
  presets?: { value: number; label: string }[]
}

/**
 * Numeric input with a unit selector. The text is kept locally, so the user can type
 * intermediate or invalid values; only valid whole values in base units are passed on.
 */
export function NumberUnitField({ label, value, units, validate, onChange, presets }: NumberUnitFieldProps) {
  const id = useId()
  const display = (v: number) => {
    const unit = bestUnit(v, units)
    return { text: formatNumber(v / unit.factor), unit }
  }
  const [text, setText] = useState(() => display(value).text)
  const [unit, setUnit] = useState(() => display(value).unit)

  const toBase = (t: string, u: Unit) => parseNumber(t) * u.factor
  const check = (t: string, u: Unit): string | null => {
    const exact = toBase(t, u)
    if (Number.isNaN(exact)) return 'Enter a number.'
    if (Math.abs(exact - Math.round(exact)) > 1e-6) {
      return units[0].label ? `Must be a whole number of ${units[0].label}.` : 'Must be a whole number.'
    }
    return validate(Math.round(exact))
  }

  // Follow value changes made elsewhere (e.g. a preset), but not the ones this field just made.
  const [prevValue, setPrevValue] = useState(value)
  if (value !== prevValue) {
    setPrevValue(value)
    if (Math.round(toBase(text, unit)) !== value) {
      const d = display(value)
      setText(d.text)
      setUnit(d.unit)
    }
  }

  const update = (t: string, u: Unit) => {
    setText(t)
    setUnit(u)
    const base = Math.round(toBase(t, u))
    if (check(t, u) === null && base !== value) onChange(base)
  }

  const error = check(text, unit)

  return (
    <div className="field">
      <label className="field__label" htmlFor={id}>
        {label}
      </label>
      <div className="field__row">
        <input
          id={id}
          className="field__input"
          type="text"
          inputMode="decimal"
          aria-invalid={error !== null}
          value={text}
          onChange={(e) => update(e.target.value, unit)}
        />
        {units.length > 1 && (
          <select
            className="field__unit"
            aria-label={`${label} unit`}
            value={unit.label}
            onChange={(e) => update(text, units.find((u) => u.label === e.target.value) ?? unit)}
          >
            {units.map((u) => (
              <option key={u.label}>{u.label}</option>
            ))}
          </select>
        )}
      </div>
      {presets && (
        <div className="field__presets">
          {presets.map((p) => (
            <button
              key={p.value}
              type="button"
              className={`field__preset${p.value === value ? ' field__preset--active' : ''}`}
              onClick={() => onChange(p.value)}
            >
              {p.label}
            </button>
          ))}
        </div>
      )}
      {error && <p className="field__error">{error}</p>}
    </div>
  )
}
