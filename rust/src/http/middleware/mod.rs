mod handle_inertia_requests;

use laravel::http::{Next, middleware};
use laravel::prelude::*;

pub use handle_inertia_requests::HandleInertiaRequests;

/// Keeps the page's props to those of the SPEC, so the page objects of the three applications compare equal:
///
/// - Laravel for Rust shares the document head with every page as the prop `head` (it can be renamed, not turned
///   off). The shared React frontend doesn't use it, and the other applications don't send it.
/// - Laravel for Rust shares `errors` and lists it in the page's `sharedProps` (`["errors", "app"]`), where Laravel
///   PHP's adapter lists only `["app"]`. The pages have no forms, and the comparison ignores `errors`.
///
/// Laravel registers the head through `Inertia::before_render`, and a later call replaces that callback; this
/// middleware runs inside Inertia's, so its callback is the one that runs, after the shared props are merged.
#[middleware]
pub async fn bench_page_props(request: Request, next: Next) -> Response {
    if let Some(inertia) = request.extension::<inertia::Inertia>() {
        inertia.before_render(|shared, _| {
            shared.remove("errors");

            Ok(())
        });
    }

    next.run(request).await
}
