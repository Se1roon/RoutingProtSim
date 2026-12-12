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

| Directory   | Contents                                                       |
|-------------|----------------------------------------------------------------|
| `backend/`  | Go – network model, algorithms, generators, simulator, HTTP API |
| `frontend/` | TypeScript + React + Vite – user interface                      |
| `docs/`     | Project documentation                                           |

## Requirements

- Go 1.23+
- Node.js 22+

Build and run instructions will be added together with the project scaffolding.
