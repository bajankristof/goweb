# 1. Application architecture

- **Status:** Accepted
- **Date:** 2026-12-08

## Context

goweb is a template for web apps. Its first layout had four problems:

- HTTP code was tangled with domain logic, especially in `auth`.
- API responses reused the domain structs.
- `auth` owned other domains' stores, so dependencies pointed both ways.
- Adding a second transport, such as gRPC, would have meant reworking every domain.

## Decision

### Packages

| Package | Role |
| --- | --- |
| `goweb` (root) | `Error`, `ErrorCode`, `Errorf`, `ErrorCodeOf`, `ErrorMessageOf`, and `Version` (set via ldflags). It imports only the stdlib and `uuid`. |
| `config` | TOML + env loading. Config validation belongs here and nowhere else. |
| `platform` | Everything built from config, in order: infrastructure (JWT signer, OIDC registry), then the DB, stores and unit of work, then every service, all as fields on `Platform`. No business rules. |
| `api` | The API role: `NewHandler(p)` builds the chi router, its middleware stack and its full route table, mounting REST now and any later API transport (GraphQL) beside it. Every role (`api`, later a `worker`) is a package named after it that takes the platform. |
| `httpserver` | `New(handler, addr, ...Option)` and `Run(ctx)`: listening, optional TLS, timeouts and graceful shutdown for any role's listener. |
| `user`, `session`, `auth`, `oidc` | Domain packages. Each owns its types, its `Store` interface, its errors and its `Service`. |
| `principal` | A leaf package: `Principal{UserID, SessionID}`, `NewContext`, `FromContext`, `Require`. |
| `sqlstore` | Postgres store adapters, generated with sqlc. Migrations use goose and are embedded. |
| `restapi` | The REST API's client-safe wire types, shared by the server and a future Go client, plus its JSON codec and `URLParamUUID`. It imports nothing from inside the module except `restapi/jsend`. |
| `restapi/jsend` | The JSend envelope, `Write`, and `WriteError`, the one place that maps errors to HTTP statuses. |
| `middleware` | HTTP middleware any server can use, one per file: `RequestID`, `RequestLogger` (queries redacted), `BrowserDefaults` (`nosniff`, frame `DENY`, `same-origin` referrer), `HSTS(maxAge)`, `CacheControl(directive)` and `RouteLabels` (names the span after the matched chi route and labels spans and metrics with `http.route`). Middleware names are nouns for what they add. |
| `cookieutil`, `urlutil` | Transport-agnostic HTTP helpers: cookie naming, and `Absolute` (built from `public_url`, falling back to the request) and `SafePath` (rejects anything that isn't a same-origin path). |
| `<domain>/<domain>http` | HTTP handler constructors (`GetCurrentHandler`, `SignInHandler`, …) plus `newAPI*` conversions to the `restapi` types, in `restapi.go`. |
| `cmd/goweb` | The CLI: loads config, builds the platform and runs roles. `goweb start` runs the API; `--[no-]migrate` overrides `auto_migrate`. Each role's server is a `Runnable` (`Run(ctx)` serves until the context ends, then shuts down); a project that adds a second role adds `--[no-]<role>` flags to select them. |

Domain packages never import a transport. A new transport adds `<domain>/<domain><transport>` packages next to the existing ones and leaves the domain packages alone.

### Errors

- Domain errors are `*goweb.Error` values carrying an `ErrorCode`; their messages are lowercase English and shown to clients as is.
- Each transport has a single mapper from code to status. Anything that isn't a `*goweb.Error` becomes `INTERNAL` / `"internal error"`.
- `auth` logs security events itself: Warn for anomalies, Info for the audit trail.

### Authentication

- Sessions use opaque tokens, stored hashed. The cookie is `__Host-auth_session` (HttpOnly, SameSite=Strict, `auth_session` on plain HTTP), and it is checked on every request.
- The idle timeout is 30 days and slides with `last_seen_at`. The absolute lifetime is 90 days.
- Each sign-in issues a fresh token. Tokens are never rotated during a session.
- Sign-in uses OIDC with PKCE. The flow state lives in a short-lived signed JWT cookie (`auth_flow`). Discovery is lazy and kept once it succeeds.
- A failed sign-in redirects to `/signin?error=EXPIRED|DENIED|NOT_ALLOWED|EMAIL_EXISTS|FAILED`: the flow ran out, the user cancelled at the provider, the account may not sign in, the email already belongs to another account, or anything else, including tampering. Only the browser-facing auth routes do this; API routes return JSend errors.
- `/auth/signin/{provider}?return_to=/path` brings the user back to the page they were on. `authhttp` accepts only same-origin paths (checked with `urlutil.SafePath`), keeps the value in a short-lived `auth_return_to` cookie next to `auth_flow`, and passes it on to `/signin?error=…` when sign-in fails.
- A user has many identities, keyed by `(issuer, subject)`. Email is unique among active users. Accounts are never linked by email automatically: signing in through another provider with an email that already has an account is refused (`EMAIL_EXISTS`), and linking will be an explicit action.
- `authhttp.SessionAuth` only attaches a principal, from the session cookie. Services enforce authentication with `principal.Require`, so the check is the same for every transport.

### Telemetry

- OpenTelemetry. `platform` installs the tracer and meter providers through `autoexport`, configured only by the standard `OTEL_*` environment variables and a no-op when `OTEL_TRACES_EXPORTER` or `OTEL_METRICS_EXPORTER` is unset. Servers are wrapped in `otelhttp`.

### Conventions

The coding conventions that follow from this architecture (declaration order, signatures, services and stores, errors, HTTP, tests, SQL) are kept as path-scoped rules in `.claude/rules/`, which are the single source for them.

## Consequences

- Adding a transport or a domain is mechanical, and the import graph stays acyclic.
- Instant revocation costs one indexed DB read per authenticated request.
- Messages are lowercase and English-only. Clients that want friendlier or translated text switch on `code`.
