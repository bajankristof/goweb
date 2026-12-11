# goweb

A template for Go web apps: Go backend, React frontend.

## Where decisions live

- `docs/adr/`: code architecture. ADR 1 (packages, layering, error model, authentication, telemetry) applies to all Go code; ADR 2 plans API key authentication.
- `frontend/AGENTS.md`: frontend conventions.

## Conventions

- Coding conventions are path-scoped rules in `.claude/rules/`: `go.md` (files, comments, signatures, services, errors, telemetry), `go-layering.md`, `go-http.md`, `go-tests.md` and `sql.md`. Claude loads them automatically; other agents read the file for the area they touch.

## Sandbox

- Run outside the sandbox: `pnpm install`, `go get` and `go mod tidy` (checksum cache), `git commit` (writes `.git/`) and `docker`.
