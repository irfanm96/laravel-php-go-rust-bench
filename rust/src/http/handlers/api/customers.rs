use laravel::db;
use laravel::prelude::*;
use serde::Serialize;

use super::message;
use crate::http::handlers::parse_id;

#[derive(Serialize, db::FromRow)]
struct Customer {
    id: u64,
    name: String,
    email: String,
    city: String,
    orders_count: i64,
    lifetime_cents: i64,
}

pub async fn show(Params(customer): Params<String>) -> laravel::Result<Response> {
    let Some(id) = parse_id(&customer) else {
        return Ok(message(StatusCode::NOT_FOUND, "Not found."));
    };

    let customer = db::query!(
        "SELECT c.id, c.name, c.email, c.city, COUNT(o.id) AS orders_count,
                COALESCE(SUM(o.total_cents), 0) AS lifetime_cents
         FROM customers c LEFT JOIN orders o ON o.customer_id = c.id
         WHERE c.id = {id}
         GROUP BY c.id, c.name, c.email, c.city"
    )
    .select_one_as::<Customer>()
    .await?;

    Ok(match customer {
        Some(customer) => Json(customer).into_response(),
        None => message(StatusCode::NOT_FOUND, "Not found."),
    })
}
