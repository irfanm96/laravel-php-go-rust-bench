use laravel::db;
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;
use serde::Serialize;

use super::{DateString, php_int};
use crate::bench::ANCHOR;

#[laravel::query]
pub struct SalesFilters {
    days: Option<String>,
}

#[derive(Serialize, db::FromRow)]
struct Row {
    day: DateString,
    orders: i64,
    revenue_cents: i64,
}

pub async fn sales(Query(filters): Query<SalesFilters>) -> laravel::Result<Page> {
    let days = php_int(filters.days.as_deref(), 30).clamp(1, 365);

    let rows = db::query!(
        "SELECT DATE(created_at) AS day, COUNT(*) AS orders, SUM(total_cents) AS revenue_cents
         FROM orders
         WHERE created_at >= {ANCHOR} - INTERVAL {days} DAY AND created_at < {ANCHOR}
         GROUP BY DATE(created_at)
         ORDER BY day"
    )
    .select_as::<Row>()
    .await?;

    Ok(inertia::render("Reports/Sales", props! { days, rows }))
}
