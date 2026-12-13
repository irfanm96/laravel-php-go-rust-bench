package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/dashboard"
	"app/handlers/orders"
	"app/handlers/products"
	"app/handlers/reports"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", dashboard.Show)
	route.Get("/products", products.Index)
	route.Get("/orders/{order}", orders.Show)
	route.Get("/reports/sales", reports.Sales)
}
