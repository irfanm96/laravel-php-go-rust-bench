use laravel::db;
use laravel::inertia::{self, Page, props};
use laravel::prelude::*;
use serde::Serialize;

use super::php_int;

const PER_PAGE: i64 = 25;

#[laravel::query]
pub struct ProductFilters {
    #[default]
    q: String,
    page: Option<String>,
}

#[derive(Serialize, db::FromRow)]
struct Product {
    id: u64,
    sku: String,
    name: String,
    category: String,
    price_cents: i64,
    stock: i64,
}

#[derive(Serialize)]
struct ProductPage {
    data: Vec<Product>,
    page: i64,
    per_page: i64,
    total: i64,
}

pub async fn index(Query(filters): Query<ProductFilters>) -> laravel::Result<Page> {
    let q = filters.q.trim().to_owned();
    let page = php_int(filters.page.as_deref(), 1).max(1);
    let offset = (page - 1).saturating_mul(PER_PAGE);

    let (data, total) = if q.is_empty() {
        let data = db::query!(
            "SELECT p.id, p.sku, p.name, c.name AS category, p.price_cents, p.stock
             FROM products p JOIN categories c ON c.id = p.category_id
             ORDER BY p.id LIMIT {PER_PAGE} OFFSET {offset}"
        )
        .select_as::<Product>()
        .await?;
        let total = db::query!("SELECT COUNT(*) FROM products").scalar::<i64>().await?;

        (data, total)
    } else {
        // A prefix match on the literal text, so `%` and `_` in the search don't act as wildcards...
        let pattern = format!("{}%", q.replace('\\', "\\\\").replace('%', "\\%").replace('_', "\\_"));
        let data = db::query!(
            "SELECT p.id, p.sku, p.name, c.name AS category, p.price_cents, p.stock
             FROM products p JOIN categories c ON c.id = p.category_id
             WHERE p.name LIKE {pattern}
             ORDER BY p.id LIMIT {PER_PAGE} OFFSET {offset}"
        )
        .select_as::<Product>()
        .await?;
        let total = db::query!("SELECT COUNT(*) FROM products WHERE name LIKE {pattern}")
            .scalar::<i64>()
            .await?;

        (data, total)
    };

    Ok(inertia::render("Products/Index", props! {
        q,
        products => ProductPage { data, page, per_page: PER_PAGE, total: total.unwrap_or(0) },
    }))
}
