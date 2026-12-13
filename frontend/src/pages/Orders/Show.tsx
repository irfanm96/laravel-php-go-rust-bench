import { Layout, money } from '../../components/layout';
import type { AppInfo } from '../../components/layout';

type Props = {
    app: AppInfo;
    order: {
        id: number; status: string; total_cents: number; created_at: string;
        customer: { id: number; name: string; email: string; city: string };
        items: { product_id: number; sku: string; name: string; quantity: number; unit_price_cents: number }[];
    };
};

export default function OrderShow({ app, order }: Props) {
    return (
        <Layout app={app} title={`Order #${order.id}`}>
            <p>{order.customer.name} · {order.customer.email} · {order.customer.city}</p>
            <p className="muted">{order.status} · {order.created_at}</p>
            <table>
                <thead><tr><th>SKU</th><th>Product</th><th className="num">Qty</th><th className="num">Unit</th><th className="num">Line</th></tr></thead>
                <tbody>
                    {order.items.map((i, n) => (
                        <tr key={n}>
                            <td>{i.sku}</td><td>{i.name}</td><td className="num">{i.quantity}</td>
                            <td className="num">{money(i.unit_price_cents)}</td>
                            <td className="num">{money(i.unit_price_cents * i.quantity)}</td>
                        </tr>
                    ))}
                </tbody>
            </table>
            <p><strong>Total {money(order.total_cents)}</strong></p>
        </Layout>
    );
}
