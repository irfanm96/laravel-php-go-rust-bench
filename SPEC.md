# laravel-php-go-rust-bench: the contract all three applications implement

Three applications serve the **same pages and endpoints** from the **same MySQL database** with the **same Inertia
(React) frontend**:

| Directory | Framework |
|---|---|
| `php/` | Laravel 13 (PHP 8.5, PHP-FPM) |
| `go/` | Laravel for Go (`go.laravel.com` v0.3.x) |
| `rust/` | Laravel for Rust (`laravel-rust` 0.3.x, features `inertia` + `database-mysql`) |

`frontend/` holds the one React + Inertia frontend. Each application builds it with its own Vite config (entry
`../frontend/src/app.tsx`) into its own `public/build`. `shared/schema.sql` is the schema. `cli/` is the load tester.

Responses must be **byte-for-byte equivalent JSON** (same keys, same order of rows, same value types) so the
benchmark can check that every application returns the same data. Keys are `snake_case`; integers are JSON numbers;
dates are strings `YYYY-MM-DD HH:MM:SS` (DATETIME as stored, no time zone conversion); money is integer cents.

## Database

- Connection: PHP reads `DB_HOST`, `DB_PORT`, `DB_DATABASE`, `DB_USERNAME`, `DB_PASSWORD`. Go and Rust read
  `DATABASE_URL` = `mysql://USER:PASSWORD@HOST:PORT/DATABASE`.
- Pool: Go and Rust use their framework's default pool with at most **20** connections. PHP-FPM uses one connection per
  worker.
- Tables: `categories`, `products`, `customers`, `orders`, `order_items` (see `shared/schema.sql`), plus `tpl_*`
  copies holding the seeded snapshot (only the PHP app touches those).
- Data (seeded once by the PHP app, deterministic, no randomness):
  50 categories, 50,000 products, 200,000 customers, 1,000,000 orders, about 4,000,000 order items. Every id starts at 1
  and is contiguous. Orders are dated in the two years before the **anchor date `2026-12-01 00:00:00`**.

## Pages (Inertia)

Inertia **v3** everywhere (`@inertiajs/react` ^3; the frameworks' current Inertia support). A normal GET answers the
HTML page with the Vite tags and the page object the way Inertia v3 renders it (`<script data-page="app"
type="application/json">{…}</script>` plus the `<div id="app">` root; whatever the framework's Inertia v3 adapter
emits, as long as `@inertiajs/react` v3 boots from it). With `X-Inertia: true` and the current `X-Inertia-Version`, it answers the
page object as JSON with `X-Inertia: true`; a stale version answers **409** with `X-Inertia-Location`, as Inertia
requires. The page object is `{"component", "props", "url", "version"}`; `props` always contains `app` (below) and
`errors: {}` may be present (it is ignored by the comparison).

`props.app` = `{"name": "php" | "go" | "rust", "framework": "<human-readable framework and version>"}`.

### `GET /` → component `Dashboard`
```json
{"app": {…}, "counts": {"products": 50000, "customers": 200000},
 "latest_orders": [{"id": 1000000, "customer_name": "…", "status": "paid", "total_cents": 12345, "created_at": "…"}]}
```
`counts`: `SELECT COUNT(*)` of `products` and of `customers`. `latest_orders`: the 10 orders with the highest id,
joined to `customers` for the name, highest id first.

### `GET /products?page=N&q=TEXT` → component `Products/Index`
```json
{"app": {…}, "q": "",
 "products": {"data": [{"id": 1, "sku": "SKU-000001", "name": "…", "category": "…", "price_cents": 999, "stock": 10}],
              "page": 1, "per_page": 25, "total": 50000}}
```
25 per page, ordered by `products.id`, joined to `categories` for `category` (its name). `q` (trimmed; empty when
absent) filters with `products.name LIKE 'q%'` (a prefix, so the `name` index is used). `page` defaults to 1; a page
past the end answers an empty `data`. `total` is the `COUNT(*)` with the same filter.

### `GET /orders/{id}` → component `Orders/Show`
```json
{"app": {…},
 "order": {"id": 1, "status": "paid", "total_cents": 4200, "created_at": "2025-01-01 10:00:00",
           "customer": {"id": 1, "name": "…", "email": "…", "city": "…"},
           "items": [{"product_id": 1, "sku": "SKU-000001", "name": "…", "quantity": 2, "unit_price_cents": 2100}]}}
```
`items` ordered by `order_items.id`. An unknown id answers **404**.

### `GET /reports/sales?days=N` → component `Reports/Sales`
```json
{"app": {…}, "days": 30, "rows": [{"day": "2026-11-01", "orders": 1370, "revenue_cents": 123456789}]}
```
`days` 1–365, default 30 (out of range → clamped). Orders with `created_at >= anchor - N days AND created_at < anchor`,
grouped by `DATE(created_at)`, ordered by day ascending. Never `NOW()`: the anchor keeps results identical.

## JSON API (no CSRF, no session)

### `GET /api/customers/{id}`
```json
{"id": 1, "name": "…", "email": "…", "city": "…", "orders_count": 5, "lifetime_cents": 99999}
```
`orders_count` and `lifetime_cents` (`COALESCE(SUM(total_cents), 0)`) over the customer's orders. Unknown id → **404**
`{"message": "Not found."}`.

### `POST /api/orders`
Body `{"customer_id": 1, "items": [{"product_id": 1, "quantity": 2}]}` (1–10 items, quantity 1–20, ids must exist).
In **one transaction**: read the products' `price_cents`; insert the order (`status` `paid`, `total_cents` = Σ
price × quantity, `created_at` = the anchor date, so reruns stay comparable); insert the items with that unit price;
`UPDATE products SET stock = stock - quantity WHERE id = ?` per item. Answers **201** `{"id": <new id>,
"total_cents": <total>}`. Invalid input → **422** `{"message": "…"}`.

### `GET /up`
`200` with body `ok` (text/plain). No database access: it measures the framework alone.

## Benchmark control (PHP app only)

Enabled only when `BENCH_TOKEN` is set; every request needs the header `X-Bench-Token: <BENCH_TOKEN>`, otherwise
**404**. All JSON.

- `GET /bench/info` → `{"seeded": bool, "counts": {"categories", "products", "customers", "orders", "order_items"},
  "snapshot": {… same keys for the tpl_ tables}}`.
- `POST /bench/reset/step` → copies the snapshot back into the live tables in bounded chunks (each call well under
  10 seconds) and answers `{"done": bool, "progress": 0.0–1.0, "step": "order_items 1200000/4000000"}`. The client
  calls it until `done`. The first call of a reset truncates the live tables; the last one resets `AUTO_INCREMENT`
  and runs `ANALYZE TABLE`.
- Seeding the snapshot: `php artisan bench:install` (schema, idempotent) and `php artisan bench:seed` (fills the
  `tpl_*` tables when empty, then copies them to the live tables), run by the PHP app's deploy script.

## Where each app listens

Laravel Go and Rust run as long-lived services behind nginx (listening on `SERVER_HOST`/`SERVER_PORT`); PHP is
PHP-FPM behind nginx. Every app is served on its own domain over HTTPS.
