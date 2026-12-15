import { type FormEvent, useEffect, useRef, useState } from 'react'
import { ApiError, generateTopology, type TopologyKind } from '../api/client'
import type { Topology } from '../model/topology'
import { formatBandwidth } from '../model/units'
import {
  buildGenerateSpec,
  DEFAULT_GENERATE_FORM,
  GENERATOR_REFERENCE_PRESETS,
  type GenerateForm,
  type GenerateFormErrors,
  MAX_EDITOR_ROUTERS,
  TOPOLOGY_KINDS,
} from './generateForm'

interface GenerateDialogProps {
  open: boolean
  onClose: () => void
  onGenerated: (topology: Topology) => void
}

export function GenerateDialog({ open, onClose, onGenerated }: GenerateDialogProps) {
  const dialogRef = useRef<HTMLDialogElement>(null)
  const [form, setForm] = useState<GenerateForm>(DEFAULT_GENERATE_FORM)
  const [errors, setErrors] = useState<GenerateFormErrors>({})
  const [serverError, setServerError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    const dialog = dialogRef.current
    if (!dialog) return
    if (open && !dialog.open) dialog.showModal()
    else if (!open && dialog.open) dialog.close()
  }, [open])

  const set = (changes: Partial<GenerateForm>) => setForm((f) => ({ ...f, ...changes }))

  const submit = async (e: FormEvent) => {
    e.preventDefault()
    const result = buildGenerateSpec(form)
    if ('errors' in result) {
      setErrors(result.errors)
      return
    }
    setErrors({})
    setServerError(null)
    setBusy(true)
    try {
      onGenerated(await generateTopology(result.spec))
    } catch (err) {
      setServerError(err instanceof ApiError ? err.message : 'The backend is not reachable.')
    } finally {
      setBusy(false)
    }
  }

  const kindInfo = TOPOLOGY_KINDS.find((k) => k.kind === form.kind)

  return (
    <dialog ref={dialogRef} className="dialog" onClose={onClose}>
      <form onSubmit={submit} noValidate>
        <h2 className="dialog__title">Generate topology</h2>

        <div className="field">
          <label className="field__label" htmlFor="gen-kind">
            Type
          </label>
          <select
            id="gen-kind"
            className="field__input"
            value={form.kind}
            onChange={(e) => set({ kind: e.target.value as TopologyKind })}
          >
            {TOPOLOGY_KINDS.map((k) => (
              <option key={k.kind} value={k.kind}>
                {k.label}
              </option>
            ))}
          </select>
          <p className="properties__note">{kindInfo?.description}</p>
        </div>

        <TextField
          id="gen-routers"
          label={`Routers (2–${MAX_EDITOR_ROUTERS})`}
          value={form.routers}
          error={errors.routers}
          onChange={(v) => set({ routers: v })}
        />
        {form.kind === 'random' && (
          <TextField
            id="gen-degree"
            label="Average links per router"
            value={form.avgDegree}
            error={errors.avgDegree}
            onChange={(v) => set({ avgDegree: v })}
          />
        )}
        {form.kind === 'barabasi-albert' && (
          <TextField
            id="gen-m"
            label="Links of each new router (m)"
            value={form.m}
            error={errors.m}
            onChange={(v) => set({ m: v })}
          />
        )}

        <div className="field">
          <label className="field__label" htmlFor="gen-seed">
            Seed
          </label>
          <div className="field__row">
            <input
              id="gen-seed"
              className="field__input"
              inputMode="numeric"
              aria-invalid={errors.seed !== undefined}
              value={form.seed}
              onChange={(e) => set({ seed: e.target.value })}
            />
            <button
              type="button"
              className="toolbar__button"
              onClick={() => set({ seed: String(Math.floor(Math.random() * 1_000_000)) })}
            >
              Random
            </button>
          </div>
          {errors.seed && <p className="field__error">{errors.seed}</p>}
          <p className="properties__note">The same seed always gives the same topology.</p>
        </div>

        <div className="field">
          <label className="field__label" htmlFor="gen-reference">
            Reference bandwidth
          </label>
          <select
            id="gen-reference"
            className="field__input"
            value={form.referenceBandwidthKbps}
            onChange={(e) => set({ referenceBandwidthKbps: Number(e.target.value) })}
          >
            {GENERATOR_REFERENCE_PRESETS.map((v) => (
              <option key={v} value={v}>
                {formatBandwidth(v)}
              </option>
            ))}
          </select>
          <p className="properties__note">Links get 100 Mbps, 1 Gbps or 10 Gbps at random.</p>
        </div>

        {serverError && <p className="field__error">{serverError}</p>}

        <div className="dialog__actions">
          <button type="button" className="toolbar__button" onClick={onClose}>
            Cancel
          </button>
          <button type="submit" className="toolbar__button toolbar__button--active" disabled={busy}>
            {busy ? 'Generating…' : 'Generate'}
          </button>
        </div>
      </form>
    </dialog>
  )
}

interface TextFieldProps {
  id: string
  label: string
  value: string
  error?: string
  onChange: (value: string) => void
}

function TextField({ id, label, value, error, onChange }: TextFieldProps) {
  return (
    <div className="field">
      <label className="field__label" htmlFor={id}>
        {label}
      </label>
      <input
        id={id}
        className="field__input"
        inputMode="decimal"
        aria-invalid={error !== undefined}
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
      {error && <p className="field__error">{error}</p>}
    </div>
  )
}
