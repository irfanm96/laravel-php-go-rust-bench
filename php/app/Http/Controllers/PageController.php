<?php

namespace App\Http\Controllers;

use App\Bench\Bench;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\DB;
use Inertia\Inertia;
use Inertia\Response;

class PageController extends Controller
{
    public function dashboard(): Response
    {
        $latest = DB::table('orders')
            ->join('customers', 'customers.id', '=', 'orders.customer_id')
            ->orderByDesc('orders.id')
            ->limit(10)
            ->get(['orders.id', 'customers.name as customer_name', 'orders.status', 'orders.total_cents', 'orders.created_at']);

        return Inertia::render('Dashboard', [
            'counts' => [
                'products' => DB::table('products')->count(),
                'customers' => DB::table('customers')->count(),
            ],
            'latest_orders' => $latest->map(fn ($o) => [
                'id' => (int) $o->id,
                'customer_name' => $o->customer_name,
                'status' => $o->status,
                'total_cents' => (int) $o->total_cents,
                'created_at' => $o->created_at,
            ]),
        ]);
    }

    public function products(Request $request): Response
    {
        $q = trim((string) $request->query('q', ''));
        $page = max(1, (int) $request->query('page', 1));

        $query = DB::table('products');
        if ($q !== '') {
            $query->where('products.name', 'like', addcslashes($q, '%_\\').'%');
        }
        $total = (clone $query)->count();
        $rows = $query->join('categories', 'categories.id', '=', 'products.category_id')
            ->orderBy('products.id')
            ->offset(($page - 1) * Bench::PER_PAGE)
            ->limit(Bench::PER_PAGE)
            ->get(['products.id', 'products.sku', 'products.name', 'categories.name as category', 'products.price_cents', 'products.stock']);

        return Inertia::render('Products/Index', [
            'q' => $q,
            'products' => [
                'data' => $rows->map(fn ($p) => [
                    'id' => (int) $p->id,
                    'sku' => $p->sku,
                    'name' => $p->name,
                    'category' => $p->category,
                    'price_cents' => (int) $p->price_cents,
                    'stock' => (int) $p->stock,
                ]),
                'page' => $page,
                'per_page' => Bench::PER_PAGE,
                'total' => $total,
            ],
        ]);
    }

    public function order(int $id): Response
    {
        $order = DB::table('orders')->where('id', $id)->first(['id', 'customer_id', 'status', 'total_cents', 'created_at']);
        abort_if($order === null, 404);
        $customer = DB::table('customers')->where('id', $order->customer_id)->first(['id', 'name', 'email', 'city']);
        $items = DB::table('order_items')
            ->join('products', 'products.id', '=', 'order_items.product_id')
            ->where('order_items.order_id', $id)
            ->orderBy('order_items.id')
            ->get(['order_items.product_id', 'products.sku', 'products.name', 'order_items.quantity', 'order_items.unit_price_cents']);

        return Inertia::render('Orders/Show', [
            'order' => [
                'id' => (int) $order->id,
                'status' => $order->status,
                'total_cents' => (int) $order->total_cents,
                'created_at' => $order->created_at,
                'customer' => [
                    'id' => (int) $customer->id,
                    'name' => $customer->name,
                    'email' => $customer->email,
                    'city' => $customer->city,
                ],
                'items' => $items->map(fn ($i) => [
                    'product_id' => (int) $i->product_id,
                    'sku' => $i->sku,
                    'name' => $i->name,
                    'quantity' => (int) $i->quantity,
                    'unit_price_cents' => (int) $i->unit_price_cents,
                ]),
            ],
        ]);
    }

    public function sales(Request $request): Response
    {
        $days = min(365, max(1, (int) $request->query('days', 30)));

        $rows = DB::select(
            'SELECT DATE(created_at) AS day, COUNT(*) AS orders, SUM(total_cents) AS revenue_cents
             FROM orders WHERE created_at >= ? - INTERVAL ? DAY AND created_at < ?
             GROUP BY DATE(created_at) ORDER BY day',
            [Bench::ANCHOR, $days, Bench::ANCHOR],
        );

        return Inertia::render('Reports/Sales', [
            'days' => $days,
            'rows' => array_map(fn ($r) => [
                'day' => (string) $r->day,
                'orders' => (int) $r->orders,
                'revenue_cents' => (int) $r->revenue_cents,
            ], $rows),
        ]);
    }
}
