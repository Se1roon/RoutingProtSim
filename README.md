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
frontend/             TypeScript + React + Vite
  src/api/            typed client for the backend API
  src/components/     React components
scripts/              development helper scripts (PowerShell)
docs/                 project documentation
```

During development the Vite dev server proxies `/api/*` requests to the Go server, so the
frontend always uses relative URLs.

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

This runs `gofmt`, `go vet`, `go test` for the backend and `oxlint` + TypeScript type checking
for the frontend.
