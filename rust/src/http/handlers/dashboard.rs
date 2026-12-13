use laravel::db;
use laravel::inertia::{self, Page, props};
use serde::Serialize;

use super::DateTimeString;

#[derive(Serialize)]
struct Counts {
    products: i64,
    customers: i64,
}

#[derive(Serialize, db::FromRow)]
struct LatestOrder {
    id: u64,
    customer_name: String,
    status: String,
    total_cents: i64,
    created_at: DateTimeString,
}

pub async fn show() -> laravel::Result<Page> {
    let products = db::query!("SELECT COUNT(*) FROM products").scalar::<i64>().await?.unwrap_or(0);
    let customers = db::query!("SELECT COUNT(*) FROM customers").scalar::<i64>().await?.unwrap_or(0);
    let latest_orders = db::query!(
        "SELECT o.id, c.name AS customer_name, o.status, o.total_cents, o.created_at
         FROM orders o JOIN customers c ON c.id = o.customer_id
         ORDER BY o.id DESC LIMIT 10"
    )
    .select_as::<LatestOrder>()
    .await?;

    Ok(inertia::render("Dashboard", props! {
        counts => Counts { products, customers },
        latest_orders,
    }))
}
