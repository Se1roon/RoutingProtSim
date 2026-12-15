import { type ChangeEvent, useEffect, useReducer, useRef, useState } from 'react'
import { ApiError, validateTopology } from '../api/client'
import { emptyTopology, type RouterId, type Topology } from '../model/topology'
import { EditorCanvas } from './EditorCanvas'
import { GenerateDialog } from './GenerateDialog'
import { editorReducer, initialEditorState } from './editorState'
import { downloadTopology, parseTopologyFile } from './fileIO'
import { type Notice, NoticeBanner } from './NoticeBanner'
import { PropertiesPanel } from './PropertiesPanel'
import { Toolbar } from './Toolbar'
import { type Tool, TOOLS } from './tools'
import './editor.css'

function isTextInput(target: EventTarget | null): boolean {
  return (
    target instanceof HTMLElement &&
    (target.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(target.tagName))
  )
}

export function TopologyEditor() {
  const [state, dispatch] = useReducer(editorReducer, undefined, () => initialEditorState())
  const [tool, setTool] = useState<Tool>('select')
  const [pendingLink, setPendingLink] = useState<RouterId | null>(null)
  const [notice, setNotice] = useState<Notice | null>(null)
  // Incremented to make the canvas fit the view to the topology.
  const [fitSignal, setFitSignal] = useState(0)
  const [generateOpen, setGenerateOpen] = useState(false)
  const rootRef = useRef<HTMLDivElement>(null)
  const fileInputRef = useRef<HTMLInputElement>(null)

  const changeTool = (t: Tool) => {
    setTool(t)
    setPendingLink(null)
  }

  const load = (topology: Topology) => {
    dispatch({ type: 'load', topology })
    setPendingLink(null)
    setFitSignal((n) => n + 1)
  }

  const newTopology = () => {
    const { routers, links } = state.topology
    if ((routers.length > 0 || links.length > 0) && !window.confirm('Discard the current topology?')) return
    load(emptyTopology())
    setNotice(null)
  }

  const onGenerated = (topology: Topology) => {
    const { routers, links } = state.topology
    if ((routers.length > 0 || links.length > 0) && !window.confirm('Replace the current topology?')) return
    load(topology)
    setGenerateOpen(false)
    setNotice({
      kind: 'info',
      text: `Generated ${topology.name}: ${topology.routers.length} routers, ${topology.links.length} links.`,
    })
  }

  const save = () => downloadTopology(state.topology)
  const open = () => fileInputRef.current?.click()

  const onFileChosen = async (e: ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    e.target.value = '' // allow choosing the same file again
    if (!file) return
    try {
      const data = parseTopologyFile(await file.text())
      const { connected } = await validateTopology(data)
      const topology = data as Topology
      load(topology)
      setNotice({
        kind: connected ? 'info' : 'warning',
        text:
          `Opened ${file.name}: ${topology.routers.length} routers, ${topology.links.length} links.` +
          (connected ? '' : ' The network is not connected – some routers cannot reach each other.'),
      })
    } catch (err) {
      if (err instanceof ApiError) {
        setNotice({ kind: 'error', text: `${file.name} was not opened: ${err.message}.`, issues: err.issues })
      } else if (err instanceof TypeError) {
        setNotice({ kind: 'error', text: `${file.name} was not opened: the backend is not reachable to validate it.` })
      } else {
        setNotice({ kind: 'error', text: `${file.name} was not opened. ${err instanceof Error ? err.message : ''}` })
      }
    }
  }

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      // offsetParent is null while the editor tab is hidden.
      if (rootRef.current?.offsetParent === null || generateOpen) return

      if ((e.ctrlKey || e.metaKey) && !e.altKey && ['s', 'o'].includes(e.key.toLowerCase())) {
        e.preventDefault()
        if (e.key.toLowerCase() === 's') downloadTopology(state.topology)
        else fileInputRef.current?.click()
        return
      }
      if (isTextInput(e.target) || e.ctrlKey || e.metaKey || e.altKey) return

      const shortcut = TOOLS.find((t) => t.key === e.key.toLowerCase())
      if (shortcut) {
        setTool(shortcut.id)
        setPendingLink(null)
      } else if (e.key === 'Escape') {
        if (pendingLink !== null) setPendingLink(null)
        else dispatch({ type: 'select', selection: null })
      } else if ((e.key === 'Delete' || e.key === 'Backspace') && state.selection) {
        const { kind, id } = state.selection
        dispatch(kind === 'router' ? { type: 'removeRouter', id } : { type: 'removeLink', id })
      } else {
        return
      }
      e.preventDefault()
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [generateOpen, pendingLink, state.selection, state.topology])

  const hint =
    pendingLink !== null
      ? 'Click the second router to create the link (Esc to cancel).'
      : TOOLS.find((t) => t.id === tool)?.hint

  return (
    <div className="editor" ref={rootRef}>
      <Toolbar
        tool={tool}
        onToolChange={changeTool}
        onNew={newTopology}
        onGenerate={() => setGenerateOpen(true)}
        onOpen={open}
        onSave={save}
      />
      <GenerateDialog open={generateOpen} onClose={() => setGenerateOpen(false)} onGenerated={onGenerated} />
      <input ref={fileInputRef} type="file" accept=".json,application/json" hidden onChange={onFileChosen} />
      <EditorCanvas
        state={state}
        dispatch={dispatch}
        tool={tool}
        pendingLink={pendingLink}
        onPendingLinkChange={setPendingLink}
        fitSignal={fitSignal}
      />
      {notice && (
        <div className="editor__notice">
          <NoticeBanner notice={notice} onClose={() => setNotice(null)} />
        </div>
      )}
      <PropertiesPanel state={state} dispatch={dispatch} />
      <footer className="editor__status">
        <span>
          {state.topology.routers.length} routers · {state.topology.links.length} links
        </span>
        <span className="editor__hint">{hint}</span>
      </footer>
    </div>
  )
}
