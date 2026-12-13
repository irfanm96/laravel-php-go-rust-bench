package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// Bare routes run no route middleware.
func Bare(route *routing.Router, cfg *config.Config) {
	// The framework alone: no database.
	route.Get("/up", func(*web.Request) *web.Response {
		return web.Text("ok")
	})
}
