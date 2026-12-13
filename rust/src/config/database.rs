use laravel::config::database::{ConnectionConfig, Database};
use laravel::config::{self, Env};

/// One MySQL connection from `DATABASE_URL` (`mysql://USER:PASSWORD@HOST:PORT/DATABASE`), with a pool of at most
/// 20 connections (`DB_MAX_CONNECTIONS` still overrides it).
#[config::section]
fn database(env: &Env) -> Database {
    let mut database = Database::from_env(env);
    database.default = env.get("DB_CONNECTION").unwrap_or_else(|| "mysql".to_owned());

    let mut mysql = ConnectionConfig::new("mysql://bench@127.0.0.1:3306/bench");
    mysql.max_connections = 20;
    database.add_connection(database.default.clone(), mysql).apply_env(env);

    database
}
