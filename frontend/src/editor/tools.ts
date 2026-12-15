export type Tool = 'select' | 'add-router' | 'add-link' | 'delete'

export interface ToolInfo {
  id: Tool
  label: string
  /** Keyboard shortcut. */
  key: string
  hint: string
}

export const TOOLS: ToolInfo[] = [
  { id: 'select', label: 'Select', key: 'v', hint: 'Click to select, drag routers to move them, drag the background to pan.' },
  { id: 'add-router', label: 'Add router', key: 'r', hint: 'Click on the canvas to place a router.' },
  { id: 'add-link', label: 'Add link', key: 'l', hint: 'Click two routers to connect them.' },
  { id: 'delete', label: 'Delete', key: 'd', hint: 'Click a router or link to delete it.' },
]
