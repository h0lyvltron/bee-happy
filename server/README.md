# Bee Delivery Day (htmx + Go)

Server-rendered **Bee Delivery Day** app: check-in, inventory, and admin stations with **SQLite** storage and **SSE** push so multiple browsers stay in sync.

## Run

```bash
cd server
go mod tidy
go run .
```

Open [http://127.0.0.1:8080/](http://127.0.0.1:8080/). Data file defaults to `./data/bee-delivery.db` (override with `BEE_DATA_DIR`).

- **BEE_ADDR** — listen address (default `:8080`).
- **BEE_ADMIN_PIN** — if set, `/admin` requires PIN login; logout clears the signed cookie.
- **BEE_SESSION_SECRET** — secret for admin cookie HMAC (set in production).

## LAN / tablets

Bind on all interfaces (default `:8080` already does). On each tablet open `http://<laptop-ip>:8080/`.

## Stack

- Go 1.22+ (`net/http` routing with method patterns)
- `html/template` + [htmx](https://htmx.org/) + SSE extension
- [modernc.org/sqlite](https://modernc.org/sqlite) (pure Go, no CGO)

The original React spec lives in [`../app-main.jsx`](../app-main.jsx) for reference.

## Automated checks

From `server/`:

```bash
go test ./internal/web/... -count=1
```

These tests hit the real HTTP handlers (SQLite temp DB): home / check-in / inventory / admin `GET`, check-in order partial, admin order + check-in confirm + inventory adjust, admin `401` when `BEE_ADMIN_PIN` is set, and SSE headers. They do **not** run a browser, so htmx/SSE client behavior still needs manual or end-to-end testing.
