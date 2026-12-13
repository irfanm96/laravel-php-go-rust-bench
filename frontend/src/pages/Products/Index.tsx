import { Link, router } from '@inertiajs/react';
import { useState } from 'react';
import { Layout, money } from '../../components/layout';
import type { AppInfo } from '../../components/layout';

type Product = { id: number; sku: string; name: string; category: string; price_cents: number; stock: number };
type Props = { app: AppInfo; q: string; products: { data: Product[]; page: number; per_page: number; total: number } };

export default function ProductsIndex({ app, q, products }: Props) {
    const [search, setSearch] = useState(q);
    const last = Math.max(1, Math.ceil(products.total / products.per_page));

    return (
        <Layout app={app} title="Products">
            <form onSubmit={(e) => { e.preventDefault(); router.get('/products', { q: search }); }}>
                <input value={search} onChange={(e) => setSearch(e.target.value)} placeholder="Name starts with…" />
            </form>
            <p className="muted">{products.total.toLocaleString()} products · page {products.page} of {last}</p>
            <table>
                <thead><tr><th>SKU</th><th>Name</th><th>Category</th><th className="num">Price</th><th className="num">Stock</th></tr></thead>
                <tbody>
                    {products.data.map((p) => (
                        <tr key={p.id}>
                            <td>{p.sku}</td><td>{p.name}</td><td>{p.category}</td>
                            <td className="num">{money(p.price_cents)}</td><td className="num">{p.stock}</td>
                        </tr>
                    ))}
                </tbody>
            </table>
            <p>
                {products.page > 1 && <Link href={`/products?page=${products.page - 1}&q=${encodeURIComponent(q)}`}>← Previous</Link>}{' '}
                {products.page < last && <Link href={`/products?page=${products.page + 1}&q=${encodeURIComponent(q)}`}>Next →</Link>}
            </p>
        </Layout>
    );
}
