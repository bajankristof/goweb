---
paths:
  - "sqlstore/**"
---

# SQL and stores

- Queries live in `sqlstore/queries/*.sql` and go through sqlc (`go tool sqlc generate`); migrations are goose files in `sqlstore/schema`. Generated files are committed and never edited by hand.
- Index and constraint names are Postgres's defaults (`<table>_<cols>_idx`, `_key`, `_pkey`, `_fkey`, `_check`). Match unique violations by SQLSTATE `23505`, never by name.
- Until the first deployed environment exists, migrations may be edited in place; after that they are append-only.
