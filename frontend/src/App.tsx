import { useState } from 'react'
import { BackendStatus } from './components/BackendStatus'
import { TopologyEditor } from './editor/TopologyEditor'

type Panel = 'editor' | 'simulator'

const PANELS: { id: Panel; label: string }[] = [
  { id: 'editor', label: 'Topology Editor' },
  { id: 'simulator', label: 'Simulator' },
]

function App() {
  const [panel, setPanel] = useState<Panel>('editor')

  return (
    <div className="app">
      <header className="app__header">
        <h1 className="app__title">RoutingProtSim</h1>
        <nav className="app__tabs">
          {PANELS.map((p) => (
            <button
              key={p.id}
              type="button"
              className={`app__tab${p.id === panel ? ' app__tab--active' : ''}`}
              onClick={() => setPanel(p.id)}
            >
              {p.label}
            </button>
          ))}
        </nav>
        <BackendStatus />
      </header>

      <main className="app__main">
        {/* Kept mounted while hidden, so the drawn topology survives switching tabs. */}
        <div className="app__panel" hidden={panel !== 'editor'}>
          <TopologyEditor />
        </div>
        {panel === 'simulator' && <p className="placeholder">Large-scale protocol simulator – coming soon.</p>}
      </main>
    </div>
  )
}

export default App
