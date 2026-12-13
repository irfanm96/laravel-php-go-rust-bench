package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/customers"
	"app/handlers/orders"
)

// API routes answer under /api, without session or CSRF.
func API(route *routing.Router, cfg *config.Config) {
	route.Get("/customers/{customer}", customers.Show)
	route.Post("/orders", orders.Store)
}
