---
paths:
  - "api/**"
  - "**/*http/**"
  - "restapi/**"
  - "middleware/**"
---

# HTTP code

- Handler constructors are named `<Verb>Handler`. A package's middleware lives in its `middleware.go`.
- Name middleware with a noun for what it adds or checks (`RequestID`, `BrowserDefaults`, `SessionAuth`, `RouteLabels`).
- Decode bodies with `render.Bind`: request types in `restapi` implement `render.Binder` and only decode; wrap a failure in `restapi.ErrInvalidBody`. `restapi` installs json v2 into `render` at init, rejecting unknown members.
- Set non-200 success statuses with `render.Status` before `jsend.Write`. `jsend.WriteError` is the one place errors become statuses.
- Translate validation errors with a `jsend.FieldMap` per input type (`createInputFieldMap`, composed with `With` and `Nest`, `*` for list indexes), passed as `jsend.WriteError(w, r, err, jsend.WithFieldMap(m))` on the service call's error. Unmapped paths are dropped, so tests cover each map.
- Parse path IDs with `restapi.URLParamUUID(r, name)`, where `name` is the package's `Param…` constant.
- Wire types live in `restapi`; handler packages convert with `newAPI*` functions in `restapi.go`.
- Servers are wrapped in `otelhttp`; the API router uses `middleware.RouteLabels`.
