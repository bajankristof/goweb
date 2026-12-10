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
| `httpserver` | The HTTP transport: `NewHandler(p)` builds the chi router and its full route table. Later transports (a job worker) sit beside it and also take the platform. |
| `user`, `session`, `auth`, `oidc` | Domain packages. Each owns its types, its `Store` interface, its errors and its `Service`. |
| `principal` | A leaf package: `Principal{UserID, SessionID}`, `NewContext`, `FromContext`, `Require`. |
| `sqlstore` | Postgres store adapters, generated with sqlc. Migrations use goose and are embedded. |
| `httpapi` | Client-safe wire types, shared by the server and a future Go client. It imports nothing from inside the module. |
| `httpapi/jsend` | The JSend envelope, `Write`, and `WriteError`, the one place that maps errors to HTTP statuses. |
| `httpapi/middleware` | `Authenticate`, `RequestID`, `SecurityHeaders`. |
| `httpapi/urlutil` | `Absolute` (built from `public_url`, falling back to the request) and `SafePath` (rejects anything that isn't a same-origin path). |
| `<domain>/<domain>http` | HTTP handler constructors (`GetCurrentHandler`, `SignInHandler`, …) plus `newAPI*` conversions to the `httpapi` types. |
| `cmd/goweb` | The CLI: loads config, builds the platform and runs a transport. |

Domain packages never import a transport. A new transport adds `<domain>/<domain><transport>` packages next to the existing ones and leaves the domain packages alone.

### Errors

- Domain sentinels are `goweb.Errorf(code, "lowercase message")`. Each message is a valid Go error string and is also shown to clients as is.
- A package-level `Err…` var exists only when callers may match it with `errors.Is`. One-off transport errors are built inline. An error's message spells out its name (`ErrProviderNotFound` → "provider not found").
- Sentinel names describe a condition (`ErrNotFound`, `ErrInvalidFlow`) or use the bare noun of the failing operation (`ErrDiscovery`, like `strconv.ErrSyntax`), never a `Failed` suffix. Errors live in the package's main file.
- Each transport has a single mapper from code to status. Anything that isn't a `*goweb.Error` becomes `INTERNAL` / `"internal error"`.
- Wrap errors as `"verb noun: %w"`. Stores turn driver errors into domain errors.
- Log once, at the boundary: `INTERNAL` errors at Error level, everything else at Debug at most. `auth` logs security events itself: Warn for anomalies, Info for the audit trail.

### Authentication

- Sessions use opaque tokens, stored hashed. The cookie is `__Host-auth_session` (HttpOnly, SameSite=Strict, `auth_session` on plain HTTP), and it is checked on every request.
- The idle timeout is 30 days and slides with `last_seen_at`. The absolute lifetime is 90 days.
- Each sign-in issues a fresh token. Tokens are never rotated during a session.
- Sign-in uses OIDC with PKCE. The flow state lives in a short-lived signed JWT cookie (`auth_flow`). Discovery is lazy and kept once it succeeds.
- A failed sign-in redirects to `/signin?error=EXPIRED|DENIED|NOT_ALLOWED|EMAIL_EXISTS|FAILED`: the flow ran out, the user cancelled at the provider, the account may not sign in, the email already belongs to another account, or anything else, including tampering. Only the browser-facing auth routes do this; API routes return JSend errors.
- `/auth/signin/{provider}?return_to=/path` brings the user back to the page they were on. `authhttp` accepts only same-origin paths (checked with `urlutil.SafePath`), keeps the value in a short-lived `auth_return_to` cookie next to `auth_flow`, and passes it on to `/signin?error=…` when sign-in fails.
- A user has many identities, keyed by `(issuer, subject)`. Email is unique among active users. Accounts are never linked by email automatically: signing in through another provider with an email that already has an account is refused (`EMAIL_EXISTS`), and linking will be an explicit action.
- `middleware.Authenticate`, which each `*http` package wraps with its own credential reader (`authhttp.Authenticate`), only attaches a principal. Services enforce authentication with `principal.Require`, so the check is the same for every transport.

### Conventions

- Service inputs: positional arguments, or an `<Op>Input` struct (raw, unvalidated caller input) when there are more than two. Stores receive validated values: a `Draft` to create and a `Patch` to change part of an entity, prefixed with the entity when a package has several (`OrganizationDraft`). Optional fields are `null.Value[T]`. Outputs: domain types and multiple returns, no `Result` structs.
- Domain types carry no JSON tags.
- `<package>.go` holds the domain types, exported errors and the `Store` interface; constants and helpers only the service uses live in `service.go`.
- Struct fields that hold dependencies are named package + type (`UserStore`, `JWTSigner`, `AuthService`).
- A function that takes a single service names it `svc`; one that takes several names each one explicitly.
- Handler constructors are named `<Verb>Handler`. Required dependencies are positional, optional settings are `...Option`.
- A transaction within one store goes through that store's own `Tx(ctx context.Context, fn func(Store) error) error`, which runs `fn` with the store bound to a new transaction, or with itself when it is already inside one. A unit of work is used only when a write spans several stores.
- Request bodies are decoded with `render.Bind`: request types in `httpapi` implement `render.Binder`, and handlers wrap a failure in `httpapi.ErrInvalidBody` (`INVALID`). Success statuses other than 200 are set with `render.Status` before `jsend.Write`. `httpapi` installs `httpapi.Decode` and `httpapi.Respond` as `render.Decode` and `render.Respond` in its `init`, so bodies use `encoding/json/v2` and unknown members are rejected. Input validation lives in the domain; `Bind` only decodes.
- Path IDs are parsed with `httpapi.URLParamUUID(r, name)`, where `name` is the handler package's `Param…` constant.
- Indexes and constraints follow Postgres's default naming, as suffixes: `<table>_<columns>_idx`, `_key` for unique, `_pkey`, `_fkey`, `_check`.

### Declaration order

The base is the Uber Go Style Guide's *Function Grouping and Ordering* and *Group Similar Declarations*. Within a file:

1. `const` blocks, then `var` blocks, with sentinel errors as the first `var` block. An enum's constants follow their named type directly (`ErrorCode` + `ErrorCodeNotFound…`).
2. The main type, followed by its interface assertion (`var _ I = (*T)(nil)`), its constructor, its exported methods, then its unexported methods. Store methods follow the order of the interface they implement.
3. Further and supporting types (options, params, helper interfaces) after the main type's block, in order of first use, each followed by its own functions (`ServiceOption`, then `With…`).
4. Exported free functions, then unexported helpers.

Functions are grouped by what they work on first, and by call order within a group: callers come first, and a helper they share follows them. `make lint` checks the constructor and exported-before-unexported rules with `funcorder` (`.golangci.yml`).

## Consequences

- Adding a transport or a domain is mechanical, and the import graph stays acyclic.
- Instant revocation costs one indexed DB read per authenticated request.
- Messages are lowercase and English-only. Clients that want friendlier or translated text switch on `code`.
