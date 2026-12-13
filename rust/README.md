# bench-rust: laravel-php-go-rust-bench on Laravel for Rust

The benchmark application (see `../SPEC.md`) on [Laravel for Rust](https://github.com/laravel/rust-framework)
`laravel-rust` 0.3.0 (features `inertia` + `database-mysql`), started from the official skeleton
(`laravel/rust`, branch `0.x`) with auth, sessions tables, migrations, queues, broadcasting and the example pages
removed. The frontend is the shared one in `../frontend` (Inertia v3 + React), built by this directory's Vite config.

The application only reads and writes the tables of `../shared/schema.sql`; it has no migrations.

Like the PHP and Go apps, pages run with no session, cookie or CSRF middleware: the `web` group holds only
`HandleInertiaRequests` and `bench_page_props` (plus the global middleware: trusted proxies, trusted hosts, security
headers, CORS, input trimming). No response sets a cookie. The `api` group is stateless as well.

## Layout

| Path | What |
| --- | --- |
| `src/app.rs` | Routing (web, api, `/up`), trusted proxies and hosts, the Inertia middleware; the `web` group's `EncryptCookies`, `StartSession` and `PreventRequestForgery` are removed |
| `src/config/database.rs` | The MySQL connection from `DATABASE_URL`, pool of 20 |
| `src/routes/` | `web.rs` (pages), `api.rs` (`/api/*`, stateless), `health.rs` (`/up`) |
| `src/http/handlers/` | One module per page; `api/` for the JSON API |
| `src/http/middleware/` | `HandleInertiaRequests` (shares `props.app`, normalizes `url`) and `bench_page_props` |
| `resources/views/app.html` | The Inertia root view |
| `vite.config.js` | Entry `../frontend/src/app.tsx`, writes `public/build/manifest.json` |

## Requirements

- Rust 1.99 (pinned by `rust-toolchain.toml`) and a C compiler (`ring`, `mimalloc`).
- Node.js 22.18+ (Vite 8) for the frontend build.

## Run locally

```shell
npm ci && npm run build          # public/build (reads ../frontend)
cp .env.example .env             # then set DATABASE_URL
cargo run -- key:generate        # writes APP_KEY into .env
cargo run                        # http://127.0.0.1:8103 with the example .env
```

For production speed locally: `cargo build --release && ./target/release/bench-rust`.

## Environment

| Variable | Required | Notes |
| --- | --- | --- |
| `DATABASE_URL` | yes | `mysql://USER:PASSWORD@HOST:PORT/DATABASE` |
| `APP_KEY` | yes | `./bench-rust key:generate --show` |
| `APP_URL` | yes | The public URL; in production only its host (plus `localhost` and `127.0.0.1`) is served, others get 400 |
| `APP_ENV` | | `production` when unset |
| `APP_DEBUG` | | `false` in production |
| `SERVER_HOST` / `SERVER_PORT` | | Default `127.0.0.1:8000` |
| `DB_MAX_CONNECTIONS` | | Default 20 (set in code) |

`.env` is read from the working directory only; process variables win. Proxies at `127.0.0.1`/`::1` (Nginx) are
trusted, so `X-Forwarded-Proto: https` yields `https://` URLs.

## Deploying

- Frontend build (runs before the build command): `npm ci && npm run build`. The repository must contain
  `../frontend` next to this directory: the Vite entry is outside the app.
- Build command: `cargo build --release`
- Binary: `target/release/bench-rust` (started with no arguments: `serve`)
- Ship with the binary: `public/` (with `public/build`), `resources/views/`, `storage/`.
- Health path: `/up` (`200 ok`, text/plain, no database).
- Environment: `APP_ENV=production`, `APP_DEBUG=false`, `APP_KEY`, `APP_URL` (the app's domain), `DATABASE_URL`.
- No migrations, queue worker or scheduler.

The Vite manifest and the root view are cached at startup outside debug mode: restart after a frontend build.
