import type { Dispatch } from 'react'
import {
  AUTO_COST,
  DEFAULT_REFERENCE_BANDWIDTH_KBPS,
  effectiveCost,
  type Link,
  MAX_COST,
  MIN_COST,
  type Router,
  type Topology,
} from '../model/topology'
import { BANDWIDTH_UNITS, DELAY_UNITS, formatBandwidth } from '../model/units'
import type { EditorAction, EditorState } from './editorState'
import { NumberUnitField } from './NumberUnitField'

const COST_UNITS = [{ label: '', factor: 1 }]

const LINK_BANDWIDTH_PRESETS = [10_000, 100_000, 1_000_000, 10_000_000, 100_000_000].map((value) => ({
  value,
  label: formatBandwidth(value),
}))

const REFERENCE_PRESETS = [DEFAULT_REFERENCE_BANDWIDTH_KBPS, 1_000_000, 10_000_000, 100_000_000].map((value) => ({
  value,
  label: formatBandwidth(value),
}))

const positive = (what: string) => (v: number) => (v > 0 ? null : `${what} must be greater than 0.`)
const notNegative = (what: string) => (v: number) => (v >= 0 ? null : `${what} cannot be negative.`)
const costInRange = (v: number) =>
  v >= MIN_COST && v <= MAX_COST ? null : `Cost must be between ${MIN_COST} and ${MAX_COST}.`

interface PanelProps {
  state: EditorState
  dispatch: Dispatch<EditorAction>
}

export function PropertiesPanel({ state, dispatch }: PanelProps) {
  const { topology, selection } = state
  let content
  if (selection?.kind === 'router') {
    const router = topology.routers.find((r) => r.id === selection.id)
    if (router) content = <RouterProperties key={router.id} router={router} topology={topology} dispatch={dispatch} />
  } else if (selection?.kind === 'link') {
    const link = topology.links.find((l) => l.id === selection.id)
    if (link) content = <LinkProperties key={link.id} link={link} topology={topology} dispatch={dispatch} />
  }
  return (
    <aside className="properties" aria-label="Properties">
      {content ?? <TopologyProperties topology={topology} dispatch={dispatch} />}
    </aside>
  )
}

function routerName(topology: Topology, id: number): string {
  return topology.routers.find((r) => r.id === id)?.name || `#${id}`
}

function TopologyProperties({ topology, dispatch }: { topology: Topology; dispatch: Dispatch<EditorAction> }) {
  return (
    <>
      <h2 className="properties__title">Topology</h2>
      <div className="field">
        <label className="field__label" htmlFor="topology-name">
          Name
        </label>
        <input
          id="topology-name"
          className="field__input"
          value={topology.name ?? ''}
          placeholder="Untitled"
          onChange={(e) => dispatch({ type: 'updateTopology', changes: { name: e.target.value } })}
        />
      </div>
      <NumberUnitField
        label="Reference bandwidth"
        value={topology.referenceBandwidthKbps}
        units={BANDWIDTH_UNITS}
        validate={positive('Reference bandwidth')}
        presets={REFERENCE_PRESETS}
        onChange={(v) => dispatch({ type: 'updateTopology', changes: { referenceBandwidthKbps: v } })}
      />
      <p className="properties__note">
        Automatic link cost = reference bandwidth / link bandwidth, at least {MIN_COST}.
      </p>
      <dl className="properties__facts">
        <dt>Routers</dt>
        <dd>{topology.routers.length}</dd>
        <dt>Links</dt>
        <dd>{topology.links.length}</dd>
      </dl>
      <p className="properties__note">Select a router or link to edit it.</p>
    </>
  )
}

interface RouterPropertiesProps {
  router: Router
  topology: Topology
  dispatch: Dispatch<EditorAction>
}

