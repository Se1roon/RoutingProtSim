import { type Tool, TOOLS } from './tools'

interface ToolbarProps {
  tool: Tool
  onToolChange: (tool: Tool) => void
  onNew: () => void
  onGenerate: () => void
  onOpen: () => void
  onSave: () => void
}

export function Toolbar({ tool, onToolChange, onNew, onGenerate, onOpen, onSave }: ToolbarProps) {
  return (
    <div className="toolbar" role="toolbar" aria-label="Editor tools">
      {TOOLS.map((t) => (
        <button
          key={t.id}
          type="button"
          className={`toolbar__button${t.id === tool ? ' toolbar__button--active' : ''}`}
          aria-pressed={t.id === tool}
          title={`${t.label} (${t.key.toUpperCase()})`}
          onClick={() => onToolChange(t.id)}
        >
          {t.label}
          <kbd className="toolbar__key">{t.key.toUpperCase()}</kbd>
        </button>
      ))}

      <div className="toolbar__group">
        <button type="button" className="toolbar__button" onClick={onNew}>
          New
        </button>
        <button type="button" className="toolbar__button" onClick={onGenerate}>
          Generate…
        </button>
        <button type="button" className="toolbar__button" title="Open a JSON file (Ctrl+O)" onClick={onOpen}>
          Open…
        </button>
        <button type="button" className="toolbar__button" title="Save as a JSON file (Ctrl+S)" onClick={onSave}>
          Save
        </button>
      </div>
    </div>
  )
}
