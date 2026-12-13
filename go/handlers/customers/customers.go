package customers

import (
	"net/http"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/web"
)

type customer struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	Email         string `json:"email"`
	City          string `json:"city"`
	OrdersCount   int64  `json:"orders_count"`
	LifetimeCents int64  `json:"lifetime_cents"`
}

type message struct {
	Message string `json:"message"`
}

// Show answers a customer with the count and sum of their orders.
func Show(r *web.Request) *web.Response {
	id, err := strconv.ParseInt(r.PathValue("customer"), 10, 64)
	if err != nil || id < 1 {
		return notFound()
	}

	c, err := db.SelectOne[customer](r, `select c.id, c.name, c.email, c.city,
			(select count(*) from orders o where o.customer_id = c.id) as orders_count,
			(select cast(coalesce(sum(o.total_cents), 0) as signed) from orders o where o.customer_id = c.id) as lifetime_cents
		from customers c
		where c.id = ?`, id)
	if db.IsNotFound(err) {
		return notFound()
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(c)
}

func notFound() *web.Response {
	return web.JSON(message{"Not found."}).WithStatus(http.StatusNotFound)
}