function RouterProperties({ router, topology, dispatch }: RouterPropertiesProps) {
  const links = topology.links.filter((l) => l.a === router.id || l.b === router.id)
  return (
    <>
      <h2 className="properties__title">Router {router.name}</h2>
      <div className="field">
        <label className="field__label" htmlFor="router-name">
          Name
        </label>
        <input
          id="router-name"
          className="field__input"
          value={router.name}
          onChange={(e) => dispatch({ type: 'renameRouter', id: router.id, name: e.target.value })}
        />
      </div>
      <dl className="properties__facts">
        <dt>ID</dt>
        <dd>{router.id}</dd>
        <dt>Position</dt>
        <dd>
          {router.x}, {router.y}
        </dd>
      </dl>

      <h3 className="properties__subtitle">Links ({links.length})</h3>
      {links.length === 0 ? (
        <p className="properties__note">No links. Use “Add link” (L) to connect this router.</p>
      ) : (
        <ul className="properties__list">
          {links.map((l) => (
            <li key={l.id}>
              <button type="button" onClick={() => dispatch({ type: 'select', selection: { kind: 'link', id: l.id } })}>
                <span>to {routerName(topology, l.a === router.id ? l.b : l.a)}</span>
                <span className="properties__muted">
                  {formatBandwidth(l.bandwidthKbps)} · cost {effectiveCost(l, topology.referenceBandwidthKbps)}
                </span>
              </button>
            </li>
          ))}
        </ul>
      )}

      <button
        type="button"
        className="properties__delete"
        onClick={() => dispatch({ type: 'removeRouter', id: router.id })}
      >
        Delete router
      </button>
    </>
  )
}

interface LinkPropertiesProps {
  link: Link
  topology: Topology
  dispatch: Dispatch<EditorAction>
}

function LinkProperties({ link, topology, dispatch }: LinkPropertiesProps) {
  const update = (changes: Partial<Link>) => dispatch({ type: 'updateLink', id: link.id, changes })
  const auto = link.cost === AUTO_COST
  const cost = effectiveCost(link, topology.referenceBandwidthKbps)
  const selectRouter = (id: number) => dispatch({ type: 'select', selection: { kind: 'router', id } })

  return (
    <>
      <h2 className="properties__title">
        Link {routerName(topology, link.a)} – {routerName(topology, link.b)}
      </h2>
      <dl className="properties__facts">
        <dt>ID</dt>
        <dd>{link.id}</dd>
        <dt>Endpoints</dt>
        <dd>
          <button type="button" className="properties__link" onClick={() => selectRouter(link.a)}>
            {routerName(topology, link.a)}
          </button>
          {' – '}
          <button type="button" className="properties__link" onClick={() => selectRouter(link.b)}>
            {routerName(topology, link.b)}
          </button>
        </dd>
      </dl>

      <NumberUnitField
        label="Bandwidth"
        value={link.bandwidthKbps}
        units={BANDWIDTH_UNITS}
        validate={positive('Bandwidth')}
        presets={LINK_BANDWIDTH_PRESETS}
        onChange={(v) => update({ bandwidthKbps: v })}
      />
      <NumberUnitField
        label="Propagation delay"
        value={link.delayUs}
        units={DELAY_UNITS}
        validate={notNegative('Delay')}
        onChange={(v) => update({ delayUs: v })}
      />

      <div className="field">
        <span className="field__label">Cost</span>
        <label className="field__checkbox">
          <input
            type="checkbox"
            checked={auto}
            onChange={(e) => update({ cost: e.target.checked ? AUTO_COST : cost })}
          />
          Automatic (from bandwidth)
        </label>
        {auto ? (
          <p className="properties__note">
            {formatBandwidth(topology.referenceBandwidthKbps)} / {formatBandwidth(link.bandwidthKbps)} →{' '}
            <strong>{cost}</strong>
          </p>
        ) : (
          <NumberUnitField
            label="Manual cost"
            value={link.cost}
            units={COST_UNITS}
            validate={costInRange}
            onChange={(v) => update({ cost: v })}
          />
        )}
      </div>

      <button type="button" className="properties__delete" onClick={() => dispatch({ type: 'removeLink', id: link.id })}>
        Delete link
      </button>
    </>
  )
}
