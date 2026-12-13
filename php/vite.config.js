import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { defineConfig } from 'vite';

// Builds the shared frontend (../frontend) into public/build. `dedupe` makes files outside this directory resolve
// react and Inertia from this app's node_modules.
export default defineConfig({
    plugins: [laravel({ input: ['../frontend/src/app.tsx'] }), react()],
    resolve: { dedupe: ['react', 'react-dom', '@inertiajs/react'] },
    server: { fs: { allow: ['..'] } },
});
