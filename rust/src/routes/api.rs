use laravel::prelude::*;

use crate::http::handlers::api;

/// Stateless (`api` group): no session, no cookies, no CSRF. Laravel adds the `/api` prefix.
pub fn routes(route: &mut Router) {
    route.get("/customers/{customer}", api::customers::show);
    route.post("/orders", api::orders::store);
}
