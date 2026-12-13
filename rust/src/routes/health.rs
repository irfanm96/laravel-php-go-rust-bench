use laravel::prelude::*;

/// `GET /up`: `200 ok` without touching the database, so it measures the framework alone.
pub fn routes(route: &mut Router) {
    route.get("/up", async || {
        ([(laravel::axum::http::header::CONTENT_TYPE, "text/plain; charset=utf-8")], "ok").into_response()
    });
}
