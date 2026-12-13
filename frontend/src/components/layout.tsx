import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

export type AppInfo = { name: string; framework: string };

export const money = (cents: number) => (cents / 100).toLocaleString('en-US', { style: 'currency', currency: 'USD' });

export function Layout({ app, title, children }: { app: AppInfo; title: string; children: ReactNode }) {
    return (
        <main>
            <nav>
                <strong>laravel-php-go-rust-bench</strong>
                <span className="badge">{app.framework}</span>
                <Link href="/">Dashboard</Link>
                <Link href="/products">Products</Link>
                <Link href="/reports/sales">Sales</Link>
            </nav>
            <h1>{title}</h1>
            {children}
        </main>
    );
}
