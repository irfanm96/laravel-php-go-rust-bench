import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { defineConfig } from 'vite';

// The shared frontend lives in ../frontend, outside this application. It has no
// node_modules of its own: dedupe makes its imports resolve to this
// application's copies. The build writes public/build with the manifest Laravel
// for Go reads (public/build/manifest.json).
export default defineConfig({
    plugins: [
        laravel({
            input: ['../frontend/src/app.tsx'],
            refresh: false,
            detectTls: false,
        }),
        react(),
    ],
    resolve: {
        dedupe: ['react', 'react-dom', '@inertiajs/react'],
    },
    server: {
        host: 'localhost',
        fs: { allow: ['..'] },
        watch: { ignored: ['**/storage/**'] },
    },
});
