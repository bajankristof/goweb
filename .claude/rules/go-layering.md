---
paths:
  - "**/*.go"
---

# Go layering

The package roles table is in ADR 1 (`docs/adr/0001-application-architecture.md`); these are the rules that keep it true.

- Packages live at the repo root.
- Name packages for what they serve, not the protocol (`restapi`, `api`). Protocol-level tools any role can use are `middleware` and `httpserver`.
- `platform` only wires: infrastructure and clients (built eagerly, since building one doesn't connect), then the database and stores, then services, all as fields on `Platform`. No business rules.
- A role (`api`, later a `worker`) is a package named after it whose `NewHandler(p)` takes the platform; `goweb start` runs roles. Long-running loops belong to the role that needs them.
- `config` types reach only `cmd/goweb`, `platform`, the role `NewHandler`s and `*test` helper packages. Everything else gets option functions translated from config (`auth.WithSessionMaxAge`).
- Services are the application layer for every role. A method that hands out secrets without a principal check lives on its own type, so only roles given that type can call it.
- Domain packages import no transport (handlers, routers). `net/http` as data is fine where the domain is inherently about HTTP requests.
- Each domain owns its types, `Store` interface, errors and `Service`; a new transport adds `<domain>/<domain><transport>` beside the existing ones.
