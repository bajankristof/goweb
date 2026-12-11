---
paths:
  - "**/*_test.go"
  - "**/*test/**"
---

# Go tests

- Test at the right layer: HTTP tests in `*http` packages for the wire contract through the real `api.NewHandler`; service tests for rule permutations with a principal in the context; plain unit tests for logic with many cases and no I/O.
- Use real dependencies (Postgres through testcontainers) via `*test` helper packages next to the package they serve. Fake only third parties, such as identity providers.
- One behaviour per test function, or a table over one fixture when cases differ only in data. Setup helpers call `t.Helper()` and fail the test themselves.
- Black-box `<pkg>_test` packages (`package main` for `cmd/` tests, which can't be imported), the standard library plus `go-cmp`, `t.Parallel()` wherever state isn't shared.
- Failure messages in Go style: `Create() error = %v, want ErrNameExists`.
- Helpers go below the tests.
- Cover behaviour a user or operator would notice, not unlikely infrastructure failures. Keep the suite fast enough to run before every commit; `go test -short ./...` skips container tests.
