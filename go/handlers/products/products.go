package products

import (
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/bench"
)

const perPage = 25

type product struct {
	ID         int64  `json:"id"`
	SKU        string `json:"sku"`
	Name       string `json:"name"`
	Category   string `json:"category"`
	PriceCents int64  `json:"price_cents"`
	Stock      int64  `json:"stock"`
}

type page struct {
	Data    []product `json:"data"`
	Page    int64     `json:"page"`
	PerPage int64     `json:"per_page"`
	Total   int64     `json:"total"`
}

// Index renders Products/Index: 25 products a page, optionally filtered by a
// name prefix.
func Index(r *web.Request) *web.Response {
	query := r.URL.Query()
	q := strings.TrimSpace(query.Get("q"))
	// Capped far past any real page, so the offset can't overflow.
	n := min(max(1, bench.QueryInt(query.Get("page"), 1)), 1_000_000_000)

	where, args := "", []any{}
	if q != "" {
		where, args = " where p.name like ?", append(args, q+"%")
	}

	total, err := db.SelectOne[int64](r, "select count(*) from products p"+where, args...)
	if err != nil {
		return web.Fail(err)
	}

	rows, err := db.Select[product](r, `select p.id, p.sku, p.name, c.name as category, p.price_cents, p.stock
		from products p
		join categories c on c.id = p.category_id`+where+`
		order by p.id
		limit ? offset ?`, append(args, perPage, (n-1)*perPage)...)
	if err != nil {
		return web.Fail(err)
	}
	if rows == nil {
		rows = []product{}
	}

	return inertia.Render("Products/Index", inertia.Props{
		"q":        q,
		"products": page{Data: rows, Page: n, PerPage: perPage, Total: total},
	})
}
