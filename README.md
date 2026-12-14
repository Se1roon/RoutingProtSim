# RoutingProtSim

A browser-based simulator for analysing and comparing interior gateway routing protocols.

The application consists of two panels:

1. **Topology editor & algorithm visualisation** – build a network by hand (routers, links,
   link bandwidth / delay / cost) and watch the shortest-path algorithm run step by step.
2. **Simulator** – generate large topologies (hundreds to thousands of routers) and run a
   discrete-event simulation of routing protocols, measuring convergence time, control traffic
   (message count and bytes) and route quality, including after link failures.

The first version focuses on link-state routing (OSPF-like: LSA flooding, LSDB, SPF).
Distance-vector (RIP) and advanced distance-vector (EIGRP) protocols are planned.

## Architecture

The Go backend holds all the logic and exposes it as a JSON API under `/api`.
The React frontend is a pure user interface on top of that API.

```
backend/              Go module "routingprotsim"
  cmd/server/         HTTP server entry point
  internal/api/       HTTP handlers (JSON API)
  internal/topology/  network model: topology, validation, JSON format, graph
  internal/pq/        priority queues
frontend/             TypeScript + React + Vite
  src/api/            typed client for the backend API
  src/components/     React components
scripts/              development helper scripts (PowerShell)
docs/                 project documentation
```

During development the Vite dev server proxies `/api/*` requests to the Go server, so the
frontend always uses relative URLs.

### Data flow

A network has two representations:

- **`Topology`** – the editable, serializable description used by the editor, files and the API.
  Routers and links are referred to by stable IDs.
- **`Graph`** – a compact, read-only structure built from a valid topology and used by the
  algorithms. Routers and links are addressed by dense indices `0..n-1`, adjacency is stored in
  compressed sparse row (CSR) form and link costs are precomputed.

```
      Editor               Generator              JSON file
       │                     │                     │ Decode()
       └─────────────────────┼─────────────────────┘
                             ▼
                ┌─────────────────────────┐
                │        Topology         │  Router{ID, Name, X, Y}
                │  (editing, JSON, API)   │  Link{ID, A, B, BandwidthKbps, DelayUs, Cost}
                └─────────────────────────┘
                             │  NewGraph()  ── Validate() first ──► *ValidationError
                             ▼                                      (list of Issues → the editor
                ┌─────────────────────────┐                          highlights the elements)
                │          Graph          │  indices 0..n-1, CSR adjacency,
                │       (read-only)       │  Edge{To, Link, Cost}
                └─────────────────────────┘
                   │                    │
                   ▼                    ▼
              Dijkstra              Simulator
       + pq.IndexedMinHeap          per-router state in slices
                   │
                   ▼
       result in indices ──► mapped back to IDs ──► JSON to the frontend
```

IDs are used at the boundary (API, files, editor) and indices inside the algorithms; the
translation happens only at that boundary (`Graph.RouterIndex(id)` / `Graph.Router(i).ID`).

## Requirements

- Go 1.23+
- Node.js 22+

## Running locally

Start both servers with one command (Ctrl+C stops both):

```powershell
.\scripts\dev.ps1
```

Then open http://localhost:5173. The indicator in the top-right corner shows whether the
backend is reachable.

Or run them separately in two terminals:

```powershell
cd backend;  go run ./cmd/server            # API on http://localhost:8080
cd frontend; npm install; npm run dev       # UI  on http://localhost:5173
```

## Checks

Run all formatting checks, linters and tests before committing:

```powershell
.\scripts\check.ps1
```

This runs `gofmt`, `go vet`, `go test` for the backend and `oxlint`, TypeScript type checking
and Vitest unit tests (`npm test`) for the frontend.
