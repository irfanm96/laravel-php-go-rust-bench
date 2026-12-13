package orders

import (
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/bench"
)

type customer struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	City  string `json:"city"`
}

type item struct {
	ProductID      int64  `json:"product_id"`
	SKU            string `json:"sku"`
	Name           string `json:"name"`
	Quantity       int64  `json:"quantity"`
	UnitPriceCents int64  `json:"unit_price_cents"`
}

type order struct {
	ID         int64    `json:"id"`
	Status     string   `json:"status"`
	TotalCents int64    `json:"total_cents"`
	CreatedAt  string   `json:"created_at"`
	Customer   customer `json:"customer"`
	Items      []item   `json:"items"`
}

type orderRow struct {
	ID            int64
	Status        string
	TotalCents    int64
	CreatedAt     string
	CustomerID    int64
	CustomerName  string
	CustomerEmail string
	CustomerCity  string
}

// Show renders Orders/Show: an order, its customer, and its items. An
// unknown or non-numeric id is a 404.
func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("order")
	if err != nil {
		return web.Fail(err)
	}

	o, err := db.SelectOne[orderRow](r, `select o.id, o.status, o.total_cents, date_format(o.created_at, ?) as created_at,
			c.id as customer_id, c.name as customer_name, c.email as customer_email, c.city as customer_city
		from orders o
		join customers c on c.id = o.customer_id
		where o.id = ?`, bench.DateTimeFormat, id)
	if err != nil {
		return web.Fail(err) // a missing order is a *db.NotFoundError: 404
	}

	items, err := db.Select[item](r, `select oi.product_id, p.sku, p.name, oi.quantity, oi.unit_price_cents
		from order_items oi
		join products p on p.id = oi.product_id
		where oi.order_id = ?
		order by oi.id`, id)
	if err != nil {
		return web.Fail(err)
	}
	if items == nil {
		items = []item{}
	}

	return inertia.Render("Orders/Show", inertia.Props{"order": order{
		ID:         o.ID,
		Status:     o.Status,
		TotalCents: o.TotalCents,
		CreatedAt:  o.CreatedAt,
		Customer:   customer{ID: o.CustomerID, Name: o.CustomerName, Email: o.CustomerEmail, City: o.CustomerCity},
		Items:      items,
	}})
}
