import { Link } from '@inertiajs/react';
import { Layout, money } from '../components/layout';
import type { AppInfo } from '../components/layout';

type Props = {
    app: AppInfo;
    counts: { products: number; customers: number };
    latest_orders: { id: number; customer_name: string; status: string; total_cents: number; created_at: string }[];
};

export default function Dashboard({ app, counts, latest_orders }: Props) {
    return (
        <Layout app={app} title="Dashboard">
            <div className="cards">
                <div className="card">Products<br /><strong>{counts.products.toLocaleString()}</strong></div>
                <div className="card">Customers<br /><strong>{counts.customers.toLocaleString()}</strong></div>
            </div>
            <h2>Latest orders</h2>
            <table>
                <thead><tr><th>Order</th><th>Customer</th><th>Status</th><th className="num">Total</th><th>Date</th></tr></thead>
                <tbody>
                    {latest_orders.map((o) => (
                        <tr key={o.id}>
                            <td><Link href={`/orders/${o.id}`}>#{o.id}</Link></td>
                            <td>{o.customer_name}</td>
                            <td>{o.status}</td>
                            <td className="num">{money(o.total_cents)}</td>
                            <td className="muted">{o.created_at}</td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </Layout>
    );
}
