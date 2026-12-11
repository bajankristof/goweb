---
paths:
  - "**/*.go"
---

# Go code

## Files and order

- One type per file where practical; a type is followed directly by all of its methods, and a file never interleaves methods of different types.
- Within a file: `const`, then `var` (sentinel errors first, enum constants right after their type); the main type, its interface assertion, constructor, exported then unexported methods; then supporting types (options, params) in order of first use, each followed by its functions; then exported free functions, then unexported helpers. Callers come before the helpers they share. `make lint` checks part of this (`funcorder`).
- `<package>.go` holds the domain types, exported errors and the `Store` interface; constants and helpers only the service uses live in `service.go`.

## Comments

- A comment explains a non-obvious why in one short sentence, inside the function body. No doc comments for now.

## Signatures and types

- Parameter order: `ctx`, what the function acts on, its dependencies, its config, then variadic options (`newServer(handler, cfg)`, `httpserver.New(handler, addr, opts...)`).
- Optional settings are option functions (`...Option`, `WithX`); required dependencies are positional.
- Export a type when callers name, build or receive it; exported types keep unexported fields and get a constructor. Context keys, options structs and package-internal helpers stay unexported.
- Optional values are `null.Value[T]` (`guregu/null/v6`), never pointers.
- Struct fields holding dependencies are named package + type (`UserStore`, `JWTSigner`), except inside a struct whose name already says the type (`auth.Stores{Users, Sessions}`). A function taking one service calls it `svc`.
- Domain types carry no JSON tags. Use `encoding/json/v2` and `jsontext`; the unknown-member fallback tag is `json:",embed"`.

## Services and stores

- Services take positional arguments, or an `<Op>Input` (raw caller input) when there are more than two. An input has `Normalize()` when something needs it and `Validate()` built with ozzo's `validation.ValidateStruct`, keyed by Go field names; services call both and return `validation.Errors` unchanged.
- Stores take validated values: a `Draft` to create, a `Patch` to change part of an entity, prefixed with the entity when a package has several (`<entity>Draft`).
- Outputs are domain types and multiple returns, no `Result` structs.
- A transaction within one store uses that store's `Tx(ctx, fn func(Store) error)`; a unit of work only when a write spans several stores.

## Errors

- Domain sentinels are `goweb.Errorf(code, "lowercase message")`, a valid Go error string clients also see. Declare an `Err…` var only when callers match it with `errors.Is`; its message spells out its name (`ErrProviderNotFound` → "provider not found").
- Name sentinels after a condition (`ErrNotFound`) or the bare noun of the failing operation (`ErrDiscovery`), never with a `Failed` suffix. They live in the package's main file.
- Wrap as `"verb noun: %w"`; the callee's message says what's wrong and the caller names the operation. Add detail to a sentinel as `"%w: detail"`, and name where parsing failed as `"<name>: %w"`. Stores turn driver errors into domain errors.
- Log once, at the boundary: `INTERNAL` at Error, everything else at Debug at most.

## Telemetry

- A package that emits telemetry declares its tracer, meter and instruments in `otel.go`, with a `scope` constant set to the import path and instruments created in `init`.
- Add labels to otelhttp's metrics through `otelhttp.LabelerFromContext` instead of declaring parallel instruments.
- Add log attributes with `slogcontext.With`; inside a request they reach the request's log line.

## Dependencies

- Reach for an existing dependency or repo pattern first; when a package is needed, pick the most widely used one that does the job correctly.
