use laravel::cookie::EncryptCookies;
use laravel::foundation::ApplicationBuilder;
use laravel::http::middleware::PreventRequestForgery;
use laravel::session::StartSession;
use laravel::{Application, inertia};

use crate::http::middleware::{HandleInertiaRequests, bench_page_props};
use crate::routes;

pub fn configure() -> ApplicationBuilder {
    Application::configure()
        .with_routing(|routing, _| {
            routing
                .web(routes::web::routes)
                .api(routes::api::routes)
                // `/up` answers `ok` as text/plain, outside both groups (the built-in health route answers HTML)...
                .routes(routes::health::routes);
        })
        .with_middleware(|middleware, config| {
            // Nginx on the same machine terminates TLS and proxies to us...
            middleware.trust_proxies(["127.0.0.1", "::1"]);

            // Production answers only APP_URL's host; a local health check connects with `Host: localhost`...
            let mut hosts = vec!["localhost".to_owned(), "127.0.0.1".to_owned()];
            if let Some(host) = url_host(&config.app.url) {
                hosts.push(host);
            }
            middleware.trust_hosts(hosts);

            // Pages run like the PHP and Go apps': no cookies, no session store, no CSRF (they're read-only GETs)...
            middleware.remove::<EncryptCookies>();
            middleware.remove::<StartSession>();
            middleware.remove::<PreventRequestForgery>();

            middleware.web(|web| {
                web.append(inertia::middleware(HandleInertiaRequests)).append(bench_page_props);
            });
        })
}

pub fn create() -> Application {
    configure().create()
}

fn url_host(url: &str) -> Option<String> {
    let rest = url.split_once("://").map_or(url, |(_, rest)| rest);
    let authority = rest.split(['/', '?', '#']).next()?;
    let host = authority.rsplit_once('@').map_or(authority, |(_, host)| host);
    let host = match host.strip_prefix('[') {
        Some(v6) => v6.split(']').next()?,
        None => host.split(':').next()?,
    };

    (!host.is_empty()).then(|| host.to_ascii_lowercase())
}
