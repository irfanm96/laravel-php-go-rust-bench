use laravel::db;
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;
use serde::Serialize;

use super::{DateTimeString, parse_id};

#[derive(db::FromRow)]
struct OrderRow {
    id: u64,
    status: String,
    total_cents: i64,
    created_at: DateTimeString,
    customer_id: u64,
    customer_name: String,
    customer_email: String,
    customer_city: String,
}

#[derive(Serialize)]
struct Order {
    id: u64,
    status: String,
    total_cents: i64,
    created_at: DateTimeString,
    customer: Customer,
    items: Vec<Item>,
}

#[derive(Serialize)]
struct Customer {
    id: u64,
    name: String,
    email: String,
    city: String,
}

#[derive(Serialize, db::FromRow)]
struct Item {
    product_id: u64,
    sku: String,
    name: String,
    quantity: i64,
    unit_price_cents: i64,
}

pub async fn show(Params(order): Params<String>) -> laravel::Result<Page> {
    let id = parse_id(&order).or_abort(404)?;

    let row = db::query!(
        "SELECT o.id, o.status, o.total_cents, o.created_at, c.id AS customer_id, c.name AS customer_name,
                c.email AS customer_email, c.city AS customer_city
         FROM orders o JOIN customers c ON c.id = o.customer_id
         WHERE o.id = {id}"
    )
    .select_one_as::<OrderRow>()
    .await?
    .or_abort(404)?;

    let items = db::query!(
        "SELECT oi.product_id, p.sku, p.name, oi.quantity, oi.unit_price_cents
         FROM order_items oi JOIN products p ON p.id = oi.product_id
         WHERE oi.order_id = {id}
         ORDER BY oi.id"
    )
    .select_as::<Item>()
    .await?;

    let order = Order {
        id: row.id,
        status: row.status,
        total_cents: row.total_cents,
        created_at: row.created_at,
        customer: Customer {
            id: row.customer_id,
            name: row.customer_name,
            email: row.customer_email,
            city: row.customer_city,
        },
        items,
    };

    Ok(inertia::render("Orders/Show", props! { order }))
}
