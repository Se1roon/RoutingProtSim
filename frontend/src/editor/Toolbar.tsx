import { type Tool, TOOLS } from './tools'

interface ToolbarProps {
  tool: Tool
  onToolChange: (tool: Tool) => void
}

export function Toolbar({ tool, onToolChange }: ToolbarProps) {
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
    </div>
  )
}
