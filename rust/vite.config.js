import react from '@vitejs/plugin-react';
import laravel from 'laravel-vite-plugin';
import { defineConfig } from 'vite';

// The shared frontend lives in ../frontend (no package.json of its own). `dedupe` makes its imports resolve
// react, react-dom and @inertiajs/react from this application's node_modules.
export default defineConfig({
    plugins: [
        laravel({
            input: '../frontend/src/app.tsx',
            refresh: ['resources/views/**'],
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
        watch: { ignored: ['**/storage/**', '**/target/**'] },
    },
});
