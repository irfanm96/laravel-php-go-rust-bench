package bootstrap

import (
	"net/url"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/bench"
	"app/resources"
	"app/routes"
)

func Options() laravel.Options {
	return laravel.Options{
		Configure: configure,
		Routes: laravel.Routes{
			Web: routes.Web,
			API: routes.API,
			// /up answers "ok" as text/plain (SPEC.md), so it is a bare route
			// rather than the framework's health route, which answers an HTML
			// page.
			Bare: routes.Bare,
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			// The application runs behind Nginx on the same machine.
			m.Proxies = []string{"127.0.0.1"}

			// Production answers only APP_URL's host. Also answer the loopback
			// names, so a health check or a load test run on the server itself
			// (http://127.0.0.1:<port>) is not refused with 400.
			hosts := []string{"127.0.0.1", "localhost"}
			if u, err := url.Parse(cfg.App.URL); err == nil && u.Hostname() != "" {
				hosts = append(hosts, u.Hostname())
			}
			m.Replace(middleware.TrustHosts{Hosts: hosts})

			// The pages are read-only GETs: no session, cookies, or CSRF
			// token, so no sessions table is needed.
			m.Remove(middleware.StartSession{}, middleware.EncryptCookies{}, middleware.ValidateCSRFToken{})

			m.Web.Append(inertia.Middleware{Share: share})
		},
		Views:   resources.Views,
		Drivers: []db.Driver{mysql.Driver},
	}
}

func configure(cfg *config.Config, env *config.Env) {
	// At most 20 pooled connections (SPEC.md), unless DB_MAX_CONNECTIONS says otherwise.
	cfg.Database.MaxConnections = env.Int("DB_MAX_CONNECTIONS", 20)
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{"app": bench.Info}, nil
}
