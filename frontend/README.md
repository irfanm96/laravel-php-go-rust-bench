# frontend

The one Inertia + React frontend of all three applications. It has no `package.json` of its own: each application
(`php/`, `go/`, `rust/`) installs `react`, `react-dom` and `@inertiajs/react` and builds `src/app.tsx` with its own
Vite config (using `resolve.dedupe` so these files resolve the packages from the application's `node_modules`).
