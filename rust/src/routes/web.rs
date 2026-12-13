use laravel::prelude::*;

use crate::http::handlers::{dashboard, orders, products, reports};

pub fn routes(route: &mut Router) {
    route.get("/", dashboard::show);
    route.get("/products", products::index);
    route.get("/orders/{order}", orders::show);
    route.get("/reports/sales", reports::sales);

    route.fallback(async || laravel::abort(404));
}
