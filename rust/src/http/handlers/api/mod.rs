pub mod customers;
pub mod orders;

use laravel::prelude::*;
use serde::Serialize;

#[derive(Serialize)]
struct Message<'a> {
    message: &'a str,
}

/// `{status} {"message": …}`, the error shape of the JSON API.
pub fn message(status: StatusCode, message: &str) -> Response {
    (status, Json(Message { message })).into_response()
}
