# laravel-php-go-rust-bench: Laravel for Go

The `go` application of the benchmark (see `../SPEC.md`): Laravel for Go `go.laravel.com v0.3.0` with MySQL and the
shared Inertia v3 + React frontend in `../frontend`. It started from the official skeleton
(https://github.com/laravel/go), with auth, sessions, migrations, queues, commands, models, tests and the example pages
removed. It never creates or migrates tables: the PHP app owns the schema and the data.

| Path | What it holds |
| --- | --- |
| `main.go`, `bootstrap/app.go` | Options: MySQL driver, pool of 20, trusted proxy `127.0.0.1`, web group without session/cookies/CSRF, Inertia middleware sharing `app` |
| `routes/web.go`, `routes/api.go`, `routes/bare.go` | `/`, `/products`, `/orders/{order}`, `/reports/sales`; `/api/customers/{customer}`, `POST /api/orders`; `/up` |
| `handlers/*` | One package per resource |
| `bench/bench.go` | Anchor date, `props.app`, query integer parsing (same as the PHP app) |
| `resources/views/app.html` | Inertia root view (embedded in the binary) |
| `vite.config.ts`, `package.json` | Builds `../frontend/src/app.tsx` into `public/build` (manifest at `public/build/manifest.json`) |

## Requirements

- Go 1.27 (`go.mod` says `go 1.27`; an older Go with `GOTOOLCHAIN=auto` downloads it).
- Node.js 22.18+ (or 24.11+) for the frontend build.

## Run locally

```shell
npm ci && npm run build          # writes public/build
go build -trimpath -o app .
cp .env.example .env              # then set APP_KEY: ./app key:generate --show
./app                             # serves on SERVER_HOST:SERVER_PORT (127.0.0.1:8000)
```

The binary reads Vite's manifest once at startup when `APP_DEBUG=false`: restart it after a frontend rebuild.

## Environment

| Variable | Value |
| --- | --- |
| `APP_ENV` | `production` |
| `APP_DEBUG` | `false` |
| `APP_KEY` | `base64:…` from `./app key:generate --show` |
| `APP_URL` | The public URL, e.g. `https://go.bench.example.com`. In production the framework answers only this host (and its subdomains); any other `Host` gets `400`, `/up` included. |
| `DATABASE_URL` | `mysql://USER:PASSWORD@HOST:PORT/DATABASE` (percent-encode special characters in the password) |
| `DB_MAX_CONNECTIONS` | Optional, defaults to `20` |
| `SERVER_HOST`, `SERVER_PORT` | Where to listen, e.g. `127.0.0.1` and `8001` behind nginx |
| `LOG_LEVEL` | `warning` recommended for the benchmark: at `info` the framework logs every request |
| `APP_BASE_PATH` | The directory holding `public/` and `storage/` when the binary starts elsewhere |

## Deploying

- Frontend build: `npm ci && npm run build` (runs before the Go build; ships `public/`)
- Build command: `go build -trimpath -o app .`
- Start command: `./app` (the default `serve` command; listens on `SERVER_HOST`/`SERVER_PORT`)
- Directories shipped with the binary: `public` (with `public/build`) and `storage`
- Behind Nginx: `X-Forwarded-*` from `127.0.0.1` are trusted (`m.Proxies` in `bootstrap/app.go`)
- No migrations, no queue worker, no scheduler.
