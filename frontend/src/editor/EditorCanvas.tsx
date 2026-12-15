import { type Dispatch, type PointerEvent, useEffect, useMemo, useRef, useState } from 'react'
import { effectiveCost, type Link, type Router, type RouterId } from '../model/topology'
import type { EditorAction, EditorState } from './editorState'
import type { Tool } from './tools'
import { fitToView, IDENTITY, type Point, screenToWorld, type Viewport, zoomAt } from './viewport'

const ROUTER_RADIUS = 18
const GRID_SIZE = 50
const ZOOM_STEP = 1.25

type Drag =
  | { kind: 'router'; id: RouterId; dx: number; dy: number }
  | { kind: 'pan'; startX: number; startY: number; origin: Viewport }

interface EditorCanvasProps {
  state: EditorState
  dispatch: Dispatch<EditorAction>
  tool: Tool
  /** First router of a link being drawn with the add-link tool. */
  pendingLink: RouterId | null
  onPendingLinkChange: (id: RouterId | null) => void
  /** Fits the view to the topology whenever this number changes (e.g. after loading a file). */
  fitSignal: number
}

export function EditorCanvas({
  state,
  dispatch,
  tool,
  pendingLink,
  onPendingLinkChange,
  fitSignal,
}: EditorCanvasProps) {
  const { topology, selection } = state
  const svgRef = useRef<SVGSVGElement>(null)
  const drag = useRef<Drag | null>(null)
  const [viewport, setViewport] = useState<Viewport>(IDENTITY)
  const [cursor, setCursor] = useState<Point | null>(null)

  const routersById = useMemo(() => new Map(topology.routers.map((r) => [r.id, r])), [topology.routers])

  // React registers wheel listeners as passive, so preventDefault (to stop page scrolling)
  // needs a native listener.
  useEffect(() => {
    const svg = svgRef.current
    if (!svg) return
    const onWheel = (e: WheelEvent) => {
      e.preventDefault()
      const rect = svg.getBoundingClientRect()
      const p = { x: e.clientX - rect.left, y: e.clientY - rect.top }
      setViewport((v) => zoomAt(v, p, Math.exp(-e.deltaY * 0.0015)))
    }
    svg.addEventListener('wheel', onWheel, { passive: false })
    return () => svg.removeEventListener('wheel', onWheel)
  }, [])

  const screenPoint = (e: { clientX: number; clientY: number }): Point => {
    const rect = svgRef.current!.getBoundingClientRect()
    return { x: e.clientX - rect.left, y: e.clientY - rect.top }
  }
  const worldPoint = (e: { clientX: number; clientY: number }) => screenToWorld(viewport, screenPoint(e))

  const startDrag = (e: PointerEvent, d: Drag) => {
    drag.current = d
    svgRef.current?.setPointerCapture(e.pointerId)
  }
  const startPan = (e: PointerEvent) =>
    startDrag(e, { kind: 'pan', startX: e.clientX, startY: e.clientY, origin: viewport })

  const zoomCentered = (factor: number) => {
    const rect = svgRef.current!.getBoundingClientRect()
    setViewport((v) => zoomAt(v, { x: rect.width / 2, y: rect.height / 2 }, factor))
  }
  const fit = () => {
    const rect = svgRef.current!.getBoundingClientRect()
    setViewport(fitToView(topology.routers, rect.width, rect.height))
  }

  // Fit once per new fitSignal value, not on every later topology change.
  const handledFitSignal = useRef(0)
  useEffect(() => {
    if (fitSignal === handledFitSignal.current) return
    handledFitSignal.current = fitSignal
    const rect = svgRef.current!.getBoundingClientRect()
    setViewport(fitToView(topology.routers, rect.width, rect.height))
  }, [fitSignal, topology.routers])

  const onBackgroundPointerDown = (e: PointerEvent) => {
    if (e.button === 1) return startPan(e)
    if (e.button !== 0) return
    switch (tool) {
      case 'add-router': {
        const p = worldPoint(e)
        dispatch({ type: 'addRouter', x: p.x, y: p.y })
        return
      }
      case 'select':
        dispatch({ type: 'select', selection: null })
        break
      case 'add-link':
        onPendingLinkChange(null)
        break
    }
    startPan(e)
  }

  const onRouterPointerDown = (e: PointerEvent, router: Router) => {
    e.stopPropagation()
    if (e.button === 1) return startPan(e)
    if (e.button !== 0) return
    switch (tool) {
      case 'delete':
        dispatch({ type: 'removeRouter', id: router.id })
        return
      case 'add-link':
        if (pendingLink === null) {
          onPendingLinkChange(router.id)
          setCursor(worldPoint(e))
        } else {
          dispatch({ type: 'addLink', a: pendingLink, b: router.id })
          onPendingLinkChange(null)
        }
        return
      default: {
        dispatch({ type: 'select', selection: { kind: 'router', id: router.id } })
        const p = worldPoint(e)
        startDrag(e, { kind: 'router', id: router.id, dx: router.x - p.x, dy: router.y - p.y })
      }
    }
  }

  const onLinkPointerDown = (e: PointerEvent, link: Link) => {
    e.stopPropagation()
    if (e.button === 1) return startPan(e)
    if (e.button !== 0) return
    if (tool === 'delete') dispatch({ type: 'removeLink', id: link.id })
    else dispatch({ type: 'select', selection: { kind: 'link', id: link.id } })
  }

  const onPointerMove = (e: PointerEvent) => {
    const d = drag.current
    if (d?.kind === 'router') {
      const p = worldPoint(e)
      dispatch({ type: 'moveRouter', id: d.id, x: p.x + d.dx, y: p.y + d.dy })
    } else if (d?.kind === 'pan') {
      setViewport({ ...d.origin, x: d.origin.x + e.clientX - d.startX, y: d.origin.y + e.clientY - d.startY })
    }
    if (pendingLink !== null) setCursor(worldPoint(e))
  }

  const endDrag = () => {
    drag.current = null
  }

  const pendingRouter = pendingLink !== null ? routersById.get(pendingLink) : undefined
  const grid = GRID_SIZE * viewport.scale

  return (
    <div className="canvas">
      <svg
        ref={svgRef}
        className={`canvas__svg canvas__svg--${tool}`}
        onPointerDown={onBackgroundPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={endDrag}
        onPointerCancel={endDrag}
      >
        <defs>
          <pattern id="canvas-grid" width={grid} height={grid} x={viewport.x} y={viewport.y} patternUnits="userSpaceOnUse">
            <circle cx={1} cy={1} r={1} className="canvas__grid-dot" />
          </pattern>
        </defs>
        <rect width="100%" height="100%" fill="url(#canvas-grid)" />

        <g transform={`translate(${viewport.x} ${viewport.y}) scale(${viewport.scale})`}>
          {topology.links.map((link) => {
            const a = routersById.get(link.a)
            const b = routersById.get(link.b)
            if (!a || !b) return null
            const selected = selection?.kind === 'link' && selection.id === link.id
            return (
              <g
                key={link.id}
                className={`link${selected ? ' link--selected' : ''}`}
                onPointerDown={(e) => onLinkPointerDown(e, link)}
              >
                <line className="link__hit" x1={a.x} y1={a.y} x2={b.x} y2={b.y} />
                <line className="link__line" x1={a.x} y1={a.y} x2={b.x} y2={b.y} />
                <text className="link__label" x={(a.x + b.x) / 2} y={(a.y + b.y) / 2}>
                  {effectiveCost(link, topology.referenceBandwidthKbps)}
                </text>
              </g>
            )
          })}

          {pendingRouter && cursor && (
            <line className="link--pending" x1={pendingRouter.x} y1={pendingRouter.y} x2={cursor.x} y2={cursor.y} />
          )}

          {topology.routers.map((router) => {
            const selected = selection?.kind === 'router' && selection.id === router.id
            const pending = router.id === pendingLink
            return (
              <g
                key={router.id}
                className={`router${selected ? ' router--selected' : ''}${pending ? ' router--pending' : ''}`}
                transform={`translate(${router.x} ${router.y})`}
                onPointerDown={(e) => onRouterPointerDown(e, router)}
              >
                <circle className="router__body" r={ROUTER_RADIUS} />
                <text className="router__label" y={ROUTER_RADIUS + 14}>
                  {router.name}
                </text>
              </g>
            )
          })}
        </g>
      </svg>

      {topology.routers.length === 0 && (
        <p className="canvas__empty">Choose “Add router” (R) and click on the canvas to start.</p>
      )}

      <div className="canvas__controls">
        <button type="button" title="Zoom in" onClick={() => zoomCentered(ZOOM_STEP)}>+</button>
        <button type="button" title="Zoom out" onClick={() => zoomCentered(1 / ZOOM_STEP)}>−</button>
        <button type="button" title="Fit to view" onClick={fit}>Fit</button>
        <span className="canvas__zoom">{Math.round(viewport.scale * 100)}%</span>
      </div>
    </div>
  )
}
