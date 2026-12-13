//! Values every application of the benchmark shares (see `SPEC.md`).

/// The anchor date: reports count back from it and new orders are dated at it, so reruns stay comparable.
pub const ANCHOR: &str = "2026-12-01 00:00:00";

/// `props.app.name`.
pub const APP_NAME: &str = "rust";

/// `props.app.framework`.
pub fn framework() -> String {
    format!("Laravel for Rust {}", laravel::VERSION)
}
