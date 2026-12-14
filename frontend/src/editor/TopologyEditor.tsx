import { useEffect, useReducer, useRef, useState } from 'react'
import type { RouterId } from '../model/topology'
import { EditorCanvas } from './EditorCanvas'
import { editorReducer, initialEditorState } from './editorState'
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
  const rootRef = useRef<HTMLDivElement>(null)

  const changeTool = (t: Tool) => {
    setTool(t)
    setPendingLink(null)
  }

  useEffect(() => {
    const onKeyDown = (e: KeyboardEvent) => {
      // offsetParent is null while the editor tab is hidden.
      if (rootRef.current?.offsetParent === null || isTextInput(e.target) || e.ctrlKey || e.metaKey || e.altKey) return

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
  }, [pendingLink, state.selection])

  const hint =
    pendingLink !== null
      ? 'Click the second router to create the link (Esc to cancel).'
      : TOOLS.find((t) => t.id === tool)?.hint

  return (
    <div className="editor" ref={rootRef}>
      <Toolbar tool={tool} onToolChange={changeTool} />
      <EditorCanvas
        state={state}
        dispatch={dispatch}
        tool={tool}
        pendingLink={pendingLink}
        onPendingLinkChange={setPendingLink}
      />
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
