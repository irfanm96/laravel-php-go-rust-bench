import { Link } from '@inertiajs/react';
import { Layout, money } from '../../components/layout';
import type { AppInfo } from '../../components/layout';

type Props = { app: AppInfo; days: number; rows: { day: string; orders: number; revenue_cents: number }[] };

export default function Sales({ app, days, rows }: Props) {
    const total = rows.reduce((s, r) => s + r.revenue_cents, 0);

    return (
        <Layout app={app} title={`Sales, last ${days} days`}>
            <p>{[7, 30, 90, 365].map((d) => <Link key={d} href={`/reports/sales?days=${d}`}> {d}d </Link>)}</p>
            <p>Revenue <strong>{money(total)}</strong></p>
            <table>
                <thead><tr><th>Day</th><th className="num">Orders</th><th className="num">Revenue</th></tr></thead>
                <tbody>
                    {rows.map((r) => (
                        <tr key={r.day}><td>{r.day}</td><td className="num">{r.orders}</td><td className="num">{money(r.revenue_cents)}</td></tr>
                    ))}
                </tbody>
            </table>
        </Layout>
    );
}
