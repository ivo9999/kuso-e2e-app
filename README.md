# kuso-e2e-app

Tiny Go app that records hits in postgres. Used for kuso end-to-end testing.

- `GET /healthz` → `ok`
- `GET /hit` → inserts a row, returns total count + pod hostname.

Set `DATABASE_URL` (postgres://...) to run.
