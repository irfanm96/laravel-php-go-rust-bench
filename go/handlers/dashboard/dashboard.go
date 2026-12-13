package dashboard

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/bench"
)

type counts struct {
	Products  int64 `json:"products"`
	Customers int64 `json:"customers"`
}

type latestOrder struct {
	ID           int64  `json:"id"`
	CustomerName string `json:"customer_name"`
	Status       string `json:"status"`
	TotalCents   int64  `json:"total_cents"`
	CreatedAt    string `json:"created_at"`
}

// Show renders the Dashboard: table counts and the 10 latest orders.
func Show(r *web.Request) *web.Response {
	var c counts
	var err error
	if c.Products, err = db.SelectOne[int64](r, "select count(*) from products"); err != nil {
		return web.Fail(err)
	}
	if c.Customers, err = db.SelectOne[int64](r, "select count(*) from customers"); err != nil {
		return web.Fail(err)
	}

	latest, err := db.Select[latestOrder](r, `select o.id, c.name as customer_name, o.status, o.total_cents,
			date_format(o.created_at, ?) as created_at
		from orders o
		join customers c on c.id = o.customer_id
		order by o.id desc
		limit 10`, bench.DateTimeFormat)
	if err != nil {
		return web.Fail(err)
	}
	if latest == nil {
		latest = []latestOrder{}
	}

	return inertia.Render("Dashboard", inertia.Props{"counts": c, "latest_orders": latest})
}
