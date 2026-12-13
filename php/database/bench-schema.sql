-- The benchmark schema, the same for all three applications. The PHP app creates it (`php artisan bench:install`);
-- the Go and Rust apps only read and write these tables. `tpl_*` hold the seeded snapshot that `bench:reset` copies
-- back into the live tables before each application's run.

CREATE TABLE IF NOT EXISTS categories (
    id INT UNSIGNED NOT NULL PRIMARY KEY,
    name VARCHAR(80) NOT NULL
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS products (
    id INT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    category_id INT UNSIGNED NOT NULL,
    sku VARCHAR(20) NOT NULL,
    name VARCHAR(120) NOT NULL,
    price_cents INT UNSIGNED NOT NULL,
    stock INT NOT NULL,
    created_at DATETIME NOT NULL,
    UNIQUE KEY products_sku_unique (sku),
    KEY products_name_index (name),
    KEY products_category_index (category_id)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS customers (
    id INT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    name VARCHAR(120) NOT NULL,
    email VARCHAR(160) NOT NULL,
    city VARCHAR(80) NOT NULL,
    created_at DATETIME NOT NULL,
    UNIQUE KEY customers_email_unique (email)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS orders (
    id INT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    customer_id INT UNSIGNED NOT NULL,
    status VARCHAR(16) NOT NULL,
    total_cents INT UNSIGNED NOT NULL,
    created_at DATETIME NOT NULL,
    KEY orders_created_at_index (created_at),
    KEY orders_customer_index (customer_id)
) ENGINE=InnoDB;

CREATE TABLE IF NOT EXISTS order_items (
    id INT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
    order_id INT UNSIGNED NOT NULL,
    product_id INT UNSIGNED NOT NULL,
    quantity SMALLINT UNSIGNED NOT NULL,
    unit_price_cents INT UNSIGNED NOT NULL,
    KEY order_items_order_index (order_id),
    KEY order_items_product_index (product_id)
) ENGINE=InnoDB;
